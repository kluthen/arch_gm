package scenario

// @spec-link [[req_scenario_structure]]
// @spec-link [[req_scenario_contract]]
// @spec-link [[rule_payroll_last_working_day]]
// @spec-link [[specification_scenario_caps]]

import (
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// Scenario is a loaded scenario (MS §10.4): every field in its engine type,
// every default filled in. Only the loader builds one, from a file that
// passed stages 1 to 3 of validation. Its fields follow the file's order,
// which is the canonical JSON's and the schema's.
// @spec-link [[entity_scenario]]
type Scenario struct {
	Format   string // always FormatName
	Version  int64  // always one of the versions this engine reads
	ID       string
	Title    string
	Seed     int64 // in [0, 2^53)
	Start    time.Time
	End      time.Time // exclusive
	Currency string    // an ISO 4217 code with two decimals; USD by default
	Briefing string    // shown to the player at start
	GMNotes  string    // never shown to the player

	Catalogue Catalogue
	// Hardware is the hardware block (MS v0.4 §7.4), nil when the file has
	// none.
	Hardware     *Hardware
	Architecture Architecture
	// Policies are the backup policies of the starting state (MS v0.5
	// §13), nil when the file has none.
	Policies []Policy
	// SettleAfter is how long after a data loss with no restore it is
	// settled (MS v0.5 §19); 0 for the default, DefaultSettleAfter.
	SettleAfter  time.Duration
	Customers    Customers
	Economy      Economy
	Availability Availability
	Objectives   []Objective
	Events       []Event
}

// Catalogue is what can be bought.
type Catalogue struct {
	Sizes []Size
}

// Size is a machine size a box of its component can have (MS §11.1), or an
// object storage offer (MS v0.5 §11.5): the latter has no vCPUs, memory,
// disk or monthly price, and a price per GB-month instead.
type Size struct {
	ID            string
	For           string // the component it is for: server, database, object_storage
	VCPU          int64
	RAMMB         int64
	DiskGB        int64
	PricePerMonth money.Amount
	// IOPS and MBs are its disk rates, its component's defaults filled in
	// when the file leaves them out; PriceGBMonth the price per GB-month of
	// an object storage size, 0 for another.
	IOPS         int64
	MBs          int64
	PriceGBMonth money.Amount
	// Shop and Reason are the shop's mark and its reason (MS v0.4 §11),
	// the mark empty when not given or given as shown (read as no mark),
	// the reason when not given: a size without a mark keeps v0.3's
	// behaviour.
	Shop   string
	Reason string
}

// Architecture is the map: boxes and the lines between them, the third
// parties outside the service and the workloads, the traffic that is not a
// customer journey (MS v0.5 §6, §10). ThirdParties and Workloads are empty,
// and not written, when the file has none.
type Architecture struct {
	Boxes        []Box
	Lines        []Line
	ThirdParties []ThirdParty
	Workloads    []Workload
}

// ThirdParty is a node outside the service whose traffic enters it through
// an inbound workload naming it as its source.
// @spec-link [[specification_scenario_third_parties]]
type ThirdParty struct {
	ID    string
	Label string
}

// Workload is traffic that is not a customer journey: a call tree and the
// driver saying when and how much of it arrives. Source is the third party
// it comes from, empty for internal traffic.
// @spec-link [[specification_scenario_workloads]]
type Workload struct {
	ID     string
	Label  string
	Steps  []registry.Block // checked against registry.StepFields
	Driver Driver
	Source string
}

// Driver is a workload's driver: its kind and the kind's parameters,
// defaults filled in (the registry's workload drivers).
// @spec-link [[specification_scenario_workloads]]
type Driver struct {
	Kind   string
	Params registry.Block
}

// Data is the data a database box holds: its id, named data.<id>
// wherever something refers to it, and its size at the start.
// @spec-link [[specification_scenario_box_data]]
type Data struct {
	ID string
	GB float64
	// Label is the name the player's view shows, the id when the file
	// gives none (MS v0.5 §11.3, D513).
	Label string
	// Targets is the data's tier: the RPO and RTO the business asks, each
	// 0 for none (MS v0.5 §18); HasTargets tells that the file gave a tier.
	Targets    Targets
	HasTargets bool
}

// Targets are a data's tier: its RPO and RTO targets.
type Targets struct {
	RPO, RTO time.Duration
}

// Box is a component in the architecture. Params is its component's
// parameter block, defaults filled in.
type Box struct {
	ID    string
	Kind  string // a component
	Label string
	Size  string // a catalogue size
	// Site is the site the box stands on, empty for a box rented in the
	// cloud; Hardware is then its hardware, nil otherwise (MS v0.4 §6.3).
	Site     string
	Hardware *BoxHardware
	Params   registry.Block
	// Data is the data the box holds, nil when it declares none.
	Data *Data
}

// BoxParams is the parameter specification of a box of the component: the
// entry's, with on a site its profile's site defaults in place of the
// entry's (object storage's latency_ms of 1 on a site, MS v0.5 §11.5), so
// that the loader fills them and the canonical JSON leaves them out there.
//
// @spec-link [[rule_object_storage_kind]]
// @spec-link [[specification_object_storage_component]]
func BoxParams(c registry.Entry[registry.Component], onSite bool) registry.Spec {
	if !onSite || c.Impl == nil || len(c.Impl.Profile().SiteDefaults) == 0 {
		return c.Params
	}
	defs := c.Impl.Profile().SiteDefaults
	out := slices.Clone(c.Params)
	for i := range out {
		if v, ok := defs[out[i].Name]; ok {
			out[i].Default = v
		}
	}
	return out
}

// Line connects a segment to a box, or two boxes; requests flow along it.
type Line struct {
	From string
	To   string
}

// Customers holds the customer segments and the company's reputation.
type Customers struct {
	Segments []Segment
	// Reputation is the block customers.reputation (MS v0.3 §7.4), every
	// default filled in; nil when the file has none, which plays as
	// ReputationDefaults.
	Reputation registry.Block
}

// Segment is a customer segment: its kind's parameters (initial_customers,
// price_per_month, utc_offset for self_serve) and one model per trait the
// kind lists, an omitted optional trait holding the kind's default model.
type Segment struct {
	ID    string
	Kind  string // a segment kind
	Label string
	// Active is false for a segment declared active: false (MS v0.3 §6.1):
	// it generates nothing until an offer activates it. True by default.
	Active bool
	Params registry.Block
	// Traits are in the order of registry.Traits (activity, journey,
	// satisfaction, churn, acquisition, billing, renewal, signals), one per
	// trait the kind lists.
	Traits []Trait
}

// The limits on a scenario's size (MS v0.3 §15.2) and the map's caps (MS
// v0.5 §6), each checked by stage 3 and named by its refusal. The caps are
// performance limits set from the benchmark, not format limits.
const (
	MaxSegments           = 16
	MaxEvents             = 64
	MaxObjectives         = 32
	MaxBoxes              = 64
	MaxJourneysPerSegment = 6  // from 12, by M3 (v0.5 chunk 17)
	MaxStepsPerTree       = 12 // from 16, by M3
	MaxWorkloads          = 32
	MaxThirdParties       = 16
	MaxPolicies           = registry.MaxPolicies // the one value the engine reads too
)

// Trait is a segment trait's model and its parameter block.
type Trait struct {
	Trait  string // activity, journey, ...
	Model  string
	Params registry.Block
}

// Economy is the company's money at the start.
type Economy struct {
	StartingCash      money.Amount
	Overdraft         money.Amount // "0.00" by default
	RecurringExpenses []Expense
}

// Expense is a recurring monthly expense.
type Expense struct {
	ID     string
	Label  string
	Amount money.Amount
	Due    string // DueFirstOfMonth (the default) or DueLastWorkingDay
}

// When a recurring expense is paid (MS v0.3 §9.4).
const (
	DueFirstOfMonth   = "first_of_month"   // on each 1st, for the month starting
	DueLastWorkingDay = "last_working_day" // on the month's last Monday to Friday, for the month
)

// ModelNoSignals is the signals model that raises none, the self_serve
// default (MS v0.3 §7): the canonical form leaves it out.
const ModelNoSignals = "none"

// BillingAnniversary is the billing model whose customers pay on their own
// date (MS v0.3 §9.2): a segment with it gives its scenario day-level cash.
// @spec-link [[rule_anniversary_billing]]
const BillingAnniversary = "anniversary"

// BillingContractInvoice is the contract segments' billing model, whose
// accounts pay invoices at their own dates (MS v0.3 §9.3): a segment with
// it gives its scenario day-level cash.
const BillingContractInvoice = "contract_invoice"

// DayLevelCash reports whether cash moves on days other than the 1st in the
// scenario's games (MS v0.3 §9.1): it has an anniversary or
// contract_invoice segment or a last_working_day expense line. Only such a
// scenario's games have a daily batch.
// @spec-link [[specification_daily_batch_queue_entry]]
func (s *Scenario) DayLevelCash() bool {
	for _, e := range s.Economy.RecurringExpenses {
		if e.Due == DueLastWorkingDay {
			return true
		}
	}
	payroll := false
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if x, ok := ev.Params["expense"]; ok && x.Type == registry.Record && x.Record["due"].Text == DueLastWorkingDay {
			payroll = true
		}
	})
	return payroll || s.Anniversary() || s.billedBy(BillingContractInvoice)
}

