---
id: req_hardware_player_view
status: DRAFT
version: 0.4
priority: 1
human_name: What the player sees of sites and hardware
parents:
  - [[req_sites_and_hardware]]
  - [[req_visibility_and_availability]]
dependents:
  - [[rule_battery_ends_shown]]
  - [[rule_failure_curve_disclosure]]
  - [[rule_hardware_health_sensor]]
  - [[rule_hardware_notice_kinds]]
  - [[rule_hardware_rev_moves_on_known_change]]
  - [[rule_hardware_status_known_only_where_someone_looks]]
  - [[rule_hardware_work_shown_on_box]]
  - [[rule_part_shows_its_model_facts]]
  - [[rule_pending_swap_shown]]
  - [[specification_v04_view_documents]]
type: REQUIREMENT
layer: BUSINESS
tags: [v0.4, visibility, sites, hardware]
---

# What the player sees of sites and hardware

## INTENT
The player runs owned hardware on what its owner could really know: what they have, where it is, and the state of what someone is watching.

## THE RULE / LOGIC
Visible, beside everything visible before:
- sites: id, label, kind, local time and UTC offset, business hours, travel time and cost, remote hands and contractor (each with its cost) or none, and whether the site is attended (the player there, or remote hands);
- the player: the site they are on (or none), the site they are travelling to and when they arrive, the work waiting for their arrival (rule_pending_swap_shown), and where they started;
- the asset inventory, per site: each part (id, model, label, kind, the box it is in or none, installed, retires or none, its model's facts as rule_part_shows_its_model_facts states) and its status (working, failed, or not known); each site box's array (level, state or not known, the rebuild's progress and end when known); the site's power (on, battery, off, or not known) and, on battery, when the battery runs out (rule_battery_ends_shown); spares by model; orders (model, count, arriving);
- the hardware work in progress on a box, as rule_hardware_work_shown_on_box states;
- the shop, one per game: the models marked shown, with price, lead time, the kind's fields and the sites where each may be used; those marked more, with their reason; the sizes as rule_shop_lists_what_can_be_bought_now states; the failure curve when the game master discloses it;
- the suppliers and every repair ticket, as req_supplier_interface states;
- the owned hardware in the costs block, and the upcoming 30 days' service fees.
Every date (installed, retires, arriving, opened, expected by, closed, battery ends) is an instant given by the server. Hidden: every failure instant and unrecoverable-read-error draw, and why a box does not serve.

## TECHNICAL INTERFACE
The state document's sites[], player, inventory, shop; part {id, model, label, kind, box, installed, retires, status: working | failed | null, pending}; array {level, state, rebuild progress and end}; site power: on | battery | off | null, battery_ends; the box action kinds rebuild, reinstall and boot.

## EXPECTATION
- No player document carries a failure instant, a URE draw or the cause of a box not serving.
- Two games that differ only in an unseen failed part give the same player view.
