---
id: specification_availability_state
status: DRAFT
parents:
  - [[rule_availability_widened_by_offers]]
  - [[rule_state_encoded_only_when_present]]
human_name: Availability as changing state
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
priority: 2
tags: [v0.3
---

# Availability as changing state

## INTENT
The scenario layer of availability becomes game state that only grows, read by the listing and the submission check from the game, while a scenario no offer can widen keeps reading it from the file.

## THE RULE / LOGIC
- The game holds its availability: the action kinds, in availability.actions' order, and per box its resize sizes, in availability.sizes' order. It starts as the scenario's block.
- An unlock_actions effect appends each kind not already listed, in the effect's order; an unlock_sizes effect appends to the box's list each size not already in it, in the effect's order. Nothing removes an entry.
- avail.List and the submission check read the game's availability, not the scenario's; more_locked is computed against it. A precondition still reads only what the player sees.
- Encoding: an optional section availability, present when the scenario has an unlock_actions or unlock_sizes effect, registered after the offers section: the actions' count and each kind's index in the action registry's order, then per box in scenario order its sizes' count and each size's index in the catalogue. Decoding's consistency pass (specification_offer_state) checks it equals the scenario's block widened by the accepted offers' unlock effects in acceptance order.
- A scenario without an unlock effect has no such section; its availability is the file's, as before.

## TECHNICAL INTERFACE
internal/sim/offers.go or a new internal/sim/availability.go: Game.Availability(); internal/avail/avail.go: List reads it; internal/sim/encode.go: the section's registration.

## EXPECTATION
- After an accepted offer unlocks a size, resize to it appears in the listing at the next tick the game is at; before, it did not.
- A replay of a game in which an offer unlocked an action reproduces the same listings tick by tick.
- A scenario without an unlock effect encodes byte for byte as before.
