package sim

// @spec-link [[specification_observable_names]]
// @spec-link [[specification_signal_observables]]
// @spec-link [[rule_signals_are_business_observables]]
// @spec-link [[rule_alert_conditions_on_signals]]
// @spec-link [[specification_added_observable_names]]
// @spec-link [[api_game_reads]]
// @spec-link [[rule_observables_granted_by_sensors]]
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[rule_omniscient_customer_observables]]
// @spec-link [[specification_v03_stream_additions]]

import (
	"fmt"
	"slices"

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

// DiskMetric is the disk gauge's short name among a box's metrics, after the
// box's id: produced by the disk model, not sampled by the sensor.
const DiskMetric = "disk"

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
	obsSegMRR
	obsSegJourneyApdex
	obsSegJourneyRate
	obsSegJourneyErrorRate
	obsSegRemembered
	obsSegWorst
	obsSegGrievances
	obsReputation
	obsSegTickets
	obsSocial
	obsHardware // a hardware sensor's: at is its index among the game's hwObservables
	obsSegJourneyBlocked
	obsWorkloadRate
	obsWorkloadSuccess
	obsThirdPartyLost
	obsDisk // a data-holding box's disk gauge (disk.go)
)

// observable is one observable and where its value lives: idx is a box's
// or a segment's index, at a reading's index in its box's readings or a
// journey's in its segment's. seg is the segment whose business
// observable it is, −1 for any other: out of the player view while that
// segment is not active.
type observable struct {
	info ObservableInfo
	kind obsKind
	idx  int
	at   int
	seg  int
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
	// v0.3's, per segment: the remembered satisfaction and its memories.
	memoryObservables = []obsSuffix{
		{"remembered", UnitNumber, obsSegRemembered}, {"worst", UnitNumber, obsSegWorst},
		{"grievances", UnitNumber, obsSegGrievances},
	}
)

// journeyPrefix names the journey's observables.
const journeyPrefix = "journey"

