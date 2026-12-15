package sim

// @spec-link [[specification_site_reachability]]
// @spec-link [[rule_site_box_serves_when_reachable]]
// @spec-link [[rule_player_reaches_site_box]]
// @spec-link [[rule_network_outage_event]]
// @spec-link [[rule_down_box_fails_every_request]]
// @spec-link [[rule_box_changes_unannounced]]
// @spec-link [[api_hardware_game_surface]]
// @spec-link [[specification_site_power_state]]
// @spec-link [[rule_reach_per_call]]

import "github.com/kluthen/arch_gm/internal/registry"

// The part kinds of a site's network gear, equal to their registry names.
const (
	kindSwitch = "switch"
	kindLine   = "isp_line"
)

// outside is the place of what stands on no site: the cloud, the
// segments, and the player elsewhere.
const outside = -1

// buildReach lists each box's callers, from every segment's call trees:
// the segments (outside) for a journey's first step, the box of the step
// that calls it for the others; then hands them to the hardware, which
// sets the boxes' reach flags (siteHardware.openReach). It runs once the
// segments are built.
func (g *Game) buildReach() {
	if g.hardware.hw == nil {
		return
	}
	callers := make([][]int, len(g.fleet.boxes))
	for i := range g.market.segments {
		for _, j := range g.market.segments[i].journeys {
			for _, st := range j.path {
				callers[st.box] = appendNew(callers[st.box], callerBox(j.path, st))
			}
		}
	}
	g.addWorkloadCallers(callers)
	g.hardware.openReach(callers, g)
}

// openReach keeps each box's callers, puts the player on the scenario's
// site, then sets the boxes' reach flags.
func (s *siteHardware) openReach(callers [][]int, co hwPorts) {
	hw := s.hw
	hw.callers = callers
	hw.playerAt = outside
	if k, ok := s.siteIndex(s.block.PlayerAt); ok {
		hw.playerAt = k
	}
	s.updateReach(co)
}

