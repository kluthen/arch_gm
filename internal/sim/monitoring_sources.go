package sim

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// The sources of the observables: each is an adapter over one subsystem's
// reads, built in sim because the figures come in the subsystem's own types
// and Source names none. They decide nothing, and are not told who reads
// them. Beside them, sensorAccess says how a sensor's figure reaches the
// player.

func intValue(v int64) Value          { return Value{Data: true, Int: v} }
func moneyValue(a money.Amount) Value { return Value{Data: true, Int: int64(a)} }
func floatValue(f float64) Value      { return Value{Data: true, Float: f} }

// sources are the game's sources, built once.
type sources struct {
	market    marketSource
	books     booksSource
	boxes     boxesSource
	flow      flowSource
	hardware  hardwareSource
	disks     disksSource
	workloads workloadsSource

	// How the figures a sensor gives reach the player.
	boxesAccess    sensorAccess
	disksAccess    sensorAccess
	hardwareAccess sensorAccess
}

// sourcesOf builds the sources over the game's subsystems.
// @spec-link [[specification_sim_monitoring_source]]
func sourcesOf(g *Game) sources {
	mon, hw := &g.monitoring, &g.hardware
	s := sources{
		market:    marketSource{mk: g.marketView, mon: mon},
		books:     booksSource{b: &g.books},
		boxes:     boxesSource{fleet: &g.fleet},
		flow:      flowSource{flow: &g.flowPlan, market: g.marketView, mon: mon},
		hardware:  hardwareSource{hw: hw},
		disks:     disksSource{disk: &g.disk},
		workloads: workloadsSource{w: &g.workloads, mon: mon},
	}
	seen := func(r monitoring.Ref) bool { return !hw.Known().Unseen(r.Idx) }
	s.boxesAccess = sensorAccess{src: s.boxes, reaches: seen}
	s.disksAccess = sensorAccess{src: s.disks, reaches: seen}
	s.hardwareAccess = sensorAccess{src: s.hardware, reaches: func(r monitoring.Ref) bool {
		k := hw.Known()
		return k.SensorReaches(hw.Power().TargetSite(k.Observable(r.At).On, r.Idx))
	}}
	return s
}

// sensorAccess is how a sensor's figure reaches the player: it arrives when
// the player can reach what the sensor runs on and the source has a reading.
// It keeps no memory of having been read, so otherwise the clock decides: no
// reading yet before the game's first minute has ended, stopped after.
// @spec-link [[specification_sim_figure_access]]
// @spec-link [[rule_figure_states]]
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[rule_player_reaches_site_box]]
type sensorAccess struct {
	src     monitoring.Source
	reaches func(r monitoring.Ref) bool
}

func (a sensorAccess) Answer(r monitoring.Ref, at int64) monitoring.Answer {
	switch {
	case a.reaches(r) && a.src.Read(r, at).Data:
		return monitoring.Arriving
	case at < calendar.SecondsPerMinute:
		return monitoring.NoReadingYet
	}
	return monitoring.Stopped
}

// boxFigure is the source that answers for a box's omniscient observable
// of kind k: its backlog is the box's own, the others come from the flow.
func (s sources) boxFigure(k obsKind) monitoring.Source {
	if k == obsBacklog {
		return s.boxes
	}
	return s.flow
}

// marketSource answers for the customers, the segments' figures, the
// reputation and the signals.
type marketSource struct {
	mk  market.View
	mon *monitoring.Monitoring
}

func (s marketSource) Read(o monitoring.Ref, _ int64) Value {
	switch obsKind(o.Kind) {
	case obsCustomers:
		return intValue(s.mk.Segments().Customers())
	case obsSegCustomers:
		return intValue(s.mk.Segments().Seg(o.Idx).State().Customers)
	case obsMRR:
		var mrr money.Amount
		for j := range s.mk.Segments().Len() {
			mrr += s.mk.Segments().Seg(j).MRR()
		}
		return moneyValue(mrr)
	case obsSegMRR:
		return moneyValue(s.mk.Segments().Seg(o.Idx).MRR())
	case obsReputation:
		return floatValue(s.mk.Segments().Reputation())
	case obsSegTickets:
		return intValue(s.mk.Signals().TicketsLastHour(o.Idx))
	case obsSocial:
		return intValue(s.mk.Signals().SocialLastHour())
	case obsSegJourneyApdex, obsSegJourneyErrorRate:
		j := s.mk.Segments().Seg(o.Idx).Journey(o.At)
		if last := j.Last(); !s.mon.MinuteRan() || !last.Traffic {
			return Value{}
		}
		if obsKind(o.Kind) == obsSegJourneyApdex {
			return floatValue(j.Last().Apdex)
		}
		return floatValue(j.Last().ErrorRate)
	case obsSegJourneyBlocked:
		if !s.mon.MinuteRan() {
			return Value{}
		}
		return floatValue(s.mk.Segments().Seg(o.Idx).Journey(o.At).Last().Blocked)
	}
	return s.segmentValue(o)
}

