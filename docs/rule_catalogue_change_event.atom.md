---
id: rule_catalogue_change_event
status: DRAFT
priority: 2
type: RULE
tags: [v0.4, events, hardware, catalogue]
dependents:
  - [[specification_shop_state]]
layer: BUSINESS
version: 0.4
human_name: Event: a catalogue change
parents:
  - [[req_hardware_catalogue]]
  - [[rule_event_declares_felt_or_unnoticed]]
---

# Event: a catalogue change

## INTENT
Prices and stock move: a parts shortage starts and ends, a model comes to market.

## THE RULE / LOGIC
Event kind catalogue_change takes no target and declares expect unnoticed. Its parameters are model, a model id listed in the scenario, and at least one of price, lead_time, shop (the shop mark) and reason. At its timing it sets those fields on that model: a parts shortage starting (a higher price, a longer lead time, a model marked more with its reason) or ending. Orders already placed keep their price and their delivery instant. The validator judges it only on firing.

## TECHNICAL INTERFACE
Scenario event {kind: catalogue_change, timing, params: {model, and at least one of price, lead_time, shop, reason}, expect: unnoticed}; no target.

## EXPECTATION
- An order placed before a catalogue_change that raises the model's price keeps its price and delivery; an order placed after pays the new price.
- A catalogue_change with a target, or declared felt, is refused.
- A catalogue_change naming a model the scenario does not list, or setting none of price, lead_time, shop and reason, is refused.
