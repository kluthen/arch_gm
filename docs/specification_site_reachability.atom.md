---
id: specification_site_reachability
status: DRAFT
human_name: Reachability
layer: ARCHITECTURE
version: 0.5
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
- Each box's serve flag: a box with no site (a cloud box) serves whenever it is up: a caller on a site cut off never takes it down. A site box on S serves when it is up (an up site box is powered) and at least one of its callers reaches S, or it has none: a box on the same site needs internal(S); any other caller (a segment or a third party outside, a cloud box, a box on another site) needs online(S). Reach is per call: each call class of a tree has its own reach, the test applied to the call's own caller and callee, and a class whose call is not reached fails (it is not offered to the box) while the box's other classes are served. Only the callee's site is checked: every tree starts outside, so a request from a box on a site cut off never exists, the first box of that site on its tree being itself unreached.
- The flags are recomputed only when the hardware state changes (a part failing or replaced, power changing, an outage starting or ending; serve flags never depend on the player's location) and are read into flow.Input's Serves each tick (the site's replan sets its flags and moves its reach revision), and each call's reach into its class's Unreached flag, which traffic marks again when that revision moved (specification_sim_flow_marks); the flow reads both.
- PlayerReaches(box), answered by boxlife and asked by the site hardware once a minute through its Reacher: not while a cloud region's outage cuts the box off; then the hardware's say: a box with no site, always; a site box on S, when the player is on S and internal(S), elsewhere and online(S), or on another site T and online(S) and online(T). The player's location is state (specification_player_location_state), read at each call.

## TECHNICAL INTERFACE
internal/sim/site/reach.go: internal(S), online(S), each box's callers (OpenReach), the boxes' serve flags (Reached), each call's reach (CallReaches), the reach's revision (Reads.Rev), the Reacher interface and the site's PlayerReaches (the hardware's say); internal/sim/traffic/marks.go: the calls' reach marked on the classes when the revision moved; internal/sim/views.go: Game.PlayerReaches (boxlife's answer); internal/sim/boxlife: boxlife's PlayerReaches; internal/sim/tick.go: flow.Input's Serves read from the flags.

## EXPECTATION
- Every combination of power, switch, line, outage and site in the rule has a test.
- With an office's only line failed, the server there fails every request while the database beside it still reaches it.
- A site box with two callers, one of them cut off, serves the other's calls and fails the cut-off one's.
- An up server on a site whose line failed is not reached by a player elsewhere, and is once the player is on site.
