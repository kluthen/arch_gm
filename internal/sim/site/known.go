package site

// @spec-link [[req_hardware_player_view]]
// @spec-link [[rule_player_reaches_site_box]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// HwObservable is one observable a hardware sensor grants, on every
// target of its kind.
type HwObservable struct {
	Sensor registry.HardwareSensor
	Grant  string // the sensor's registry name
	Name   string
	On     registry.TargetKind
}

// Known is what follows the player's knowledge of the hardware
// (specification_known_hardware_projection): the sites the hardware sensor
// covers; hardware_rev, encoded last in the hardware section; the
// projection kept from the last tick that computed it, and a buffer for
// the next, both derived; dirty, set by a tick that may have changed the
// projection; and, per box, whether its latest minute ended while the player
// could not reach it. It reads every other type, none reads it.
// @spec-link [[specification_sim_site_front]]
type Known struct {
	parts   *Parts
	power   *Power
	reach   *Reach
	player  *Player
	orders  *Orders
	tickets *Tickets
	work    *Work
	// Handed when the game is built, read only.
	block *scenario.Hardware
	boxes *boxes.Fleet

	on bool
	// observables are the hardware sensors' observables, sensors in
	// registry order.
	observables []HwObservable
	sensed      []bool
	rev         int64
	kept        []int64
	scratch     []int64
	dirty       bool
	unseen      []bool
}

// The power states in words are the power's; the array states and the box
// actions are a projection's values; a kind out of workCodes is not the
// hardware's.
var (
	arrayCodes = map[ArrayState]int64{ArrayOK: 1, ArrayDegraded: 2, ArrayRebuilding: 3, ArrayLost: 4}
	workCodes  = map[string]int64{ActionRebuild: 1, ActionReinstall: 2, ActionBoot: 3}
)

// The part statuses in words.
const (
	statusWorking = "working"
	statusFailed  = "failed"
)

// newKnown makes the known state, reading every other inner type.
// @spec-link [[specification_sim_site_front]]
func newKnown(parts *Parts, power *Power, reach *Reach, player *Player, orders *Orders, tickets *Tickets, work *Work) *Known {
	return &Known{parts: parts, power: power, reach: reach, player: player, orders: orders, tickets: tickets, work: work}
}

// hand takes what the known state reads of the scenario and the boxes.
func (k *Known) hand(sc *scenario.Scenario, bx *boxes.Fleet) { k.block, k.boxes = sc.Hardware, bx }

// addObservables lists the hardware sensors' observables, sensors in
// registry order. A hardware sensor grants nothing on a box: its
// observables are its targets' (the game's observables).
// @spec-link [[rule_hardware_health_sensor]]
func (k *Known) addObservables(set *registry.Set) {
	for _, e := range set.Sensors.Entries() {
		if hs, ok := e.Impl.(registry.HardwareSensor); ok {
			for _, o := range hs.HardwareObservables() {
				k.observables = append(k.observables, HwObservable{Sensor: hs, Grant: e.Name, Name: o.Name, On: o.On})
			}
		}
	}
}

// build sets which sites a hardware sensor covers, from each site's
// sensors (stage 3 admits only hardware sensors there), and the boxes'
// reach at the minute's end.
func (k *Known) build() {
	k.on = true
	k.sensed = make([]bool, len(k.block.Sites))
	for i, st := range k.block.Sites {
		k.sensed[i] = len(st.Sensors) > 0
	}
	k.unseen = make([]bool, k.boxes.Count())
}

// Observable is the hardware sensors' observable at, in registry order, and
// ObservableCount their number.
func (k *Known) Observable(at int) HwObservable { return k.observables[at] }
func (k *Known) ObservableCount() int           { return len(k.observables) }

// Rev is the frame's hardware_rev, and false in a game without a hardware
// block.
func (k *Known) Rev() (int64, bool) { return k.rev, k.on }

// Unseen tells whether box i's latest minute ended while the player could
// not reach it; false without hardware.
// @spec-link [[rule_absent_data_is_data]]
func (k *Known) Unseen(i int) bool { return k.on && k.unseen[i] }

// SensorReaches tells whether the hardware sensor's data reach the player
// from site k: the sensor covers it and the player reaches it.
// @spec-link [[rule_hardware_health_sensor]]
func (k *Known) SensorReaches(site int) bool {
	return k.sensed[site] && k.reach.Reaches(k.player.At(), site)
}

// KnownSite tells whether the state of site k's hardware is known to the
// player: the site attended, or covered by the hardware sensor and reached
// by the player.
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
func (k *Known) KnownSite(site int) bool {
	return k.player.Attended(site) || k.SensorReaches(site)
}

