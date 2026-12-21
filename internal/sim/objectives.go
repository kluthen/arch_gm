package sim

// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_status]]
// @spec-link [[rule_objectives_added_by_offers]]
// @spec-link [[specification_offer_effects_registry]]
// @spec-link [[rule_objective_customers_lost_at_most]]
// @spec-link [[rule_objective_account_renews]]
// @spec-link [[specification_push_prospects_lost_count]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/sim/market"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/durability"
)

// The parameters a renewal objective names its account by.
const (
	paramSegment = "segment"
	paramAccount = "account"
)

// objectiveReads are the objectives' reads from outside sim, embedded with
// the packages' views.
type objectiveReads struct{ os *objectives }

// objectives are the game's objectives, the scenario's in file order then
// those the accepted offers added, and their judging.
type objectives struct {
	sc      *scenario.Scenario
	set     *registry.Set
	clock   clock
	now     *int64 // the game's tick
	book    *schedule
	market  market.View
	money   *books.Books
	durable *durability.Front

	list []objective
}

// objective is one scenario objective, its mode resolved to ticks
// (specification_objective_mode).
type objective struct {
	kind   string
	impl   registry.Objective
	params registry.Block
	mode   registry.ObjectiveMode
	// due is an on objective's tick: the last tick before its instant, or
	// tick 0. A during objective's period is the ticks from first to last,
	// last being the last tick before its to.
	due         int64
	first, last int64
	cash        bool // held during a period on the cash checks' result
	// counter is a kind counting over its period, and since its count at
	// the period's first tick, taken before that tick ran (0 for a period
	// from the start).
	counter registry.ObjectiveCounter
	since   int64
	// seg and acc are a renewal objective's segment and account, by index.
	seg, acc int
	// push is an objective judged over a push's event, by index; its
	// period, first to last, is the push's.
	push   int
	status ObjectiveStatus
}

func (os *objectives) build() error {
	for i, o := range os.sc.Objectives {
		ob, err := os.newObjective(o)
		if err != nil {
			return fmt.Errorf("sim: objective %d: %w", i, err)
		}
		os.list = append(os.list, ob)
	}
	return nil
}

// newObjective is a scenario objective, or one an offer adds, as the game
// judges it.
func (os *objectives) newObjective(o scenario.Objective) (objective, error) {
	e, err := os.set.Objectives.Lookup(o.Kind)
	if err != nil {
		return objective{}, err
	}
	ob := objective{kind: o.Kind, impl: e.Impl, params: o.Params, mode: o.Mode.Mode}
	ob.counter, _ = e.Impl.(registry.ObjectiveCounter)
	switch o.Mode.Mode {
	case registry.ModeOn:
		ob.due = max(os.clock.TicksTo(o.Mode.On)-1, 0)
	case registry.ModeDuring:
		// A period from the start to the start, judged on tick 0.
		ob.first = os.clock.TicksTo(o.Mode.From)
		ob.last = max(os.clock.TicksTo(o.Mode.To)-1, ob.first)
		_, ob.cash = e.Impl.CashFloor(o.Params)
	case registry.ModeWholeGame:
	case registry.ModeRenewal:
		var ok bool
		if ob.seg, ob.acc, ok = os.market.Accounts().AccountIndex(o.Params[paramSegment].Text, o.Params[paramAccount].Text); !ok {
			return objective{}, fmt.Errorf("no account %q in segment %q", o.Params[paramAccount].Text, o.Params[paramSegment].Text)
		}
	case registry.ModePush:
		var ok bool
		if ob.push, ok = os.book.index(o.Params[paramPush].Text); !ok {
			return objective{}, fmt.Errorf("no event %q", o.Params[paramPush].Text)
		}
		if os.book.Len() > 0 {
			// An offer's objective: the events have their ticks.
			os.pushPeriod(&ob)
		}
	default:
		return objective{}, fmt.Errorf("mode %v", o.Mode.Mode)
	}
	return ob, nil
}

