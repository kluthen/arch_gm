package site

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
	KindSwitch = "switch"
	KindLine   = "isp_line"
)

// Outside is the place of what stands on no site: the cloud, the
// segments, and the player elsewhere.
const Outside = -1

// OpenReach keeps each box's callers and puts the player on the scenario's
// site; the boxes' reach flags follow as it replans.
func (s *Hardware) OpenReach(callers [][]int) {
	hw := s.hw
	hw.callers = callers
	hw.playerAt = Outside
	if k, ok := s.SiteIndex(s.block.PlayerAt); ok {
		hw.playerAt = k
	}
}

// CallReaches tells whether a call from box from (outside for a segment or
// a third party) reaches box to, only the callee's site checked (MS v0.5
// §7.5): a cloud box always; a site box on S needs internal(S) from a
// caller on S and online(S) from any other. A caller on a site cut off
// never takes a cloud box down.
func (s *Hardware) CallReaches(from, to int) bool {
	k := s.Place(to)
	switch {
	case k == Outside:
		return true
	case from != Outside && s.Place(from) == k:
		return s.Internal(k)
	default:
		return s.Online(k)
	}
}

// Rev is the reach's revision: it moves at each replan that sets the
// boxes' reach flags, so CallReaches may answer otherwise only once it
// moved.
func (r Reads) Rev() uint64 { return r.s.rev }

// Reached is box i's reach flag, true without hardware or before the
// flags are set.
func (s *Hardware) Reached(i int) bool {
	return s.hw == nil || s.hw.reached == nil || s.hw.reached[i]
}

// Reaches tells whether a call from a place reaches another, each a site's
// index or outside: within one site, internal(S); otherwise every site
// crossed, the caller's and the callee's, online.
func (s *Hardware) Reaches(from, to int) bool {
	if from != Outside && from == to {
		return s.Internal(from)
	}
	return (from == Outside || s.Online(from)) && (to == Outside || s.Online(to))
}

// Internal tells whether site k's boxes reach one another: the site has no
// switch, or one of its switches works.
func (s *Hardware) Internal(k int) bool {
	return s.gearWorks(k, KindSwitch, true)
}

// Online tells whether site k reaches the outside: internal(k), one of its
// lines works, and no network outage is in progress.
func (s *Hardware) Online(k int) bool {
	return s.Internal(k) && s.gearWorks(k, KindLine, false) && s.hw.sites[k].outageEnd < 0
}

// gearWorks tells whether one of site k's parts of the kind works, not
// failed and powered; with none of the kind, whether none is enough.
func (s *Hardware) gearWorks(k int, kind string, noneEnough bool) bool {
	listed := false
	for i := range s.hw.parts {
		p := &s.hw.parts[i]
		if p.place != registry.PlaceSite || p.at != k || p.kind != kind {
			continue
		}
		if !p.failed && s.GearPowered(k) {
			return true
		}
		listed = true
	}
	return !listed && noneEnough
}

// Reacher answers whether the player reaches a box: the site hardware asks
// it once a minute (markUnseen); boxlife answers, a cloud region's outage,
// above the site, cutting a box off (MS v0.5.2 §5.4).
type Reacher interface {
	PlayerReaches(i int) bool
}

// PlayerReaches tells whether the player reaches box i through the
// hardware: a box with no site always; a site box on S when the player is
// on S and internal(S), elsewhere and online(S), or on another site T and
// online(S) and online(T).
func (s *Hardware) PlayerReaches(i int) bool {
	if s.Place(i) == Outside {
		return true
	}
	return s.Reaches(s.hw.playerAt, s.Place(i))
}

// StartOutage starts a network outage at site k from tick t for dur
// seconds; during one, its end moved to the later of the two, with an
// effect only when it moves.
func (s *Hardware) StartOutage(k int, dur, t int64) bool {
	st := &s.hw.sites[k]
	end := t + dur
	if st.outageEnd >= 0 && end <= st.outageEnd {
		return false
	}
	st.outageEnd = end
	return true
}
