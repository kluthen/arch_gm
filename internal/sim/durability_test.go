package sim

import (
	"bytes"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/durability"
)

// The durability section is present exactly when the scenario uses what
// it holds so far: policies, an image_gb other than the default, a policy
// action available or unlockable, object storage; never for an earlier
// scenario, nor for a default image written out.
//
// @test-link [[specification_state_durability_section]]
// @test-link [[rule_state_encoded_only_when_present]]
// @test-link [[specification_sim_durability_save_parts]]
func TestDurabilitySectionPresence(t *testing.T) {
	gateway := `{id: api-gateway-1, kind: server,   label: "API gateway",   size: vm-1}`
	for _, c := range []struct {
		name  string
		edits []string
		want  bool
	}{
		{"six boxes", nil, false},
		{"a default image written out", []string{gateway, `{id: api-gateway-1, kind: server, label: "API gateway", size: vm-1, params: {image_gb: 20}}`}, false},
		{"an explicit image", []string{gateway, `{id: api-gateway-1, kind: server, label: "API gateway", size: vm-1, params: {image_gb: 12}}`}, true},
		{"set_policy available", []string{"actions: [restart, resize]", "actions: [restart, resize, set_policy]"}, true},
		{"object storage and policies", withBackups(twoPolicies), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := fixtureGame(t, sixBoxes, c.edits...)
			if g.HasDurability() != c.want {
				t.Errorf("durability present %v, want %v", g.HasDurability(), c.want)
			}
		})
	}
	if g := newGame(t, defaults(), Options{}); g.HasDurability() {
		t.Error("a v0.1 scenario has the durability section")
	}
}

// set is a checked set_policy block from its settings.
func setPolicyBlock(t *testing.T, g *Game, fields map[string]registry.Raw) registry.Block {
	t.Helper()
	e, err := g.set.Actions.Lookup("set_policy")
	if err != nil {
		t.Fatal(err)
	}
	b, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: fields})
	if len(errs) > 0 {
		t.Fatalf("set_policy's parameters: %v", errs[0])
	}
	return b
}

func str(s string) registry.Raw { return registry.Raw{Kind: registry.RawString, Text: s} }

// weekly is a full policy of the auth data to the auth database's own disk.
func weekly(retention string) map[string]registry.Raw {
	return map[string]registry.Raw{"what": str("data.accounts"), "kind": str("full"), "every": str("7d"),
		"where": {Kind: registry.RawList, Items: []registry.Raw{str("db-auth-1")}}, "retention": str(retention)}
}