// add adds the objective an accepted offer brings after the
// others, its offsets resolved against the acceptance (answered, a tick) and
// its mode resolved as at load. A keep cash objective held during a period
// joins the cash checks; a counting one whose period started by the
// acceptance takes its count then, unless decoding derives it.
func (os *objectives) add(ov registry.ObjectiveValue, answered int64, derive bool) {
	at := os.clock.Instant(answered)
	params := registry.Block{}
	for name, v := range ov.Params {
		params[name] = v.Resolved(at)
	}
	ent, err := os.set.Objectives.Lookup(ov.Kind)
	if err != nil {
		panic(fmt.Sprintf("sim: added objective: %v", err))
	}
	so := scenario.Objective{Kind: ov.Kind, Params: params, Mode: scenario.ResolveMode(ent.Impl.Modes(), params, os.sc.Start, os.sc.End)}
	ob, err := os.newObjective(so)
	if err != nil {
		panic(fmt.Sprintf("sim: added objective: %v", err))
	}
	if !derive && counting(&ob) && ob.first <= *os.now {
		ob.since = ob.counter.Count(*os.inputs(false), ob.params)
	}
	os.list = append(os.list, ob)
	if amount, ok := ob.impl.CashFloor(ob.params); ok && ob.cash {
		os.money.Ledger().AddCashObjective(ledger.CashObjective{Index: len(os.list) - 1, Amount: amount})
	}
}

// decided reports whether the renewal objective's renewal was decided at
// this tick.
func (os *objectives) decided(o *objective) bool {
	return os.market.Accounts().DecidedAt(o.seg, o.acc)
}

// sinceStep takes, before tick t runs, the count of each pending counting
// objective whose period starts at t, after the start.
func (os *objectives) sinceStep(t int64) {
	var in *registry.ObjectiveInputs
	for i := range os.list {
		o := &os.list[i]
		if o.counter == nil || o.mode != registry.ModeDuring || o.first != t || t == 0 || o.status != ObjectivePending {
			continue
		}
		if in == nil {
			in = os.inputs(false)
		}
		o.since = o.counter.Count(*in, o.params)
	}
}

// counting reports whether the objective keeps a count taken at its
// period's start: a counting kind's period starting after the start.
func counting(o *objective) bool {
	return o.counter != nil && o.mode == registry.ModeDuring && o.first > 0
}

// judgment is what a tick's checks judge the objectives on: the tick,
// whether it is the game's last, the cash checks' result and the inputs,
// read once, when the first objective is judged.
type judgment struct {
	tick           int64
	last, bankrupt bool
	cash           books.TickCash
	in             *registry.ObjectiveInputs
}

// judge judges objective i by its mode on the state after the tick, and
// returns the status it decides now: met or failed, or pending when it
// decides nothing (an objective already decided included).
func (os *objectives) judge(i int, j *judgment) ObjectiveStatus {
	o := &os.list[i]
	if o.status != ObjectivePending {
		return ObjectivePending
	}
	switch met, failed := os.verdict(o, i, j); {
	case met:
		o.status = ObjectiveMet
	case failed:
		o.status = ObjectiveFailed
	}
	return o.status
}

// verdict is what a tick decides of pending objective i by its mode: met,
// failed, or neither.
func (os *objectives) verdict(o *objective, i int, j *judgment) (met, failed bool) {
	t := j.tick
	switch o.mode {
	case registry.ModeOn:
		if t == o.due {
			met = os.holds(o, j)
			return met, !met
		}
	case registry.ModeDuring, registry.ModePush:
		return os.periodVerdict(o, i, j)
	case registry.ModeWholeGame:
		if j.cash.Checked || j.last {
			failed = !os.holds(o, j)
			return !failed && j.last, failed
		}
	case registry.ModeRenewal:
		if os.decided(o) {
			met = os.holds(o, j)
			return met, !met
		}
	}
	return false, false
}

