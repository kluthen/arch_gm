---
id: rule_pending_swap_shown
status: DRAFT
type: RULE
human_name: Work waiting for the player's arrival shows on the trip and the part
parents:
  - [[req_hardware_player_view]]
  - [[rule_player_location]]
layer: BUSINESS
version: 0.4
priority: 2
tags: [v0.4, visibility, hardware, repairs]
dependents:
  - [[specification_ui_v04_screen_slots]]
  - [[specification_v04_view_documents]]
---

# Work waiting for the player's arrival shows on the trip and the part

## INTENT
A player who set off to repair a site sees what they will do on arrival, both on their trip and on the part they will replace.

## THE RULE / LOGIC
The hands-needing actions waiting for the player's arrival on a site (asked of the player from afar) show on the player's trip as then: each action, its target, and that it applies at the arrival, in the order they will apply. A swap among them also shows on the part it replaces as pending, with the same instant, the arrival. Once they apply, neither shows.

## TECHNICAL INTERFACE
The player view's player: then[] {action, target, at}; the part: pending {action, at}.

## EXPECTATION
- A swap_part of disk d1 by the player from afar: the trip shows then with swap_part, d1 and the arrival instant; d1 shows pending at the same instant.
- After the arrival and the swap, neither the trip nor the part shows it.
