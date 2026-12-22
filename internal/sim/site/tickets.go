package site

// @spec-link [[req_supplier_interface]]

import (
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/notice"
)

// The supplier kinds (MS v0.4 §12.2), each equal to its registry entry's
// name, in the order the suppliers are derived.
// @spec-link [[rule_supplier_kinds]]
const (
	SupplierLandlord = "landlord"
	SupplierISP      = "isp"
	SupplierVendor   = "vendor"
)

// kindSupport is the support contract's part kind.
const kindSupport = "support_contract"

// The notice kinds of the repair tickets (MS v0.4 §12.2), each equal to
// its registry entry's name.
// @spec-link [[rule_hardware_notice_kinds]]
const (
	NoticeTicketOpened   notice.Kind = "ticket_opened"
	NoticeTicketUpdated  notice.Kind = "ticket_updated"
	NoticeTicketResolved notice.Kind = "ticket_resolved"
)

// ticketStatus is a ticket's status, encoded as a byte.
type ticketStatus uint8

const (
	ticketOpen ticketStatus = iota
	ticketResolved
	ticketNoFaultFound
	ticketKnownIncident
)

// The ticket statuses as the API names them, by their code.
var ticketStatuses = [...]string{"open", "resolved", "no_fault_found", "known_incident"}

// ticketAbouts are open_ticket's about values, by their code: none first.
var ticketAbouts = [...]string{"", "down", "slow", "other"}

// hwSupplier is a supplier, derived from the scenario and the part list,
// never encoded.
type hwSupplier struct {
	kind, id, label string
	clock           hardware.Clock
	// site is a landlord's shared site; model an isp's line model or a
	// vendor's support contract model, by its index; −1 when not one.
	site, model int
}

// hwTicket is a repair ticket, every field encoded.
type hwTicket struct {
	supplier int // its index among the suppliers
	part     int // its index in the part list
	about    uint8
	opened   int64
	expected int64
	status   ticketStatus
	// knownAt is the tick it became a known incident, closed the tick it
	// closed; −1 for none.
	knownAt, closed int64
}

// Tickets is the suppliers (derived from the scenario and the part list) and
// the repair tickets (specification_suppliers_and_tickets_state): each
// ticket's clock, its status and its closing. It reads the parts, the power
// and the shop.
// @spec-link [[specification_sim_site_front]]
type Tickets struct {
	parts  *Parts
	arrays *Arrays
	inv    *Inventory
	power  *Power
	shop   *Shop
	log    *factLog
	on     bool
	// Handed when the game is built, read only.
	block    *scenario.Hardware
	boxSpecs []scenario.Box
	clock    clock.Clock

	// suppliers are derived from the scenario and the part list, never
	// encoded; list holds every repair ticket, in opening order.
	suppliers []hwSupplier
	list      []hwTicket
}

// newTickets makes the tickets, reading the parts, the arrays, the inventory,
// the power and the shop, and recording facts in log.
// @spec-link [[specification_sim_site_front]]
func newTickets(parts *Parts, arrays *Arrays, inv *Inventory, power *Power, shop *Shop, log *factLog) *Tickets {
	return &Tickets{parts: parts, arrays: arrays, inv: inv, power: power, shop: shop, log: log}
}

// hand takes what the tickets read of the scenario and the clock.
func (t *Tickets) hand(sc *scenario.Scenario, c clock.Clock) {
	t.on, t.block, t.boxSpecs, t.clock = sc.Hardware != nil, sc.Hardware, sc.Architecture.Boxes, c
}

