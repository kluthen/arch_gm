package sim

// @spec-link [[specification_known_hardware_projection]]
// @spec-link [[rule_hardware_rev_moves_on_known_change]]
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
// @spec-link [[rule_hardware_health_sensor]]
// @spec-link [[rule_hardware_work_shown_on_box]]
// @spec-link [[req_hardware_player_view]]
// @spec-link [[rule_player_reaches_site_box]]
// @spec-link [[rule_absent_data_is_data]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// hwObservable is one observable a hardware sensor grants, on every
// target of its kind.
type hwObservable struct {
	sensor registry.HardwareSensor
	grant  string // the sensor's registry name
	name   string
	on     registry.TargetKind
}

// knownState is what follows the player's knowledge of the hardware
// (specification_known_hardware_projection): the sites the hardware
// sensor covers; hardware_rev, encoded last in the hardware section; the
// projection kept from the last tick that computed it, and a buffer for
// the next, both derived; dirty, set by a tick that may have changed
// the projection; and, per box, whether its latest minute ended while the
// player could not reach it.
type knownState struct {
	sensed  []bool
	rev     int64
	kept    []int64
	scratch []int64
	dirty   bool
	unseen  []bool
}

// The power states in words, as the view and the sensor name them.
var powerWords = map[powerState]string{powerOn: "on", powerBattery: "battery", powerOff: "off"}

// arrayCodes and workCodes are an array's state and a box action's kind
// as a projection's values; a kind out of workCodes is not the hardware's.
var (
	arrayCodes = map[ArrayState]int64{ArrayOK: 1, ArrayDegraded: 2, ArrayRebuilding: 3, ArrayLost: 4}
	workCodes  = map[string]int64{actionRebuild: 1, actionReinstall: 2, actionBoot: 3}
)

// The part statuses in words.
const (
	statusWorking = "working"
	statusFailed  = "failed"
)

// attended tells whether someone is on site k: the player, or its remote
// hands.
func (g *Game) attended(k int) bool {
	return g.hw.playerAt == k || g.sc.Hardware.Sites[k].RemoteHands != nil
}

// sensorReaches tells whether the hardware sensor's data reach the player
// from site k: the sensor covers it and the player reaches it.
func (g *Game) sensorReaches(k int) bool {
	return g.hw.known.sensed[k] && g.reaches(g.hw.playerAt, k)
}

// KnownSite tells whether the state of site k's hardware is known to the
// player: the site attended, or covered by the hardware sensor and reached
// by the player.
func (g *Game) KnownSite(k int) bool {
	return g.attended(k) || g.sensorReaches(k)
}

// ShownAction is the box action the player view shows on box i: the
// player's own (OwnAction); else, on a site box, the boot after the
// player's swap wherever the site, and any other boot where the site is
// known.
func (g *Game) ShownAction(i int) (OwnAction, bool) {
	if a, ok := g.OwnAction(i); ok {
		return a, true
	}
	b := &g.fleet.boxes[i]
	if g.SiteBox(i) && b.state == registry.BoxRestarting && !b.own &&
		(g.work(i).playerBoot || g.KnownSite(g.place(i))) {
		return OwnAction{Kind: actionBoot, UpAt: b.pending, Started: g.bootStart(i)}, true
	}
	return OwnAction{}, false
}

// HardwareRev is the frame's hardware_rev, and false in a game without a
// hardware block.
func (g *Game) HardwareRev() (int64, bool) {
	if g.hw == nil {
		return 0, false
	}
	return g.hw.known.rev, true
}

// DisclosesFailureCurve tells whether the scenario shows the player each
// model's failure curve for its preset (rule_failure_curve_disclosure).
func (g *Game) DisclosesFailureCurve() bool {
	return g.sc.Hardware != nil && slices.Contains(g.sc.Hardware.Disclose, scenario.DiscloseFailureCurve)
}

// partWord is part i's status in words.
func (g *Game) partWord(i int) string {
	if g.hw.parts[i].failed {
		return statusFailed
	}
	return statusWorking
}

// hardwareWord is the state in words of the target an observable of the
// kind watches.
func (g *Game) hardwareWord(on registry.TargetKind, target int) string {
	switch on {
	case registry.TargetPart:
		return g.partWord(target)
	case registry.TargetBox:
		return string(g.ArrayState(target))
	}
	return powerWords[g.hw.sites[target].power]
}

