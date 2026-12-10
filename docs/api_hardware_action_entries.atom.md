---
id: api_hardware_action_entries
status: DRAFT
tags: [v0.4, architecture, hardware, actions, registry]
layer: ARCHITECTURE
priority: 2
version: 0.4
human_name: Hardware actions: their targets and their path to an effect
dependents: []
type: API
parents:
  - [[req_hardware_repairs]]
  - [[rule_listing_target_kind]]
  - [[rule_one_action_per_box_or_rule_per_tick]]
  - [[rule_who_acts_on_a_repair]]
---

# Hardware actions: their targets and their path to an effect

## INTENT
A hardware action goes from the player's request to its effect by one path, whoever the doer, so a swap by remote hands and a swap on arrival are the same swap at different ticks.

## THE RULE / LOGIC
- An action entry declares its target kind: box (restart, resize, rebuild_array, and install_part on a box), site (go_on_site, order_part, install_part on a site) or part (swap_part, open_ticket); offer answers keep their own path. An entry on a site or a part has the same two methods as a box entry, on its target's index (a site among the hardware block's sites, a part in the part list): Available, reading only what the player can see (the location and trip, spares, orders in transit, free places, pending swaps, open tickets, the shop, the site's doers; never a part's status), and Apply, in the queue phase of the tick the action is stamped with.
- The session finds a target by id alone in the listing (boxes, segments, parts and sites share one namespace), checks the parameters against the listed entry, and refuses a second action on the same target for the tick (already_pending), whatever its kind. An optional parameter may be left out: about on open_ticket; by, which then takes the listing's default doer.
- Apply of an action needing hands resolves its doer from by: self with the player on the target's site, remote_hands or contractor apply at once, at the tick, booking the doer's cost (ledger Intervention, for remote hands and the contractor; nothing for the player); self from afar starts a trip and joins its then (specification_player_location_state), and applies at the arrival tick through the same apply as by self on site. Applying at once means: a swap through Game.ReplacePart, an install through Game.InstallPart, the spare taken (specification_spares_and_orders_state), then the notice (part_swapped, part_installed).
- Actions with no doer apply at the tick: go_on_site starts a trip; order_part books the purchase and adds an order; install_part of a line books nothing and adds a line subscribed.
- A precondition that would read hidden state is never one: an outcome depending on it comes back as a notice (action_failed with its reason), the action accepted and logged.
- The actions are logged and replayed as before ({kind, target, params} at their tick); a then action is not logged again at arrival.

## TECHNICAL INTERFACE
internal/registry/engine.go: the action entry's target kind and its Available and Apply on a site or a part index; internal/session/act.go: targets other than boxes and offers, optional parameters, already_pending per target; internal/content/go_on_site.go, order_part.go, swap_part.go, install_part.go: the entries; internal/sim/location.go and internal/sim/orders.go: what Apply calls.

## EXPECTATION
- A swap by remote_hands applies at its stamped tick and books their cost; the same swap by self from afar applies at the arrival tick and books the travel cost at the stamped tick.
- A swap_part and an open_ticket on the same part in one tick: the second is refused with already_pending.
- A swap_part sent without by applies with the listing's default doer.
- A replayed save applies every hardware action at the same tick with the same effect.
