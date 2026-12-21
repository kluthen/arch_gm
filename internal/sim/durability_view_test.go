package sim

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/durability"
)

// The view's reads of the durability: a policy's next run, the copies' test
// outcomes, usability and places, the data's sizes and lost shares, the
// transfers' rates and line shares, an encrypted box's mark.
//
// @test-link [[specification_v05_durability_view]]
func TestDurabilityReadsForTheView(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	next, ok := g.NextRun("main-full")
	if !ok || next != g.clock.Instant(tickOf(t, g, "2027-01-04T23:00:00Z")) {
		t.Errorf("next run %v %v; want 23:00 today", next, ok)
	}
	if _, ok := g.NextRun("nowhere"); ok {
		t.Error("a next run of no policy")
	}
	if u := g.CopyUsable(); len(u) != len(g.Copies()) || !u[0] {
		t.Errorf("usability %v", u)
	}
	if p := g.CopyPlaces(); len(p) != len(g.Copies()) || p[0].Disk != "" {
		t.Errorf("places %v; want a copy on object storage with no disk", p)
	}
	if d := g.Data(); len(d) == 0 || d[0].ID != "main" || d[0].GB < 50 || d[0].Lost != 0 {
		t.Errorf("data %+v", d)
	}
	if g.Encrypted(boxIndex(t, g, "db-main-1")) {
		t.Error("an encrypted box that is not")
	}
	if EgressFreeGB() != 100 || g.EgressUsed() != 0 {
		t.Errorf("egress %v of %v", g.EgressUsed(), EgressFreeGB())
	}

	g.Queue(Action{Kind: "backup", Target: "main-full", Params: registry.Block{}})
	step(t, g, 30)
	var run *TransferInfo
	xs := g.Transfers()
	for k := range xs {
		if xs[k].Kind == "run" {
			run = &xs[k]
		}
	}
	if run == nil || run.Policy != "main-full" || run.MovedMBs <= 0 || run.AskedMBs < run.MovedMBs || len(run.Lines) != 1 || run.Lines[0].Share != 1 {
		t.Fatalf("transfers %+v; want a run moving over one line it has to itself", xs)
	}
}

// The restore choices of a box holding data list its copies and the modes
// that apply; of a box down for encryption, its image copies, a failed one
// left out, and the reinstall; the test boxes are of its kind and up.
//
// @test-link [[specification_v05_durability_view]]
// @test-link [[rule_restore_button]]
func TestRestoreChoices(t *testing.T) {
	g := restoreGame(t, imagePolicies+restorePolicies)
	db := boxIndex(t, g, "db-main-1")
	c := g.RestoreChoices(db)
	if len(c.Whats) != 1 || c.Reinstall || c.Whats[0].What != "data.main" || len(c.Whats[0].Copies) != 1 || len(c.Whats[0].Modes) != 1 || c.ReinstallSeconds != 0 {
		t.Fatalf("choices %+v; want data.main's copy, full alone", c)
	}
	if got := c.Whats[0].Tests; len(got) != 1 || got[0] != "db-auth-1" {
		t.Errorf("tests %v; want the other database", got)
	}
	app := encrypt(t, g, "service-a-1")
	c = g.RestoreChoices(app)
	if !c.Reinstall || len(c.Whats) != 1 || c.Whats[0].What != "image.service-a-1" || len(c.Whats[0].Copies) == 0 {
		t.Fatalf("choices %+v; want the image's copies and the reinstall", c)
	}
	for k, r := range g.front.Seam().Copies().Recs() {
		if r.What == "image.service-a-1" {
			g.front.Seam().Copies().ForceEdit(k, func(c *durability.CopyRec) { c.Fail() })
		}
	}
	if c = g.RestoreChoices(app); len(c.Whats) != 0 || !c.Reinstall || c.ReinstallSeconds != g.front.Seam().Recovery().ReinstallSeconds(app) || c.ReinstallSeconds <= 0 {
		t.Errorf("choices %+v; want the reinstall alone once every image copy failed its test", c)
	}
	if g.RestoreChoices(boxIndex(t, g, "api-gateway-1")).Whats != nil {
		t.Error("choices on a box with nothing to restore")
	}
}

// An estimate's checks are set_policy's: a policy whose settings the
// scenario refuses is refused invalid_params on its parameter.
//
// @test-link [[rule_policy_estimate]]
func TestCheckEstimate(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	e, err := g.set.Actions.Lookup("set_policy")
	if err != nil {
		t.Fatal(err)
	}
	check := func(fields map[string]registry.Raw) *PolicyRefusal {
		b, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: fields})
		if len(errs) > 0 {
			t.Fatalf("parameters: %v", errs[0])
		}
		return g.CheckEstimate("", b)
	}
	str := func(s string) registry.Raw { return registry.Raw{Kind: registry.RawString, Text: s} }
	good := map[string]registry.Raw{"what": str("data.main"), "kind": str("full"), "every": str("1d"), "retention": str("7d"),
		"where": {Kind: registry.RawList, Items: []registry.Raw{str("backups-1")}}}
	if r := check(good); r != nil {
		t.Errorf("a good policy refused: %+v", r)
	}
	delete(good, "where")
	if r := check(good); r == nil || r.Path != "params.where" {
		t.Errorf("a policy with no target: %+v", r)
	}
}
