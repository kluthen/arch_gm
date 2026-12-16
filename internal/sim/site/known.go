package site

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
)

// HwObservable is one observable a hardware sensor grants, on every
// target of its kind.
type HwObservable struct {
	Sensor registry.HardwareSensor
	Grant  string // the sensor's registry name
	Name   string
	On     registry.TargetKind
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
var powerWords = map[PowerState]string{PowerOn: "on", PowerBattery: "battery", PowerOff: "off"}

// arrayCodes and workCodes are an array's state and a box action's kind
// as a projection's values; a kind out of workCodes is not the hardware's.
var (
	arrayCodes = map[ArrayState]int64{ArrayOK: 1, ArrayDegraded: 2, ArrayRebuilding: 3, ArrayLost: 4}
	workCodes  = map[string]int64{ActionRebuild: 1, ActionReinstall: 2, ActionBoot: 3}
)

// The part statuses in words.
const (
	statusWorking = "working"
	statusFailed  = "failed"
)

// Attended tells whether someone is on site k: the player, or its remote
// hands.
func (s *Hardware) Attended(k int) bool {
	return s.hw.playerAt == k || s.block.Sites[k].RemoteHands != nil
}

// SensorReaches tells whether the hardware sensor's data reach the player
// from site k: the sensor covers it and the player reaches it.
func (s *Hardware) SensorReaches(k int) bool {
	return s.hw.known.sensed[k] && s.Reaches(s.hw.playerAt, k)
}

// KnownSite tells whether the state of site k's hardware is known to the
// player: the site attended, or covered by the hardware sensor and reached
// by the player.
func (s *Hardware) KnownSite(k int) bool {
	return s.Attended(k) || s.SensorReaches(k)
}

// ShownAction is the box action the player view shows on box i: the
// player's own (OwnAction); else, on a site box, the boot after the
// player's swap wherever the site, and any other boot where the site is
// known.
func (s *Hardware) ShownAction(i int) (OwnAction, bool) {
	if a, ok := s.OwnAction(i); ok {
		return a, true
	}
	if s.SiteBox(i) && s.boxes.State(i) == registry.BoxRestarting && !s.boxes.Own(i) &&
		(s.work(i).playerBoot || s.KnownSite(s.Place(i))) {
		return OwnAction{Kind: ActionBoot, UpAt: s.boxes.Pending(i), Started: s.bootStart(i)}, true
	}
	return OwnAction{}, false
}

// partWord is part i's status in words.
func (s *Hardware) partWord(i int) string {
	if s.hw.parts[i].failed {
		return statusFailed
	}
	return statusWorking
}

// HardwareWord is the state in words of the target an observable of the
// kind watches.
func (s *Hardware) HardwareWord(on registry.TargetKind, target int) string {
	switch on {
	case registry.TargetPart:
		return s.partWord(target)
	case registry.TargetBox:
		return string(s.ArrayState(target))
	}
	return powerWords[s.hw.sites[target].power]
}

// buildKnown sets which sites a hardware sensor covers, from each site's
// sensors (stage 3 admits only hardware sensors there), and the boxes'
// reach at the minute's end.
func (s *Hardware) buildKnown() {
	hw := s.hw
	hw.known.sensed = make([]bool, len(s.block.Sites))
	for k, st := range s.block.Sites {
		hw.known.sensed[k] = len(st.Sensors) > 0
	}
	hw.known.unseen = make([]bool, s.boxes.Count())
}

// MarkUnseen records, at a minute's end, which boxes the player cannot
// reach, as r answers: their readings for that minute are no data in the
// player view.
func (s *Hardware) MarkUnseen(r Reacher) {
	if s.hw == nil {
		return
	}
	for i := range s.boxes.Count() {
		s.hw.known.unseen[i] = !r.PlayerReaches(i)
	}
}

// TouchKnown marks the tick as one that may have changed what the player
// can know: a hardware instant, an event, an action or a box change.
func (s *Hardware) TouchKnown() {
	if s.hw != nil {
		s.hw.known.dirty = true
	}
}

// FollowKnown computes the projection after a tick that may have changed
// it, and moves hardware_rev by one when it differs from the one kept.
func (s *Hardware) FollowKnown() {
	if s.hw == nil || !s.hw.known.dirty {
		return
	}
	k := &s.hw.known
	k.dirty = false
	k.scratch = s.Project(k.scratch[:0])
	if !slices.Equal(k.scratch, k.kept) {
		k.rev++
		k.kept, k.scratch = k.scratch, k.kept
	}
}

// KeepKnown keeps the projection of the state as it is, at the game's
// start and at a restore, with the boxes' reach for the minute that ended
// last, as r answers.
func (s *Hardware) KeepKnown(r Reacher) {
	if s.hw == nil {
		return
	}
	k := &s.hw.known
	k.dirty = false
	k.kept = s.Project(k.kept[:0])
	s.MarkUnseen(r)
}

// Project appends the known-state projection to p: the player's place and
// trip; per site whether it is known and, where it is, its power and the
// end of its battery; per part its model and install instant, and its
// status where its site is known; per site box its array's state where
// its site is known; the spares, the orders in transit and the lines
// subscribed; each ticket's status and instants; per box the kind and end
// of the rebuild, reinstall or boot the view shows. Lists are prefixed
// with their length, so two projections are equal exactly when the player
// could tell no difference.
func (s *Hardware) Project(p []int64) []int64 {
	hw := s.hw
	p = append(p, int64(hw.playerAt))
	if tr := hw.trip; tr != nil {
		p = append(p, 1, int64(tr.dest), tr.arrive, int64(len(tr.then)))
		for _, a := range tr.then {
			p = append(p, int64(a.TargetKind), int64(a.Target))
		}
	} else {
		p = append(p, 0)
	}
	known := make([]bool, len(hw.sites))
	for k := range hw.sites {
		known[k] = s.KnownSite(k)
		if !known[k] {
			p = append(p, 0)
			continue
		}
		st := &hw.sites[k]
		p = append(p, 1, int64(st.power), st.batteryEnd)
	}
	p = append(p, int64(len(hw.parts)))
	for i := range hw.parts {
		pt := &hw.parts[i]
		p = append(p, int64(pt.model), pt.installed)
		if known[s.TargetSite(registry.TargetPart, i)] {
			p = append(p, boolCode(pt.failed))
		}
	}
	for i := range s.boxes.Count() {
		if s.SiteBox(i) && known[s.Place(i)] {
			p = append(p, arrayCodes[s.ArrayState(i)])
		}
	}
	p = s.projectSupplies(p)
	for i := range s.boxes.Count() {
		a, ok := s.ShownAction(i)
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
func (s *Hardware) projectSupplies(p []int64) []int64 {
	hw := s.hw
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
