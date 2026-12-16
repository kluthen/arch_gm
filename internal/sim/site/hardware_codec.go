package site

// @spec-link [[specification_hardware_state_section]]
// @spec-link [[specification_sim_site_api]]

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// Encode writes the hardware section: per part of the scenario, in
// list order, its model's index, its generation, its install instant,
// whether it failed and its pending failure tick; the parts installed
// during play, length-prefixed, each with its id, place and where, then
// the same, then its fee; then per site box, in scenario order, whether
// its array is lost and per disk whether it is in sync; then the sites'
// power state (encodePower); then the shop's models; then the player's
// location and trip (encodeLocation); then the shelves, the orders in
// transit and the lines subscribed (encodeOrders); then per site box its
// rebuild count and its work in progress (encodeWork); then the tickets
// (encodeTickets); then hardware_rev, last (known.go).
func (s *Hardware) Encode(e *codec.Encoder) {
	hw := s.hw
	encodePart := func(p *hwPart) {
		e.Int(int64(p.model))
		e.Int(p.gen)
		e.Int(p.installed)
		e.Bool(p.failed)
		e.Int(p.pending)
	}
	for i := range hw.fixed {
		encodePart(&hw.parts[i])
	}
	e.Int(int64(len(hw.parts) - hw.fixed))
	for i := hw.fixed; i < len(hw.parts); i++ {
		p := &hw.parts[i]
		e.String(p.id)
		e.Byte(uint8(p.place))
		e.Int(int64(p.at))
		encodePart(p)
		e.Int(int64(p.fee))
	}
	for k := range hw.arrays {
		a := &hw.arrays[k]
		e.Bool(a.lost)
		for _, in := range a.inSync {
			e.Bool(in)
		}
	}
	s.encodePower(e)
	hw.encodeShop(e)
	s.encodeLocation(e)
	s.encodeOrders(e)
	s.encodeWork(e)
	s.encodeTickets(e)
	e.Int(hw.known.rev)
}

// Decode reads the hardware section at tick now, refusing a value out of
// its range. It reports false when decoding stopped before the installed
// parts' end, the rest of the section left unread.
func (s *Hardware) Decode(d *codec.Decoder, now int64) bool {
	hw := s.hw
	for i := range hw.fixed {
		s.decodePart(d, &hw.parts[i], d.Int(), now)
	}
	if !s.decodeInstalledParts(d, now) {
		return false
	}
	s.decodeArrays(d)
	s.decodePower(d, now)
	hw.decodeShop(d)
	s.decodeLocation(d, now)
	s.decodeOrders(d, now)
	s.decodeWork(d, now)
	s.decodeTickets(d, now)
	hw.known.rev = d.Int()
	if d.Err() == nil && hw.known.rev < 0 {
		d.Fail("hardware_rev %d", hw.known.rev)
	}
	return true
}

// decodePart reads a part's fields after its model's index, m.
func (s *Hardware) decodePart(d *codec.Decoder, p *hwPart, m, now int64) {
	hw := s.hw
	p.model = int(m)
	p.gen = d.Int()
	p.installed = d.Int()
	p.failed = d.Bool()
	p.pending = d.Int()
	switch {
	case d.Err() != nil:
	case p.model < 0 || p.model >= len(hw.models) || hw.models[p.model].Kind != p.kind:
		d.Fail("part %s: model %d", p.id, p.model)
	case p.gen < 0 || p.installed > now:
		d.Fail("part %s: generation %d installed at %d", p.id, p.gen, p.installed)
	case p.pending != -1 && (p.failed || p.pending < now || p.pending >= s.clock.EndTick()):
		d.Fail("part %s: failure pending at %d", p.id, p.pending)
	}
}

// decodeInstalledParts reads the parts installed since the game began,
// each placed as it is read. It reports false when decoding stopped
// before the list's end, the rest of the section left unread.
func (s *Hardware) decodeInstalledParts(d *codec.Decoder, now int64) bool {
	hw := s.hw
	n := d.Count(1)
	for range n {
		if d.Err() != nil {
			return false
		}
		p := hwPart{id: d.String(), place: registry.PartPlace(d.Byte()), at: int(d.Int())}
		if _, taken := hw.partByID[p.id]; d.Err() == nil && (p.id == "" || taken) {
			d.Fail("installed part %q", p.id)
			return false
		}
		if !s.decodeInstalledPart(d, &p, now) {
			return false
		}
		i := len(hw.parts)
		hw.parts = append(hw.parts, p)
		hw.partByID[p.id] = i
		if err := hw.placePart(i, s.boxes.Count(), len(s.block.Sites)); err != nil && d.Err() == nil {
			d.Fail("%v", err)
		}
	}
	return true
}

// decodeInstalledPart reads an installed part's model, which gives its
// kind, its state and its fee, only a line's above zero. It reports false
// when the model is out of range or decoding failed before it.
func (s *Hardware) decodeInstalledPart(d *codec.Decoder, p *hwPart, now int64) bool {
	hw := s.hw
	m := d.Int()
	if d.Err() == nil && (m < 0 || m >= int64(len(hw.models))) {
		d.Fail("part %s: model %d", p.id, m)
	}
	if d.Err() != nil {
		return false
	}
	p.kind = hw.models[m].Kind
	s.decodePart(d, p, m, now)
	p.fee = money.Amount(d.Int())
	if d.Err() == nil && (p.fee < 0 || (p.fee > 0 && p.kind != KindLine)) {
		d.Fail("part %s: a fee of %d", p.id, p.fee)
	}
	return true
}

// decodeArrays reads each array's lost flag and its disks' sync flags,
// refusing an array beyond its tolerance that is not lost.
func (s *Hardware) decodeArrays(d *codec.Decoder) {
	hw := s.hw
	for k := range hw.arrays {
		a := &hw.arrays[k]
		a.lost = d.Bool()
		for j := range a.inSync {
			a.inSync[j] = d.Bool()
		}
		if d.Err() == nil && !a.lost && a.outOfService(hw) > a.level.Tolerates(len(a.disks)) {
			d.Fail("an array beyond its tolerance and not lost")
		}
	}
}
