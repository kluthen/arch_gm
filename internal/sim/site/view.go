package site

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// View is the site's one read type (spec D612): it holds no state of its own.
// What lies above or beside the site reads the hardware through it; later cuts
// extend it and never add a second. It embeds one read-only value view per
// inner type with reads (spec D630), so that their reads are its own, and it
// gives no pointer to an inner type (spec D613): a view's caller reaches no
// command.
// @spec-link [[specification_sim_site_view]]
// @spec-link [[specification_sim_package_views]]
type View struct {
	shopView
	partsView
	inventoryView
	arraysView
	powerView
	reachView
	workView
	ordersView
	ticketsView
	playerView
	knownView
}

// The value views' embedded names: unexported, an exported one would be an
// exported field.
type (
	shopView      = ShopView
	partsView     = PartsView
	inventoryView = InventoryView
	arraysView    = ArraysView
	powerView     = PowerView
	reachView     = ReachView
	workView      = WorkView
	ordersView    = OrdersView
	ticketsView   = TicketsView
	playerView    = PlayerView
	knownView     = KnownView
)

// View gives the hardware's view; the inner types must have been built.
// @spec-link [[specification_sim_site_view]]
func (h *Hardware) View() View {
	return View{
		ShopView{h.shop}, PartsView{h.parts}, InventoryView{h.inventory}, ArraysView{h.arrays},
		PowerView{h.power}, ReachView{h.reach}, WorkView{h.work}, OrdersView{h.orders},
		TicketsView{h.tickets}, PlayerView{h.player}, KnownView{h.known},
	}
}

// ShopView reads the shop.
type ShopView struct{ s *Shop }

// Shop lists the shop's models, in the scenario's order; nil without
// hardware.
func (v ShopView) Shop() []ShopModel { return v.s.List() }

// Models are the scenario's hardware models, in the block's order, as the shop
// marks them now.
func (v ShopView) Models() []registry.ModelFacts { return v.s.ModelFacts() }

// FailureCurve is the model's failure curve for the scenario's preset, and
// whether its rates are outages a year rather than a percent a year.
// @spec-link [[specification_sim_package_views]]
func (v ShopView) FailureCurve(model string) (hardware.Curve, bool) {
	c, perYear := v.s.FailureCurve(model)
	return slices.Clone(c), perYear
}

// DisclosesFailureCurve tells whether the scenario shows the player each
// model's failure curve for its preset (rule_failure_curve_disclosure).
func (v ShopView) DisclosesFailureCurve() bool { return v.s.DisclosesFailureCurve() }

// PartsView reads the part list.
type PartsView struct{ p *Parts }

// HasHardware tells whether the game has a hardware block.
func (v PartsView) HasHardware() bool { return v.p.on }

// Parts lists the game's parts, in the part list's order; nil without
// hardware.
func (v PartsView) Parts() []PartStatus { return v.p.Status() }

// FixedParts is how many parts the scenario lists.
func (v PartsView) FixedParts() int { return v.p.Fixed() }

// PartID, PartKind and PartAt are part i's id, kind and place's index.
func (v PartsView) PartID(i int) string   { return v.p.ID(i) }
func (v PartsView) PartKind(i int) string { return v.p.Kind(i) }
func (v PartsView) PartAt(i int) int      { return v.p.At(i) }

// PartIndex is the part id's index in the part list.
func (v PartsView) PartIndex(id string) (int, bool) { return v.p.Index(id) }

// PartLabel names part i for the player: "Disk d1 of App server".
func (v PartsView) PartLabel(i int) string { return v.p.Label(i) }

// SiteBox tells whether box i stands on a site, with an array.
func (v PartsView) SiteBox(i int) bool { return v.p.SiteBox(i) }

// InventoryView reads the parts by kind and place.
type InventoryView struct{ v *Inventory }

// PartModel is the id of part i's current model.
func (v InventoryView) PartModel(i int) string { return v.v.Model(i) }

