---
id: req_parts_and_failures
status: DRAFT
type: REQUIREMENT
layer: BUSINESS
version: 0.4
priority: 1
human_name: Parts and their failures
parents:
  - [[req_sites_and_hardware]]
tags: [v0.4, hardware, failures]
dependents:
  - [[api_hardware_game_surface]]
  - [[rule_array_levels_and_states]]
  - [[rule_boxes_on_sites]]
  - [[rule_hardware_instants_order_in_a_tick]]
  - [[rule_part_failure_drawn_once_at_install]]
  - [[rule_part_failure_event]]
  - [[rule_site_box_states]]
  - [[specification_hardware_state_section]]
  - [[specification_sim_site_facts]]
  - [[specification_sim_site_front]]
---

# Parts and their failures

## INTENT
Hardware fails, and what a failed part does depends on its kind and on whether anything else covers for it.

## THE RULE / LOGIC
- Part kinds are a registry, each with its effect; array levels are another registry.
- disk, in a box's array: when failed, the array is degraded, or lost beyond its tolerance. psu, 1 or 2 in a box: the box goes down when every one of its power supplies has failed. switch, 0 to 2 on a site: every box on the site is unreachable when every switch has failed. isp_line, 0 to 2 on a site: the site is offline when every line has failed. ups, 0 or 1 on a site: nothing at once; the next power cut is not covered.
- The asset inventory is every installed part, per site: its id, model, kind, where it is installed (a box or the site), its install date, its expected retirement date (install date plus the model's life), and its status where known; plus the spares and the orders in transit with their expected dates. Repair tickets are not in it: they are in the supplier interface.
- A failure is never announced: nothing that happens to a box or a part unprompted produces a notice.

## TECHNICAL INTERFACE
Part kinds disk, psu, switch, isp_line, ups; array levels single, raid1, raid5; the asset inventory in the player view.

## EXPECTATION
- A server with two power supplies keeps serving when one fails, and goes down when the second fails.
- A site whose only switch fails leaves every box on it unreachable while they keep running.