// periodVerdict is verdict over a period, met at its last tick. Over a push,
// the period is the push's, its count moving only at a minute's end.
func (os *objectives) periodVerdict(o *objective, i int, j *judgment) (met, failed bool) {
	t := j.tick
	if t < o.first || t > o.last {
		return false, false
	}
	switch {
	case o.cash:
		failed = cashFailed(j.cash, i)
	case endsMinute(t) || j.cash.Checked || t == o.last:
		failed = !os.holds(o, j)
	}
	return !failed && t == o.last, failed
}

// cashFailed tells whether the cash checks failed objective i.
func cashFailed(cash books.TickCash, i int) bool {
	for _, f := range cash.Failures {
		if !f.Bankrupt && f.Objective == i {
			return true
		}
	}
	return false
}

// holds tells whether the objective holds on the judgment's inputs.
func (os *objectives) holds(o *objective, j *judgment) bool {
	if j.in == nil {
		j.in = os.inputs(j.bankrupt)
	}
	own := *j.in
	own.Since = o.since
	own.Final = j.last
	return o.impl.Holds(own, o.params)
}

// giveUp leaves the objectives still pending unresolved, the game having
// ended.
func (os *objectives) giveUp() {
	for i := range os.list {
		if os.list[i].status == ObjectivePending {
			os.list[i].status = ObjectiveUnresolved
		}
	}
}

// count is how many objectives the game has; kindOf is objective i's kind.
func (os *objectives) count() int { return len(os.list) }

func (os *objectives) kindOf(i int) string { return os.list[i].kind }

// setPushPeriods sets each push objective's period, once the events have
// their ticks.
func (os *objectives) setPushPeriods() {
	for i := range os.list {
		if o := &os.list[i]; o.mode == registry.ModePush {
			os.pushPeriod(o)
		}
	}
}

// cashFloors are the cash floors of the objectives held during a period, in
// file order.
func (os *objectives) cashFloors() []ledger.CashObjective {
	var floors []ledger.CashObjective
	for i, o := range os.list {
		if amount, ok := o.impl.CashFloor(o.params); ok && o.cash {
			floors = append(floors, ledger.CashObjective{Index: i, Amount: amount})
		}
	}
	return floors
}

// encodeStatuses writes the scenario's objectives' statuses, in file order.
func (os *objectives) encodeStatuses(e *encoder) {
	for i := range os.sc.Objectives {
		e.Byte(uint8(os.list[i].status))
	}
}

// decodeStatuses reads what encodeStatuses writes.
func (os *objectives) decodeStatuses(d *decoder) {
	for i := range os.sc.Objectives {
		os.list[i].status = ObjectiveStatus(d.Enum(uint8(ObjectiveUnresolved)+1, "objective status"))
	}
}

