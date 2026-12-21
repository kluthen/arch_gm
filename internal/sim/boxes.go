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
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The action kinds whose completion the simulation announces: the boxes'.
const (
	actionRestart = boxes.ActionRestart
	actionResize  = boxes.ActionResize
)

// eventOrigin is the event being fired: its index and its occurrence n
// (0 for an event that is not background).
type eventOrigin struct {
	index int64
	sub   int64
}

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
	origin  eventOrigin
	canPush bool
	// kind is the player's action being applied; noticed says the action
	// gave its own notice, in place of action_started.
	kind    string
	noticed bool
}

var _ registry.Game = (*entryGame)(nil)

func (e *entryGame) Tick() int64                        { return e.g.tick }
func (e *entryGame) BoxState(box int) registry.BoxState { return e.g.fleet.State(box) }
func (e *entryGame) BoxSize(box int) string             { return e.g.fleet.Size(box) }
func (e *entryGame) BootTime(box int) time.Duration     { return e.g.fleet.BootTime(box) }
func (e *entryGame) Change(box int, c registry.BoxChange) {
	e.g.changeBox(box, c, e.g.tick, e.player)
	e.last, e.changed = c, true
}

// The hardware surface (api_hardware_game_surface): no one's change, and
// no notice. Each runs a command of the site hardware, then hands on its
// facts (afterSite).
func (e *entryGame) FailPart(part int) bool {
	n := len(e.g.hardware.Facts())
	effect := e.g.hardware.FailPart(part)
	e.g.afterSite(n)
	return effect
}
func (e *entryGame) ReplacePart(part int, model string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Arrays().ReplacePart(part, model, e.g.tick, false)
	e.g.afterSite(n)
}
func (e *entryGame) RestorePart(part int) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Parts().RestorePart(part, e.g.tick)
	e.g.afterSite(n)
}

// Restore starts the player's restore on the box, or fails the action.
func (e *entryGame) Restore(box int, p registry.Block) {
	e.g.front.StartRestore(e.kind, box, p)
	e.noticed = true
}
func (e *entryGame) InstallPart(id string, place registry.PartPlace, at int, model string) int {
	n := len(e.g.hardware.Facts())
	i := e.g.hardware.Orders().InstallPart(id, place, at, model, e.g.tick)
	e.g.afterSite(n)
	return i
}

// CutPower cuts the site's power, a drawn duration drawn on the stream of
// the event being fired and its occurrence.
func (e *entryGame) CutPower(site int, d registry.DurationRange) bool {
	n := len(e.g.hardware.Facts())
	effect := e.g.hardware.Power().CutPower(site, e.g.drawDuration(e.origin, d), e.g.tick)
	if effect {
		e.g.afterSite(n)
	}
	return effect
}

// StartOutage starts a network outage at the site, a drawn duration drawn
// on the stream of the event being fired and its occurrence.
func (e *entryGame) StartOutage(site int, d registry.DurationRange) bool {
	n := len(e.g.hardware.Facts())
	effect := e.g.hardware.Power().StartOutage(site, e.g.drawDuration(e.origin, d), e.g.tick)
	if effect {
		e.g.afterSite(n)
	}
	return effect
}

// changeBox is box i's change of state to c.To from tick from, by command
// or fault: boxlife's change, the hardware's end of its boot, the box, its
// disk's I/O queue dropped.
func (g *Game) changeBox(i int, c registry.BoxChange, from int64, player bool) {
	g.boxlife.Change(i, c, from, player)
}

// complete applies box i's completion (boxlife's): the box up, at the size
// it is billed at, and the player's own restart or resize announced. A
// completion whose generation is no longer the box's is dropped unapplied.
// A site box that cannot run, for a failed part, goes back down instead,
// with no return and nothing announced.
func (g *Game) complete(i int, gen int64) {
	if kind, own := g.boxlife.Complete(i, gen, g.tick); own {
		g.actionCompleted(kind, g.fleet.ID(i))
	}
}

// oom is the out-of-memory killer: the box is restarting from the next tick
// for its boot time, its backlog dropped; no one's change, so nothing
// announces it.
func (g *Game) oom(i int, t int64) {
	g.changeBox(i, registry.BoxChange{To: registry.BoxRestarting, For: g.fleet.BootTime(i)}, t+1, false)
}

// fire fires event i on its target, or occurrence n of a background event,
// and records whether it had an effect.
func (g *Game) fire(i, n int) {
	ev := &g.events[i]
	eg := &entryGame{g: g, origin: eventOrigin{index: int64(i), sub: int64(n)}, canPush: true}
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
		g.monitoring.applyAlert(a, g.tick, g)
		return
	case routeOffer:
		g.answerOffer(a.target, a.impl.(registry.OfferAction).Accepts())
		return
	case routeHardware:
		g.applyHardwareAction(a.Kind, a.impl.(registry.HardwareAction), a.targetKind, a.target, a.Params)
		return
	case routePolicy:
		if _, run := a.impl.(registry.PolicyRun); run {
			g.front.BackupNow(a.Target, g.tick)
			return
		}
		g.front.Resave(a.Target, a.Params)
		return
	}
	if _, ok := a.impl.(registry.RecoveryExcluded); ok {
		if reason := g.front.Reads().RecoveryReason(a.target); reason != "" {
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
		upAt = g.fleet.Pending(a.target)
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
		k, open := g.market.Offers().OpenIndex(a.Target)
		if !open {
			panic(fmt.Sprintf("sim: Queue: no open offer %q", a.Target))
		}
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routeOffer, target: k})
	case registry.RoutePolicy:
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routePolicy})
	case registry.RouteHardware:
		kind, i, found := g.hardware.Player().HardwareTarget(a.Target, e.Impl.(registry.HardwareAction).Targets())
		if !found {
			panic(fmt.Sprintf("sim: Queue: no target %q for %s", a.Target, a.Kind))
		}
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routeHardware, targetKind: kind, target: i})
	default:
		i, ok := g.fleet.Index(a.Target)
		if !ok {
			panic(fmt.Sprintf("sim: Queue: unknown box %q", a.Target))
		}
		g.actions = append(g.actions, queuedAction{Action: a, impl: e.Impl, route: routeBox, target: i})
	}
}

