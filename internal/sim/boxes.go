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

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// The action kinds whose completion the simulation announces: the boxes'.
const (
	actionRestart = boxes.ActionRestart
	actionResize  = boxes.ActionResize
)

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
	impl, target, params := g.schedule.firing(i)
	eg := &entryGame{g: g, origin: eventOrigin{index: int64(i), sub: int64(n)}, canPush: true}
	o := EventFiredWithoutEffect
	if impl.Fire(eg, target, params) {
		o = EventFiredWithEffect
	}
	g.schedule.fired(i, n, o)
}

// apply applies queued player action i: an alert action, or a box action
// it announces.
func (g *Game) apply(i int) {
	a := &g.actions[i]
	switch a.route {
	case routeAlert:
		g.monitoring.Apply(a.alertAction, a.cond, g.tick)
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
		k, open := g.marketView.Offers().OpenIndex(a.Target)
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

// SensorObservables is one sensor's observables.
type SensorObservables = boxes.SensorObservables

// The disks' reads, as the game's (specification_sim_disks).

// usedGB is the disk box i uses: its data, and the copies kept there.
func (g *Game) usedGB(i int) float64 { return g.disk.UsedGB(i) }

// capacityGB is box i's disk space in GB, and whether it is bounded.
func (g *Game) capacityGB(i int) (float64, bool) { return g.disk.CapacityGB(i) }

// ioRates is box i's I/O capacity for the tick.
func (g *Game) ioRates(i int) (iops, mbs float64) { return g.disk.IoRates(i) }