// Anniversary reports whether the scenario has a segment billed by the
// anniversary model.
func (s *Scenario) Anniversary() bool { return s.billedBy(BillingAnniversary) }

// CallTrees lists the scenario's call trees in the order the simulation
// first reaches their boxes in (MS v0.5 §7.4): each segment's journeys, in
// scenario then file order, then the workloads in file order, each tree's
// steps read with their callers.
func (s *Scenario) CallTrees() [][]registry.JourneyStep {
	var out [][]registry.JourneyStep
	for i, g := range s.Customers.Segments {
		for _, jn := range segmentJourneys(i, g) {
			out = append(out, registry.ReadSteps(jn.block[paramSteps].Blocks))
		}
	}
	for _, w := range s.Architecture.Workloads {
		out = append(out, registry.ReadSteps(w.Steps))
	}
	return out
}

// SegmentJourney is one of a segment's journeys as its lanes name it: its
// id and label, both empty for a segment's single journey (a model of one
// journey), and its call tree.
type SegmentJourney struct {
	ID    string
	Label string
	Steps []registry.JourneyStep
}

// SegmentJourneys lists segment i's journeys in file order, the order
// CallTrees gives their trees in.
func (s *Scenario) SegmentJourneys(i int) []SegmentJourney {
	var out []SegmentJourney
	for _, jn := range segmentJourneys(i, s.Customers.Segments[i]) {
		out = append(out, SegmentJourney{
			ID: jn.block["id"].Text, Label: jn.block["label"].Text,
			Steps: registry.ReadSteps(jn.block[paramSteps].Blocks),
		})
	}
	return out
}

