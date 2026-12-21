// @spec-link [[module_simulation]]
package sim

// InPlayerView reports whether observable i is in the player view now: it
// has a grant, and is not a business observable of a segment not active.
func (g *Game) InPlayerView(i int) bool { return g.monitoring.InPlayerView(i) }

// Observables lists the game's observables in their fixed order: a
// player observable has a grant, an omniscient-only one none.
func (g *Game) Observables() []ObservableInfo { return g.monitoring.Infos() }

// Lookup is the index in Observables of the observable named name.
func (g *Game) Lookup(name string) (int, bool) { return g.monitoring.Lookup(name) }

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

// Alerts lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (g *Game) Alerts() []AlertStatus { return g.monitoring.Statuses() }

// TakeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (g *Game) TakeAlertChanges() []AlertChange { return g.monitoring.TakeChanges() }
