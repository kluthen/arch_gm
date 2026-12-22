package sim

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// schedule is the events' schedule: the scenario's events in file order, each
// with its drawn ticks, its outcome and a conditional's progress. It is the
// market's event book, by pointer, so what is added here the market sees.
type schedule struct {
	sc         *scenario.Scenario
	set        *registry.Set
	fleet      *boxes.Fleet
	hardware   *site.Hardware
	disk       *disks.Disks
	front      *durability.Front
	market     market.View
	monitoring *monitoring.Monitoring

	events []event
}

// newSchedule is the schedule of a game, its events not yet built.
func newSchedule(sc *scenario.Scenario, set *registry.Set, fleet *boxes.Fleet, hardware *site.Hardware, disk *disks.Disks,
	front *durability.Front, mk market.View, mon *monitoring.Monitoring) schedule {
	return schedule{sc: sc, set: set, fleet: fleet, hardware: hardware, disk: disk, front: front, market: mk, monitoring: mon}
}

// scheduleReads are the schedule's reads from outside sim, embedded with the
// packages' views.
type scheduleReads struct{ s *schedule }

// Events lists each scenario event, in file order, with its drawn tick and
// whether it has fired, with or without effect, or not yet, or was left
// out.
func (v scheduleReads) Events() []EventStatus { return v.s.statuses() }

// event is one scenario event.
type event struct {
	id     string
	kind   string
	impl   registry.EventKind
	target int // the target's index within its kind's list; -1 for none
	params registry.Block
	tick   int64 // drawn once, at New; a background event's first occurrence, -1 without one
	// outcome is the event's own; a background event's is left out or not
	// fired, its firings being its occurrences'.
	outcome EventOutcome
	// background is true for a background event, whose occurrences' ticks,
	// in time order, are drawn at New and never encoded, and whose
	// occurrences each have an outcome
	// (specification_background_occurrences).
	background bool
	occTicks   []int64
	occOutcome []EventOutcome
	// when is a conditional event's condition and progress; its tick is
	// -1 until it is triggered, then the tick it is due
	// (specification_conditional_event_state).
	when *conditional
	// push is a marketing push's parameters, nil for another kind.
	push *registry.Push
	// offer is an opportunity's terms, nil for another kind; accept says
	// the game accepts its offers as they open (Options.Accept).
	offer  *registry.Offer
	accept bool
}

// buildEvents sets each event's ticks through its timing, each drawing
// from its own stream, left-out events included, so leaving one out shifts
// no other, and resolves its target by its kind
// (specification_event_target_kind).
func (s *schedule) build(without, accept []int) error {
	for _, ev := range s.sc.Events {
		e, err := s.newEvent(ev)
		if err != nil {
			return err
		}
		s.events = append(s.events, e)
	}
	if err := s.leaveOut(without); err != nil {
		return err
	}
	return s.acceptOffersOf(accept)
}

// newEvent is a scenario event as the schedule holds it: its target
// resolved and its ticks set through its timing.
// @spec-link [[specification_background_occurrences]]
func (s *schedule) newEvent(ev scenario.Event) (event, error) {
	kind, err := s.set.EventKinds.Lookup(ev.Kind)
	if err != nil {
		return event{}, fmt.Errorf("sim: event %s: %w", ev.ID, err)
	}
	timing, err := s.set.EventTimings.Lookup(ev.Timing.Kind)
	if err != nil {
		return event{}, fmt.Errorf("sim: event %s: %w", ev.ID, err)
	}
	target, err := s.eventTarget(kind.Impl.Target(), ev)
	if err != nil {
		return event{}, err
	}
	e := event{id: ev.ID, kind: ev.Kind, impl: kind.Impl, target: target, params: ev.Params, tick: -1}
	if pk, ok := kind.Impl.(registry.PushKind); ok {
		p := pk.Push(ev.Params)
		e.push = &p
	}
	if ok, isOffer := kind.Impl.(registry.OfferKind); isOffer {
		o := ok.Offer(ev.Params)
		e.offer = &o
	}
	ticks := timing.Impl.Ticks(scenario.TimingInputOf(s.sc, ev))
	switch ev.Timing.Kind {
	case scenario.TimingWhen:
		e.when = newConditional(ev)
	case scenario.TimingBackground:
		e.background, e.occTicks = true, ticks
		e.occOutcome = make([]EventOutcome, len(ticks))
		if len(ticks) > 0 {
			e.tick = ticks[0]
		}
	default:
		if len(ticks) != 1 {
			return event{}, fmt.Errorf("sim: event %s: its %s timing gives %d ticks, not one", ev.ID, ev.Timing.Kind, len(ticks))
		}
		e.tick = ticks[0]
	}
	return e, nil
}

