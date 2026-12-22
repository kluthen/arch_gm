---
id: specification_suppliers_and_tickets_state
status: REVIEW
tags: [v0.4, architecture, hardware, suppliers, state-encoding]
dependents: []
parents:
  - [[rule_open_ticket_action]]
  - [[rule_repair_clocks]]
  - [[rule_repair_ticket_statuses]]
  - [[rule_supplier_kinds]]
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
version: 0.4
human_name: Suppliers derived
---

# Suppliers derived

## INTENT
Who the company's suppliers are follows from the scenario alone, and every ticket's course is state, so a ticket resolves at the same instant in play, in replay and after a restore.

## THE RULE / LOGIC
- The suppliers are derived by sim.New from the scenario's hardware block, never encoded, in this order: one landlord per shared site (sites in file order), one isp per line model in use (models in the block's order), one vendor per support contract model in use (the block's order). Each holds its kind (a supplier kind registry entry's name), its id (its kind, a colon, then its shared site's id or its model's id), its label (the landlord's label, or the model's provider, its label by default), its model (an isp's line model or a vendor's support contract model; none for a landlord), what it covers (the shared site and its switches and lines; the lines of the model; every part of the boxes the contract covers) and its clock ({clock, hours}). A line model is in use when a line of it is in the part list: one first installed in play adds its isp after the others, in installation order. A supplier is never removed; the list is derived again from the part list at restore.
- A part's label for the player (a notice's part_label): its kind's noun and its id, then " at " and its site's label or " of " and its box's label ("Internet line line1 at The office", "Disk d1 of App server").
- A part's supplier: the landlord for a shared site's switch or line, else the isp for a line, else the vendor of a contract covering the part's box; none otherwise (open_ticket not offered).
- A clock's end: internal/hardware/clock.go adds a {clock, hours} wait to an instant: always adds the hours; business counts only the business hours of the part's site, Monday to Friday, in that site's local time (its UTC offset), no public holidays. The listing's expected_by and a ticket's are that end from the tick the ticket is opened.
- A ticket: its id ticket-<n>, n from 1 in opening order; its supplier (an index in the derived list), its part (an index in the part list), its about (none, down, slow or other), its opened tick, its expected-by tick, its status (open, resolved, no_fault_found, known_incident), its known-incident tick (or none) and its closed tick (or none). Opening one schedules a hardware instant of the kind ticket resolutions at its expected-by tick.
- At that instant: a failed part is restored (the isp's line and the landlord's gear through Game.RestorePart; a vendor's part replaced through Game.ReplacePart, a disk left not in sync) and the ticket closes resolved; an isp's or a landlord's ticket on a working part with a network outage in progress at its site becomes known_incident with its known-incident tick (notice ticket_updated), closed by the outage's end in the same tick, after the outage ends (notice ticket_resolved, status known_incident); otherwise, a vendor's ticket on a working part included, it closes no_fault_found. An outage ending on the clock's end tick has ended by then (the outages' ends apply first in the tick), so the ticket closes no_fault_found. A known incident counts as open: no second ticket is offered on its part. A ticket keeps the supplier it was opened with, whatever its part's model becomes. Every ticket stays in the list to the game's end.
- Encoded inside the hardware section, after the lines subscribed (specification_spares_and_orders_state) and the rebuilds and reinstalls (specification_hardware_state_section): the tickets, a length-prefixed list in opening order.

## TECHNICAL INTERFACE
internal/hardware/clock.go: the clock's end from an instant, a site's hours and offset; internal/sim/site/tickets.go: the derived suppliers, the tickets, their instants, the part labels and their part of the hardware section; Game.Suppliers(), Game.Tickets() and Game.TicketTerms(part) for the view and the listing; internal/content/open_ticket.go: the entry; the supplier kind registry (specification_hardware_kind_registries).

## EXPECTATION
- A ticket opened Friday 17:00 local on a {business, 9} clock with hours 09:00 to 18:00 is expected by Monday 17:00 local; an {always, 9} ticket opened then is expected by Saturday 02:00 local.
- A scenario with one shared site, two offices using one line model and one support contract model derives exactly three suppliers, in the order landlord, isp, vendor.
- A ticket on a working line opened during a network outage that outlasts its clock is known_incident at the clock's end and closes at the outage's end.
- A game restored from its encoding with an open ticket resolves it at the same tick.
