package market

// @spec-link [[specification_segment_minute_pipeline]]

import (
	"math"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// segmentsSave is the segments' save: their sections' encoders and decoders,
// the outputs' last minutes, and the checks of what is read.
// @spec-link [[specification_sim_market_front]]
type segmentsSave struct{ ss *segments }

// save is the segments' save.
func (ss *segments) save() segmentsSave { return segmentsSave{ss} }

// encode writes section 4: each segment's figures, in scenario order.
func (sv segmentsSave) encode(e *encoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		e.Int(s.Customers)
		e.Float(s.Satisfaction)
		e.Float(s.BaseChurnAcc)
		e.Float(s.DissatisfactionChurnAcc)
		e.Float(s.AcquisitionAcc)
		e.Float(s.NotWon)
		e.Int(s.Won)
		e.Int(s.LostUnhappy)
		e.Int(s.LostOther)
		e.Float(s.badMinutes)
	}
}

// decode reads section 4.
func (sv segmentsSave) decode(d *decoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		s.Customers = d.Int()
		s.Satisfaction = d.Float()
		s.BaseChurnAcc = d.Float()
		s.DissatisfactionChurnAcc = d.Float()
		s.AcquisitionAcc = d.Float()
		s.NotWon = d.Float()
		s.Won = d.Int()
		s.LostUnhappy = d.Int()
		s.LostOther = d.Int()
		s.badMinutes = d.Float()
	}
}

// encodeMinute writes the segments' part of section 5: per segment in
// scenario order, each of its journeys' E, XE and ErrE in file order, then
// its Asum.
func (sv segmentsSave) encodeMinute(e *encoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		for k := range s.journeys {
			j := &s.journeys[k]
			e.Float(j.e)
			e.Float(j.xe)
			e.Float(j.errE)
		}
		e.Float(s.asum)
	}
}

// decodeMinute reads the segments' part of section 5.
func (sv segmentsSave) decodeMinute(d *decoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		for k := range s.journeys {
			j := &s.journeys[k]
			j.e = d.Float()
			j.xe = d.Float()
			j.errE = d.Float()
		}
		s.asum = d.Float()
	}
}

// encodeLast writes the segments' last minutes, which the outputs hold:
// each journey's, then, for each journey that requires another, its
// blocked requests.
func (sv segmentsSave) encodeLast(e *encoder) {
	for i := range sv.ss.list {
		for k := range sv.ss.list[i].journeys {
			m := &sv.ss.list[i].journeys[k].last
			e.Bool(m.Traffic)
			e.Float(m.Apdex)
			e.Float(m.ErrorRate)
		}
	}
	// v0.5's: each journey that requires another, its last minute's
	// blocked requests; nothing in a scenario without one.
	for i := range sv.ss.list {
		for k := range sv.ss.list[i].journeys {
			if j := &sv.ss.list[i].journeys[k]; j.requires >= 0 {
				e.Float(j.last.Blocked)
			}
		}
	}
}

// decodeLast reads what encodeLast writes.
func (sv segmentsSave) decodeLast(d *decoder) {
	for i := range sv.ss.list {
		for k := range sv.ss.list[i].journeys {
			m := &sv.ss.list[i].journeys[k].last
			m.Traffic = d.Bool()
			m.Apdex = d.Float()
			m.ErrorRate = d.Float()
		}
	}
	for i := range sv.ss.list {
		for k := range sv.ss.list[i].journeys {
			if j := &sv.ss.list[i].journeys[k]; j.requires >= 0 {
				j.last.Blocked = d.Float()
			}
		}
	}
}

// recall gives back each segment's remembered satisfaction, the
// satisfaction model's, from the state just read.
func (sv segmentsSave) recall() {
	for i := range sv.ss.list {
		sv.ss.list[i].Recall()
	}
}

// encodeActive writes the active flags, one per segment in scenario order.
func (sv segmentsSave) encodeActive(e *encoder) {
	for i := range sv.ss.list {
		e.Bool(sv.ss.list[i].active)
	}
}

// decodeActive reads the active flags, each segment telling tr whether its
// trees are on.
// @spec-link [[rule_inactive_segment]]
func (sv segmentsSave) decodeActive(d *decoder, tr *traffic.Traffic) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		s.active = d.Bool()
		if d.Err() != nil {
			return
		}
		s.treesOn(tr)
	}
}

