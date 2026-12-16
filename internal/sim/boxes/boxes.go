// Package boxes is the game's boxes: their lookup by id, states, sizes, sensors
// readings and minute sums (specification_sim_boxes_api). It holds no pointer
// to the game. A box's state is assigned by SetState alone, which boxlife
// alone calls; loading a save sets it in Decode.
package boxes

// @spec-link [[module_simulation]]
// @spec-link [[specification_sim_boxes_api]]
// @spec-link [[specification_sim_boxes_state_route]]
// @spec-link [[req_box_states]]
// @spec-link [[api_entry_state_access]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// The action kinds whose completion the simulation announces, by the state
// the player's own change put the box in: equal to their registry names.
const (
	ActionRestart = "restart"
	ActionResize  = "resize"
)

// StateCode numbers a box state from 0 in its declared order: up, down,
// restarting, resizing, restoring.
func StateCode(s registry.BoxState) uint8 {
	return uint8(s - registry.BoxUp)
}

// DecodeState reads a box state StateCode wrote, failing through d on a code
// out of its range.
func DecodeState(d *codec.Decoder) registry.BoxState {
	return registry.BoxUp + registry.BoxState(d.Enum(StateCode(registry.BoxRestoring)+1, "box state"))
}

// SensorObservables is one sensor's observables.
type SensorObservables struct {
	Sensor      string
	Observables []string
}

// box is one box's state and what its scenario fixes.
type box struct {
	id      string
	spec    registry.BoxSpec
	state   registry.BoxState
	gen     int64          // bumped by every state change
	size    *scenario.Size // the size it runs at, read in place
	billed  string         // the size it is billed at: the new one from a resize's start
	own     bool           // the player's own restart or resize is in progress
	pending int64          // the tick of its pending completion, −1 when none
	backlog float64
	// prof is its component's resource profile (MS v0.5 §11.1).
	prof registry.Profile
	// readings are each sensor's latest readings, sensors in registry
	// order, readings in their observables' order.
	readings []registry.Reading
}

// sensor is one sensor on every box.
type sensor struct {
	name string
	impl registry.Sensor
	n    int // its observables
}

// Fleet is the boxes: their lookup by id, sizes, sensors and minute sums.
// It holds no pointer to the game. A box's state is assigned by SetState
// alone, which boxlife alone calls; loading a save sets it in Decode.
type Fleet struct {
	boxes   []box
	boxByID map[string]int // lookup only, never iterated
	sizes   map[string]*scenario.Size
	sensors []sensor
	// minutes are each box's sums over the minute's ticks it was up, by
	// scenario index: state.
	minutes
}

// readingsPerBox is the readings a box has: its sensors' observables.
func readingsPerBox(sensors []sensor) int {
	n := 0
	for _, s := range sensors {
		n += s.n
	}
	return n
}

// SizeOf is a size of the catalogue, read in place (a copy of it costs
// more than the read); an unknown id is a bug.
func (f *Fleet) SizeOf(id string) *scenario.Size {
	z, ok := f.sizes[id]
	if !ok {
		panic(fmt.Sprintf("sim: unknown size %q", id))
	}
	return z
}

// SizeID is id when it is a size of the catalogue, else a failure.
func (f *Fleet) SizeID(d *codec.Decoder, id string) string {
	if _, ok := f.sizes[id]; d.Err() == nil && !ok {
		d.Fail("unknown size %q", id)
	}
	return id
}

// Build indexes the catalogue's sizes by id, read in place, and builds the
// scenario's boxes, each from its component, up at its size, after the
// sensors, with their minute sums at zero.
func (f *Fleet) Build(sizes []scenario.Size, boxes []scenario.Box, components *registry.Registry[registry.Component]) error {
	f.sizes = map[string]*scenario.Size{}
	for i := range sizes {
		f.sizes[sizes[i].ID] = &sizes[i]
	}
	f.boxByID = map[string]int{}
	for i, b := range boxes {
		comp, err := components.Lookup(b.Kind)
		if err != nil {
			return fmt.Errorf("sim: box %s: %w", b.ID, err)
		}
		if _, ok := f.sizes[b.Size]; !ok {
			return fmt.Errorf("sim: box %s: unknown size %q", b.ID, b.Size)
		}
		f.boxByID[b.ID] = i
		f.boxes = append(f.boxes, box{
			id: b.ID, spec: comp.Impl.Box(b.Params), prof: comp.Impl.Profile(), state: registry.BoxUp,
			size: f.sizes[b.Size], billed: b.Size, pending: -1,
			readings: make([]registry.Reading, readingsPerBox(f.sensors)),
		})
	}
	f.make(len(f.boxes))
	return nil
}

