package registry

// @spec-link [[rule_registry_entry_contract]]

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/rng"
)

// The Go interfaces each registry's implementations satisfy: the methods
// through which the simulation calls the entries (W3-a). Every method that
// takes a parameter block p takes it as the scenario loader checked it,
// every default filled in; a method never fails on a checked block, and a
// missing or mistyped value there is a bug that panics.
// @spec-link [[api_registry_entry_interfaces]]
type (
	// Component is a box kind (`server`, `database`, `object_storage`).
	Component interface {
		// Box reads the box's parameters.
		Box(p Block) BoxSpec
		// Profile is what a box of the kind has to spend and how it sits
		// in a call tree: the validator and the flow read it, never the
		// kind's name.
		Profile() Profile
	}

	// SegmentKind is a kind of customer segment (`self_serve`). It lists the
	// traits a segment of its kind has, the models it accepts for each, and
	// its own defaults for some of those models' parameters, which Set's
	// TraitModel puts in place of the models' (MS v0.3 §7.5).
	SegmentKind interface {
		Traits() []TraitRule
		// Segment reads the segment's own parameters.
		Segment(p Block) SegmentSpec
	}

	// TraitModel is a model of one segment trait (`churn: linear_hazard`).
	// Each model also implements its trait's interface (ActivityModel,
	// JourneyModel, ...), which the completeness check requires.
	TraitModel interface {
		Trait() string
	}

	// Action is a player action on a box (`restart`, `resize`).
	Action interface {
		// Available is the action's precondition on the game state. By its
		// signature it reads nothing but whether the player's own restart
		// or resize is in progress on the target: a precondition may only
		// depend on what the player can see (MS §13.3).
		Available(ownActionInProgress bool) bool
		// Apply is the action's effect on the box at index box, in the
		// queue phase of the tick the action is stamped with. What the
		// parameters may be for this box is checked when the action is
		// submitted, not here.
		Apply(g Game, box int, p Block)
	}

	// EventKind is a scripted event's kind (`crash`). It declares what an
	// event of its kind acts on and the expect values it accepts, which
	// stage 3 checks (specification_event_target_kind).
	// @spec-link [[specification_event_target_kind]]
	EventKind interface {
		// Target is the kind of thing the event acts on.
		Target() TargetKind
		// Expects are the expect values the kind accepts.
		Expects() []string
		// Fire applies the event at its tick to its target, the target's
		// index within its kind's list (a box's among the boxes, a
		// segment's among the segments, -1 for TargetNone), and says
		// whether it had an effect.
		Fire(g Game, target int, p Block) (effect bool)
	}
	// OfferKind is an event kind that opens an offer (`opportunity`, MS v0.3
	// §8.1): the simulation reads the offer's terms from it at load, and its
	// Fire opens the offer through Game.OpenOffer.
	OfferKind interface {
		EventKind
		Offer(p Block) Offer
	}
	// ArrayAction is an action on a site box's disk array (`rebuild_array`):
	// the listing offers it on site boxes only, and its Available is given
	// whether the player's own rebuild or reinstall is in progress on the
	// box, in place of their restart or resize.
	ArrayAction interface {
		Action
		OnArray()
	}
	// OfferAction is an action that answers an open offer (`accept_offer`,
	// `decline_offer`) rather than acting on a box: its target is an offer
	// and its Apply is never called (specification_offer_answer_actions).
	// @spec-link [[specification_offer_answer_actions]]
	OfferAction interface {
		Action
		// Accepts reports whether the answer accepts the offer, else it
		// declines it.
		Accepts() bool
	}
	// PolicyAction is an action on a backup policy (`set_policy`, MS v0.5
	// §21.3) rather than on a box: its target is the policy's id, one the
	// player names, and its Apply is never called: the simulation creates,
	// changes or deletes the policy from the parameters.
	PolicyAction interface {
		Action
		// OnPolicy marks the action as acting on a policy.
		OnPolicy()
	}
	// PolicyRun is the policy action that runs the policy now (`backup`,
	// MS v0.5 §14.4) rather than setting it: it takes no parameter.
	PolicyRun interface {
		PolicyAction
		// RunsNow marks the action as running its policy now.
		RunsNow()
	}
	// HardwareAction is a player action on a site or a part, or on a box
	// with a precondition that reads the hardware (MS v0.4 §10;
	// api_hardware_action_entries). Its Action methods, a box action's,
	// are never called: the listing calls AvailableOn and the simulation
	// ApplyOn. An action with a ParamBy parameter needs hands: the
	// simulation resolves its doer, books the doer's cost and, for the
	// player from afar, starts the trip that applies it on arrival.
	// @spec-link [[api_hardware_action_entries]]
	HardwareAction interface {
		Action
		// Targets are the kinds of target the action takes, among
		// TargetBox, TargetSite and TargetPart.
		Targets() []TargetKind
		// AvailableOn is the action's precondition on the target of that
		// kind at index target (a box among the boxes, a site among the
		// sites, a part in the part list), read from what the player can
		// see.
		AvailableOn(v HardwareView, kind TargetKind, target int) bool
		// ApplyOn is the action's effect, at once, on its target: in the
		// queue phase of the tick it is stamped with or, by the player
		// from afar, at their arrival. What the parameters may be is
		// checked when the action is submitted, not here.
		ApplyOn(g Game, kind TargetKind, target int, p Block)
	}
	// TripAction is a hardware action on a site whose effect is the
	// player's trip there (`go_on_site`): its ApplyOn starts the trip
	// through Game.GoOnSite, and an accepted one counts as a trip under
	// way from its acceptance.
	TripAction interface {
		HardwareAction
		// Travels marks the action as the player's trip.
		Travels()
	}
	// TicketAction is a hardware action on a part whose effect is a repair
	// ticket with the part's supplier (`open_ticket`): the listing names
	// the supplier, the expected-by instant and its cost, included.
	TicketAction interface {
		HardwareAction
		// OpensTicket marks the action as opening a repair ticket.
		OpensTicket()
	}
	// ModelAction is a hardware action with a ParamModel parameter whose
	// values depend on its target (`order_part`, `swap_part`,
	// `install_part`; api_hardware_listing_options): the listing gives
	// them, and lists the action only when it has one. One with a ParamBy
	// parameter takes a spare of its model from its target's site, unless
	// HandsFree says the model needs no hands; one on a box or a site with
	// hands installs a part of its model there.
	ModelAction interface {
		HardwareAction
		// ModelChoices are the models the action may use on the target
		// now, in the hardware block's order.
		ModelChoices(v HardwareView, kind TargetKind, target int) []ModelChoice
		// HandsFree tells whether the action with these parameters needs
		// no doer, though it takes ParamBy: an internet line, which its
		// provider installs. ApplyOn then gets its parameters without
		// ParamBy.
		HandsFree(v HardwareView, p Block) bool
	}
	// HardwareView is what a hardware action's precondition reads: only
	// what the player can see, never a part's status.
	// @spec-link [[api_hardware_action_entries]]
	HardwareView interface {
		// PlayerSite is the site the player is on, −1 when elsewhere or
		// travelling (an accepted trip included).
		PlayerSite() int
		// Trip is the site the player is travelling to, and whether they
		// are (an accepted trip included).
		Trip() (site int, travelling bool)
		// Supplied tells whether the part has a supplier a repair ticket
		// may be opened with: what the scenario says, never its status.
		Supplied(part int) bool
		// TicketOpen tells whether a repair ticket on the part is not
		// closed yet.
		TicketOpen(part int) bool
		// SiteOf is the site of a target, its index among the sites: the
		// site itself, a part's site or its box's, a box's; −1 for a box
		// with no site.
		SiteOf(kind TargetKind, target int) int
		// Models are the scenario's hardware models, in the block's
		// order, as the shop marks them now.
		Models() []ModelFacts
		// Holds tells whether the site may hold a part of the model: never
		// network gear where the network is the landlord's.
		Holds(site int, model string) bool
		// PartModel is the id of the part's current model.
		PartModel(part int) string
		// Spares is how many spares of the model the site has for a new
		// action: those on its shelf less those the actions accepted for
		// this tick, or waiting for the player's arrival, will take.
		Spares(site int, model string) int64
		// Stock is the site's spares of the model plus those on order for
		// it: what the order limit counts.
		Stock(site int, model string) int64
		// Free is how many more parts of the part kind fit at the target,
		// a box (its power supplies) or a site (its switches, lines and
		// UPS): the most the kind allows there, less the parts there, the
		// lines subscribed there and not yet installed, and the installs
		// waiting for the player's arrival.
		Free(kind TargetKind, target int, partKind string) int
		// Awaiting tells whether an action on the target waits for the
		// player's arrival.
		Awaiting(kind TargetKind, target int) bool
	}
	// Effect is an offer effect (MS v0.3 §8.1), applied when its offer is
	// accepted (specification_offer_effects_registry).
	// @spec-link [[specification_offer_effects_registry]]
	Effect interface {
		// Apply applies the effect at the accepting tick, in the offer's
		// effect order, through the game's narrow surface.
		Apply(g EffectGame, p Block)
		// Text is the server's English sentence describing the effect,
		// from its checked parameters and the scenario's labels.
		Text(p Block, names Names) string
	}
	// PushEffect is an effect that starts a marketing push (`start_push`):
	// the simulation reads the push from it when it restores a push an
	// offer started, or starts one after a delay.
	// @spec-link [[specification_offer_effects_registry]]
	PushEffect interface {
		Effect
		Push(p Block) (segment string, push Push, delay time.Duration)
	}
	// PushKind is an event kind that starts a marketing push on its
	// segment (MS v0.3 §8.2): the simulation reads the push's parameters
	// from it at load, to announce the push ahead, and when it restores a
	// running push.
	PushKind interface {
		EventKind
		Push(p Block) Push
	}

	// EventTiming is how an event's ticks are set (`at`, `window`,
	// `background`, `when`).
	EventTiming interface {
		// Ticks are the event's ticks, fixed once at load, in time order:
		// one for at and window, the drawn occurrences for background,
		// none for a timing decided during the game (when). A timing that
		// draws takes its stream from in.Seed and in.ID.
		Ticks(in TimingInput) []int64
	}

	// Objective is a scenario objective (`survive`). The engine judges it
	// by its mode (specification_objective_mode); the kind says only
	// whether its figure holds.
	Objective interface {
		// Modes are the modes the kind takes and its default.
		Modes() ObjectiveModes
		// CashFloor is the threshold the ledger's cash checks test for an
		// objective judged on cash, and whether it is one: held during a
		// period, its failures come from the cash checks' result.
		CashFloor(p Block) (money.Amount, bool)
		// Holds reports whether the objective's figure holds on a
		// judgment's inputs.
		Holds(in ObjectiveInputs, p Block) bool
	}

	// Sensor is a source of observables on a box (`host_metrics_basic`).
	Sensor interface {
		// Observables are the names the sensor grants on its box.
		Observables() []string
		// Sample is one reading per observable, in that order, from the
		// box's sums over a minute.
		Sample(m BoxMinute) []Reading
	}
	// HardwareSensor is a sensor on a game's hardware (`hardware_health`):
	// on a box it grants nothing (its Observables are none and its Sample
	// gives none); it grants observables on each part, site box and site
	// of the sites it covers, read from their state at the moment.
	HardwareSensor interface {
		Sensor
		// HardwareObservables are the names it grants, each on a target
		// kind among TargetPart, TargetBox (a site box's array) and
		// TargetSite.
		HardwareObservables() []HardwareObservable
		// Read is the reading of the observable named name from the state,
		// in words, of what it watches: a part's working or failed, an
		// array's ok, degraded, rebuilding or lost, a site's power on,
		// battery or off.
		Read(name, state string) Reading
	}

	// LedgerEntryKind is a kind of ledger entry the engine writes. It
	// carries no behaviour: the ledger names it by a constant equal to its
	// name.
	LedgerEntryKind interface{}

	// PartKind is a kind of part (`disk`, `psu`, `switch`, `isp_line`,
	// `ups`, `support_contract`; MS v0.4 §7.3, §8.1). Its entry's
	// parameter specification is the kind's own fields, with their units
	// and ranges, against which a part model is checked. What failing
	// does is added by the change that builds it.
	// @spec-link [[specification_hardware_kind_registries]]
	PartKind interface {
		// Installed is where a part of the kind is installed, and how many.
		Installed() Installation
		// Terms is which of a part model's common fields the kind takes.
		Terms() PartTerms
	}

	// ArrayLevel is a level of a box's disk array (`single`, `raid1`,
	// `raid5`; MS v0.4 §6.3, §8.3). Its rebuild is added by the change that
	// builds it.
	// @spec-link [[specification_hardware_kind_registries]]
	ArrayLevel interface {
		// Disks is the number of disks an array of the level holds.
		Disks() Count
		// Tolerates is how many of an array's disks, of the level and that
		// many disks, may be failed with the array not lost.
		Tolerates(disks int) int
		// Reads is how many of an array's disks, of the level and that
		// many disks, a rebuild reads: one for a mirror, every other disk
		// for parity, none for a lone disk.
		Reads(disks int) int
	}

	// SiteKind is a kind of site (`office`, `shared`; MS v0.4 §6.1).
	// @spec-link [[specification_hardware_kind_registries]]
	SiteKind interface {
		// OwnsNetwork tells whether the site's switches and internet lines
		// are the company's own, or the landlord's.
		OwnsNetwork() bool
	}

	// SupplierKind is a kind of supplier (`landlord`, `isp`, `vendor`; MS
	// v0.4 §12.2). Its coverage and clock are added by the change that
	// builds the supplier interface.
	// @spec-link [[specification_hardware_kind_registries]]
	SupplierKind interface{}

	// WorkloadDriver is a workload driver (`scheduled`,
	// `per_active_customer`, `steady`; MS v0.5 §10): when and how much of a
	// workload arrives at its tree's first step.
	// @spec-link [[specification_scenario_workloads]]
	WorkloadDriver interface {
		// Arrivals builds the driver of a workload from its parameters.
		Arrivals(p Block) ArrivalRate
	}
)

