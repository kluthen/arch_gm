// Package registry is the registry framework (MS §10.5): every type a
// scenario can name is an entry in one of its registries, with its parameter
// specification, its implementation and its documentation, from which the
// scenario schema, the game master's catalogue and the player reference are
// generated. The framework holds no entry; the content package registers
// them, once, before any lookup: a registry is not safe for registering
// concurrently with lookups.
package registry

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Entry is one registry entry: a name unique in its registry and never
// reused with another meaning (an incompatible change is a new entry beside
// the old one), its parameter specification, its implementation, and its
// documentation.
// @spec-link [[rule_registry_entry_contract]]
type Entry[T any] struct {
	Name   string
	Params Spec // NoParams for an entry without parameters; nil is missing
	Impl   T
	Doc    Doc
	Words  Words // an action's words in its listing entries; none for other entries
}

// Words are how a listing entry names its action, before the target's
// label: "Rebuild array of" makes "Rebuild array of App server". On gives a
// target kind its own words where they differ: install_part's "Install a
// part at" on a site, "Install a part in" on a box. Words never hold an
// action's id: an action's are required, without an underscore.
type Words struct {
	Default string
	On      map[TargetKind]string
}

// For are the words naming the action on a target of kind k.
func (w Words) For(k TargetKind) string {
	if s, ok := w.On[k]; ok {
		return s
	}
	return w.Default
}

// missing lists what is wrong with an action's words.
func (w Words) missing() []error {
	var errs []error
	if strings.TrimSpace(w.Default) == "" {
		errs = append(errs, errors.New("no words for its listing entries"))
	}
	for _, s := range append([]string{w.Default}, sorted(slices.Collect(maps.Values(w.On)))...) {
		if strings.Contains(s, "_") {
			errs = append(errs, fmt.Errorf("its words %q hold an underscore", s))
		}
	}
	return errs
}

// Registry is a typed list of entries, looked up by name.
// @spec-link [[module_registry]]
type Registry[T any] struct {
	what    string // what an entry is, in an error: "event kind"
	entries map[string]Entry[T]
	order   []string // the names in registration order
}

// New makes an empty registry whose entries are called what ("event kind").
func New[T any](what string) *Registry[T] {
	return &Registry[T]{what: what, entries: map[string]Entry[T]{}}
}

// What is what the registry's entries are called.
func (r *Registry[T]) What() string { return r.what }

var entryNameSyntax = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Register adds an entry. A malformed name, or one already registered, is
// refused: a name is never reused.
// @spec-link [[rule_incompatible_change_means_new_entry]]
func (r *Registry[T]) Register(e Entry[T]) error {
	if !entryNameSyntax.MatchString(e.Name) {
		return fmt.Errorf("%s %q: the name is not snake_case", r.what, e.Name)
	}
	if _, dup := r.entries[e.Name]; dup {
		return fmt.Errorf("%s %q: already registered", r.what, e.Name)
	}
	r.entries[e.Name] = e
	r.order = append(r.order, e.Name)
	return nil
}

// Lookup returns the entry of that name, or an UnknownError listing every
// name the registry knows.
// @spec-link [[rule_unknown_rejected_with_known_list]]
func (r *Registry[T]) Lookup(name string) (Entry[T], error) {
	e, ok := r.entries[name]
	if !ok {
		return Entry[T]{}, &UnknownError{What: r.what, Name: name, Known: r.Names()}
	}
	return e, nil
}

// Names lists the names the registry knows, in order.
func (r *Registry[T]) Names() []string {
	return slices.Sorted(maps.Keys(r.entries))
}

// Entries lists the entries in name order.
func (r *Registry[T]) Entries() []Entry[T] {
	out := make([]Entry[T], 0, len(r.entries))
	for _, name := range r.Names() {
		out = append(out, r.entries[name])
	}
	return out
}

// Registered lists the entries in registration order, the order the
// catalogue gives them in.
func (r *Registry[T]) Registered() []Entry[T] {
	out := make([]Entry[T], 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.entries[name])
	}
	return out
}

// UnknownError is a name this engine does not know, with every name it does.
type UnknownError struct {
	What  string   // what was looked up: "event kind", "churn model", "parameter"
	Name  string   // the name asked for
	Known []string // what this engine knows, in order
}

