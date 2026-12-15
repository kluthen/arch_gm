package view

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// uiBackups is the UI chunks' fixture for backups: a database with data and a
// tier, cloud object storage, a NAS, removable disks, four policies and a
// deletion the team reports on the 6th.
const uiBackups = "../../testdata/scenarios/ui/ui-backups/scenario.yaml"

const (
	hour = 3600
	day  = 24 * hour
)

// backupsGame is uiBackups's game without drawn failures, played for ticks
// seconds, each pair of edits replacing its first text, once, by its second.
func backupsGame(t *testing.T, ticks int64, edits ...string) (*sim.Game, *scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registries(t)
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(uiBackups)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if len(edits)%2 == 1 && edits[len(edits)-1] == noEvents {
		text = text[:strings.Index(text, "\nevents:\n")] + "\nevents: []\n"
		edits = edits[:len(edits)-1]
	}
	for k := 0; k+1 < len(edits); k += 2 {
		if strings.Count(text, edits[k]) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", edits[k])
		}
		text = strings.Replace(text, edits[k], edits[k+1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	g := newGame(t, sc, set, sim.Options{WithoutFailureDraws: true})
	step(t, g, ticks)
	return g, sc, set
}

// restoreOf queues a restore on box with the string parameters and steps one
// tick.
func restoreOf(t *testing.T, g *sim.Game, set *registry.Set, box string, fields map[string]string) {
	t.Helper()
	e, err := set.Actions.Lookup("restore")
	if err != nil {
		t.Fatal(err)
	}
	raw := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}
	for k, v := range fields {
		raw.Fields[k] = registry.Raw{Kind: registry.RawString, Text: v}
	}
	b, errs := e.Params.Check(raw)
	if len(errs) > 0 {
		t.Fatalf("restore's parameters: %v", errs[0])
	}
	g.Queue(sim.Action{Kind: "restore", Target: box, Params: b})
	step(t, g, 1)
}

// The player view of ui-backups shows each policy with its estimate, a
// projection, its next run and the run in progress with its progress share, a
// continuous policy's window, the copies untested with no word of whether
// one is usable, the removable disks, the data's tier and the egress; the
// omniscient view adds the data's lost share, each copy's usability and each
// transfer's rate and shares.
//
// @test-link [[specification_v05_durability_view]]
// @test-link [[rule_backup_reports_granted]]
// @test-link [[rule_estimate_reveals_nothing_hidden]]
func TestBackupsPlayerView(t *testing.T) {
	g, sc, _ := backupsGame(t, hour+25)
	d := State(g, sc, Player)
	b := d.Durability
	if b == nil || len(b.Policies) != 4 || len(b.Copies) != 2 || len(b.Disks) != 3 {
		t.Fatalf("durability %+v; want four policies, two copies, three disks", b)
	}
	full := b.Policies[0]
	if full.ID != "ledger-full" || !full.Estimate.Projection || full.Estimate.RunGB != 10 || len(full.Estimate.Targets) != 2 {
		t.Errorf("ledger-full %+v", full)
	}
	if full.NextRun != "2027-01-05T01:00:00Z" || full.Running == nil || full.Running.Progress <= 0 || full.Running.Progress >= 1 {
		t.Errorf("ledger-full next run %q, running %+v; want tomorrow's 01:00 and a run part way", full.NextRun, full.Running)
	}
	pitr := b.Policies[2]
	if pitr.Window == nil || pitr.NextRun != "" || pitr.Running != nil {
		t.Errorf("ledger-pitr %+v; want a window, no next run, no run", pitr)
	}
	for _, c := range b.Copies {
		if c.Test != "untested" || c.At != "2027-01-03T01:00:00Z" {
			t.Errorf("copy %+v; want untested, from the 3rd", c)
		}
	}
	box := boxOf(t, d, "db")
	if len(box.Data) != 1 || box.Data[0].Targets == nil || *box.Data[0].Targets.RPOSeconds != 4*hour || *box.Data[0].Targets.RTOSeconds != 2*hour {
		t.Errorf("db's data %+v; want a tier of 4 h and 2 h", box.Data)
	}
	player, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, hidden := range []string{`"usable"`, `"lost_share"`, `"moved_rate_mb_s"`} {
		if strings.Contains(string(player), hidden) {
			t.Errorf("the player view holds %s", hidden)
		}
	}
	o := State(g, sc, Omniscient).Omniscient.Durability
	if o == nil || len(o.Data) != 1 || len(o.Copies) != 2 || !o.Copies[0].Usable || len(o.Transfers) == 0 {
		t.Fatalf("omniscient durability %+v", o)
	}
	var moving bool
	for _, x := range o.Transfers {
		moving = moving || x.MovedMBs > 0
	}
	if !moving {
		t.Errorf("no transfer moved: %+v", o.Transfers)
	}
	if State(g, sc, Player).Omniscient != nil {
		t.Error("the player view holds the omniscient part")
	}
}

// A run's report and a deleted data's lost share: once the night's runs end
// their reports are listed and no run is in progress; the omniscient view
// shows the share a deletion lost.
//
// @test-link [[rule_backup_reports_granted]]
func TestBackupsRunReportsAndLoss(t *testing.T) {
	g, sc, _ := backupsGame(t, 3*hour)
	full := State(g, sc, Player).Durability.Policies[0]
	if full.Running != nil || len(full.Reports) != 1 || full.Reports[0].Outcome != "succeeded" || full.Reports[0].GB != 10 {
		t.Errorf("ledger-full: running %+v, reports %+v; want one succeeded report of 10 GB", full.Running, full.Reports)
	}
	step(t, g, 2*day+12*hour)
	if got := State(g, sc, Omniscient).Omniscient.Durability.Data[0].LostShare; got != 0.3 {
		t.Errorf("lost share %v; want 0.3 after the deletion", got)
	}
}

// A restore's phase and progress show while it runs, its outcome once it
// ends, in the state and in the result of a game that ends after it.
//
// @test-link [[rule_restore_outcomes]]
// @test-link [[specification_sim_restore]]
func TestBackupsRestorePhaseAndOutcome(t *testing.T) {
	g, sc, set := backupsGame(t, 3*hour, `end:   "2027-02-15T00:00:00Z"`, `end:   "2027-01-04T06:00:00Z"`, noEvents)
	restoreOf(t, g, set, "db", map[string]string{"what": "data.ledger", "policy": "ledger-full", "at": "2027-01-03T01:00:00Z", "from": "nas"})
	r := State(g, sc, Player).Durability.Restores
	if len(r) != 1 || r[0].Box != "db" || r[0].What != "data.ledger" || r[0].Phase != "start" || r[0].Mode != "full" || r[0].Test || r[0].ExpectedEnd <= registry.InstantText(g.Now()) {
		t.Fatalf("restores %+v; want a full restore of data.ledger in its start", r)
	}
	step(t, g, 2*hour)
	d := State(g, sc, Player)
	if len(d.Durability.Restores) != 0 || len(d.Durability.Outcomes) != 1 {
		t.Fatalf("restores %+v, outcomes %+v; want it ended with one outcome", d.Durability.Restores, d.Durability.Outcomes)
	}
	o := d.Durability.Outcomes[0]
	if !o.Succeeded || o.Data != "ledger" || o.Mode != "full" || o.Policy != "ledger-full" || o.RPOSecs <= 0 || o.RPOGB != 10 {
		t.Errorf("outcome %+v", o)
	}
	step(t, g, 2*hour)
	if d := State(g, sc, Omniscient); d.Result == nil || len(d.Result.RestoreOutcomes) != 1 || d.Result.RestoreOutcomes[0] != o {
		t.Errorf("result %+v; want the restore's outcome", d.Result)
	}
	if d := State(g, sc, Player); d.Result == nil || len(d.Result.RestoreOutcomes) != 1 {
		t.Errorf("player result %+v; want the restore's outcome", d.Result)
	}
}

// The restore offer lists, on the box holding a data, its copies (untested),
// each continuous policy's window and the boxes that take a test, with
// partial among the modes only once the team told of a loss.
//
// @test-link [[specification_v05_durability_view]]
func TestBackupsRestoreOffer(t *testing.T) {
	g, sc, set := backupsGame(t, 3*hour)
	offer := restoreOfferOf(t, g, sc, set, "db")
	if len(offer.Whats) != 1 || offer.Reinstall || offer.ReinstallSeconds != nil {
		t.Fatalf("offer %+v; want the data alone, no reinstall time", offer)
	}
	w := offer.Whats[0]
	if w.What != "data.ledger" || len(w.Copies) < 2 || len(w.Windows) != 1 || w.Windows[0].Policy != "ledger-pitr" || len(w.Tests) != 1 || w.Tests[0] != "db-spare" {
		t.Errorf("what %+v", w)
	}
	if strings.Join(w.Modes, ",") != "full,point_in_time" {
		t.Errorf("modes %v; want full and point_in_time before any loss", w.Modes)
	}
	for _, c := range w.Copies {
		if c.Test != "untested" || c.Policy == "" || c.From == "" || c.At == "" {
			t.Errorf("copy %+v", c)
		}
	}
	step(t, g, 2*day+9*hour)
	w = restoreOfferOf(t, g, sc, set, "db").Whats[0]
	if strings.Join(w.Modes, ",") != "full,partial,point_in_time" {
		t.Errorf("modes %v; want partial offered for a loss the team told of", w.Modes)
	}
	if got := restoreOfferOf(t, g, sc, set, "app"); got != nil {
		t.Errorf("app's offer %+v; want none: it holds no data and is not down", got)
	}
}

// restoreOfferOf is the restore entry's offer on box, nil when none is listed.
func restoreOfferOf(t *testing.T, g *sim.Game, sc *scenario.Scenario, set *registry.Set, box string) *avail.RestoreOffer {
	t.Helper()
	for _, a := range avail.List(g, sc, set).Actions {
		if a.Kind == "restore" && a.Target == box {
			return a.Restore
		}
	}
	return nil
}

// A box ransomware encrypted is marked in the player view and its restore
// offer lists its image copies, the carried disks' included, and the
// reinstall; a silent loss offers no partial mode.
//
// @test-link [[rule_encrypted_box_cannot_run]]
// @test-link [[rule_restore_button]]
func TestBackupsEncryptedBoxOffer(t *testing.T) {
	g, sc, set := backupsGame(t, 2*day,
		"events:\n", "events:\n  - {id: attack, kind: ransomware, timing: {at: \"2027-01-05T12:00:00Z\"}, expect: felt}\n")
	step(t, g, day)
	d := State(g, sc, Player)
	if !boxOf(t, d, "app").Encrypted || !boxOf(t, d, "db").Encrypted {
		t.Fatalf("boxes %+v; want app and db marked encrypted", d.Boxes)
	}
	offer := restoreOfferOf(t, g, sc, set, "app")
	if offer == nil || !offer.Reinstall || len(offer.Whats) != 1 || offer.Whats[0].What != "image.app" {
		t.Fatalf("app's offer %+v; want its image and the reinstall", offer)
	}
	if offer.ReinstallSeconds == nil || *offer.ReinstallSeconds <= 0 {
		t.Errorf("app's reinstall seconds %v; want the box's reinstall time", offer.ReinstallSeconds)
	}
	if len(offer.Whats[0].Copies) == 0 || offer.Whats[0].Copies[0].Disk == "" {
		t.Errorf("image copies %+v; want copies on a removable disk", offer.Whats[0].Copies)
	}
	if db := restoreOfferOf(t, g, sc, set, "db"); db == nil || !db.Reinstall {
		t.Errorf("db's offer %+v; want the reinstall", db)
	}
}

// An earlier game's document has no backups block and no encrypted mark.
func TestNoDurabilityNoBlock(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	g := newGame(t, sc, set, sim.Options{})
	step(t, g, 10)
	doc := string(document(t, g, sc, Omniscient))
	for _, key := range []string{`"durability"`, `"encrypted"`, `"restore_outcomes"`} {
		if strings.Contains(doc, key) {
			t.Errorf("the document holds %s", key)
		}
	}
}

// A NAS has no <box>.cpu or <box>.mem (an alert rule on one is refused
// unknown_observable, the box shows neither gauge), while its <box>.disk
// reads, and shows no data once the NAS is down.
//
// @test-link [[rule_object_storage_kind]]
// @test-link [[rule_disk_gauge_host_metric]]
func TestNASHasOnlyADiskGauge(t *testing.T) {
	g, sc, _ := backupsGame(t, hour,
		"events:\n", "events:\n  - {id: nas-psu, kind: part_failure, target: np1, timing: {at: \"2027-01-04T02:00:00Z\"}, expect: felt}\n")
	for _, box := range []string{"nas", "backups"} {
		for _, name := range []string{box + ".cpu", box + ".mem"} {
			if _, ok := g.Lookup(name); ok {
				t.Errorf("%s is an observable", name)
			}
			if _, err := g.CheckCondition(name + ">80"); err == nil {
				t.Errorf("an alert on %s is accepted", name)
			}
		}
		if m := boxOf(t, State(g, sc, Player), box).Metrics; len(m) > 1 {
			t.Errorf("%s shows %v; want at most a disk gauge", box, m)
		}
	}
	i, ok := g.Lookup("nas.disk")
	if !ok || !g.Value(i).Data {
		t.Fatalf("nas.disk %v, %v; want a reading while the NAS is up", ok, g.Value(i))
	}
	step(t, g, 2*hour)
	if g.Value(i).Data {
		t.Error("nas.disk still reads with the NAS down")
	}
	if m := boxOf(t, State(g, sc, Player), "nas").Metrics["disk"]; m != nil {
		t.Errorf("the NAS's disk %v; want no data", *m)
	}
}

// A restore whose end is not known leaves expected_end out of its JSON.
//
// @test-link [[specification_restore_expected_end]]
func TestRestoreViewLeavesOutAnUnknownEnd(t *testing.T) {
	b, err := json.Marshal(Restore{Box: "db", What: "data.ledger", Phase: "copy"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "expected_end") {
		t.Errorf("restore %s; want no expected_end", b)
	}
}

// set_policy's listed entry carries the policy offer and its bounds (spec
// D542): the whats with their kinds, methods, targets, test boxes and source
// rate, the sites, the cap; a continuous policy shows its shipping state
// (D543) and a full one none.
//
// @test-link [[rule_set_policy_action]]
// @test-link [[specification_v05_durability_view]]
func TestBackupsPolicyOffer(t *testing.T) {
	g, sc, set := backupsGame(t, 3*hour)
	var a avail.ListedAction
	for _, x := range avail.List(g, sc, set).Actions {
		if x.Kind == "set_policy" {
			a = x
		}
	}
	o := a.Policy
	if o == nil || o.MaxPolicies != registry.MaxPolicies || o.LimitReached || strings.Join(o.Sites, ",") != "office,vault" {
		t.Fatalf("offer %+v; want the cap, not reached, and both sites", o)
	}
	byWhat := map[string]avail.PolicyWhat{}
	for _, w := range o.Whats {
		byWhat[w.What] = w
	}
	data := byWhat["data.ledger"]
	if strings.Join(data.Kinds, ",") != "full,incremental,continuous" || strings.Join(data.Methods, ",") != "image,dump" ||
		strings.Join(data.TestInto, ",") != "db-spare" || data.SourceMBs == nil || *data.SourceMBs <= 0 {
		t.Errorf("data.ledger %+v", data)
	}
	if got := strings.Join(data.Where, " "); got != "backups nas db-spare db removable.app removable.nas" {
		t.Errorf("where %s; want object storage, the other database, the source's own box, then removable disks", got)
	}
	if img := byWhat["image.app"]; strings.Join(img.Kinds, ",") != "full" || strings.Join(img.Methods, ",") != "image" || len(img.TestInto) != 0 {
		t.Errorf("image.app %+v", img)
	}
	if c := byWhat["copies.ledger-full"]; strings.Join(c.TestInto, ",") != "db-spare" || strings.Join(c.Kinds, ",") != "full" {
		t.Errorf("copies.ledger-full %+v; want a test into the data's kind of box, not its box", c)
	}
	if len(byWhat) != len(o.Whats) || len(o.Whats) < 4+3 {
		t.Errorf("%d whats; want each data, image and policy once", len(o.Whats))
	}
	if p := a.Params["every"]; p.Min != "1h" || p.Max != "7d" || strings.Join(p.Presets, " ") != "1h 2h 3h 6h 12h 1d 2d 3d 7d" {
		t.Errorf("every %+v", p)
	}
	if p := a.Params["where"]; p.MaxItems != registry.MaxPolicyTargets {
		t.Errorf("where %+v", p)
	}
	if p := a.Params["throttle_mb_s"]; p.Min != "1" || p.Max != "100000" || p.Unit != "MB/s" {
		t.Errorf("throttle %+v", p)
	}
	d := State(g, sc, Player).Durability
	if d.Policies[2].Shipping != "shipping" || d.Policies[0].Shipping != "" || d.Policies[0].Broken {
		t.Errorf("policies %+v %+v; want the continuous one shipping and nothing broken", d.Policies[0], d.Policies[2])
	}
}
