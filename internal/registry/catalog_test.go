package registry

import (
	"strings"
	"testing"
)

// The catalogue has one section per registry, in the set's order, each
// listing its entries in registration order with every documentation field
// and a parameter table: a list of blocks gives a row per field.
//
// @test-link [[specification_generated_references_layout]]
// @test-link [[req_generated_references]]
func TestCatalogSectionsEntriesAndParameters(t *testing.T) {
	s := NewSet()
	steps := Entry[EventKind]{
		Name: "flood",
		Params: Spec{
			{Name: "steps", Type: List, MinItems: 1, Required: true, Doc: "the steps", Fields: Spec{
				{Name: "calls", Type: Integer, Unit: "calls", Min: "0", Max: "9", Default: "1", Doc: "calls | per step"},
			}},
			{Name: "hours", Type: List, Unit: "share", MinItems: 2, MaxItems: 2, Elem: &Param{Type: Decimal, Min: "0", Max: "1"}, Required: true, Doc: "shares"},
		},
		Impl: testEvent{},
		Doc:  fullDoc(),
	}
	for _, e := range []Entry[EventKind]{steps, crash()} { // flood before crash: not name order
		if err := s.EventKinds.Register(e); err != nil {
			t.Fatal(err)
		}
	}

	sections := s.Catalog()
	var titles []string
	for _, sec := range sections {
		titles = append(titles, sec.Title)
	}
	want := "Components, Segment kinds, Segment trait models, Actions, Event kinds, Event timings, Objectives, Sensors, " +
		"Notice kinds, Ledger entry kinds, Offer effects, Part kinds, Array levels, Site kinds, Supplier kinds, Workload drivers"
	if got := strings.Join(titles, ", "); got != want {
		t.Fatalf("sections %q, want %q", got, want)
	}
	events := sections[4].Entries
	if len(events) != 2 || events[0].Name != "flood" || events[1].Name != "crash" {
		t.Fatalf("event kinds %+v, want flood then crash", events)
	}
	wantParams := []CatalogParam{
		{Name: "steps", Type: "list of blocks", Range: "at least 1 items", Required: true, Doc: "the steps"},
		{Name: "steps[].calls", Type: "integer", Unit: "calls", Range: "0 to 9", Default: "1", Doc: "calls | per step"},
		{Name: "hours", Type: "list of decimal", Unit: "share", Range: "exactly 2 items, each 0 to 1", Required: true, Doc: "shares"},
	}
	for i, p := range events[0].Params {
		if i >= len(wantParams) || p != wantParams[i] {
			t.Fatalf("params %+v, want %+v", events[0].Params, wantParams)
		}
	}
	if r := events[1].Params[0].Range; r != "one of: auto, manual" {
		t.Fatalf("enum range %q", r)
	}

	md := CatalogMarkdown(sections)
	for _, line := range []string{
		"## Event kinds", "### flood", "\nThe box stops.\n", "- **Teaches:** Only perceived failures count.",
		"- **When to use:** To show a failure.", "- **Typical values:** recover_after 25m.", "- **A player sees:** The box goes down.",
		"| `steps[].calls` | integer | calls | 0 to 9 | 1 | no | calls \\| per step |",
		"## Ledger entry kinds\n\nNo entry.",
	} {
		if !strings.Contains(md, line) {
			t.Errorf("the catalogue lacks %q:\n%s", line, md)
		}
	}
	if strings.Index(md, "### flood") > strings.Index(md, "### crash") {
		t.Errorf("flood is not before crash")
	}
}

// A segment kind's own defaults for its trait models' parameters show in
// its catalogue entry beside the model's, and only there.
//
// @test-link [[req_generated_references]]
// @test-link [[rule_segment_traits_are_models]]
func TestCatalogShowsKindParamDefaults(t *testing.T) {
	s := signalsSet(t, []ParamDefault{{Model: "delayed_signals", Param: "ticket_delay", Default: "10m"}})
	sections := s.Catalog()
	kinds := sections[1].Entries
	want := []CatalogTraitDefault{{Trait: TraitSignals, Model: "delayed_signals", Param: "ticket_delay", Default: "10m", ModelDefault: "30m"}}
	if len(kinds) != 1 || len(kinds[0].TraitDefaults) != 1 || kinds[0].TraitDefaults[0] != want[0] {
		t.Fatalf("kinds %+v, want trait defaults %+v", kinds, want)
	}
	for _, e := range sections[2].Entries {
		if e.TraitDefaults != nil {
			t.Errorf("model %s has trait defaults", e.Name)
		}
	}
	md := CatalogMarkdown(sections)
	if line := "| `signals` | `delayed_signals` | `ticket_delay` | 10m | 30m |"; !strings.Contains(md, line) {
		t.Errorf("the catalogue lacks %q:\n%s", line, md)
	}
}
