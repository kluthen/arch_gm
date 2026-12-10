---
id: domain_ui_design_tensions
status: STABLE
layer: BUSINESS
human_name: Tensions the UI settles
type: DOMAIN
version: 0.2
priority: 2
tags: [v0.2, ui, personas]
parents:
  - [[req_browser_ui]]
dependents: []
---

# Tensions the UI settles

## INTENT
Why the UI keeps some choices that look like they work against its users, so they are not reopened by accident.

## THE RULE / LOGIC
- A dark console look against a lit classroom's projector: the dark "control room" look is kept, and made legible when projected, rather than the choice reopened.
- Fast play against a class's interruptions: there is no pause; the drop to x1 on a firing alert is the safety net, and closing the browser leaves the game.
- Hidden information against the feeling of unfairness: hidden state stays hidden in the UI exactly as in the API; every term the UI shows is defined on screen, and hidden causes are explained after the game, by the post-mortem, never during it.

## TECHNICAL INTERFACE
Context for the UI's rules on projection, speed, leaving and visibility; no direct interface.

## EXPECTATION
No UI rule adds a pause, shows hidden state, or abandons the dark look without this atom being changed first.