// deriveSuppliers derives the suppliers from the scenario and the part
// list: one landlord per shared site, in file order; one isp per line
// model a scenario's part uses, in the models' order; one vendor per
// support contract model a box uses, in the models' order; then one isp
// per line model first used by a part installed during play, in
// installation order.
// @spec-link [[specification_suppliers_and_tickets_state]]
func (t *Tickets) deriveSuppliers() {
	t.suppliers = nil
	for k, st := range t.block.Sites {
		if st.Landlord != nil {
			t.suppliers = append(t.suppliers, hwSupplier{kind: SupplierLandlord, id: SupplierLandlord + ":" + st.ID,
				label: st.Landlord.Label, clock: st.Landlord.Repair, site: k, model: -1})
		}
	}
	for m := range t.shop.count() {
		for i := range t.parts.Fixed() {
			if t.parts.Kind(i) == KindLine && t.parts.ModelOf(i) == m {
				t.addISP(m)
				break
			}
		}
	}
	for m := range t.shop.count() {
		mm := t.shop.model(m)
		for _, b := range t.boxSpecs {
			if b.Hardware != nil && b.Hardware.Support == mm.ID && mm.Kind == kindSupport {
				t.suppliers = append(t.suppliers, hwSupplier{kind: SupplierVendor, id: SupplierVendor + ":" + mm.ID,
					label: provider(&mm.Model), clock: mm.Support.Response, site: -1, model: m})
				break
			}
		}
	}
	for i := t.parts.Fixed(); i < t.parts.Count(); i++ {
		if t.parts.Kind(i) == KindLine {
			t.addISP(t.parts.ModelOf(i))
		}
	}
}

// addISP adds the isp of line model m, unless it has one.
func (t *Tickets) addISP(m int) {
	if t.supplierOf(SupplierISP, m) >= 0 {
		return
	}
	model := &t.shop.model(m).Model
	t.suppliers = append(t.suppliers, hwSupplier{kind: SupplierISP, id: SupplierISP + ":" + model.ID,
		label: provider(model), clock: model.Line.Repair, site: -1, model: m})
}

// provider is the supplier's name of a model: its provider, its label by
// default.
func provider(m *hardware.Model) string {
	if m.Provider != "" {
		return m.Provider
	}
	return m.Label
}

// supplierOf is the supplier of that kind for model m, or for site m for a
// landlord; −1 for none.
func (t *Tickets) supplierOf(kind string, m int) int {
	for k := range t.suppliers {
		sp := &t.suppliers[k]
		if sp.kind == kind && (kind == SupplierLandlord && sp.site == m || kind != SupplierLandlord && sp.model == m) {
			return k
		}
	}
	return -1
}

// PartSupplier is part i's supplier, −1 for none: the landlord for a
// shared site's switch or line, else the isp for a line, else the vendor
// of the support contract of the part's box.
// @spec-link [[rule_supplier_kinds]]
// @spec-link [[rule_shared_premises_network_is_the_landlords]]
func (t *Tickets) PartSupplier(i int) int {
	place, at := t.parts.placeOf(i)
	kind := t.parts.Kind(i)
	if place == registry.PlaceSite && (kind == KindSwitch || kind == KindLine) && t.block.Sites[at].Landlord != nil {
		return t.supplierOf(SupplierLandlord, at)
	}
	if kind == KindLine {
		return t.supplierOf(SupplierISP, t.parts.ModelOf(i))
	}
	if place == registry.PlaceSite {
		return -1
	}
	b := t.boxSpecs[at]
	if b.Hardware == nil || b.Hardware.Support == "" {
		return -1
	}
	m, ok := t.shop.ModelIndex(b.Hardware.Support)
	if !ok {
		return -1
	}
	return t.supplierOf(SupplierVendor, m)
}

// Supplied tells whether part i has a supplier: what open_ticket's
// precondition reads.
// @spec-link [[rule_open_ticket_action]]
func (t *Tickets) Supplied(i int) bool { return t.on && t.PartSupplier(i) >= 0 }

// TicketOpen tells whether a ticket on part i is not closed yet, a known
// incident's included.
func (t *Tickets) TicketOpen(i int) bool {
	for k := range t.list {
		if tk := &t.list[k]; tk.part == i && tk.closed < 0 {
			return true
		}
	}
	return false
}

// ticketEnd is the end of supplier sp's clock started at tick from, on
// part i's site: in that site's business hours and offset.
// @spec-link [[rule_repair_clocks]]
func (t *Tickets) ticketEnd(sp, i int, from int64) int64 {
	st := &t.block.Sites[t.power.TargetSite(registry.TargetPart, i)]
	bh := hardware.BusinessHours{From: st.BusinessHours.From, To: st.BusinessHours.To, Offset: st.UTCOffset}
	return t.clock.TicksTo(t.suppliers[sp].clock.End(t.clock.Instant(from), bh))
}

// SupplierRef names a supplier: its id, kind and label.
type SupplierRef struct {
	ID, Kind, Label string
}

