package registry

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
)

type testEvent struct{}

func (testEvent) Fire(Game, int, Block) bool { return false }
func (testEvent) Target() TargetKind         { return TargetBox }
func (testEvent) Expects() []string          { return []string{"felt"} }

type testKind struct{ traits []TraitRule }

func (k testKind) Traits() []TraitRule { return k.traits }

func (testKind) Segment(Block) SegmentSpec { return SegmentSpec{} }

// testModel is a model of any trait: it implements every trait's interface.
type testModel struct{ trait string }

func (m testModel) Trait() string                                      { return m.trait }
func (testModel) Activity(Block) customers.Activity                    { return nil }
func (testModel) Journeys(Block) []Journey                             { return nil }
func (testModel) Satisfaction(Block) (customers.Satisfaction, float64) { return nil, 0 }
func (testModel) Churn(Block) customers.Churn                          { return nil }
func (testModel) Acquisition(Block) customers.Acquisition              { return nil }
func (testModel) Billing()                                             {}
func (testModel) Renewal(Block) customers.Renewal                      { return nil }
func (testModel) Signals()                                             {}

func fullDoc() Doc {
	return Doc{
		Summary:       "The box stops.",
		Teaches:       "Only perceived failures count.",
		WhenToUse:     "To show a failure.",
		TypicalValues: "recover_after 25m.",
		PlayerSees:    "The box goes down.",
	}
}

func crash() Entry[EventKind] {
	return Entry[EventKind]{
		Name: "crash",
		Params: Spec{
			{Name: "recovery", Type: Enum, Values: []string{"auto", "manual"}, Required: true, Doc: "how it comes back"},
		},
		Impl: testEvent{},
		Doc:  fullDoc(),
	}
}