// Requires reports whether a journey of the scenario requires another
// (MS v0.5 §9.1).
func (s *Scenario) Requires() bool {
	for i, g := range s.Customers.Segments {
		for _, jn := range segmentJourneys(i, g) {
			if _, ok := jn.block[paramRequires]; ok {
				return true
			}
		}
	}
	return false
}

// billedBy reports whether the scenario has a segment billed by model.
func (s *Scenario) billedBy(model string) bool {
	for _, g := range s.Customers.Segments {
		for _, t := range g.Traits {
			if t.Trait == registry.TraitBilling && t.Model == model {
				return true
			}
		}
	}
	return false
}

// Availability is what the player may do: the actions on the map, and the
// sizes each box may be resized to.
type Availability struct {
	Actions []string
	// Sizes is the file's box-to-sizes map, held in byte order of the box
	// ids so that nothing walking the value depends on map order.
	Sizes []BoxSizes
}

// BoxSizes is the sizes one box may have.
type BoxSizes struct {
	Box   string
	Sizes []string
}

// Objective is a condition the game is won or lost on. Params is its kind's
// parameter block, on and during included as written; Mode is resolved
// from them and the kind's default by stage 3, as is Counts: whether its
// kind counts over its period (a registry.ObjectiveCounter).
type Objective struct {
	Kind   string
	Params registry.Block
	Mode   ObjectiveMode
	Counts bool
}

// ObjectiveMode is an objective's resolved mode
// (specification_objective_mode): judged at On, or held over [From, To),
// the whole game being [start, end); or the kind's fixed mode.
type ObjectiveMode struct {
	Mode     registry.ObjectiveMode
	On       time.Time // ModeOn
	From, To time.Time // ModeDuring
}

// Event is a scripted event. Its kind says what its target is and which
// expect values it takes (specification_event_target_kind).
type Event struct {
	ID     string
	Kind   string // an event kind
	Target string // a box or a segment, by its kind; empty for a kind without target
	Timing Timing
	Params registry.Block
	Expect string // one of the values its kind accepts
}

// Timing is how an event's ticks are set: at a fixed instant, drawn in a
// window at load, drawn as background occurrences at load, or once a
// condition has held, during the game.
type Timing struct {
	Kind   string    // TimingAt, TimingWindow, TimingBackground or TimingWhen
	At     time.Time // with TimingAt
	Window Window    // with TimingWindow
	// Params is the timing's parameter block, defaults filled in: with
	// TimingBackground, mean_interval, from, to and max; with TimingWhen,
	// observable, op, value and for.
	Params registry.Block
	// Delay is, with TimingWhen, the time from the minute's end at which
	// the condition has held for for to the event's tick; 0 by default.
	Delay time.Duration
}

// Window is a windowed event's span, both ends included.
type Window struct {
	From time.Time
	To   time.Time
}

// The event timings the format has a shape for (MS §11.4).
const (
	TimingAt         = "at"
	TimingWindow     = "window"
	TimingBackground = "background"
	TimingWhen       = "when"
)

// TimingDelay is the field beside when that delays a conditional event.
const TimingDelay = "delay"

// The limit on background occurrences, drawn, in all (MS v0.3 §15.2).
const MaxBackgroundOccurrences = 1000

// TimingInputOf is what the event's timing sets its ticks from, under the
// scenario's seed and span.
func TimingInputOf(s *Scenario, e Event) registry.TimingInput {
	return registry.TimingInput{
		Seed: uint64(s.Seed), ID: e.ID, Start: s.Start, End: s.End,
		At: e.Timing.At, From: e.Timing.Window.From, To: e.Timing.Window.To, Params: e.Timing.Params,
	}
}
