package site

// @spec-link [[specification_sim_site_view]]

// View is the site's one read type (spec D612): it holds no state of its own,
// only what its reads need. What lies above or beside the site reads the
// hardware through it; later cuts extend it and never add a second. It gives
// no pointer to an inner type (spec D613): a view's caller reaches no command.
type View struct {
	known *Known
}

// View gives the hardware's view.
func (h *Hardware) View() View {
	return View{known: h.known}
}

// Observable is the hardware sensors' observable at, in registry order,
// by value.
func (v View) Observable(at int) HwObservable { return v.known.Observable(at) }
