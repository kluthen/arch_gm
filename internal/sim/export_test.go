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
			e.Int(int64(g.monitoring.RuleCount()))
		},
		decode: func(g *Game, d *decoder) {
			if tick, rules := d.Int(), d.Int(); d.Err() == nil && (tick != g.tick || rules != int64(g.monitoring.RuleCount())) {
				d.Fail("tick: %d and %d rules, not %d and %d", tick, rules, g.tick, g.monitoring.RuleCount())
			}
		},
	})
}

// HardwareNext is the hardware's next instant, the tick of the earliest
// pending completion, −1 for none.
func (g *Game) HardwareNext() int64 { return g.hardware.Next() }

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
		fmt.Fprintf(&b, "%s gb=%.3f losses=%+v; ", g.disk.DataID(k), g.disk.DataGB(k), g.front.Seam().Losses().Facts(k))
	}
	return b.String()
}

// place is tree h's place in the flow's input and outputs, −1 when it is
// not laid out.
func (g *Game) place(h handle) int { return g.traffic.Place(h) }

// successOf is tree h's gate's success of the previous tick.
func (g *Game) successOf(h handle) float64 { return g.traffic.Success(h) }

// backOf is tree h's back-edge values, one per step of its path; nil
// without a back edge.
func (g *Game) backOf(h handle) []float64 { return g.traffic.BackValues(h) }

// value is observable i's omniscient value once ticks 0 … at−1 have run.
func (g *Game) value(i int, at int64) Value { return g.monitoring.OmniscientRead(i, at) }

// The disks' reads, as the game's (specification_sim_disks).

// usedGB is the disk box i uses: its data, and the copies kept there.
func (g *Game) usedGB(i int) float64 { return g.disk.UsedGB(i) }

// capacityGB is box i's disk space in GB, and whether it is bounded.
func (g *Game) capacityGB(i int) (float64, bool) { return g.disk.CapacityGB(i) }

// ioRates is box i's I/O capacity for the tick.
func (g *Game) ioRates(i int) (iops, mbs float64) { return g.disk.IoRates(i) }