// TicketTerms are what a ticket on part i opened at tick tick would be: its
// supplier and the instant it is expected by; false for a part with no
// supplier.
func (t *Tickets) TicketTerms(i int, tick int64) (SupplierRef, time.Time, bool) {
	if !t.on {
		return SupplierRef{}, time.Time{}, false
	}
	k := t.PartSupplier(i)
	if k < 0 {
		return SupplierRef{}, time.Time{}, false
	}
	sp := &t.suppliers[k]
	return SupplierRef{ID: sp.id, Kind: sp.kind, Label: sp.label}, t.clock.Instant(t.ticketEnd(k, i, tick)), true
}

// Supplier is one supplier, as the views read it.
type Supplier struct {
	SupplierRef
	Clock hardware.Clock
	// Model is an isp's line model's or a vendor's support contract
	// model's id; empty for a landlord.
	Model string
	// Sites and Parts are what it covers: the sites by id, in site order,
	// and the parts by id, in the part list's order.
	Sites []string
	Parts []string
}

// Suppliers lists the suppliers in their derived order; nil without
// hardware.
func (t *Tickets) Suppliers() []Supplier {
	if !t.on {
		return nil
	}
	out := make([]Supplier, len(t.suppliers))
	covers := make([][]bool, len(t.suppliers))
	for k, sp := range t.suppliers {
		out[k] = Supplier{SupplierRef: SupplierRef{ID: sp.id, Kind: sp.kind, Label: sp.label}, Clock: sp.clock,
			Sites: []string{}, Parts: []string{}}
		if sp.model >= 0 {
			out[k].Model = t.shop.model(sp.model).ID
		}
		covers[k] = make([]bool, len(t.block.Sites))
		if sp.site >= 0 {
			covers[k][sp.site] = true
		}
	}
	for i := range t.parts.Count() {
		if k := t.PartSupplier(i); k >= 0 {
			out[k].Parts = append(out[k].Parts, t.parts.ID(i))
			covers[k][t.power.TargetSite(registry.TargetPart, i)] = true
		}
	}
	for k := range out {
		for site, ok := range covers[k] {
			if ok {
				out[k].Sites = append(out[k].Sites, t.block.Sites[site].ID)
			}
		}
	}
	return out
}

// Ticket is one repair ticket, as the views read it: its ticks −1 for
// none.
type Ticket struct {
	ID              string
	Supplier        string
	Part            string
	About           string // empty when not said
	Opened          int64
	ExpectedBy      int64
	Status          string
	KnownIncidentAt int64
	Closed          int64
}

// List lists every ticket of the game, in opening order; nil without
// hardware.
func (t *Tickets) List() []Ticket {
	if !t.on {
		return nil
	}
	out := make([]Ticket, len(t.list))
	for n, tk := range t.list {
		out[n] = Ticket{ID: TicketID(n), Supplier: t.suppliers[tk.supplier].id, Part: t.parts.ID(tk.part),
			About: ticketAbouts[tk.about], Opened: tk.opened, ExpectedBy: tk.expected, Status: ticketStatuses[tk.status],
			KnownIncidentAt: tk.knownAt, Closed: tk.closed}
	}
	return out
}

// TicketID is the id of the ticket of index n: ticket-<n+1>.
func TicketID(n int) string { return "ticket-" + strconv.Itoa(n+1) }

// OpenTicket opens a ticket on part i with its supplier at tick tick,
// expected by its clock's end; the listing offers it only on a part with a
// supplier and no ticket open.
// @spec-link [[rule_open_ticket_action]]
func (t *Tickets) OpenTicket(i int, about string, tick int64) {
	sp := t.PartSupplier(i)
	if sp < 0 || t.TicketOpen(i) {
		panic(fmt.Sprintf("sim: open_ticket on part %s, supplier %d", t.parts.ID(i), sp))
	}
	code := -1
	for k, a := range ticketAbouts {
		if a == about {
			code = k
		}
	}
	if code < 0 {
		panic(fmt.Sprintf("sim: open_ticket about %q", about))
	}
	t.list = append(t.list, hwTicket{supplier: sp, part: i, about: uint8(code), opened: tick,
		expected: t.ticketEnd(sp, i, tick), status: ticketOpen, knownAt: -1, closed: -1})
	n := len(t.list) - 1
	expected := registry.InstantText(t.clock.Instant(t.list[n].expected))
	t.log.record(noticeFactOf(NoticeTicketOpened, notice.Info,
		fmt.Sprintf("Repair ticket %s opened with %s for %s; expected by %s.", TicketID(n), t.suppliers[sp].label, t.parts.Label(i), expected),
		append(t.ticketFields(n), notice.Field{Name: "expected_by", Value: expected})...))
}

