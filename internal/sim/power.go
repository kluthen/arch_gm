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
func (g *Game) buildPower() error {
	hw := g.hw
	sites := g.sc.Hardware.Sites
	hw.sites = make([]sitePower, len(sites))
	hw.upsFeedsGear = make([]bool, len(sites))
	siteAt := make(map[string]int, len(sites)) // lookup only, never iterated
	for k, st := range sites {
		hw.sites[k] = sitePower{power: powerOn, cutEnd: -1, batteryEnd: -1, outageEnd: -1}
		kind, err := g.set.SiteKinds.Lookup(st.Kind)
		if err != nil {
			return fmt.Errorf("sim: site %s: %w", st.ID, err)
		}
		hw.upsFeedsGear[k] = kind.Impl.OwnsNetwork()
		siteAt[st.ID] = k
	}
	hw.siteOf = make([]int, len(g.boxes))
	for i, b := range g.sc.Architecture.Boxes {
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
func (g *Game) siteIndex(id string) (int, bool) {
	if g.hw == nil {
		return 0, false
	}
	for k, st := range g.sc.Hardware.Sites {
		if st.ID == id {
			return k, true
		}
	}
	return 0, false
}

// sitePowered tells whether box i's site, if it has one, powers its boxes.
func (g *Game) sitePowered(i int) bool {
	k := g.hw.siteOf[i]
	return k < 0 || g.hw.sites[k].power != powerOff
}

// gearPowered tells whether site k's switches and internet lines are
// powered: with mains power, or on battery where the UPS feeds them, an
// office's; a shared site's are the landlord's, off for the whole cut.
func (g *Game) gearPowered(k int) bool {
	switch g.hw.sites[k].power {
	case powerOn:
		return true
	case powerBattery:
		return g.hw.upsFeedsGear[k]
	}
	return false
}

// workingUPS is site k's UPS's runtime in seconds, false when the site has
// no UPS or only a failed one.
func (g *Game) workingUPS(k int) (int64, bool) {
	hw := g.hw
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

// cutPower cuts site k's power from the tick the game is at for dur
// seconds. With no cut in progress: on battery with a working UPS, full,
// its battery running out after its runtime; off without one. During a
// cut: its end moved to the later of the two, with an effect only when it
// moves.
func (g *Game) cutPower(k int, dur int64) bool {
	s := &g.hw.sites[k]
	end := g.tick + dur
	if s.power != powerOn {
		if end <= s.cutEnd {
			return false
		}
		s.cutEnd = end
		g.planHardware()
		return true
	}
	s.cutEnd = end
	if runtime, ok := g.workingUPS(k); ok {
		s.power, s.batteryEnd = powerBattery, g.tick+runtime
	} else {
		g.powerOff(k)
	}
	g.planHardware()
	return true
}

// powerOff turns site k off: its battery spent, every box on it down.
func (g *Game) powerOff(k int) {
	s := &g.hw.sites[k]
	s.power, s.batteryEnd = powerOff, -1
	for i, at := range g.hw.siteOf {
		if at == k {
			g.settleBox(i, false)
		}
	}
}

// powerReturns ends site k's cut: its gear works at once and, when it was
// off, each box on it that is not up boots, going back down at its boot's
// end if a part it needs has failed.
func (g *Game) powerReturns(k int) {
	s := &g.hw.sites[k]
	wasOff := s.power == powerOff
	s.power, s.cutEnd, s.batteryEnd = powerOn, -1, -1
	if !wasOff {
		return
	}
	for i, at := range g.hw.siteOf {
		if at == k && g.boxes[i].state != registry.BoxUp && g.boxes[i].state != registry.BoxRestoring && !g.encrypted(i) {
			g.change(i, registry.BoxChange{To: registry.BoxRestarting, For: g.boxes[i].spec.BootTime}, g.tick, false)
		}
	}
}

// upsFailed follows site k's UPS failing: on battery, the site goes off at
// once.
func (g *Game) upsFailed(k int) {
	if g.hw.sites[k].power == powerBattery {
		g.powerOff(k)
	}
}

// duePower appends one entry per site with an instant due at t, in site
// order.
func duePower(g *Game, t int64, q []entry) []entry {
	for k := range g.hw.sites {
		s := &g.hw.sites[k]
		if s.cutEnd == t || s.batteryEnd == t || s.outageEnd == t {
			q = append(q, entry{class: classCompletion, seq: g.hardwareSeq(rankPower), gen: int64(k)})
		}
	}
	return q
}

// applyPower applies site n's instants due at t: power returning before
// the battery running out, which it makes moot; then an outage ending.
func applyPower(g *Game, t, n int64) {
	s := &g.hw.sites[n]
	switch t {
	case s.cutEnd:
		g.powerReturns(int(n))
	case s.batteryEnd:
		g.powerOff(int(n))
	}
	if s.outageEnd == t {
		s.outageEnd = -1
	}
}

func nextPower(g *Game) int64 {
	next := int64(-1)
	for k := range g.hw.sites {
		s := &g.hw.sites[k]
		for _, at := range []int64{s.cutEnd, s.batteryEnd, s.outageEnd} {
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
func (g *Game) encodePower(e *encoder) {
	for k := range g.hw.sites {
		s := &g.hw.sites[k]
		e.byte(uint8(s.power))
		e.int(s.cutEnd)
		e.int(s.batteryEnd)
		e.int(s.outageEnd)
	}
}

// decodePower reads the sites' power state, refusing a state its ticks
// contradict: a cut with no end, or an end with no cut; a battery out of
// battery power, or on battery with no working UPS; a tick already past.
func (g *Game) decodePower(d *decoder) {
	pending := func(at int64) bool { return at == -1 || at >= g.tick }
	for k := range g.hw.sites {
		s := &g.hw.sites[k]
		s.power = powerState(d.enum(uint8(powerStates), "power"))
		s.cutEnd, s.batteryEnd, s.outageEnd = d.int(), d.int(), d.int()
		if d.err != nil {
			return
		}
		_, ups := g.workingUPS(k)
		switch {
		case !pending(s.cutEnd) || !pending(s.batteryEnd) || !pending(s.outageEnd):
			d.fail("site %d: an instant past", k)
		case (s.power == powerOn) != (s.cutEnd == -1):
			d.fail("site %d: power %d, its cut ending at %d", k, s.power, s.cutEnd)
		case (s.power == powerBattery) != (s.batteryEnd != -1), s.power == powerBattery && !ups:
			d.fail("site %d: power %d, its battery running out at %d", k, s.power, s.batteryEnd)
		}
	}
}
