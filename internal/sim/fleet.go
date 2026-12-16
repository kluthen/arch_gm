package sim

// @spec-link [[module_simulation]]
// @spec-link [[req_box_states]]
// @spec-link [[api_entry_state_access]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// fleet is the boxes: their lookup by id, sizes, sensors and minute sums
// (specs/versions/v0.5.1/master-spec.md §7.1). It holds no pointer to the
// game. A box's state is assigned by setState alone, which boxlife alone
// calls (specs/versions/v0.5.2/master-spec.md §6.2); loading a save sets it
// in decode.
type fleet struct {
	boxes   []box
	boxByID map[string]int // lookup only, never iterated
	sizes   map[string]*scenario.Size
	sensors []sensor
	// boxMinute is each box's sums over the minute's ticks it was up, by
	// scenario index: state.
	boxMinute []flow.BoxMinute
}

// indexSizes indexes the catalogue's sizes by id, read in place.
func (f *fleet) indexSizes(sizes []scenario.Size) {
	f.sizes = map[string]*scenario.Size{}
	for i := range sizes {
		f.sizes[sizes[i].ID] = &sizes[i]
	}
}

// SizeOf is a size of the catalogue, read in place (a copy of it costs
// more than the read); an unknown id is a bug.
func (f *fleet) SizeOf(id string) *scenario.Size {
	z, ok := f.sizes[id]
	if !ok {
		panic(fmt.Sprintf("sim: unknown size %q", id))
	}
	return z
}

// sizeID is id when it is a size of the catalogue, else a failure.
func (f *fleet) sizeID(d *decoder, id string) string {
	if _, ok := f.sizes[id]; d.Err() == nil && !ok {
		d.Fail("unknown size %q", id)
	}
	return id
}

func (f *fleet) readingsPerBox() int {
	n := 0
	for _, s := range f.sensors {
		n += s.n
	}
	return n
}

// build builds the scenario's boxes, each from its component, up at its
// size, after the sensors.
func (f *fleet) build(boxes []scenario.Box, components *registry.Registry[registry.Component]) error {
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
			size: b.Size, billed: b.Size, pending: -1,
			readings: make([]registry.Reading, f.readingsPerBox()),
		})
	}
	return nil
}

// setState puts box i in state st with a new generation, so that every
// completion scheduled before is ignored: the one assignment of a box's
// state outside loading a save, boxlife its only caller.
func (f *fleet) setState(i int, st registry.BoxState) {
	b := &f.boxes[i]
	b.state = st
	b.gen++
}

// await sets box i's pending completion: its tick, −1 for none, and whether
// it ends the player's own restart or resize.
func (f *fleet) await(i int, own bool, pending int64) {
	b := &f.boxes[i]
	b.own, b.pending = own, pending
}

// emptyQueue drops box i's backlog.
func (f *fleet) emptyQueue(i int) { f.boxes[i].backlog = 0 }

// bill bills box i at size from now, a size of the catalogue.
func (f *fleet) bill(i int, size string) {
	f.SizeOf(size)
	f.boxes[i].billed = size
}

// runBilled runs box i at the size it is billed at.
func (f *fleet) runBilled(i int) {
	b := &f.boxes[i]
	b.size = b.billed
}

// due tells whether a completion of box i at generation gen applies at
// tick t: its generation still the box's, due now.
func (f *fleet) due(i int, gen, t int64) bool {
	b := &f.boxes[i]
	return gen == b.gen && b.pending == t
}

// completion is what box i's completion ends: own says the player's own
// restart or resize, kind which.
func (f *fleet) completion(i int) (kind string, own bool) {
	b := &f.boxes[i]
	if !b.own {
		return "", false
	}
	kind = actionRestart
	if b.state == registry.BoxResizing {
		kind = actionResize
	}
	return kind, true
}

// Count is the number of boxes.
func (f *fleet) Count() int { return len(f.boxes) }

// ID is box i's id.
func (f *fleet) ID(i int) string { return f.boxes[i].id }

// IDs lists the box ids, in scenario order.
func (f *fleet) IDs() []string {
	ids := make([]string, len(f.boxes))
	for i := range f.boxes {
		ids[i] = f.boxes[i].id
	}
	return ids
}

// State is box i's state.
func (f *fleet) State(i int) registry.BoxState { return f.boxes[i].state }

// Size is box i's current size id.
func (f *fleet) Size(i int) string { return f.boxes[i].size }

// Gen is box i's generation: it moves with every state the box is put in.
func (f *fleet) Gen(i int) int64 { return f.boxes[i].gen }

// Pending is the tick box i's pending completion is due at, −1 for none.
func (f *fleet) Pending(i int) int64 { return f.boxes[i].pending }

