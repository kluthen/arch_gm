---
id: specification_site_reachability
status: DRAFT
human_name: Reachability
layer: ARCHITECTURE
version: 0.4
parents:
  - [[rule_player_reaches_site_box]]
  - [[rule_site_box_serves_when_reachable]]
type: SPECIFICATION
priority: 2
tags: [v0.4, architecture, hardware, reachability, flow]
dependents: []
---

# Reachability

## INTENT
Which boxes serve, and which the player reaches, follows from the hardware state alone, and feeds the unchanged flow model.

## THE RULE / LOGIC
- A site's switch or line works when it has not failed and is powered (specification_site_power_state). internal(S): site S has no switch, or one of its switches works. online(S): internal(S), one of its lines works, and no network outage is in progress at S. The cloud is always online.
- Each box's serve flag: a box with no site (a cloud box) serves whenever it is up: a caller on a site cut off never takes it down. A site box on S serves when it is up (an up site box is powered) and every one of its callers reaches S: a box on the same site needs internal(S); any other caller (the segments, a cloud box, a box on another site) needs online(S). Only the callee's site is checked: every journey starts outside, so a request from a box on a site cut off never exists, the first box of that site on its journey being itself unreached.
- The flags are recomputed only when the hardware state changes (a part failing or replaced, power changing, an outage starting or ending; serve flags never depend on the player's location) and are read into flow.Input's Serves each tick; the flow package is unchanged.
- PlayerReaches(box): a box with no site, always; a site box on S, when the player is on S and internal(S), elsewhere and online(S), or on another site T and online(S) and online(T). The player's location is state (specification_player_location_state), read by PlayerReaches at each call.

## TECHNICAL INTERFACE
internal/sim/reach.go: internal(S), online(S), the boxes' serve flags and PlayerReaches; internal/sim/tick.go: flow.Input's Serves read from the flags.

## EXPECTATION
- Every combination of power, switch, line, outage and site in the rule has a test.
- With an office's only line failed, the server there fails every request while the database beside it still reaches it.
- An up server on a site whose line failed is not reached by a player elsewhere, and is once the player is on site.
