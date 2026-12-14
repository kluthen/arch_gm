package validate

import (
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// validated are the outcomes of the valid fixtures this file validated, each
// once: a validation runs the scenario three times over.
var validated = map[string]*Outcome{}

// codesOf are the codes of a valid fixture's warnings, in order.
func codesOf(t *testing.T, name string) (*Outcome, []string) {
	t.Helper()
	o := validated[name]
	if o == nil {
		set := entries(t)
		var err error
		if o, err = File(set, catalogue(t, set), validDir+"/"+name+"/scenario.yaml"); err != nil {
			t.Fatal(err)
		}
		validated[name] = o
	}
	var codes []string
	for _, w := range o.Warnings() {
		codes = append(codes, w.Code)
	}
	return o, codes
}

func has(codes []string, code string) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}

// Each durability warning has its fixture: a data no policy protects, a
// tier no policy could meet, and a policy whose estimate exceeds the free
// space of its target; the map with every kind of backup, and a policy as
// the only use of its target box, warn of none of them.
//
// @test-link [[rule_validator_durability_warnings]]
func TestDurabilityWarnings(t *testing.T) {
	all := []string{WarnNoPolicy, WarnTierUnmet, WarnEstimateOverFree, WarnCarryToNotSite}
	for _, c := range []struct{ fixture, want string }{
		{"data-no-policy", WarnNoPolicy},
		{"tier-unmet", WarnTierUnmet},
		{"estimate-over-free-space", WarnEstimateOverFree},
		{"v05-backups", ""},
	} {
		t.Run(c.fixture, func(t *testing.T) {
			_, codes := codesOf(t, c.fixture)
			for _, code := range all {
				if got := has(codes, code); got != (code == c.want) {
					t.Errorf("warning %s is %t; want %t (warnings %v)", code, got, code == c.want, codes)
				}
			}
		})
	}
}

// A carry_to that is no site is refused at stage 3 before the validator
// can warn of it; the warning's own check names the policy and the site.
//
// @test-link [[rule_validator_durability_warnings]]
func TestCarryToNotASite(t *testing.T) {
	set := entries(t)
	o, err := File(set, catalogue(t, set), invalidDir+"/carry-to-not-a-site.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if o.Stage != scenario.StageSemantics || len(o.Findings) != 1 || o.Findings[0].Path != "policies[3].carry_to" {
		t.Errorf("stage %d, findings %v; want stage 3 refusing policies[3].carry_to", o.Stage, o.Findings)
	}
	s := &scenario.Scenario{Policies: []scenario.Policy{{ID: "disks", Block: registry.Block{
		registry.PolicyCarryTo: {Type: registry.Identifier, Text: "nowhere"}}}}}
	var got []string
	durabilityWarnings(s, nil, func(code, format string, args ...any) { got = append(got, code) })
	if len(got) != 1 || got[0] != WarnCarryToNotSite {
		t.Errorf("warnings %v; want %s", got, WarnCarryToNotSite)
	}
}

// A policy's source and targets count as uses of the boxes: the object
// storage a policy writes to is not unused, and without the policy it is.
//
// @test-link [[rule_validator_more_boxes_warnings]]
func TestAPolicyUsesItsSourceAndTargets(t *testing.T) {
	_, with := codesOf(t, "v05-backups")
	_, without := codesOf(t, "data-no-policy")
	if has(with, WarnUnusedBox) || !has(without, WarnUnusedBox) {
		t.Errorf("unused_box: with policies %t, without %t; want false and true", has(with, WarnUnusedBox), has(without, WarnUnusedBox))
	}
}

// The idle run's report carries each loss with its settling, the tier
// objectives' outcome and, for a restore, its outcome; the figures are those
// the game keeps, and the text report lists them.
//
// @test-link [[rule_validator_durability_warnings]]
// @test-link [[rule_validator_report_contents]]
// @test-link [[rule_restore_outcomes]]
func TestTheReportCarriesLossesTiersAndRestores(t *testing.T) {
	o, _ := codesOf(t, "data-lost-in-idle-run")
	d := o.Report().Idle.Durability
	if d == nil || len(d.Losses) != 1 || len(d.Tiers) != 2 || len(d.Restores) != 0 {
		t.Fatalf("durability %+v; want one loss, two tiers, no restore", d)
	}
	if l := d.Losses[0]; l.Data != "ledger" || l.Settled || l.Restored || l.RPOSeconds != nil || l.B != 0 || l.Share != 0.5 {
		t.Errorf("loss %+v; want 0.5 of ledger not settled at the end", l)
	}
	if d.Tiers[0].Kind != "rpo_met" || d.Tiers[0].Status != "failed" || d.Tiers[1].Kind != "rto_met" || d.Tiers[1].Status != "failed" {
		t.Errorf("tiers %+v; want both failed", d.Tiers)
	}
	var b strings.Builder
	if err := o.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"share 0.5000: not settled at the end", "objective 2 (rpo_met): failed"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the text lacks %q:\n%s", want, b.String())
		}
	}
}

// outcomesGame is a run that has restored once.
type outcomesGame struct{ game }

func (outcomesGame) LossRecords() []sim.LossRecord { return nil }
func (outcomesGame) RestoreOutcomes() []sim.RestoreOutcome {
	return []sim.RestoreOutcome{{Tick: 3600, Data: "ledger", Mode: "full", Policy: "ledger-full", Succeeded: true, RPOSecs: 43200, RPOGB: 10, RTOSecs: 3315}}
}

// The restores' outcomes the game keeps are the report's, as they are.
//
// @test-link [[rule_restore_outcomes]]
func TestTheReportListsTheRestoreOutcomes(t *testing.T) {
	s := &scenario.Scenario{}
	d := durabilityFigures(outcomesGame{}, s, sim.Result{})
	if d == nil || len(d.Restores) != 1 {
		t.Fatalf("durability %+v; want one restore", d)
	}
	if r := d.Restores[0]; r.Time != "0001-01-01T01:00:00Z" || r.Data != "ledger" || r.Mode != "full" || !r.Succeeded || r.RPOSeconds != 43200 || r.RPOGB != 10 || r.RTOSeconds != 3315 {
		t.Errorf("restore %+v", r)
	}
	if durabilityFigures(emptyGame{}, s, sim.Result{}) != nil {
		t.Error("figures for a run with none")
	}
}

type emptyGame struct{ game }

func (emptyGame) LossRecords() []sim.LossRecord         { return nil }
func (emptyGame) RestoreOutcomes() []sim.RestoreOutcome { return nil }
