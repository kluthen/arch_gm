package site

// @spec-link [[specification_site_power_state]]
// @spec-link [[rule_site_power_and_ups]]
// @spec-link [[rule_power_cut_event]]
// @spec-link [[rule_site_box_states]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[rule_box_changes_unannounced]]
// @spec-link [[api_hardware_game_surface]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// KindUPS is the part kind of a site's UPS, equal to its registry name.
const KindUPS = "ups"

// PowerState is a site's power.
type PowerState uint8

// The power states, as encoded.
const (
	PowerOn      PowerState = iota // mains power
	PowerBattery                   // a cut in progress, on the UPS's battery
	PowerOff                       // a cut in progress, nothing on the site powered
	PowerStates
)

// sitePower is a site's power and network state: its power, and the ticks
// the cut in progress ends, its battery runs out and the network outage in
// progress ends, each −1 for none.
type sitePower struct {
	power      PowerState
	cutEnd     int64
	batteryEnd int64
	outageEnd  int64
}

// buildPower sets every site's power on, and what the sites' power feeds:
// each box's site, and whether a site's UPS feeds its network gear.
func (s *Hardware) buildPower(kinds *registry.Registry[registry.SiteKind]) error {
	hw := s.hw
	sites := s.block.Sites
	hw.sites = make([]sitePower, len(sites))
	hw.upsFeedsGear = make([]bool, len(sites))
	siteAt := make(map[string]int, len(sites)) // lookup only, never iterated
	for k, st := range sites {
		hw.sites[k] = sitePower{power: PowerOn, cutEnd: -1, batteryEnd: -1, outageEnd: -1}
		kind, err := kinds.Lookup(st.Kind)
		if err != nil {
			return fmt.Errorf("sim: site %s: %w", st.ID, err)
		}
		hw.upsFeedsGear[k] = kind.Impl.OwnsNetwork()
		siteAt[st.ID] = k
	}
	hw.siteOf = make([]int, s.boxes.Count())
	for i, b := range s.boxSpecs {
		hw.siteOf[i] = -1
		if b.Site != "" {
			k, ok := siteAt[b.Site]
			if !ok {
				return fmt.Errorf("sim: box %s: unknown site %q", b.ID, b.Site)
			}
			hw.siteOf[i] = k
		}
	}
	return nil
}

// SiteIndex is the index of the site whose id is given.
func (s *Hardware) SiteIndex(id string) (int, bool) {
	if s.hw == nil {
		return 0, false
	}
	for k, st := range s.block.Sites {
		if st.ID == id {
			return k, true
		}
	}
	return 0, false
}

// SitePowered tells whether box i's site, if it has one, powers its boxes.
func (s *Hardware) SitePowered(i int) bool {
	k := s.Place(i)
	return k < 0 || s.hw.sites[k].power != PowerOff
}

// GearPowered tells whether site k's switches and internet lines are
// powered: with mains power, or on battery where the UPS feeds them, an
// office's; a shared site's are the landlord's, off for the whole cut.
func (s *Hardware) GearPowered(k int) bool {
	switch s.hw.sites[k].power {
	case PowerOn:
		return true
	case PowerBattery:
		return s.hw.upsFeedsGear[k]
	}
	return false
}

// workingUPS is site k's UPS's runtime in seconds, false when the site has
// no UPS or only a failed one.
func (s *Hardware) workingUPS(k int) (int64, bool) {
	hw := s.hw
	for i := range hw.parts {
		p := &hw.parts[i]
		if p.place == registry.PlaceSite && p.at == k && p.kind == KindUPS && !p.failed {
			return clock.Seconds(hw.models[p.model].UPS.Runtime), true
		}
	}
	return 0, false
}

// CutPower cuts site k's power from tick t for dur seconds. With no cut in
// progress: on battery with a working UPS, full, its battery running out
// after its runtime; off without one. During a cut: its end moved to the
// later of the two, with an effect only when it moves.
func (s *Hardware) CutPower(k int, dur, t int64) bool {
	st := &s.hw.sites[k]
	end := t + dur
	if st.power != PowerOn {
		if end <= st.cutEnd {
			return false
		}
		st.cutEnd = end
		return true
	}
	st.cutEnd = end
	if runtime, ok := s.workingUPS(k); ok {
		st.power, st.batteryEnd = PowerBattery, t+runtime
	} else {
		s.PowerOff(k)
	}
	return true
}