// sinceSection is the counts the counting objectives took at their
// period's start (specification_objective_mode), in index order: present
// when the scenario has an objective of a counting kind (its Counts, read
// from the registry at load) whose period starts after the start.
var sinceSection = &optionalSection{
	name: "objective counts",
	present: func(s *scenario.Scenario) bool {
		for _, o := range s.Objectives {
			if o.Counts && o.Mode.Mode == registry.ModeDuring && o.Mode.From.After(s.Start) {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.objectives.encodeSince(e) },
	decode: func(g *Game, d *decoder) { g.objectives.decodeSince(d) },
}

// encodeSince writes the counts taken at the periods' start.
func (os *objectives) encodeSince(e *encoder) {
	for i := range os.sc.Objectives {
		if o := &os.list[i]; counting(o) {
			e.Int(o.since)
		}
	}
}

// decodeSince reads what encodeSince writes.
func (os *objectives) decodeSince(d *decoder) {
	for i := range os.sc.Objectives {
		if o := &os.list[i]; counting(o) {
			o.since = d.Int()
			if o.since < 0 {
				d.Fail("objective %d: a count of %d", i, o.since)
			}
		}
	}
}

// pushPeriod sets an objective judged over a push to its push's ticks: from
// the event's tick to the minute's end that converts its last arrivals.
func (os *objectives) pushPeriod(o *objective) {
	start, end := os.book.pushSpan(o.push)
	o.first = start
	o.last = (end+secondsPerMinute-1)/secondsPerMinute*secondsPerMinute - 1
}

// PushPeriod is what an objective judged over a push tells of its push: its
// start and end instants (the end being when its last prospects arrive),
// and whether the player knows them, the push having been announced. ok is
// false for an objective of another mode.
type PushPeriod struct {
	Start, End time.Time
	Announced  bool
}

// ObjectivePush is objective i's push period, ok false when the objective
// is not judged over a push.
func (v objectiveReads) ObjectivePush(i int) (PushPeriod, bool) {
	os := v.os
	if i < 0 || i >= len(os.list) || os.list[i].mode != registry.ModePush {
		return PushPeriod{}, false
	}
	n := os.list[i].push
	start, end := os.book.pushSpan(n)
	return PushPeriod{Start: os.clock.Instant(start), End: os.clock.Instant(end), Announced: os.book.pushAnnounced(n, *os.now)}, true
}

// encodeAdded writes the objectives the accepted offers added:
// each status, and a counting one's count at its period's start.
func (os *objectives) encodeAdded(e *encoder) {
	for i := len(os.sc.Objectives); i < len(os.list); i++ {
		o := &os.list[i]
		e.Byte(uint8(o.status))
		if counting(o) {
			e.Int(o.since)
		}
	}
}

// decodeAdded reads the objectives the accepted offers added,
// once the offers' effects are derived.
func (os *objectives) decodeAdded(d *decoder) {
	for i := len(os.sc.Objectives); i < len(os.list); i++ {
		o := &os.list[i]
		o.status = ObjectiveStatus(d.Enum(uint8(ObjectiveUnresolved)+1, "objective status"))
		if counting(o) {
			if o.since = d.Int(); d.Err() == nil && o.since < 0 {
				d.Fail("objective %d: a count of %d", i, o.since)
			}
		}
	}
}

// ObjectiveTerms is an objective as it is judged: its kind, its parameter
// block (an added objective's offsets resolved at its acceptance) and the
// modes its kind takes.
type ObjectiveTerms struct {
	Kind   string
	Params registry.Block
	Modes  registry.ObjectiveModes
}

// ObjectiveTerms lists each objective's terms, the scenario's in file order
// then those offers added in acceptance order.
func (v objectiveReads) ObjectiveTerms() []ObjectiveTerms {
	out := make([]ObjectiveTerms, len(v.os.list))
	for i := range v.os.list {
		o := &v.os.list[i]
		out[i] = ObjectiveTerms{Kind: o.kind, Params: o.params, Modes: o.impl.Modes()}
	}
	return out
}

// Objectives lists each objective's status, in file order.
func (v objectiveReads) Objectives() []ObjectiveResult {
	out := make([]ObjectiveResult, len(v.os.list))
	for i := range v.os.list {
		out[i] = ObjectiveResult{Index: i, Kind: v.os.list[i].kind, Status: v.os.list[i].status}
	}
	return out
}

// inputs are a judgment's inputs on the state after the tick.
func (os *objectives) inputs(bankrupt bool) *registry.ObjectiveInputs {
	in := &registry.ObjectiveInputs{Balance: os.money.Ledger().Balance(), Bankrupt: bankrupt, Pushes: os.market.Pushes().ObjectivePushes(), Data: os.durable.Reads().ObjectiveData()}
	in.Renewals = os.market.Accounts().AppendDecided(in.Renewals)
	for i := range os.market.Segments().Len() {
		s := os.market.Segments().Seg(i)
		seg := registry.ObjectiveSegment{ID: s.ID(), Customers: s.State().Customers, MRR: s.MRR(), LostUnhappy: s.State().LostUnhappy, LostOther: s.State().LostOther}
		in.Customers += seg.Customers
		in.MRR += seg.MRR
		in.Segments = append(in.Segments, seg)
	}
	return in
}