// A policy created, changed and deleted in play: created last, saved at
// its tick; changed, its settings replaced whole and its copies' retention
// following; deleted, gone while its copies stay to their retention. A
// save taken after each resumes to the same state.
//
// @test-link [[rule_set_policy_action]]
// @test-link [[specification_scenario_policies]]
// @test-link [[rule_saves_resume_with_backups_in_flight]]
func TestSetPolicyCreatesChangesDeletes(t *testing.T) {
	g := fixtureGame(t, sixBoxes, withBackups(twoPolicies+`  - {id: auth, what: data.accounts, kind: full, every: 1d, where: [db-auth-1], retention: 3d,
      copies: [{at: "2027-01-03T00:00:00Z", target: db-auth-1}]}
`, "actions: [restart, resize]", "actions: [restart, resize, set_policy]")...)
	auth := boxIndex(t, g, "db-auth-1")
	if g.usedGB(auth) != 4 {
		t.Fatalf("the auth database holds %v GB; want its 2 GB of data and a 2 GB copy", g.usedGB(auth))
	}
	resumes := func() {
		t.Helper()
		back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.Policies(), g.Policies()) ||
			!reflect.DeepEqual(back.Copies(), g.Copies()) || back.usedGB(auth) != g.usedGB(auth) {
			t.Fatal("the restored game differs")
		}
	}
	step(t, g, 10)
	create := weekly("14d")
	create["create"] = registry.Raw{Kind: registry.RawBool, Text: "true"}
	b := setPolicyBlock(t, g, create)
	if r := g.CheckPolicyAction("set_policy", "weekly", b, []string{"create", "every", "kind", "retention", "what", "where"}); r != nil {
		t.Fatalf("creation refused: %+v", r)
	}
	g.Queue(Action{Kind: "set_policy", Target: "weekly", Params: b})
	step(t, g, 1)
	ps := g.Policies()
	if len(ps) != 4 || ps[3].ID != "weekly" || ps[3].Settings.Every != 7*24*time.Hour || !ps[3].SavedAt.Equal(g.clock.Instant(10)) {
		t.Fatalf("policies after the creation: %+v", ps)
	}
	resumes()

	g.Queue(Action{Kind: "set_policy", Target: "auth", Params: setPolicyBlock(t, g, weekly("10d"))})
	step(t, g, 1)
	if p := g.Policies()[2]; p.ID != "auth" || p.Settings.Every != 7*24*time.Hour || p.Settings.Retention != 10*24*time.Hour {
		t.Fatalf("auth after its change: %+v", p)
	}
	if c := g.front.Seam().Copies().Recs()[0]; c.Expires != c.Point+10*86400 {
		t.Errorf("the copy expires at %d; want its point plus the new 10 days", c.Expires)
	}
	resumes()

	del := map[string]registry.Raw{"delete": {Kind: registry.RawBool, Text: "true"}}
	g.Queue(Action{Kind: "set_policy", Target: "auth", Params: setPolicyBlock(t, g, del)})
	step(t, g, 1)
	if len(g.Policies()) != 3 || g.front.Seam().Policies().Index("auth") >= 0 {
		t.Fatalf("auth not deleted: %+v", g.Policies())
	}
	// The other policies' runs keep copies too: the auth database holds
	// its data, the deleted policy's copy, and theirs.
	others := 0.0
	for _, c := range g.front.Seam().Copies().Recs() {
		if c.Policy != "auth" && c.Target == "db-auth-1" {
			others += c.GB
		}
	}
	for _, x := range g.front.Seam().Transfers().Recs() {
		if x.To == "db-auth-1" {
			others += x.Reserved
		}
	}
	kept := slices.IndexFunc(g.Copies(), func(c CopyInfo) bool { return c.Policy == "auth" }) >= 0
	if !kept || g.usedGB(auth) != 4+others {
		t.Errorf("the deleted policy's copies %+v, the auth database at %v GB; want its copy kept", g.Copies(), g.usedGB(auth))
	}
	resumes()
}

// set_policy's refusals: a delete beside a setting or create on
// params.delete; a creation on an id that has a policy policy_exists, past
// 16 too_many_policies, on target; a change or a delete on an id with
// none invalid_params on target; a setting stage 3 refuses on its
// parameter.
//
// @test-link [[specification_scenario_policies]]
// @test-link [[rule_set_policy_action]]
func TestSetPolicyRefusals(t *testing.T) {
	g := fixtureGame(t, sixBoxes, withBackups(twoPolicies)...)
	yes := registry.Raw{Kind: registry.RawBool, Text: "true"}
	with := func(m map[string]registry.Raw, k string, v registry.Raw) map[string]registry.Raw {
		m[k] = v
		return m
	}
	for _, c := range []struct {
		name   string
		id     string
		fields map[string]registry.Raw
		given  []string
		code   string
		path   string
	}{
		{"delete beside a setting", "main-full", with(map[string]registry.Raw{"delete": yes}, "kind", str("full")), []string{"delete", "kind"},
			registry.RefusalInvalidParams, "params.delete"},
		{"delete beside create", "main-full", with(map[string]registry.Raw{"delete": yes}, "create", yes), []string{"create", "delete"},
			registry.RefusalInvalidParams, "params.delete"},
		{"create on an existing id", "main-full", with(weekly("7d"), "create", yes), nil, registry.RefusalPolicyExists, "target"},
		{"change of no policy", "nope", weekly("7d"), nil, registry.RefusalInvalidParams, "target"},
		{"delete of no policy", "nope", map[string]registry.Raw{"delete": yes}, []string{"delete"}, registry.RefusalInvalidParams, "target"},
		{"a setting missing", "main-full", map[string]registry.Raw{"what": str("data.main")}, nil, registry.RefusalInvalidParams, "params.kind"},
		{"a target unknown", "main-full", with(weekly("7d"), "where", registry.Raw{Kind: registry.RawList, Items: []registry.Raw{str("nas")}}), nil,
			registry.RefusalInvalidParams, "params.where[0]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := g.Encode()
			r := g.CheckPolicyAction("set_policy", c.id, setPolicyBlock(t, g, c.fields), c.given)
			if r == nil || r.Code != c.code || r.Path != c.path {
				t.Errorf("refusal %+v; want %s on %s", r, c.code, c.path)
			}
			if !bytes.Equal(g.Encode(), before) {
				t.Error("a refusal changed the state")
			}
		})
	}
	for k := len(g.Policies()); k < registry.MaxPolicies; k++ {
		g.front.Seam().Policies().ForceAppend(0, func(p *durability.PolicyRec) { p.ID = "p" + string(rune('a'+k)) })
	}
	r := g.CheckPolicyAction("set_policy", "one-more", setPolicyBlock(t, g, with(weekly("7d"), "create", yes)), nil)
	if r == nil || r.Code != registry.RefusalTooManyPolicies || r.Path != "target" {
		t.Errorf("a seventeenth policy: %+v; want too_many_policies on target", r)
	}
}