// @spec-link [[rule_unknown_rejected_with_known_list]]
func (e *UnknownError) Error() string {
	known := "none"
	if len(e.Known) > 0 {
		known = strings.Join(e.Known, ", ")
	}
	return fmt.Sprintf("unknown %s %q; this engine knows: %s", e.What, e.Name, known)
}

// The segment traits (MS §10.5, "Segment traits are models").
const (
	TraitActivity     = "activity"
	TraitJourney      = "journey"
	TraitSatisfaction = "satisfaction"
	TraitChurn        = "churn"
	TraitAcquisition  = "acquisition"
	TraitBilling      = "billing"
	TraitRenewal      = "renewal" // MS v0.3 §7
	TraitSignals      = "signals" // MS v0.3 §7
)

// Traits lists the segment traits, v0.3's two after v0.1's.
var Traits = []string{TraitActivity, TraitJourney, TraitSatisfaction, TraitChurn, TraitAcquisition, TraitBilling, TraitRenewal, TraitSignals}

// TraitRule is what a segment kind says of one trait: whether a segment must
// name its model, the models it accepts, the model an omitted trait gets, and
// the kind's own defaults for some of those models' parameters.
type TraitRule struct {
	Trait         string
	Required      bool
	Models        []string
	Default       string         // an optional trait's model when omitted; empty for none
	ParamDefaults []ParamDefault // the kind's defaults, overriding the models' (MS v0.3 §7.5)
}

// ParamDefault is a segment kind's own default for one parameter of a trait
// model it accepts: it overrides the model's default in a segment of that
// kind, at load, before the range checks (MS v0.3 §7.5).
type ParamDefault struct {
	Model   string
	Param   string
	Default string // written as a Param's Default
}

// paramSpec is a model's parameter specification as a segment of the rule's
// kind sees it: the kind's defaults in place of the model's.
func (r TraitRule) paramSpec(model string, spec Spec) Spec {
	if !slices.ContainsFunc(r.ParamDefaults, func(d ParamDefault) bool { return d.Model == model }) {
		return spec
	}
	out := slices.Clone(spec)
	for _, d := range r.ParamDefaults {
		if i := slices.IndexFunc(out, func(p Param) bool { return p.Name == d.Param }); d.Model == model && i >= 0 {
			out[i].Default = d.Default // an unknown parameter is reported by the completeness check
		}
	}
	return out
}

// Set is the engine's sixteen registries (MS §10.5; the offer effects, MS
// v0.3 §8.1; the part kinds, array levels, site kinds and supplier kinds,
// MS v0.4 §6.1, §8.1, §8.3, §12.2; the workload drivers, MS v0.5 §10).
// @spec-link [[specification_hardware_kind_registries]]
type Set struct {
	Components       *Registry[Component]
	SegmentKinds     *Registry[SegmentKind]
	TraitModels      *Registry[TraitModel]
	Actions          *Registry[Action]
	EventKinds       *Registry[EventKind]
	EventTimings     *Registry[EventTiming]
	Objectives       *Registry[Objective]
	Sensors          *Registry[Sensor]
	NoticeKinds      *Registry[NoticeKind]
	LedgerEntryKinds *Registry[LedgerEntryKind]
	Effects          *Registry[Effect]
	PartKinds        *Registry[PartKind]
	ArrayLevels      *Registry[ArrayLevel]
	SiteKinds        *Registry[SiteKind]
	SupplierKinds    *Registry[SupplierKind]
	WorkloadDrivers  *Registry[WorkloadDriver]
}

// NewSet makes the sixteen registries, empty.
// @spec-link [[specification_hardware_kind_registries]]
func NewSet() *Set {
	return &Set{
		Components:       New[Component]("component"),
		SegmentKinds:     New[SegmentKind]("segment kind"),
		TraitModels:      New[TraitModel]("trait model"),
		Actions:          New[Action]("action"),
		EventKinds:       New[EventKind]("event kind"),
		EventTimings:     New[EventTiming]("event timing"),
		Objectives:       New[Objective]("objective"),
		Sensors:          New[Sensor]("sensor"),
		NoticeKinds:      New[NoticeKind]("notice kind"),
		LedgerEntryKinds: New[LedgerEntryKind]("ledger entry kind"),
		Effects:          New[Effect]("offer effect"),
		PartKinds:        New[PartKind]("part kind"),
		ArrayLevels:      New[ArrayLevel]("array level"),
		SiteKinds:        New[SiteKind]("site kind"),
		SupplierKinds:    New[SupplierKind]("supplier kind"),
		WorkloadDrivers:  New[WorkloadDriver]("workload driver"),
	}
}

