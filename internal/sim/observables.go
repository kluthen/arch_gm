package sim

// @spec-link [[specification_observable_names]]
// @spec-link [[api_game_reads]]
// @spec-link [[rule_observables_granted_by_sensors]]
// @spec-link [[rule_absent_data_is_data]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// Unit is an observable's unit.
type Unit uint8

// The units.
const (
	UnitPercent Unit = iota + 1 // an integer percent, in Value.Int
	UnitCount                   // an integer, in Value.Int
	UnitMoney                   // an amount in micro-units, in Value.Int
	UnitNumber                  // a float64, in Value.Float
)

var unitNames = map[Unit]string{UnitPercent: "percent", UnitCount: "count", UnitMoney: "money", UnitNumber: "number"}

func (u Unit) String() string {
	if n, ok := unitNames[u]; ok {
		return n
	}
	return fmt.Sprintf("Unit(%d)", int(u))
}

// GrantGame is the grant of a business observable: the game itself grants
// it. A technical observable's grant is its sensor's registry name; an
// omniscient-only observable has none.
const GrantGame = "game"

// ObservableInfo is one observable: its stable name, its unit and what
// grants it to the player view, empty for an omniscient-only observable.
type ObservableInfo struct {
	Name  string
	Unit  Unit
	Grant string
}

// Value is an observable's value: a reading in its unit, or no data (Data
// false). A percent, a count and money (in micro-units) are in Int, a
// number in Float.
type Value struct {
	Data  bool
	Int   int64
	Float float64
}

// obsKind is what an observable reads.
type obsKind uint8

const (
	obsCustomers obsKind = iota + 1
	obsSegCustomers
	obsMRR
	obsCash
	obsUnbilled
	obsSensor // a box's reading
	obsBacklog
	obsBoxCalls
	obsBoxAdmitted
	obsBoxUtilisation
	obsBoxBusy
	obsBoxResponse
	obsBoxInFlight
	obsBoxMem
	obsJourneyArrivals
	obsJourneyAdmittedShare
	obsJourneyResponseTime
	obsJourneyTickApdex
	obsJourneyTickErrorRate
	obsJourneyActivity
	obsJourneyApdex
	obsJourneyErrorRate
	obsSegSatisfaction
	obsSegBaseChurnAcc
	obsSegDissatisfactionChurnAcc
	obsSegAcquisitionAcc
	obsSegNotWon
	obsSegBadMinutes
	obsSegWon
	obsSegLostUnhappy
	obsSegLostOther
)

// observable is one observable and where its value lives: idx is a box's
// or a segment's index, at a reading's index in its box's readings.
type observable struct {
	info ObservableInfo
	kind obsKind
	idx  int
	at   int
}

type obsSuffix struct {
	suffix string
	unit   Unit
	kind   obsKind
}

// The omniscient-only observables, per box, of the journey and per
// segment, in their fixed order.
var (
	boxObservables = []obsSuffix{
		{"backlog", UnitNumber, obsBacklog}, {"calls", UnitNumber, obsBoxCalls},
		{"admitted_calls", UnitNumber, obsBoxAdmitted}, {"utilisation", UnitNumber, obsBoxUtilisation},
		{"busy", UnitNumber, obsBoxBusy}, {"response", UnitNumber, obsBoxResponse},
		{"in_flight", UnitNumber, obsBoxInFlight}, {"mem_mb", UnitNumber, obsBoxMem},
	}
	journeyObservables = []obsSuffix{
		{"arrivals", UnitNumber, obsJourneyArrivals}, {"admitted_share", UnitNumber, obsJourneyAdmittedShare},
		{"response_time", UnitNumber, obsJourneyResponseTime}, {"tick_apdex", UnitNumber, obsJourneyTickApdex},
		{"tick_error_rate", UnitNumber, obsJourneyTickErrorRate}, {"activity", UnitNumber, obsJourneyActivity},
		{"apdex", UnitNumber, obsJourneyApdex}, {"error_rate", UnitNumber, obsJourneyErrorRate},
	}
	segmentObservables = []obsSuffix{
		{"satisfaction", UnitNumber, obsSegSatisfaction},
		{"base_churn_accumulator", UnitNumber, obsSegBaseChurnAcc},
		{"dissatisfaction_churn_accumulator", UnitNumber, obsSegDissatisfactionChurnAcc},
		{"acquisition_accumulator", UnitNumber, obsSegAcquisitionAcc},
		{"not_won", UnitNumber, obsSegNotWon},
		{"bad_service_customer_minutes", UnitNumber, obsSegBadMinutes},
		{"won", UnitCount, obsSegWon}, {"lost_unhappy", UnitCount, obsSegLostUnhappy},
		{"lost_other", UnitCount, obsSegLostOther},
	}
)

// journeyPrefix names the journey's observables.
const journeyPrefix = "journey"

