package flow

// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/detmath"
)

// Minute holds the flow's integrals over the current minute (MS §6.2, §7.4):
// what runs once a minute reads these sums, never a single tick's values.
// The simulation reads them after the flow of the tick that ends a minute,
// then calls Reset.
type Minute struct {
	E    float64 // Σ λ_1, the offered requests
	XE   float64 // Σ λ_1 · X; the minute's Apdex is XE / E
	ErrE float64 // Σ λ_1 · err; the minute's error rate is ErrE / E
	Asum float64 // Σ A(t)
	// Boxes holds, per step index of the path, the box's sums over the
	// ticks it was up.
	Boxes []BoxMinute
}

// BoxMinute is one box's sums over the ticks of the minute it was up, for
// the basic host metrics sensor.
type BoxMinute struct {
	Up          int64   // the ticks it was up
	BusySum     float64 // Σ busy_b
	MemShareSum float64 // Σ mem_b / RAM_b
}

// Add adds one tick's output to the minute. A tick without exposure adds
// nothing to E, XE and ErrE, and its activity to Asum. A NaN or an
// infinity in a sum is an error naming the tick (MS §6.5, rule 5).
func (m *Minute) Add(out *Output) error {
	if out.Exposure {
		m.E += out.Arrivals
		m.XE += out.Arrivals * out.Apdex
		m.ErrE += out.Arrivals * out.ErrorRate
	}
	m.Asum += out.Activity
	for len(m.Boxes) < len(out.Boxes) {
		m.Boxes = append(m.Boxes, BoxMinute{})
	}
	for i := range out.Boxes {
		o := &out.Boxes[i]
		if !o.Serves {
			continue
		}
		bm := &m.Boxes[i]
		bm.Up++
		bm.BusySum += o.Busy
		bm.MemShareSum += o.Mem / o.RAM
	}
	return m.check(out.Tick)
}

// Reset empties the minute, keeping its per-box storage.
func (m *Minute) Reset() {
	m.E, m.XE, m.ErrE, m.Asum = 0, 0, 0, 0
	for i := range m.Boxes {
		m.Boxes[i] = BoxMinute{}
	}
}

func (m *Minute) check(tick int64) error {
	for _, q := range [...]struct {
		name string
		v    float64
	}{
		{"minute E", m.E},
		{"minute XE", m.XE},
		{"minute ErrE", m.ErrE},
		{"minute Asum", m.Asum},
	} {
		if err := detmath.CheckFinite(tick, Layer, q.name, q.v); err != nil {
			return err
		}
	}
	for i := range m.Boxes {
		bm := &m.Boxes[i]
		if !finite(bm.BusySum) {
			return detmath.CheckFinite(tick, Layer, fmt.Sprintf("step %d minute busy sum", i+1), bm.BusySum)
		}
		if !finite(bm.MemShareSum) {
			return detmath.CheckFinite(tick, Layer, fmt.Sprintf("step %d minute memory share sum", i+1), bm.MemShareSum)
		}
	}
	return nil
}
