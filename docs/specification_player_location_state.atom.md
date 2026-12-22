---
id: specification_player_location_state
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
human_name: The player's location in the state
parents:
  - [[rule_go_on_site_action]]
  - [[rule_player_location]]
  - [[rule_wait_returns_on_arrival]]
  - [[rule_who_acts_on_a_repair]]
priority: 2
version: 0.4
tags: [v0.4, architecture, hardware, player-location, state-encoding]
dependents: []
---

# The player's location in the state

## INTENT
Where the player is, and what waits for their arrival, is game state: encoded, replayed, and read by reach, availability and the wait.

## THE RULE / LOGIC
- The game holds the player's location: a site (its index among the hardware block's sites) or elsewhere; and at most one trip: its destination site, its start tick and its arrival tick, and its then, the hands-needing actions accepted with by self from afar that apply on arrival, in acceptance order (each its kind, its target, its parameters as checked). It starts from the scenario's player_at, with no trip.
- go_on_site, or an action by self while the player is neither on the target's site nor travelling to it, starts a trip: the location becomes elsewhere at once, the site's travel cost is booked (ledger Travel), and the arrival is a hardware instant of the kind arrivals (specification_hardware_instants_queue) at the start tick plus the site's travel time. An action by self while the player is travelling to the target's site joins that trip's then and books nothing; by self is never offered toward another site while a trip is under way, a trip never being redirected. go_on_site adds nothing to then. An accepted trip counts as under way from its acceptance: what a precondition reads of the player's site and trip includes a trip accepted for the tick and not yet applied, so no second trip is accepted in the same tick. A hardware action gives no action_started notice.
- At the arrival tick, in the arrivals rank: the location becomes the destination, the trip ends, arrived_on_site is noticed, then each then action applies at once with by self, in acceptance order, as if accepted with the player on site; the player stays on the site until another trip starts. Nothing else moves the player.
- The game keeps the tick of the last arrival (none before the first), read by the wait's reason arrived (arrived when it is at or after since). A batch of ticks asked to stop on arrivals (StopOn.Arrival, the live driver's wait) stops after the arrival's tick with the reason arrived when nothing else stopped it; the speed is not changed.
- Reach reads the location: PlayerReaches (specification_site_reachability) uses it in place of player_at, and the player's reach (no data, remote actions) follows every change of location; the boxes' serve flags never depend on it. An attended site is one the player is on, or one with remote hands.
- Encoded inside the hardware section (specification_hardware_state_section), first of wave 3's state, after the shop: the location (a site index, or the encoding's none), then the trip: present or not, and when present its destination, start tick, arrival tick, and its then as a length-prefixed list of actions (each its kind, its target's kind and index, and per parameter in its specification's order whether it is given and, when it is, its canonical text); then the tick of the last arrival (the encoding's none for none). A game without a hardware block has no location and encodes nothing for it.

## TECHNICAL INTERFACE
internal/sim/site/location.go: the location, the trip, its then, the arrival instant and their part of the hardware section; internal/sim/boxlife/boxlife.go and internal/sim/site/reach.go: PlayerReaches reads the location; internal/live/wait.go: the reason arrived from the last arrival tick; internal/sim/tick.go: StopOn.Arrival and the stop reason arrived; internal/registry/engine.go: TripAction, and HardwareView's PlayerSite and Trip; internal/content/go_on_site.go: the go_on_site entry.

## EXPECTATION
- A go_on_site on a site with a 40-minute travel time books its travel cost at the accepting tick and puts the player on the site 2,400 ticks later, with arrived_on_site, the location elsewhere in between.
- A swap by self from afar applies at the arrival tick, after arrived_on_site, and the player is then on the site.
- A game restored from its encoding mid-trip arrives at the same tick and applies the same then.
- A scenario without a hardware block encodes byte for byte as before.