// ticketFields are a ticket notice's fields: the ticket, its supplier's
// id, kind and label, the part and its label, and the status.
// @spec-link [[rule_hardware_notice_kinds]]
func (t *Tickets) ticketFields(n int) []notice.Field {
	tk := &t.list[n]
	sp := &t.suppliers[tk.supplier]
	return []notice.Field{{Name: "ticket", Value: TicketID(n)}, {Name: "supplier", Value: sp.id}, {Name: "supplier_kind", Value: sp.kind}, {Name: "supplier_label", Value: sp.label},
		{Name: "part", Value: t.parts.ID(tk.part)}, {Name: "part_label", Value: t.parts.Label(tk.part)}, {Name: "status", Value: ticketStatuses[tk.status]}}
}

// ticketSite is ticket n's part's site.
func (t *Tickets) ticketSite(n int) int {
	return t.power.TargetSite(registry.TargetPart, t.list[n].part)
}

// due appends the tickets with an instant at tick, each with its index
// as its order: an open ticket's clock ending, a known incident's outage
// ending.
func (t *Tickets) due(tick int64, q []Instant) []Instant {
	for n := range t.list {
		if t.ticketNext(n) == tick {
			q = append(q, Instant{Kind: InstantTicket, Seq: int64(n)})
		}
	}
	return q
}

// ticketNext is ticket n's pending instant, −1 for none: an open ticket's
// expected-by tick, a known incident's outage end.
func (t *Tickets) ticketNext(n int) int64 {
	switch tk := &t.list[n]; {
	case tk.status == ticketOpen:
		return tk.expected
	case tk.status == ticketKnownIncident && tk.closed < 0:
		return t.power.SiteOutageEnd(t.ticketSite(n))
	}
	return -1
}

// apply applies ticket n's instant at tick: at an open ticket's clock's
// end, a failed part is fixed and the ticket resolved, a working part
// during a network outage at its site makes the ISP's or the landlord's a
// known incident, any other closes it no_fault_found; a known incident
// closes once its outage has
// ended, the outages' ends applying first in the tick.
// @spec-link [[rule_repair_ticket_statuses]]
func (t *Tickets) apply(tick, n int64) {
	tk := &t.list[n]
	switch {
	case tk.status == ticketOpen && tk.expected == tick:
		t.clockEnds(int(n), tick)
	case tk.status == ticketKnownIncident && tk.closed < 0 && !t.power.outageRunning(t.ticketSite(int(n))):
		tk.closed = tick
		t.closed(int(n))
	}
}

// clockEnds ends ticket n's clock at tick.
// @spec-link [[rule_repair_ticket_statuses]]
func (t *Tickets) clockEnds(n int, tick int64) {
	tk := &t.list[n]
	switch {
	case t.parts.Failed(tk.part):
		if t.suppliers[tk.supplier].kind == SupplierVendor {
			t.arrays.ReplacePart(tk.part, t.inv.Model(tk.part), tick, false)
		} else {
			t.parts.RestorePart(tk.part, tick)
		}
		tk.status, tk.closed = ticketResolved, tick
		t.closed(n)
	case t.suppliers[tk.supplier].kind != SupplierVendor && t.power.outageRunning(t.ticketSite(n)):
		tk.status, tk.knownAt = ticketKnownIncident, tick
		site := t.block.Sites[t.ticketSite(n)].Label
		t.log.record(noticeFactOf(NoticeTicketUpdated, notice.Info,
			fmt.Sprintf("Repair ticket %s for %s: known incident, a network outage at %s. It closes when the outage ends.",
				TicketID(n), t.parts.Label(tk.part), site),
			t.ticketFields(n)...))
	default:
		tk.status, tk.closed = ticketNoFaultFound, tick
		t.closed(n)
	}
}

