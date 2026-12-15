package sim

// @spec-link [[api_entry_state_access]]
// @spec-link [[req_box_states]]
// @spec-link [[rule_player_action_replaces_pending_recovery]]
// @spec-link [[rule_out_of_memory_kill]]
// @spec-link [[rule_box_changes_unannounced]]
// @spec-link [[rule_action_stamped_with_current_tick]]
// @spec-link [[specification_box_cause]]
// @spec-link [[api_hardware_game_surface]]
// @spec-link [[rule_site_box_states]]
// @spec-link [[rule_restart_on_a_site_box]]

import (
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The action kinds whose completion the simulation announces, by the state
// the player's own change put the box in: equal to their registry names.
const (
	actionRestart = "restart"
	actionResize  = "resize"
)

// entryGame is the registry.Game an entry is handed: the simulation's box
// state machine, and who is making the change. A change made through the
// player's is the player's own; one made through an event's is no one's.
type entryGame struct {
	g      *Game
	player bool
	// last is the last change made through it, for action_started.
	last    registry.BoxChange
	changed bool
	// origin is the event being fired, for a push it starts; canPush says
	// there is one.
	origin  pushOrigin
	canPush bool
	// kind is the player's action being applied; noticed says the action
	// gave its own notice, in place of action_started.
	kind    string
	noticed bool
}

var _ registry.Game = (*entryGame)(nil)

func (e *entryGame) Tick() int64                        { return e.g.tick }
func (e *entryGame) BoxState(box int) registry.BoxState { return e.g.boxes[box].state }
func (e *entryGame) BoxSize(box int) string             { return e.g.boxes[box].size }
func (e *entryGame) BootTime(box int) time.Duration     { return e.g.boxes[box].spec.BootTime }
func (e *entryGame) Change(box int, c registry.BoxChange) {
	e.g.change(box, c, e.g.tick, e.player)
	e.last, e.changed = c, true
}

// The hardware surface (api_hardware_game_surface): no one's change, and
// no notice.
func (e *entryGame) FailPart(part int) bool {
	effect := e.g.failPart(part)
	e.g.planHardware()
	return effect
}
func (e *entryGame) ReplacePart(part int, model string) { e.g.replacePart(part, model) }
func (e *entryGame) RestorePart(part int)               { e.g.restorePart(part) }

// Restore starts the player's restore on the box, or fails the action.
func (e *entryGame) Restore(box int, p registry.Block) {
	e.g.restoreStart(e.kind, box, p)
	e.noticed = true
}
func (e *entryGame) InstallPart(id string, place registry.PartPlace, at int, model string) int {
	return e.g.installPart(id, place, at, model)
}

// CutPower cuts the site's power, a drawn duration drawn on the stream of
// the event being fired and its occurrence.
func (e *entryGame) CutPower(site int, d registry.DurationRange) bool {
	return e.g.cutPower(site, e.g.drawDuration(e.origin, d))
}

// StartOutage starts a network outage at the site, a drawn duration drawn
// on the stream of the event being fired and its occurrence.
func (e *entryGame) StartOutage(site int, d registry.DurationRange) bool {
	return e.g.startOutage(site, e.g.drawDuration(e.origin, d))
}

// change puts box in c.To from tick from: its backlog dropped, its
// generation bumped so that every completion scheduled before is ignored,
// a completion queued c.For later when c.For is above 0, and for a resize,
// billed at c.Size from now and brought up at it.
func (g *Game) change(i int, c registry.BoxChange, from int64, player bool) {
	g.endBoot(i)
	b := &g.boxes[i]
	if b.state == registry.BoxRestoring {
		// A restoring box leaves it by its recovery's end or failure only
		// (MS v0.5 §15.5): never by a change.
		panic(fmt.Sprintf("sim: box %s: a change to %v while restoring", b.id, c.To))
	}
	switch c.To {
	case registry.BoxDown, registry.BoxRestarting:
	case registry.BoxResizing:
		if c.Size == "" {
			panic(fmt.Sprintf("sim: box %s: a resize without a size", b.id))
		}
		g.sizeOf(c.Size)
		b.billed = c.Size
	default:
		panic(fmt.Sprintf("sim: box %s: a change to %v", b.id, c.To))
	}
	b.state = c.To
	b.backlog = 0
	g.dropIO(i)
	b.gen++
	b.own = player
	b.pending = -1
	if c.For > 0 {
		b.pending = from + seconds(c.For)
	}
}

// complete applies box i's completion: the box up, at the size it is billed
// at, and the player's own restart or resize announced. A completion whose
// generation is no longer the box's is dropped unapplied. A site box that
// cannot run, for a failed part, goes back down instead, with no return
// and nothing announced.
func (g *Game) complete(i int, gen int64) {
	b := &g.boxes[i]
	if gen != b.gen || b.pending != g.tick {
		return
	}
	g.endBoot(i)
	if !g.runs(i) {
		g.change(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
		return
	}
	was, own := b.state, b.own
	b.state = registry.BoxUp
	b.size = b.billed
	b.gen++
	b.own = false
	b.pending = -1
	if own {
		kind := actionRestart
		if was == registry.BoxResizing {
			kind = actionResize
		}
		g.actionCompleted(kind, b.id)
	}
}

// oom is the out-of-memory killer: the box is restarting from the next tick
// for its boot time, its backlog dropped; no one's change, so nothing
// announces it.
func (g *Game) oom(i int, t int64) {
	g.change(i, registry.BoxChange{To: registry.BoxRestarting, For: g.boxes[i].spec.BootTime}, t+1, false)
}

// fire fires event i on its target, or occurrence n of a background event,
// and records whether it had an effect.
func (g *Game) fire(i, n int) {
	ev := &g.events[i]
	eg := &entryGame{g: g, origin: pushOrigin{kind: originEvent, index: int64(i), sub: int64(n)}, canPush: true}
	o := EventFiredWithoutEffect
	if ev.impl.Fire(eg, ev.target, ev.params) {
		o = EventFiredWithEffect
	}
	if ev.background {
		ev.occOutcome[n] = o
		return
	}
	ev.outcome = o
}

// apply applies queued player action i: an alert action, or a box action
// it announces.
func (g *Game) apply(i int) {
	a := &g.actions[i]
	switch a.route {
	case routeAlert:
		g.applyAlert(a)
		return
	case routeOffer:
		g.answerOffer(a.target, a.impl.(registry.OfferAction).Accepts())
		return
	case routeHardware:
		g.applyHardwareAction(a.Kind, a.impl.(registry.HardwareAction), a.targetKind, a.target, a.Params)
		return
	case routePolicy:
		if _, run := a.impl.(registry.PolicyRun); run {
			g.backupNow(a.Target)
			return
		}
		g.applyPolicy(a.Target, a.Params)
		return
	}
	if _, ok := a.impl.(registry.RecoveryExcluded); ok {
		if reason := g.recoveryReason(a.target); reason != "" {
			g.actionFailed(a.Kind, a.target, reason)
			return
		}
	}
	eg := &entryGame{g: g, player: true, kind: a.Kind}
	a.impl.Apply(eg, a.target, a.Params)
	if eg.noticed {
		return
	}
	size, upAt := "", int64(-1)
	if eg.changed {
		if eg.last.To == registry.BoxResizing {
			size = eg.last.Size
		}
		upAt = g.boxes[a.target].pending
	}
	g.actionStarted(a.Kind, a.Target, size, upAt)
}

// Queue queues a player action, already checked by its caller, for the
// tick the game is at: it is applied in that tick's queue phase, after the
// actions queued before it. An answer targets an open offer, a hardware
// action a box, a site or a part, any other action a box. An action of an
// unknown kind, on an unknown target or on an offer not open was not
// checked, a bug that panics.
func (g *Game) Queue(a Action) {
	e, err := g.set.Actions.Lookup(a.Kind)
	if err != nil {
		panic(fmt.Sprintf("sim: Queue: %v", err))
	}
	switch route := registry.RouteOf(e.Impl); route {
	case registry.RouteOffer:
		k, open := g.openOfferIndex(a.Target)
		if !open {
			panic(fmt.Sprintf("sim: Queue: no open offer %q", a.Target))
		}
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routeOffer, target: k})
	case registry.RoutePolicy:
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routePolicy})
	case registry.RouteHardware:
		kind, i, found := g.hardwareTarget(a.Target, e.Impl.(registry.HardwareAction).Targets())
		if !found {
			panic(fmt.Sprintf("sim: Queue: no target %q for %s", a.Target, a.Kind))
		}
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routeHardware, targetKind: kind, target: i})
	default:
		i, ok := g.boxByID[a.Target]
		if !ok {
			panic(fmt.Sprintf("sim: Queue: unknown box %q", a.Target))
		}
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routeBox, target: i})
	}
}

