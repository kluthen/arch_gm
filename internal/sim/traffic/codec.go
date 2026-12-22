package traffic

// traffic's saved parts (MS v0.5.2 §7.2, §11.2), free functions: the gates'
// successes and the back edges' values of a group, which the gates and
// back_edges sections write group by group; the type keeps its methods to
// the plan.
//

import (
	"math"

	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// EncodeSuccesses writes, for each gate tree of group g in its order, its
// success of the previous tick.
// @spec-link [[specification_state_gates_section]]
func EncodeSuccesses(t *Traffic, e *codec.Encoder, g Group) {
	for _, h := range t.groups[g] {
		if ts := &t.trees[h]; ts.gate {
			e.Float(ts.success)
		}
	}
}

// DecodeSuccesses reads what EncodeSuccesses writes, refusing a success out
// of [0, 1], what naming it; false when the save is refused.
// @spec-link [[specification_state_gates_section]]
func DecodeSuccesses(t *Traffic, d *codec.Decoder, g Group, what string) bool {
	for _, h := range t.groups[g] {
		ts := &t.trees[h]
		if !ts.gate {
			continue
		}
		v := d.Float()
		if d.Err() == nil && !unit01(v) {
			d.Fail("gates: %s %v out of range", what, v)
		}
		if d.Err() != nil {
			return false
		}
		ts.success = v
	}
	return true
}

// EncodeBacks writes, for each tree of group g in its order, each of its
// back-edge steps' value in step order.
// @spec-link [[specification_state_back_edges_section]]
func EncodeBacks(t *Traffic, e *codec.Encoder, g Group) {
	for _, h := range t.groups[g] {
		ts := &t.trees[h]
		for n, st := range ts.Path {
			if st.Back {
				e.Float(t.vals[ts.back+n])
			}
		}
	}
}

// DecodeBacks reads what EncodeBacks writes, refusing a value negative or
// not finite; false when the save is refused.
// @spec-link [[specification_state_back_edges_section]]
func DecodeBacks(t *Traffic, d *codec.Decoder, g Group) bool {
	for _, h := range t.groups[g] {
		ts := &t.trees[h]
		for n, st := range ts.Path {
			if !st.Back {
				continue
			}
			v := d.Float()
			if d.Err() != nil {
				return false
			}
			if !(v >= 0) || math.IsInf(v, 1) {
				d.Fail("a back edge's previous admitted calls %v: must be finite and non-negative", v)
				return false
			}
			t.vals[ts.back+n] = v
		}
	}
	return true
}
