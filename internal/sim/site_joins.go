package sim

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// The joins between the site hardware (package site) and the rest of the game:
// the coordinator's commands and builders that take the hardware together with
// the boxes, the segments or the notices, and the hardware's section. The
// reads are on the join types (player_reads.go).
//
// @spec-link [[specification_sim_site_api]]

// hardwareSection is the hardware's optional state section
// (specification_hardware_state_section), the site package's Encode and
// Decode (the order of its parts is there).
var hardwareSection = &optionalSection{
	name:    "hardware",
	present: func(s *scenario.Scenario) bool { return s.Hardware != nil },
	encode:  func(g *Game, e *encoder) { g.hardware.Encode(e) },
	decode:  func(g *Game, d *decoder) { g.decodeHardware(d) },
}

// decodeHardware reads the hardware section, refusing a value out of its
// range, then checks it against the boxes, sets the earliest pending
// instant and derives the projection kept for hardware_rev.
// @spec-link [[module_simulation]]
func (g *Game) decodeHardware(d *decoder) {
	if !g.hardware.Decode(d, g.tick) {
		return
	}
	for i := range g.fleet.Count() {
		if d.Err() == nil && g.fleet.State(i) == registry.BoxUp && !g.boxlife.Runs(i) {
			d.Fail("box %s up and unable to run", g.fleet.ID(i))
		}
	}
	g.afterSite(len(g.hardware.Facts()))
	if d.Err() == nil {
		g.hardware.Known().KeepKnown(&g.boxlife)
	}
}

// buildReach lists each box's callers, from every segment's call trees:
// the segments (outside) for a journey's first step, the box of the step
// that calls it for the others; then hands them to the hardware
// (site.Hardware.OpenReach), which sets the boxes' reach flags as it
// replans. It runs once the segments are built.
// @spec-link [[module_simulation]]
func buildReach(g *Game) {
	if !g.hardware.HasHardware() {
		return
	}
	callers := make([][]int, g.fleet.Count())
	segs := g.marketView.Segments()
	for i := range segs.Len() {
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			j := sv.Journey(k)
			path := make([]pathStep, j.PathLen()) // the whole path, off the tick
			for n := range path {
				path[n] = j.Step(n)
			}
			for _, st := range path {
				callers[st.Box] = appendNew(callers[st.Box], traffic.CallerBox(path, st))
			}
		}
	}
	addWorkloadCallers(g, callers)
	n := len(g.hardware.Facts())
	g.hardware.OpenReach(callers)
	g.afterSite(n)
}

// markFrom hands traffic what its marks read: the site's reach once the
// boxes' callers are known, a game with hardware; the boxes' life when a
// box can be restoring for them, a game with hardware or backups. It runs
// once the reach and the disks are built.
func markFrom(g *Game) {
	var s *site.Hardware
	var l *boxlife.Boxlife
	if g.hardware.Reach().HasCallers() {
		s = &g.hardware
	}
	if g.hardware.HasHardware() || g.disk.BackupsCanRun() {
		l = &g.boxlife
	}
	g.traffic.MarkFrom(s, l)
}

// actionFailed emits action_failed for the player's action of that kind on
// box i, with the reason; its text names the action and the reason in words
// ("could not reach" is for unreachable alone, MS v0.5 §21.4).
func (g *Game) actionFailed(kind string, i int, reason string) {
	id, label := g.fleet.ID(i), g.sc.Architecture.Boxes[i].Label
	text := site.ActionFailedText(kind, label, reason)
	g.outbox.Notify(g.tick, NoticeActionFailed, Warning, text, Field{Name: "kind", Value: kind}, Field{Name: "target", Value: id}, Field{Name: "reason", Value: reason})
}

// durabilitySite answers durability's site joins (durability.SiteAsks): a site box's
// console and an action failed, the coordinator's, with no durability rule
// in it.
type durabilitySite struct{ g *Game }

func (s durabilitySite) ConsoleAnswers(i int) bool {
	return s.g.hardware.ConsoleAnswers(i, &s.g.boxlife)
}

func (s durabilitySite) ActionFailed(kind string, i int, reason string) {
	s.g.actionFailed(kind, i, reason)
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
