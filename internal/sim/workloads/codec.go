package workloads

// The workloads' saved parts, free functions of the package: the state
// section's values and the saved outputs (MS v0.5.2 §11.2). The section
// itself, its presence and its place in the list, are the coordinator's.
//

import (
	"math"

	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// EncodeOutputs writes the last minute's workload and third-party sums for
// EncodeOutputs: nothing in a scenario without either.
func EncodeOutputs(w *Workloads, e *codec.Encoder) {
	for i := range w.ws {
		e.Float(w.ws[i].lastArr)
		e.Float(w.ws[i].lastSucc)
	}
	for i := range w.tps {
		e.Float(w.tps[i].last)
	}
}

// DecodeOutputs reads what EncodeOutputs writes.
func DecodeOutputs(w *Workloads, d *codec.Decoder) {
	for i := range w.ws {
		w.ws[i].lastArr = d.Float()
		w.ws[i].lastSucc = d.Float()
	}
	for i := range w.tps {
		w.tps[i].last = d.Float()
	}
}

// EncodeState writes, per workload in scenario order, its current minute's
// arrivals and successful arrivals, then per third party its current
// minute's lost events. The scenario fixes the counts, so nothing is
// prefixed.
// @spec-link [[specification_state_workloads_section]]
func EncodeState(w *Workloads, e *codec.Encoder) {
	for i := range w.ws {
		e.Float(w.ws[i].arr)
		e.Float(w.ws[i].succ)
	}
	for i := range w.tps {
		e.Float(w.tps[i].lost)
	}
}

// DecodeState reads what EncodeState writes, refusing a sum negative or not
// finite.
// @spec-link [[specification_state_workloads_section]]
func DecodeState(w *Workloads, d *codec.Decoder) {
	read := func(what string) float64 {
		v := d.Float()
		if d.Err() == nil && (!(v >= 0) || math.IsInf(v, 1)) {
			d.Fail("%s %v: must be finite and non-negative", what, v)
		}
		return v
	}
	for i := range w.ws {
		wl := &w.ws[i]
		wl.arr = read("workload " + wl.id + "'s minute arrivals")
		wl.succ = read("workload " + wl.id + "'s minute successful arrivals")
	}
	for i := range w.tps {
		tp := &w.tps[i]
		tp.lost = read("third party " + tp.id + "'s minute lost events")
	}
}