// The workload drivers' names (MS v0.5 §10).
// @spec-link [[specification_scenario_workloads]]
const (
	DriverScheduled         = "scheduled"
	DriverPerActiveCustomer = "per_active_customer"
	DriverSteady            = "steady"
)

// ArrivalRate is a workload's driver, built from its parameters.
type ArrivalRate interface {
	// At is the workload's arrivals per second at its first step in the
	// tick starting at now, reading the segments through c.
	At(now time.Time, c SegmentReads) float64
}

// SegmentReads is what a workload driver reads of the customer segments,
// each named by its id: a segment not active reads 0.
type SegmentReads interface {
	// Activity is the segment's activity A_s(t) in the tick.
	Activity(segment string) float64
	// ActiveCustomers is N_s · A_s(t), its customers (its users, for a
	// contract segment) times its activity in the tick.
	ActiveCustomers(segment string) float64
}

// Count is an inclusive range of a number of things.
type Count struct{ Min, Max int }

// PartPlace is where a part of a kind is installed (MS v0.4 §8.1).
type PartPlace int

// The places.
const (
	PlaceArray PartPlace = iota + 1 // a box's array, as many as its level holds
	PlaceBox                        // a box
	PlaceSite                       // a site
	PlaceNone                       // not installed: a support contract a box names
)

