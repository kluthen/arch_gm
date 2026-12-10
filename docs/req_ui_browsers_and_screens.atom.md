---
id: req_ui_browsers_and_screens
status: STABLE
type: REQUIREMENT
layer: BUSINESS
version: 0.2
priority: 2
human_name: Where the UI is used: browsers and screens
tags: [v0.2, ui, platforms]
dependents:
  - [[module_ui_words]]
  - [[specification_whole_game_ui_step]]
parents:
  - [[req_browser_ui]]
---

# Where the UI is used: browsers and screens

## INTENT
The UI works where students and teachers actually are: desktop browsers on laptops and projectors.

## THE RULE / LOGIC
- Browsers: current desktop Chrome, Edge, Firefox and Safari.
- Screens: usable from 1280×720 (a projector, a small laptop), designed for 1440×900 and 1920×1080.
- No phone or tablet layout, and no touch-first layout.
- Language: English only.

## TECHNICAL INTERFACE
The UI as served by archgm serve.

## EXPECTATION
The UI's flows work in current Chromium and Firefox, and the game screen is usable at 1280×720.