// observableSocial is the company's mentions of the last 60 minutes, a
// reserved identifier.
const observableSocial = "social"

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
			info: ObservableInfo{Name: name, Unit: unit, Grant: grant}, kind: kind, idx: idx, at: at, seg: -1,
		})
	}
	g.obsByName = map[string]int{}
	add("customers", UnitCount, GrantGame, obsCustomers, 0, 0)
	for i := range g.market.segments {
		add(g.market.segments[i].ID+".customers", UnitCount, GrantGame, obsSegCustomers, i, 0)
		g.observables[len(g.observables)-1].seg = i
	}
	add("mrr", UnitMoney, GrantGame, obsMRR, 0, 0)
	add("cash", UnitMoney, GrantGame, obsCash, 0, 0)
	add("unbilled", UnitMoney, GrantGame, obsUnbilled, 0, 0)
	for i := range g.fleet.boxes {
		at := 0
		// Object storage has no CPU queue and no memory model: no <box>.cpu
		// and no <box>.mem (MS v0.5 §11.5, §21.1, D529); its internal
		// readings are kept, and at counts them.
		hasHostMetrics := g.fleet.boxes[i].prof.CPU
		for _, s := range g.fleet.sensors {
			for _, name := range s.impl.Observables() {
				if hasHostMetrics {
					add(g.fleet.boxes[i].id+"."+name, UnitPercent, s.name, obsSensor, i, at)
				}
				at++
			}
		}
	}
	for i := range g.fleet.boxes {
		for _, o := range boxObservables {
			add(g.fleet.boxes[i].id+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
	// journey.* exist for one segment with one journey only.
	if len(g.market.segments) == 1 && len(g.market.segments[0].journeys) == 1 {
		for _, o := range journeyObservables {
			add(journeyPrefix+"."+o.suffix, o.unit, "", o.kind, 0, 0)
		}
	}
	for i := range g.market.segments {
		for _, o := range segmentObservables {
			add(g.market.segments[i].ID+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
	// v0.3's names, after every existing one
	// (specification_added_observable_names).
	for i := range g.market.segments {
		add(g.market.segments[i].ID+".mrr", UnitMoney, GrantGame, obsSegMRR, i, 0)
		g.observables[len(g.observables)-1].seg = i
	}
	for i := range g.market.segments {
		s := &g.market.segments[i]
		if !s.mix {
			continue
		}
		for k, j := range s.journeys {
			prefix := s.ID + "." + j.id + "."
			add(prefix+"apdex", UnitNumber, "", obsSegJourneyApdex, i, k)
			add(prefix+"rate", UnitNumber, "", obsSegJourneyRate, i, k)
			add(prefix+"error_rate", UnitNumber, "", obsSegJourneyErrorRate, i, k)
		}
	}
	for i := range g.market.segments {
		for _, o := range memoryObservables {
			add(g.market.segments[i].ID+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
	add("reputation", UnitNumber, "", obsReputation, 0, 0)
	// The signals, business figures (specification_signal_observables).
	for i := range g.market.segments {
		add(g.market.segments[i].ID+".tickets", UnitCount, GrantGame, obsSegTickets, i, 0)
		g.observables[len(g.observables)-1].seg = i
	}
	add(observableSocial, UnitCount, GrantGame, obsSocial, 0, 0)
	g.addHardwareObservables(add)
	// v0.5's: each journey that requires another, its requests blocked in
	// the last minute (MS v0.5 §9.1).
	for i := range g.market.segments {
		s := &g.market.segments[i]
		for k, j := range s.journeys {
			if j.requires >= 0 {
				add(s.ID+"."+j.id+".blocked", UnitNumber, "", obsSegJourneyBlocked, i, k)
			}
		}
	}
	g.addWorkloadObservables(add)
	// v0.5's disk gauge, on each data-holding box, granted with its basic
	// host metrics (MS v0.5 §21.1).
	if len(g.fleet.sensors) > 0 {
		for i := range g.fleet.boxes {
			if g.diskObservable(i) {
				add(g.fleet.boxes[i].id+"."+DiskMetric, UnitPercent, g.fleet.sensors[0].name, obsDisk, i, 0)
			}
		}
	}
}

// addHardwareObservables adds, in a game with hardware, each hardware
// sensor's observables, in the sensor's order, on every target of their
// kind on the sites the sensor covers: the parts the scenario lists, the
// site boxes, the sites, each in its list's order. A part installed in
// play has none (spec D369).
func (g *Game) addHardwareObservables(add func(name string, unit Unit, grant string, kind obsKind, idx, at int)) {
	hw := g.hardware.hw
	if hw == nil {
		return
	}
	for at, o := range g.hardware.hwObservables {
		var ids []string
		switch o.on {
		case registry.TargetPart:
			for i := range hw.fixed {
				ids = append(ids, hw.parts[i].id)
			}
		case registry.TargetBox:
			for i := range g.fleet.boxes {
				if g.SiteBox(i) {
					ids = append(ids, g.fleet.boxes[i].id)
				}
			}
		case registry.TargetSite:
			for _, s := range g.sc.Hardware.Sites {
				ids = append(ids, s.ID)
			}
		}
		for _, id := range ids {
			idx := g.hardwareIndex(o.on, id)
			if slices.Contains(g.sc.Hardware.Sites[g.hardware.targetSite(o.on, idx)].Sensors, o.grant) {
				add(id+"."+o.name, UnitCount, o.grant, obsHardware, idx, at)
			}
		}
	}
}

// hardwareIndex is the index of the part, box or site of that id.
func (g *Game) hardwareIndex(on registry.TargetKind, id string) int {
	switch on {
	case registry.TargetPart:
		return g.hardware.hw.partByID[id]
	case registry.TargetBox:
		return g.fleet.boxByID[id]
	}
	k, _ := g.hardware.siteIndex(id)
	return k
}

// InPlayerView reports whether observable i is in the player view now: it
// has a grant, and is not a business observable of a segment not active.
func (g *Game) InPlayerView(i int) bool {
	o := &g.observables[i]
	return o.info.Grant != "" && (o.seg < 0 || g.market.segments[o.seg].active)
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

// Value is observable i's value now, between two ticks, as the player view
// holds it: a box's sensor readings no data for a minute that ended while
// the player could not reach the box, a hardware sensor's no data while
// the player cannot reach its site.
func (g *Game) Value(i int) Value { return g.playerValue(i, g.tick) }

// OmniscientValue is observable i's value now, between two ticks, as the
// omniscient view holds it: the readings whatever the player's reach.
func (g *Game) OmniscientValue(i int) Value { return g.value(i, g.tick) }

// playerValue is observable i's value once ticks 0 … at−1 have run, as
// the player view holds it.
//
// @spec-link [[rule_player_reaches_site_box]]
// @spec-link [[rule_hardware_health_sensor]]
func (g *Game) playerValue(i int, at int64) Value {
	o := &g.observables[i]
	switch {
	case (o.kind == obsSensor || o.kind == obsDisk) && g.hardware.hw != nil && g.hardware.hw.known.unseen[o.idx]:
		return Value{}
	case o.kind == obsHardware && !g.hardware.sensorReaches(g.hardware.targetSite(g.hardware.hwObservables[o.at].on, o.idx)):
		return Value{}
	}
	return g.value(i, at)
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
		return intValue(g.market.segments[o.idx].Customers)
	case obsMRR:
		var mrr money.Amount
		for j := range g.market.segments {
			s := &g.market.segments[j]
			mrr += s.mrr()
		}
		return moneyValue(mrr)
	case obsSegMRR:
		s := &g.market.segments[o.idx]
		return moneyValue(s.mrr())
	case obsSegJourneyApdex, obsSegJourneyErrorRate:
		j := &g.market.segments[o.idx].journeys[o.at]
		if !g.minuteRan || !j.last.traffic {
			return Value{}
		}
		if o.kind == obsSegJourneyApdex {
			return floatValue(j.last.apdex)
		}
		return floatValue(j.last.errorRate)
	case obsSegJourneyBlocked:
		if !g.minuteRan {
			return Value{}
		}
		return floatValue(g.market.segments[o.idx].journeys[o.at].last.blocked)
	case obsWorkloadRate, obsWorkloadSuccess, obsThirdPartyLost:
		return g.workloadValue(o)
	case obsSegJourneyRate:
		j := &g.market.segments[o.idx].journeys[o.at]
		if !g.flowRan || j.out < 0 {
			return Value{}
		}
		return floatValue(g.outs[j.out].Arrivals)
	case obsCash:
		return moneyValue(g.books.ledger.Balance())
	case obsUnbilled:
		return moneyValue(g.books.ledger.Unbilled(at))
	case obsSensor:
		r := g.fleet.boxes[o.idx].readings[o.at]
		return Value{Data: r.Data, Int: r.Value}
	case obsDisk:
		return g.diskValue(o.idx)
	case obsBacklog:
		return floatValue(g.fleet.boxes[o.idx].backlog)
	case obsReputation:
		return floatValue(g.market.reputation.Level)
	case obsSegTickets:
		if sig := g.market.segments[o.idx].signals; sig != nil {
			return intValue(sig.TicketsLastHour())
		}
		return intValue(0)
	case obsSocial:
		if g.market.social != nil {
			return intValue(g.market.social.LastHour())
		}
		return intValue(0)
	case obsHardware:
		h := &g.hardware.hwObservables[o.at]
		r := h.sensor.Read(h.name, g.hardware.hardwareWord(h.on, o.idx))
		return Value{Data: r.Data, Int: r.Value}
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
// before a tick has run, and for a box no journey reaches. Its calls and
// admitted calls are its classes' summed, its response their
// calls-weighted mean (the class's own with one class); the other
// quantities are the box's own.
func (g *Game) boxFlowValue(o *observable) Value {
	ref := g.boxAt[o.idx]
	if !g.flowRan || ref.out < 0 {
		return Value{}
	}
	b := &g.outs[ref.out].Boxes[ref.step]
	switch o.kind {
	case obsBoxCalls, obsBoxAdmitted, obsBoxResponse:
		return floatValue(g.boxClassValue(o.idx, o.kind))
	case obsBoxUtilisation:
		return floatValue(b.Utilisation)
	case obsBoxBusy:
		return floatValue(b.Busy)
	case obsBoxInFlight:
		return floatValue(b.InFlight)
	case obsBoxMem:
		return floatValue(b.Mem)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not a box's", o.kind))
}

// boxClassValue is a quantity summed over the classes at box b (calls,
// admitted calls), or their response's calls-weighted mean, the one
// class's own with one class: the active segments' journeys' classes,
// then the workloads', so that a box only a workload calls has its own.
func (g *Game) boxClassValue(b int, k obsKind) float64 {
	var sum, calls, weighted float64
	n := 0
	var only float64
	add := func(out int, path []pathStep) {
		for step, st := range path {
			if st.box != b {
				continue
			}
			c := &g.outs[out].Boxes[step]
			n++
			switch k {
			case obsBoxCalls:
				only, sum = c.Arrivals, sum+c.Arrivals
			case obsBoxAdmitted:
				only, sum = c.Admitted, sum+c.Admitted
			case obsBoxResponse:
				only = c.Response
				calls += c.Arrivals
				weighted += c.Arrivals * c.Response
				sum += c.Response
			}
		}
	}
	for i := range g.market.segments {
		for _, j := range g.market.segments[i].journeys {
			if j.out >= 0 {
				add(j.out, j.path)
			}
		}
	}
	for i := range g.workloads {
		if w := &g.workloads[i]; w.out >= 0 {
			add(w.out, w.path)
		}
	}
	switch {
	case n == 1:
		return only
	case k != obsBoxResponse:
		return sum
	case calls > 0:
		return weighted / calls
	case n == 0:
		return 0 // only a transfer reaches the box: object storage during a run
	}
	return sum / float64(n)
}

// journeyValue is a quantity of the one journey of a game of one segment
// with one journey: the last tick's flow, no data before a tick has run,
// its Apdex and error rate no data in a tick without exposure; or the last
// minute's, no data before a minute has ended and for a minute without
// traffic.
func (g *Game) journeyValue(k obsKind) Value {
	j := &g.market.segments[0].journeys[0]
	if k == obsJourneyApdex || k == obsJourneyErrorRate {
		if !g.minuteRan || !j.last.traffic {
			return Value{}
		}
		if k == obsJourneyApdex {
			return floatValue(j.last.apdex)
		}
		return floatValue(j.last.errorRate)
	}
	if !g.flowRan || j.out < 0 {
		return Value{}
	}
	out := &g.outs[j.out]
	switch k {
	case obsJourneyArrivals:
		return floatValue(out.Arrivals)
	case obsJourneyAdmittedShare:
		return floatValue(out.PAdmit)
	case obsJourneyResponseTime:
		return floatValue(out.RTot)
	case obsJourneyActivity:
		return floatValue(out.Activity)
	case obsJourneyTickApdex, obsJourneyTickErrorRate:
		if !out.Exposure {
			return Value{}
		}
		if k == obsJourneyTickApdex {
			return floatValue(out.Apdex)
		}
		return floatValue(out.ErrorRate)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not the journey's", k))
}

func (g *Game) segmentValue(o *observable) Value {
	s := &g.market.segments[o.idx]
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
	case obsSegRemembered:
		return floatValue(s.Remembered)
	case obsSegWorst:
		return floatValue(s.Worst)
	case obsSegGrievances:
		return floatValue(s.Grievances)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not a segment's", o.kind))
}

// SegmentStatus is one segment as a view shows it (MS v0.3 §11.1 item 2).
type SegmentStatus struct {
	ID            string
	Customers     int64
	PricePerMonth money.Amount
	Active        bool // false: out of the player view until activated
	MRR           money.Amount
	// Anniversary is set for a segment billed on each customer's
	// anniversary, Yearly with a year's period, AnnualPrice its price.
	Anniversary, Yearly bool
	AnnualPrice         money.Amount
	// Since the start: Won every customer who joined, of which WonPush
	// from marketing pushes and WonOffer brought by offers; the losses by
	// cause.
	Won, WonPush, WonOffer, LostUnhappy, LostOther int64
	// Accounts are a contract segment's, every one that has been in the
	// game, in list order; nil for any other kind.
	Accounts []AccountStatus
	// The hidden figures, for the omniscient view: the remembered
	// satisfaction, the worst episode, the grievances, the customers not won.
	Remembered, Worst, Grievances, NotWon float64
}

// Segments lists the segments, in scenario order.
func (g *Game) Segments() []SegmentStatus {
	out := make([]SegmentStatus, len(g.market.segments))
	for i := range g.market.segments {
		s := &g.market.segments[i]
		out[i] = SegmentStatus{
			ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth, Active: s.active, MRR: s.mrr(),
			Won: s.Won, WonPush: s.wonPush, WonOffer: s.wonOffer, LostUnhappy: s.LostUnhappy, LostOther: s.LostOther,
			Remembered: s.Remembered, Worst: s.Worst, Grievances: s.Grievances, NotWon: s.NotWon,
		}
		if s.groups != nil {
			out[i].Anniversary, out[i].Yearly = true, s.plan.Yearly
			if s.plan.Yearly {
				out[i].AnnualPrice = s.plan.Price
			}
		}
		if s.contract != nil {
			out[i].Accounts = g.market.accountStatuses(s)
		}
	}
	return out
}

// Reputation is the company's reputation, for the omniscient view.
func (g *Game) Reputation() float64 { return g.market.reputation.Level }

// OwnAction is the player's own restart or resize in progress on a box, or
// their work on a site box's array.
type OwnAction struct {
	Kind string // restart or resize, the action's registry name; rebuild, reinstall or boot
	Size string // the new size, for a resize
	UpAt int64  // the tick of its completion
	// Started is the tick a boot began, the box restarting; −1 for the
	// player's own action, whose start the action log holds.
	Started int64
}

// OwnAction is the player's own restart or resize in progress on box i,
// else their rebuild, reinstall or the boot after it, and false when there
// is none: never a crash, a recovery or an out-of-memory restart, which
// are no one's.
func (g *Game) OwnAction(i int) (OwnAction, bool) {
	b := &g.fleet.boxes[i]
	if !b.own {
		return g.hardware.ownWork(i)
	}
	switch b.state {
	case registry.BoxRestarting:
		return OwnAction{Kind: actionRestart, UpAt: b.pending, Started: -1}, true
	case registry.BoxResizing:
		return OwnAction{Kind: actionResize, Size: b.billed, UpAt: b.pending, Started: -1}, true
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
	b := &g.fleet.boxes[i]
	return BoxStatus{State: b.state, Size: b.size, BilledSize: b.billed, Own: b.own, Pending: b.pending}
}
