package site

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The forces below are a test seam (specification_sim_site_api, spec D611):
// each is a plain write of what an inner type keeps private, on that type,
// held by TestNoGameCodeCallsAForce, which fails on any caller outside a
// test file. ForcesOf is the tests' one entry.

// Forces gives the inner types that have forces.
type Forces struct {
	Shop    *Shop
	Parts   *Parts
	Arrays  *Arrays
	Power   *Power
	Tickets *Tickets
	Orders  *Orders
	Player  *Player
	Work    *Work
}

// ForcesOf gives the hardware's forces.
func ForcesOf(h *Hardware) Forces {
	return Forces{Shop: h.Shop(), Parts: h.Parts(), Arrays: h.Arrays(), Power: h.Power(), Tickets: h.Tickets(), Orders: h.Orders(),
		Player: h.Player(), Work: h.Work()}
}

// ForcePartPending sets part i's drawn failure's tick.
func (p *Parts) ForcePartPending(i int, at int64) { p.list[i].pending = at }

// ForcePartFailed sets whether part i has failed.
func (p *Parts) ForcePartFailed(i int, failed bool) { p.list[i].failed = failed }

// ForcePartAt sets the site or the box part i is at.
func (p *Parts) ForcePartAt(i, at int) { p.list[i].at = at }

// ForcePartFee sets part i's monthly fee.
func (p *Parts) ForcePartFee(i int, fee money.Amount) { p.list[i].fee = fee }

// ForceAddRemovable appends a removable disk id in box at, of the scenario's
// first removable model, to the part list.
func (p *Parts) ForceAddRemovable(id string, at int) {
	p.list = append(p.list, hwPart{id: id, kind: KindRemovable, place: registry.PlaceBox, at: at, model: p.shop.firstRemovable()})
}

// ForceNoRemovableRate makes each removable model read and write at no
// rate.
func (s *Shop) ForceNoRemovableRate() {
	for i := range s.models {
		if m := &s.models[i]; m.Removable != nil {
			m.Removable.MBs = 0
		}
	}
}

// firstRemovable is the index of the scenario's first removable model, −1
// for none.
func (s *Shop) firstRemovable() int {
	for i := range s.models {
		if s.models[i].Removable != nil {
			return i
		}
	}
	return -1
}

// ForceInSync sets whether member k of box i's array is in sync.
func (r *Arrays) ForceInSync(i, k int, v bool) { r.all[i].inSync[k] = v }

// ForceSitePower sets site k's power state.
func (p *Power) ForceSitePower(k int, st PowerState) { p.sites[k].power = st }

// ForceSiteCutEnd and ForceSiteOutageEnd set site k's cut's and outage's end.
func (p *Power) ForceSiteCutEnd(k int, at int64)    { p.sites[k].cutEnd = at }
func (p *Power) ForceSiteOutageEnd(k int, at int64) { p.sites[k].outageEnd = at }

// ForceOpenTicket appends an open ticket on part p, expected at the tick.
func (t *Tickets) ForceOpenTicket(part int, expected int64) {
	t.list = append(t.list, hwTicket{part: part, expected: expected, status: ticketOpen, knownAt: -1, closed: -1})
}

// ForceTicketExpected and ForceTicketSupplier set ticket n's expected tick
// and its supplier.
func (t *Tickets) ForceTicketExpected(n int, at int64) { t.list[n].expected = at }
func (t *Tickets) ForceTicketSupplier(n, supplier int) { t.list[n].supplier = supplier }

// ForceOrder appends an order of one spare arriving at the tick.
func (o *Orders) ForceOrder(at int64) {
	o.transit = append(o.transit, order{count: 1, at: at})
}

// ForceSpares sets site k's spares of model m.
func (o *Orders) ForceSpares(k, m int, n int64) { o.spares[k][m] = n }

// ForceTrip puts the player on a trip arriving at the tick.
func (p *Player) ForceTrip(arrive int64) { p.trip = &trip{arrive: arrive} }

// ForcePlayerAt puts the player at site k, Outside for elsewhere.
func (p *Player) ForcePlayerAt(k int) { p.playerAt = k }

// ForceRebuildWork puts site box i's array under a rebuild ending at the
// tick.
func (w *Work) ForceRebuildWork(i int, end int64) {
	*w.rec(i) = hwWork{kind: WorkRebuild, end: end}
}

// ForceWorkKind sets the kind of the work on site box i's array.
func (w *Work) ForceWorkKind(i int, k WorkKind) { w.rec(i).kind = k }

// ForceHit sets site box i's rebuild's unrecoverable-read-error draw.
func (w *Work) ForceHit(i int, hit bool) { w.rec(i).hit = hit }
