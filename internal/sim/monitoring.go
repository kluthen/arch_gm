// @spec-link [[module_simulation]]
package sim

// TakeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (g *Game) TakeAlertChanges() []AlertChange { return g.monitoring.TakeChanges() }
