package sim

// The transfers' parts of the durability section (MS v0.5.2 §8, §11.2):
// group 3, the next transfer sequence number; group 4, the transfers in
// progress in their visiting order; group 9, the month's free egress used.
// Written and read by the transfers alone.
//
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
// @spec-link [[specification_sim_transfers]]
// @spec-link [[rule_saves_resume_with_backups_in_flight]]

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

// encodeTransfers writes the transfers in progress, in their visiting
// order.
func (g *Game) encodeTransfers(e *encoder) {
	e.Int(int64(len(g.dur.transfers)))
	for _, x := range g.dur.transfers {
		encodeTransfer(e, g, x)
	}
}

// encodeTransfer writes one transfer, its source box by id.
func encodeTransfer(e *encoder, g *Game, x transfer) {
	e.Int(x.seq)
	e.String(x.policy)
	e.Int(int64(x.leg))
	e.String(g.fleet.ID(x.from))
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

// decodeTransfers reads what encodeTransfers writes, refusing more
// transfers than the policies' targets and the boxes' restores make, and
// puts them in their visiting order. Their trees are described once the
// section is read.
func (g *Game) decodeTransfers(d *decoder) {
	n := d.Count(8)
	if bound := registry.MaxPolicies*registry.MaxPolicyTargets + g.fleet.Count(); n > bound {
		d.Fail("durability: %d transfers, more than %d", n, bound)
		return
	}
	for range n {
		x := g.decodeTransfer(d)
		if d.Err() != nil {
			return
		}
		g.dur.transfers = append(g.dur.transfers, x)
	}
	slices.SortFunc(g.dur.transfers, visitOrder)
}

// decodeTransfer reads one transfer, refusing a sequence number not below
// the counter or used twice, a policy, box or target the section or the
// scenario does not hold, and a figure negative or not finite.
func (g *Game) decodeTransfer(d *decoder) transfer {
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
	i, ok := g.fleet.Index(from)
	if x.phase == transferRestoring || x.phase == transferReplaying {
		g.checkRestoreTransfer(d, x, leg, i, ok)
		x.leg, x.from = 0, i
		return x
	}
	g.checkPolicyTransfer(d, x, leg, from, ok)
	x.leg, x.from = int(leg), i
	return x
}

// checkPolicyTransfer refuses a run's transfer whose policy, leg, box or
// phase the section does not hold, or with a figure negative or not finite.
func (g *Game) checkPolicyTransfer(d *decoder, x transfer, leg int64, from string, fromOK bool) {
	k := g.dur.policies.index(x.policy)
	switch {
	case x.seq < 0 || x.seq >= g.dur.book.next ||
		slices.ContainsFunc(g.dur.transfers, func(o transfer) bool { return o.seq == x.seq }):
		d.Fail("durability: transfer %d out of sequence or twice", x.seq)
	case k < 0:
		d.Fail("durability: transfer %d of policy %q, which the section does not hold", x.seq, x.policy)
	case leg < 0 || leg >= int64(len(g.dur.policies[k].Set().Where)) || g.dur.policies[k].Set().Where[leg] != x.to:
		d.Fail("durability: transfer %d to %q, not its policy's target %d", x.seq, x.to, leg+1)
	case !fromOK:
		d.Fail("durability: transfer %d from %q, which the scenario does not hold", x.seq, from)
	case (x.phase == transferShipping) != (g.dur.policies[k].Set().Kind == registry.PolicyContinuous):
		d.Fail("durability: transfer %d's phase does not fit policy %q's kind", x.seq, x.policy)
	case x.failReason != "" && !slices.Contains([]string{reasonTargetFull, reasonUnreachable, reasonSourceDown, reasonLineDown}, x.failReason):
		d.Fail("durability: transfer %d failed for %q, no reason a run fails for", x.seq, x.failReason)
	case slices.ContainsFunc([]float64{x.kb, x.reserved, x.egressKB, x.gb}, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }):
		d.Fail("durability: transfer %d has a figure negative or not finite", x.seq)
	}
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
