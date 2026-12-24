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
- State(g *sim.Game, sc *scenario.Scenario, v View) builds the state document (entity_state_document), its v0.3 parts included (specification_v03_view_documents: segments and accounts, offers, receivables, upcoming, objectives' modes, the omniscient additions) and its v0.4 parts (specification_v04_view_documents: sites, the player's place, the inventory, the shop, suppliers and tickets, service fees, the omniscient hardware), from the game's reads (api_game_reads, the hardware accessors) and the scenario alone, and changes nothing. The player view reads Game.Value; the omniscient view reads Game.OmniscientValue, and every site's hardware from the hardware state, never from the observables. ScenarioObjectives, ScenarioSegments and ScenarioSites give the scenarios listing its objectives with their modes, its segments and accounts present at the start, and, with a hardware block, its sites and the site the player starts on.
- Observables(g, v) lists the observables a view holds now, in the game's order: for the player view those something monitors now, the game or a sensor, a segment's business observables left out while that segment is not active (Game.InPlayerView), for the omniscient view all of them. Streamed(g, v) lists those a view holds or may hold: for the player view every granted name, an inactive segment's included; for the omniscient view all of them. The stream's hello reads Streamed; the player's history covers the same names, prepared by the session from the game's table.
- The player view hides: a segment not active, left out of the document's segments until it is activated; a box's state, except the action in progress the view shows on it (the player's own, or on a site box the rebuild, reinstall or boot of rule_hardware_work_shown_on_box: its kind, the new size of a resize, the instant the box is due up); a site's hardware state where the site is not known; a dead box's cause; a part model or a size the shop marks hidden; a catalogue size an offer's unlock_sizes adds, until some box has it as its size or in its resize list; every omniscient-only observable; the events, their ticks and outcomes; the seed and the game master's notes; the omniscient part of the result. Two games whose states differ only in what it hides give the same player document, byte for byte.
- An alert condition is checked against the player view by the game's CheckCondition (specification_alert_conditions), whose player observables are exactly this view's list: a condition on a hidden observable is refused with unknown_observable.
- The document holds what the game itself holds. The journals (notices, ledger entries, the alert log, the action log), the 14-day history and the speed are the session's and the live driver's, each served by its own operation.

## TECHNICAL INTERFACE
internal/view/view.go: View, Player, Omniscient, Parse, State and the state document's types. internal/view/hardware.go: the v0.4 hardware parts. internal/view/scenario.go: ScenarioObjectives, ScenarioSegments, ScenarioSites. internal/view/notices.go: the notice kinds' fields, which view derives from the registry set's notice-kind entries (internal/content/notice_kinds.go declares them), NoticeKindsOf(set). internal/view/observables.go: Observables, Streamed. view imports sim, scenario, registry and money, never session or anything above it.

## EXPECTATION
- The player document holds exactly the player observables and the player fields of entity_state_document, and no omniscient key.
- Two states differing only in hidden fields (a box's state with the same readings and no action of the player's on it, a satisfaction, a backlog, an event's tick) give the same player document, the same actions listing and the same alert evaluations.
- A condition on app.backlog is refused with unknown_observable.