// ShownAction is the box action the player view shows on box i: the
// player's own (OwnAction); else, on a site box, the boot after the
// player's swap wherever the site, and any other boot where the site is
// known.
// @spec-link [[rule_hardware_work_shown_on_box]]
func (k *Known) ShownAction(i int) (OwnAction, bool) {
	if a, ok := k.work.OwnAction(i); ok {
		return a, true
	}
	if k.parts.SiteBox(i) && k.boxes.State(i) == registry.BoxRestarting && !k.boxes.Own(i) &&
		(k.work.State(i).PlayerBoot || k.KnownSite(k.power.Place(i))) {
		return OwnAction{Kind: ActionBoot, UpAt: k.boxes.Pending(i), Started: k.work.BootStart(i)}, true
	}
	return OwnAction{}, false
}

// HardwareWord is the state in words of the target an observable of the
// kind watches.
func (k *Known) HardwareWord(on registry.TargetKind, target int) string {
	switch on {
	case registry.TargetPart:
		if k.parts.Failed(target) {
			return statusFailed
		}
		return statusWorking
	case registry.TargetBox:
		return string(k.work.ArrayState(target))
	}
	words, _ := k.power.SitePower(target)
	return words
}

// MarkUnseen records, at a minute's end, which boxes the player cannot
// reach, as r answers: their readings for that minute are no data in the
// player view.
// @spec-link [[rule_absent_data_is_data]]
func (k *Known) MarkUnseen(r Reacher) {
	if !k.on {
		return
	}
	for i := range k.boxes.Count() {
		k.unseen[i] = !r.PlayerReaches(i)
	}
}

// TouchKnown marks the tick as one that may have changed what the player
// can know: a hardware instant, an event, an action or a box change.
func (k *Known) TouchKnown() {
	if k.on {
		k.dirty = true
	}
}

// FollowKnown computes the projection after a tick that may have changed
// it, and moves hardware_rev by one when it differs from the one kept.
// @spec-link [[specification_known_hardware_projection]]
// @spec-link [[rule_hardware_rev_moves_on_known_change]]
func (k *Known) FollowKnown() {
	if !k.on || !k.dirty {
		return
	}
	k.dirty = false
	k.scratch = k.Project(k.scratch[:0])
	if !slices.Equal(k.scratch, k.kept) {
		k.rev++
		k.kept, k.scratch = k.scratch, k.kept
	}
}

// KeepKnown keeps the projection of the state as it is, at the game's
// start and at a restore, with the boxes' reach for the minute that ended
// last, as r answers.
func (k *Known) KeepKnown(r Reacher) {
	if !k.on {
		return
	}
	k.dirty = false
	k.kept = k.Project(k.kept[:0])
	k.MarkUnseen(r)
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
// @spec-link [[specification_known_hardware_projection]]
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
func (k *Known) Project(p []int64) []int64 {
	p = k.player.project(p)
	known := make([]bool, len(k.block.Sites))
	for site := range known {
		known[site] = k.KnownSite(site)
		if !known[site] {
			p = append(p, 0)
			continue
		}
		p = append(p, 1, int64(k.power.powerOf(site)), k.power.SiteBatteryEnd(site))
	}
	p = append(p, int64(k.parts.Count()))
	for i := range k.parts.Count() {
		p = append(p, int64(k.parts.ModelOf(i)), k.parts.Installed(i))
		if known[k.power.TargetSite(registry.TargetPart, i)] {
			p = append(p, boolCode(k.parts.Failed(i)))
		}
	}
	for i := range k.boxes.Count() {
		if k.parts.SiteBox(i) && known[k.power.Place(i)] {
			p = append(p, arrayCodes[k.work.ArrayState(i)])
		}
	}
	p = k.orders.project(p)
	p = k.tickets.project(p)
	for i := range k.boxes.Count() {
		a, ok := k.ShownAction(i)
		if code := workCodes[a.Kind]; ok && code > 0 {
			p = append(p, code, a.UpAt)
			continue
		}
		p = append(p, 0)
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

// encode writes hardware_rev, last in the hardware section.
func (k *Known) encode(e *codec.Encoder) { e.Int(k.rev) }

// decode reads hardware_rev, refusing a negative one.
func (k *Known) decode(d *codec.Decoder) {
	k.rev = d.Int()
	if d.Err() == nil && k.rev < 0 {
		d.Fail("hardware_rev %d", k.rev)
	}
}
