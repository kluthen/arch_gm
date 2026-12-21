package sim

// @spec-link [[specification_state_encoding]]
// @spec-link [[specification_snapshot_validity]]
// @spec-link [[module_simulation]]
// @spec-link [[specification_state_optional_sections]]

import (
	"bytes"
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// outputsVersion is the outputs encoding's version.
const outputsVersion = 1

// outputsMagic opens every encoded outputs.
const outputsMagic = "archgm-outputs"

// errDecode is why an encoding was refused; every decoding error wraps it.
var errDecode = codec.ErrDecode

// EncodeOutputs returns what the views read of the last tick and the last
// minute and the state encoding leaves out (spec D120): whether a tick has
// run, the last tick's flow output, and the last minute's Apdex and error
// rate. Restore takes them back, so a restored game's omniscient view
// equals the original's before its next tick. The format is the state
// encoding's: the bytes archgm-outputs, the version 1, then the fields in
// order, the boxes' per step of the path.
func (g *Game) EncodeOutputs() []byte {
	e := &encoder{}
	e.Raw(outputsMagic)
	e.Int(outputsVersion)
	e.Bool(g.monitoring.flowRan)
	outs := g.traffic.Outputs()
	for k := range outs {
		o := &outs[k]
		e.Int(o.Tick)
		e.Float(o.Arrivals)
		e.Float(o.Activity)
		e.Bool(o.Exposure)
		e.Float(o.PAdmit)
		e.Float(o.RTot)
		e.Float(o.Apdex)
		e.Float(o.ErrorRate)
		for i := range o.Boxes {
			b := &o.Boxes[i]
			e.Bool(b.Serves)
			e.Float(b.Arrivals)
			e.Float(b.Admitted)
			e.Float(b.Backlog)
			e.Float(b.Utilisation)
			e.Float(b.Response)
			e.Float(b.Busy)
			e.Float(b.Hold)
			e.Float(b.InFlight)
			e.Float(b.Mem)
			e.Float(b.RAM)
			e.Bool(b.OOM)
		}
	}
	e.Bool(g.monitoring.minuteRan)
	g.market.Segs.save().encodeLast(e)
	// v0.5's: each workload's last minute's arrivals and successes, then
	// each third party's lost events; nothing in a scenario without them.
	workloads.EncodeOutputs(&g.workloads, e)
	return e.Bytes()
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
		g.outbox = noticeOutbox{}
		if !bytes.Equal(g.Encode(), state) || !bytes.Equal(g.EncodeOutputs(), outputs) {
			return nil, fmt.Errorf("%w: a state at tick 0 that is not the game's start", errDecode)
		}
		return g, nil
	}
	g, err := build(s, set, Options{})
	if err != nil {
		return nil, err
	}
	g.outbox = noticeOutbox{}
	if err := g.decodeState(state); err != nil {
		return nil, err
	}
	// The outputs are the last layout's: the state's trees laid out once.
	g.layoutFlow()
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
	d := codec.NewDecoder(state)
	d.Magic(encodingMagic)
	d.Int()
	t := d.Int()
	if d.Err() != nil {
		return -1
	}
	return t
}

