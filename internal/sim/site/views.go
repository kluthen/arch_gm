package site

// @spec-link [[specification_sim_site_api]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

// Views are the reads the game's views and preconditions make of the
// hardware, on a value of their own as Reads are (the hardware's method
// count holds); Reads.Views gives it. Each answers from the game's
// hardware, which must have a hardware block, unless it says otherwise.
type Views struct{ s *Hardware }

// Views gives the hardware's views.
func (r Reads) Views() Views { return Views(r) }

// PartPlace is where part i is installed: its site's index, and its box's
// index, −1 for a part installed on the site itself.
func (v Views) PartPlace(i int) (site, box int) {
	p := &v.s.hw.parts[i]
	if p.place == registry.PlaceSite {
		return p.at, -1
	}
	return v.s.Place(p.at), p.at
}

// PartModel is the id of part i's current model.
func (v Views) PartModel(i int) string {
	hw := v.s.hw
	return hw.models[hw.parts[i].model].ID
}

// SitePower is site k's power in words (on, battery or off) and the tick its
// battery runs out, −1 when it is not on battery.
func (v Views) SitePower(k int) (string, int64) {
	s := &v.s.hw.sites[k]
	return powerWords[s.power], s.batteryEnd
}

// Shelf is site k's spares on its shelf, per model, by the model's index
// among the scenario's.
func (v Views) Shelf(k int) []int64 { return slices.Clone(v.s.hw.spares[k]) }

// FailureCurve is the model's failure curve for the scenario's preset, and
// whether its rates are outages a year rather than a percent a year.
func (v Views) FailureCurve(model string) (hardware.Curve, bool) {
	hw := v.s.hw
	m := hw.modelAt[model]
	return hw.curves[m], hw.perYear[m]
}

// DisclosesFailureCurve tells whether the scenario shows the player each
// model's failure curve for its preset (rule_failure_curve_disclosure); false
// without hardware.
func (v Views) DisclosesFailureCurve() bool {
	b := v.s.block
	return b != nil && slices.Contains(b.Disclose, scenario.DiscloseFailureCurve)
}

// Rev is the frame's hardware_rev, and false in a game without a hardware
// block.
func (v Views) Rev() (int64, bool) {
	if v.s.hw == nil {
		return 0, false
	}
	return v.s.hw.known.rev, true
}

// RebuildHit tells, for site box i with a rebuild in progress, whether the
// unrecoverable-read-error draw made at its start hit; false, false when no
// rebuild is in progress.
func (v Views) RebuildHit(i int) (hit, rebuilding bool) {
	if !v.s.SiteBox(i) || v.s.work(i).kind != WorkRebuild {
		return false, false
	}
	return v.s.work(i).hit, true
}

// PlayerAt is the player's site, outside for elsewhere or travelling, or
// without hardware: the trip under way not counted.
func (v Views) PlayerAt() int {
	if v.s.hw == nil {
		return Outside
	}
	return v.s.hw.playerAt
}

// Trip is the trip under way, if there is one: its destination and arrival
// tick.
func (v Views) Trip() (dest int, arrive int64, ok bool) {
	if v.s.hw == nil || v.s.hw.trip == nil {
		return 0, 0, false
	}
	return v.s.hw.trip.dest, v.s.hw.trip.arrive, true
}

// Waiting are the actions waiting for the player's arrival, in acceptance
// order; none without a trip.
func (v Views) Waiting() []ThenAction {
	if v.s.hw == nil || v.s.hw.trip == nil {
		return nil
	}
	return v.s.hw.trip.then
}

// HasCallers tells whether the boxes' callers are known: the reach flags are
// set on every hardware change.
func (v Views) HasCallers() bool { return v.s.hw != nil && v.s.hw.callers != nil }

// ModelLabelPrice are the label and the price of the model at index m among
// the scenario's.
func (v Views) ModelLabelPrice(m int) (string, money.Amount) {
	return v.s.hw.models[m].Label, v.s.hw.models[m].Price
}

// Supplied tells whether part i has a supplier: what open_ticket's
// precondition reads.
func (v Views) Supplied(i int) bool { return v.s.hw != nil && v.s.PartSupplier(i) >= 0 }

// ChangeModel sets each field c gives on the shop's model.
func ChangeModel(s *Hardware, model string, c registry.ModelChange) {
	m := s.shopModelAt(model)
	if c.Price != nil {
		m.price = *c.Price
	}
	if c.LeadTime != nil {
		m.leadTime = clock.Seconds(*c.LeadTime)
	}
	if c.Shop != "" {
		k := slices.Index(shopMarks, c.Shop)
		if k < 0 {
			panic(fmt.Sprintf("sim: no shop mark %q", c.Shop))
		}
		m.mark = uint8(k)
	}
	if c.Reason != nil {
		m.reason = *c.Reason
	}
}

// UnlockModels marks the models shown; decoding leaves the shop to the
// hardware section, which holds it.
func UnlockModels(s *Hardware, models []string) {
	for _, id := range models {
		s.shopModelAt(id).mark = uint8(slices.Index(shopMarks, scenario.ShopShown))
	}
}
