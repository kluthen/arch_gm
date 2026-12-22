package durability

// The transfers' parts of the durability section (MS v0.5.2 §8, §11.2):
// group 3, the next transfer sequence number; group 4, the transfers in
// progress in their visiting order; group 9, the month's free egress used.
// Written and read by the transfers alone.
//
// @spec-link [[specification_state_durability_section]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
)

// encodeNext writes the next transfer sequence number.
func (b *transferBook) encodeNext(e *encoder) { e.Int(b.next) }

// decodeNext reads the next transfer sequence number, refusing a negative
// one.
func (b *transferBook) decodeNext(d *decoder) {
	n := d.Int()
	if d.Err() == nil && n < 0 {
		d.Fail("durability: transfer sequence number %d negative", n)
	}
	b.next = n
}

// encode writes the transfers in progress, in their visiting order, each
// one's source box by id.
// @spec-link [[specification_sim_durability_save_parts]]
// @spec-link [[specification_sim_transfers]]
// @spec-link [[rule_saves_resume_with_backups_in_flight]]
func (ts *transfers) encode(e *encoder) {
	e.Int(int64(len(*ts.list)))
	for _, x := range *ts.list {
		e.Int(x.seq)
		e.String(x.policy)
		e.Int(int64(x.leg))
		e.String(ts.fleet.ID(x.from))
		e.String(x.to)
		e.Int(x.start)
		e.Byte(uint8(x.phase))
		e.Float(x.kb)
		e.Float(x.reserved)
		e.Float(x.egressKB)
		e.String(x.what)
		e.Int(x.point)
		e.Int(x.chain)
		e.Float(x.gb)
		e.Bool(x.usable)
		e.String(x.failReason)
		e.String(x.failTarget)
	}
}

// sourceCheck refuses a saved transfer its source's records do not hold,
// given its saved leg, its source box's id and the box it names (ok false
// for none): run where the decoder holds both records.
type sourceCheck func(x *transfer, leg int64, from string, box int, fromOK bool)

// decode reads what encode writes, refusing more transfers than the
// policies' targets and the boxes' restores make, each checked against its
// source's records by check, and puts them in their visiting order. Their
// trees are described once the section is read.
// @spec-link [[specification_sim_durability_save_parts]]
// @spec-link [[specification_sim_transfers]]
// @spec-link [[rule_saves_resume_with_backups_in_flight]]
func (ts *transfers) decode(d *decoder, check sourceCheck) {
	n := d.Count(8)
	if bound := registry.MaxPolicies*registry.MaxPolicyTargets + ts.fleet.Count(); n > bound {
		d.Fail("durability: %d transfers, more than %d", n, bound)
		return
	}
	for range n {
		x := ts.decodeOne(d, check)
		if d.Err() != nil {
			return
		}
		*ts.list = append(*ts.list, x)
	}
	slices.SortFunc(*ts.list, visitOrder)
}

// decodeOne reads one transfer, refusing a phase out of range and what
// check refuses: a restore's leg at leg 0, a run's at its target order.
func (ts *transfers) decodeOne(d *decoder, check sourceCheck) transfer {
	var x transfer
	x.seq = d.Int()
	x.policy = d.String()
	leg := d.Int()
	from := d.String()
	x.to = d.String()
	x.start = d.Int()
	x.phase = transferPhase(d.Enum(uint8(transferPhases), "transfer phase"))
	x.kb = d.Float()
	x.reserved = d.Float()
	x.egressKB = d.Float()
	x.what = d.String()
	x.point = d.Int()
	x.chain = d.Int()
	x.gb = d.Float()
	x.usable = d.Bool()
	x.failReason, x.failTarget = d.String(), d.String()
	if d.Err() != nil {
		return x
	}
	i, ok := ts.fleet.Index(from)
	check(&x, leg, from, i, ok)
	if x.phase == transferRestoring || x.phase == transferReplaying {
		x.leg, x.from = 0, i
		return x
	}
	x.leg, x.from = int(leg), i
	return x
}

// encodeEgress writes the month's free egress used.
func (b *transferBook) encodeEgress(e *encoder) { e.Float(b.egressUsed) }

// decodeEgress reads the month's free egress used, refusing a figure
// negative or not finite.
func (b *transferBook) decodeEgress(d *decoder) {
	v := d.Float()
	if d.Err() == nil && (!detmath.IsFinite(v) || v < 0) {
		d.Fail("durability: free egress used %v negative or not finite", v)
	}
	b.egressUsed = v
}

// The read methods of the records, for the other owners (MS v0.5.2 §13.2).

// Chain is the transfer's chain.
func (x *transfer) Chain() int64 { return x.chain }

// EgressKB is the transfer's egressKB.
func (x *transfer) EgressKB() float64 { return x.egressKB }

// FailReason is the transfer's failReason.
func (x *transfer) FailReason() string { return x.failReason }

// FailTarget is the transfer's failTarget.
func (x *transfer) FailTarget() string { return x.failTarget }

// From is the transfer's from.
func (x *transfer) From() int { return x.from }

// GB is the transfer's gb.
func (x *transfer) GB() float64 { return x.gb }

// KB is the transfer's kb.
func (x *transfer) KB() float64 { return x.kb }

// Phase is the transfer's phase.
func (x *transfer) Phase() transferPhase { return x.phase }

// Point is the transfer's point.
func (x *transfer) Point() int64 { return x.point }

// Policy is the transfer's policy.
func (x *transfer) Policy() string { return x.policy }

// Reserved is the transfer's reserved.
func (x *transfer) Reserved() float64 { return x.reserved }

// Seq is the transfer's seq.
func (x *transfer) Seq() int64 { return x.seq }

// To is the transfer's to.
func (x *transfer) To() string { return x.to }

// Usable is the transfer's usable.
func (x *transfer) Usable() bool { return x.usable }

// What is the transfer's what.
func (x *transfer) What() string { return x.what }

// EgressUsed is the transfers's egressUsed.
func (b *transferBook) EgressUsed() float64 { return b.egressUsed }

// Next is the transfers's next.
func (b *transferBook) Next() int64 { return b.next }