// closed records ticket_resolved for ticket n, closed with its final
// status.
func (t *Tickets) closed(n int) {
	tk := &t.list[n]
	sp := &t.suppliers[tk.supplier]
	head := fmt.Sprintf("Repair ticket %s for %s closed: ", TicketID(n), t.parts.Label(tk.part))
	var text string
	switch tk.status {
	case ticketResolved:
		text = head + "fixed by " + sp.label + "."
	case ticketNoFaultFound:
		text = head + "no fault found. " + sp.label + " found it working."
	default:
		text = head + "the network outage at " + t.block.Sites[t.ticketSite(n)].Label + " has ended."
	}
	t.log.record(noticeFactOf(NoticeTicketResolved, notice.Info, text, t.ticketFields(n)...))
}

// nextInstant is the earliest pending ticket instant, −1 for none.
func (t *Tickets) nextInstant() int64 {
	next := int64(-1)
	for n := range t.list {
		if at := t.ticketNext(n); at >= 0 && (next < 0 || at < next) {
			next = at
		}
	}
	return next
}

// project appends each ticket's status and instants to the known-state
// projection p, the list prefixed with its length.
func (t *Tickets) project(p []int64) []int64 {
	p = append(p, int64(len(t.list)))
	for _, tk := range t.list {
		p = append(p, int64(tk.status), tk.expected, tk.knownAt, tk.closed)
	}
	return p
}

// encode writes the tickets, length-prefixed, in opening order:
// per ticket its supplier's and its part's index, its about, its opening
// and expected-by ticks, its status, its known-incident tick and its
// closing tick (−1 for none).
func (t *Tickets) encode(e *codec.Encoder) {
	e.Int(int64(len(t.list)))
	for _, tk := range t.list {
		e.Int(int64(tk.supplier))
		e.Int(int64(tk.part))
		e.Byte(tk.about)
		e.Int(tk.opened)
		e.Int(tk.expected)
		e.Byte(uint8(tk.status))
		e.Int(tk.knownAt)
		e.Int(tk.closed)
	}
}

// ticketBytes is an encoded ticket's size: six integers and two bytes.
const ticketBytes = 6*8 + 2

// decode derives the suppliers again from the part list read, then reads
// what encode writes at tick now, refusing an index, a code or a tick out of
// range, and a second ticket not closed on one part.
// @spec-link [[specification_suppliers_and_tickets_state]]
func (t *Tickets) decode(d *codec.Decoder, now int64) {
	t.deriveSuppliers()
	t.list = nil
	n := d.Count(ticketBytes)
	for range n {
		tk := hwTicket{supplier: int(d.Int()), part: int(d.Int())}
		tk.about = d.Enum(uint8(len(ticketAbouts)), "about")
		tk.opened, tk.expected = d.Int(), d.Int()
		tk.status = ticketStatus(d.Enum(uint8(len(ticketStatuses)), "ticket status"))
		tk.knownAt, tk.closed = d.Int(), d.Int()
		if d.Err() != nil {
			return
		}
		if tk.supplier < 0 || tk.supplier >= len(t.suppliers) || tk.part < 0 || tk.part >= t.parts.Count() || t.TicketOpen(tk.part) && tk.closed < 0 {
			d.Fail("ticket %d: supplier %d, part %d", len(t.list)+1, tk.supplier, tk.part)
			return
		}
		if !t.ticksValid(&tk, now) {
			d.Fail("ticket %d: opened %d, expected %d, known incident %d, closed %d", len(t.list)+1,
				tk.opened, tk.expected, tk.knownAt, tk.closed)
			return
		}
		t.list = append(t.list, tk)
	}
}

// ticksValid tells whether a decoded ticket's ticks agree with its
// status and the tick the game is at, now.
func (t *Tickets) ticksValid(tk *hwTicket, now int64) bool {
	if tk.opened < 0 || tk.opened > now || tk.expected <= tk.opened {
		return false
	}
	switch tk.status {
	case ticketOpen:
		return tk.expected >= now && tk.knownAt == -1 && tk.closed == -1
	case ticketKnownIncident:
		if tk.closed == -1 {
			return tk.knownAt == tk.expected && tk.knownAt <= now && t.power.outageRunning(t.power.TargetSite(registry.TargetPart, tk.part))
		}
		return tk.knownAt == tk.expected && tk.closed > tk.knownAt && tk.closed <= now
	}
	return tk.knownAt == -1 && tk.closed == tk.expected && tk.closed <= now
}
