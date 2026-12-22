package site

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// encode writes the parts' part of the hardware section: per part of the
// scenario, in list order, its model's index, its generation, its install
// instant, whether it failed and its pending failure tick; the parts
// installed during play, length-prefixed, each with its id, place and where,
// then the same, then its fee; then per site box, in scenario order, whether
// its array is lost and per disk whether it is in sync.
// @spec-link [[specification_hardware_state_section]]
// @spec-link [[specification_sim_site_front]]
func (p *Parts) encode(e *codec.Encoder) {
	encodePart := func(pt *hwPart) {
		e.Int(int64(pt.model))
		e.Int(pt.gen)
		e.Int(pt.installed)
		e.Bool(pt.failed)
		e.Int(pt.pending)
	}
	for i := range p.fixed {
		encodePart(&p.list[i])
	}
	e.Int(int64(len(p.list) - p.fixed))
	for i := p.fixed; i < len(p.list); i++ {
		pt := &p.list[i]
		e.String(pt.id)
		e.Byte(uint8(pt.place))
		e.Int(int64(pt.at))
		encodePart(pt)
		e.Int(int64(pt.fee))
	}
}

// decode reads the parts' part of the section at tick now, refusing a value
// out of its range. It reports false when decoding stopped before the
// installed parts' end, the rest of the section left unread.
// @spec-link [[specification_hardware_state_section]]
// @spec-link [[specification_sim_site_front]]
func (p *Parts) decode(d *codec.Decoder, now int64) bool {
	for i := range p.fixed {
		p.decodePart(d, &p.list[i], d.Int(), now)
	}
	return p.decodeInstalledParts(d, now)
}

// decodePart reads a part's fields after its model's index, m.
// @spec-link [[specification_hardware_state_section]]
func (p *Parts) decodePart(d *codec.Decoder, pt *hwPart, m, now int64) {
	pt.model = int(m)
	pt.gen = d.Int()
	pt.installed = d.Int()
	pt.failed = d.Bool()
	pt.pending = d.Int()
	switch {
	case d.Err() != nil:
	case pt.model < 0 || pt.model >= p.shop.count() || p.shop.model(pt.model).Kind != pt.kind:
		d.Fail("part %s: model %d", pt.id, pt.model)
	case pt.gen < 0 || pt.installed > now:
		d.Fail("part %s: generation %d installed at %d", pt.id, pt.gen, pt.installed)
	case pt.pending != -1 && (pt.failed || pt.pending < now || pt.pending >= p.clock.EndTick()):
		d.Fail("part %s: failure pending at %d", pt.id, pt.pending)
	}
}

// decodeInstalledParts reads the parts installed since the game began,
// each placed as it is read. It reports false when decoding stopped before
// the list's end, the rest of the section left unread.
func (p *Parts) decodeInstalledParts(d *codec.Decoder, now int64) bool {
	n := d.Count(1)
	for range n {
		if d.Err() != nil {
			return false
		}
		pt := hwPart{id: d.String(), place: registry.PartPlace(d.Byte()), at: int(d.Int())}
		if _, taken := p.byID[pt.id]; d.Err() == nil && (pt.id == "" || taken) {
			d.Fail("installed part %q", pt.id)
			return false
		}
		if !decodeInstalledPart(p, d, &pt, now) {
			return false
		}
		i := len(p.list)
		p.list = append(p.list, pt)
		p.byID[pt.id] = i
		if err := p.placePart(i, p.boxes.Count(), len(p.block.Sites)); err != nil && d.Err() == nil {
			d.Fail("%v", err)
		}
	}
	return true
}

// decodeInstalledPart reads an installed part's model, which gives its
// kind, its state and its fee, only a line's above zero. It reports false
// when the model is out of range or decoding failed before it.
func decodeInstalledPart(p *Parts, d *codec.Decoder, pt *hwPart, now int64) bool {
	m := d.Int()
	if d.Err() == nil && (m < 0 || m >= int64(p.shop.count())) {
		d.Fail("part %s: model %d", pt.id, m)
	}
	if d.Err() != nil {
		return false
	}
	pt.kind = p.shop.model(int(m)).Kind
	p.decodePart(d, pt, m, now)
	pt.fee = money.Amount(d.Int())
	if d.Err() == nil && (pt.fee < 0 || (pt.fee > 0 && pt.kind != KindLine)) {
		d.Fail("part %s: a fee of %d", pt.id, pt.fee)
	}
	return true
}