// leaveOut leaves the events at the indexes out of the game.
func (s *schedule) leaveOut(without []int) error {
	for _, i := range without {
		if i < 0 || i >= len(s.events) {
			return fmt.Errorf("sim: Without: no event at index %d", i)
		}
		e := &s.events[i]
		e.outcome = EventLeftOut
		for n := range e.occOutcome {
			e.occOutcome[n] = EventLeftOut
		}
	}
	return nil
}

// acceptOffersOf marks the opportunities whose offers the game accepts as
// they open.
func (s *schedule) acceptOffersOf(accept []int) error {
	for _, i := range accept {
		if i < 0 || i >= len(s.events) || s.events[i].offer == nil {
			return fmt.Errorf("sim: Accept: no opportunity event at index %d", i)
		}
		s.events[i].accept = true
	}
	return nil
}

// eventTarget is the index of an event's target within its kind's list: a
// box's among the boxes, a segment's among the segments, a part's in the
// part list, a site's among the sites, -1 for a kind acting on nothing.
// @spec-link [[specification_event_target_kind]]
func (s *schedule) eventTarget(k registry.TargetKind, ev scenario.Event) (int, error) {
	switch k {
	case registry.TargetBox:
		if i, ok := s.fleet.Index(ev.Target); ok {
			return i, nil
		}
	case registry.TargetSegment:
		for i := range s.market.Segments().Len() {
			if s.market.Segments().Seg(i).ID() == ev.Target {
				return i, nil
			}
		}
	case registry.TargetPart:
		if s.hardware.HasHardware() {
			if i, ok := s.hardware.Parts().Index(ev.Target); ok {
				return i, nil
			}
		}
	case registry.TargetSite:
		if k, ok := s.hardware.Power().SiteIndex(ev.Target); ok {
			return k, nil
		}
	case registry.TargetData, registry.TargetBackup:
		if i, ok := s.front.Reads().EventTarget(k, ev.Target); ok {
			return i, nil
		}
	case registry.TargetNone:
		return -1, nil
	}
	return 0, fmt.Errorf("sim: event %s: unknown target %s %q", ev.ID, k, ev.Target)
}

// buildConditionals checks each conditional event's condition in the
// omniscient scope, as an alert condition is: the observable's name, and
// the value in its unit (money exactly, a count or a percent a whole
// number, a number as its float64).
// @spec-link [[specification_conditional_event_state]]
func (s *schedule) buildConditionals() error {
	for i := range s.events {
		w := s.events[i].when
		if w == nil {
			continue
		}
		p := s.sc.Events[i].Timing.Params
		text := p[timingObservable].Text + p[timingOp].Text + strconv.FormatFloat(p[timingValue].Decimal, 'f', -1, 64)
		c, err := s.monitoring.CheckCondition(text, true)
		if err != nil {
			var ce *ConditionError
			if errors.As(err, &ce) {
				return &ConditionalError{Event: i, Err: ce}
			}
			return err
		}
		w.cond = c
	}
	return nil
}

// evaluate judges, at the minute's end t, each conditional
// event neither triggered nor left out, in file order, on its observable as
// the minute leaves it: held, its count grows, else restarts from 0; once
// the count reaches for, the event is due at t + 1 + delay and never judged
// again. It draws nothing and announces nothing.
// @spec-link [[specification_conditional_event_state]]
// @spec-link [[rule_conditional_timing]]
func (s *schedule) evaluate(t int64) {
	for i := range s.events {
		e := &s.events[i]
		w := e.when
		if w == nil || e.tick >= 0 || e.outcome == EventLeftOut {
			continue
		}
		if !w.cond.Holds(s.monitoring.Value(w.cond.Observable, t+1, false)) {
			w.count = 0
			continue
		}
		w.count++
		if w.count >= w.minutes {
			e.tick, w.count = t+1+w.delay, 0
		}
	}
}

// EventStatus is one scenario event's drawn tick and outcome. A background
// event's Tick is its first occurrence's (-1 without one) and its Outcome
// sums its occurrences': fired with effect if one was, else fired without
// effect if one fired, else not fired, or left out.
type EventStatus struct {
	ID      string
	Kind    string
	Target  string // the box's, the segment's, the part's or the site's id; empty for a kind without target
	Tick    int64  // drawn once, at New
	Outcome EventOutcome
	// Occurrences are a background event's, in time order; nil for
	// another timing.
	Occurrences []OccurrenceStatus
}

// OccurrenceStatus is one background occurrence: its id <event-id>:<n>,
// counted from 1, its drawn tick and its outcome.
type OccurrenceStatus struct {
	ID      string
	Tick    int64
	Outcome EventOutcome
}