// Backlog is box i's backlog of calls carried to the next tick.
func (f *fleet) Backlog(i int) float64 { return f.boxes[i].backlog }

// BoxMinute is box i's sums over the minute's ticks it was up so far.
func (f *fleet) BoxMinute(i int) flow.BoxMinute { return f.boxMinute[i] }

// BootTime is box i's boot time.
func (f *fleet) BootTime(i int) time.Duration { return f.boxes[i].spec.BootTime }

// Own tells whether the player's own restart or resize is in progress on
// box i.
func (f *fleet) Own(i int) bool { return f.boxes[i].own }

// Readings are a copy of box i's latest sensor readings.
func (f *fleet) Readings(i int) []registry.Reading {
	return append([]registry.Reading(nil), f.boxes[i].readings...)
}

// sensorObservables lists, per sensor on every box in registry order, its
// name and its observables.
func (f *fleet) sensorObservables() []SensorObservables {
	out := make([]SensorObservables, len(f.sensors))
	for i, s := range f.sensors {
		out[i] = SensorObservables{Sensor: s.name, Observables: s.impl.Observables()}
	}
	return out
}

// sample publishes every box's sensor readings for the minute that ended:
// from the box's sums over the ticks it was up, no data when it was up for
// none of them.
func (f *fleet) sample() {
	for i := range f.boxes {
		b := &f.boxes[i]
		bm := f.boxMinute[i]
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

// checkMinute fails on a NaN or an infinity in a box's minute sums, the
// boxes in order, naming the tick.
func (f *fleet) checkMinute(t int64, order []int) error {
	for _, b := range order {
		bm := &f.boxMinute[b]
		if !detmath.IsFinite(bm.BusySum) {
			return detmath.CheckFinite(t, flow.Layer, "box "+f.boxes[b].id+" minute busy sum", bm.BusySum)
		}
		if !detmath.IsFinite(bm.MemShareSum) {
			return detmath.CheckFinite(t, flow.Layer, "box "+f.boxes[b].id+" minute memory share sum", bm.MemShareSum)
		}
	}
	return nil
}

// encode writes the boxes' section of the state, in scenario order.
func (f *fleet) encode(e *encoder) {
	for i := range f.boxes {
		b := &f.boxes[i]
		e.Byte(boxStateCode(b.state))
		e.Int(b.gen)
		e.String(b.size)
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

// decode reads what encode writes.
func (f *fleet) decode(d *decoder) {
	for i := range f.boxes {
		b := &f.boxes[i]
		b.state = registry.BoxUp + registry.BoxState(d.Enum(boxStateCode(registry.BoxRestoring)+1, "box state"))
		b.gen = d.Int()
		b.size = f.sizeID(d, d.String())
		b.billed = f.sizeID(d, d.String())
		b.own = d.Bool()
		b.pending = d.Int()
		b.backlog = d.Float()
		for k := range b.readings {
			b.readings[k] = registry.Reading{Value: d.Int(), Data: d.Bool()}
		}
	}
}

// encodeMinute writes the boxes' minute sums, the boxes in order.
func (f *fleet) encodeMinute(e *encoder, order []int) {
	for _, b := range order {
		bm := &f.boxMinute[b]
		e.Int(bm.Up)
		e.Float(bm.BusySum)
		e.Float(bm.MemShareSum)
	}
}

// decodeMinute reads what encodeMinute writes.
func (f *fleet) decodeMinute(d *decoder, order []int) {
	for _, b := range order {
		bm := &f.boxMinute[b]
		bm.Up = d.Int()
		bm.BusySum = d.Float()
		bm.MemShareSum = d.Float()
	}
}

// profile is box i's kind's profile: what its kind has.
func (f *fleet) profile(i int) registry.Profile { return f.boxes[i].prof }

// BoxSpec is box i's component parameters.
func (f *fleet) BoxSpec(i int) registry.BoxSpec { return f.boxes[i].spec }

// BilledSize is the size id box i is billed at.
func (f *fleet) BilledSize(i int) string { return f.boxes[i].billed }

// Index is the index of the box of that id.
func (f *fleet) Index(id string) (int, bool) {
	i, ok := f.boxByID[id]
	return i, ok
}

// stores tells whether box i holds copies rather than data of its own:
// object storage, disk space and no data (MS v0.5 §11.5).
func (f *fleet) stores(i int) bool {
	p := f.boxes[i].prof
	return p.Space && !p.Data
}

// anyStores tells whether the game has an object storage box, on a site
// or not.
func (f *fleet) anyStores() bool {
	for i := range f.boxes {
		if f.stores(i) {
			return true
		}
	}
	return false
}