// Boxes lists the box ids, in scenario order: a box's index is its place
// here.
func (g *Game) Boxes() []string {
	ids := make([]string, len(g.boxes))
	for i := range g.boxes {
		ids[i] = g.boxes[i].id
	}
	return ids
}

// BoxState is box i's state.
func (g *Game) BoxState(i int) registry.BoxState { return g.boxes[i].state }

// BoxSize is box i's current size id.
func (g *Game) BoxSize(i int) string { return g.boxes[i].size }

// BoxProfile is the resource profile of box i's component (MS v0.5 §11.1).
func (g *Game) BoxProfile(i int) registry.Profile { return g.boxes[i].prof }

// OwnActionInProgress reports whether the player's own restart or resize is
// in progress on box i: what an action's precondition reads.
func (g *Game) OwnActionInProgress(i int) bool { return g.boxes[i].own }

// Readings are box i's latest sensor readings, sensors in registry order
// and readings in their observables' order; no data before the first
// minute.
func (g *Game) Readings(i int) []registry.Reading {
	return append([]registry.Reading(nil), g.boxes[i].readings...)
}

// SensorObservables lists, per sensor on every box in registry order, its
// name and its observables: the order of a box's readings.
func (g *Game) SensorObservables() []SensorObservables {
	out := make([]SensorObservables, len(g.sensors))
	for i, s := range g.sensors {
		out[i] = SensorObservables{Sensor: s.name, Observables: s.impl.Observables()}
	}
	return out
}