// buildObservables lists the game's observables in their fixed order: the
// business ones, granted by the game; each box's sensor observables,
// granted by their sensors; then the omniscient-only ones, without a
// grant. The sensors' readings are integer percents: v0.1's one sensor,
// host_metrics_basic, grants cpu and mem in percent.
func (g *Game) buildObservables() {
	add := func(name string, unit Unit, grant string, kind obsKind, idx, at int) {
		if _, dup := g.obsByName[name]; dup {
			panic(fmt.Sprintf("sim: observable %q named twice", name))
		}
		g.obsByName[name] = len(g.observables)
		g.observables = append(g.observables, observable{
			info: ObservableInfo{Name: name, Unit: unit, Grant: grant}, kind: kind, idx: idx, at: at,
		})
	}
	g.obsByName = map[string]int{}
	add("customers", UnitCount, GrantGame, obsCustomers, 0, 0)
	for i := range g.segments {
		add(g.segments[i].ID+".customers", UnitCount, GrantGame, obsSegCustomers, i, 0)
	}
	add("mrr", UnitMoney, GrantGame, obsMRR, 0, 0)
	add("cash", UnitMoney, GrantGame, obsCash, 0, 0)
	add("unbilled", UnitMoney, GrantGame, obsUnbilled, 0, 0)
	for i := range g.boxes {
		at := 0
		for _, s := range g.sensors {
			for _, name := range s.impl.Observables() {
				add(g.boxes[i].id+"."+name, UnitPercent, s.name, obsSensor, i, at)
				at++
			}
		}
	}
	for i := range g.boxes {
		for _, o := range boxObservables {
			add(g.boxes[i].id+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
	for _, o := range journeyObservables {
		add(journeyPrefix+"."+o.suffix, o.unit, "", o.kind, 0, 0)
	}
	for i := range g.segments {
		for _, o := range segmentObservables {
			add(g.segments[i].ID+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
}

// Observables lists the game's observables in their fixed order: a
// player observable has a grant, an omniscient-only one none.
func (g *Game) Observables() []ObservableInfo {
	out := make([]ObservableInfo, len(g.observables))
	for i := range g.observables {
		out[i] = g.observables[i].info
	}
	return out
}

// Lookup is the index in Observables of the observable named name.
func (g *Game) Lookup(name string) (int, bool) {
	i, ok := g.obsByName[name]
	return i, ok
}

// Value is observable i's value now, between two ticks.
func (g *Game) Value(i int) Value { return g.value(i, g.tick) }

// lastMinute is what the last minute's end left of the minute integrals
// for the journey's minute observables. It is an output, not state.
type lastMinute struct {
	ran       bool // a minute has ended since the game was built
	traffic   bool
	apdex     float64
	errorRate float64
}

func intValue(v int64) Value          { return Value{Data: true, Int: v} }
func moneyValue(a money.Amount) Value { return Value{Data: true, Int: int64(a)} }
func floatValue(f float64) Value      { return Value{Data: true, Float: f} }

// value is observable i's value once ticks 0 … at−1 have run.
func (g *Game) value(i int, at int64) Value {
	o := &g.observables[i]
	switch o.kind {
	case obsCustomers:
		return intValue(g.Customers())
	case obsSegCustomers:
		return intValue(g.segments[o.idx].Customers)
	case obsMRR:
		var mrr money.Amount
		for j := range g.segments {
			s := &g.segments[j]
			mrr += money.Amount(s.Customers) * s.spec.PricePerMonth
		}
		return moneyValue(mrr)
	case obsCash:
		return moneyValue(g.ledger.Balance())
	case obsUnbilled:
		return moneyValue(g.ledger.Unbilled(at))
	case obsSensor:
		r := g.boxes[o.idx].readings[o.at]
		return Value{Data: r.Data, Int: r.Value}
	case obsBacklog:
		return floatValue(g.boxes[o.idx].backlog)
	}
	if o.kind >= obsBoxCalls && o.kind <= obsBoxMem {
		return g.boxFlowValue(o)
	}
	if o.kind >= obsJourneyArrivals && o.kind <= obsJourneyErrorRate {
		return g.journeyValue(o.kind)
	}
	return g.segmentValue(o)
}

// boxFlowValue is a box's quantity from the last tick's flow: no data
// before a tick has run, and for a box on no step of the path.
func (g *Game) boxFlowValue(o *observable) Value {
	s := g.stepOf[o.idx]
	if !g.flowRan || s < 0 {
		return Value{}
	}
	b := &g.out.Boxes[s]
	switch o.kind {
	case obsBoxCalls:
		return floatValue(b.Arrivals)
	case obsBoxAdmitted:
		return floatValue(b.Admitted)
	case obsBoxUtilisation:
		return floatValue(b.Utilisation)
	case obsBoxBusy:
		return floatValue(b.Busy)
	case obsBoxResponse:
		return floatValue(b.Response)
	case obsBoxInFlight:
		return floatValue(b.InFlight)
	case obsBoxMem:
		return floatValue(b.Mem)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not a box's", o.kind))
}

// journeyValue is a journey quantity: the last tick's flow, no data before
// a tick has run, its Apdex and error rate no data in a tick without
// exposure; or the last minute's, no data before a minute has ended and
// for a minute without traffic.
func (g *Game) journeyValue(k obsKind) Value {
	if k == obsJourneyApdex || k == obsJourneyErrorRate {
		m := &g.lastMinute
		if !m.ran || !m.traffic {
			return Value{}
		}
		if k == obsJourneyApdex {
			return floatValue(m.apdex)
		}
		return floatValue(m.errorRate)
	}
	if !g.flowRan {
		return Value{}
	}
	switch k {
	case obsJourneyArrivals:
		return floatValue(g.out.Arrivals)
	case obsJourneyAdmittedShare:
		return floatValue(g.out.PAdmit)
	case obsJourneyResponseTime:
		return floatValue(g.out.RTot)
	case obsJourneyActivity:
		return floatValue(g.out.Activity)
	case obsJourneyTickApdex, obsJourneyTickErrorRate:
		if !g.out.Exposure {
			return Value{}
		}
		if k == obsJourneyTickApdex {
			return floatValue(g.out.Apdex)
		}
		return floatValue(g.out.ErrorRate)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not the journey's", k))
}

func (g *Game) segmentValue(o *observable) Value {
	s := &g.segments[o.idx]
	switch o.kind {
	case obsSegSatisfaction:
		return floatValue(s.Satisfaction)
	case obsSegBaseChurnAcc:
		return floatValue(s.BaseChurnAcc)
	case obsSegDissatisfactionChurnAcc:
		return floatValue(s.DissatisfactionChurnAcc)
	case obsSegAcquisitionAcc:
		return floatValue(s.AcquisitionAcc)
	case obsSegNotWon:
		return floatValue(s.NotWon)
	case obsSegBadMinutes:
		return floatValue(s.badMinutes)
	case obsSegWon:
		return intValue(s.Won)
	case obsSegLostUnhappy:
		return intValue(s.LostUnhappy)
	case obsSegLostOther:
		return intValue(s.LostOther)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not a segment's", o.kind))
}

// recordMinute keeps the minute integrals' Apdex and error rate before the
// minute layer empties them.
func (g *Game) recordMinute() {
	in := customers.MinuteInputs{E: g.minute.E, XE: g.minute.XE, Asum: g.minute.Asum}
	g.lastMinute = lastMinute{ran: true, traffic: in.HasTraffic()}
	if g.lastMinute.traffic {
		g.lastMinute.apdex = in.Apdex()
		g.lastMinute.errorRate = g.minute.ErrE / g.minute.E
	}
}

// SegmentStatus is one segment as a view shows it.
type SegmentStatus struct {
	ID            string
	Customers     int64
	PricePerMonth money.Amount
}

// Segments lists the segments, in scenario order.
func (g *Game) Segments() []SegmentStatus {
	out := make([]SegmentStatus, len(g.segments))
	for i := range g.segments {
		s := &g.segments[i]
		out[i] = SegmentStatus{ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth}
	}
	return out
}

// OwnAction is the player's own restart or resize in progress on a box.
type OwnAction struct {
	Kind string // restart or resize, the action's registry name
	Size string // the new size, for a resize
	UpAt int64  // the tick of its completion
}

// OwnAction is the player's own restart or resize in progress on box i,
// and false when there is none: never a crash, a recovery or an
// out-of-memory restart, which are no one's.
func (g *Game) OwnAction(i int) (OwnAction, bool) {
	b := &g.boxes[i]
	if !b.own {
		return OwnAction{}, false
	}
	switch b.state {
	case registry.BoxRestarting:
		return OwnAction{Kind: actionRestart, UpAt: b.pending}, true
	case registry.BoxResizing:
		return OwnAction{Kind: actionResize, Size: b.billed, UpAt: b.pending}, true
	}
	return OwnAction{}, false
}

// BoxStatus is a box's whole state, for the omniscient view.
type BoxStatus struct {
	State      registry.BoxState
	Size       string // the size it runs at
	BilledSize string // the size it is billed at: the new one from a resize's start
	Own        bool   // the player's own restart or resize is in progress
	Pending    int64  // the tick of its pending completion, −1 when none
}

// BoxStatus is box i's whole state.
func (g *Game) BoxStatus(i int) BoxStatus {
	b := &g.boxes[i]
	return BoxStatus{State: b.state, Size: b.size, BilledSize: b.billed, Own: b.own, Pending: b.pending}
}
