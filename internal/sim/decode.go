package sim

// @spec-link [[specification_state_encoding]]
// @spec-link [[specification_snapshot_validity]]
// @spec-link [[module_simulation]]
// @spec-link [[specification_state_optional_sections]]

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// outputsVersion is the outputs encoding's version.
const outputsVersion = 1

// outputsMagic opens every encoded outputs.
const outputsMagic = "archgm-outputs"

// errDecode is why an encoding was refused; every decoding error wraps it.
var errDecode = errors.New("sim: decoding")

// decoder reads what encoder writes. Its first failure sticks: every later
// read gives a zero value, and err says where it failed.
type decoder struct {
	buf []byte
	off int
	err error
}

func (d *decoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf("%w: at byte %d: %s", errDecode, d.off, fmt.Sprintf(format, args...))
	}
}

func (d *decoder) take(n int) []byte {
	if d.err != nil {
		return nil
	}
	if n < 0 || n > len(d.buf)-d.off {
		d.fail("%d bytes wanted, %d left", n, len(d.buf)-d.off)
		return nil
	}
	b := d.buf[d.off : d.off+n]
	d.off += n
	return b
}

func (d *decoder) int() int64 {
	b := d.take(8)
	if b == nil {
		return 0
	}
	return int64(binary.LittleEndian.Uint64(b))
}

func (d *decoder) float() float64 {
	b := d.take(8)
	if b == nil {
		return 0
	}
	return math.Float64frombits(binary.LittleEndian.Uint64(b))
}

func (d *decoder) byte() uint8 {
	b := d.take(1)
	if b == nil {
		return 0
	}
	return b[0]
}

// enum reads an enumeration of n values, numbered from 0.
func (d *decoder) enum(n uint8, what string) uint8 {
	v := d.byte()
	if v >= n {
		d.fail("%s %d is not one of its %d values", what, v, n)
		return 0
	}
	return v
}

func (d *decoder) bool() bool { return d.enum(2, "boolean") == 1 }

// count reads a list's length; each item takes at least least bytes, so a
// length the rest cannot hold is refused before anything is allocated.
func (d *decoder) count(least int) int {
	n := d.int()
	if n < 0 || n > int64((len(d.buf)-d.off)/max(least, 1)) {
		d.fail("a length of %d does not fit in what is left", n)
		return 0
	}
	return int(n)
}

func (d *decoder) string() string { return string(d.take(d.count(1))) }

// magic reads a header's bytes.
func (d *decoder) magic(m string) {
	if b := d.take(len(m)); d.err == nil && string(b) != m {
		d.fail("the header is not %s", m)
	}
}

// done fails when anything is left.
func (d *decoder) done() error {
	if d.err == nil && d.off != len(d.buf) {
		d.fail("%d bytes left over", len(d.buf)-d.off)
	}
	return d.err
}

// EncodeOutputs returns what the views read of the last tick and the last
// minute and the state encoding leaves out (spec D120): whether a tick has
// run, the last tick's flow output, and the last minute's Apdex and error
// rate. Restore takes them back, so a restored game's omniscient view
// equals the original's before its next tick. The format is the state
// encoding's: the bytes archgm-outputs, the version 1, then the fields in
// order, the boxes' per step of the path.
func (g *Game) EncodeOutputs() []byte {
	e := &encoder{}
	e.buf = append(e.buf, outputsMagic...)
	e.int(outputsVersion)
	e.bool(g.flowRan)
	for k := range g.outs {
		o := &g.outs[k]
		e.int(o.Tick)
		e.float(o.Arrivals)
		e.float(o.Activity)
		e.bool(o.Exposure)
		e.float(o.PAdmit)
		e.float(o.RTot)
		e.float(o.Apdex)
		e.float(o.ErrorRate)
		for i := range o.Boxes {
			b := &o.Boxes[i]
			e.bool(b.Serves)
			e.float(b.Arrivals)
			e.float(b.Admitted)
			e.float(b.Backlog)
			e.float(b.Utilisation)
			e.float(b.Response)
			e.float(b.Busy)
			e.float(b.Hold)
			e.float(b.InFlight)
			e.float(b.Mem)
			e.float(b.RAM)
			e.bool(b.OOM)
		}
	}
	e.bool(g.minuteRan)
	for i := range g.segments {
		for k := range g.segments[i].journeys {
			m := &g.segments[i].journeys[k].last
			e.bool(m.traffic)
			e.float(m.apdex)
			e.float(m.errorRate)
		}
	}
	// v0.5's: each journey that requires another, its last minute's
	// blocked requests; nothing in a scenario without one.
	for i := range g.segments {
		for k := range g.segments[i].journeys {
			if j := &g.segments[i].journeys[k]; j.requires >= 0 {
				e.float(j.last.blocked)
			}
		}
	}
	// v0.5's: each workload's last minute's arrivals and successes, then
	// each third party's lost events; nothing in a scenario without them.
	g.encodeWorkloadOutputs(e)
	return e.buf
}