var partPlaceNames = map[PartPlace]string{PlaceArray: "array", PlaceBox: "box", PlaceSite: "site", PlaceNone: "none"}

func (p PartPlace) String() string {
	if n, ok := partPlaceNames[p]; ok {
		return n
	}
	return fmt.Sprintf("PartPlace(%d)", int(p))
}

// Installation is where a part of a kind is installed, and how many of the
// kind one box or one site holds. Count is zero for PlaceArray, whose
// count is the array level's, and for PlaceNone.
type Installation struct {
	Place PartPlace
	Count Count
	// Housing tells that the part houses its box (a NAS's enclosure):
	// installed only in a site box whose kind is Profile.Housed, and only
	// in one that has none.
	Housing bool
}

// CurveUnit is what a kind's failure curve counts (MS v0.4 §7.3).
type CurveUnit int

// The curve units.
const (
	CurveNone    CurveUnit = iota + 1 // no curve: a support contract
	CurveAFR                          // bands of {from, afr}, percent per year
	CurvePerYear                      // bands of {from, per_year}, outages a year
)

var curveUnitNames = map[CurveUnit]string{CurveNone: "none", CurveAFR: "afr", CurvePerYear: "per_year"}

func (c CurveUnit) String() string {
	if n, ok := curveUnitNames[c]; ok {
		return n
	}
	return fmt.Sprintf("CurveUnit(%d)", int(c))
}

// PartTerms is which of a part model's common fields a kind takes (MS v0.4
// §7.3): the price at order or per month, a lead time, a service life, a
// failure curve and its unit, a provider.
type PartTerms struct {
	Monthly  bool // the price is per month, not at order
	LeadTime bool
	Life     bool
	Curve    CurveUnit
	Provider bool
}

// The trait interfaces: each trait model implements its trait's. The
// customers interfaces are customers' own; the registry defines no other.
type (
	// ActivityModel is a model of the activity trait.
	ActivityModel interface {
		TraitModel
		Activity(p Block) customers.Activity
	}
	// JourneyModel is a model of the journey trait: the segment's journeys,
	// in file order, are data the flow reads. A model of one journey
	// (`request_response`) gives one, of weight 1 and without an id.
	JourneyModel interface {
		TraitModel
		Journeys(p Block) []Journey
	}
	// SatisfactionModel is a model of the satisfaction trait. The second
	// value is the adequacy, the Apdex under which a minute counts as bad,
	// which the result and the validator read.
	SatisfactionModel interface {
		TraitModel
		Satisfaction(p Block) (customers.Satisfaction, float64)
	}
	// ChurnModel is a model of the churn trait.
	ChurnModel interface {
		TraitModel
		Churn(p Block) customers.Churn
	}
	// AcquisitionModel is a model of the acquisition trait.
	AcquisitionModel interface {
		TraitModel
		Acquisition(p Block) customers.Acquisition
	}
	// BillingModel is a model of the billing trait. It has no behaviour:
	// the monthly calendar is the ledger's.
	BillingModel interface {
		TraitModel
		Billing()
	}
	// RenewalModel is a model of the renewal trait (MS v0.3 §7): a contract
	// segment's accounts decide at the end of their term.
	RenewalModel interface {
		TraitModel
		Renewal(p Block) customers.Renewal
	}
	// SignalsModel is a model of the signals trait (MS v0.3 §7): how the
	// segment's customers make their grievances heard. `none` raises none.
	SignalsModel interface {
		TraitModel
		Signals()
	}
	// DelayedSignalsModel is a signals model whose customers raise tickets,
	// mentions and refund requests, each late (MS v0.3 §7.5): the
	// simulation runs its delay lines from the parameters it gives.
	DelayedSignalsModel interface {
		SignalsModel
		DelayedSignals(p Block) customers.SignalsParams
	}
	// AnniversaryModel is a billing model whose customers pay on their own
	// billing day, each month or each year (MS v0.3 §9.2): the ledger books
	// it, from the plan it gives for a segment's monthly price.
	AnniversaryModel interface {
		BillingModel
		Anniversary(p Block, pricePerMonth money.Amount) AnniversaryPlan
	}
)

// The parameter naming who does a repair needing hands, and its values, the
// doers, in the owner's order (MS v0.4 §9.2): the player, the site's
// remote hands, the site's contractor.
// @spec-link [[rule_who_acts_on_a_repair]]
const (
	ParamBy         = "by"
	DoerSelf        = "self"
	DoerRemoteHands = "remote_hands"
	DoerContractor  = "contractor"
)

// The parameters naming a hardware action's part model and its count
// (MS v0.4 §10).
const (
	ParamModel = "model"
	ParamCount = "count"
)

