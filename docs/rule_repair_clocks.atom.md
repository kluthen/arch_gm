---
id: rule_repair_clocks
status: DRAFT
tags: [v0.4, repairs, sites, calendar]
layer: BUSINESS
human_name: Repair clocks
parents:
  - [[req_hardware_repairs]]
dependents:
  - [[rule_open_ticket_action]]
  - [[rule_supplier_kinds]]
  - [[specification_suppliers_and_tickets_state]]
type: RULE
version: 0.4
priority: 2
---

# Repair clocks

## INTENT
A supplier answers in business hours, not the player's hours.

## THE RULE / LOGIC
A wait on a supplier is {clock, hours}: business counts the site's business hours, Monday to Friday, with no public holidays; always counts every hour. Next business day is {business, 9}. The landlord's clock (per site), the internet service provider's (per line model) and the vendor's (per support contract model) are set by the game master.

## TECHNICAL INTERFACE
{clock: business | always, hours}.

## EXPECTATION
A next-business-day ticket opened on a Friday at 17:00 local, with business hours 09:00 to 18:00, resolves on Monday at 17:00 local.