// HasWorkingPeer tells whether part i has another part of its kind, in its
// place, that has not failed.
func (v InventoryView) HasWorkingPeer(i int) bool { return v.v.HasWorkingPeer(i) }

// ArraysView reads the site boxes' disk arrays.
type ArraysView struct{ r *Arrays }

// ArrayLost tells whether box i's array is lost.
func (v ArraysView) ArrayLost(i int) bool { return v.r.ArrayLost(i) }

// PowerView reads the sites' power and where each box stands.
type PowerView struct{ p *Power }

// PartPlace is where part i is installed: its site's index, and its box's
// index, −1 for a part installed on the site itself.
func (v PowerView) PartPlace(i int) (site, box int) { return v.p.PartPlace(i) }

// SitePower is site k's power in words (on, battery or off) and the tick its
// battery runs out, −1 when it is not on battery.
func (v PowerView) SitePower(k int) (string, int64) { return v.p.SitePower(k) }

// SiteOf is the site of a hardware action's target, its index among the
// sites: the site itself, a part's site or its box's, a box's; −1 for a box
// with no site.
func (v PowerView) SiteOf(kind registry.TargetKind, target int) int {
	return v.p.TargetSite(kind, target)
}

// SiteIndex is the index of the site of that id.
func (v PowerView) SiteIndex(id string) (int, bool) { return v.p.SiteIndex(id) }

// ReachView reads the callers' reach flags.
type ReachView struct{ r *Reach }

// HasCallers tells whether the boxes' callers are known.
func (v ReachView) HasCallers() bool { return v.r.HasCallers() }

// CallersReach tells whether every one of box i's callers reaches its site.
func (v ReachView) CallersReach(i int) bool { return v.r.Reached(i) }

// WorkView reads the player's work on the arrays.
type WorkView struct{ w *Work }

// ArrayState is box i's array state, empty for a box with no site: rebuilding
// while the player's rebuild runs on an array not lost.
func (v WorkView) ArrayState(i int) ArrayState { return v.w.ArrayState(i) }

// OwnAction is the player's own restart or resize in progress on box i, else
// their rebuild, reinstall or the boot after it, and false when there is
// none: never a crash, a recovery or an out-of-memory restart, which are no
// one's.
func (v WorkView) OwnAction(i int) (OwnAction, bool) { return v.w.OwnAction(i) }

// OwnWorkInProgress tells whether the player's own rebuild or reinstall, its
// boot included, is in progress on box i: what rebuild_array's precondition
// reads.
func (v WorkView) OwnWorkInProgress(i int) bool { return v.w.OwnWorkInProgress(i) }

// RebuildHit tells, for site box i with a rebuild in progress, whether the
// unrecoverable-read-error draw made at its start hit; false, false when no
// rebuild is in progress.
func (v WorkView) RebuildHit(i int) (hit, rebuilding bool) { return v.w.RebuildHit(i) }

// OrdersView reads the shelves, the orders and the lines subscribed.
type OrdersView struct{ o *Orders }

// PartFee is the monthly fee part i pays and whether it pays one: a line on a
// site that owns its network pays the price fixed when it was subscribed (its
// scenario model's for a line there at the start); a line on a shared site,
// which the rent covers, and any part bought once pay none.
func (v OrdersView) PartFee(i int) (money.Amount, bool) { return v.o.PartFee(i) }

// Shelf is site k's spares on its shelf, per model, by the model's index
// among the scenario's.
func (v OrdersView) Shelf(k int) []int64 { return v.o.Shelf(k) }

// Deliveries are the orders in transit, in placing order, then the lines
// subscribed and not yet installed, in subscribing order.
func (v OrdersView) Deliveries() []Delivery { return v.o.Deliveries() }