// ModelFacts is a hardware model as a hardware action's precondition
// reads it: its kind, where a part of its kind goes, whether it is kept as
// a spare or rented by the month, its shop mark now and, for a disk, its
// capacity.
type ModelFacts struct {
	ID, Kind string
	Place    PartPlace // PlaceSite, PlaceBox, PlaceArray, or PlaceNone for a support contract
	// Spare tells whether a part of the model is kept on a site's shelf:
	// installed somewhere, and not rented by the month.
	Spare bool
	// Monthly tells whether the model is rented by the month: an internet
	// line or a support contract.
	Monthly    bool
	Shown      bool  // marked shown in the shop now
	CapacityGB int64 // a disk's; 0 for any other kind
}

// ModelChoice is one model a hardware action may use on its target now:
// MaxCount is the most the action may take of it, for an action with a
// count (order_part), 0 otherwise.
type ModelChoice struct {
	Model    string
	MaxCount int64
}

// TargetKind is what an event kind acts on (specification_event_target_kind).
// @spec-link [[specification_event_target_kind]]
type TargetKind int

// The target kinds.
const (
	TargetBox     TargetKind = iota + 1 // a box, among the boxes
	TargetSegment                       // a segment, among the segments
	TargetNone                          // nothing: the event has no target
	TargetPart                          // a part, among the game's parts (its part list's order)
	TargetSite                          // a site, among the hardware block's sites
	TargetData                          // a data, written data.<id>, among the game's data (the boxes' order)
	TargetBackup                        // a backup target: a data (data.<id>) or a box's image (image.<box>), by the data's index, then the number of data plus the box's index
)

var targetKindNames = map[TargetKind]string{
	TargetBox: "box", TargetSegment: "segment", TargetNone: "none", TargetPart: "part", TargetSite: "site",
	TargetData: "data", TargetBackup: "backup target",
}

func (k TargetKind) String() string {
	if n, ok := targetKindNames[k]; ok {
		return n
	}
	return fmt.Sprintf("TargetKind(%d)", int(k))
}

// TimingInput is what an event timing sets an event's ticks from: the
// game's span, the event's id and the scenario's seed, the timing's
// instants (At for at, From and To for window) and its parameter block
// (background's).
type TimingInput struct {
	Seed       uint64
	ID         string // the event's id, which keys its streams
	Start, End time.Time
	At         time.Time
	From, To   time.Time
	Params     Block
}

// NewStream is the stream keyed key under the input's seed.
func (in TimingInput) NewStream(key string) *rng.Stream { return rng.New(in.Seed, key) }

// AnniversaryPlan is what an anniversary segment's customers pay.
type AnniversaryPlan struct {
	Yearly bool         // the period is a year, else a month
	Price  money.Amount // what a customer pays each period
	// MonthlyValue is what a customer counts in the MRR: the monthly price,
	// or with a year the period's price / 12, rounded down.
	MonthlyValue money.Amount
}

// implementsTrait reports whether a trait model implements its trait's
// interface. An unknown trait implements none.
func implementsTrait(m TraitModel) bool {
	switch m.Trait() {
	case TraitActivity:
		_, ok := m.(ActivityModel)
		return ok
	case TraitJourney:
		_, ok := m.(JourneyModel)
		return ok
	case TraitSatisfaction:
		_, ok := m.(SatisfactionModel)
		return ok
	case TraitChurn:
		_, ok := m.(ChurnModel)
		return ok
	case TraitAcquisition:
		_, ok := m.(AcquisitionModel)
		return ok
	case TraitBilling:
		_, ok := m.(BillingModel)
		return ok
	case TraitRenewal:
		_, ok := m.(RenewalModel)
		return ok
	case TraitSignals:
		_, ok := m.(SignalsModel)
		return ok
	}
	return false
}

// traitInterface names the interface a trait's models implement.
var traitInterface = map[string]string{
	TraitActivity:     "ActivityModel",
	TraitJourney:      "JourneyModel",
	TraitSatisfaction: "SatisfactionModel",
	TraitChurn:        "ChurnModel",
	TraitAcquisition:  "AcquisitionModel",
	TraitBilling:      "BillingModel",
	TraitRenewal:      "RenewalModel",
	TraitSignals:      "SignalsModel",
}

// BoxSpec is a box's component parameters. server and database differ only
// by their defaults; object storage has no memory and no boot.
type BoxSpec struct {
	BootTime         time.Duration // from restart, resize or out of memory to up
	BaseMemMB        int64         // memory used at idle
	MemPerInflightMB int64         // memory per request or query in flight
	MaxQueue         int64         // backlog beyond which requests are rejected
	LatencyMs        float64       // a fixed first-byte latency per call, using no capacity (object storage)
}

// Profile is a component's resource profile (MS v0.5 §11.1): the resources
// a box of its kind has, where a call tree may start at it and go on past
// it, and its sizes' default disk rates.
//
// @spec-link [[specification_component_resource_profile]]
type Profile struct {
	CPU    bool // a processor queue: a step there costs cpu_ms
	Memory bool // a memory model: a step there may cost mem_mb
	IO     bool // a disk I/O queue: a step there may cost io_ops and io_kb
	Space  bool // disk space: a step there may cost writes_kb
	Data   bool // it may declare the data it holds
	Caller bool // it calls other boxes: a call tree goes on past it
	Entry  bool // a customer journey may start at it
	// IOPS and MBs are a size's iops and mb_s when the size leaves them
	// out.
	IOPS, MBs int64
	// Housed tells that a box of the kind on a site stands in a housing
	// part (Installation.Housing: a NAS's enclosure), one, required.
	Housed bool
	// SiteDefaults are the defaults of some of the kind's parameters for a
	// box on a site, in place of the entry's (object storage's latency_ms:
	// 1 on a site, 20 in the cloud); nil for none.
	SiteDefaults map[string]string
}

// Clone is a copy of the profile that shares no memory with it.
func (p Profile) Clone() Profile {
	p.SiteDefaults = maps.Clone(p.SiteDefaults)
	return p
}

// SegmentSpec is a segment's own parameters.
type SegmentSpec struct {
	InitialCustomers int64
	PricePerMonth    money.Amount
	UTCOffset        int // minutes east of UTC
}

// AccountKind is a segment kind whose customers are accounts under
// contract (`contract`, MS v0.3 §7.3): it gives the accounts its
// parameters list, in file order.
type AccountKind interface {
	SegmentKind
	Accounts(p Block) []Account
}

// Account is one account of a contract segment, as the scenario gives it.
type Account struct {
	ID               string // unique in its segment
	Label            string
	Users            int64        // who make the traffic
	ContractValue    money.Amount // per year
	TermMonths       int64
	Started          time.Time // the current term's start
	Invoicing        string    // annual, quarterly or monthly
	PaymentTermsDays int64
}

