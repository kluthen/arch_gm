package sim

// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[specification_flow_call_classes_from_journeys]]
// @spec-link [[specification_segment_minute_integrals]]
// @spec-link [[rule_segment_minute_order]]
// @spec-link [[rule_segment_feels_weighted_journeys]]
// @spec-link [[rule_inactive_segment]]
// @spec-link [[req_segments_and_journeys]]
// @spec-link [[rule_reputation]]

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// journey is one of a segment's journeys: what it asks of the boxes, its
// minute integrals, and what the last tick and the last minute left of it.
type journey struct {
	id      string // empty for a request_response segment's one journey
	weight  float64
	rate    float64 // requests per customer per second
	apdexT  float64 // seconds
	timeout float64 // seconds
	path    []pathStep

	// The minute integrals, unweighted, over the ticks it had arrivals:
	// Σ λ_j, Σ λ_j · X_j, Σ λ_j · err_j. State.
	e, xe, errE float64

	// out is its index in the tick's flow input and outputs, −1 when its
	// segment is not active. An output, not state.
	out int
	// last is what the last minute's end left of its integrals.
	last journeyMinute

	// The gates (gates.go): requires is the index of the journey it
	// requires, −1 for none; gate says another requires it, and success is
	// then its success of the previous tick, state; blocked is its
	// requests blocked in the current minute, Σ β_j, state; beta is the
	// tick's β_j, an output.
	requires      int
	gate          bool
	success       float64
	blocked, beta float64
	// back is, per step, a back edge's caller's admitted calls of the
	// previous tick, state; nil without a back edge (layout_index.go).
	back []float64
}

// journeyMinute is a journey's last minute: whether it had traffic, and
// then its Apdex and error rate. An output, not state.
//
// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]
type journeyMinute struct {
	traffic   bool
	apdex     float64
	errorRate float64
	// e and xe are the minute's integrals, which the validator's
	// per-segment figures weigh (SegmentMinuteApdex).
	e, xe float64
	// blocked is the minute's blocked requests, Σ β_j, behind .blocked.
	blocked float64
}

// segmentStage is one stage of a segment's minute: it reads the segment's
// minute inputs and changes its state, emitting its own notices.
type segmentStage struct {
	name string
	run  func(m *market, s *segment, t int64, in customers.MinuteInputs)
}

// segmentPipeline is the per-segment minute pipeline's hook table
// (specification_segment_minute_pipeline): the only place the order of a
// segment's minute is written. A mechanic fills its stage by replacing
// that entry and no other. The stubs run today's models: satisfaction,
// churn and acquisition as the single segment's minute did; signals runs the
// segment's delay lines (signals.go); conversion converts the prospects of
// the marketing pushes on the segment (push.go).
var segmentPipeline = [...]segmentStage{
	{"satisfaction", satisfactionStage},
	{"signals", signalsStage},
	{"churn", churnStage},
	{"acquisition", acquisitionStage},
	{"conversion", conversionStage},
}

// satisfactionStage runs the satisfaction model, then a contract segment's
// accounts take the minute's R into their R_term.
func satisfactionStage(_ *market, s *segment, _ int64, in customers.MinuteInputs) {
	s.SatisfactionMinute(in)
	s.accumulateTerms(in)
}

// churnStage takes the customers churn lost, then emits customers_lost;
// an anniversary segment's billing-day groups follow, and a delayed_signals
// segment's unhappy leavers ask for refunds, due refund_delay after the
// minute's end.
func churnStage(m *market, s *segment, t int64, in customers.MinuteInputs) {
	lost := s.ChurnMinute(in)
	if n := lost.Unhappy + lost.Other; n > 0 {
		m.customersLost(t, s.ID, lost.Unhappy, lost.Other)
		if s.groups != nil {
			s.groups.Leave(n)
		}
		if s.signals != nil {
			s.signals.RequestRefunds(lost.Unhappy, t+1+s.signals.RefundDelaySeconds())
		}
	}
}

// acquisitionStage adds the customers won, at the company's reputation as
// it is now, then emits customers_won; an anniversary segment's sign-ups
// join its groups.
func acquisitionStage(m *market, s *segment, t int64, in customers.MinuteInputs) {
	in.Reputation = m.reputation.Level
	won := s.AcquisitionMinute(in)
	if s.groups != nil {
		s.groups.Join(won)
	}
	if won > 0 {
		m.customersWon(t, s.ID, won, sourceAcquisition)
	}
}

// minuteInputs is the segment's minute as it felt it: E_s = Σ_j w_j · E_j,
// XE_s = Σ_j w_j · XE_j, and its own Asum_s. With one journey of weight 1
// these are the single journey's sums, bit for bit.
func (s *segment) minuteInputs() customers.MinuteInputs {
	in := customers.MinuteInputs{Asum: s.asum}
	for k := range s.journeys {
		j := &s.journeys[k]
		in.E += j.weight * j.e
		in.XE += j.weight * j.xe
	}
	return in
}

