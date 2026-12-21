package site

// @spec-link [[specification_sim_site_view]]

// View is the site's one read type (spec D612): it holds no state of its own,
// only the inner types it gives, each with its own reads. What lies above or
// beside the site reads the hardware through it; later cuts extend it and
// never add a second.
type View struct {
	shop    *Shop
	parts   *Parts
	power   *Power
	reach   *Reach
	work    *Work
	orders  *Orders
	tickets *Tickets
	player  *Player
	known   *Known
}

// View gives the hardware's view.
func (h *Hardware) View() View {
	return View{shop: h.shop, parts: h.parts, power: h.power, reach: h.reach, work: h.work, orders: h.orders,
		tickets: h.tickets, player: h.player, known: h.known}
}

// Shop, Parts, Power, Reach, Work, Orders, Tickets, Player and Known give
// the inner types whose reads the view exposes.
func (v View) Shop() *Shop       { return v.shop }
func (v View) Parts() *Parts     { return v.parts }
func (v View) Power() *Power     { return v.power }
func (v View) Reach() *Reach     { return v.reach }
func (v View) Work() *Work       { return v.work }
func (v View) Orders() *Orders   { return v.orders }
func (v View) Tickets() *Tickets { return v.tickets }
func (v View) Player() *Player   { return v.player }
func (v View) Known() *Known     { return v.known }

// Observable is the hardware sensors' observable at, in registry order,
// by value.
func (v View) Observable(at int) HwObservable { return v.known.Observable(at) }
