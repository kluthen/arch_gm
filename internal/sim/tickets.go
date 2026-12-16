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
func (s *siteHardware) partLabel(i int) string {
	p := &s.hw.parts[i]
	noun, ok := partNouns[p.kind]
	if !ok {
		noun = p.kind
	}
	if p.place == registry.PlaceSite {
		return noun + " " + p.id + " at " + s.block.Sites[p.at].Label
	}
	return noun + " " + p.id + " of " + s.boxSpecs[p.at].Label
}

// deriveSuppliers derives the suppliers from the scenario and the part
// list: one landlord per shared site, in file order; one isp per line
// model a scenario's part uses, in the models' order; one vendor per
// support contract model a box uses, in the models' order; then one isp
// per line model first used by a part installed during play, in
// installation order.
func (s *siteHardware) deriveSuppliers() {
	hw := s.hw
	hw.suppliers = nil
	for k, st := range s.block.Sites {
		if st.Landlord != nil {
			hw.suppliers = append(hw.suppliers, hwSupplier{kind: SupplierLandlord, id: SupplierLandlord + ":" + st.ID,
				label: st.Landlord.Label, clock: st.Landlord.Repair, site: k, model: -1})
		}
	}
	for m := range hw.models {
		for i := range hw.fixed {
			if p := &hw.parts[i]; p.kind == kindLine && p.model == m {
				s.addISP(m)
				break
			}
		}
	}
	for m := range hw.models {
		for _, b := range s.boxSpecs {
			if b.Hardware != nil && b.Hardware.Support == hw.models[m].ID && hw.models[m].Kind == kindSupport {
				hw.suppliers = append(hw.suppliers, hwSupplier{kind: SupplierVendor, id: SupplierVendor + ":" + hw.models[m].ID,
					label: provider(&hw.models[m].Model), clock: hw.models[m].Support.Response, site: -1, model: m})
				break
			}
		}
	}
	for i := hw.fixed; i < len(hw.parts); i++ {
		if hw.parts[i].kind == kindLine {
			s.addISP(hw.parts[i].model)
		}
	}
}