// TraitModel returns the model a segment of that kind names for that trait,
// its parameter specification carrying the kind's own defaults, refusing a
// kind, a trait or a model the kind does not accept with the list of what it
// does.
// @spec-link [[rule_segment_traits_are_models]]
func (s *Set) TraitModel(kind, trait, model string) (Entry[TraitModel], error) {
	k, err := s.SegmentKinds.Lookup(kind)
	if err != nil {
		return Entry[TraitModel]{}, err
	}
	rules := k.Impl.Traits()
	i := slices.IndexFunc(rules, func(r TraitRule) bool { return r.Trait == trait })
	if i < 0 {
		var known []string
		for _, r := range rules {
			known = append(known, r.Trait)
		}
		slices.Sort(known)
		return Entry[TraitModel]{}, &UnknownError{What: kind + " trait", Name: trait, Known: known}
	}
	if !slices.Contains(rules[i].Models, model) {
		return Entry[TraitModel]{}, &UnknownError{What: trait + " model", Name: model, Known: sorted(rules[i].Models)}
	}
	e, err := s.TraitModels.Lookup(model)
	if err != nil {
		return Entry[TraitModel]{}, err
	}
	e.Params = rules[i].paramSpec(model, e.Params)
	return e, nil
}

// CheckComplete checks every registered entry of the sixteen registries: its
// parameter specification declared and valid, its implementation present,
// every documentation field written, an action's words too; and each segment kind's trait rules
// against the trait models, each of which implements its trait's interface.
// Any test can run it; it returns every problem.
// @spec-link [[module_registry]]
func (s *Set) CheckComplete() error {
	var errs []error
	errs = append(errs, checkEntries(s.Components)...)
	errs = append(errs, checkEntries(s.SegmentKinds)...)
	errs = append(errs, checkEntries(s.TraitModels)...)
	errs = append(errs, checkEntries(s.Actions)...)
	for _, e := range s.Actions.Entries() {
		for _, err := range e.Words.missing() {
			errs = append(errs, fmt.Errorf("%s %q: %w", s.Actions.what, e.Name, err))
		}
	}
	errs = append(errs, checkEntries(s.EventKinds)...)
	errs = append(errs, checkEntries(s.EventTimings)...)
	errs = append(errs, checkEntries(s.Objectives)...)
	errs = append(errs, checkEntries(s.Sensors)...)
	errs = append(errs, checkEntries(s.NoticeKinds)...)
	errs = append(errs, checkEntries(s.LedgerEntryKinds)...)
	errs = append(errs, checkEntries(s.Effects)...)
	errs = append(errs, checkEntries(s.PartKinds)...)
	errs = append(errs, checkEntries(s.ArrayLevels)...)
	errs = append(errs, checkEntries(s.SiteKinds)...)
	errs = append(errs, checkEntries(s.SupplierKinds)...)
	errs = append(errs, checkEntries(s.WorkloadDrivers)...)
	errs = append(errs, s.checkTraits()...)
	errs = append(errs, s.checkObjectiveModes()...)
	return errors.Join(errs...)
}

// checkObjectiveModes checks each objective kind's modes: on and during
// with the default on or during, or a fixed mode, whole_game, renewal or push;
// and that no kind declares on or during among its own parameters.
func (s *Set) checkObjectiveModes() []error {
	var errs []error
	for _, e := range s.Objectives.Entries() {
		if any(e.Impl) == nil {
			continue // reported by checkEntries
		}
		m := e.Impl.Modes()
		onOrDuring := m.Default == ModeOn || m.Default == ModeDuring
		fixed := m.Default.Fixed()
		if (m.OnOrDuring && !onOrDuring) || (!m.OnOrDuring && !fixed) {
			errs = append(errs, fmt.Errorf("objective %q: default mode %v with on and during %t", e.Name, m.Default, m.OnOrDuring))
		}
		for _, p := range e.Params {
			if p.Name == ParamOn || p.Name == ParamDuring {
				errs = append(errs, fmt.Errorf("objective %q: declares %s, which the engine gives every kind", e.Name, p.Name))
			}
		}
	}
	return errs
}

