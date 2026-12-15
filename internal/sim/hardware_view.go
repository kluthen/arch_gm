package sim

// @spec-link [[specification_v04_view_documents]]
// @spec-link [[req_hardware_player_view]]
// @spec-link [[rule_part_shows_its_model_facts]]
// @spec-link [[rule_pending_swap_shown]]
// @spec-link [[rule_battery_ends_shown]]
// @spec-link [[rule_omniscient_box_cause]]
// @spec-link [[rule_failure_curve_disclosure]]
// @spec-link [[rule_player_location]]
// @spec-link [[rule_player_view_costs_block]]
// @spec-link [[rule_hardware_work_shown_on_box]]

import (
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The reads below are the hardware as the views give it
// (specification_v04_view_documents); each is for a game with a hardware
// block, unless it says otherwise.

// Attended tells whether someone is on site k: the player, or its remote
// hands.
func (g *Game) Attended(k int) bool { return g.hardware.attended(k) }

// PartLabel names part i for the player: "Disk d1 of App server".
func (g *Game) PartLabel(i int) string { return g.hardware.partLabel(i) }

// PartPlace is where part i is installed: its site's index, and its box's
// index, −1 for a part installed on the site itself.
func (g *Game) PartPlace(i int) (site, box int) {
	p := &g.hardware.hw.parts[i]
	if p.place == registry.PlaceSite {
		return p.at, -1
	}
	return g.hardware.place(p.at), p.at
}

// PartFee is the monthly fee part i pays and whether it pays one: a line
// on a site that owns its network pays the price fixed when it was
// subscribed (its scenario model's for a line there at the start); a line
// on a shared site, which the rent covers, and any part bought once pay
// none.
func (g *Game) PartFee(i int) (money.Amount, bool) { return g.hardware.partFee(i) }

func (s *siteHardware) partFee(i int) (money.Amount, bool) {
	hw := s.hw
	p := &hw.parts[i]
	if !s.partKind(p.kind).Terms().Monthly {
		return 0, false
	}
	if p.place == registry.PlaceSite && !hw.upsFeedsGear[p.at] {
		return 0, false
	}
	if i >= hw.fixed {
		return p.fee, true
	}
	return hw.models[p.model].Price, true
}

// SitePower is site k's power in words (on, battery or off) and the tick
// its battery runs out, −1 when it is not on battery.
func (g *Game) SitePower(k int) (string, int64) {
	s := &g.hardware.hw.sites[k]
	return powerWords[s.power], s.batteryEnd
}

// Waiting is an action waiting for the player's arrival: its kind, its
// target's kind and index, and the target's id.
type Waiting struct {
	Kind       string
	TargetKind registry.TargetKind
	Target     int
	TargetID   string
}

// Location is the player's place: the site they are on, −1 when elsewhere
// or travelling; their trip's destination and arrival tick, Dest −1 when
// they are not travelling; and the actions waiting for the arrival, in the
// order they will apply.
type Location struct {
	Site   int
	Dest   int
	Arrive int64
	Then   []Waiting
}

// Location is the player's place and trip as the game is at.
func (g *Game) Location() Location { return g.hardware.location() }

func (s *siteHardware) location() Location {
	hw := s.hw
	l := Location{Site: hw.playerAt, Dest: -1}
	if tr := hw.trip; tr != nil {
		l.Dest, l.Arrive = tr.dest, tr.arrive
		for _, a := range tr.then {
			l.Then = append(l.Then, Waiting{Kind: a.kind, TargetKind: a.targetKind, Target: a.target,
				TargetID: s.hardwareTargetID(a.targetKind, a.target)})
		}
	}
	return l
}

// hardwareTargetID is the id of a hardware target: a box's, a site's or a
// part's.
func (s *siteHardware) hardwareTargetID(kind registry.TargetKind, target int) string {
	switch kind {
	case registry.TargetBox:
		return s.boxes.boxes[target].id
	case registry.TargetSite:
		return s.block.Sites[target].ID
	}
	return s.hw.parts[target].id
}

// Shelf is site k's spares on its shelf, per model, by the model's index
// among the scenario's.
func (g *Game) Shelf(k int) []int64 { return append([]int64(nil), g.hardware.hw.spares[k]...) }

// Delivery is what is on its way to a site: an order of parts, or a line
// subscribed and not yet installed (Count 1, Line set); its site's index,
// its model's id and the tick it arrives.
type Delivery struct {
	Site  int
	Model string
	Count int64
	At    int64
	Line  bool
}

// Deliveries are the orders in transit, in placing order, then the lines
// subscribed and not yet installed, in subscribing order.
func (g *Game) Deliveries() []Delivery { return g.hardware.deliveries() }

func (s *siteHardware) deliveries() []Delivery {
	hw := s.hw
	var out []Delivery
	for _, o := range hw.orders {
		out = append(out, Delivery{Site: o.site, Model: hw.models[o.model].ID, Count: o.count, At: o.at})
	}
	for _, l := range hw.lines {
		out = append(out, Delivery{Site: l.site, Model: hw.models[l.model].ID, Count: 1, At: l.at, Line: true})
	}
	return out
}

// ServiceFees are the service fees the company pays now, in booking
// order: each line in use but those on shared sites, then each support
// contract. Nil without hardware.
func (g *Game) ServiceFees() []ledger.ServiceFee { return g.serviceFees() }

// FailureCurve is the model's failure curve for the scenario's preset, and
// whether its rates are outages a year rather than a percent a year.
func (g *Game) FailureCurve(model string) (hardware.Curve, bool) {
	hw := g.hardware.hw
	m := hw.modelAt[model]
	return hw.curves[m], hw.perYear[m]
}

// RebuildHit tells, for site box i with a rebuild in progress, whether the
// unrecoverable-read-error draw made at its start hit; false, false when
// no rebuild is in progress.
func (g *Game) RebuildHit(i int) (hit, rebuilding bool) {
	s := &g.hardware
	if !s.siteBox(i) || s.work(i).kind != workRebuild {
		return false, false
	}
	return s.work(i).hit, true
}

// bootStart is the tick box i began restarting: its boot's end less its
// boot time.
func (s *siteHardware) bootStart(i int) int64 {
	return s.boxes.boxes[i].pending - seconds(s.boxes.boxes[i].spec.BootTime)
}
