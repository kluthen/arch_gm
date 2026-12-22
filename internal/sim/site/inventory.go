package site

// @spec-link [[specification_hardware_state_section]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

// Inventory is what the part list says by kind, model and place: the removable
// disks of a box, the rate of a site's lines, the gear of a site, a UPS's
// runtime, a part's model. It holds no state: it reads the parts and the
// shop's models.
// @spec-link [[specification_sim_site_front]]
type Inventory struct {
	parts *Parts
	shop  *Shop
}

// newInventory makes the inventory, reading the parts and the shop.
// @spec-link [[specification_sim_site_front]]
func newInventory(parts *Parts, shop *Shop) *Inventory { return &Inventory{parts: parts, shop: shop} }

// Model is the id of part i's current model; ModelLabel is its label.
func (v *Inventory) Model(i int) string      { return v.shop.model(v.parts.ModelOf(i)).ID }
func (v *Inventory) ModelLabel(i int) string { return v.shop.model(v.parts.ModelOf(i)).Label }

// RemovableGB and RemovableMBs are removable disk i's capacity in GB and
// its rate in MB/s.
func (v *Inventory) RemovableGB(i int) float64 {
	return float64(v.shop.model(v.parts.ModelOf(i)).Removable.CapacityGB)
}
func (v *Inventory) RemovableMBs(i int) float64 {
	return float64(v.shop.model(v.parts.ModelOf(i)).Removable.MBs)
}

// RemovableIn lists the removable disks in box i, by index in the part
// list; none without hardware or for a box outside.
func (v *Inventory) RemovableIn(i int) []int {
	if i < 0 {
		return nil
	}
	var out []int
	for k := range v.parts.Count() {
		if place, at := v.parts.placeOf(k); place == registry.PlaceBox && at == i && v.shop.model(v.parts.ModelOf(k)).Removable != nil {
			out = append(out, k)
		}
	}
	return out
}

// LineMbps is the fastest rate of the site's parts of that kind, or def
// with none.
func (v *Inventory) LineMbps(site int, kind string, def float64) float64 {
	best, found := 0.0, false
	for i := range v.parts.Count() {
		if place, at := v.parts.placeOf(i); place != registry.PlaceSite || at != site || v.parts.Kind(i) != kind {
			continue
		}
		m := v.shop.model(v.parts.ModelOf(i))
		switch {
		case m.Line != nil:
			best, found = max(best, float64(m.Line.Mbps)), true
		case m.Switch != nil:
			best, found = max(best, float64(m.Switch.Mbps)), true
		}
	}
	if !found {
		return def
	}
	return best
}

// gear tells whether site k lists a part of the kind, and whether one of
// them has not failed.
func (v *Inventory) gear(k int, kind string) (listed, working bool) {
	for i := range v.parts.Count() {
		if place, at := v.parts.placeOf(i); place != registry.PlaceSite || at != k || v.parts.Kind(i) != kind {
			continue
		}
		listed = true
		if !v.parts.Failed(i) {
			working = true
		}
	}
	return listed, working
}

// upsRuntime is site k's UPS's runtime in seconds, false when the site has
// no UPS or only a failed one.
func (v *Inventory) upsRuntime(k int) (int64, bool) {
	for i := range v.parts.Count() {
		if place, at := v.parts.placeOf(i); place == registry.PlaceSite && at == k && v.parts.Kind(i) == KindUPS && !v.parts.Failed(i) {
			return clock.Seconds(v.shop.model(v.parts.ModelOf(i)).UPS.Runtime), true
		}
	}
	return 0, false
}

// HasWorkingPeer tells whether part i has another part of its kind, in its
// place, that has not failed.
func (v *Inventory) HasWorkingPeer(i int) bool {
	place, at := v.parts.placeOf(i)
	kind := v.parts.Kind(i)
	for k := range v.parts.Count() {
		if p, a := v.parts.placeOf(k); !v.parts.Failed(k) && v.parts.Kind(k) == kind && p == place && a == at {
			return true
		}
	}
	return false
}

// countAt is how many parts of the part kind stand at place and at.
func (v *Inventory) countAt(place registry.PartPlace, at int, kind string) int {
	n := 0
	for i := range v.parts.Count() {
		if p, a := v.parts.placeOf(i); p == place && a == at && v.parts.Kind(i) == kind {
			n++
		}
	}
	return n
}