// statuses lists each scenario event, in file order, with its drawn tick and
// whether it has fired, with or without effect, or not yet, or was left
// out.
func (s *schedule) statuses() []EventStatus {
	out := make([]EventStatus, len(s.events))
	for i := range s.events {
		e := &s.events[i]
		st := EventStatus{ID: e.id, Kind: e.kind, Target: s.targetID(e), Tick: e.tick, Outcome: e.outcome}
		if e.background {
			st.Occurrences = make([]OccurrenceStatus, len(e.occTicks))
			for n, t := range e.occTicks {
				o := e.occOutcome[n]
				st.Occurrences[n] = OccurrenceStatus{ID: OccurrenceID(e.id, n+1), Tick: t, Outcome: o}
				switch {
				case o == EventFiredWithEffect:
					st.Outcome = o
				case o == EventFiredWithoutEffect && st.Outcome != EventFiredWithEffect:
					st.Outcome = o
				}
			}
		}
		out[i] = st
	}
	return out
}

// OccurrenceID is the id of a background event's occurrence n, counted
// from 1 (specification_background_occurrences): anything it opens takes it.
func OccurrenceID(event string, n int) string { return event + ":" + strconv.Itoa(n) }

// targetID is the id of an event's target, empty for none.
func (s *schedule) targetID(e *event) string {
	switch {
	case e.target < 0:
		return ""
	case e.impl.Target() == registry.TargetSegment:
		return s.market.Segments().Seg(e.target).ID()
	case e.impl.Target() == registry.TargetPart:
		return s.hardware.Parts().ID(e.target)
	case e.impl.Target() == registry.TargetSite:
		return s.sc.Hardware.Sites[e.target].ID
	case e.impl.Target() == registry.TargetData:
		return registry.WhatData + s.disk.DataID(e.target)
	case e.impl.Target() == registry.TargetBackup && e.target < s.disk.DataCount():
		return registry.WhatData + s.disk.DataID(e.target)
	case e.impl.Target() == registry.TargetBackup:
		return registry.WhatImage + s.fleet.ID(e.target-s.disk.DataCount())
	}
	return s.fleet.ID(e.target)
}

// due appends the events, and background occurrences, due at t and not yet
// fired, in file order.
// @spec-link [[module_simulation]]
func (s *schedule) due(t int64, q []entry) []entry {
	for i := range s.events {
		e := &s.events[i]
		if e.background {
			// one event's occurrences never share a tick: gaps are at
			// least a second
			if n, ok := slices.BinarySearch(e.occTicks, t); ok && e.occOutcome[n] == EventNotFired {
				q = append(q, entry{kind: entryEvent, seq: int64(i), gen: int64(n)})
			}
			continue
		}
		if e.tick == t && e.outcome == EventNotFired {
			q = append(q, entry{kind: entryEvent, seq: int64(i)})
		}
	}
	return q
}

// firing is what event i's firing takes: its kind, its target and its
// parameters.
func (s *schedule) firing(i int) (registry.EventKind, int, registry.Block) {
	e := &s.events[i]
	return e.impl, e.target, e.params
}

// fired records event i's outcome, or its occurrence n's for a background
// event.
func (s *schedule) fired(i, n int, o EventOutcome) {
	e := &s.events[i]
	if e.background {
		e.occOutcome[n] = o
		return
	}
	e.outcome = o
}

// index is the index of the event with the id, in file order.
func (s *schedule) index(id string) (int, bool) {
	for i := range s.sc.Events {
		if s.sc.Events[i].ID == id {
			return i, true
		}
	}
	return 0, false
}

// pushSpan is the ticks of event i's push: its start, the event's tick,
// and its end, the tick after its last arrival.
func (s *schedule) pushSpan(i int) (start, end int64) {
	e := &s.events[i]
	return e.tick, e.tick + clk.Seconds(e.push.Duration)
}

// pushAnnounced tells whether the player knows of event i's push at tick now.
func (s *schedule) pushAnnounced(i int, now int64) bool {
	e := &s.events[i]
	switch e.push.Announce {
	case registry.AnnounceAhead:
		return e.outcome != EventLeftOut && now > market.AnnounceTick(e.tick, e.push.Ahead)
	case registry.AnnounceAtStart:
		return e.outcome != EventLeftOut && e.outcome != EventNotFired
	}
	return false
}

