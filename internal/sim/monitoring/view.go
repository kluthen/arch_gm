package monitoring

// @spec-link [[specification_sim_package_views]]
// @spec-link [[specification_sim_monitoring_source]]

// View is the monitoring's read-only view: it holds no state and changes
// none.
type View struct{ m *Monitoring }

// ViewOf gives the monitoring's view.
func ViewOf(m *Monitoring) View { return View{m} }

// InPlayerView reports whether observable i is in the player view now: it has
// a grant, and is not a business observable of a segment not active.
func (v View) InPlayerView(i int) bool { return v.m.InPlayerView(i) }

// Observables lists the game's observables in their fixed order: a player
// observable has a grant, an omniscient-only one none.
func (v View) Observables() []ObservableInfo { return v.m.Infos() }

// Lookup is the index in Observables of the observable named name.
func (v View) Lookup(name string) (int, bool) { return v.m.Lookup(name) }

// Alerts lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (v View) Alerts() []AlertStatus { return v.m.Statuses() }
