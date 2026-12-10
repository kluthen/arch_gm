---
id: rule_availability_three_layers
status: STABLE
layer: BUSINESS
version: 0.3
dependents:
  - [[entity_actions_listing]]
  - [[module_availability]]
  - [[rule_availability_widened_by_offers]]
type: RULE
priority: 2
human_name: Available actions: engine, scenario, game state
tags: [v0.1, availability]
parents:
  - [[req_visibility_and_availability]]
---

# Available actions: engine, scenario, game state

## INTENT
The game master decides what a business can do, and the game state decides what it can do now.

## THE RULE / LOGIC
The actions offered are the intersection of three layers: the engine's action registry; the scenario's availability (availability.actions lists the action kinds this business can use, availability.sizes the sizes each box may be resized to; nothing is available unless listed); and each action's precondition on the current game state. Availability is game state, initialised from the scenario; during play an accepted offer may widen it (the action kinds and sizes its effects unlock), and nothing narrows it.

## TECHNICAL INTERFACE
Scenario block availability {actions, sizes}; the actions listing.

## EXPECTATION
An action kind neither the scenario lists nor an accepted offer unlocked is never offered, whatever the game state.