// PowerOff turns site k off: its battery spent. Its facts: each box on it,
// in scenario order, its equipment changed (it goes down).
func (s *Hardware) PowerOff(k int) {
	st := &s.hw.sites[k]
	st.power, st.batteryEnd = PowerOff, -1
	for i := range s.boxes.Count() {
		if s.Place(i) == k {
			s.facts = append(s.facts, Fact{Kind: FactBoxChanged, At: i})
		}
	}
}

// PowerReturns ends site k's cut: its gear works at once. When it was off,
// its facts: power back for each box on it, in scenario order (boxlife boots
// each that is not up, going back down at its boot's end if a part it needs
// has failed).
func (s *Hardware) PowerReturns(k int) {
	st := &s.hw.sites[k]
	wasOff := st.power == PowerOff
	st.power, st.cutEnd, st.batteryEnd = PowerOn, -1, -1
	if !wasOff {
		return
	}
	for i := range s.boxes.Count() {
		if s.Place(i) == k {
			s.facts = append(s.facts, Fact{Kind: FactPowerBack, At: i})
		}
	}
}

// duePower appends one entry per site with an instant due at t, in site
// order.
func duePower(s *Hardware, t int64, q []Instant) []Instant {
	for k := range s.hw.sites {
		st := &s.hw.sites[k]
		if st.cutEnd == t || st.batteryEnd == t || st.outageEnd == t {
			q = append(q, Instant{Kind: InstantPower, Seq: int64(k)})
		}
	}
	return q
}

// applyPower applies site n's instants due at t: power returning before
// the battery running out, which it makes moot; then an outage ending.
func applyPower(s *Hardware, t, n int64) {
	st := &s.hw.sites[n]
	switch t {
	case st.cutEnd:
		s.PowerReturns(int(n))
	case st.batteryEnd:
		s.PowerOff(int(n))
	}
	if st.outageEnd == t {
		st.outageEnd = -1
	}
}

func nextPower(s *Hardware) int64 {
	next := int64(-1)
	for k := range s.hw.sites {
		st := &s.hw.sites[k]
		for _, at := range []int64{st.cutEnd, st.batteryEnd, st.outageEnd} {
			if at >= 0 && (next < 0 || at < next) {
				next = at
			}
		}
	}
	return next
}

// encodePower appends the sites' power state to the hardware section, in
// site order: the power, then the cut's end, the battery's and the
// outage's.
func (s *Hardware) encodePower(e *codec.Encoder) {
	for k := range s.hw.sites {
		st := &s.hw.sites[k]
		e.Byte(uint8(st.power))
		e.Int(st.cutEnd)
		e.Int(st.batteryEnd)
		e.Int(st.outageEnd)
	}
}

// decodePower reads the sites' power state at tick now, refusing a state
// its ticks contradict: a cut with no end, or an end with no cut; a battery
// out of battery power, or on battery with no working UPS; a tick already
// past.
func (s *Hardware) decodePower(d *codec.Decoder, now int64) {
	pending := func(at int64) bool { return at == -1 || at >= now }
	for k := range s.hw.sites {
		st := &s.hw.sites[k]
		st.power = PowerState(d.Enum(uint8(PowerStates), "power"))
		st.cutEnd, st.batteryEnd, st.outageEnd = d.Int(), d.Int(), d.Int()
		if d.Err() != nil {
			return
		}
		_, ups := s.workingUPS(k)
		switch {
		case !pending(st.cutEnd) || !pending(st.batteryEnd) || !pending(st.outageEnd):
			d.Fail("site %d: an instant past", k)
		case (st.power == PowerOn) != (st.cutEnd == -1):
			d.Fail("site %d: power %d, its cut ending at %d", k, st.power, st.cutEnd)
		case (st.power == PowerBattery) != (st.batteryEnd != -1), st.power == PowerBattery && !ups:
			d.Fail("site %d: power %d, its battery running out at %d", k, st.power, st.batteryEnd)
		}
	}
}