// addISP adds the isp of line model m, unless it has one.
func (s *siteHardware) addISP(m int) {
	if s.supplierOf(SupplierISP, m) >= 0 {
		return
	}
	model := &s.hw.models[m].Model
	s.hw.suppliers = append(s.hw.suppliers, hwSupplier{kind: SupplierISP, id: SupplierISP + ":" + model.ID,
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
func (s *siteHardware) supplierOf(kind string, m int) int {
	for k := range s.hw.suppliers {
		sp := &s.hw.suppliers[k]
		if sp.kind == kind && (kind == SupplierLandlord && sp.site == m || kind != SupplierLandlord && sp.model == m) {
			return k
		}
	}
	return -1
}

// partSupplier is part i's supplier, −1 for none: the landlord for a
// shared site's switch or line, else the isp for a line, else the vendor
// of the support contract of the part's box.
func (s *siteHardware) partSupplier(i int) int {
	p := &s.hw.parts[i]
	if p.place == registry.PlaceSite && (p.kind == kindSwitch || p.kind == kindLine) && s.block.Sites[p.at].Landlord != nil {
		return s.supplierOf(SupplierLandlord, p.at)
	}
	if p.kind == kindLine {
		return s.supplierOf(SupplierISP, p.model)
	}
	if p.place == registry.PlaceSite {
		return -1
	}
	b := s.boxSpecs[p.at]
	if b.Hardware == nil || b.Hardware.Support == "" {
		return -1
	}
	m, ok := s.hw.modelAt[b.Hardware.Support]
	if !ok {
		return -1
	}
	return s.supplierOf(SupplierVendor, m)
}

// Supplied tells whether part i has a supplier: what open_ticket's
// precondition reads.
func (g *Game) Supplied(i int) bool { return g.hardware.hw != nil && g.hardware.partSupplier(i) >= 0 }

// TicketOpen tells whether a ticket on part i is not closed yet, a known
// incident's included.
func (g *Game) TicketOpen(i int) bool { return g.hardware.ticketOpen(i) }

func (s *siteHardware) ticketOpen(i int) bool {
	if s.hw == nil {
		return false
	}
	for k := range s.hw.tickets {
		if t := &s.hw.tickets[k]; t.part == i && t.closed < 0 {
			return true
		}
	}
	return false
}

// ticketEnd is the end of supplier sp's clock started at tick from, on
// part i's site: in that site's business hours and offset.
func (s *siteHardware) ticketEnd(sp, i int, from int64) int64 {
	st := &s.block.Sites[s.targetSite(registry.TargetPart, i)]
	bh := hardware.BusinessHours{From: st.BusinessHours.From, To: st.BusinessHours.To, Offset: st.UTCOffset}
	return s.clock.TicksTo(s.hw.suppliers[sp].clock.End(s.clock.Instant(from), bh))
}

// SupplierRef names a supplier: its id, kind and label.
type SupplierRef struct {
	ID, Kind, Label string
}

// TicketTerms are what a ticket on part i opened at the tick the game is at
// would be: its supplier and the instant it is expected by; false for a
// part with no supplier.
func (g *Game) TicketTerms(i int) (SupplierRef, time.Time, bool) {
	return g.hardware.ticketTerms(i, g.tick)
}

func (s *siteHardware) ticketTerms(i int, t int64) (SupplierRef, time.Time, bool) {
	if s.hw == nil {
		return SupplierRef{}, time.Time{}, false
	}
	k := s.partSupplier(i)
	if k < 0 {
		return SupplierRef{}, time.Time{}, false
	}
	sp := &s.hw.suppliers[k]
	return SupplierRef{ID: sp.id, Kind: sp.kind, Label: sp.label}, s.clock.Instant(s.ticketEnd(k, i, t)), true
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
func (g *Game) Suppliers() []Supplier { return g.hardware.suppliers() }

func (s *siteHardware) suppliers() []Supplier {
	if s.hw == nil {
		return nil
	}
	hw := s.hw
	out := make([]Supplier, len(hw.suppliers))
	covers := make([][]bool, len(hw.suppliers))
	for k, sp := range hw.suppliers {
		out[k] = Supplier{SupplierRef: SupplierRef{ID: sp.id, Kind: sp.kind, Label: sp.label}, Clock: sp.clock,
			Sites: []string{}, Parts: []string{}}
		if sp.model >= 0 {
			out[k].Model = hw.models[sp.model].ID
		}
		covers[k] = make([]bool, len(s.block.Sites))
		if sp.site >= 0 {
			covers[k][sp.site] = true
		}
	}
	for i := range hw.parts {
		if k := s.partSupplier(i); k >= 0 {
			out[k].Parts = append(out[k].Parts, hw.parts[i].id)
			covers[k][s.targetSite(registry.TargetPart, i)] = true
		}
	}
	for k := range out {
		for site, ok := range covers[k] {
			if ok {
				out[k].Sites = append(out[k].Sites, s.block.Sites[site].ID)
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
func (g *Game) Tickets() []Ticket { return g.hardware.tickets() }

func (s *siteHardware) tickets() []Ticket {
	if s.hw == nil {
		return nil
	}
	out := make([]Ticket, len(s.hw.tickets))
	for n, t := range s.hw.tickets {
		out[n] = Ticket{ID: ticketID(n), Supplier: s.hw.suppliers[t.supplier].id, Part: s.hw.parts[t.part].id,
			About: ticketAbouts[t.about], Opened: t.opened, ExpectedBy: t.expected, Status: ticketStatuses[t.status],
			KnownIncidentAt: t.knownAt, Closed: t.closed}
	}
	return out
}

// ticketID is the id of the ticket of index n: ticket-<n+1>.
func ticketID(n int) string { return "ticket-" + strconv.Itoa(n+1) }

// OpenTicket opens the player's ticket on the part.
func (e *entryGame) OpenTicket(part int, about string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.openTicket(part, about, e.g.tick)
	e.g.afterSite(n)
}

// openTicket opens a ticket on part i with its supplier at tick t, expected
// by its clock's end; the listing offers it only on a part with a supplier
// and no ticket open.
func (s *siteHardware) openTicket(i int, about string, t int64) {
	sp := s.partSupplier(i)
	if sp < 0 || s.ticketOpen(i) {
		panic(fmt.Sprintf("sim: open_ticket on part %s, supplier %d", s.hw.parts[i].id, sp))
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
	hw := s.hw
	hw.tickets = append(hw.tickets, hwTicket{supplier: sp, part: i, about: uint8(code), opened: t,
		expected: s.ticketEnd(sp, i, t), status: ticketOpen, knownAt: -1, closed: -1})
	n := len(hw.tickets) - 1
	expected := registry.InstantText(s.clock.Instant(hw.tickets[n].expected))
	s.facts = append(s.facts, noticeFactOf(NoticeTicketOpened, Info,
		fmt.Sprintf("Repair ticket %s opened with %s for %s; expected by %s.", ticketID(n), hw.suppliers[sp].label, s.partLabel(i), expected),
		append(s.ticketFields(n), Field{Name: "expected_by", Value: expected})...))
}

// ticketFields are a ticket notice's fields: the ticket, its supplier's
// id, kind and label, the part and its label, and the status.
func (s *siteHardware) ticketFields(n int) []Field {
	t := &s.hw.tickets[n]
	sp := &s.hw.suppliers[t.supplier]
	return []Field{{Name: "ticket", Value: ticketID(n)}, {Name: "supplier", Value: sp.id}, {Name: "supplier_kind", Value: sp.kind}, {Name: "supplier_label", Value: sp.label},
		{Name: "part", Value: s.hw.parts[t.part].id}, {Name: "part_label", Value: s.partLabel(t.part)}, {Name: "status", Value: ticketStatuses[t.status]}}
}

// outageRunning tells whether a network outage is in progress at site k.
func (hw *hardwareState) outageRunning(k int) bool { return hw.sites[k].outageEnd >= 0 }

// ticketSite is ticket n's part's site.
func (s *siteHardware) ticketSite(n int) int {
	return s.targetSite(registry.TargetPart, s.hw.tickets[n].part)
}

// dueTickets appends the tickets with an instant at t, each with its index
// as its order: an open ticket's clock ending, a known incident's outage
// ending.
func dueTickets(s *siteHardware, t int64, q []entry) []entry {
	for n := range s.hw.tickets {
		if ticketNext(s, n) == t {
			q = append(q, entry{kind: entryTicket, seq: int64(n)})
		}
	}
	return q
}

// ticketNext is ticket n's pending instant, −1 for none: an open ticket's
// expected-by tick, a known incident's outage end.
func ticketNext(s *siteHardware, n int) int64 {
	switch t := &s.hw.tickets[n]; {
	case t.status == ticketOpen:
		return t.expected
	case t.status == ticketKnownIncident && t.closed < 0:
		return s.hw.sites[s.ticketSite(n)].outageEnd
	}
	return -1
}

// applyTicket applies ticket n's instant at t: at an open ticket's clock's
// end, a failed part is fixed and the ticket resolved, a working part
// during a network outage at its site makes the ISP's or the landlord's a
// known incident, any other closes it no_fault_found; a known incident
// closes once its outage has
// ended, the outages' ends applying first in the tick.
func applyTicket(s *siteHardware, t, n int64) {
	tk := &s.hw.tickets[n]
	switch {
	case tk.status == ticketOpen && tk.expected == t:
		s.ticketClockEnds(int(n), t)
	case tk.status == ticketKnownIncident && tk.closed < 0 && !s.hw.outageRunning(s.ticketSite(int(n))):
		tk.closed = t
		s.ticketClosed(int(n))
	}
}

// ticketClockEnds ends ticket n's clock at tick t.
func (s *siteHardware) ticketClockEnds(n int, t int64) {
	hw := s.hw
	tk := &hw.tickets[n]
	p := &hw.parts[tk.part]
	switch {
	case p.failed:
		if hw.suppliers[tk.supplier].kind == SupplierVendor {
			s.replacePart(tk.part, hw.models[p.model].ID, t, false)
		} else {
			s.restorePart(tk.part, t)
		}
		tk.status, tk.closed = ticketResolved, t
		s.ticketClosed(n)
	case hw.suppliers[tk.supplier].kind != SupplierVendor && s.hw.outageRunning(s.ticketSite(n)):
		tk.status, tk.knownAt = ticketKnownIncident, t
		site := s.block.Sites[s.ticketSite(n)].Label
		s.facts = append(s.facts, noticeFactOf(NoticeTicketUpdated, Info,
			fmt.Sprintf("Repair ticket %s for %s: known incident, a network outage at %s. It closes when the outage ends.",
				ticketID(n), s.partLabel(tk.part), site),
			s.ticketFields(n)...))
	default:
		tk.status, tk.closed = ticketNoFaultFound, t
		s.ticketClosed(n)
	}
}

// ticketClosed records ticket_resolved for ticket n, closed with its final
// status.
func (s *siteHardware) ticketClosed(n int) {
	tk := &s.hw.tickets[n]
	sp := &s.hw.suppliers[tk.supplier]
	head := fmt.Sprintf("Repair ticket %s for %s closed: ", ticketID(n), s.partLabel(tk.part))
	var text string
	switch tk.status {
	case ticketResolved:
		text = head + "fixed by " + sp.label + "."
	case ticketNoFaultFound:
		text = head + "no fault found. " + sp.label + " found it working."
	default:
		text = head + "the network outage at " + s.block.Sites[s.ticketSite(n)].Label + " has ended."
	}
	s.facts = append(s.facts, noticeFactOf(NoticeTicketResolved, Info, text, s.ticketFields(n)...))
}

func nextTickets(s *siteHardware) int64 {
	next := int64(-1)
	for n := range s.hw.tickets {
		if at := ticketNext(s, n); at >= 0 && (next < 0 || at < next) {
			next = at
		}
	}
	return next
}

// encodeTickets writes the tickets, length-prefixed, in opening order:
// per ticket its supplier's and its part's index, its about, its opening
// and expected-by ticks, its status, its known-incident tick and its
// closing tick (−1 for none).
func (s *siteHardware) encodeTickets(e *encoder) {
	e.Int(int64(len(s.hw.tickets)))
	for _, t := range s.hw.tickets {
		e.Int(int64(t.supplier))
		e.Int(int64(t.part))
		e.Byte(t.about)
		e.Int(t.opened)
		e.Int(t.expected)
		e.Byte(uint8(t.status))
		e.Int(t.knownAt)
		e.Int(t.closed)
	}
}

// ticketBytes is an encoded ticket's size: six integers and two bytes.
const ticketBytes = 6*8 + 2

// decodeTickets derives the suppliers again from the part list read, then
// reads what encodeTickets writes at tick now, refusing an index, a code or
// a tick out of range, and a second ticket not closed on one part.
func (s *siteHardware) decodeTickets(d *decoder, now int64) {
	hw := s.hw
	s.deriveSuppliers()
	hw.tickets = nil
	n := d.Count(ticketBytes)
	for range n {
		t := hwTicket{supplier: int(d.Int()), part: int(d.Int())}
		t.about = d.Enum(uint8(len(ticketAbouts)), "about")
		t.opened, t.expected = d.Int(), d.Int()
		t.status = ticketStatus(d.Enum(uint8(len(ticketStatuses)), "ticket status"))
		t.knownAt, t.closed = d.Int(), d.Int()
		if d.Err() != nil {
			return
		}
		if t.supplier < 0 || t.supplier >= len(hw.suppliers) || t.part < 0 || t.part >= len(hw.parts) || s.ticketOpen(t.part) && t.closed < 0 {
			d.Fail("ticket %d: supplier %d, part %d", len(hw.tickets)+1, t.supplier, t.part)
			return
		}
		if !s.ticketTicksValid(&t, now) {
			d.Fail("ticket %d: opened %d, expected %d, known incident %d, closed %d", len(hw.tickets)+1,
				t.opened, t.expected, t.knownAt, t.closed)
			return
		}
		hw.tickets = append(hw.tickets, t)
	}
}

// ticketTicksValid tells whether a decoded ticket's ticks agree with its
// status and the tick the game is at, now.
func (s *siteHardware) ticketTicksValid(t *hwTicket, now int64) bool {
	if t.opened < 0 || t.opened > now || t.expected <= t.opened {
		return false
	}
	switch t.status {
	case ticketOpen:
		return t.expected >= now && t.knownAt == -1 && t.closed == -1
	case ticketKnownIncident:
		if t.closed == -1 {
			return t.knownAt == t.expected && t.knownAt <= now && s.hw.outageRunning(s.targetSite(registry.TargetPart, t.part))
		}
		return t.knownAt == t.expected && t.closed > t.knownAt && t.closed <= now
	}
	return t.knownAt == -1 && t.closed == t.expected && t.closed <= now
}