// Boxes lists the box ids, in scenario order: a box's index is its place
// here.
func (g *Game) Boxes() []string { return g.fleet.IDs() }

// BoxState is box i's state.
func (g *Game) BoxState(i int) registry.BoxState { return g.fleet.State(i) }

// BoxSize is box i's current size id.
func (g *Game) BoxSize(i int) string { return g.fleet.Size(i) }

// BoxProfile is the resource profile of box i's component (MS v0.5 §11.1).
func (g *Game) BoxProfile(i int) registry.Profile { return g.fleet.Profile(i) }

// OwnActionInProgress reports whether the player's own restart or resize is
// in progress on box i: what an action's precondition reads.
func (g *Game) OwnActionInProgress(i int) bool { return g.fleet.Own(i) }

// Readings are box i's latest sensor readings, sensors in registry order
// and readings in their observables' order; no data before the first
// minute.
func (g *Game) Readings(i int) []registry.Reading {
	return append([]registry.Reading(nil), g.fleet.Readings(i)...)
}

// SensorObservables lists, per sensor on every box in registry order, its
// name and its observables: the order of a box's readings.
func (g *Game) SensorObservables() []SensorObservables { return g.fleet.SensorObservables() }

// SensorObservables is one sensor's observables.
type SensorObservables = boxes.SensorObservables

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
		return g.market.Segments().Seg(e.target).ID()
	case e.impl.Target() == registry.TargetPart:
		return g.hardware.Parts().ID(e.target)
	case e.impl.Target() == registry.TargetSite:
		return g.sc.Hardware.Sites[e.target].ID
	case e.impl.Target() == registry.TargetData:
		return registry.WhatData + g.disk.DataID(e.target)
	case e.impl.Target() == registry.TargetBackup && e.target < g.disk.DataCount():
		return registry.WhatData + g.disk.DataID(e.target)
	case e.impl.Target() == registry.TargetBackup:
		return registry.WhatImage + g.fleet.ID(e.target-g.disk.DataCount())
	}
	return g.fleet.ID(e.target)
}

// BoxID is box i's id.
func (g *Game) BoxID(i int) string { return g.fleet.ID(i) }

// BoxIndex is the index of the box of that id.
func (g *Game) BoxIndex(id string) (int, bool) { return g.fleet.Index(id) }

// SizeDiskGB is the size's disk, in GB.
func (g *Game) SizeDiskGB(size string) int64 { return g.fleet.SizeOf(size).DiskGB }

// The disks' reads, as the game's (specification_sim_disks).

// usedGB is the disk box i uses: its data, and the copies kept there.
func (g *Game) usedGB(i int) float64 { return g.disk.UsedGB(i) }

// capacityGB is box i's disk space in GB, and whether it is bounded.
func (g *Game) capacityGB(i int) (float64, bool) { return g.disk.CapacityGB(i) }

// ioRates is box i's I/O capacity for the tick.
func (g *Game) ioRates(i int) (iops, mbs float64) { return g.disk.IoRates(i) }

// diskObservable tells whether box i has a disk gauge.
func (g *Game) diskObservable(i int) bool { return g.disk.Observable(i) }

// DataGB is the disk box i's data and the copies kept there use, in GB.
func (g *Game) DataGB(i int) float64 { return g.disk.UsedGB(i) }

// Encrypted tells whether box i is encrypted by ransomware, from the tick
// the ransom note is given until an image restore or a reinstall clears it
// (boxlife's record).
func (g *Game) Encrypted(i int) bool { return g.boxlife.Encrypted(i) }

// StartPush starts a push from the event being fired.
func (e *entryGame) StartPush(segment int, p registry.Push) {
	if !e.canPush {
		panic("sim: StartPush outside an event")
	}
	e.g.startPush(market.NewPushOrigin(market.OriginEvent, e.origin.index, e.origin.sub), segment, p)
}

// OpenOffer opens the offer of the event being fired, or of its background
// occurrence, at the tick being processed, with offer_received. In an
// accept run (Options.Accept) the offer is accepted at once.
func (e *entryGame) OpenOffer() {
	if !e.canPush {
		panic("sim: OpenOffer outside an event")
	}
	g := e.g
	if k, accept := g.market.ReceiveOffer(int(e.origin.index), e.origin.sub, g.tick); accept {
		g.answerOffer(k, true)
	}
}
