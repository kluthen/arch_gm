package monitoring

// @spec-link [[specification_sim_monitoring_source]]

// View is the monitoring's read-only view: it holds no state and changes
// none.
// @spec-link [[specification_sim_package_views]]
type View struct{ m *Monitoring }

// ViewOf gives the monitoring's view.
func ViewOf(m *Monitoring) View { return View{m} }

// Observables lists the game's observables in their fixed order: a player
// observable has a grant, an omniscient-only one none.
func (v View) Observables() []ObservableInfo { return v.m.Infos() }

// Lookup is the index in Observables of the observable named name.
func (v View) Lookup(name string) (int, bool) { return v.m.Lookup(name) }

// Alerts lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (v View) Alerts() []AlertStatus { return v.m.Statuses() }

// SpeedHolds lists the rules whose alerts hold the speed, in the order they
// were set.
// @spec-link [[specification_sim_speed_holds_read]]
func (v View) SpeedHolds() []string { return v.m.speedHolds() }
