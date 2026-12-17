package sim

// @spec-link [[specification_state_encoding]]
// @spec-link [[specification_snapshot_validity]]
// @spec-link [[module_simulation]]
// @spec-link [[specification_state_optional_sections]]

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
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
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			m := &g.market.segments[i].journeys[k].last
			e.Bool(m.traffic)
			e.Float(m.apdex)
			e.Float(m.errorRate)
		}
	}
	// v0.5's: each journey that requires another, its last minute's
	// blocked requests; nothing in a scenario without one.
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			if j := &g.market.segments[i].journeys[k]; j.requires >= 0 {
				e.Float(j.last.blocked)
			}
		}
	}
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
	g.market.decodeSegments(d)

	// 5. The minute integrals.
	g.market.decodeMinute(d)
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
		g.front.recovery.check(d)
	}
	// The remembered satisfaction is the satisfaction model's, from the
	// state just read.
	for i := range g.market.segments {
		g.market.segments[i].Recall()
	}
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
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			m := &g.market.segments[i].journeys[k].last
			m.traffic = d.Bool()
			m.apdex = d.Float()
			m.errorRate = d.Float()
		}
	}
	for i := range g.market.segments {
		for k := range g.market.segments[i].journeys {
			if j := &g.market.segments[i].journeys[k]; j.requires >= 0 {
				j.last.blocked = d.Float()
			}
		}
	}
	workloads.DecodeOutputs(&g.workloads, d)
	return d.Done()
}

// checkTransferSource refuses a saved transfer its source's records do not
// hold, where the decoder holds both (MS v0.5.2 §8): a restore's leg by the
// restores, a run's by its policy.
func checkTransferSource(g *Game, d *decoder, x *transfer, leg int64, from string, box int, fromOK bool) {
	if x.Phase() == transferRestoring || x.Phase() == transferReplaying {
		checkRestoreTransfer(d, &g.front.records, &g.front.restores, &g.fleet, *x, leg, box, fromOK)
		return
	}
	checkPolicyTransfer(d, &g.front.records, x, leg, from, fromOK)
}

// checkRestoreTransfer refuses a restore's transfer that its restore does
// not hold: a policy or a leg of its own, a box that is not the restored
// one, a phase the restore is not in, a second one for the same restore, or
// a figure negative or not finite. The restores read before it answer for
// their records.
func checkRestoreTransfer(d *decoder, dur *records, rs *restores, fleet *boxes.Fleet, x transfer, leg int64, from int, fromOK bool) {
	dest, destOK := fleet.Index(x.To())
	k := -1
	if destOK {
		k = rs.at(dest)
	}
	switch {
	case x.Seq() < 0 || x.Seq() >= dur.book.Next() ||
		slices.ContainsFunc(dur.transfers, func(o transfer) bool { return o.Seq() == x.Seq() }):
		d.Fail("durability: transfer %d out of sequence or twice", x.Seq())
	case x.Policy() != "" || leg != 0 || x.FailReason() != "" || x.FailTarget() != "" || !fromOK || k < 0:
		d.Fail("durability: transfer %d is a restore's, with no policy, leg or failure, from and into boxes the scenario holds", x.Seq())
	case !rs.fits(k, x, from, dest):
		d.Fail("durability: transfer %d does not fit the phase of the restore into box %s", x.Seq(), x.To())
	case rs.transferAt(dest) >= 0:
		d.Fail("durability: two transfers for the restore into box %s", x.To())
	case slices.ContainsFunc([]float64{x.KB(), x.Reserved(), x.EgressKB(), x.GB()}, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }):
		d.Fail("durability: transfer %d has a figure negative or not finite", x.Seq())
	}
}

// checkPolicyTransfer refuses a run's transfer whose sequence number the
// transfers' book or the transfers read before it refuse, or whose policy,
// leg, box or phase the policies do not hold, or with a figure negative or
// not finite.
func checkPolicyTransfer(d *decoder, dur *records, x *transfer, leg int64, from string, fromOK bool) {
	k := dur.policies.index(x.Policy())
	switch {
	case x.Seq() < 0 || x.Seq() >= dur.book.Next() ||
		slices.ContainsFunc(dur.transfers, func(o transfer) bool { return o.Seq() == x.Seq() }):
		d.Fail("durability: transfer %d out of sequence or twice", x.Seq())
	case k < 0:
		d.Fail("durability: transfer %d of policy %q, which the section does not hold", x.Seq(), x.Policy())
	case leg < 0 || leg >= int64(len(dur.policies[k].Set().Where)) || dur.policies[k].Set().Where[leg] != x.To():
		d.Fail("durability: transfer %d to %q, not its policy's target %d", x.Seq(), x.To(), leg+1)
	case !fromOK:
		d.Fail("durability: transfer %d from %q, which the scenario does not hold", x.Seq(), from)
	case (x.Phase() == transferShipping) != (dur.policies[k].Set().Kind == registry.PolicyContinuous):
		d.Fail("durability: transfer %d's phase does not fit policy %q's kind", x.Seq(), x.Policy())
	case x.FailReason() != "" && !slices.Contains([]string{ReasonTargetFull, ReasonUnreachable, ReasonSourceDown, reasonLineDown}, x.FailReason()):
		d.Fail("durability: transfer %d failed for %q, no reason a run fails for", x.Seq(), x.FailReason())
	case slices.ContainsFunc([]float64{x.KB(), x.Reserved(), x.EgressKB(), x.GB()}, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }):
		d.Fail("durability: transfer %d has a figure negative or not finite", x.Seq())
	}
}
