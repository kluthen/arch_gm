package sim

// @spec-link [[specification_suppliers_and_tickets_state]]
// @spec-link [[req_supplier_interface]]
// @spec-link [[rule_supplier_kinds]]
// @spec-link [[rule_open_ticket_action]]
// @spec-link [[rule_repair_ticket_statuses]]
// @spec-link [[rule_repair_clocks]]
// @spec-link [[rule_shared_premises_network_is_the_landlords]]
// @spec-link [[rule_hardware_notice_kinds]]

import (
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The supplier kinds (MS v0.4 §12.2), each equal to its registry entry's
// name, in the order the suppliers are derived.
const (
	SupplierLandlord = "landlord"
	SupplierISP      = "isp"
	SupplierVendor   = "vendor"
)

// kindSupport is the support contract's part kind.
const kindSupport = "support_contract"

// The notice kinds of the repair tickets (MS v0.4 §12.2), each equal to
// its registry entry's name.
const (
	NoticeTicketOpened   NoticeKind = "ticket_opened"
	NoticeTicketUpdated  NoticeKind = "ticket_updated"
	NoticeTicketResolved NoticeKind = "ticket_resolved"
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

// partNouns name a part by its kind in a part's label.
var partNouns = map[string]string{
	kindDisk: "Disk", kindPSU: "Power supply", kindSwitch: "Switch", kindLine: "Internet line", kindUPS: "UPS",
}

// partLabel names part i for the player: its kind's noun and its id, then
// its site after " at " or its box after " of ": "Internet line line1 at
// The office", "Disk d1 of App server".
func (g *Game) partLabel(i int) string {
	p := &g.hw.parts[i]
	noun, ok := partNouns[p.kind]
	if !ok {
		noun = p.kind
	}
	if p.place == registry.PlaceSite {
		return noun + " " + p.id + " at " + g.sc.Hardware.Sites[p.at].Label
	}
	return noun + " " + p.id + " of " + g.sc.Architecture.Boxes[p.at].Label
}

// deriveSuppliers derives the suppliers from the scenario and the part
// list: one landlord per shared site, in file order; one isp per line
// model a scenario's part uses, in the models' order; one vendor per
// support contract model a box uses, in the models' order; then one isp
// per line model first used by a part installed during play, in
// installation order.
func (g *Game) deriveSuppliers() {
	hw := g.hw
	hw.suppliers = nil
	for k, st := range g.sc.Hardware.Sites {
		if st.Landlord != nil {
			hw.suppliers = append(hw.suppliers, hwSupplier{kind: SupplierLandlord, id: SupplierLandlord + ":" + st.ID,
				label: st.Landlord.Label, clock: st.Landlord.Repair, site: k, model: -1})
		}
	}
	for m := range hw.models {
		for i := range hw.fixed {
			if p := &hw.parts[i]; p.kind == kindLine && p.model == m {
				g.addISP(m)
				break
			}
		}
	}
	for m := range hw.models {
		for _, b := range g.sc.Architecture.Boxes {
			if b.Hardware != nil && b.Hardware.Support == hw.models[m].ID && hw.models[m].Kind == kindSupport {
				hw.suppliers = append(hw.suppliers, hwSupplier{kind: SupplierVendor, id: SupplierVendor + ":" + hw.models[m].ID,
					label: provider(&hw.models[m].Model), clock: hw.models[m].Support.Response, site: -1, model: m})
				break
			}
		}
	}
	for i := hw.fixed; i < len(hw.parts); i++ {
		if hw.parts[i].kind == kindLine {
			g.addISP(hw.parts[i].model)
		}
	}
}

// addISP adds the isp of line model m, unless it has one.
func (g *Game) addISP(m int) {
	if g.supplierOf(SupplierISP, m) >= 0 {
		return
	}
	model := &g.hw.models[m].Model
	g.hw.suppliers = append(g.hw.suppliers, hwSupplier{kind: SupplierISP, id: SupplierISP + ":" + model.ID,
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
func (g *Game) supplierOf(kind string, m int) int {
	for s := range g.hw.suppliers {
		sp := &g.hw.suppliers[s]
		if sp.kind == kind && (kind == SupplierLandlord && sp.site == m || kind != SupplierLandlord && sp.model == m) {
			return s
		}
	}
	return -1
}

// partSupplier is part i's supplier, −1 for none: the landlord for a
// shared site's switch or line, else the isp for a line, else the vendor
// of the support contract of the part's box.
func (g *Game) partSupplier(i int) int {
	p := &g.hw.parts[i]
	if p.place == registry.PlaceSite && (p.kind == kindSwitch || p.kind == kindLine) && g.sc.Hardware.Sites[p.at].Landlord != nil {
		return g.supplierOf(SupplierLandlord, p.at)
	}
	if p.kind == kindLine {
		return g.supplierOf(SupplierISP, p.model)
	}
	if p.place == registry.PlaceSite {
		return -1
	}
	b := g.sc.Architecture.Boxes[p.at]
	if b.Hardware == nil || b.Hardware.Support == "" {
		return -1
	}
	m, ok := g.hw.modelAt[b.Hardware.Support]
	if !ok {
		return -1
	}
	return g.supplierOf(SupplierVendor, m)
}

// Supplied tells whether part i has a supplier: what open_ticket's
// precondition reads.
func (g *Game) Supplied(i int) bool { return g.hw != nil && g.partSupplier(i) >= 0 }

// TicketOpen tells whether a ticket on part i is not closed yet, a known
// incident's included.
func (g *Game) TicketOpen(i int) bool {
	if g.hw == nil {
		return false
	}
	for k := range g.hw.tickets {
		if t := &g.hw.tickets[k]; t.part == i && t.closed < 0 {
			return true
		}
	}
	return false
}

// ticketEnd is the end of supplier s's clock started at tick from, on
// part i's site: in that site's business hours and offset.
func (g *Game) ticketEnd(s, i int, from int64) int64 {
	st := &g.sc.Hardware.Sites[g.targetSite(registry.TargetPart, i)]
	bh := hardware.BusinessHours{From: st.BusinessHours.From, To: st.BusinessHours.To, Offset: st.UTCOffset}
	return g.clock.ticksTo(g.hw.suppliers[s].clock.End(g.clock.instant(from), bh))
}

// SupplierRef names a supplier: its id, kind and label.
type SupplierRef struct {
	ID, Kind, Label string
}

// TicketTerms are what a ticket on part i opened at the tick the game is at
// would be: its supplier and the instant it is expected by; false for a
// part with no supplier.
func (g *Game) TicketTerms(i int) (SupplierRef, time.Time, bool) {
	if g.hw == nil {
		return SupplierRef{}, time.Time{}, false
	}
	s := g.partSupplier(i)
	if s < 0 {
		return SupplierRef{}, time.Time{}, false
	}
	sp := &g.hw.suppliers[s]
	return SupplierRef{ID: sp.id, Kind: sp.kind, Label: sp.label}, g.clock.instant(g.ticketEnd(s, i, g.tick)), true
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
func (g *Game) Suppliers() []Supplier {
	if g.hw == nil {
		return nil
	}
	hw := g.hw
	out := make([]Supplier, len(hw.suppliers))
	covers := make([][]bool, len(hw.suppliers))
	for s, sp := range hw.suppliers {
		out[s] = Supplier{SupplierRef: SupplierRef{ID: sp.id, Kind: sp.kind, Label: sp.label}, Clock: sp.clock,
			Sites: []string{}, Parts: []string{}}
		if sp.model >= 0 {
			out[s].Model = hw.models[sp.model].ID
		}
		covers[s] = make([]bool, len(g.sc.Hardware.Sites))
		if sp.site >= 0 {
			covers[s][sp.site] = true
		}
	}
	for i := range hw.parts {
		if s := g.partSupplier(i); s >= 0 {
			out[s].Parts = append(out[s].Parts, hw.parts[i].id)
			covers[s][g.targetSite(registry.TargetPart, i)] = true
		}
	}
	for s := range out {
		for k, ok := range covers[s] {
			if ok {
				out[s].Sites = append(out[s].Sites, g.sc.Hardware.Sites[k].ID)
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

// Tickets lists every ticket of the game, in opening order; nil without
// hardware.
func (g *Game) Tickets() []Ticket {
	if g.hw == nil {
		return nil
	}
	out := make([]Ticket, len(g.hw.tickets))
	for n, t := range g.hw.tickets {
		out[n] = Ticket{ID: ticketID(n), Supplier: g.hw.suppliers[t.supplier].id, Part: g.hw.parts[t.part].id,
			About: ticketAbouts[t.about], Opened: t.opened, ExpectedBy: t.expected, Status: ticketStatuses[t.status],
			KnownIncidentAt: t.knownAt, Closed: t.closed}
	}
	return out
}

// ticketID is the id of the ticket of index n: ticket-<n+1>.
func ticketID(n int) string { return "ticket-" + strconv.Itoa(n+1) }

// OpenTicket opens the player's ticket on the part.
func (e *entryGame) OpenTicket(part int, about string) { e.g.openTicket(part, about) }

// openTicket opens a ticket on part i with its supplier at the tick being
// processed, expected by its clock's end; the listing offers it only on a
// part with a supplier and no ticket open.
func (g *Game) openTicket(i int, about string) {
	s := g.partSupplier(i)
	if s < 0 || g.TicketOpen(i) {
		panic(fmt.Sprintf("sim: open_ticket on part %s, supplier %d", g.hw.parts[i].id, s))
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
	hw := g.hw
	hw.tickets = append(hw.tickets, hwTicket{supplier: s, part: i, about: uint8(code), opened: g.tick,
		expected: g.ticketEnd(s, i, g.tick), status: ticketOpen, knownAt: -1, closed: -1})
	n := len(hw.tickets) - 1
	expected := registry.InstantText(g.clock.instant(hw.tickets[n].expected))
	g.notify(NoticeTicketOpened, Info,
		fmt.Sprintf("Repair ticket %s opened with %s for %s; expected by %s.", ticketID(n), hw.suppliers[s].label, g.partLabel(i), expected),
		append(g.ticketFields(n), Field{"expected_by", expected})...)
	g.planHardware()
}

// ticketFields are a ticket notice's fields: the ticket, its supplier's
// id, kind and label, the part and its label, and the status.
func (g *Game) ticketFields(n int) []Field {
	t := &g.hw.tickets[n]
	sp := &g.hw.suppliers[t.supplier]
	return []Field{{"ticket", ticketID(n)}, {"supplier", sp.id}, {"supplier_kind", sp.kind}, {"supplier_label", sp.label},
		{"part", g.hw.parts[t.part].id}, {"part_label", g.partLabel(t.part)}, {"status", ticketStatuses[t.status]}}
}

// outageRunning tells whether a network outage is in progress at site k.
func (g *Game) outageRunning(k int) bool { return g.hw.sites[k].outageEnd >= 0 }

// ticketSite is ticket n's part's site.
func (g *Game) ticketSite(n int) int {
	return g.targetSite(registry.TargetPart, g.hw.tickets[n].part)
}

// dueTickets appends the tickets with an instant at t, each with its index
// as its order: an open ticket's clock ending, a known incident's outage
// ending.
func dueTickets(g *Game, t int64, q []entry) []entry {
	for n := range g.hw.tickets {
		if ticketNext(g, n) == t {
			q = append(q, entry{class: classCompletion, seq: g.hardwareSeq(rankTicket), gen: int64(n)})
		}
	}
	return q
}

// ticketNext is ticket n's pending instant, −1 for none: an open ticket's
// expected-by tick, a known incident's outage end.
func ticketNext(g *Game, n int) int64 {
	switch t := &g.hw.tickets[n]; {
	case t.status == ticketOpen:
		return t.expected
	case t.status == ticketKnownIncident && t.closed < 0:
		return g.hw.sites[g.ticketSite(n)].outageEnd
	}
	return -1
}

// applyTicket applies ticket n's instant at t: at an open ticket's clock's
// end, a failed part is fixed and the ticket resolved, a working part
// during a network outage at its site makes the ISP's or the landlord's a
// known incident, any other closes it no_fault_found; a known incident
// closes once its outage has
// ended, the outages' ends applying first in the tick.
func applyTicket(g *Game, t, n int64) {
	tk := &g.hw.tickets[n]
	switch {
	case tk.status == ticketOpen && tk.expected == t:
		g.ticketClockEnds(int(n))
	case tk.status == ticketKnownIncident && tk.closed < 0 && !g.outageRunning(g.ticketSite(int(n))):
		tk.closed = t
		g.ticketClosed(int(n))
	}
}

// ticketClockEnds ends ticket n's clock at the tick being processed.
func (g *Game) ticketClockEnds(n int) {
	hw := g.hw
	tk := &hw.tickets[n]
	p := &hw.parts[tk.part]
	switch {
	case p.failed:
		if hw.suppliers[tk.supplier].kind == SupplierVendor {
			g.replaceInSlot(tk.part, hw.models[p.model].ID)
		} else {
			g.repairInPlace(tk.part)
		}
		tk.status, tk.closed = ticketResolved, g.tick
		g.ticketClosed(n)
	case hw.suppliers[tk.supplier].kind != SupplierVendor && g.outageRunning(g.ticketSite(n)):
		tk.status, tk.knownAt = ticketKnownIncident, g.tick
		site := g.sc.Hardware.Sites[g.ticketSite(n)].Label
		g.notify(NoticeTicketUpdated, Info,
			fmt.Sprintf("Repair ticket %s for %s: known incident, a network outage at %s. It closes when the outage ends.",
				ticketID(n), g.partLabel(tk.part), site),
			g.ticketFields(n)...)
	default:
		tk.status, tk.closed = ticketNoFaultFound, g.tick
		g.ticketClosed(n)
	}
}

// ticketClosed emits ticket_resolved for ticket n, closed with its final
// status.
func (g *Game) ticketClosed(n int) {
	tk := &g.hw.tickets[n]
	sp := &g.hw.suppliers[tk.supplier]
	head := fmt.Sprintf("Repair ticket %s for %s closed: ", ticketID(n), g.partLabel(tk.part))
	var text string
	switch tk.status {
	case ticketResolved:
		text = head + "fixed by " + sp.label + "."
	case ticketNoFaultFound:
		text = head + "no fault found. " + sp.label + " found it working."
	default:
		text = head + "the network outage at " + g.sc.Hardware.Sites[g.ticketSite(n)].Label + " has ended."
	}
	g.notify(NoticeTicketResolved, Info, text, g.ticketFields(n)...)
}

func nextTickets(g *Game) int64 {
	next := int64(-1)
	for n := range g.hw.tickets {
		if at := ticketNext(g, n); at >= 0 && (next < 0 || at < next) {
			next = at
		}
	}
	return next
}

// encodeTickets writes the tickets, length-prefixed, in opening order:
// per ticket its supplier's and its part's index, its about, its opening
// and expected-by ticks, its status, its known-incident tick and its
// closing tick (−1 for none).
func (g *Game) encodeTickets(e *encoder) {
	e.int(int64(len(g.hw.tickets)))
	for _, t := range g.hw.tickets {
		e.int(int64(t.supplier))
		e.int(int64(t.part))
		e.byte(t.about)
		e.int(t.opened)
		e.int(t.expected)
		e.byte(uint8(t.status))
		e.int(t.knownAt)
		e.int(t.closed)
	}
}

// ticketBytes is an encoded ticket's size: six integers and two bytes.
const ticketBytes = 6*8 + 2

// decodeTickets derives the suppliers again from the part list read, then
// reads what encodeTickets writes, refusing an index, a code or a tick out
// of range, and a second ticket not closed on one part.
func (g *Game) decodeTickets(d *decoder) {
	hw := g.hw
	g.deriveSuppliers()
	hw.tickets = nil
	n := d.count(ticketBytes)
	for range n {
		t := hwTicket{supplier: int(d.int()), part: int(d.int())}
		t.about = d.enum(uint8(len(ticketAbouts)), "about")
		t.opened, t.expected = d.int(), d.int()
		t.status = ticketStatus(d.enum(uint8(len(ticketStatuses)), "ticket status"))
		t.knownAt, t.closed = d.int(), d.int()
		if d.err != nil {
			return
		}
		if t.supplier < 0 || t.supplier >= len(hw.suppliers) || t.part < 0 || t.part >= len(hw.parts) || g.TicketOpen(t.part) && t.closed < 0 {
			d.fail("ticket %d: supplier %d, part %d", len(hw.tickets)+1, t.supplier, t.part)
			return
		}
		if !g.ticketTicksValid(&t) {
			d.fail("ticket %d: opened %d, expected %d, known incident %d, closed %d", len(hw.tickets)+1,
				t.opened, t.expected, t.knownAt, t.closed)
			return
		}
		hw.tickets = append(hw.tickets, t)
	}
}

// ticketTicksValid tells whether a decoded ticket's ticks agree with its
// status and the tick the game is at.
func (g *Game) ticketTicksValid(t *hwTicket) bool {
	if t.opened < 0 || t.opened > g.tick || t.expected <= t.opened {
		return false
	}
	switch t.status {
	case ticketOpen:
		return t.expected >= g.tick && t.knownAt == -1 && t.closed == -1
	case ticketKnownIncident:
		if t.closed == -1 {
			return t.knownAt == t.expected && t.knownAt <= g.tick && g.outageRunning(g.targetSite(registry.TargetPart, t.part))
		}
		return t.knownAt == t.expected && t.closed > t.knownAt && t.closed <= g.tick
	}
	return t.knownAt == -1 && t.closed == t.expected && t.closed <= g.tick
}
