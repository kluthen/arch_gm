package site

// @spec-link [[rule_power_cut_event]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[rule_box_changes_unannounced]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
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

// The power states in words, as the view and the sensor name them.
var powerWords = map[PowerState]string{PowerOn: "on", PowerBattery: "battery", PowerOff: "off"}

// The box causes (specification_box_cause); the hardware gives the first four, the game the others.
const (
	CauseCrash       = "crash"
	CausePart        = "part"
	CauseArrayLost   = "array_lost"
	CausePower       = "power"
	CauseUnreachable = "unreachable"
	CauseEncrypted   = "encrypted"
)

// Outside is the place of what stands on no site: the cloud, the
// segments, and the player elsewhere.
const Outside = -1

// sitePower is a site's power and network state: its power, and the ticks
// the cut in progress ends, its battery runs out and the network outage in
// progress ends, each −1 for none.
// @spec-link [[specification_site_power_state]]
type sitePower struct {
	power      PowerState
	cutEnd     int64
	batteryEnd int64
	outageEnd  int64
}

// Power is the sites' power and network state (specification_site_power_state)
// and where each box stands: which site's power it depends on. It reads the
// parts (a UPS, a power supply, an array).
// @spec-link [[specification_sim_site_front]]
type Power struct {
	parts  *Parts
	arrays *Arrays
	inv    *Inventory
	log    *factLog
	// Handed when the game is built, read only.
	block    *scenario.Hardware
	boxSpecs []scenario.Box
	boxes    *boxes.Fleet

	// sites are the sites' power and network state, in site order;
	// upsFeedsGear tells, per site, whether its UPS feeds its switches and
	// lines (an office's) or the player's boxes only; siteOf is each box's
	// site, −1 for a box with no site.
	sites        []sitePower
	upsFeedsGear []bool
	siteOf       []int
}

// newPower makes the power, reading the parts, the arrays and the inventory
// and recording facts in log.
// @spec-link [[specification_sim_site_front]]
func newPower(parts *Parts, arrays *Arrays, inv *Inventory, log *factLog) *Power {
	return &Power{parts: parts, arrays: arrays, inv: inv, log: log}
}

// hand takes what the power reads of the scenario and the boxes.
func (p *Power) hand(sc *scenario.Scenario, bx *boxes.Fleet) {
	p.block, p.boxSpecs, p.boxes = sc.Hardware, sc.Architecture.Boxes, bx
}

// build sets every site's power on, and what the sites' power feeds: each
// box's site, and whether a site's UPS feeds its network gear.
func (p *Power) build(kinds *registry.Registry[registry.SiteKind]) error {
	sites := p.block.Sites
	p.sites = make([]sitePower, len(sites))
	p.upsFeedsGear = make([]bool, len(sites))
	siteAt := make(map[string]int, len(sites)) // lookup only, never iterated
	for k, st := range sites {
		p.sites[k] = sitePower{power: PowerOn, cutEnd: -1, batteryEnd: -1, outageEnd: -1}
		kind, err := kinds.Lookup(st.Kind)
		if err != nil {
			return fmt.Errorf("sim: site %s: %w", st.ID, err)
		}
		p.upsFeedsGear[k] = kind.Impl.OwnsNetwork()
		siteAt[st.ID] = k
	}
	p.siteOf = make([]int, p.boxes.Count())
	for i, b := range p.boxSpecs {
		p.siteOf[i] = -1
		if b.Site != "" {
			k, ok := siteAt[b.Site]
			if !ok {
				return fmt.Errorf("sim: box %s: unknown site %q", b.ID, b.Site)
			}
			p.siteOf[i] = k
		}
	}
	return nil
}

// Place is box i's site, outside for a box with no site (the cloud) and
// for i outside (a segment, a third party): the one read of a box's site
// (MS §13), siteOf read nowhere else.
func (p *Power) Place(i int) int {
	if i < 0 || i >= len(p.siteOf) {
		return Outside
	}
	return p.siteOf[i]
}

// PartPlace is where part i is installed: its site's index, and its box's
// index, −1 for a part installed on the site itself.
func (p *Power) PartPlace(i int) (site, box int) {
	place, at := p.parts.placeOf(i)
	if place == registry.PlaceSite {
		return at, -1
	}
	return p.Place(at), at
}

