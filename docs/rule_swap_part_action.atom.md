---
id: rule_swap_part_action
status: DRAFT
type: RULE
priority: 2
human_name: Action: swap a part
layer: BUSINESS
version: 0.4
tags: [v0.4, actions, repairs, hardware]
parents:
  - [[req_hardware_repairs]]
  - [[rule_who_acts_on_a_repair]]
dependents:
  - [[specification_spares_and_orders_state]]
---

# Action: swap a part

## INTENT
A spare on the shelf turns a failure into a short repair.

## THE RULE / LOGIC
swap_part targets a part the player owns, with parameters model (a spare at the part's site, of the same kind; for a disk, at least as large) and by. It is available when such a spare exists and no swap of this part is in progress. Its effect: the spare replaces the part as a new generation, installed now, with a new failure draw. A power supply swap boots a box that was down for want of one. A disk swap leaves the array degraded (or lost) until a rebuild.

## TECHNICAL INTERFACE
Action kind swap_part, target a part id, params {model, by}; notice part_swapped.

## EXPECTATION
- Swapping a failed disk of a raid1 leaves the array degraded until rebuild_array.
- Swapping the only failed power supply of a down box boots it.