// Journey is one of a segment's journeys: what each active customer asks
// of the boxes, which the flow reads, and how much it matters to them.
type Journey struct {
	ID                           string  // unique in its segment; empty for a model of one journey
	Label                        string  // empty for a model of one journey
	Weight                       float64 // how much the journey matters, w_j; 1 for a model of one journey
	RequestsPerCustomerPerSecond float64
	ApdexT                       time.Duration
	Timeout                      time.Duration
	Steps                        []JourneyStep
	// Requires is the index, among its segment's journeys, of the journey
	// it requires (MS v0.5 §9.1); -1 for none.
	Requires int
}

// JourneyStep is one box a request goes through: one step of a call tree,
// the steps in file order (MS v0.5 §7.1).
type JourneyStep struct {
	ID     string  // its name in its tree: the box id when the file gives none
	Caller int     // the index of the step that calls it; -1 for the first
	Box    string  // the box id
	CPUms  float64 // CPU time per call, in milliseconds; 0 at a kind without a processor
	Calls  int64   // calls per request
	// MemMB is the memory one call holds in flight, when OwnMem; otherwise
	// the box's mem_per_inflight_mb applies.
	MemMB    float64
	OwnMem   bool
	IOOps    float64 // disk I/O operations per call
	IOKB     float64 // the size of each, in KB
	WritesKB float64 // data added per admitted call, in KB
}

// The step fields the scenario loader keys its call tree checks on (MS
// v0.5 §7.1, §11.2).
const (
	StepBox      = "box"
	StepCPUms    = "cpu_ms"
	StepCalls    = "calls"
	StepID       = "id"
	StepFrom     = "from"
	StepMemMB    = "mem_mb"
	StepIOOps    = "io_ops"
	StepIOKB     = "io_kb"
	StepWritesKB = "writes_kb"
)

// StepFields is a call tree step's parameter specification, which a
// journey's steps and a workload's share. The fields v0.5 added come after
// the earlier ones and are left out of the canonical form at their
// default, so that an earlier step keeps its text (MS v0.5 §5).
//
// @spec-link [[specification_scenario_call_tree_types]]
// @spec-link [[specification_scenario_step_costs]]
func StepFields() Spec {
	return Spec{
		{Name: StepBox, Type: Identifier, Required: true, Doc: "The box this step calls."},
		{Name: StepCPUms, Type: Decimal, Unit: "ms", Min: "0.01", Max: "60000",
			Doc: "CPU time one call takes on the box: required at a kind with a processor, refused at one without."},
		{Name: StepCalls, Type: Integer, Unit: "calls", Min: "0", Max: "1000", Default: "1",
			Doc: "Calls to the box per call of the step that calls it."},
		{Name: StepID, Type: Identifier,
			Doc: "The step's name in its tree, unique there; its box id when absent, so a box appearing twice needs one."},
		{Name: StepFrom, Type: Identifier,
			Doc: "The id of the earlier step that makes this call; absent, the step just before it."},
		{Name: StepMemMB, Type: Decimal, Unit: "MB", Min: "0", Max: "65536",
			Doc: "Memory one call holds while in flight at the box; absent, the box's mem_per_inflight_mb."},
		{Name: StepIOOps, Type: Decimal, Unit: "operations", Min: "0", Max: "10000", Default: "0", OmitDefault: true,
			Doc: "Disk I/O operations per call, at a kind with a disk I/O queue."},
		{Name: StepIOKB, Type: Decimal, Unit: "KB", Min: "0.5", Max: "65536", Default: "16", OmitDefault: true,
			Doc: "The size of each I/O operation, at a kind with a disk I/O queue."},
		{Name: StepWritesKB, Type: Decimal, Unit: "KB", Min: "0", Max: "1048576", Default: "0", OmitDefault: true,
			Doc: "Data added per admitted call, at a kind with disk space."},
	}
}

// ReadSteps reads a checked call tree's steps, in file order: each step's
// id resolved (its box id when absent) and the index of the step calling
// it (the step named by from, else the one before it; -1 for the first).
func ReadSteps(blocks []Block) []JourneyStep {
	out := make([]JourneyStep, 0, len(blocks))
	for i, b := range blocks {
		st := JourneyStep{
			Box:      b[StepBox].Text,
			Caller:   i - 1,
			CPUms:    b[StepCPUms].Decimal,
			Calls:    b[StepCalls].Int,
			IOOps:    b[StepIOOps].Decimal,
			IOKB:     b[StepIOKB].Decimal,
			WritesKB: b[StepWritesKB].Decimal,
		}
		st.ID = st.Box
		if v, ok := b[StepID]; ok {
			st.ID = v.Text
		}
		if v, ok := b[StepMemMB]; ok {
			st.MemMB, st.OwnMem = v.Decimal, true
		}
		if v, ok := b[StepFrom]; ok {
			st.Caller = slices.IndexFunc(out, func(o JourneyStep) bool { return o.ID == v.Text })
		}
		out = append(out, st)
	}
	return out
}

// ObjectiveMode is how an objective is judged (MS v0.3 §10).
type ObjectiveMode int

// The modes. On and During are written in the file (on, during); WholeGame,
// Renewal and Push are a kind's fixed mode, which takes neither.
const (
	ModeOn        ObjectiveMode = iota + 1 // at an instant
	ModeDuring                             // held over a period
	ModeWholeGame                          // over the whole game, as survive
	ModeRenewal                            // at an account's renewal
	ModePush                               // over the marketing push it names, from its start to its end
)

var objectiveModeNames = map[ObjectiveMode]string{
	ModeOn: "on", ModeDuring: "during", ModeWholeGame: "whole_game", ModeRenewal: "renewal", ModePush: "push",
}

// Fixed reports whether the mode is a kind's fixed mode, which takes
// neither on nor during.
func (m ObjectiveMode) Fixed() bool {
	return m == ModeWholeGame || m == ModeRenewal || m == ModePush
}

func (m ObjectiveMode) String() string {
	if n, ok := objectiveModeNames[m]; ok {
		return n
	}
	return fmt.Sprintf("ObjectiveMode(%d)", int(m))
}

// The parameters on and during, which every objective kind taking them
// accepts in its params: block beside its own; a kind declares neither in
// its specification.
const (
	ParamOn     = "on"
	ParamDuring = "during"
)

// ObjectiveModes are the modes an objective kind takes: on and during, with
// Default ModeOn (on: end) or ModeDuring (during the whole game); or a fixed
// mode taking neither, Default ModeWholeGame, ModeRenewal or ModePush.
type ObjectiveModes struct {
	OnOrDuring bool
	Default    ObjectiveMode
	// OnFromStart: on: T is held as during [start, T), a count over the
	// period up to T (customers_lost_at_most).
	OnFromStart bool
}

// ObjectiveCounter is an objective that counts over its period: Count is
// its count since the start, and a judgment's Since its count at the
// period's first tick, taken before that tick ran.
type ObjectiveCounter interface {
	Count(in ObjectiveInputs, p Block) int64
}