// SetState puts box i in state st with a new generation, so that every
// completion scheduled before is ignored: the one assignment of a box's
// state outside loading a save, boxlife its only caller (the tests' forces are in force.go).
func (f *Fleet) SetState(i int, st registry.BoxState) {
	b := &f.boxes[i]
	b.state = st
	b.gen++
}

// Await sets box i's pending completion: its tick, −1 for none, and whether
// it ends the player's own restart or resize.
func (f *Fleet) Await(i int, own bool, pending int64) {
	b := &f.boxes[i]
	b.own, b.pending = own, pending
}

// EmptyQueue drops box i's backlog.
func (f *Fleet) EmptyQueue(i int) { f.boxes[i].backlog = 0 }

// Bill bills box i at size from now, a size of the catalogue.
func (f *Fleet) Bill(i int, size string) {
	f.SizeOf(size)
	f.boxes[i].billed = size
}

// RunBilled runs box i at the size it is billed at.
func (f *Fleet) RunBilled(i int) {
	b := &f.boxes[i]
	b.size = f.SizeOf(b.billed)
}

// Due tells whether a completion of box i at generation gen applies at
// tick t: its generation still the box's, due now.
func (f *Fleet) Due(i int, gen, t int64) bool {
	b := &f.boxes[i]
	return gen == b.gen && b.pending == t
}

// Completion is what box i's completion ends: own says the player's own
// restart or resize, kind which.
func (f *Fleet) Completion(i int) (kind string, own bool) {
	b := &f.boxes[i]
	if !b.own {
		return "", false
	}
	kind = ActionRestart
	if b.state == registry.BoxResizing {
		kind = ActionResize
	}
	return kind, true
}

// Count is the number of boxes.
func (f *Fleet) Count() int { return len(f.boxes) }

// ID is box i's id.
func (f *Fleet) ID(i int) string { return f.boxes[i].id }

// IDs lists the box ids, in scenario order.
func (f *Fleet) IDs() []string {
	ids := make([]string, len(f.boxes))
	for i := range f.boxes {
		ids[i] = f.boxes[i].id
	}
	return ids
}

// State is box i's state.
func (f *Fleet) State(i int) registry.BoxState { return f.boxes[i].state }

// Size is box i's current size id.
func (f *Fleet) Size(i int) string { return f.boxes[i].size.ID }

// CurrentSize is the size box i runs at, read in place: SizeOf(Size(i))
// without its lookup, which the flow and the meters would make every tick.
func (f *Fleet) CurrentSize(i int) *scenario.Size { return f.boxes[i].size }

// Gen is box i's generation: it moves with every state the box is put in.
func (f *Fleet) Gen(i int) int64 { return f.boxes[i].gen }

// Pending is the tick box i's pending completion is due at, −1 for none.
func (f *Fleet) Pending(i int) int64 { return f.boxes[i].pending }

// Backlog is box i's backlog of calls carried to the next tick.
func (f *Fleet) Backlog(i int) float64 { return f.boxes[i].backlog }

// BootTime is box i's boot time.
func (f *Fleet) BootTime(i int) time.Duration { return f.boxes[i].spec.BootTime }

// Own tells whether the player's own restart or resize is in progress on
// box i.
func (f *Fleet) Own(i int) bool { return f.boxes[i].own }

// Readings are box i's latest sensor readings, read in place (the alert
// rules read one every tick): never written through, nor kept past the
// next minute's end.
func (f *Fleet) Readings(i int) []registry.Reading { return f.boxes[i].readings }

// SensorObservables lists, per sensor on every box in registry order, its
// name and its observables.
func (f *Fleet) SensorObservables() []SensorObservables {
	out := make([]SensorObservables, len(f.sensors))
	for i, s := range f.sensors {
		out[i] = SensorObservables{Sensor: s.name, Observables: s.impl.Observables()}
	}
	return out
}

