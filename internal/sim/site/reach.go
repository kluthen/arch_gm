package site

// @spec-link [[rule_down_box_fails_every_request]]
// @spec-link [[rule_box_changes_unannounced]]
// @spec-link [[api_hardware_game_surface]]
// @spec-link [[specification_site_power_state]]

import "github.com/kluthen/arch_gm/internal/sim/boxes"

// The part kinds of a site's network gear, equal to their registry names.
const (
	KindSwitch = "switch"
	KindLine   = "isp_line"
)

// Reach is what the sites' network gear lets through: whether a call from
// one place reaches another, each box's reach flag and the reach's revision
// (specification_site_reachability). It reads the parts, the power and the
// player's place.
// @spec-link [[specification_sim_site_front]]
type Reach struct {
	inv    *Inventory
	power  *Power
	player *Player
	boxes  *boxes.Fleet

	// callers are each box's callers, a box's index or outside for the
	// segments; reached is each box's reach flag, set on every hardware
	// change. Derived, not encoded.
	callers [][]int
	reached []bool
	// rev is the reach's revision: it moves at each replan that sets the
	// boxes' reach flags, after every command, so a reader of the reach
	// (the flow's marks) knows when to ask again. Derived, never encoded.
	rev uint64
}

// newReach makes the reach, reading the inventory, the power and the player's
// place.
// @spec-link [[specification_sim_site_front]]
func newReach(inv *Inventory, power *Power, player *Player) *Reach {
	return &Reach{inv: inv, power: power, player: player}
}

// hand takes the boxes the reach flags are set for.
func (r *Reach) hand(bx *boxes.Fleet) { r.boxes = bx }

// open keeps each box's callers; the boxes' reach flags follow as the
// hardware replans.
func (r *Reach) open(callers [][]int) { r.callers = callers }

// replan sets each box's reach flag, whether one of its callers reaches it
// or it has none, once the boxes' callers are known; the revision moves.
// @spec-link [[specification_site_reachability]]
// @spec-link [[rule_site_box_serves_when_reachable]]
func (r *Reach) replan() {
	if r.callers == nil {
		return
	}
	r.rev++
	if r.reached == nil {
		r.reached = make([]bool, r.boxes.Count())
	}
	for i := range r.boxes.Count() {
		r.reached[i] = len(r.callers[i]) == 0
		for _, c := range r.callers[i] {
			if r.CallReaches(c, i) {
				r.reached[i] = true
				break
			}
		}
	}
}

// CallReaches tells whether a call from box from (outside for a segment or
// a third party) reaches box to, only the callee's site checked (MS v0.5
// §7.5): a cloud box always; a site box on S needs internal(S) from a
// caller on S and online(S) from any other. A caller on a site cut off
// never takes a cloud box down.
// @spec-link [[specification_site_reachability]]
// @spec-link [[rule_site_box_serves_when_reachable]]
// @spec-link [[rule_reach_per_call]]
func (r *Reach) CallReaches(from, to int) bool {
	k := r.power.Place(to)
	switch {
	case k == Outside:
		return true
	case from != Outside && r.power.Place(from) == k:
		return r.Internal(k)
	default:
		return r.Online(k)
	}
}

// Rev is the reach's revision: it moves at each replan that sets the
// boxes' reach flags, so CallReaches may answer otherwise only once it
// moved.
func (r *Reach) Rev() uint64 { return r.rev }

// HasCallers tells whether the boxes' callers are known: the reach flags are
// set on every hardware change.
func (r *Reach) HasCallers() bool { return r.callers != nil }

// Reached is box i's reach flag, true without hardware or before the
// flags are set.
func (r *Reach) Reached(i int) bool {
	return r.reached == nil || r.reached[i]
}

// Reaches tells whether a call from a place reaches another, each a site's
// index or outside: within one site, internal(S); otherwise every site
// crossed, the caller's and the callee's, online.
// @spec-link [[rule_player_reaches_site_box]]
func (r *Reach) Reaches(from, to int) bool {
	if from != Outside && from == to {
		return r.Internal(from)
	}
	return (from == Outside || r.Online(from)) && (to == Outside || r.Online(to))
}

// Internal tells whether site k's boxes reach one another: the site has no
// switch, or one of its switches works.
func (r *Reach) Internal(k int) bool {
	return r.gearWorks(k, KindSwitch, true)
}

// Online tells whether site k reaches the outside: internal(k), one of its
// lines works, and no network outage is in progress.
// @spec-link [[rule_network_outage_event]]
func (r *Reach) Online(k int) bool {
	return r.Internal(k) && r.gearWorks(k, KindLine, false) && !r.power.outageRunning(k)
}

// gearWorks tells whether one of site k's parts of the kind works, not
// failed and powered; with none of the kind, whether none is enough.
func (r *Reach) gearWorks(k int, kind string, noneEnough bool) bool {
	listed, working := r.inv.gear(k, kind)
	if working && r.power.GearPowered(k) {
		return true
	}
	return !listed && noneEnough
}

// Reacher answers whether the player reaches a box: the site hardware asks
// it once a minute (MarkUnseen); boxlife answers, a cloud region's outage,
// above the site, cutting a box off (MS v0.5.2 §5.4).
type Reacher interface {
	PlayerReaches(i int) bool
}

// PlayerReaches tells whether the player reaches box i through the
// hardware: a box with no site always; a site box on S when the player is
// on S and internal(S), elsewhere and online(S), or on another site T and
// online(S) and online(T).
// @spec-link [[specification_site_reachability]]
// @spec-link [[rule_player_reaches_site_box]]
func (r *Reach) PlayerReaches(i int) bool {
	if r.power.Place(i) == Outside {
		return true
	}
	return r.Reaches(r.player.At(), r.power.Place(i))
}