// segmentsMinute runs the market's minute, each active segment handed the
// data losses' shocks on its call trees (durability's), then empties the
// shocks.
func (g *Game) segmentsMinute(t int64) error {
	var shocks [][]float64
	if len(g.dur.shocks) > 0 {
		shocks = make([][]float64, len(g.market.segments))
		for i := range g.market.segments {
			if s := &g.market.segments[i]; s.active {
				shocks[i] = g.shocksFor(s)
			}
		}
	}
	if err := g.market.segmentsMinute(t, shocks); err != nil {
		return err
	}
	g.dur.shocks = g.dur.shocks[:0]
	return nil
}

// segmentsMinute recovers the company's reputation by a minute, then runs
// every active segment's minute, segment by segment in scenario order, each
// its whole minute: its customer-minutes of bad service from its own felt
// Apdex, then the pipeline's stages in order. What one segment's stage does
// to the reputation reaches the segments after it the same minute. shocks
// are each segment's data losses' shocks, by index, nil for none.
func (m *market) segmentsMinute(t int64, shocks [][]float64) error {
	m.reputation.Minute()
	if err := detmath.CheckFinite(t, "minute", "reputation", m.reputation.Level); err != nil {
		return err
	}
	if m.social != nil {
		m.social.Begin(t / secondsPerMinute)
	}
	for i := range m.segments {
		s := &m.segments[i]
		if !s.active {
			continue
		}
		in := s.minuteInputs()
		if shocks != nil {
			in.Losses = shocks[i]
		}
		if in.HasTraffic() && in.Apdex() < s.adequacy {
			s.badMinutes += float64(s.Customers) * in.ActiveShare()
			if !detmath.IsFinite(s.badMinutes) {
				return detmath.CheckFinite(t, "minute", "segment "+s.ID+" customer-minutes of bad service", s.badMinutes)
			}
		}
		for _, st := range segmentPipeline {
			st.run(m, s, t, in)
		}
		if err := s.CheckFinite(t); err != nil {
			return err
		}
	}
	return nil
}

// recordMinute keeps each journey's minute Apdex and error rate before the
// minute layer empties the integrals.
func (m *market) recordMinute() {
	for i := range m.segments {
		for k := range m.segments[i].journeys {
			j := &m.segments[i].journeys[k]
			j.last = journeyMinute{traffic: j.e >= customers.MinTraffic, e: j.e, xe: j.xe, blocked: j.blocked}
			if j.last.traffic {
				j.last.apdex = j.xe / j.e
				j.last.errorRate = j.errE / j.e
			}
		}
	}
}

// resetMinute empties every minute integral for the next minute.
func (m *market) resetMinute() {
	for i := range m.segments {
		s := &m.segments[i]
		s.asum = 0
		for k := range s.journeys {
			j := &s.journeys[k]
			j.e, j.xe, j.errE, j.blocked = 0, 0, 0, 0
		}
	}
}

// layoutFlow lays out the flow's input from the active segments: their
// journeys in scenario then file order, each step a call class at its
// box's index among the boxes some journey reaches, in the boxes' order
// (the server before the database), then the running marketing pushes'
// journeys, then the workloads; then the class index, the back edges and
// each call's reach.
// It runs at New, and again whenever a segment becomes active or a push
// starts or leaves the running list.
func (g *Game) layoutFlow() {
	for b := range g.inBox {
		g.inBox[b] = -1
	}
	reached := make([]bool, len(g.fleet.boxes))
	for i := range g.market.segments {
		s := &g.market.segments[i]
		for k := range s.journeys {
			s.journeys[k].out = -1
			if !s.active {
				continue
			}
			for _, st := range s.journeys[k].path {
				reached[st.box] = true
			}
		}
	}
	for _, p := range g.market.pushes {
		for _, j := range p.journeys(g.market.segments) {
			for _, st := range j.path {
				reached[st.box] = true
			}
		}
	}
	g.reachWorkloads(reached)
	g.reachTransfers(reached)
	g.in.Boxes = g.in.Boxes[:0]
	for _, b := range g.order {
		if reached[b] {
			g.inBox[b] = len(g.in.Boxes)
			g.in.Boxes = append(g.in.Boxes, flow.Box{})
		}
	}
	g.in.Journeys = g.in.Journeys[:0]
	g.outs = g.outs[:0]
	g.disk.resetWrites()
	for i := range g.market.segments {
		s := &g.market.segments[i]
		if !s.active {
			continue
		}
		for k := range s.journeys {
			j := &s.journeys[k]
			j.out = len(g.in.Journeys)
			g.layoutJourney(j)
		}
	}
	g.layoutPushes()
	g.layoutWorkloads()
	g.layoutTransfers()
	// Each box's own fields are read once, from the first output whose
	// path crosses it.
	for b := range g.boxAt {
		g.boxAt[b] = boxRef{out: -1}
	}
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			j := &g.market.segments[i].journeys[k]
			if j.out < 0 {
				continue
			}
			for n, st := range j.path {
				if g.boxAt[st.box].out < 0 {
					g.boxAt[st.box] = boxRef{out: j.out, step: n}
				}
			}
		}
	}
	g.workloadBoxAt()
	g.transferBoxAt()
	g.indexClasses()
	g.layoutBackEdges()
	g.markReach()
}