// Sample publishes every box's sensor readings for the minute that ended:
// from the box's sums over the ticks it was up, no data when it was up for
// none of them.
func (f *Fleet) Sample() {
	for i := range f.boxes {
		b := &f.boxes[i]
		bm := f.sums[i]
		m := registry.BoxMinute{Up: bm.Up, BusySum: bm.BusySum, MemShareSum: bm.MemShareSum}
		at := 0
		for _, s := range f.sensors {
			r := s.impl.Sample(m)
			if len(r) != s.n {
				panic(fmt.Sprintf("sim: sensor %s gave %d readings for %d observables", s.name, len(r), s.n))
			}
			copy(b.readings[at:], r)
			at += s.n
		}
	}
}

// CheckMinute fails on a NaN or an infinity in a box's minute sums, the
// boxes in order, naming the tick.
func (f *Fleet) CheckMinute(t int64, order []int) error {
	for _, b := range order {
		bm := &f.sums[b]
		if !detmath.IsFinite(bm.BusySum) {
			return detmath.CheckFinite(t, flow.Layer, "box "+f.boxes[b].id+" minute busy sum", bm.BusySum)
		}
		if !detmath.IsFinite(bm.MemShareSum) {
			return detmath.CheckFinite(t, flow.Layer, "box "+f.boxes[b].id+" minute memory share sum", bm.MemShareSum)
		}
	}
	return nil
}

// Encode writes the boxes' section of the state, in scenario order.
func (f *Fleet) Encode(e *codec.Encoder) {
	for i := range f.boxes {
		b := &f.boxes[i]
		e.Byte(StateCode(b.state))
		e.Int(b.gen)
		e.String(b.size.ID)
		e.String(b.billed)
		e.Bool(b.own)
		e.Int(b.pending)
		e.Float(b.backlog)
		for _, r := range b.readings {
			e.Int(r.Value)
			e.Bool(r.Data)
		}
	}
}

// Decode reads what Encode writes.
func (f *Fleet) Decode(d *codec.Decoder) {
	for i := range f.boxes {
		b := &f.boxes[i]
		b.state = DecodeState(d)
		b.gen = d.Int()
		if z, ok := f.sizes[f.SizeID(d, d.String())]; ok {
			b.size = z
		}
		b.billed = f.SizeID(d, d.String())
		b.own = d.Bool()
		b.pending = d.Int()
		b.backlog = d.Float()
		for k := range b.readings {
			b.readings[k] = registry.Reading{Value: d.Int(), Data: d.Bool()}
		}
	}
}

// Profile is box i's kind's profile: what its kind has.
func (f *Fleet) Profile(i int) registry.Profile { return f.boxes[i].prof }

// BoxSpec is box i's component parameters, read in place (the flow reads
// them every tick, and a copy of them costs more than the read): never
// written through.
func (f *Fleet) BoxSpec(i int) *registry.BoxSpec { return &f.boxes[i].spec }

// BilledSize is the size id box i is billed at.
func (f *Fleet) BilledSize(i int) string { return f.boxes[i].billed }

// Index is the index of the box of that id.
func (f *Fleet) Index(id string) (int, bool) {
	i, ok := f.boxByID[id]
	return i, ok
}

// Stores tells whether box i holds copies rather than data of its own:
// object storage, disk space and no data (MS v0.5 §11.5).
func (f *Fleet) Stores(i int) bool {
	p := f.boxes[i].prof
	return p.Space && !p.Data
}

// AnyStores tells whether the game has an object storage box, on a site
// or not.
func (f *Fleet) AnyStores() bool {
	for i := range f.boxes {
		if f.Stores(i) {
			return true
		}
	}
	return false
}

// AddSensor adds a sensor to every box, after the ones before it.
func (f *Fleet) AddSensor(name string, impl registry.Sensor) {
	f.sensors = append(f.sensors, sensor{name: name, impl: impl, n: len(impl.Observables())})
}

// SetBacklog sets box i's backlog of calls carried to the next tick: what
// the flow's output leaves.
func (f *Fleet) SetBacklog(i int, v float64) { f.boxes[i].backlog = v }