// TargetSite is the site of a hardware action's target: the site itself,
// a part's site or its box's, a box's, outside for a box with no site.
func (p *Power) TargetSite(kind registry.TargetKind, target int) int {
	switch kind {
	case registry.TargetSite:
		return target
	case registry.TargetBox:
		return p.Place(target)
	case registry.TargetPart:
		place, at := p.parts.placeOf(target)
		if place == registry.PlaceSite {
			return at
		}
		return p.Place(at)
	}
	panic(fmt.Sprintf("sim: a hardware target of kind %v", kind))
}

// SiteIndex is the index of the site whose id is given.
func (p *Power) SiteIndex(id string) (int, bool) {
	if p.block == nil {
		return 0, false
	}
	for k, st := range p.block.Sites {
		if st.ID == id {
			return k, true
		}
	}
	return 0, false
}

// SitePowered tells whether box i's site, if it has one, powers its boxes.
func (p *Power) SitePowered(i int) bool {
	k := p.Place(i)
	return k < 0 || p.sites[k].power != PowerOff
}

// GearPowered tells whether site k's switches and internet lines are
// powered: with mains power, or on battery where the UPS feeds them, an
// office's; a shared site's are the landlord's, off for the whole cut.
// @spec-link [[rule_site_power_and_ups]]
func (p *Power) GearPowered(k int) bool {
	switch p.sites[k].power {
	case PowerOn:
		return true
	case PowerBattery:
		return p.upsFeedsGear[k]
	}
	return false
}

// Runs tells whether box i's hardware lets it run: a box with no site
// always; a site box with its site powering its boxes, a working power
// supply and its array not lost.
// @spec-link [[rule_site_box_states]]
func (p *Power) Runs(i int) bool {
	if !p.parts.SiteBox(i) {
		return true
	}
	return p.SitePowered(i) && !p.arrays.ArrayLost(i) && p.parts.Powered(i)
}

// HardwareCause is why site box i is down for its hardware: array_lost when
// its array is lost, else part when every one of its power supplies has
// failed, else power when its site is off, else crash.
// @spec-link [[rule_site_box_states]]
func (p *Power) HardwareCause(i int) string {
	if !p.parts.SiteBox(i) {
		return CauseCrash
	}
	switch {
	case p.arrays.ArrayLost(i):
		return CauseArrayLost
	case !p.parts.Powered(i):
		return CausePart
	case !p.SitePowered(i):
		return CausePower
	}
	return CauseCrash
}

// SiteOnMains, SiteOnBattery and SiteDark tell site k's power: mains, a cut
// on the UPS's battery, a cut with nothing powered.
func (p *Power) SiteOnMains(k int) bool   { return p.sites[k].power == PowerOn }
func (p *Power) SiteOnBattery(k int) bool { return p.sites[k].power == PowerBattery }
func (p *Power) SiteDark(k int) bool      { return p.sites[k].power == PowerOff }

// OnBattery is SiteOnBattery.
func (p *Power) OnBattery(k int) bool { return p.SiteOnBattery(k) }

// SiteCutEnd, SiteBatteryEnd and SiteOutageEnd are site k's cut's end, its
// battery's end and its provider outage's end, −1 for none.
func (p *Power) SiteCutEnd(k int) int64     { return p.sites[k].cutEnd }
func (p *Power) SiteBatteryEnd(k int) int64 { return p.sites[k].batteryEnd }
func (p *Power) SiteOutageEnd(k int) int64  { return p.sites[k].outageEnd }

// SitePower is site k's power in words (on, battery or off) and the tick its
// battery runs out, −1 when it is not on battery.
func (p *Power) SitePower(k int) (string, int64) {
	s := &p.sites[k]
	return powerWords[s.power], s.batteryEnd
}

// powerOf is site k's power state.
func (p *Power) powerOf(k int) PowerState { return p.sites[k].power }

// outageRunning tells whether a network outage is in progress at site k.
func (p *Power) outageRunning(k int) bool { return p.sites[k].outageEnd >= 0 }

// CutPower cuts site k's power from tick t for dur seconds. With no cut in
// progress: on battery with a working UPS, full, its battery running out
// after its runtime; off without one. During a cut: its end moved to the
// later of the two, with an effect only when it moves.
// @spec-link [[specification_site_power_state]]
// @spec-link [[rule_site_power_and_ups]]
// @spec-link [[api_hardware_game_surface]]
func (p *Power) CutPower(k int, dur, t int64) bool {
	st := &p.sites[k]
	end := t + dur
	if st.power != PowerOn {
		if end <= st.cutEnd {
			return false
		}
		st.cutEnd = end
		return true
	}
	st.cutEnd = end
	if runtime, ok := p.inv.upsRuntime(k); ok {
		st.power, st.batteryEnd = PowerBattery, t+runtime
	} else {
		p.PowerOff(k)
	}
	return true
}

