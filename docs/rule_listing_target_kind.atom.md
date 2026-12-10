---
id: rule_listing_target_kind
status: DRAFT
layer: BUSINESS
human_name: The listing names each target's kind
tags: [v0.3, v0.4, offers, api, availability, repairs]
version: 0.4
priority: 2
parents:
  - [[req_hardware_repairs]]
  - [[req_offers]]
  - [[req_visibility_and_availability]]
dependents:
  - [[api_hardware_action_entries]]
  - [[api_hardware_listing_options]]
  - [[specification_offer_answer_actions]]
type: RULE
---

# The listing names each target's kind

## INTENT
A client can tell what an action's target is without guessing from its name.

## THE RULE / LOGIC
Each entry of the actions listing carries target_kind: box, offer, site or part.

## TECHNICAL INTERFACE
Listing entries {kind, target, target_kind, label, params}.

## EXPECTATION
Restart, resize and rebuild_array entries have target_kind box; accept_offer and decline_offer entries have target_kind offer; go_on_site and order_part entries have target_kind site; swap_part and open_ticket entries have target_kind part; install_part entries have target_kind box for a power supply and site for a switch, a UPS or a line.
