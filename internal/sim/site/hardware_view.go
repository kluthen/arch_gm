package site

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
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

// The reads below are the hardware as the views give it
// (specification_v04_view_documents); each is for a game with a hardware
// block, unless it says otherwise.

// PartFee is the monthly fee part i pays and whether it pays one: a line
// on a site that owns its network pays the price fixed when it was
// subscribed (its scenario model's for a line there at the start); a line
// on a shared site, which the rent covers, and any part bought once pay
// none.
func (s *Hardware) PartFee(i int) (money.Amount, bool) {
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
func (s *Hardware) Location() Location {
	hw := s.hw
	l := Location{Site: hw.playerAt, Dest: -1}
	if tr := hw.trip; tr != nil {
		l.Dest, l.Arrive = tr.dest, tr.arrive
		for _, a := range tr.then {
			l.Then = append(l.Then, Waiting{Kind: a.Kind, TargetKind: a.TargetKind, Target: a.Target,
				TargetID: s.hardwareTargetID(a.TargetKind, a.Target)})
		}
	}
	return l
}

// hardwareTargetID is the id of a hardware target: a box's, a site's or a
// part's.
func (s *Hardware) hardwareTargetID(kind registry.TargetKind, target int) string {
	switch kind {
	case registry.TargetBox:
		return s.boxes.ID(target)
	case registry.TargetSite:
		return s.block.Sites[target].ID
	}
	return s.hw.parts[target].id
}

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
func (s *Hardware) Deliveries() []Delivery {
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

// bootStart is the tick box i began restarting: its boot's end less its
// boot time.
func (s *Hardware) bootStart(i int) int64 {
	return s.boxes.Pending(i) - clock.Seconds(s.boxes.BoxSpec(i).BootTime)
}
