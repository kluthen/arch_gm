package site

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The forces below are a test seam (specification_sim_site_api, spec D611):
// each is a plain write of what the hardware keeps private, held by
// TestNoGameCodeCallsAForce, which fails on any caller outside a test file.
// They sit on a type of their own so that the hardware's method count holds.

// Forces is the hardware's forces; ForcesOf gives it.
type Forces struct{ s *Hardware }

// ForcesOf gives the hardware's forces.
func ForcesOf(s *Hardware) Forces { return Forces{s} }

// ForcePartPending sets part i's drawn failure's tick.
func (f Forces) ForcePartPending(i int, at int64) { f.s.hw.parts[i].pending = at }

// ForcePartFailed sets whether part i has failed.
func (f Forces) ForcePartFailed(i int, failed bool) { f.s.hw.parts[i].failed = failed }

// ForcePartAt sets the site or the box part i is at.
func (f Forces) ForcePartAt(i, at int) { f.s.hw.parts[i].at = at }

// ForcePartFee sets part i's monthly fee.
func (f Forces) ForcePartFee(i int, fee money.Amount) { f.s.hw.parts[i].fee = fee }

// ForceAddRemovable appends a removable disk id in box at, of the scenario's
// first removable model, to the part list.
func (f Forces) ForceAddRemovable(id string, at int) {
	h := f.s
	model := slices.IndexFunc(h.hw.models, func(m scenario.PartModel) bool { return m.Removable != nil })
	h.hw.parts = append(h.hw.parts, hwPart{id: id, kind: KindRemovable, place: registry.PlaceBox, at: at, model: model})
}

// ForceNoRemovableRate makes the removable model of each part read and write
// at no rate.
func (f Forces) ForceNoRemovableRate() {
	hw := f.s.hw
	for i := range hw.parts {
		if m := hw.models[hw.parts[i].model]; m.Removable != nil {
			m.Removable.MBs = 0
		}
	}
}

// ForceInSync sets whether member k of box i's array is in sync.
func (f Forces) ForceInSync(i, k int, v bool) {
	f.s.hw.arrays[f.s.hw.array[i]].inSync[k] = v
}

// ForceSitePower sets site k's power state.
func (f Forces) ForceSitePower(k int, p PowerState) { f.s.hw.sites[k].power = p }

// ForceSiteCutEnd and ForceSiteOutageEnd set site k's cut's and outage's end.
func (f Forces) ForceSiteCutEnd(k int, at int64)    { f.s.hw.sites[k].cutEnd = at }
func (f Forces) ForceSiteOutageEnd(k int, at int64) { f.s.hw.sites[k].outageEnd = at }

// ForceOpenTicket appends an open ticket on part p, expected at the tick.
func (f Forces) ForceOpenTicket(p int, expected int64) {
	hw := f.s.hw
	hw.tickets = append(hw.tickets, hwTicket{part: p, expected: expected, status: ticketOpen, knownAt: -1, closed: -1})
}

// ForceTicketExpected and ForceTicketSupplier set ticket n's expected tick
// and its supplier.
func (f Forces) ForceTicketExpected(n int, at int64) { f.s.hw.tickets[n].expected = at }
func (f Forces) ForceTicketSupplier(n, supplier int) { f.s.hw.tickets[n].supplier = supplier }

// ForceOrder appends an order of one spare arriving at the tick.
func (f Forces) ForceOrder(at int64) {
	f.s.hw.orders = append(f.s.hw.orders, order{count: 1, at: at})
}

// ForceTrip puts the player on a trip arriving at the tick.
func (f Forces) ForceTrip(arrive int64) { f.s.hw.trip = &trip{arrive: arrive} }

// ForcePlayerAt puts the player at site k, Outside for elsewhere.
func (f Forces) ForcePlayerAt(k int) { f.s.hw.playerAt = k }

// ForceRebuildWork puts site box i's array under a rebuild ending at the
// tick.
func (f Forces) ForceRebuildWork(i int, end int64) {
	*f.s.work(i) = hwWork{kind: WorkRebuild, end: end}
}

// ForceWorkKind sets the kind of the work on site box i's array.
func (f Forces) ForceWorkKind(i int, k WorkKind) { f.s.work(i).kind = k }

// ForceHit sets site box i's rebuild's unrecoverable-read-error draw.
func (f Forces) ForceHit(i int, hit bool) { f.s.work(i).hit = hit }

// ForceSpares sets site k's spares of model m.
func (f Forces) ForceSpares(k, m int, n int64) { f.s.hw.spares[k][m] = n }
