---
id: req_supplier_interface
status: DRAFT
layer: BUSINESS
version: 0.4
priority: 1
type: REQUIREMENT
human_name: The supplier interface
tags: [v0.4, repairs, suppliers, extension-point]
parents:
  - [[req_hardware_repairs]]
dependents:
  - [[rule_repair_ticket_statuses]]
  - [[rule_supplier_kinds]]
  - [[specification_ui_v04_screen_slots]]
  - [[specification_ui_v04_store_slices]]
  - [[specification_v04_view_documents]]
---

# The supplier interface

## INTENT
Some repairs are someone else's: the player opens and follows repair tickets with the company's suppliers in one simple place, the first form of what a cloud provider's support cases will build on.

## THE RULE / LOGIC
- A supplier is someone the company buys a service from and can open a repair ticket with. A repair ticket is the company's request to a supplier, never a customer's support ticket.
- The suppliers are derived from the scenario, with no block of their own, as rule_supplier_kinds states. A supplier is never removed.
- The player view shows the suppliers: each one's id, kind, label, the sites and parts it covers, its repair clock in the server's words ("within 9 business hours", "best effort, 3 business days") and, when its clock counts business hours, the business hours of each site it covers: a ticket's clock counts those of its part's site, so one figure for a supplier spanning sites would mislead.
- The player view shows every ticket of the game: id, supplier, part, about, opened (an instant), status, expected by (an instant, from the supplier's clock), known incident at (the instant it became a known incident, or none), closed (an instant, or none while open).
- A ticket is opened by the open_ticket action; the listing offers it on each part a supplier covers, naming the supplier and the expected-by instant.
- It is simple on purpose: no messages, priorities, escalation or cancellation. Later suppliers and their cases (a cloud provider's support cases and plans, a colocation's remote hands, third parties' status pages, SLA credit claims) extend it rather than replace it.

## TECHNICAL INTERFACE
The state document's suppliers[] {id, kind, label, covers (sites, parts), clock (server's words), the business hours of each covered site when the clock counts them} and tickets[] {id, supplier, part, about, opened, status, expected_by, known_incident_at, closed}; notices ticket_opened, ticket_updated and ticket_resolved.

## EXPECTATION
- Every ticket opened in a game stays in the tickets list to the end, with its status and its closing instant once closed.
- Every instant of a ticket comes from the server; a client computes none.