// @test-link [[module_registry]]
// @test-link [[rule_unknown_rejected_with_known_list]]
func TestLookupRefusesUnknownNameWithKnownList(t *testing.T) {
	r := New[EventKind]("event kind")
	for _, name := range []string{"flood", "crash"} {
		e := crash()
		e.Name = name
		if err := r.Register(e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.Lookup("crash")
	if err != nil || got.Name != "crash" {
		t.Fatalf("Lookup(crash) = %+v, %v", got, err)
	}
	_, err = r.Lookup("meteor")
	if err == nil {
		t.Fatal("Lookup(meteor): no error")
	}
	if want := `unknown event kind "meteor"; this engine knows: crash, flood`; err.Error() != want {
		t.Fatalf("error %q, want %q", err, want)
	}
	var u *UnknownError
	if !errors.As(err, &u) || u.What != "event kind" || u.Name != "meteor" || strings.Join(u.Known, ",") != "crash,flood" {
		t.Fatalf("UnknownError %+v", u)
	}
	if strings.Join(r.Names(), ",") != "crash,flood" {
		t.Fatalf("Names() = %v", r.Names())
	}
	_, err = New[Action]("action").Lookup("restart")
	if want := `unknown action "restart"; this engine knows: none`; err == nil || err.Error() != want {
		t.Fatalf("empty registry: %v, want %q", err, want)
	}
}

// @test-link [[module_registry]]
// @test-link [[rule_incompatible_change_means_new_entry]]
func TestRegisterRefusesReusedOrMalformedName(t *testing.T) {
	r := New[EventKind]("event kind")
	if err := r.Register(crash()); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(crash()); err == nil {
		t.Fatal("a second crash: no error")
	}
	for _, name := range []string{"", "Crash", "1crash", "crash-2", "crash 2"} {
		e := crash()
		e.Name = name
		if err := r.Register(e); err == nil {
			t.Errorf("name %q: no error", name)
		}
	}
	if got := len(r.Entries()); got != 1 {
		t.Fatalf("%d entries, want 1", got)
	}
}

// @test-link [[module_registry]]
// @test-link [[specification_hardware_kind_registries]]
func TestSetHasTheSixteenRegistries(t *testing.T) {
	s := NewSet()
	whats := []string{
		s.Components.What(), s.SegmentKinds.What(), s.TraitModels.What(), s.Actions.What(),
		s.EventKinds.What(), s.EventTimings.What(), s.Objectives.What(), s.Sensors.What(),
		s.NoticeKinds.What(), s.LedgerEntryKinds.What(), s.Effects.What(),
		s.PartKinds.What(), s.ArrayLevels.What(), s.SiteKinds.What(), s.SupplierKinds.What(),
		s.WorkloadDrivers.What(),
	}
	want := "component,segment kind,trait model,action,event kind,event timing,objective,sensor,notice kind,ledger entry kind,offer effect," +
		"part kind,array level,site kind,supplier kind,workload driver"
	if strings.Join(whats, ",") != want {
		t.Fatalf("registries %v", whats)
	}
	if err := s.CheckComplete(); err != nil {
		t.Fatalf("an empty set: %v", err)
	}
}

// @test-link [[module_registry]]
// @test-link [[rule_registry_entry_contract]]
func TestCompletenessCheckFailsOnAnyMissingPart(t *testing.T) {
	cases := map[string]func(e *Entry[EventKind]){
		"summary":        func(e *Entry[EventKind]) { e.Doc.Summary = "" },
		"teaches":        func(e *Entry[EventKind]) { e.Doc.Teaches = " " },
		"when to use":    func(e *Entry[EventKind]) { e.Doc.WhenToUse = "" },
		"typical values": func(e *Entry[EventKind]) { e.Doc.TypicalValues = "" },
		"player sees":    func(e *Entry[EventKind]) { e.Doc.PlayerSees = "\n" },
		"summary line":   func(e *Entry[EventKind]) { e.Doc.Summary = "One.\nTwo." },
		"parameters":     func(e *Entry[EventKind]) { e.Params = nil },
		"parameter doc":  func(e *Entry[EventKind]) { e.Params = Spec{{Name: "recovery", Type: Enum, Values: []string{"auto"}}} },
		"implementation": func(e *Entry[EventKind]) { e.Impl = nil },
	}
	for what, spoil := range cases {
		s := NewSet()
		e := crash()
		spoil(&e)
		if err := s.EventKinds.Register(e); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		err := s.CheckComplete()
		if err == nil {
			t.Errorf("missing %s: no error", what)
			continue
		}
		if !strings.Contains(err.Error(), `event kind "crash"`) {
			t.Errorf("missing %s: error %q does not name the entry", what, err)
		}
	}

	s := NewSet()
	none := crash()
	none.Params = NoParams
	if err := s.EventKinds.Register(none); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckComplete(); err != nil {
		t.Fatalf("an entry declaring no parameters: %v", err)
	}
}

func traitSet(t *testing.T, rules []TraitRule, models map[string]string) *Set {
	t.Helper()
	s := NewSet()
	if err := s.SegmentKinds.Register(Entry[SegmentKind]{
		Name: "self_serve", Params: NoParams, Impl: testKind{rules}, Doc: fullDoc(),
	}); err != nil {
		t.Fatal(err)
	}
	for name, trait := range models {
		if err := s.TraitModels.Register(Entry[TraitModel]{
			Name: name, Params: NoParams, Impl: testModel{trait}, Doc: fullDoc(),
		}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// @test-link [[module_registry]]
// @test-link [[rule_segment_traits_are_models]]
func TestSegmentKindAcceptsOnlyItsModels(t *testing.T) {
	s := traitSet(t, []TraitRule{
		{Trait: TraitActivity, Required: true, Models: []string{"weekly_table"}},
		{Trait: TraitChurn, Models: []string{"linear_hazard"}, Default: "linear_hazard"},
	}, map[string]string{
		"weekly_table": TraitActivity, "linear_hazard": TraitChurn, "peak_end_hazard": TraitChurn,
	})
	if err := s.CheckComplete(); err != nil {
		t.Fatal(err)
	}
	got, err := s.TraitModel("self_serve", TraitChurn, "linear_hazard")
	if err != nil || got.Name != "linear_hazard" {
		t.Fatalf("got %+v, %v", got, err)
	}
	// A model the engine has, but the kind does not accept.
	_, err = s.TraitModel("self_serve", TraitChurn, "peak_end_hazard")
	if want := `unknown churn model "peak_end_hazard"; this engine knows: linear_hazard`; err == nil || err.Error() != want {
		t.Fatalf("error %v, want %q", err, want)
	}
	_, err = s.TraitModel("self_serve", TraitBilling, "monthly_calendar")
	if want := `unknown self_serve trait "billing"; this engine knows: activity, churn`; err == nil || err.Error() != want {
		t.Fatalf("error %v, want %q", err, want)
	}
	_, err = s.TraitModel("contract", TraitChurn, "linear_hazard")
	if want := `unknown segment kind "contract"; this engine knows: self_serve`; err == nil || err.Error() != want {
		t.Fatalf("error %v, want %q", err, want)
	}
}

// @test-link [[module_registry]]
// @test-link [[rule_segment_traits_are_models]]
func TestCompletenessChecksTraitRules(t *testing.T) {
	models := map[string]string{"weekly_table": TraitActivity, "linear_hazard": TraitChurn}
	bad := map[string][]TraitRule{
		"no rules":           nil,
		"unknown trait":      {{Trait: "mood", Required: true, Models: []string{"weekly_table"}}},
		"no models":          {{Trait: TraitActivity, Required: true}},
		"unregistered model": {{Trait: TraitActivity, Required: true, Models: []string{"monthly_table"}}},
		"model of another":   {{Trait: TraitActivity, Required: true, Models: []string{"linear_hazard"}}},
		"default not listed": {{Trait: TraitChurn, Models: []string{"linear_hazard"}, Default: "weekly_table"}},
		"required default":   {{Trait: TraitChurn, Required: true, Models: []string{"linear_hazard"}, Default: "linear_hazard"}},
		"trait twice": {
			{Trait: TraitActivity, Required: true, Models: []string{"weekly_table"}},
			{Trait: TraitActivity, Required: true, Models: []string{"weekly_table"}},
		},
	}
	for what, rules := range bad {
		if err := traitSet(t, rules, models).CheckComplete(); err == nil {
			t.Errorf("%s: no error", what)
		}
	}
	unknownTrait := traitSet(t, []TraitRule{{Trait: TraitActivity, Required: true, Models: []string{"weekly_table"}}},
		map[string]string{"weekly_table": TraitActivity, "odd": "mood"})
	if err := unknownTrait.CheckComplete(); err == nil {
		t.Error("a model of an unknown trait: no error")
	}
}

// signalsSet has a kind whose signals trait takes delayed_signals with the
// kind's own defaults for some of its parameters.
func signalsSet(t *testing.T, defaults []ParamDefault) *Set {
	t.Helper()
	s := NewSet()
	if err := s.SegmentKinds.Register(Entry[SegmentKind]{Name: "contract", Params: NoParams, Doc: fullDoc(), Impl: testKind{[]TraitRule{
		{Trait: TraitSignals, Models: []string{"none", "delayed_signals"}, Default: "delayed_signals", ParamDefaults: defaults},
	}}}); err != nil {
		t.Fatal(err)
	}
	for _, m := range []Entry[TraitModel]{
		{Name: "none", Params: NoParams, Impl: testModel{TraitSignals}, Doc: fullDoc()},
		{Name: "delayed_signals", Impl: testModel{TraitSignals}, Doc: fullDoc(), Params: Spec{
			{Name: "ticket_delay", Type: Duration, Unit: "s", Min: "1m", Max: "24h", Default: "30m", Doc: "The delay."},
			{Name: "refund_share", Type: Decimal, Min: "0", Max: "1", Default: "0.5", Doc: "The share."},
			{Name: "hours", Type: List, Elem: &Param{Type: Integer}, Doc: "A list."},
		}},
	} {
		if err := s.TraitModels.Register(m); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// A segment kind's own defaults for a trait model's parameters take the
// model's place in the specification a segment of that kind reads, so they
// fill an omitted parameter and the range checks apply to them; the model's
// entry keeps its own; the completeness check refuses a default for a model
// the trait does not accept, an unknown parameter, one given twice, an empty
// one, one out of range, and one for a list.
//
// @test-link [[rule_segment_traits_are_models]]
// @test-link [[req_signals_without_monitoring]]
func TestKindParamDefaultsOverrideTheModels(t *testing.T) {
	s := signalsSet(t, []ParamDefault{
		{Model: "delayed_signals", Param: "ticket_delay", Default: "10m"},
		{Model: "delayed_signals", Param: "refund_share", Default: "0"},
	})
	if err := s.CheckComplete(); err != nil {
		t.Fatal(err)
	}
	m, err := s.TraitModel("contract", TraitSignals, "delayed_signals")
	if err != nil {
		t.Fatal(err)
	}
	b, errs := m.Params.Check(Raw{Kind: RawBlock, Fields: map[string]Raw{}})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if b["ticket_delay"].Duration != 10*time.Minute || b["refund_share"].Decimal != 0 {
		t.Errorf("block %+v, want the kind's ticket_delay 10m and refund_share 0", b)
	}
	own, _ := s.TraitModels.Lookup("delayed_signals")
	if own.Params[0].Default != "30m" || own.Params[1].Default != "0.5" {
		t.Errorf("the model's own defaults changed: %+v", own.Params)
	}

	bad := map[string]ParamDefault{
		"model not accepted": {Model: "peak_end", Param: "ticket_delay", Default: "10m"},
		"unknown parameter":  {Model: "delayed_signals", Param: "tickets", Default: "1"},
		"empty":              {Model: "delayed_signals", Param: "ticket_delay"},
		"out of range":       {Model: "delayed_signals", Param: "ticket_delay", Default: "30s"},
		"not its type":       {Model: "delayed_signals", Param: "refund_share", Default: "half"},
		"a list":             {Model: "delayed_signals", Param: "hours", Default: "1"},
	}
	for what, d := range bad {
		if err := signalsSet(t, []ParamDefault{d}).CheckComplete(); err == nil || !strings.Contains(err.Error(), `segment kind "contract": trait "signals"`) {
			t.Errorf("%s: error %v", what, err)
		}
	}
	twice := ParamDefault{Model: "delayed_signals", Param: "ticket_delay", Default: "10m"}
	if err := signalsSet(t, []ParamDefault{twice, twice}).CheckComplete(); err == nil || !strings.Contains(err.Error(), "given twice") {
		t.Errorf("twice: error %v", err)
	}
}

// The completeness check covers the four hardware registries as the others:
// an entry without its implementation fails it, naming the entry.
//
// @test-link [[module_registry]]
// @test-link [[specification_hardware_kind_registries]]
func TestCompletenessCoversTheHardwareRegistries(t *testing.T) {
	for what, register := range map[string]func(s *Set) error{
		`part kind "disk"`: func(s *Set) error {
			return s.PartKinds.Register(Entry[PartKind]{Name: "disk", Params: NoParams, Doc: fullDoc()})
		},
		`array level "raid1"`: func(s *Set) error {
			return s.ArrayLevels.Register(Entry[ArrayLevel]{Name: "raid1", Params: NoParams, Doc: fullDoc()})
		},
		`site kind "office"`: func(s *Set) error {
			return s.SiteKinds.Register(Entry[SiteKind]{Name: "office", Params: NoParams, Doc: fullDoc()})
		},
		`supplier kind "isp"`: func(s *Set) error {
			return s.SupplierKinds.Register(Entry[SupplierKind]{Name: "isp", Params: NoParams, Doc: fullDoc()})
		},
	} {
		s := NewSet()
		if err := register(s); err != nil {
			t.Fatal(err)
		}
		err := s.CheckComplete()
		if err == nil || !strings.Contains(err.Error(), what+": no implementation") {
			t.Errorf("%s without an implementation: error %v", what, err)
		}
	}
}

type testAction struct{}

func (testAction) Available(bool) bool    { return true }
func (testAction) Apply(Game, int, Block) {}

// An action's listing entries are named in words, never its id: an action
// without words, or with an underscore in any of them, fails the
// completeness check, naming it; a target kind's own words replace the
// default on that kind.
//
// @test-link [[module_registry]]
// @test-link [[entity_actions_listing]]
func TestActionWords(t *testing.T) {
	check := func(w Words) error {
		s := NewSet()
		if err := s.Actions.Register(Entry[Action]{Name: "install_part", Params: NoParams, Impl: testAction{}, Doc: fullDoc(), Words: w}); err != nil {
			t.Fatal(err)
		}
		return s.CheckComplete()
	}
	install := Words{Default: "Install a part in", On: map[TargetKind]string{TargetSite: "Install a part at"}}
	if err := check(install); err != nil {
		t.Fatalf("words given: %v", err)
	}
	for what, w := range map[string]Words{
		"none":                {},
		"blank":               {Default: " "},
		"an underscore":       {Default: "Install_part"},
		"a kind's underscore": {Default: "Install a part in", On: map[TargetKind]string{TargetSite: "Install_part at"}},
	} {
		if err := check(w); err == nil || !strings.Contains(err.Error(), `action "install_part"`) {
			t.Errorf("words %s: error %v", what, err)
		}
	}
	if got := install.For(TargetBox) + "; " + install.For(TargetSite); got != "Install a part in; Install a part at" {
		t.Errorf("the words on a box and a site: %q", got)
	}
}
