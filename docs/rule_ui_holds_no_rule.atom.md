---
id: rule_ui_holds_no_rule
status: STABLE
tags: [v0.2, v0.3, ui, availability]
type: RULE
version: 0.3
parents:
  - [[req_browser_ui]]
dependents:
  - [[entity_ui_game_store]]
  - [[module_ui_api_client]]
  - [[specification_ui_notice_wording]]
  - [[specification_ui_v03_formats]]
  - [[specification_ui_v03_store_slices]]
  - [[specification_ui_v04_store_slices]]
  - [[specification_ui_v05_durability_slices]]
  - [[specification_ui_v05_store_slices]]
layer: BUSINESS
priority: 2
human_name: The UI holds no game rule
---

# The UI holds no game rule

## INTENT
The UI can never drift from the engine, because it decides nothing the engine decides.

## THE RULE / LOGIC
Every figure, label, default, status, availability and condition the UI shows comes from the server; the UI computes nothing but layout and the wording of fields. It computes no game figure (it adds no prices up), evaluates no alert condition, words no offer effect, and never decides on its own that an action, a speed or an operation is available. A proportion drawn from two server amounts for display (a bar's length, a percentage rounded for display) is presentation, not a game figure; so is arithmetic on the server's instants for display (the time left before a deadline, a segment's local time from its UTC offset), which decides nothing: an offer's status alone says whether it is open. What it needs and the player view lacks is added to the server's view, not computed in the UI.

## TECHNICAL INTERFACE
The player view, the actions listing, the alerts and the stream, read as the server sends them.

## EXPECTATION
Every figure on screen equals a figure in the server's documents, or is a proportion drawn from two of them or a time drawn from the server's instants for display; no availability shown differs from the server's.
