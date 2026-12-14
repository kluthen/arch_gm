---
id: req_hardware_repairs
status: DRAFT
parents:
  - [[req_sites_and_hardware]]
type: REQUIREMENT
version: 0.4
priority: 1
dependents:
  - [[api_hardware_action_entries]]
  - [[api_hardware_listing_options]]
  - [[req_supplier_interface]]
  - [[rule_bringing_a_box_back]]
  - [[rule_go_on_site_action]]
  - [[rule_install_part_action]]
  - [[rule_listing_target_kind]]
  - [[rule_open_ticket_action]]
  - [[rule_order_part_action]]
  - [[rule_player_location]]
  - [[rule_rebuild_array_action]]
  - [[rule_repair_clocks]]
  - [[rule_restart_on_a_site_box]]
  - [[rule_restore_and_rebuild_exclusive]]
  - [[rule_server_image]]
  - [[rule_swap_part_action]]
  - [[rule_who_acts_on_a_repair]]
layer: BUSINESS
human_name: Repairs
tags: [v0.4, repairs, hardware]
---

# Repairs

## INTENT
Repair time is the real cost of owning hardware: a spare is immediate, a support contract answers the next business day, an order takes days.

## THE RULE / LOGIC
- The player repairs by going on site, ordering parts, swapping a part, installing a part, rebuilding an array and opening a repair ticket; each is an action, made available per scenario through availability.actions, and each new action targets a site, a part or, for an install, a box.
- Protection can be bought during play: a second power supply, a UPS, a second switch or internet line, installed from the spares (a line by subscription). An array's RAID level is the game master's, fixed for the game.
- Repair tickets go to the company's suppliers through the supplier interface.
- A precondition depends only on what the player can see: no listing change reveals a failure, and outcomes that depend on hidden state come back as notices.
- One action per target (a box, a site, a part, or an offer) per tick, with the existing refusal codes.

## TECHNICAL INTERFACE
Action kinds go_on_site, order_part, swap_part, install_part, rebuild_array, open_ticket; the listing's target_kind site and part.

## EXPECTATION
- The actions listing is identical whether a part has failed or not, as long as the player cannot see its status.