// SensorObservables is one sensor's observables.
type SensorObservables struct {
	Sensor      string
	Observables []string
}

// sample publishes every box's sensor readings for the minute that ended:
// from the box's sums over the ticks it was up, no data when it was up for
// none of them.
func (g *Game) sample() {
	for i := range g.boxes {
		b := &g.boxes[i]
		bm := g.boxMinute[i]
		m := registry.BoxMinute{Up: bm.Up, BusySum: bm.BusySum, MemShareSum: bm.MemShareSum}
		at := 0
		for _, s := range g.sensors {
			r := s.impl.Sample(m)
			if len(r) != s.n {
				panic(fmt.Sprintf("sim: sensor %s gave %d readings for %d observables", s.name, len(r), s.n))
			}
			copy(b.readings[at:], r)
			at += s.n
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

// Events lists each scenario event, in file order, with its drawn tick and
// whether it has fired, with or without effect, or not yet, or was left
// out.
func (g *Game) Events() []EventStatus {
	out := make([]EventStatus, len(g.events))
	for i := range g.events {
		e := &g.events[i]
		s := EventStatus{ID: e.id, Kind: e.kind, Target: g.targetID(e), Tick: e.tick, Outcome: e.outcome}
		if e.background {
			s.Occurrences = make([]OccurrenceStatus, len(e.occTicks))
			for n, t := range e.occTicks {
				o := e.occOutcome[n]
				s.Occurrences[n] = OccurrenceStatus{ID: OccurrenceID(e.id, n+1), Tick: t, Outcome: o}
				switch {
				case o == EventFiredWithEffect:
					s.Outcome = o
				case o == EventFiredWithoutEffect && s.Outcome != EventFiredWithEffect:
					s.Outcome = o
				}
			}
		}
		out[i] = s
	}
	return out
}

// OccurrenceID is the id of a background event's occurrence n, counted
// from 1 (specification_background_occurrences): anything it opens takes it.
func OccurrenceID(event string, n int) string { return event + ":" + strconv.Itoa(n) }

// targetID is the id of an event's target, empty for none.
func (g *Game) targetID(e *event) string {
	switch {
	case e.target < 0:
		return ""
	case e.impl.Target() == registry.TargetSegment:
		return g.segments[e.target].ID
	case e.impl.Target() == registry.TargetPart:
		return g.hw.parts[e.target].id
	case e.impl.Target() == registry.TargetSite:
		return g.sc.Hardware.Sites[e.target].ID
	case e.impl.Target() == registry.TargetData:
		return registry.WhatData + g.disk.data[e.target].id
	case e.impl.Target() == registry.TargetBackup && e.target < len(g.disk.data):
		return registry.WhatData + g.disk.data[e.target].id
	case e.impl.Target() == registry.TargetBackup:
		return registry.WhatImage + g.boxes[e.target-len(g.disk.data)].id
	}
	return g.boxes[e.target].id
}
