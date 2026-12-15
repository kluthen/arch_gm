package sim

import (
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
			e.int(g.tick)
			e.int(int64(len(g.monitoring.rules)))
		},
		decode: func(g *Game, d *decoder) {
			if tick, rules := d.int(), d.int(); d.err == nil && (tick != g.tick || rules != int64(len(g.monitoring.rules))) {
				d.fail("tick: %d and %d rules, not %d and %d", tick, rules, g.tick, len(g.monitoring.rules))
			}
		},
	})
}

// HardwareNext is the hardware's next instant, the tick of the earliest
// pending completion, −1 for none.
func (g *Game) HardwareNext() int64 { return g.hardware.hwNext }

// ForceRebuildHit makes the rebuild in progress on box i hit an unreadable
// sector at its end, whatever its draw was.
func (g *Game) ForceRebuildHit(i int) { g.hardware.work(i).hit = true }
