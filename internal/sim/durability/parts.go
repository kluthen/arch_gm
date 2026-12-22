package durability

// The durability section's parts (MS v0.5.2 §11.2) and the checks a saved
// transfer meets where the decoder holds both its transfers and its source's
// records.
//

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// durabilityPart is one part of the durability section: written and read by
// the type that owns what it holds, with no header, so the parts in turn give
// the section's bytes.
type durabilityPart struct {
	encode func(f *Front, e *encoder)
	decode func(f *Front, d *decoder)
}

// durabilityParts are the durability section's parts, in their byte order,
// each named with its owner and its group.
// @spec-link [[specification_sim_durability_save_parts]]
var durabilityParts = [...]durabilityPart{
	{ // policies, group 1
		func(f *Front, e *encoder) { encodePolicies(e, f.records.policies) },
		func(f *Front, d *decoder) { f.records.policies = decodePolicies(d, f.lo.Scenario, f.lo.Set) },
	},
	{ // copies, group 2
		func(f *Front, e *encoder) { encodeCopies(e, f.records.copies) },
		func(f *Front, d *decoder) { f.records.copies = decodeCopies(d, f.lo.Fleet) },
	},
	{ // transfers, group 3: the next sequence number
		func(f *Front, e *encoder) { f.book.encodeNext(e) },
		func(f *Front, d *decoder) { f.book.decodeNext(d) },
	},
	{ // restores, group 10
		func(f *Front, e *encoder) { f.restores.encode(e) },
		func(f *Front, d *decoder) { f.restores.decode(d) },
	},
	{ // transfers, group 4, each checked against its source's records
		func(f *Front, e *encoder) { f.transfers.encode(e) },
		func(f *Front, d *decoder) {
			f.transfers.decode(d, func(x *transfer, leg int64, from string, box int, fromOK bool) {
				f.checkTransferSource(d, x, leg, from, box, fromOK)
			})
		},
	},
	{ // losses, group 5
		func(f *Front, e *encoder) { f.losses.encode(e) },
		func(f *Front, d *decoder) { f.losses.decode(d) },
	},
	{ // shipping, group 6
		func(f *Front, e *encoder) { f.shipping.encode(e) },
		func(f *Front, d *decoder) { f.shipping.decode(d) },
	},
	{ // media, group 7
		func(f *Front, e *encoder) { f.media.encode(e) },
		func(f *Front, d *decoder) { f.media.decode(d) },
	},
	{ // losses, group 8
		func(f *Front, e *encoder) { f.losses.encodeBroken(e) },
		func(f *Front, d *decoder) { f.losses.decodeBroken(d) },
	},
	{ // boxlife: the region's outage
		func(f *Front, e *encoder) { f.lo.Boxlife.EncodeRegion(e) },
		func(f *Front, d *decoder) { f.lo.Boxlife.DecodeRegion(d) },
	},
	{ // transfers, group 9: the month's free egress used
		func(f *Front, e *encoder) { f.book.encodeEgress(e) },
		func(f *Front, d *decoder) { f.book.decodeEgress(d) },
	},
	{ // boxlife: the recovery records
		func(f *Front, e *encoder) { f.lo.Boxlife.EncodeRecovery(e) },
		func(f *Front, d *decoder) { f.lo.Boxlife.DecodeRecovery(d, f.recovery.hasImage) },
	},
}

// EncodeParts writes the durability section, part by part.
// @spec-link [[specification_state_durability_section]]
func (f *Front) EncodeParts(e *encoder) {
	for _, p := range durabilityParts {
		p.encode(f, e)
	}
}

// DecodeParts reads what EncodeParts writes over a durability emptied of the
// built game's (its standing transfers' trees taken out of the flow's plan),
// part by part until one refuses the save; then, once, what derives from the
// parts: the transfers' trees in the flow's plan, in the visiting order, and
// the stored totals.
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
// @spec-link [[rule_saves_resume_with_backups_in_flight]]
func (f *Front) DecodeParts(d *decoder) {
	f.book.removeTrees(f.lo.Traffic)
	f.records = records{loss: make([]dataLoss, f.lo.Disk.DataCount())}
	for _, p := range durabilityParts {
		if p.decode(f, d); d.Err() != nil {
			return
		}
	}
	f.transfers.describe()
	f.holders.ask()
}

// checkTransferSource refuses a saved transfer its source's records do not
// hold, where the decoder holds both (MS v0.5.2 §8): a restore's leg by the
// restores, a run's by its policy.
func (f *Front) checkTransferSource(d *decoder, x *transfer, leg int64, from string, box int, fromOK bool) {
	if x.Phase() == transferRestoring || x.Phase() == transferReplaying {
		checkRestoreTransfer(d, &f.records, &f.restores, f.lo.Fleet, *x, leg, box, fromOK)
		return
	}
	checkPolicyTransfer(d, &f.records, x, leg, from, fromOK)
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