// Decoding refuses a durability section with a count above its cap, a
// policy twice or one the scenario's checks refuse, a copy kept where the
// scenario holds nothing or of a size not finite, a negative transfer
// sequence number.
//
// @test-link [[specification_state_durability_section]]
// @test-link [[specification_sim_durability_save_parts]]
func TestDurabilityDecodeRefuses(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(f *durability.Front)
	}{
		{"seventeen policies", func(f *durability.Front) {
			for k := len(f.Seam().Policies().Recs()); k <= registry.MaxPolicies; k++ {
				f.Seam().Policies().ForceAppend(0, func(p *durability.PolicyRec) { p.ID = "p" + string(rune('a'+k)) })
			}
		}},
		{"a policy twice", func(f *durability.Front) {
			f.Seam().Policies().ForceEdit(1, func(p *durability.PolicyRec) { p.ID = f.Seam().Policies().Recs()[0].ID })
		}},
		{"a policy on no data", func(f *durability.Front) {
			f.Seam().Policies().ForceEdit(0, func(p *durability.PolicyRec) { p.Set.What = "data.nope" })
		}},
		{"no target", func(f *durability.Front) {
			f.Seam().Policies().ForceEdit(0, func(p *durability.PolicyRec) { p.Set.Where = nil })
		}},
		{"a throttle not finite", func(f *durability.Front) {
			f.Seam().Policies().ForceEdit(0, func(p *durability.PolicyRec) { p.Set.ThrottleMBs = math.Inf(1) })
		}},
		{"a copy nowhere", func(f *durability.Front) {
			f.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Target = "nowhere" })
		}},
		{"a copy's size not finite", func(f *durability.Front) {
			f.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.GB = math.NaN() })
		}},
		{"a negative sequence number", func(f *durability.Front) { f.Seam().Transfers().ForceBookNext(-1) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := fixtureGame(t, sixBoxes, withBackups(twoPolicies+`  - {id: auth, what: data.accounts, kind: full, every: 1d, where: [db-auth-1], retention: 3d,
      copies: [{at: "2027-01-03T00:00:00Z", target: db-auth-1}]}
`)...)
			c.spoil(&g.front)
			e := &encoder{}
			durabilitySection.encode(g, e)
			d := codec.NewDecoder(e.Bytes())
			durabilitySection.decode(g, d)
			if d.Err() == nil {
				t.Error("decoded")
			}
		})
	}
}

