package sim

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// The joins between the site hardware (package site) and the rest of the game:
// the Game methods that read the hardware together with the boxes, the
// segments, the actions or the notices, and the hardware's section, ticket and
// rebuild commands.
//
// @spec-link [[specification_sim_site_api]]
// @spec-link [[module_simulation]]

// BoxCause is why box i is down or does not serve, read by the omniscient
// view: array_lost when its array is lost, else part when every one of its
// power supplies has failed, else power when its site is off, else crash;
// unreachable for an up site box a caller cannot reach; empty otherwise.
func (g *Game) BoxCause(i int) string {
	if g.fleet.State(i) == registry.BoxUp && g.hardware.Power().Place(i) != outside && !g.boxlife.Serves(i) {
		return site.CauseUnreachable
	}
	if g.fleet.State(i) != registry.BoxDown {
		return ""
	}
	if g.boxlife.Encrypted(i) {
		return site.CauseEncrypted
	}
	return g.hardware.Power().HardwareCause(i)
}

// Parts lists the game's parts, in the part list's order; nil without
// hardware.
func (g *Game) Parts() []PartStatus { return g.hardware.Parts().Status() }

// ArrayState is box i's array state, empty for a box with no site:
// rebuilding while the player's rebuild runs on an array not lost.
func (g *Game) ArrayState(i int) ArrayState { return g.hardware.Work().ArrayState(i) }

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
func (g *Game) buildReach() {
	if !g.hardware.HasHardware() {
		return
	}
	callers := make([][]int, g.fleet.Count())
	segs := g.market.Segments()
	for i := range segs.Len() {
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			path := sv.Journey(k).Path()
			for _, st := range path {
				callers[st.Box] = appendNew(callers[st.Box], traffic.CallerBox(path, st))
			}
		}
	}
	g.addWorkloadCallers(callers)
	n := len(g.hardware.Facts())
	g.hardware.OpenReach(callers)
	g.afterSite(n)
}

// markFrom hands traffic what its marks read: the site's reach once the
// boxes' callers are known, a game with hardware; the boxes' life when a
// box can be restoring for them, a game with hardware or backups. It runs
// once the reach and the disks are built.
func (g *Game) markFrom() {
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

// PlayerReaches tells whether the player reaches box i, its metrics and a
// remote action: boxlife's answer.
func (g *Game) PlayerReaches(i int) bool { return g.boxlife.PlayerReaches(i) }

// OwnWorkInProgress tells whether the player's own rebuild or reinstall,
// its boot included, is in progress on box i: what rebuild_array's
// precondition reads.
func (g *Game) OwnWorkInProgress(i int) bool { return g.hardware.Work().OwnWorkInProgress(i) }

// SiteBox tells whether box i stands on a site, with an array.
func (g *Game) SiteBox(i int) bool { return g.hardware.Parts().SiteBox(i) }

// answers tells whether site box i answers the player's restart: on its
// site by hand; from afar when reached, powered, with a working power
// supply and its array not lost.
func (g *Game) answers(i int) bool {
	s := &g.hardware
	if !s.Parts().SiteBox(i) || s.Player().At() == s.Power().Place(i) {
		return true
	}
	return g.consoleAnswers(i) && !s.Arrays().ArrayLost(i)
}

// consoleAnswers tells whether site box i's console answers the player:
// on its site by hand; from afar when reached and powered, a working power
// supply on a powered site, whatever its array.
func (g *Game) consoleAnswers(i int) bool {
	s := &g.hardware
	if s.Player().At() == s.Power().Place(i) {
		return true
	}
	return g.PlayerReaches(i) && s.Power().SitePowered(i) && s.Parts().Powered(i)
}

// actionFailed emits action_failed for the player's action of that kind on
// box i, with the reason; its text names the action and the reason in words
// ("could not reach" is for unreachable alone, MS v0.5 §21.4).
func (g *Game) actionFailed(kind string, i int, reason string) {
	id, label := g.fleet.ID(i), g.sc.Architecture.Boxes[i].Label
	text := site.ActionFailedText(kind, label, reason)
	g.notify(NoticeActionFailed, Warning, text, Field{Name: "kind", Value: kind}, Field{Name: "target", Value: id}, Field{Name: "reason", Value: reason})
}

// durabilitySite answers durability's site joins (durability.SiteAsks): a site box's
// console and an action failed, the coordinator's, with no durability rule
// in it.
type durabilitySite struct{ g *Game }

func (s durabilitySite) ConsoleAnswers(i int) bool { return s.g.consoleAnswers(i) }

func (s durabilitySite) ActionFailed(kind string, i int, reason string) {
	s.g.actionFailed(kind, i, reason)
}

func (e *entryGame) Answers(box int) bool { return e.g.answers(box) }

func (e *entryGame) ActionFailed(box int, reason string) {
	e.g.actionFailed(e.mustAct(box), box, reason)
	e.noticed = true
}

// RebuildArray applies the player's rebuild_array on the box: from afar it
// needs the console, checked before the site hardware is called; a reason
// the site hardware returns fails the action.
func (e *entryGame) RebuildArray(box int) {
	kind := e.mustAct(box)
	e.noticed = true
	if !e.g.consoleAnswers(box) {
		e.g.actionFailed(kind, box, registry.ReasonUnreachable)
		return
	}
	n := len(e.g.hardware.Facts())
	if reason := e.g.hardware.Work().RebuildArray(box, e.g.tick); reason != "" {
		e.g.actionFailed(kind, box, reason)
	}
	e.g.afterSite(n)
}

// mustAct is the kind of the player's action being applied on a site box;
// any other caller is a bug.
func (e *entryGame) mustAct(box int) string {
	if !e.player || e.kind == "" || !e.g.SiteBox(box) {
		panic(fmt.Sprintf("sim: a player's site box action on box %d, outside one", box))
	}
	return e.kind
}

// Supplied tells whether part i has a supplier: what open_ticket's
// precondition reads.
func (g *Game) Supplied(i int) bool { return g.hardware.Tickets().Supplied(i) }

// TicketOpen tells whether a ticket on part i is not closed yet, a known
// incident's included.
func (g *Game) TicketOpen(i int) bool { return g.hardware.Tickets().TicketOpen(i) }

// TicketTerms are what a ticket on part i opened at the tick the game is at
// would be: its supplier and the instant it is expected by; false for a
// part with no supplier.
func (g *Game) TicketTerms(i int) (SupplierRef, time.Time, bool) {
	return g.hardware.Tickets().TicketTerms(i, g.tick)
}

// Suppliers lists the suppliers in their derived order; nil without
// hardware.
func (g *Game) Suppliers() []Supplier { return g.hardware.Tickets().Suppliers() }

// Tickets lists every ticket of the game, in opening order; nil without
// hardware.
func (g *Game) Tickets() []Ticket { return g.hardware.Tickets().List() }

// OpenTicket opens the player's ticket on the part.
func (e *entryGame) OpenTicket(part int, about string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Tickets().OpenTicket(part, about, e.g.tick)
	e.g.afterSite(n)
}

// drawDuration is a power cut's duration in seconds: a fixed one as it is;
// a drawn one uniform in whole seconds over [from, to], both ends included,
// on power:<event id>:<n>, n the firing's occurrence counted from 1.
func (g *Game) drawDuration(o eventOrigin, d registry.DurationRange) int64 {
	if !d.Drawn() {
		return clk.Seconds(d.From)
	}
	key := "power:" + OccurrenceID(g.events[o.index].id, int(o.sub)+1)
	return rng.New(uint64(g.sc.Seed), key).Between(clk.Seconds(d.From), clk.Seconds(d.To))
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
