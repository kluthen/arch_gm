package boxes

// @spec-link [[specification_sim_package_views]]

import "github.com/kluthen/arch_gm/internal/registry"

// View is the boxes' read-only view: it holds no state and changes none.
type View struct{ f *Fleet }

// ViewOf gives the fleet's view.
func ViewOf(f *Fleet) View { return View{f} }

// Boxes lists the box ids, in scenario order: a box's index is its place
// here.
func (v View) Boxes() []string { return v.f.IDs() }

// BoxState is box i's state.
func (v View) BoxState(i int) registry.BoxState { return v.f.State(i) }

// BoxSize is box i's current size id.
func (v View) BoxSize(i int) string { return v.f.Size(i) }

// BoxProfile is the resource profile of box i's component (MS v0.5 §11.1).
func (v View) BoxProfile(i int) registry.Profile { return v.f.Profile(i).Clone() }

// OwnActionInProgress reports whether the player's own restart or resize is
// in progress on box i: what an action's precondition reads.
func (v View) OwnActionInProgress(i int) bool { return v.f.Own(i) }

// Readings are box i's latest sensor readings, sensors in registry order and
// readings in their observables' order; no data before the first minute.
func (v View) Readings(i int) []registry.Reading {
	return append([]registry.Reading(nil), v.f.Readings(i)...)
}

// SensorObservables lists, per sensor on every box in registry order, its
// name and its observables: the order of a box's readings.
func (v View) SensorObservables() []SensorObservables { return v.f.SensorObservables() }

// BoxID is box i's id.
func (v View) BoxID(i int) string { return v.f.ID(i) }

// BoxIndex is the index of the box of that id.
func (v View) BoxIndex(id string) (int, bool) { return v.f.Index(id) }

// SizeDiskGB is the size's disk, in GB.
func (v View) SizeDiskGB(size string) int64 { return v.f.SizeOf(size).DiskGB }

// BoxStatus is a box's whole state, for the omniscient view.
type BoxStatus struct {
	State      registry.BoxState
	Size       string // the size it runs at
	BilledSize string // the size it is billed at: the new one from a resize's start
	Own        bool   // the player's own restart or resize is in progress
	Pending    int64  // the tick of its pending completion, −1 when none
}

// BoxStatus is box i's whole state.
func (v View) BoxStatus(i int) BoxStatus {
	f := v.f
	return BoxStatus{State: f.State(i), Size: f.Size(i), BilledSize: f.BilledSize(i), Own: f.Own(i), Pending: f.Pending(i)}
}