// addedAccount is the account the add_account effect idx of event ev adds
// to the segment with the id, or false when that effect is none: a peek
// reads the effect's account and acts on no game.
// @spec-link [[specification_sim_market_api]]
func (s *schedule) addedAccount(id string, ev, idx int64) (registry.Account, bool) {
	if ev < 0 || ev >= int64(len(s.events)) || s.events[ev].offer == nil {
		return registry.Account{}, false
	}
	effects := s.events[ev].offer.Effects
	if idx < 0 || idx >= int64(len(effects)) || effects[idx].Kind != effectAddAccount {
		return registry.Account{}, false
	}
	e, err := s.set.Effects.Lookup(effects[idx].Kind)
	if err != nil {
		return registry.Account{}, false
	}
	var found registry.Account
	ok := false
	e.Impl.Apply(accountPeek{see: func(segment string, a registry.Account) {
		found, ok = a, segment == id
	}}, effects[idx].Params)
	return found, ok
}

// accountPeek is the effect surface of a peek: it reads the account an
// add_account effect adds, as decoding resolves an added account's fields
// from its origin. That effect calls nothing else; another effect's call
// panics on the embedded nil.
type accountPeek struct {
	registry.EffectGame
	see func(segment string, a registry.Account)
}

func (p accountPeek) AddAccount(segment string, a registry.Account) { p.see(segment, a) }

// encodeOutcomes writes each event's outcome, in file order.
func (s *schedule) encodeOutcomes(e *encoder) {
	for i := range s.events {
		e.Byte(uint8(s.events[i].outcome))
	}
}

// decodeOutcomes reads what encodeOutcomes writes.
func (s *schedule) decodeOutcomes(d *decoder) {
	for i := range s.events {
		ev := &s.events[i]
		ev.outcome = EventOutcome(d.Enum(uint8(EventLeftOut)+1, "event outcome"))
		if d.Err() == nil && ev.background && ev.outcome != EventNotFired && ev.outcome != EventLeftOut {
			d.Fail("event %s: a background event's outcome is %s; its firings are its occurrences'", ev.id, ev.outcome)
		}
	}
}

// encodeOccurrences writes the background occurrences' outcomes.
func (s *schedule) encodeOccurrences(e *encoder) {
	for i := range s.events {
		for _, o := range s.events[i].occOutcome {
			e.Byte(uint8(o))
		}
	}
}

// decodeOccurrences reads what encodeOccurrences writes.
func (s *schedule) decodeOccurrences(d *decoder) {
	for i := range s.events {
		ev := &s.events[i]
		for n := range ev.occOutcome {
			ev.occOutcome[n] = EventOutcome(d.Enum(uint8(EventLeftOut)+1, "background occurrence outcome"))
			if d.Err() == nil && (ev.occOutcome[n] == EventLeftOut) != (ev.outcome == EventLeftOut) {
				d.Fail("event %s: occurrence %d is %s, and the event %s", ev.id, n+1, ev.occOutcome[n], ev.outcome)
			}
		}
	}
}

// encodeConditionals writes the conditionals' progress.
func (s *schedule) encodeConditionals(e *encoder) {
	for i := range s.events {
		if w := s.events[i].when; w != nil {
			e.Int(w.count)
			e.Int(s.events[i].tick)
		}
	}
}

// decodeConditionals reads what encodeConditionals writes.
// @spec-link [[specification_conditional_event_state]]
func (s *schedule) decodeConditionals(d *decoder) {
	for i := range s.events {
		ev := &s.events[i]
		w := ev.when
		if w == nil {
			continue
		}
		w.count, ev.tick = d.Int(), d.Int()
		if d.Err() == nil && (w.count < 0 || ev.tick < -1 || (w.count != 0 && ev.tick != -1)) {
			d.Fail("conditional event %s: count %d and due tick %d", ev.id, w.count, ev.tick)
		}
	}
}

// drawDuration is a power cut's duration in seconds: a fixed one as it is;
// a drawn one uniform in whole seconds over [from, to], both ends included,
// on power:<event id>:<n>, n the firing's occurrence counted from 1.
// @spec-link [[specification_sim_registry_ports]]
// @spec-link [[rule_power_cut_event]]
func (s *schedule) drawDuration(o eventOrigin, d registry.DurationRange) int64 {
	if !d.Drawn() {
		return clk.Seconds(d.From)
	}
	key := "power:" + OccurrenceID(s.events[o.index].id, int(o.sub)+1)
	return rng.New(uint64(s.sc.Seed), key).Between(clk.Seconds(d.From), clk.Seconds(d.To))
}

// conditional is a conditional event's condition, on an omniscient
// observable, and its progress (specification_conditional_event_state).
type conditional struct {
	cond    Condition
	minutes int64 // for, in whole minutes
	delay   int64 // delay, in seconds
	count   int64 // the consecutive minute ends at which the condition held
}

func newConditional(ev scenario.Event) *conditional {
	return &conditional{
		minutes: int64(ev.Timing.Params[timingFor].Duration / time.Minute),
		delay:   int64(ev.Timing.Delay / time.Second),
	}
}
