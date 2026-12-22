package registry

// @spec-link [[specification_sim_package_views]]

import (
	"maps"
	"slices"
)

// Clone is a copy of the block that shares no memory with it.
func (b Block) Clone() Block {
	out := maps.Clone(b)
	for name, v := range out {
		out[name] = v.clone()
	}
	return out
}

// clone is a copy of the value that shares no memory with it.
func (v Value) clone() Value {
	v.Items = slices.Clone(v.Items)
	for i := range v.Items {
		v.Items[i] = v.Items[i].clone()
	}
	v.Blocks = slices.Clone(v.Blocks)
	for i := range v.Blocks {
		v.Blocks[i] = v.Blocks[i].Clone()
	}
	v.Record = v.Record.Clone()
	if v.Objective != nil {
		o := *v.Objective
		o.Params = o.Params.Clone()
		v.Objective = &o
	}
	v.Effects = cloneEffects(v.Effects)
	return v
}

// cloneEffects is a copy of the effects that shares no memory with them.
func cloneEffects(effects []EffectValue) []EffectValue {
	out := slices.Clone(effects)
	for i := range out {
		out[i].Params = out[i].Params.Clone()
	}
	return out
}

// Clone is a copy of the offer's terms that shares no memory with them.
func (o Offer) Clone() Offer {
	o.Effects = cloneEffects(o.Effects)
	return o
}
