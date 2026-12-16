package sim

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
	"github.com/kluthen/arch_gm/internal/rng"
)

// kindUPS is the part kind of a site's UPS, equal to its registry name.
const kindUPS = "ups"

// powerState is a site's power.
type powerState uint8

// The power states, as encoded.
const (
	powerOn      powerState = iota // mains power
	powerBattery                   // a cut in progress, on the UPS's battery
	powerOff                       // a cut in progress, nothing on the site powered
	powerStates
)

// sitePower is a site's power and network state: its power, and the ticks
// the cut in progress ends, its battery runs out and the network outage in
// progress ends, each −1 for none.
type sitePower struct {
	power      powerState
	cutEnd     int64
	batteryEnd int64
	outageEnd  int64
}

// buildPower sets every site's power on, and what the sites' power feeds:
// each box's site, and whether a site's UPS feeds its network gear.
func (s *siteHardware) buildPower(kinds *registry.Registry[registry.SiteKind]) error {
	hw := s.hw
	sites := s.block.Sites
	hw.sites = make([]sitePower, len(sites))
	hw.upsFeedsGear = make([]bool, len(sites))
	siteAt := make(map[string]int, len(sites)) // lookup only, never iterated
	for k, st := range sites {
		hw.sites[k] = sitePower{power: powerOn, cutEnd: -1, batteryEnd: -1, outageEnd: -1}
		kind, err := kinds.Lookup(st.Kind)
		if err != nil {
			return fmt.Errorf("sim: site %s: %w", st.ID, err)
		}
		hw.upsFeedsGear[k] = kind.Impl.OwnsNetwork()
		siteAt[st.ID] = k
	}
	hw.siteOf = make([]int, len(s.boxes.boxes))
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

// siteIndex is the index of the site whose id is given.
func (s *siteHardware) siteIndex(id string) (int, bool) {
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

// sitePowered tells whether box i's site, if it has one, powers its boxes.
func (s *siteHardware) sitePowered(i int) bool {
	k := s.place(i)
	return k < 0 || s.hw.sites[k].power != powerOff
}

// gearPowered tells whether site k's switches and internet lines are
// powered: with mains power, or on battery where the UPS feeds them, an
// office's; a shared site's are the landlord's, off for the whole cut.
func (s *siteHardware) gearPowered(k int) bool {
	switch s.hw.sites[k].power {
	case powerOn:
		return true
	case powerBattery:
		return s.hw.upsFeedsGear[k]
	}
	return false
}

// workingUPS is site k's UPS's runtime in seconds, false when the site has
// no UPS or only a failed one.
func (s *siteHardware) workingUPS(k int) (int64, bool) {
	hw := s.hw
	for i := range hw.parts {
		p := &hw.parts[i]
		if p.place == registry.PlaceSite && p.at == k && p.kind == kindUPS && !p.failed {
			return seconds(hw.models[p.model].UPS.Runtime), true
		}
	}
	return 0, false
}

// drawDuration is a power cut's duration in seconds: a fixed one as it is;
// a drawn one uniform in whole seconds over [from, to], both ends included,
// on power:<event id>:<n>, n the firing's occurrence counted from 1.
func (g *Game) drawDuration(o pushOrigin, d registry.DurationRange) int64 {
	if !d.Drawn() {
		return seconds(d.From)
	}
	key := "power:" + OccurrenceID(g.events[o.index].id, int(o.sub)+1)
	return rng.New(uint64(g.sc.Seed), key).Between(seconds(d.From), seconds(d.To))
}

// cutPower cuts site k's power from tick t for dur seconds. With no cut in
// progress: on battery with a working UPS, full, its battery running out
// after its runtime; off without one. During a cut: its end moved to the
// later of the two, with an effect only when it moves.
func (s *siteHardware) cutPower(k int, dur, t int64, co hwPorts) bool {
	st := &s.hw.sites[k]
	end := t + dur
	if st.power != powerOn {
		if end <= st.cutEnd {
			return false
		}
		st.cutEnd = end
		s.plan(co)
		return true
	}
	st.cutEnd = end
	if runtime, ok := s.workingUPS(k); ok {
		st.power, st.batteryEnd = powerBattery, t+runtime
	} else {
		s.powerOff(k, co)
	}
	s.plan(co)
	return true
}

// powerOff turns site k off: its battery spent, every box on it down.
func (s *siteHardware) powerOff(k int, co hwPorts) {
	st := &s.hw.sites[k]
	st.power, st.batteryEnd = powerOff, -1
	for i := range s.boxes.boxes {
		if s.place(i) == k {
			co.settleBox(i, false)
		}
	}
}

// powerReturns ends site k's cut at tick t: its gear works at once and,
// when it was off, each box on it that is not up boots, going back down at
// its boot's end if a part it needs has failed.
func (s *siteHardware) powerReturns(k int, t int64, co hwPorts) {
	st := &s.hw.sites[k]
	wasOff := st.power == powerOff
	st.power, st.cutEnd, st.batteryEnd = powerOn, -1, -1
	if !wasOff {
		return
	}
	boxes := s.boxes.boxes
	for i := range boxes {
		if s.place(i) == k && boxes[i].state != registry.BoxUp && boxes[i].state != registry.BoxRestoring && !co.encrypted(i) {
			co.changeBox(i, registry.BoxChange{To: registry.BoxRestarting, For: boxes[i].spec.BootTime}, t, false)
		}
	}
}

// upsFailed follows site k's UPS failing: on battery, the site goes off at
// once.
func (s *siteHardware) upsFailed(k int, co hwPorts) {
	if s.hw.sites[k].power == powerBattery {
		s.powerOff(k, co)
	}
}

// duePower appends one entry per site with an instant due at t, in site
// order.
func duePower(s *siteHardware, t int64, q []entry) []entry {
	for k := range s.hw.sites {
		st := &s.hw.sites[k]
		if st.cutEnd == t || st.batteryEnd == t || st.outageEnd == t {
			q = append(q, entry{kind: entryPower, seq: int64(k)})
		}
	}
	return q
}

// applyPower applies site n's instants due at t: power returning before
// the battery running out, which it makes moot; then an outage ending.
func applyPower(s *siteHardware, co hwPorts, t, n int64) {
	st := &s.hw.sites[n]
	switch t {
	case st.cutEnd:
		s.powerReturns(int(n), t, co)
	case st.batteryEnd:
		s.powerOff(int(n), co)
	}
	if st.outageEnd == t {
		st.outageEnd = -1
	}
}

func nextPower(s *siteHardware) int64 {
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
func (s *siteHardware) encodePower(e *encoder) {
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
func (s *siteHardware) decodePower(d *decoder, now int64) {
	pending := func(at int64) bool { return at == -1 || at >= now }
	for k := range s.hw.sites {
		st := &s.hw.sites[k]
		st.power = powerState(d.Enum(uint8(powerStates), "power"))
		st.cutEnd, st.batteryEnd, st.outageEnd = d.Int(), d.Int(), d.Int()
		if d.Err() != nil {
			return
		}
		_, ups := s.workingUPS(k)
		switch {
		case !pending(st.cutEnd) || !pending(st.batteryEnd) || !pending(st.outageEnd):
			d.Fail("site %d: an instant past", k)
		case (st.power == powerOn) != (st.cutEnd == -1):
			d.Fail("site %d: power %d, its cut ending at %d", k, st.power, st.cutEnd)
		case (st.power == powerBattery) != (st.batteryEnd != -1), st.power == powerBattery && !ups:
			d.Fail("site %d: power %d, its battery running out at %d", k, st.power, st.batteryEnd)
		}
	}
}