// PowerOff turns site k off: its battery spent. Its facts: each box on it,
// in scenario order, its equipment changed (it goes down).
func (p *Power) PowerOff(k int) {
	st := &p.sites[k]
	st.power, st.batteryEnd = PowerOff, -1
	for i := range p.boxes.Count() {
		if p.Place(i) == k {
			p.log.record(Fact{Kind: FactBoxChanged, At: i})
		}
	}
}

// PowerReturns ends site k's cut: its gear works at once. When it was off,
// its facts: power back for each box on it, in scenario order (boxlife boots
// each that is not up, going back down at its boot's end if a part it needs
// has failed).
// @spec-link [[rule_site_power_and_ups]]
func (p *Power) PowerReturns(k int) {
	st := &p.sites[k]
	wasOff := st.power == PowerOff
	st.power, st.cutEnd, st.batteryEnd = PowerOn, -1, -1
	if !wasOff {
		return
	}
	for i := range p.boxes.Count() {
		if p.Place(i) == k {
			p.log.record(Fact{Kind: FactPowerBack, At: i})
		}
	}
}

// StartOutage starts a network outage at site k from tick t for dur
// seconds; during one, its end moved to the later of the two, with an
// effect only when it moves.
// @spec-link [[api_hardware_game_surface]]
func (p *Power) StartOutage(k int, dur, t int64) bool {
	st := &p.sites[k]
	end := t + dur
	if st.outageEnd >= 0 && end <= st.outageEnd {
		return false
	}
	st.outageEnd = end
	return true
}

// due appends one entry per site with an instant due at t, in site order.
func (p *Power) due(t int64, q []Instant) []Instant {
	for k := range p.sites {
		st := &p.sites[k]
		if st.cutEnd == t || st.batteryEnd == t || st.outageEnd == t {
			q = append(q, Instant{Kind: InstantPower, Seq: int64(k)})
		}
	}
	return q
}

// apply applies site n's instants due at t: power returning before the
// battery running out, which it makes moot; then an outage ending.
func (p *Power) apply(t, n int64) {
	st := &p.sites[n]
	switch t {
	case st.cutEnd:
		p.PowerReturns(int(n))
	case st.batteryEnd:
		p.PowerOff(int(n))
	}
	if st.outageEnd == t {
		st.outageEnd = -1
	}
}

// nextInstant is the earliest pending cut end, battery end or outage end,
// −1 for none.
func (p *Power) nextInstant() int64 {
	next := int64(-1)
	for k := range p.sites {
		st := &p.sites[k]
		for _, at := range []int64{st.cutEnd, st.batteryEnd, st.outageEnd} {
			if at >= 0 && (next < 0 || at < next) {
				next = at
			}
		}
	}
	return next
}

// encode appends the sites' power state to the hardware section, in
// site order: the power, then the cut's end, the battery's and the
// outage's.
func (p *Power) encode(e *codec.Encoder) {
	for k := range p.sites {
		st := &p.sites[k]
		e.Byte(uint8(st.power))
		e.Int(st.cutEnd)
		e.Int(st.batteryEnd)
		e.Int(st.outageEnd)
	}
}

// decode reads the sites' power state at tick now, refusing a state
// its ticks contradict: a cut with no end, or an end with no cut; a battery
// out of battery power, or on battery with no working UPS; a tick already
// past.
func (p *Power) decode(d *codec.Decoder, now int64) {
	pending := func(at int64) bool { return at == -1 || at >= now }
	for k := range p.sites {
		st := &p.sites[k]
		st.power = PowerState(d.Enum(uint8(PowerStates), "power"))
		st.cutEnd, st.batteryEnd, st.outageEnd = d.Int(), d.Int(), d.Int()
		if d.Err() != nil {
			return
		}
		_, ups := p.inv.upsRuntime(k)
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

// FeedsGear tells whether site k's UPS feeds its switches and lines (an
// office's), where a shared site's are the landlord's.
func (p *Power) FeedsGear(k int) bool { return p.upsFeedsGear[k] }