// buildKnown sets which sites a hardware sensor covers, from each site's
// sensors (stage 3 admits only hardware sensors there), and the boxes'
// reach at the minute's end.
func (g *Game) buildKnown() {
	hw := g.hw
	hw.known.sensed = make([]bool, len(g.sc.Hardware.Sites))
	for k, s := range g.sc.Hardware.Sites {
		hw.known.sensed[k] = len(s.Sensors) > 0
	}
	hw.known.unseen = make([]bool, len(g.fleet.boxes))
}

// markUnseen records, at a minute's end, which boxes the player cannot
// reach: their readings for that minute are no data in the player view.
func (g *Game) markUnseen() {
	if g.hw == nil {
		return
	}
	for i := range g.fleet.boxes {
		g.hw.known.unseen[i] = !g.PlayerReaches(i)
	}
}

// touchKnown marks the tick as one that may have changed what the player
// can know: a hardware instant, an event, an action or a box change.
func (g *Game) touchKnown() {
	if g.hw != nil {
		g.hw.known.dirty = true
	}
}

// followKnown computes the projection after a tick that may have changed
// it, and moves hardware_rev by one when it differs from the one kept.
func (g *Game) followKnown() {
	if g.hw == nil || !g.hw.known.dirty {
		return
	}
	k := &g.hw.known
	k.dirty = false
	k.scratch = g.project(k.scratch[:0])
	if !slices.Equal(k.scratch, k.kept) {
		k.rev++
		k.kept, k.scratch = k.scratch, k.kept
	}
}

// keepKnown keeps the projection of the state as it is, at the game's
// start and at a restore, with the boxes' reach for the minute that ended
// last.
func (g *Game) keepKnown() {
	if g.hw == nil {
		return
	}
	k := &g.hw.known
	k.dirty = false
	k.kept = g.project(k.kept[:0])
	g.markUnseen()
}

// project appends the known-state projection to p: the player's place and
// trip; per site whether it is known and, where it is, its power and the
// end of its battery; per part its model and install instant, and its
// status where its site is known; per site box its array's state where
// its site is known; the spares, the orders in transit and the lines
// subscribed; each ticket's status and instants; per box the kind and end
// of the rebuild, reinstall or boot the view shows. Lists are prefixed
// with their length, so two projections are equal exactly when the player
// could tell no difference.
func (g *Game) project(p []int64) []int64 {
	hw := g.hw
	p = append(p, int64(hw.playerAt))
	if tr := hw.trip; tr != nil {
		p = append(p, 1, int64(tr.dest), tr.arrive, int64(len(tr.then)))
		for _, a := range tr.then {
			p = append(p, int64(a.targetKind), int64(a.target))
		}
	} else {
		p = append(p, 0)
	}
	known := make([]bool, len(hw.sites))
	for k := range hw.sites {
		known[k] = g.KnownSite(k)
		if !known[k] {
			p = append(p, 0)
			continue
		}
		s := &hw.sites[k]
		p = append(p, 1, int64(s.power), s.batteryEnd)
	}
	p = append(p, int64(len(hw.parts)))
	for i := range hw.parts {
		pt := &hw.parts[i]
		p = append(p, int64(pt.model), pt.installed)
		if known[g.targetSite(registry.TargetPart, i)] {
			p = append(p, boolCode(pt.failed))
		}
	}
	for i := range g.fleet.boxes {
		if g.SiteBox(i) && known[g.place(i)] {
			p = append(p, arrayCodes[g.ArrayState(i)])
		}
	}
	p = g.projectSupplies(p)
	for i := range g.fleet.boxes {
		a, ok := g.ShownAction(i)
		if code := workCodes[a.Kind]; ok && code > 0 {
			p = append(p, code, a.UpAt)
			continue
		}
		p = append(p, 0)
	}
	return p
}

// projectSupplies appends the spares, the orders in transit, the lines
// subscribed and each ticket's status and instants to p, each list
// prefixed with its length.
func (g *Game) projectSupplies(p []int64) []int64 {
	hw := g.hw
	for _, shelf := range hw.spares {
		p = append(p, shelf...)
	}
	p = append(p, int64(len(hw.orders)))
	for _, o := range hw.orders {
		p = append(p, int64(o.site), int64(o.model), o.count, o.at)
	}
	p = append(p, int64(len(hw.lines)))
	for _, l := range hw.lines {
		p = append(p, int64(l.site), int64(l.model), l.at)
	}
	p = append(p, int64(len(hw.tickets)))
	for _, t := range hw.tickets {
		p = append(p, int64(t.status), t.expected, t.knownAt, t.closed)
	}
	return p
}

// boolCode is a flag as a projection's value.
func boolCode(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
