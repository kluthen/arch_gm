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
  - [[rule_failure_curve_disclosure]]
  - [[rule_hardware_health_sensor]]
  - [[rule_hardware_notice_kinds]]
  - [[rule_hardware_rev_moves_on_known_change]]
  - [[rule_hardware_status_known_only_where_someone_looks]]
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
- the player: the site they are on (or none), the site they are travelling to and when they arrive;
- the asset inventory, per site: each part (id, model, label, kind, the box it is in or none, installed, retires or none) and its status (working, failed, or not known); each site box's array (level, state or not known, the rebuild's progress and end when known); the site's power (on, battery, off, or not known); spares by model; orders (model, count, arriving);
- the shop: the models marked shown, with price, lead time and the kind's fields; those marked more, with their reason; the failure curve when the game master discloses it;
- the suppliers and every repair ticket, as req_supplier_interface states;
- the upcoming 30 days' service fees.
Every date (installed, retires, arriving, opened, expected by, closed) is an instant given by the server. Hidden: every failure instant and unrecoverable-read-error draw, and why a box does not serve.

## TECHNICAL INTERFACE
The state document's sites[], player, inventory, shop; part {id, model, label, kind, box, installed, retires, status: working | failed | null}; array {level, state, rebuild progress and end}; site power: on | battery | off | null.

## EXPECTATION
- No player document carries a failure instant, a URE draw or the cause of a box not serving.
- Two games that differ only in an unseen failed part give the same player view.