// Restore builds the game of a checked scenario as New does, with no event
// left out, then sets its state from state, a Game.Encode encoding, and
// its outputs from outputs, a Game.EncodeOutputs encoding: each header and
// version checked, every section read with the counts the scenario fixes,
// the optional sections read where the scenario has them, every value in
// its range, nothing left over, and the state re-encoding to the same
// bytes. Its notices outbox is empty, and its Checkpoints()
// lists only those recorded after it. Whether the state is the one a
// checkpoint names is its caller's check, on the hash. A state at tick 0
// is New's, opening run: it restores as New's game, its state and outputs
// the same bytes.
func Restore(s *scenario.Scenario, set *registry.Set, state, outputs []byte) (*Game, error) {
	if encodedTick(state) == 0 {
		g, err := New(s, set, Options{})
		if err != nil {
			return nil, err
		}
		g.outbox = nil
		if !bytes.Equal(g.Encode(), state) || !bytes.Equal(g.EncodeOutputs(), outputs) {
			return nil, fmt.Errorf("%w: a state at tick 0 that is not the game's start", errDecode)
		}
		return g, nil
	}
	g, err := build(s, set, Options{})
	if err != nil {
		return nil, err
	}
	g.outbox = nil
	if err := g.decodeState(state); err != nil {
		return nil, err
	}
	if !bytes.Equal(g.Encode(), state) {
		return nil, fmt.Errorf("%w: the state does not encode back to the same bytes", errDecode)
	}
	if err := g.decodeOutputs(outputs); err != nil {
		return nil, err
	}
	return g, nil
}

// encodedTick is the tick an encoded state is at, or -1 when its header
// does not read.
func encodedTick(state []byte) int64 {
	d := &decoder{buf: state}
	d.magic(encodingMagic)
	d.int()
	t := d.int()
	if d.err != nil {
		return -1
	}
	return t
}

// decodeState reads the sections encode writes, in its order.
func (g *Game) decodeState(state []byte) error {
	d := &decoder{buf: state}

	// 1. Header.
	d.magic(encodingMagic)
	if v := d.int(); d.err == nil && v != encodingVersion {
		d.fail("encoding version %d, not %d", v, encodingVersion)
	}

	// 2. Clock.
	g.tick = d.int()
	if d.err == nil && (g.tick < 0 || g.tick > g.clock.endTick) {
		d.fail("tick %d is outside the game's 0 to %d", g.tick, g.clock.endTick)
	}
	g.status = status(d.enum(uint8(ended)+1, "status"))

	// 3. Boxes.
	for i := range g.boxes {
		b := &g.boxes[i]
		b.state = registry.BoxUp + registry.BoxState(d.enum(boxStateCode(registry.BoxRestoring)+1, "box state"))
		b.gen = d.int()
		b.size = g.sizeID(d, d.string())
		b.billed = g.sizeID(d, d.string())
		b.own = d.bool()
		b.pending = d.int()
		b.backlog = d.float()
		for k := range b.readings {
			b.readings[k] = registry.Reading{Value: d.int(), Data: d.bool()}
		}
	}

	// 4. Segments.
	for i := range g.segments {
		s := &g.segments[i]
		s.Customers = d.int()
		s.Satisfaction = d.float()
		s.BaseChurnAcc = d.float()
		s.DissatisfactionChurnAcc = d.float()
		s.AcquisitionAcc = d.float()
		s.NotWon = d.float()
		s.Won = d.int()
		s.LostUnhappy = d.int()
		s.LostOther = d.int()
		s.badMinutes = d.float()
	}

	// 5. The minute integrals.
	for i := range g.segments {
		s := &g.segments[i]
		for k := range s.journeys {
			j := &s.journeys[k]
			j.e = d.float()
			j.xe = d.float()
			j.errE = d.float()
		}
		s.asum = d.float()
	}
	for _, b := range g.meterOrder {
		bm := &g.boxMinute[b]
		bm.Up = d.int()
		bm.BusySum = d.float()
		bm.MemShareSum = d.float()
	}

	// 6. Ledger.
	g.books.nextBilling = d.int()
	meters := g.books.ledger.Meters()
	for i := range g.boxes {
		usage := make([]ledger.SizeSeconds, d.count(16))
		for k := range usage {
			usage[k] = ledger.SizeSeconds{Size: g.sizeID(d, d.string()), Seconds: d.int()}
			if d.err == nil && usage[k].Seconds < 1 {
				d.fail("box %s: %d seconds at %s", g.boxes[i].id, usage[k].Seconds, usage[k].Size)
			}
			for _, u := range usage[:k] {
				if d.err == nil && u.Size == usage[k].Size {
					d.fail("box %s: size %s metered twice", g.boxes[i].id, u.Size)
				}
			}
		}
		if d.err == nil && len(usage) > 0 && meters.Owned(i) {
			d.fail("box %s stands on a site and is metered", g.boxes[i].id)
		}
		if d.err == nil {
			meters.Restore(i, usage)
		}
	}
	journal := g.books.ledger.Journal()
	for range d.count(48) {
		tick, kind, subject, description := d.int(), d.string(), d.string(), d.string()
		amount, after := money.Amount(d.int()), money.Amount(d.int())
		if d.err != nil {
			break
		}
		if sum := journal.Balance() + amount; (amount > 0 && sum < journal.Balance()) || (amount < 0 && sum > journal.Balance()) || sum != after {
			d.fail("a journal entry's balance after is not the balance plus its amount")
			break
		}
		journal.Append(tick, kind, subject, description, amount)
	}

	// 7. Events.
	for i := range g.events {
		ev := &g.events[i]
		ev.outcome = EventOutcome(d.enum(uint8(EventLeftOut)+1, "event outcome"))
		if d.err == nil && ev.background && ev.outcome != EventNotFired && ev.outcome != EventLeftOut {
			d.fail("event %s: a background event's outcome is %s; its firings are its occurrences'", ev.id, ev.outcome)
		}
	}

	// 8. Objectives.
	for i := range g.sc.Objectives {
		g.objectives[i].status = ObjectiveStatus(d.enum(uint8(ObjectiveUnresolved)+1, "objective status"))
	}

	// 9. The final tick's failures.
	for range d.count(8) {
		f := d.int()
		switch {
		case f == -1:
			g.failures = append(g.failures, Failure{Bankrupt: true})
		case f >= 0 && f < scenario.MaxObjectives: // an added objective's index is checked once the offers are read
			g.failures = append(g.failures, Failure{Objective: int(f)})
		default:
			d.fail("failure %d is neither bankruptcy nor an objective", f)
		}
	}

	// 10. Alerts.
	n := d.count(17)
	if d.err == nil && n > MaxAlertRules {
		d.fail("%d alert rules, over the %d a game holds", n, MaxAlertRules)
	}
	for range n {
		id, text := d.string(), d.string()
		st := AlertState(d.enum(uint8(AlertAcknowledged)+1, "alert state"))
		if d.err != nil {
			break
		}
		if g.ruleIndex(id) >= 0 {
			d.fail("alert rule %q set twice", id)
			break
		}
		cond, err := g.CheckCondition(text)
		if err != nil {
			d.fail("alert rule %q: %v", id, err)
			break
		}
		g.rules = append(g.rules, alertRule{id: id, cond: cond, state: st})
	}

	// The optional sections the game has, fixed by its scenario when it was
	// built, in the order encode writes them.
	for _, sec := range g.optional {
		if d.err != nil {
			break
		}
		sec.decode(g, d)
	}
	if d.err == nil {
		g.consistency(d)
	}
	if d.err == nil {
		g.checkRecovery(d)
	}
	// The remembered satisfaction is the satisfaction model's, from the
	// state just read.
	for i := range g.segments {
		g.segments[i].Recall()
	}
	return d.done()
}