func (s marketSource) segmentValue(o monitoring.Ref) Value {
	sg := s.mk.Segments().Seg(o.Idx)
	switch obsKind(o.Kind) {
	case obsSegSatisfaction:
		return floatValue(sg.State().Satisfaction)
	case obsSegBaseChurnAcc:
		return floatValue(sg.State().BaseChurnAcc)
	case obsSegDissatisfactionChurnAcc:
		return floatValue(sg.State().DissatisfactionChurnAcc)
	case obsSegAcquisitionAcc:
		return floatValue(sg.State().AcquisitionAcc)
	case obsSegNotWon:
		return floatValue(sg.State().NotWon)
	case obsSegBadMinutes:
		return floatValue(sg.BadMinutes())
	case obsSegWon:
		return intValue(sg.State().Won)
	case obsSegLostUnhappy:
		return intValue(sg.State().LostUnhappy)
	case obsSegLostOther:
		return intValue(sg.State().LostOther)
	case obsSegRemembered:
		return floatValue(sg.State().Remembered)
	case obsSegWorst:
		return floatValue(sg.State().Worst)
	case obsSegGrievances:
		return floatValue(sg.State().Grievances)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not a segment's", obsKind(o.Kind)))
}

// booksSource answers for the cash and the unbilled.
type booksSource struct{ b *books.Books }

func (s booksSource) Read(o monitoring.Ref, at int64) Value {
	if obsKind(o.Kind) == obsCash {
		return moneyValue(s.b.Ledger().Balance())
	}
	return moneyValue(s.b.Ledger().Unbilled(at))
}

// boxesSource answers for a box's sensor readings and its backlog.
type boxesSource struct{ fleet *boxes.Fleet }

// @spec-link [[rule_absent_data_is_data]]
func (s boxesSource) Read(o monitoring.Ref, _ int64) Value {
	if obsKind(o.Kind) == obsBacklog {
		return floatValue(s.fleet.Backlog(o.Idx))
	}
	r := s.fleet.Readings(o.Idx)[o.At]
	return Value{Data: r.Data, Int: r.Value}
}

// hardwareSource answers for the hardware sensors' observables.
type hardwareSource struct{ hw *site.Hardware }

// @spec-link [[rule_hardware_health_sensor]]
func (s hardwareSource) Read(o monitoring.Ref, _ int64) Value {
	k := s.hw.Known()
	h := k.Observable(o.At)
	r := h.Sensor.Read(h.Name, k.HardwareWord(h.On, o.Idx))
	return Value{Data: r.Data, Int: r.Value}
}

// disksSource answers for a data-holding box's disk gauge.
type disksSource struct{ disk *disks.Disks }

func (s disksSource) Read(o monitoring.Ref, _ int64) Value {
	if p, ok := s.disk.Gauge(o.Idx); ok {
		return intValue(p)
	}
	return Value{}
}

// workloadsSource answers for a workload's rate and success and a third
// party's lost events: the last minute's, no data before a minute has ended.
type workloadsSource struct {
	w   *workloads.Workloads
	mon *monitoring.Monitoring
}

func (s workloadsSource) Read(o monitoring.Ref, _ int64) Value {
	if !s.mon.MinuteRan() {
		return Value{}
	}
	switch obsKind(o.Kind) {
	case obsWorkloadRate:
		return floatValue(s.w.Workload(o.Idx).Rate())
	case obsWorkloadSuccess:
		if v, ok := s.w.Workload(o.Idx).Success(); ok {
			return floatValue(v)
		}
		return Value{}
	}
	return floatValue(s.w.ThirdParty(o.Idx).Last())
}

// flowSource answers for the flow's outputs: a box's quantities of the last
// tick, the journeys', and a journey's arrival rate.
type flowSource struct {
	flow   *flowPlan
	market market.View
	mon    *monitoring.Monitoring
}

func (s flowSource) Read(o monitoring.Ref, _ int64) Value {
	k := obsKind(o.Kind)
	switch {
	case k == obsSegJourneyRate:
		out := s.flow.traffic.Result(s.market.Segments().Seg(o.Idx).Journey(o.At).Tree())
		if !s.mon.FlowRan() || out == nil {
			return Value{}
		}
		return floatValue(out.Arrivals)
	case k >= obsBoxCalls && k <= obsBoxMem:
		return s.boxFlowValue(o)
	}
	return s.journeyValue(k)
}

// boxFlowValue is a box's quantity from the last tick's flow: no data
// before a tick has run, and for a box no journey reaches. Its calls and
// admitted calls are its classes' summed, its response their
// calls-weighted mean (the class's own with one class); the other
// quantities are the box's own.
func (s flowSource) boxFlowValue(o monitoring.Ref) Value {
	b := s.flow.traffic.BoxOut(o.Idx)
	if !s.mon.FlowRan() || b == nil {
		return Value{}
	}
	switch obsKind(o.Kind) {
	case obsBoxCalls, obsBoxAdmitted, obsBoxResponse:
		return floatValue(s.boxClassValue(o.Idx, obsKind(o.Kind)))
	case obsBoxUtilisation:
		return floatValue(b.Utilisation)
	case obsBoxBusy:
		return floatValue(b.Busy)
	case obsBoxInFlight:
		return floatValue(b.InFlight)
	case obsBoxMem:
		return floatValue(b.Mem)
	}
	panic(fmt.Sprintf("sim: observable kind %d is not a box's", obsKind(o.Kind)))
}

// boxClassValue is a quantity summed over the classes at box b (calls,
// admitted calls), or their response's calls-weighted mean, the one
// class's own with one class: the active segments' journeys' classes,
// then the workloads', so that a box only a workload calls has its own.
func (s flowSource) boxClassValue(b int, k obsKind) float64 {
	c := classSum{box: b, kind: k}
	for i := range s.market.Segments().Len() {
		sv := s.market.Segments().Seg(i)
		for k := range sv.JourneyCount() {
			j := sv.Journey(k)
			if out := s.flow.traffic.Result(j.Tree()); out != nil {
				for step := range j.PathLen() {
					c.add(out, step, j.Step(step))
				}
			}
		}
	}
	for i := range s.flow.workloads.Len() {
		w := s.flow.workloads.Workload(i)
		if out := s.flow.traffic.Result(w.Tree()); out != nil {
			for step, st := range w.Path() {
				c.add(out, step, st)
			}
		}
	}
	return c.value()
}

// classSum sums a quantity over the classes at a box.
type classSum struct {
	box                        int
	kind                       obsKind
	n                          int
	only, sum, calls, weighted float64
}

// add counts step of a call tree whose flow result is out, when it is at
// the box.
func (s *classSum) add(out *flow.Output, step int, st pathStep) {
	if st.Box != s.box {
		return
	}
	c := &out.Boxes[step]
	s.n++
	switch s.kind {
	case obsBoxCalls:
		s.only, s.sum = c.Arrivals, s.sum+c.Arrivals
	case obsBoxAdmitted:
		s.only, s.sum = c.Admitted, s.sum+c.Admitted
	case obsBoxResponse:
		s.only = c.Response
		s.calls += c.Arrivals
		s.weighted += c.Arrivals * c.Response
		s.sum += c.Response
	}
}

func (s *classSum) value() float64 {
	switch {
	case s.n == 1:
		return s.only
	case s.kind != obsBoxResponse:
		return s.sum
	case s.calls > 0:
		return s.weighted / s.calls
	case s.n == 0:
		return 0 // only a transfer reaches the box: object storage during a run
	}
	return s.sum / float64(s.n)
}

// journeyValue is a quantity of the one journey of a game of one segment
// with one journey: the last tick's flow, no data before a tick has run,
// its Apdex and error rate no data in a tick without exposure; or the last
// minute's, no data before a minute has ended and for a minute without
// traffic.
func (s flowSource) journeyValue(k obsKind) Value {
	j := s.market.Segments().Seg(0).Journey(0)
	if k == obsJourneyApdex || k == obsJourneyErrorRate {
		if last := j.Last(); !s.mon.MinuteRan() || !last.Traffic {
			return Value{}
		} else if k == obsJourneyApdex {
			return floatValue(last.Apdex)
		} else {
			return floatValue(last.ErrorRate)
		}
	}
	out := s.flow.traffic.Result(j.Tree())
	if !s.mon.FlowRan() || out == nil {
		return Value{}
	}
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
