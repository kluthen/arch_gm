package sim

// The copies' part of the durability section (MS v0.5.2 §8, §11.2): group
// 2, each copy in the order it was made, written and read by the copies
// alone.
//
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]

import (
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// encodeCopies writes the copies, in the order they were made.
func encodeCopies(e *encoder, cs []copyState) {
	e.Int(int64(len(cs)))
	for _, c := range cs {
		e.String(c.policy)
		e.String(c.what)
		e.String(c.target)
		e.Int(c.point)
		e.Float(c.gb)
		e.Int(c.chain)
		e.Int(c.lockEnd)
		e.Int(c.expires)
		e.Bool(c.usable)
		e.Byte(uint8(c.test))
	}
}

// decodeCopies reads what encodeCopies writes, each copy kept on a box of
// fleet's; nil once the save is refused.
func decodeCopies(d *decoder, fleet *boxes.Fleet) []copyState {
	var cs []copyState
	for range d.Count(8) {
		c := decodeCopy(d, fleet)
		if d.Err() != nil {
			return nil
		}
		cs = append(cs, c)
	}
	return cs
}

// decodeCopy reads one copy, refusing a target fleet does not hold and a
// size negative or not finite.
func decodeCopy(d *decoder, fleet *boxes.Fleet) copyState {
	var c copyState
	c.policy = d.String()
	c.what = d.String()
	c.target = d.String()
	c.point = d.Int()
	c.gb = d.Float()
	c.chain = d.Int()
	c.lockEnd = d.Int()
	c.expires = d.Int()
	c.usable = d.Bool()
	c.test = copyTest(d.Enum(uint8(copyTestStates), "copy test"))
	if d.Err() != nil {
		return c
	}
	if !detmath.IsFinite(c.gb) || c.gb < 0 {
		d.Fail("durability: a copy's size %v negative or not finite", c.gb)
	}
	box := c.target
	if _, b, ok := registry.SplitRef(c.target, registry.WhereRemovable); ok {
		box = b
	}
	if _, ok := fleet.Index(box); !ok {
		d.Fail("durability: a copy kept on %q, which the scenario does not hold", c.target)
	}
	return c
}
