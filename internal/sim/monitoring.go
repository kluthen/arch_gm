// @spec-link [[module_simulation]]
package sim

// Value is observable i's value now, between two ticks, as the player view
// holds it: a box's sensor readings no data for a minute that ended while
// the player could not reach the box, a hardware sensor's no data while
// the player cannot reach its site.
func (g *Game) Value(i int) Value { return g.monitoring.Value(i, g.tick, true) }

// OmniscientValue is observable i's value now, between two ticks, as the
// omniscient view holds it: the readings whatever the player's reach.
func (g *Game) OmniscientValue(i int) Value { return g.monitoring.Value(i, g.tick, false) }

// value is observable i's value once ticks 0 … at−1 have run.
func (g *Game) value(i int, at int64) Value { return g.monitoring.Value(i, at, false) }

// TakeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (g *Game) TakeAlertChanges() []AlertChange { return g.monitoring.TakeChanges() }
