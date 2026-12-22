---
id: rule_hardware_status_known_only_where_someone_looks
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.4
human_name: A part's status is known only where someone looks
tags: [v0.4, visibility, hardware]
dependents:
  - [[rule_hardware_rev_moves_on_known_change]]
  - [[rule_hardware_work_shown_on_box]]
  - [[specification_known_hardware_projection]]
  - [[specification_ui_v04_store_slices]]
priority: 2
parents:
  - [[req_hardware_player_view]]
---

# A part's status is known only where someone looks

## INTENT
If nobody watches the array, the second failure is the first anyone hears of it.

## THE RULE / LOGIC
A part's status, an array's state and a site's power are known when the site is attended (the player on it, or remote hands), or when the hardware_health sensor covers it and the player reaches it. What is not known is shown as not known (null), never as working; a client never fills it in. The actions listing never changes with a hidden failure; one that halts the player's rebuild is announced by rebuild_failed, and rebuild_array is listed again.

## TECHNICAL INTERFACE
status, state and power null in the player view.

## EXPECTATION
- On an unattended site without the sensor, a failed disk shows status null, never working or failed.
- With the player on site, the same disk shows failed.
