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
dependents: []
---

# Action: open a repair ticket

## INTENT
Some repairs are someone else's: the provider's line, the landlord's network, the vendor under a support contract.

## THE RULE / LOGIC
open_ticket targets an internet line, a part of the landlord's, or a part of a box under a support contract, and takes no parameters. It is available when no ticket is open on that target. The supplier fixes it on its clock: the internet service provider restores the line, the landlord their gear, the vendor replaces the part (part and labour included). A disk the vendor replaces leaves the array degraded until rebuild_array, as after a swap. A part found working is closed as no fault found.

## TECHNICAL INTERFACE
Action kind open_ticket, target a part id, params {}; notices ticket_opened and ticket_resolved (fixed, or no fault found).

## EXPECTATION
- A ticket on a failed line of a next-business-day model resolves 9 business hours later with the line restored.
- A ticket on a working part resolves as no fault found.
