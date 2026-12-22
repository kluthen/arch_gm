package market

// The market's save parts (spec D636): the one entry the coordinator lists
// the market's sections through, each part a pair of an encoder and a decoder
// on the type whose state it is, in the save's order (MS §11.2). The
// sections' presence and order stay the coordinator's (market_sections.go);
// the market's parts of the gates and back_edges sections (the running pushes'
// count, the blocked requests) are here too.
//
// @spec-link [[specification_sim_market_front]]

import (
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// SaveParts is the market's save parts, a value hiding the front's pointer.
// @spec-link [[specification_sim_market_api]]
type SaveParts struct{ m *Market }

// Save is the market's save parts.
// @spec-link [[specification_sim_market_api]]
func (m *Market) Save() SaveParts { return SaveParts{m} }

// EncodeSegments writes the segments' state, DecodeSegments reads it.
func (v SaveParts) EncodeSegments(e *encoder) { v.m.segs.save().encode(e) }
func (v SaveParts) DecodeSegments(d *decoder) { v.m.segs.save().decode(d) }

// EncodeMinute writes the segments' minute integrals, DecodeMinute reads
// them.
func (v SaveParts) EncodeMinute(e *encoder) { v.m.segs.save().encodeMinute(e) }
func (v SaveParts) DecodeMinute(d *decoder) { v.m.segs.save().decodeMinute(d) }

// EncodeLast writes the segments' last minute and tick, DecodeLast reads
// them.
func (v SaveParts) EncodeLast(e *encoder) { v.m.segs.save().encodeLast(e) }
func (v SaveParts) DecodeLast(d *decoder) { v.m.segs.save().decodeLast(d) }

// Recall gives back the remembered satisfaction from the state just read.
func (v SaveParts) Recall() { v.m.segs.save().recall() }

// EncodeActive writes the segments' active flags, DecodeActive reads them,
// switching the trees on in tr.
func (v SaveParts) EncodeActive(e *encoder) { v.m.segs.save().encodeActive(e) }
func (v SaveParts) DecodeActive(d *decoder, tr *traffic.Traffic) {
	v.m.segs.save().decodeActive(d, tr)
}

// EncodeMemories writes the segments' peak_end memories, DecodeMemories
// reads them.
func (v SaveParts) EncodeMemories(e *encoder) { v.m.segs.save().encodeMemories(e) }
func (v SaveParts) DecodeMemories(d *decoder) { v.m.segs.save().decodeMemories(d) }

// EncodeReputation writes the company's reputation, DecodeReputation reads
// it.
func (v SaveParts) EncodeReputation(e *encoder) { v.m.segs.save().encodeReputation(e) }
func (v SaveParts) DecodeReputation(d *decoder) { v.m.segs.save().decodeReputation(d) }

// EncodeAnniversary writes the anniversary segments' sign-ups and groups,
// DecodeAnniversary reads them.
func (v SaveParts) EncodeAnniversary(e *encoder) { v.m.segs.save().encodeAnniversary(e) }
func (v SaveParts) DecodeAnniversary(d *decoder) { v.m.segs.save().decodeAnniversary(d) }

// EncodeBlocked writes each gated journey's blocked requests of the minute,
// DecodeBlocked reads them.
func (v SaveParts) EncodeBlocked(e *encoder) { v.m.segs.save().encodeBlocked(e) }
func (v SaveParts) DecodeBlocked(d *decoder) { v.m.segs.save().decodeBlocked(d) }

// EncodeSignals writes the signals' state, DecodeSignals reads it at tick.
func (v SaveParts) EncodeSignals(e *encoder)             { v.m.sig.encode(e) }
func (v SaveParts) DecodeSignals(d *decoder, tick int64) { v.m.sig.decode(d, tick) }

// EncodeAccounts writes the contract accounts, DecodeAccounts reads them at
// tick, added answering for the accounts offers added.
func (v SaveParts) EncodeAccounts(e *encoder) { v.m.acc.save().encode(e) }
func (v SaveParts) DecodeAccounts(d *decoder, tick int64, added AddedAccountOf) {
	v.m.acc.save().decode(d, tick, added)
}

// CheckInvoice refuses an open invoice out of range at tick.
func (v SaveParts) CheckInvoice(inv ledger.Invoice, tick int64) error {
	return v.m.acc.save().checkInvoice(inv, tick)
}

// EncodePushes writes the running pushes, DecodePushes reads them at tick:
// the copies of the pushes there were leave tr's plan, those read are added
// to it in group.
func (v SaveParts) EncodePushes(e *encoder) { v.m.psh.encode(e) }
func (v SaveParts) DecodePushes(d *decoder, tick int64, tr *traffic.Traffic, group traffic.Group) {
	v.m.psh.removeAllTrees(tr)
	v.m.psh.decode(d, tick)
	if d.Err() != nil {
		return
	}
	// The copies' values exist before the gates and back_edges sections
	// read them.
	v.m.psh.addAllTrees(tr, group)
}

// EncodePushLost writes the counted pushes' prospects not won, DecodePushLost
// reads them.
func (v SaveParts) EncodePushLost(e *encoder) { v.m.psh.encodeLost(e) }
func (v SaveParts) DecodePushLost(d *decoder) { v.m.psh.decodeLost(d) }

// EncodePushCount writes the number of running pushes (the gates and
// back_edges sections'), DecodePushCount reads it for the section.
func (v SaveParts) EncodePushCount(e *encoder) { v.m.psh.encodeCount(e) }
func (v SaveParts) DecodePushCount(d *decoder, section string) bool {
	return v.m.psh.decodeCount(d, section)
}

// CheckPushOffers checks the pushes the accepted offers started against the
// offer list, at tick.
func (v SaveParts) CheckPushOffers(d *decoder, tick int64) { v.m.psh.checkOffers(d, tick) }

// EncodeOffers writes the offer list, DecodeOffers reads it at tick.
func (v SaveParts) EncodeOffers(e *encoder)             { v.m.ofr.encode(e) }
func (v SaveParts) DecodeOffers(d *decoder, tick int64) { v.m.ofr.decode(d, tick) }