// layoutJourney appends journey j's flow journey and its output to the
// input, each step a call class at its box's index, naming its caller,
// marked when it is a back edge.
func (g *Game) layoutJourney(j *journey) {
	g.layoutPath(j.apdexT, j.timeout, j.path)
}

// layoutPath appends a call tree's flow journey, of that Apdex threshold
// and timeout, and its output to the input, each step a class with its
// costs; the writing classes are listed for the data's growth.
func (g *Game) layoutPath(apdexT, timeout float64, path []pathStep) {
	fj := flow.Journey{ApdexT: apdexT, Timeout: timeout, Path: make([]flow.Class, len(path))}
	for n, st := range path {
		fj.Path[n] = g.class(st, n)
		if st.writesKB > 0 {
			g.disk.appendWrite(len(g.in.Journeys), n, st.box, st.writesKB)
		}
	}
	g.in.Journeys = append(g.in.Journeys, fj)
	g.outs = append(g.outs, flow.Output{Boxes: make([]flow.BoxOutput, len(path))})
}

// boxRef is where a box's own fields are in the tick's outputs.
type boxRef struct {
	out, step int // out −1: the box carries no class
}

// buildJourneys reads a segment's journeys, their call trees and what each
// requires. A step's box is one of the scenario's, by boxByID, its caller
// an earlier step; a box may be on a tree more than once.
func (m *market) buildJourneys(seg *segment, id string, js []registry.Journey, boxByID map[string]int) error {
	if len(js) == 0 {
		return fmt.Errorf("sim: segment %s: no journey", id)
	}
	for _, rj := range js {
		j := journey{
			id: rj.ID, weight: rj.Weight, rate: rj.RequestsPerCustomerPerSecond,
			apdexT: rj.ApdexT.Seconds(), timeout: rj.Timeout.Seconds(), out: -1,
			requires: rj.Requires, success: 1,
		}
		if j.requires >= len(js) {
			return fmt.Errorf("sim: segment %s: journey %q requires journey %d of %d", id, rj.ID, j.requires+1, len(js))
		}
		for n, st := range rj.Steps {
			b, ok := boxByID[st.Box]
			if !ok {
				return fmt.Errorf("sim: segment %s: journey step %d: unknown box %q", id, n+1, st.Box)
			}
			if st.Caller >= n || (n > 0 && st.Caller < 0) {
				return fmt.Errorf("sim: segment %s: journey step %d: caller %d is not an earlier step", id, n+1, st.Caller+1)
			}
			calls := float64(st.Calls)
			if n == 0 {
				calls = 1
			}
			j.path = append(j.path, stepCosts(pathStep{box: b, cpu: st.CPUms / 1000, calls: calls, caller: st.Caller}, st))
		}
		if len(j.path) == 0 {
			return fmt.Errorf("sim: segment %s: a journey has no step", id)
		}
		seg.journeys = append(seg.journeys, j)
	}
	for k := range seg.journeys {
		if r := seg.journeys[k].requires; r >= 0 {
			seg.journeys[r].gate = true
		}
	}
	return nil
}

// buildMeterOrder fixes the order the boxes' minute sums are kept and
// encoded in: the boxes as the segments' journeys first reach them, in
// scenario then file then step order (the server before the database),
// then any other box in scenario order.
func (g *Game) buildMeterOrder() {
	placed := make([]bool, len(g.fleet.boxes))
	for i := range g.market.segments {
		for _, j := range g.market.segments[i].journeys {
			for _, st := range j.path {
				if !placed[st.box] {
					placed[st.box] = true
					g.meterOrder = append(g.meterOrder, st.box)
				}
			}
		}
	}
	for b := range g.fleet.boxes {
		if !placed[b] {
			g.meterOrder = append(g.meterOrder, b)
		}
	}
	g.inBox = make([]int, len(g.fleet.boxes))
	g.boxAt = make([]boxRef, len(g.fleet.boxes))
	g.fleet.boxMinute = make([]flow.BoxMinute, len(g.fleet.boxes))
}

