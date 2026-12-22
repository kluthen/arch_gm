package content

// @spec-link [[req_supplier_interface]]
// @spec-link [[rule_shared_premises_network_is_the_landlords]]

import "github.com/kluthen/arch_gm/internal/registry"

// openTicket is the action `open_ticket` (MS v0.4 §10, §12.2): a repair
// ticket with the part's supplier.
type openTicket struct{}

var _ registry.TicketAction = openTicket{}

// OpensTicket marks open_ticket as opening a repair ticket.
func (openTicket) OpensTicket() {}

// paramAbout is open_ticket's optional parameter, recorded on the ticket.
const paramAbout = "about"

// Available is false: open_ticket never targets a box.
func (openTicket) Available(bool) bool { return false }

// Apply is never called: open_ticket targets a part.
func (openTicket) Apply(registry.Game, int, registry.Block) {
	panic("content: open_ticket applied to a box")
}

// Targets is a part.
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[rule_listing_target_kind]]
func (openTicket) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetPart} }

// AvailableOn a part that has a supplier and no ticket open on it.
// @spec-link [[rule_open_ticket_action]]
func (openTicket) AvailableOn(v registry.HardwareView, _ registry.TargetKind, part int) bool {
	return v.Supplied(part) && !v.TicketOpen(part)
}

// ApplyOn opens the ticket, with about when it is given.
// @spec-link [[rule_open_ticket_action]]
// @spec-link [[api_hardware_action_entries]]
func (openTicket) ApplyOn(g registry.Game, _ registry.TargetKind, part int, p registry.Block) {
	g.OpenTicket(part, p[paramAbout].Text)
}

// @spec-link [[rule_open_ticket_action]]
func openTicketEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name: "open_ticket",
		Params: registry.Spec{
			{Name: paramAbout, Type: registry.Enum, Values: []string{"down", "slow", "other"},
				Doc: "What the player says is wrong, recorded on the ticket: down, slow or other; optional, with no effect on the outcome."},
		},
		Impl:  openTicket{},
		Words: registry.Words{Default: "Open a repair ticket on"},
		Doc: registry.Doc{
			Summary: "Open a repair ticket on a part with its supplier: the internet service provider for a line, the landlord " +
				"for a shared site's switch or line, the vendor for a part of a box under a support contract. At the supplier's " +
				"clock's end a failed part is fixed; a working one closes as no fault found, or as a known incident while a " +
				"network outage runs at its site, closing when the outage ends.",
			Teaches: "Some repairs are someone else's: the ticket costs nothing, but the wait runs on the supplier's clock, " +
				"in business hours.",
			WhenToUse: "List it in availability.actions in a scenario with an internet line, a shared site or a support contract.",
			TypicalValues: "about: down, slow or other, or left out. The wait is the supplier's clock: next business day is " +
				"{business, 9}, best effort {business, 27}.",
			PlayerSees: "An Open ticket action on each part a supplier covers while no ticket is open on it, naming the supplier, " +
				"the expected-by instant and its cost, 0.00, included; the ticket_opened notice, then ticket_resolved, " +
				"or ticket_updated for a known incident.",
		},
	}
}
