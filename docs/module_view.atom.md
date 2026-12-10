---
id: module_view
status: STABLE
type: MODULE
priority: 2
human_name: view: the player and omniscient views
parents:
  - [[req_player_view]]
  - [[req_visibility_and_availability]]
  - [[rule_absent_data_is_data]]
  - [[rule_observables_granted_by_sensors]]
  - [[rule_two_views]]
dependents: []
layer: ARCHITECTURE
version: 0.1
tags: [v0.1, architecture, visibility]
---

# view: the player and omniscient views

## INTENT
Every client sees the game through one projection, so the player view shows exactly what a player may know and the omniscient view everything, whichever client asks.

## THE RULE / LOGIC
- A View is player or omniscient. Parse(name) accepts exactly those two names, and an empty name is the player view. Whether a caller may have the omniscient view is decided above the view package (the server's modes, the command line's player-only mode), never in it.
- State(g *sim.Game, sc *scenario.Scenario, v View) builds the state document (entity_state_document) from the game's reads (api_game_reads) and the scenario alone, and changes nothing.
- Observables(g, v) lists the observables a view holds, in the game's order: for the player view those with a grant but a segment's business observables while that segment is not active (Game.InPlayerView), for the omniscient view all of them. The stream's hello and the history read this list.
- The player view hides: a segment not active, left out of the document's segments until it is activated; a box's state, except the player's own action in progress on it (its kind, the new size of a resize, the instant the box is due up); every omniscient-only observable; the events, their ticks and outcomes; the seed and the game master's notes; the omniscient part of the result. Two games whose states differ only in what it hides give the same player document, byte for byte.
- An alert condition is checked against the player view by the game's CheckCondition (specification_alert_conditions), whose player observables are exactly this view's list: a condition on a hidden observable is refused with unknown_observable.
- The document holds what the game itself holds. The journals (notices, ledger entries, the alert log, the action log), the 14-day history and the speed are the session's and the live driver's, each served by its own operation.

## TECHNICAL INTERFACE
internal/view/view.go: View, Player, Omniscient, Parse, State and the state document's types. internal/view/observables.go: Observables. view imports sim, scenario, registry and money, never session or anything above it.

## EXPECTATION
- The player document holds exactly the player observables and the player fields of entity_state_document, and no omniscient key.
- Two states differing only in hidden fields (a box's state with the same readings and no action of the player's on it, a satisfaction, a backlog, an event's tick) give the same player document, the same actions listing and the same alert evaluations.
- A condition on app.backlog is refused with unknown_observable.