// On a site, a run leaving for the cloud crosses the site's internet line;
// one coming back from the cloud to a site's removable disks pays egress,
// keeps one copy per disk and is written at the slowest of the disk and
// the line.
//
// @test-link [[rule_policy_estimate]]
// @test-link [[rule_policy_targets]]
func TestEstimateOnASite(t *testing.T) {
	data := []string{
		"    - {use: isp-pro}", "    - {use: isp-pro}\n    - {use: removable-hdd-2tb}",
		`    - {id: db-1,    for: database`, "    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1,    for: database",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`,
		`    - {id: db,  kind: database, label: "Database",   size: db-1, data: {id: orders, gb: 10}}
    - {id: backups-1, kind: object_storage, label: "Backups", size: s3}`,
		"sizes: {app: [tower-1], db: [db-1]}", "sizes: {app: [tower-1], db: [db-1], backups-1: [s3]}",
		"\ncustomers:\n", `
policies:
  - {id: app-image, what: image.app, kind: full, every: 1d, where: [backups-1, removable.app], retention: 7d}
  - {id: orders, what: data.orders, kind: full, every: 1d, where: [removable.app], retention: 2d}

customers:
`,
	}
	g := editedHardwareGame(t, "../../testdata/scenarios/valid/hardware-minimal/scenario.yaml", data...)
	app := boxIndex(t, g, "app")
	for _, id := range []string{"r1", "r2"} {
		g.forceAddRemovable(id, app)
	}
	ps := g.Policies()
	image := g.Estimate(ps[0].ID, ps[0].Settings)
	cloud, disks := image.Targets[0], image.Targets[1]
	if cloud.LineMBs != 100 || cloud.EgressGB != 0 {
		t.Errorf("to the cloud: the line at %v MB/s, %v GB of egress; want the office's 800 Mbit/s line, none", cloud.LineMBs, cloud.EgressGB)
	}
	if disks.Copies != 2 || disks.FreeGB != 4000 || !disks.Bounded || disks.EgressGB != 20 ||
		disks.EgressPerRun != money.Amount(1_800_000) || disks.LineMBs != 100 || disks.LineSeconds != 205 {
		t.Errorf("back to the removable disks: %+v", disks)
	}
	orders := g.Estimate(ps[1].ID, ps[1].Settings).Targets[0]
	if orders.EgressPerRun != money.Amount(900_000) || orders.LineSeconds != 103 {
		t.Errorf("the orders to the removable disks: %+v", orders)
	}
	if got := g.front.Seam().Estimates().LineMBs(app, app); got != 125 {
		t.Errorf("a line within the office at %v MB/s; want its switch's 1,000 Mbit/s", got)
	}
}

// editedHardwareGame is the game of a fixture with a hardware block, its
// models from the catalogue, after the edits.
func editedHardwareGame(t *testing.T, path string, edits ...string) *Game {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for i := 0; i+1 < len(edits); i += 2 {
		if strings.Count(text, edits[i]) != 1 {
			t.Fatalf("the fixture has %q %d times, not once", edits[i], strings.Count(text, edits[i]))
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	set := registries(t)
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	g, err := New(sc, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// What a box stores beside its own data is summed from 0 over its holders
// in the fixed order copies, transfers, tests, then logs: the sizes below,
// one per holder on the same box, give another last digit in any order that
// moves the tests or the logs (the first two adds commute). A box no holder
// keeps anything on stores nothing.
//
// @test-link [[specification_sim_disk_holder]]
func TestStoredTotalsAskHoldersInOrder(t *testing.T) {
	g := backupGame(t, mainPITR)
	backups, other := boxIndex(t, g, "backups-1"), boxIndex(t, g, "db-auth-1")
	held := []float64{0.1, 0.2, 2.2, 0.3} // copies, transfers, tests, logs
	g.front.Seam().Copies().ForceSet(durability.CopyRec{Policy: "main-full", What: "data.main", Target: "backups-1", GB: held[0], LockEnd: -1, Usable: true})
	if ts := g.front.Seam().Transfers().Recs(); len(ts) != 1 || ts[0].To != "backups-1" {
		t.Fatalf("transfers %+v, want main-pitr's standing one to backups-1", ts)
	}
	g.front.Seam().Transfers().ForceEdit(0, func(x *durability.TransferRec) { x.Reserved = held[1] })
	g.front.Seam().Restores().ForceSet(durability.RestoreRec{Box: backups, Test: true, Mode: registry.ModeFull, Phase: "start", CopyGB: held[2]})
	g.front.Seam().Shipping().ForceEdit(g.front.Seam().Shipping().Index("main-pitr"), func(s *durability.ShipRec) {
		s.Waiting, s.Log = nil, []durability.LogDayRec{{KB: held[3] * kbPerGB}}
	})
	g.forceStored(other, 5)

	g.front.Seam().ForceHoldersAsk()

	var want float64
	for _, v := range held {
		want += v
	}
	if got := g.disk.StoredOn(backups); got != want {
		t.Errorf("backups-1 stores %v, want %v (copies, transfers, tests, logs in turn)", got, want)
	}
	if got := g.disk.StoredOn(other); got != 0 {
		t.Errorf("db-auth-1 stores %v, want 0", got)
	}
	var reversed float64
	for _, v := range slices.Backward(held) {
		reversed += v
	}
	if reversed == want {
		t.Fatalf("the sizes %v sum the same both ways: the test tells no order apart", held)
	}
}
