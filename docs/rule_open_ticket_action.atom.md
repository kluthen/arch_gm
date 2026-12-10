---
id: rule_open_ticket_action
status: DRAFT
priority: 2
human_name: Action: open a repair ticket
tags: [v0.4, actions, repairs]
type: RULE
layer: BUSINESS
version: 0.4
parents:
  - [[req_hardware_repairs]]
  - [[rule_repair_clocks]]
dependents:
  - [[rule_repair_ticket_statuses]]
  - [[specification_suppliers_and_tickets_state]]
---

# Action: open a repair ticket

## INTENT
Some repairs are someone else's: the provider's line, the landlord's network, the vendor under a support contract.

## THE RULE / LOGIC
open_ticket targets an internet line, a part of the landlord's, or a part of a box under a support contract, with one optional parameter, about (down, slow or other), recorded on the ticket with no effect on its outcome. It is available when no ticket is open on that target; the listing names the part's supplier and the expected-by instant. The listing gives its cost as 0.00, noted included: the line's and the contract's fees, and the landlord's rent, cover tickets; it declares about as an optional enum. It opens a repair ticket with the part's supplier, resolved on the supplier's clock: the internet service provider restores the line, the landlord their gear, the vendor replaces the part (part and labour included). A disk the vendor replaces leaves the array degraded until rebuild_array, as after a swap. How the ticket ends is as rule_repair_ticket_statuses states.

## TECHNICAL INTERFACE
Action kind open_ticket, target a part id, params {about?: down | slow | other}; notices ticket_opened and ticket_resolved (with the status); the ticket in the supplier interface.

## EXPECTATION
- A ticket on a failed line of a next-business-day model resolves 9 business hours later with the line restored.
- A ticket opened with about slow on a failed line resolves exactly as one opened without about.
