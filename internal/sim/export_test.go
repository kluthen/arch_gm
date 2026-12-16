package sim

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
)

// UseTickSection registers, for the test's duration, one optional section
// present when present says so: it holds the tick the game is at and its
// number of alert rules, and refuses any other values. It lets a test
// outside the package play a game with an optional section.
func UseTickSection(t *testing.T, present func(*scenario.Scenario) bool) {
	t.Helper()
	withSections(t, &optionalSection{
		name:    "tick",
		present: present,
		encode: func(g *Game, e *encoder) {
			e.Int(g.tick)
			e.Int(int64(len(g.monitoring.rules)))
		},
		decode: func(g *Game, d *decoder) {
			if tick, rules := d.Int(), d.Int(); d.Err() == nil && (tick != g.tick || rules != int64(len(g.monitoring.rules))) {
				d.Fail("tick: %d and %d rules, not %d and %d", tick, rules, g.tick, len(g.monitoring.rules))
			}
		},
	})
}

// HardwareNext is the hardware's next instant, the tick of the earliest
// pending completion, −1 for none.
func (g *Game) HardwareNext() int64 { return g.hardware.Reads().Next() }

// ForceRebuildHit makes the rebuild in progress on box i hit an unreadable
// sector at its end, whatever its draw was.
func (g *Game) ForceRebuildHit(i int) { g.forceHit(i, true) }

// DurabilityFacts are the private facts of the durability orders the order
// tests compare, as one line: each box's stored size, each data's losses
// with their cover, and the boxes encrypted.
func (g *Game) DurabilityFacts() string {
	var b strings.Builder
	for i := 0; i < g.fleet.Count(); i++ {
		fmt.Fprintf(&b, "%s stored=%.3f enc=%v; ", g.fleet.ID(i), g.disk.StoredOn(i), g.Encrypted(i))
	}
	for k := range g.disk.DataCount() {
		fmt.Fprintf(&b, "%s gb=%.3f losses=%+v; ", g.disk.DataID(k), g.disk.DataGB(k), g.dur.loss[k].losses)
	}
	return b.String()
}

// place is tree h's place in the flow's input and outputs, −1 when it is
// not laid out.
func (g *Game) place(h handle) int { return g.traffic.trees[h].out }

// successOf is tree h's gate's success of the previous tick.
func (g *Game) successOf(h handle) float64 { return g.traffic.trees[h].success }

// backOf is tree h's back-edge values, one per step of its path; nil
// without a back edge.
func (g *Game) backOf(h handle) []float64 {
	ts := &g.traffic.trees[h]
	if ts.back < 0 {
		return nil
	}
	return g.traffic.vals[ts.back : ts.back+len(ts.path)]
}