// ModeParams are the parameters on and during as a kind taking them
// accepts them, documented with its default.
func (m ObjectiveModes) ModeParams() Spec {
	if !m.OnOrDuring {
		return nil
	}
	onDoc := "When it is judged: the state after the last tick before this instant, which may be the end. Not with during."
	if m.OnFromStart {
		onDoc = "The end of its period, which then runs from the start to this instant (it may be the end). Not with during."
	}
	duringDoc := "The period it is held over, {from, to}: judged at every minute's end and after every cash batch in [from, to), met if it held throughout. Not with on."
	if m.Default == ModeOn {
		onDoc += " By default, on the scenario's end."
	} else {
		duringDoc += " By default, the whole game."
	}
	return Spec{
		{Name: ParamOn, Type: Instant, Doc: onDoc},
		{Name: ParamDuring, Type: Period, Doc: duringDoc},
	}
}

// ObjectiveParams are an objective kind's parameters as a scenario writes
// them: its own, then on and during, which every kind accepts in the file
// (stage 3 refuses them on a kind taking neither).
func ObjectiveParams(e Entry[Objective]) Spec {
	return append(slices.Clip(e.Params),
		Param{Name: ParamOn, Type: Instant, Doc: "When it is judged."},
		Param{Name: ParamDuring, Type: Period, Doc: "The period it is held over."})
}

// RelativeObjectiveParams are ObjectiveParams for an objective an offer
// adds: its on and during may be offsets from the acceptance ("+30d").
func RelativeObjectiveParams(e Entry[Objective]) Spec {
	s := slices.Clone(ObjectiveParams(e))
	for i := range s {
		if s[i].Name == ParamOn || s[i].Name == ParamDuring {
			s[i].Relative = true
		}
	}
	return s
}

// ObjectiveInputs are what an objective is judged on, at one tick, on the
// state after it.
type ObjectiveInputs struct {
	Customers int64        // all segments
	MRR       money.Amount // all segments
	Balance   money.Amount
	Bankrupt  bool // the tick's cash checks found bankruptcy
	Segments  []ObjectiveSegment
	Renewals  []ObjectiveRenewal // the renewals decided at this tick, in the contract step's order
	// Since is, for an ObjectiveCounter, its count at its period's first
	// tick, taken before that tick ran: 0 for a period from the start.
	Since int64
	// Pushes are, for each marketing push an objective judged over a push
	// names, its prospects not won so far, in event file order.
	Pushes []ObjectivePush
	// Data are the data's tier figures: each data's id, its targets, the
	// losses settled that failed them and whether a loss is unsettled.
	Data []ObjectiveData
	// Final is set on the game's last tick: an unsettled loss then fails
	// the tier's objectives.
	Final bool
}

// ObjectiveData is one data's figures for the tier objectives (MS v0.5
// §18): its RPO and RTO targets (0 for none), whether a settled loss failed
// each, and whether a loss is still unsettled.
type ObjectiveData struct {
	ID                   string
	RPO, RTO             time.Duration
	RPOFailed, RTOFailed bool
	Unsettled            bool
}

// ObjectivePush is a marketing push's prospects not won, rounded down: the
// sum over its minutes of arrivals × conversion × (1 − q).
type ObjectivePush struct {
	Event  string // the marketing_push event's id
	NotWon int64
}

// Push is the push event's figures, and whether an objective names it.
func (in ObjectiveInputs) Push(event string) (ObjectivePush, bool) {
	for _, p := range in.Pushes {
		if p.Event == event {
			return p, true
		}
	}
	return ObjectivePush{}, false
}

// ObjectiveSegment is one segment's figures in a judgment's inputs.
type ObjectiveSegment struct {
	ID          string
	Customers   int64
	MRR         money.Amount
	LostUnhappy int64 // since the start: churn's, and accounts lost at renewal
	LostOther   int64
}

// ObjectiveRenewal is a contract account's renewal decided at a tick.
type ObjectiveRenewal struct {
	Segment, Account string
	Renewed          bool
}

// Segment is the segment id's figures, and whether it is one.
func (in ObjectiveInputs) Segment(id string) (ObjectiveSegment, bool) {
	for _, s := range in.Segments {
		if s.ID == id {
			return s, true
		}
	}
	return ObjectiveSegment{}, false
}

// BoxMinute is a box's sums over one minute's ticks, which a sensor samples.
type BoxMinute struct {
	Up          int64   // the ticks of the minute the box was up
	BusySum     float64 // the busy share, summed over those ticks
	MemShareSum float64 // memory ÷ RAM, summed over those ticks
}

// Reading is one observable's value for a minute: Data false is no data.
type Reading struct {
	Value int64
	Data  bool
}

// HardwareObservable is one observable a hardware sensor grants: its name,
// the suffix after its target's id, on every target of the kind.
type HardwareObservable struct {
	On   TargetKind
	Name string
}

// Push is a marketing push's parameters (MS v0.3 §8.2).
type Push struct {
	Prospects   int64         // how many come over the push
	Duration    time.Duration // over which they arrive, evenly
	VisitLength time.Duration // how long each trial visit lasts
	Conversion  float64       // the share who sign up if the service held up
	MinApdex    float64       // at or below this Apdex nobody signs up
	Announce    string        // AnnounceNone, AnnounceAtStart or AnnounceAhead
	Ahead       time.Duration // with AnnounceAhead: how long before the start
}

// Offer is an offer's terms (MS v0.3 §8.1).
type Offer struct {
	Category     string // OfferBusiness or OfferTech, a label
	Title        string
	Text         string        // the offer, in words
	Requirements string        // in words; empty for none
	AnswerWithin time.Duration // from its opening to its deadline
	Effects      []EffectValue // what accepting it does, in order
}

// The values of an offer's category.
const (
	OfferBusiness = "business"
	OfferTech     = "tech"
)

// The values of a push's announce.
const (
	AnnounceNone    = "none"
	AnnounceAtStart = "at_start"
	AnnounceAhead   = "ahead"
)

// Game is the surface through which an action or an event changes the game,
// implemented by the simulation. A box is addressed by its index in the
// scenario's order of boxes, a segment by its index in the scenario's order
// of segments. No customer, cash or hidden quantity is reachable through it.
//
// It is five named ports, so an entry can ask for only the one it needs
// (specification_sim_registry_ports): the boxes, the hardware, the data, the
// customers and the player. Its method set is the sum of theirs.
// @spec-link [[specification_sim_registry_ports]]
// @spec-link [[api_entry_state_access]]
type Game interface {
	BoxesPort
	HardwarePort
	DataPort
	CustomersPort
	PlayerPort
}

// BoxesPort is the boxes' port: the tick, a box's state and its change.
type BoxesPort interface {
	// Tick is the tick being processed.
	Tick() int64
	// BoxState is the box's state.
	BoxState(box int) BoxState
	// BoxSize is the box's current size id.
	BoxSize(box int) string
	// BootTime is the box's boot time, from its component's parameters.
	BootTime(box int) time.Duration
	// Change puts the box in c.To from the current tick: its backlog
	// dropped, every completion scheduled before it ignored, a return to up
	// c.For later when c.For is above 0, and for a resize, metered, billed
	// and brought up at c.Size.
	Change(box int, c BoxChange)
}