// encodeMemories writes every segment's peak_end memories: its worst
// episode, its grievances and whether an incident is in progress.
func (sv segmentsSave) encodeMemories(e *encoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		e.Float(s.Worst)
		e.Float(s.Grievances)
		e.Bool(s.Incident)
	}
}

// decodeMemories reads what encodeMemories writes.
func (sv segmentsSave) decodeMemories(d *decoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		s.Worst = d.Float()
		s.Grievances = d.Float()
		s.Incident = d.Bool()
		if d.Err() != nil {
			return
		}
		if !(s.Worst >= 0 && s.Worst <= 1) || !(s.Grievances >= 0 && !math.IsInf(s.Grievances, 1)) {
			d.Fail("segment %s: worst episode %v or grievances %v out of range", s.ID, s.Worst, s.Grievances)
			return
		}
	}
}

// buildReputation starts the company's reputation from the block
// customers.reputation, its defaults when the scenario has none.
// @spec-link [[rule_reputation]]
func (ss *segments) buildReputation() *customers.Reputation {
	b := ss.sc.Customers.Reputation
	if b == nil {
		b = scenario.ReputationDefaults()
	}
	ss.reputation = customers.NewReputation(customers.ReputationParams{
		Initial:          b["initial"].Decimal,
		SpikeDamage:      b["spike_damage"].Decimal,
		RecoveryHalfLife: b["recovery_half_life"].Duration,
	})
	return ss.reputation
}

// reputationLevel is the company's reputation.
func (ss *segments) reputationLevel() float64 { return ss.reputation.Level }

// encodeReputation writes the company's reputation.
func (sv segmentsSave) encodeReputation(e *encoder) { e.Float(sv.ss.reputation.Level) }

// decodeReputation reads what encodeReputation writes.
func (sv segmentsSave) decodeReputation(d *decoder) {
	r := d.Float()
	if d.Err() == nil && !(r >= 0 && r <= 1) {
		d.Fail("reputation %v is outside 0 to 1", r)
		return
	}
	sv.ss.reputation.Level = r
}

// encodeAnniversary writes the anniversary segments' pending sign-ups and
// their billing-day groups, in scenario order.
func (sv segmentsSave) encodeAnniversary(e *encoder) {
	for i := range sv.ss.list {
		if gr := sv.ss.list[i].groups; gr != nil {
			e.Int(gr.Pending)
			for _, c := range gr.Days {
				e.Int(c)
			}
		}
	}
}

// decodeAnniversary reads what encodeAnniversary writes.
func (sv segmentsSave) decodeAnniversary(d *decoder) {
	for i := range sv.ss.list {
		s := &sv.ss.list[i]
		if s.groups == nil {
			continue
		}
		s.groups.Pending = d.Int()
		for k := range s.groups.Days {
			s.groups.Days[k] = d.Int()
		}
		if d.Err() != nil {
			return
		}
		negative := s.groups.Pending < 0
		for _, c := range s.groups.Days {
			negative = negative || c < 0
		}
		if negative || s.groups.Customers() != s.Customers {
			d.Fail("segment %s: billing-day groups holding %d customers, not its %d", s.ID, s.groups.Customers(), s.Customers)
		}
	}
}

// encodeBlocked writes the current minute's blocked requests of each
// journey that requires another, per segment then file order.
// @spec-link [[specification_state_gates_section]]
func (sv segmentsSave) encodeBlocked(e *encoder) {
	for i := range sv.ss.list {
		for _, j := range sv.ss.list[i].journeys {
			if j.requires >= 0 {
				e.Float(j.blocked)
			}
		}
	}
}

// decodeBlocked reads what encodeBlocked writes, refusing a count negative
// or not finite.
// @spec-link [[specification_state_gates_section]]
func (sv segmentsSave) decodeBlocked(d *decoder) {
	for i := range sv.ss.list {
		js := sv.ss.list[i].journeys
		for k := range js {
			if js[k].requires < 0 {
				continue
			}
			v := d.Float()
			if d.Err() == nil && !(v >= 0 && !math.IsInf(v, 1)) {
				d.Fail("gates: a journey's blocked requests %v out of range", v)
			}
			if d.Err() != nil {
				return
			}
			js[k].blocked = v
		}
	}
}