// activeSection is the segments' active flags, one per segment in scenario
// order, present only in a scenario declaring a segment active: false.
var activeSection = &optionalSection{
	name: "segments_active",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			if !g.Active {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.encodeActive(e) },
	decode: func(g *Game, d *decoder) {
		if g.market.decodeActive(d) {
			g.layoutFlow()
		}
	},
}

func (m *market) encodeActive(e *encoder) {
	for i := range m.segments {
		e.Bool(m.segments[i].active)
	}
}

// decodeActive reads the active flags and reports whether one changed, the
// flow to be laid out again.
func (m *market) decodeActive(d *decoder) bool {
	changed := false
	for i := range m.segments {
		s := &m.segments[i]
		a := d.Bool()
		changed = changed || a != s.active
		s.active = a
	}
	return d.Err() == nil && changed
}

// memoriesSection is every segment's peak_end memories, in scenario order:
// its worst episode, its grievances and whether an incident is in progress
// (zero under asymmetric_stock). Present only in a scenario with a peak_end
// segment. The remembered satisfaction is not encoded: restoring gives it
// back from the state.
var memoriesSection = &optionalSection{
	name: "segments_memories",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			for _, t := range g.Traits {
				if t.Trait == registry.TraitSatisfaction && t.Model == customers.ModelPeakEnd {
					return true
				}
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.encodeMemories(e) },
	decode: func(g *Game, d *decoder) { g.market.decodeMemories(d) },
}

func (m *market) encodeMemories(e *encoder) {
	for i := range m.segments {
		s := &m.segments[i]
		e.Float(s.Worst)
		e.Float(s.Grievances)
		e.Bool(s.Incident)
	}
}

func (m *market) decodeMemories(d *decoder) {
	for i := range m.segments {
		s := &m.segments[i]
		s.Worst = d.Float()
		s.Grievances = d.Float()
		s.Incident = d.Bool()
		if d.Err() != nil {
			return
		}
		if !(s.Worst >= 0 && s.Worst <= 1) || !(s.Grievances >= 0 && !math.IsInf(s.Grievances, 1)) {
			d.Fail("segment %s: worst episode %v or grievances %v out of range", s.ID, s.Worst, s.Grievances)
			return
		}
	}
}

// buildReputation starts the company's reputation from the block
// customers.reputation, its defaults when the scenario has none.
func (m *market) buildReputation() {
	b := m.sc.Customers.Reputation
	if b == nil {
		b = scenario.ReputationDefaults()
	}
	m.reputation = customers.NewReputation(customers.ReputationParams{
		Initial:          b["initial"].Decimal,
		SpikeDamage:      b["spike_damage"].Decimal,
		RecoveryHalfLife: b["recovery_half_life"].Duration,
	})
}

// reputationSection is the company's reputation. Only a social spike moves
// it off its initial value, and only a segment whose signals model is not
// none raises spikes: present only in a scenario with such a segment.
// Without one the reputation stays at its initial value, which the
// scenario gives back.
var reputationSection = &optionalSection{
	name: "reputation",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			for _, t := range g.Traits {
				if t.Trait == registry.TraitSignals && t.Model != scenario.ModelNoSignals {
					return true
				}
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.encodeReputation(e) },
	decode: func(g *Game, d *decoder) { g.market.decodeReputation(d) },
}

func (m *market) encodeReputation(e *encoder) { e.Float(m.reputation.Level) }

func (m *market) decodeReputation(d *decoder) {
	r := d.Float()
	if d.Err() == nil && !(r >= 0 && r <= 1) {
		d.Fail("reputation %v is outside 0 to 1", r)
		return
	}
	m.reputation.Level = r
}

// stepCosts is p with its step's costs beyond CPU (MS v0.5 §11.2), for a
// journey's step and a workload's alike.
func stepCosts(p pathStep, st registry.JourneyStep) pathStep {
	p.ioOps, p.ioKB, p.memMB, p.ownMem, p.writesKB = st.IOOps, st.IOKB, st.MemMB, st.OwnMem, st.WritesKB
	return p
}

// class is a path step's flow class at its place n on the path.
func (g *Game) class(st pathStep, n int) flow.Class {
	c := flow.Class{Box: g.inBox[st.box], CPU: st.cpu, Calls: st.calls, Back: st.back,
		IOOps: st.ioOps, IOKB: st.ioKB, Writes: st.writesKB > 0}
	if st.ownMem {
		c.MemMB = st.memMB
	}
	if st.caller >= 0 && st.caller != n-1 {
		c.Caller = st.caller + 1
	}
	return c
}