// CustomersPort is the customers' port: what an event or an effect does to
// the market.
type CustomersPort interface {
	// StartPush starts a marketing push on the segment from the current
	// tick (MS v0.3 §8.2).
	StartPush(segment int, p Push)
	// OpenOffer opens the offer of the event being fired at the current
	// tick (MS v0.3 §8.1).
	OpenOffer()
}

// HardwarePort is the hardware's port (api_hardware_game_surface): a part is
// its index in the game's part list. After each, in the same tick, the
// arrays, the boxes and the earliest pending hardware instant follow; none
// emits a notice.
type HardwarePort interface {
	// FailPart fails a working part at the current tick, its pending
	// failure dropped, and says so; a part already failed is left as it
	// is, false.
	FailPart(part int) (effect bool)
	// ReplacePart puts a new part of the model in the part's slot,
	// installed now, working, its generation one more and its failure
	// drawn from age 0; a disk swapped in is not in sync.
	ReplacePart(part int, model string)
	// RestorePart repairs the part in place: working, its generation one
	// more, its install instant kept and its failure drawn from its
	// current age.
	RestorePart(part int)
	// InstallPart adds a part of the model, with its id, at a place: a box
	// (PlaceBox, at its index among the boxes) or a site (PlaceSite, at
	// its index among the sites); installed now, generation 0, its failure
	// drawn from age 0. It returns the new part's index.
	InstallPart(id string, place PartPlace, at int, model string) (part int)
	// CutPower cuts the site's power from the current tick for the
	// duration, drawn by the simulation when it is a range, and says
	// whether it had an effect: a cut during a cut has one only when it
	// ends later (specification_site_power_state).
	CutPower(site int, d DurationRange) (effect bool)
	// OpenTicket opens a repair ticket on the part with its supplier at the
	// current tick, about recorded ("" for none), resolved on the
	// supplier's clock (specification_suppliers_and_tickets_state).
	OpenTicket(part int, about string)
	// OrderPart places an order of count parts of the model for the site
	// (specification_spares_and_orders_state): the shop's price × count
	// booked now, the parts on the site's shelf after the shop's lead
	// time, both read now.
	OrderPart(site int, model string, count int64)
	// SwapPart replaces the part (ReplacePart) by a spare of the model
	// taken from its site's shelf, done by the doer, with the notice
	// part_swapped.
	SwapPart(part int, model, by string)
	// InstallSpare installs a spare of the model, taken from the site's
	// shelf, at a place (InstallPart, under a new id): a box's power
	// supply bay or a site; done by the doer, with the notice
	// part_installed.
	InstallSpare(place PartPlace, at int, model, by string)
	// SubscribeLine subscribes an internet line of the model at the site:
	// its fee, the shop's price now, and its installation by the provider
	// after the shop's lead time, with the notice line_installed.
	SubscribeLine(site int, model string)
	// StartOutage starts a network outage at the site from the current
	// tick for the duration, drawn by the simulation when it is a range,
	// and says whether it had an effect: an outage during an outage has
	// one only when it ends later (specification_site_power_state).
	StartOutage(site int, d DurationRange) (effect bool)

	// ChangeModel sets, from the current tick, each field c gives on the
	// shop's model of that id (specification_shop_state); an order already
	// placed keeps its own price and delivery.
	ChangeModel(model string, c ModelChange)
}

// DataPort is the data's port: the data-loss events (MS v0.5 §17), each at
// the current tick.
type DataPort interface {
	// DeleteData loses the share of data k (an index among the game's
	// data) as an operator's mistake, the team told unless it is a slow
	// corruption (noticed false), and says whether it had an effect.
	DeleteData(data int, share float64, noticed bool) (effect bool)
	// Ransomware loses every data and every copy but those under an
	// object lock and the carried removable disks, and encrypts every
	// server and database box, and says whether it had an effect.
	Ransomware() (effect bool)
	// RegionOutage starts a cloud region's outage for the duration, drawn
	// by the simulation when it is a range; with dataLost their data and
	// copies are gone. It says whether it had an effect: an outage during
	// an outage has one only when it ends later or loses data.
	RegionOutage(d DurationRange, dataLost bool) (effect bool)
	// BreakBackup makes every policy on the backup target (TargetBackup's
	// index) make unusable copies that report success, from now; a second
	// one on the same target changes nothing, said false.
	BreakBackup(target int) (effect bool)
}

// PlayerPort is the player's port: the player's actions on a site box
// (MS v0.4 §10), each through the player's game only, and the player's trip.
type PlayerPort interface {
	// GoOnSite starts the player's trip to the site from the current tick:
	// its travel cost booked, the player elsewhere until the arrival, its
	// travel time later (specification_player_location_state).
	GoOnSite(site int)
	// Answers tells whether the box answers the player's restart: a box
	// with no site always; a site box with the player on its site, by
	// hand; from afar, when the player reaches it and it can answer,
	// powered, with a working power supply and its array not lost.
	Answers(box int) bool
	// ActionFailed fails the player's action being applied on the box,
	// with the reason (ReasonUnreachable, ...): nothing changes, and the
	// action_failed notice takes the place of action_started.
	ActionFailed(box int, reason string)
	// RebuildArray starts a rebuild of the box's array if a replaced
	// member awaits one, or its reinstall if it is lost and every failed
	// member is replaced; otherwise, or when the player cannot reach its
	// console, it fails with the reason.
	RebuildArray(box int)
	// Restore starts the restore the checked parameters p name, into the
	// box (a restore) or into p.into (a test), or fails the action with
	// the reason when what it needs changed since it was accepted
	// (MS v0.5 §15, §16).
	Restore(box int, p Block)
}

// RestoreAction is the action that restores a copy or a point in time of
// the data a box holds (`restore`, MS v0.5 §15): listed on a box that holds
// data, with its parameters' choices, and refused with the state's
// reasons when it is submitted.
type RestoreAction interface {
	RefusingAction
	// OnData marks the action as acting on the data a box holds.
	OnData()
}

// RefusingAction is a box action that refuses, when it is submitted, some
// parameters the listing offers but the state rules out (`resize` to a disk
// smaller than the box's data). Its refusal is the server's backstop: the
// action is not accepted.
type RefusingAction interface {
	Action
	// Refuse is the refusal of the parameters on the box, nil when they
	// are accepted.
	Refuse(v StateView, box int, p Block) *Refusal
}

