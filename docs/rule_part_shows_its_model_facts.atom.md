---
id: rule_part_shows_its_model_facts
status: DRAFT
tags: [v0.4, visibility, hardware]
parents:
  - [[req_hardware_player_view]]
dependents:
  - [[specification_ui_v04_screen_slots]]
  - [[specification_v04_view_documents]]
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
human_name: A part shows its model's facts
---

# A part shows its model's facts

## INTENT
The player reads what each part is, and what it costs, on the part itself, without looking it up in a shop that may no longer list its model.

## THE RULE / LOGIC
Each part in the asset inventory carries its model's facts, whatever the model's shop mark (shown, more or hidden): the model's label, its kind's fields (a disk's capacity and medium, a UPS's runtime, an internet line's class, provider and repair clock in words) and its price. For an internet line or a support contract the price is monthly: the fee that line or contract pays, its model's price when it was subscribed, so a later change of the model's price does not move it. A line on a shared site has none (null): the landlord's line is covered by the rent. The figures are the server's; a client derives none from the shop.

## TECHNICAL INTERFACE
The player view's inventory, per part: model, model_label, its kind's fields, price (a part bought once) or monthly (an internet line or a support contract; null for a line on a shared site).

## EXPECTATION
- A disk shows its model's label, capacity and medium and its price, even once its model is marked hidden in the shop.
- A line subscribed before a catalogue_change raised its model's price shows the monthly fee it pays, not the new price.
- A line on a shared site shows monthly null.
