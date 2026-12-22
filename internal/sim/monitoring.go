package sim

// TakeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
// @spec-link [[module_simulation]]
func (g *Game) TakeAlertChanges() []AlertChange { return g.monitoring.TakeChanges() }
