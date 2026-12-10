---
id: rule_repair_ticket_statuses
status: DRAFT
dependents:
  - [[specification_suppliers_and_tickets_state]]
version: 0.4
priority: 2
type: RULE
parents:
  - [[req_supplier_interface]]
  - [[rule_open_ticket_action]]
layer: BUSINESS
human_name: Repair ticket statuses
tags: [v0.4, repairs, suppliers]
---

# Repair ticket statuses

## INTENT
A ticket says how it ended: fixed, nothing to fix, or the supplier's own incident.

## THE RULE / LOGIC
A ticket is open from its opening until its supplier's clock ends. At the clock's end: a failed part is fixed and the ticket is resolved; a part found working closes it as no_fault_found; an internet service provider's or a landlord's ticket on a part found working while a network outage is running at its site becomes known_incident, with known_incident_at, the instant it became one (notice ticket_updated); it closes when the outage ends, with ticket_resolved, its final status staying known_incident. A vendor's ticket on a part found working closes no_fault_found, an outage running or not. The status is an open string, so a later status is not a breaking change.

## TECHNICAL INTERFACE
Ticket status: an open string, known values open, resolved, no_fault_found, known_incident; notices ticket_updated (known_incident) and ticket_resolved with the status.

## EXPECTATION
- A ticket on a failed line resolves at its clock's end with the line restored, status resolved.
- A ticket on a working line, opened during a network outage that outlasts the clock, is known_incident at the clock's end and closes when the outage ends.
- A ticket on a working part with no outage running closes no_fault_found at the clock's end.
- A vendor's ticket on a working part closes no_fault_found at the clock's end, even during a network outage at its site.
