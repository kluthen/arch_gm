---
id: rule_order_part_action
status: DRAFT
dependents:
  - [[specification_spares_and_orders_state]]
type: RULE
version: 0.4
priority: 2
human_name: Action: order parts
tags: [v0.4, actions, repairs, hardware]
parents:
  - [[req_hardware_repairs]]
layer: BUSINESS
---

# Action: order parts

## INTENT
A part not on the shelf takes days to come.

## THE RULE / LOGIC
order_part targets a site, with parameters model (a model of a part kind marked shown in the shop, never a line or a contract, of a kind the site can hold) and count (1 to 10). It is available while the site's spares plus its orders in transit stay at most 20 per model. Its effect: price × count is booked at once, and the parts join the site's spares after the model's lead time.

## TECHNICAL INTERFACE
Action kind order_part, target a site id, params {model, count}; notice parts_delivered; ledger kind hardware_purchase.

## EXPECTATION
An order of two disks at 110.00 with a 3-day lead time books 220.00 at once and adds two spares three days later.