// Holds tells whether site k may hold a part of the model: never network gear
// on a site whose network is the landlord's; a box's housing (an enclosure)
// only on a site with a box it may house that has none (spec D495).
//
// @spec-link [[specification_part_kind_enclosure]]
func (v OrdersView) Holds(k int, model string) bool { return v.o.Holds(k, model) }

// Stock is site k's spares of the model plus its orders in transit.
func (v OrdersView) Stock(k int, model string) int64 { return v.o.Stock(k, model) }

// Free is how many more parts of the part kind fit at a box or a site.
func (v OrdersView) Free(kind registry.TargetKind, target int, partKind string) int {
	return v.o.Free(kind, target, partKind)
}

// TicketsView reads the suppliers and the repair tickets.
type TicketsView struct{ t *Tickets }

// Supplied tells whether part i has a supplier: what open_ticket's
// precondition reads.
func (v TicketsView) Supplied(i int) bool { return v.t.Supplied(i) }

// TicketOpen tells whether a ticket on part i is not closed yet, a known
// incident's included.
func (v TicketsView) TicketOpen(i int) bool { return v.t.TicketOpen(i) }

// Suppliers lists the suppliers in their derived order; nil without hardware.
func (v TicketsView) Suppliers() []Supplier { return v.t.Suppliers() }

// Tickets lists every ticket of the game, in opening order; nil without
// hardware.
func (v TicketsView) Tickets() []Ticket { return v.t.List() }

// PlayerView reads the player's place and trip.
type PlayerView struct{ p *Player }

// Attended tells whether someone is on site k: the player, or its remote
// hands.
func (v PlayerView) Attended(k int) bool { return v.p.Attended(k) }

// Location is the player's place and trip as the game is at.
func (v PlayerView) Location() Location { return v.p.Location() }

// PlayerAt is the site the player is on, −1 when elsewhere or travelling.
func (v PlayerView) PlayerAt() int { return v.p.At() }

// TripUnderWay is the player's trip in progress: its destination and arrival.
func (v PlayerView) TripUnderWay() (dest int, arrive int64, ok bool) { return v.p.Trip() }

// TravelTicks is site k's travel time in ticks.
func (v PlayerView) TravelTicks(k int) int64 { return v.p.TravelTicks(k) }

// LastArrival is the tick of the player's last arrival on a site, −1 for
// none: what the wait's reason arrived reads.
func (v PlayerView) LastArrival() int64 { return v.p.LastArrival() }

// ArrivedSince reports whether the player reached a site at or after tick
// since.
func (v PlayerView) ArrivedSince(since int64) bool {
	a := v.p.LastArrival()
	return a >= 0 && a >= since
}

// Awaiting tells whether an action on the target waits for the player's
// arrival.
func (v PlayerView) Awaiting(kind registry.TargetKind, target int) bool {
	for _, a := range v.p.Waiting() {
		if a.TargetKind == kind && a.Target == target {
			return true
		}
	}
	return false
}

// KnownView reads what the player knows of the hardware.
type KnownView struct{ k *Known }

// Observable is the hardware sensors' observable at, in registry order, by
// value.
func (v KnownView) Observable(at int) HwObservable { return v.k.Observable(at) }

// ObservableCount is the number of the hardware sensors' observables.
func (v KnownView) ObservableCount() int { return v.k.ObservableCount() }

// KnownSite tells whether the state of site k's hardware is known to the
// player: the site attended, or covered by the hardware sensor and reached by
// the player.
func (v KnownView) KnownSite(k int) bool { return v.k.KnownSite(k) }

// ShownAction is the box action the player view shows on box i: the player's
// own (OwnAction); else, on a site box, the boot after the player's swap
// wherever the site, and any other boot where the site is known.
func (v KnownView) ShownAction(i int) (OwnAction, bool) { return v.k.ShownAction(i) }

// HardwareRev is the frame's hardware_rev, and false in a game without a
// hardware block.
func (v KnownView) HardwareRev() (int64, bool) { return v.k.Rev() }