// decodeState reads the sections encode writes, in its order.
func (g *Game) decodeState(state []byte) error {
	d := codec.NewDecoder(state)

	// 1. Header.
	d.Magic(encodingMagic)
	if v := d.Int(); d.Err() == nil && v != encodingVersion {
		d.Fail("encoding version %d, not %d", v, encodingVersion)
	}

	// 2. Clock.
	g.tick = d.Int()
	if d.Err() == nil && (g.tick < 0 || g.tick > g.clock.EndTick()) {
		d.Fail("tick %d is outside the game's 0 to %d", g.tick, g.clock.EndTick())
	}
	g.status = status(d.Enum(uint8(ended)+1, "status"))

	// 3. Boxes.
	g.fleet.Decode(d)

	// 4. Segments.
	g.market.Segs.save().decode(d)

	// 5. The minute integrals.
	g.market.Segs.save().decodeMinute(d)
	g.fleet.DecodeMinute(d, g.meterOrder)

	// 6. Ledger.
	g.books.Decode(d, &g.fleet)

	// 7. Events.
	for i := range g.events {
		ev := &g.events[i]
		ev.outcome = EventOutcome(d.Enum(uint8(EventLeftOut)+1, "event outcome"))
		if d.Err() == nil && ev.background && ev.outcome != EventNotFired && ev.outcome != EventLeftOut {
			d.Fail("event %s: a background event's outcome is %s; its firings are its occurrences'", ev.id, ev.outcome)
		}
	}

	// 8. Objectives.
	for i := range g.sc.Objectives {
		g.objectives[i].status = ObjectiveStatus(d.Enum(uint8(ObjectiveUnresolved)+1, "objective status"))
	}

	// 9. The final tick's failures.
	for range d.Count(8) {
		f := d.Int()
		switch {
		case f == -1:
			g.failures = append(g.failures, Failure{Bankrupt: true})
		case f >= 0 && f < scenario.MaxObjectives: // an added objective's index is checked once the offers are read
			g.failures = append(g.failures, Failure{Objective: int(f)})
		default:
			d.Fail("failure %d is neither bankruptcy nor an objective", f)
		}
	}

	// 10. Alerts.
	n := d.Count(17)
	if d.Err() == nil && n > MaxAlertRules {
		d.Fail("%d alert rules, over the %d a game holds", n, MaxAlertRules)
	}
	for range n {
		id, text := d.String(), d.String()
		st := AlertState(d.Enum(uint8(AlertAcknowledged)+1, "alert state"))
		if d.Err() != nil {
			break
		}
		if g.monitoring.ruleIndex(id) >= 0 {
			d.Fail("alert rule %q set twice", id)
			break
		}
		cond, err := g.CheckCondition(text)
		if err != nil {
			d.Fail("alert rule %q: %v", id, err)
			break
		}
		g.monitoring.rules = append(g.monitoring.rules, alertRule{id: id, cond: cond, state: st})
	}

	// The optional sections the game has, fixed by its scenario when it was
	// built, in the order encode writes them.
	for _, sec := range g.optional {
		if d.Err() != nil {
			break
		}
		sec.decode(g, d)
	}
	if d.Err() == nil {
		g.consistency(d)
	}
	if d.Err() == nil {
		g.front.Reads().CheckRecovery(d)
	}
	// The remembered satisfaction is the satisfaction model's, from the
	// state just read.
	g.market.Segs.save().recall()
	return d.Done()
}

// decodeOutputs reads what EncodeOutputs writes.
func (g *Game) decodeOutputs(outputs []byte) error {
	d := codec.NewDecoder(outputs)
	d.Magic(outputsMagic)
	if v := d.Int(); d.Err() == nil && v != outputsVersion {
		d.Fail("outputs version %d, not %d", v, outputsVersion)
	}
	g.monitoring.flowRan = d.Bool()
	outs := g.traffic.Outputs()
	for k := range outs {
		o := &outs[k]
		o.Tick = d.Int()
		o.Arrivals = d.Float()
		o.Activity = d.Float()
		o.Exposure = d.Bool()
		o.PAdmit = d.Float()
		o.RTot = d.Float()
		o.Apdex = d.Float()
		o.ErrorRate = d.Float()
		for i := range o.Boxes {
			b := &o.Boxes[i]
			b.Serves = d.Bool()
			b.Arrivals = d.Float()
			b.Admitted = d.Float()
			b.Backlog = d.Float()
			b.Utilisation = d.Float()
			b.Response = d.Float()
			b.Busy = d.Float()
			b.Hold = d.Float()
			b.InFlight = d.Float()
			b.Mem = d.Float()
			b.RAM = d.Float()
			b.OOM = d.Bool()
		}
	}
	g.monitoring.minuteRan = d.Bool()
	g.market.Segs.save().decodeLast(d)
	workloads.DecodeOutputs(&g.workloads, d)
	return d.Done()
}

// consistency is the final pass of decoding, after every optional section
// (specification_offer_state): what other sections hold that the offers
// derive is checked against the offer list. A failure names an objective
// the game has; a push an offer started is an accepted offer's start_push,
// on its segment, running at the game's tick. A segment is active exactly
// when it was at the start or an accepted offer activated it; the accounts
// offers brought are checked against their first term's start (spec D244).
func (g *Game) consistency(d *decoder) {
	if err := g.market.checkBroughtSegments(g.tick); err != nil {
		d.Fail("%v", err)
		return
	}
	for _, f := range g.failures {
		if !f.Bankrupt && f.Objective >= len(g.objectives) {
			d.Fail("failure of objective %d, of %d", f.Objective, len(g.objectives))
			return
		}
	}
	g.market.Psh.checkOffers(d, g.tick)
}
