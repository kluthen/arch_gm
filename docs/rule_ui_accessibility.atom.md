---
id: rule_ui_accessibility
status: STABLE
priority: 2
parents:
  - [[req_browser_ui]]
dependents: []
type: RULE
version: 0.2
human_name: The UI meets WCAG 2.2 level AA
tags: [v0.2, ui, accessibility]
layer: BUSINESS
---

# The UI meets WCAG 2.2 level AA

## INTENT
Every student can play, whatever they can see or however they use a computer.

## THE RULE / LOGIC
The UI meets WCAG 2.2 level AA: text and component contrast; every control usable by keyboard, with a visible focus; no state shown by colour alone; motion stopped when the system asks for reduced motion; labels for assistive technology on the map's boxes and gauges.

## TECHNICAL INTERFACE
Every screen of the UI.

## EXPECTATION
An automated accessibility scan of each screen finds no serious or critical issue; every control is reachable and usable by keyboard.