// @spec-link [[rule_registry_entry_contract]]
func checkEntries[T any](r *Registry[T]) []error {
	var errs []error
	for _, e := range r.Entries() {
		fail := func(err error) { errs = append(errs, fmt.Errorf("%s %q: %w", r.what, e.Name, err)) }
		if e.Params == nil {
			fail(errors.New("no parameter specification (NoParams for none)"))
		}
		for _, err := range e.Params.Validate() {
			fail(err)
		}
		if any(e.Impl) == nil {
			fail(errors.New("no implementation"))
		}
		for _, err := range e.Doc.missing() {
			fail(err)
		}
	}
	return errs
}

// @spec-link [[rule_segment_traits_are_models]]
func (s *Set) checkTraits() []error {
	var errs []error
	for _, m := range s.TraitModels.Entries() {
		switch {
		case m.Impl == nil:
			// reported by checkEntries
		case !slices.Contains(Traits, m.Impl.Trait()):
			errs = append(errs, fmt.Errorf("trait model %q: unknown trait %q", m.Name, m.Impl.Trait()))
		case !implementsTrait(m.Impl):
			errs = append(errs, fmt.Errorf("trait model %q: a %s model without the %s interface", m.Name, m.Impl.Trait(), traitInterface[m.Impl.Trait()]))
		}
	}
	for _, k := range s.SegmentKinds.Entries() {
		if k.Impl == nil {
			continue // reported by checkEntries
		}
		fail := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("segment kind %q: "+format, append([]any{k.Name}, args...)...))
		}
		rules := k.Impl.Traits()
		if len(rules) == 0 {
			fail("no traits")
		}
		seen := map[string]bool{}
		for _, r := range rules {
			if !slices.Contains(Traits, r.Trait) {
				fail("unknown trait %q", r.Trait)
				continue
			}
			if seen[r.Trait] {
				fail("trait %q listed twice", r.Trait)
			}
			seen[r.Trait] = true
			if len(r.Models) == 0 {
				fail("trait %q accepts no model", r.Trait)
			}
			for _, name := range r.Models {
				m, err := s.TraitModels.Lookup(name)
				switch {
				case err != nil:
					fail("trait %q: %v", r.Trait, err)
				case m.Impl != nil && m.Impl.Trait() != r.Trait:
					fail("trait %q accepts %q, a %s model", r.Trait, name, m.Impl.Trait())
				}
			}
			if r.Required && r.Default != "" {
				fail("trait %q: required, yet with a default model", r.Trait)
			}
			if r.Default != "" && !slices.Contains(r.Models, r.Default) {
				fail("trait %q: default model %q not among those accepted", r.Trait, r.Default)
			}
			errs = append(errs, s.checkParamDefaults(k.Name, r)...)
		}
	}
	return errs
}

// checkParamDefaults checks a kind's defaults for one trait's models: each
// for a model the trait accepts and a parameter it has, given once, and
// valid for that parameter, in its range.
func (s *Set) checkParamDefaults(kind string, r TraitRule) []error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("segment kind %q: trait %q: "+format, append([]any{kind, r.Trait}, args...)...))
	}
	seen := map[[2]string]bool{}
	for _, d := range r.ParamDefaults {
		key := [2]string{d.Model, d.Param}
		if seen[key] {
			fail("default for %s.%s given twice", d.Model, d.Param)
		}
		seen[key] = true
		if !slices.Contains(r.Models, d.Model) {
			fail("default for %s.%s: model %q not among those accepted", d.Model, d.Param, d.Model)
			continue
		}
		m, err := s.TraitModels.Lookup(d.Model)
		if err != nil {
			continue // reported with the models
		}
		i := slices.IndexFunc(m.Params, func(p Param) bool { return p.Name == d.Param })
		if i < 0 {
			fail("default for %s.%s: %v", d.Model, d.Param, &UnknownError{What: "parameter", Name: d.Param, Known: m.Params.names()})
			continue
		}
		if d.Default == "" {
			fail("default for %s.%s: empty", d.Model, d.Param)
			continue
		}
		p := m.Params[i]
		p.Default = d.Default
		for _, err := range p.validate(false) {
			fail("default for %s.%s: %v", d.Model, d.Param, err)
		}
	}
	return errs
}