// StateView is what a RefusingAction reads of the game.
type StateView interface {
	// BoxID is the box's id.
	BoxID(box int) string
	// DataGB is the disk the box's data uses now, in GB; 0 for a box that
	// holds none.
	DataGB(box int) float64
	// SizeDiskGB is the disk of the size, in GB.
	SizeDiskGB(size string) int64
	// CheckRestore is the refusal of a restore of the parameters p on
	// the box (MS v0.5 §15.1, §21.3), nil when it is accepted.
	CheckRestore(box int, p Block) *Refusal
	// RestoreRunning tells whether a restore, a test, an image restore or
	// a reinstall runs on the box.
	RestoreRunning(box int) bool
}

// RecoveryExcluded marks a box action that is not offered on an encrypted
// or restoring box, and that fails with the reason ReasonEncrypted or
// ReasonRestoring when it was queued before the box became so (`restart`
// and `resize`, MS v0.5 §15.5).
type RecoveryExcluded interface {
	Action
	// NotOnRecovery marks the action.
	NotOnRecovery()
}

// Refusal is an action's refusal: its code, the parameter it names, or,
// for a path that is none (target), its whole Path, and a message.
type Refusal struct {
	Code    string
	Param   string
	Path    string
	Message string
}

// The codes a RefusingAction refuses with.
const (
	// RefusalDiskTooSmall: a resize to a disk smaller than the data (MS
	// v0.5 §21.3).
	RefusalDiskTooSmall = "disk_too_small"
	// RefusalPolicyExists: a creation (create: true) on an id that has a
	// policy; RefusalTooManyPolicies: creating one past the policy cap
	// (MS v0.5 §21.3, path target).
	RefusalPolicyExists    = "policy_exists"
	RefusalTooManyPolicies = "too_many_policies"
	// The restore button's refusals (MS v0.5 §21.3): the box is not up, it
	// lacks the room, a restore or a test already runs there (also
	// rebuild_array's), v0.4's own work runs there.
	RefusalBoxDown        = "box_down"
	RefusalNoRoom         = "no_room"
	RefusalRestoreRunning = "restore_running"
	RefusalHardwareWork   = "hardware_work"
	// RefusalInvalidParams: parameters the action cannot take, with their
	// path (a policy action's unknown id, its delete beside a setting).
	RefusalInvalidParams = "invalid_params"
)

// The reasons an accepted action fails (action_failed's reason).
const (
	ReasonUnreachable   = "unreachable"
	ReasonNoReplacement = "no_replacement"
	ReasonArrayOK       = "array_ok"
	// ReasonCopyGone: the copy a restore names is gone when it applies.
	ReasonCopyGone = "copy_gone"
	// ReasonEncrypted and ReasonRestoring: a restart or a resize queued
	// when the box became encrypted or restoring (MS v0.5 §15.5).
	ReasonEncrypted = "encrypted"
	ReasonRestoring = "restoring"
)

// ModelChange is what a catalogue change sets on a model of the shop: each
// field nil, or empty for Shop, is left as it is.
// @spec-link [[specification_shop_state]]
type ModelChange struct {
	Price    *money.Amount
	LeadTime *time.Duration
	Shop     string // a shop mark, shown, more or hidden; empty for none
	Reason   *string
}

// EffectGame is the only way an offer effect changes the game
// (specification_offer_effects_registry), implemented by the simulation.
// Segments and boxes are named by their ids, which stage 3 checked.
// @spec-link [[specification_offer_effects_registry]]
type EffectGame interface {
	// BookOfferPayment books an offer_payment at once and runs the cash
	// checks at the accepting tick.
	BookOfferPayment(amount money.Amount)
	// AddExpense adds a recurring expense line after the others, first
	// paid at its next due date.
	AddExpense(line ExpenseLine)
	// ActivateSegment activates a segment declared active: false.
	ActivateSegment(segment string)
	// AddAccount adds an account to a contract segment, its term starting
	// at the next 00:00 UTC.
	AddAccount(segment string, a Account)
	// AddObjective adds an objective after the others, its offsets
	// resolved against the acceptance.
	AddObjective(o ObjectiveValue)
	// UnlockActions adds action kinds to the availability.
	UnlockActions(kinds []string)
	// UnlockSizes adds sizes to a box's resize list.
	UnlockSizes(box string, sizes []string)
	// UnlockModels marks the scenario's part models shown in the shop.
	UnlockModels(models []string)
	// StartPush starts a marketing push on a self-serve segment at the
	// accepting tick plus delay.
	StartPush(segment string, p Push, delay time.Duration)
}

// Names are the scenario's labels an effect's sentence names things by.
type Names interface {
	// Segment is the segment's label.
	Segment(id string) string
	// SegmentKind is the segment's kind.
	SegmentKind(id string) string
	// Box is the box's label.
	Box(id string) string
	// Account is the label of an account of a contract segment, from the
	// file or added by an offer, or its id when it has none.
	Account(segment, id string) string
	// StartingCustomers are the segment's customers at the start (its
	// accounts, for a contract segment; none for a segment declared
	// inactive), every segment's together for an empty id.
	StartingCustomers(segment string) int64
	// Model is the hardware model's label, or its id when the scenario has
	// no such model.
	Model(id string) string
}

// ExpenseLine is a recurring expense line (MS v0.3 §9.4).
type ExpenseLine struct {
	ID     string
	Label  string
	Amount money.Amount
	Due    string // first_of_month or last_working_day
}

// BoxState is a box's state (MS §7.5).
type BoxState int

// The box states.
const (
	BoxUp BoxState = iota + 1
	BoxDown
	BoxRestarting
	BoxResizing
	// BoxRestoring is appended: every earlier state keeps its code.
	BoxRestoring
)

var boxStateNames = map[BoxState]string{BoxUp: "up", BoxDown: "down", BoxRestarting: "restarting", BoxResizing: "resizing",
	BoxRestoring: "restoring"}

func (s BoxState) String() string {
	if n, ok := boxStateNames[s]; ok {
		return n
	}
	return fmt.Sprintf("BoxState(%d)", int(s))
}

// BoxChange is a change of a box's state.
type BoxChange struct {
	To   BoxState      // BoxDown, BoxRestarting or BoxResizing (never BoxRestoring: the restore puts it there)
	For  time.Duration // until the box is back up; 0: no scheduled return
	Size string        // for BoxResizing only, the new size id
}

// NoticeKind is a kind of notice the engine emits, as data: the names of
// its fields, in their order (entity_notice). Fields always come first,
// then any of Optional, in its order; or, when Variant is set, exactly
// Variant. An action_started has size for a resize, then up_at when the
// box is due up, as a reinstall's has; a billing notice of a game with
// day-level cash has invoice_payments after its revenue (MS v0.3 §11.1
// item 6), any other game's is v0.1's. It carries no method: the simulation names the kind by a
// constant equal to its entry's name.
type NoticeKind struct {
	Fields   []string
	Optional []string
	Variant  []string
}