// appendNew appends v to s when s does not hold it yet.
func appendNew(s []int, v int) []int {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

// callerBox is the box that makes step st's call, outside for a tree's
// first step.
func callerBox(path []pathStep, st pathStep) int {
	if st.caller < 0 {
		return outside
	}
	return path[st.caller].box
}

// updateReach sets each box's reach flag from the hardware state: whether
// one of its callers reaches it, or it has none; then each call's reach
// (markReach). It runs on every hardware change.
func (s *siteHardware) updateReach(co hwPorts) {
	hw := s.hw
	if hw.callers == nil {
		return
	}
	if hw.reached == nil {
		hw.reached = make([]bool, len(s.boxes.boxes))
	}
	for i := range s.boxes.boxes {
		hw.reached[i] = len(hw.callers[i]) == 0
		for _, c := range hw.callers[i] {
			if s.callReaches(c, i) {
				hw.reached[i] = true
				break
			}
		}
	}
	co.markReach()
}

// callReaches tells whether a call from box from (outside for a segment or
// a third party) reaches box to, only the callee's site checked (MS v0.5
// §7.5): a cloud box always; a site box on S needs internal(S) from a
// caller on S and online(S) from any other. A caller on a site cut off
// never takes a cloud box down.
func (s *siteHardware) callReaches(from, to int) bool {
	k := s.place(to)
	switch {
	case k == outside:
		return true
	case from != outside && s.place(from) == k:
		return s.internal(k)
	default:
		return s.online(k)
	}
}

// markReach marks each call class of the flow's input its call cannot
// reach as unreached: it fails, and the box's other classes are served.
func (g *Game) markReach() {
	defer g.markRestoring()
	defer g.markLost()
	if g.hardware.hw == nil || g.hardware.hw.callers == nil {
		return
	}
	mark := func(out int, path []pathStep) {
		cls := g.in.Journeys[out].Path
		for k, st := range path {
			cls[k].Unreached = !g.hardware.callReaches(callerBox(path, st), st.box)
		}
	}
	for i := range g.market.segments {
		for _, j := range g.market.segments[i].journeys {
			if j.out >= 0 {
				mark(j.out, j.path)
			}
		}
	}
	for i := range g.market.pushes {
		p := &g.market.pushes[i]
		for k, j := range g.market.segments[p.segment].journeys {
			mark(p.out+k, j.path)
		}
	}
	g.markWorkloadReach()
}

// serves tells whether box i serves this tick: up and reached by one of
// its callers.
func (g *Game) serves(i int) bool {
	return g.fleet.boxes[i].state == registry.BoxUp && g.reachedByCallers(i)
}

// flowServes tells whether box i is in the flow's service this tick: it
// serves, or it is restoring, serving only the restore's classes (MS v0.5
// §15.5; the others are marked unreached).
func (g *Game) flowServes(i int) bool {
	st := g.fleet.boxes[i].state
	return (st == registry.BoxUp || st == registry.BoxRestoring) && g.reachedByCallers(i)
}

// reachedByCallers tells whether one of box i's callers reaches it, or it
// has none: no region outage cuts it off (durability's), and the
// hardware's reach flag (siteHardware.reached).
func (g *Game) reachedByCallers(i int) bool {
	if g.regionBlocks(i) {
		return false
	}
	return g.hardware.reached(i)
}

// reached is box i's reach flag, true without hardware or before the
// flags are set.
func (s *siteHardware) reached(i int) bool {
	return s.hw == nil || s.hw.reached == nil || s.hw.reached[i]
}

// reaches tells whether a call from a place reaches another, each a site's
// index or outside: within one site, internal(S); otherwise every site
// crossed, the caller's and the callee's, online.
func (s *siteHardware) reaches(from, to int) bool {
	if from != outside && from == to {
		return s.internal(from)
	}
	return (from == outside || s.online(from)) && (to == outside || s.online(to))
}

// internal tells whether site k's boxes reach one another: the site has no
// switch, or one of its switches works.
func (s *siteHardware) internal(k int) bool {
	return s.gearWorks(k, kindSwitch, true)
}

// online tells whether site k reaches the outside: internal(k), one of its
// lines works, and no network outage is in progress.
func (s *siteHardware) online(k int) bool {
	return s.internal(k) && s.gearWorks(k, kindLine, false) && s.hw.sites[k].outageEnd < 0
}

// gearWorks tells whether one of site k's parts of the kind works, not
// failed and powered; with none of the kind, whether none is enough.
func (s *siteHardware) gearWorks(k int, kind string, noneEnough bool) bool {
	listed := false
	for i := range s.hw.parts {
		p := &s.hw.parts[i]
		if p.place != registry.PlaceSite || p.at != k || p.kind != kind {
			continue
		}
		if !p.failed && s.gearPowered(k) {
			return true
		}
		listed = true
	}
	return !listed && noneEnough
}

// PlayerReaches tells whether the player reaches box i, its metrics and a
// remote action: not while a region outage cuts it off (durability's);
// then the hardware's say (siteHardware.playerReaches).
func (g *Game) PlayerReaches(i int) bool {
	if g.regionBlocks(i) {
		return false
	}
	return g.hardware.playerReaches(i)
}

// playerReaches tells whether the player reaches box i through the
// hardware: a box with no site always; a site box on S when the player is
// on S and internal(S), elsewhere and online(S), or on another site T and
// online(S) and online(T).
func (s *siteHardware) playerReaches(i int) bool {
	if s.place(i) == outside {
		return true
	}
	return s.reaches(s.hw.playerAt, s.place(i))
}

// startOutage starts a network outage at site k from tick t for dur
// seconds; during one, its end moved to the later of the two, with an
// effect only when it moves.
func (s *siteHardware) startOutage(k int, dur, t int64, co hwPorts) bool {
	st := &s.hw.sites[k]
	end := t + dur
	if st.outageEnd >= 0 && end <= st.outageEnd {
		return false
	}
	st.outageEnd = end
	s.plan(co)
	return true
}
