package session

import (
	"cmp"
	"slices"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// GrantGame is the grant of a business observable: the game grants it.
const GrantGame = sim.GrantGame

// Observable is one observable of a view, as the state stream reads it
// after every tick.
type Observable struct {
	Name string // its stable name
	Unit string // percent, count, money or number
	// Grant is what grants it to the player view: GrantGame for a business
	// figure, a sensor's registry name for a box's reading sampled each
	// minute, empty for an omniscient-only quantity.
	Grant string
	index int  // its index in the game's observables
	omni  bool // read as the omniscient view reads it
}

// Observables lists the observables view v holds, in the game's order
// (view.Observables).
// @spec-link [[api_session]]
func (s *Session) Observables(v view.View) []Observable {
	return s.observables(view.Observables(s.g, v), v)
}

// Streamed lists the observables a stream in view v names, in the game's
// order (view.Streamed): a segment's not yet active included.
// @spec-link [[specification_state_stream]]
func (s *Session) Streamed(v view.View) []Observable {
	return s.observables(view.Streamed(s.g, v), v)
}

func (s *Session) observables(infos []sim.ObservableInfo, v view.View) []Observable {
	out := make([]Observable, 0, len(infos))
	for _, o := range infos {
		i, _ := s.g.Lookup(o.Name)
		out = append(out, Observable{Name: o.Name, Unit: o.Unit.String(), Grant: o.Grant, index: i, omni: v == view.Omniscient})
	}
	return out
}

// Active reports whether business observable o is in the player view now:
// false for a segment's not yet active.
func (s *Session) Active(o Observable) bool { return s.g.InPlayerView(o.index) }

// Read is observable o's value now, between two ticks, as a number in its
// unit (money in micro-units), and false for no data: as the player
// reads it, or the real value for an observable of the omniscient view.
// @spec-link [[specification_state_stream]]
func (s *Session) Read(o Observable) (float64, bool) {
	read := s.g.Value
	if o.omni {
		read = s.g.OmniscientValue
	}
	v := read(o.index)
	if !v.Data {
		return 0, false
	}
	if o.Unit == sim.UnitNumber.String() {
		return v.Float, true
	}
	return float64(v.Int), true
}

// SpeedHolds lists the rules whose alerts hold the speed, in the order they
// were set, as the engine answers it between two ticks.
// @spec-link [[specification_sim_speed_holds_read]]
func (s *Session) SpeedHolds() []string { return s.g.SpeedHolds() }

// Unresolved drops the resolved alerts of the list Alerts gave, leaving
// those firing, acknowledged or not, in their order.
// @spec-link [[api_session]]
func Unresolved(alerts []view.Alert) []view.Alert {
	resolved := sim.AlertResolved.String()
	return slices.DeleteFunc(alerts, func(a view.Alert) bool { return a.State == resolved })
}

// ActionLog is a copy of the accepted actions stamped at or after tick
// since, alert actions included, in the order they were accepted: the
// save's action log.
// @spec-link [[api_session]]
func (s *Session) ActionLog(since int64) []save.Action {
	i, _ := slices.BinarySearchFunc(s.actions, since, func(a save.Action, t int64) int { return cmp.Compare(a.Tick, t) })
	out := make([]save.Action, 0, len(s.actions)-i)
	for _, a := range s.actions[i:] {
		out = append(out, cloneAction(a))
	}
	return out
}

// Offers lists every offer that has opened, in opening order.
func (s *Session) Offers() []sim.OfferInfo { return s.g.Offers() }

// OfferOpenedSince reports whether an offer opened at or after tick since:
// what wakes the blocking wait with reason offer.
//
// @spec-link [[rule_offer_wakes_the_wait]]
func (s *Session) OfferOpenedSince(since int64) bool { return s.g.OfferOpenedSince(since) }

// ArrivedSince reports whether the player reached a site at or after tick
// since: what wakes the blocking wait with reason arrived.
//
// @spec-link [[rule_wait_returns_on_arrival]]
func (s *Session) ArrivedSince(since int64) bool { return s.g.ArrivedSince(since) }

// HardwareRev is the frames' hardware_rev, the same in both views, and
// false in a game without a hardware block.
//
// @spec-link [[rule_hardware_rev_moves_on_known_change]]
func (s *Session) HardwareRev() (int64, bool) { return s.g.HardwareRev() }

// LaneCalls are the omniscient lanes block's entries, without their
// figures, nil for a scenario without more boxes (view.LaneCalls).
//
// @spec-link [[specification_omniscient_lanes_block]]
func (s *Session) LaneCalls() []view.LaneCall { return view.LaneCalls(s.g, s.sc) }

// AddCallRates adds the last tick's calls per second offered and admitted
// at each call to offered and admitted, in LaneCalls' order
// (sim.Game.AddCallRates).
func (s *Session) AddCallRates(offered, admitted []float64) { s.g.AddCallRates(offered, admitted) }