// sizeID is id when it is a size of the catalogue, else a failure.
func (g *Game) sizeID(d *decoder, id string) string {
	if _, ok := g.sizes[id]; d.err == nil && !ok {
		d.fail("unknown size %q", id)
	}
	return id
}

// decodeOutputs reads what EncodeOutputs writes.
func (g *Game) decodeOutputs(outputs []byte) error {
	d := &decoder{buf: outputs}
	d.magic(outputsMagic)
	if v := d.int(); d.err == nil && v != outputsVersion {
		d.fail("outputs version %d, not %d", v, outputsVersion)
	}
	g.flowRan = d.bool()
	for k := range g.outs {
		o := &g.outs[k]
		o.Tick = d.int()
		o.Arrivals = d.float()
		o.Activity = d.float()
		o.Exposure = d.bool()
		o.PAdmit = d.float()
		o.RTot = d.float()
		o.Apdex = d.float()
		o.ErrorRate = d.float()
		for i := range o.Boxes {
			b := &o.Boxes[i]
			b.Serves = d.bool()
			b.Arrivals = d.float()
			b.Admitted = d.float()
			b.Backlog = d.float()
			b.Utilisation = d.float()
			b.Response = d.float()
			b.Busy = d.float()
			b.Hold = d.float()
			b.InFlight = d.float()
			b.Mem = d.float()
			b.RAM = d.float()
			b.OOM = d.bool()
		}
	}
	g.minuteRan = d.bool()
	for i := range g.segments {
		for k := range g.segments[i].journeys {
			m := &g.segments[i].journeys[k].last
			m.traffic = d.bool()
			m.apdex = d.float()
			m.errorRate = d.float()
		}
	}
	for i := range g.segments {
		for k := range g.segments[i].journeys {
			if j := &g.segments[i].journeys[k]; j.requires >= 0 {
				j.last.blocked = d.float()
			}
		}
	}
	g.decodeWorkloadOutputs(d)
	return d.done()
}
