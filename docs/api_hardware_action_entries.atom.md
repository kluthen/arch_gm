---
id: api_hardware_action_entries
status: REVIEW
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
- An action entry declares its target kind: box (restart, resize, rebuild_array, and install_part on a box), site (go_on_site, order_part, install_part on a site) or part (swap_part, open_ticket); offer answers keep their own path. A hardware action (registry.HardwareAction: an action on a site or a part, or on a box with a precondition that reads the hardware) gives its target kinds (Targets) and two methods on its target's index (a box among the boxes, a site among the hardware block's sites, a part in the part list): AvailableOn, reading a HardwareView, only what the player can see (the player's site and trip, a trip accepted for the tick included; the spares less those held by accepted or waiting actions, the stock with orders in transit, free places, actions waiting for the arrival, whether a part has a supplier and an open ticket, the shop's marks, the site's doers; never a part's status), and ApplyOn, in the queue phase of the tick the action is stamped with or, by the player from afar, at the arrival; a box action's Available and Apply are never called on it. Markers name the rest: TripAction (go_on_site: its ApplyOn starts the trip, and an accepted one counts as under way at once); ModelAction (order_part, swap_part, install_part: the model choices on the target, each with its max count for an action with a count, and whether a model needs no hands, an internet line, its ApplyOn then given no by); TicketAction (open_ticket: the listing names the supplier, expected_by and cost). rebuild_array is an ArrayAction, a box action on site boxes only, whose Available is given whether the player's own rebuild or reinstall is in progress on the box in place of their restart or resize.
- The session finds a target by id alone in the listing (boxes, segments, parts and sites share one namespace), checks the parameters against the listed entry, and refuses a second action on the same target for the tick (already_pending), whatever its kind. An optional parameter may be left out: about on open_ticket, left out of the log; by, which then takes the listing's default doer, its first value. An enum's value must be one of the listed ids, and a count at most its model's max_count (invalid_params); a parameter the entry does not list is refused (invalid_params), and so is by on an install_part naming a line's model, on every site, whether or not the entry lists by for its other models.
- Apply of an action needing hands resolves its doer from by: self with the player on the target's site, remote_hands or contractor apply at once, at the tick, booking the doer's cost (ledger Intervention, for remote hands and the contractor; nothing for the player); self from afar starts a trip and joins its then (specification_player_location_state), and applies at the arrival tick through the same apply as by self on site. Applying at once means: a swap through Game.ReplacePart, an install through Game.InstallPart, the spare taken (specification_spares_and_orders_state), then the notice (part_swapped, part_installed).
- Actions with no doer apply at the tick: go_on_site starts a trip; order_part books the purchase and adds an order; install_part of a line books nothing and adds a line subscribed; open_ticket opens a ticket (specification_suppliers_and_tickets_state); rebuild_array starts a rebuild or a reinstall, or fails with action_failed. A hardware action gives no action_started notice; a reinstall is announced by action_started with its up_at.
- A precondition that would read hidden state is never one: an outcome depending on it comes back as a notice (action_failed with its reason), the action accepted and logged.
- The actions are logged and replayed as before ({kind, target, params} at their tick); a then action is not logged again at arrival.

## TECHNICAL INTERFACE
internal/registry/engine.go: HardwareAction (Targets, AvailableOn, ApplyOn), HardwareView, TripAction, ModelAction, TicketAction, ArrayAction, ModelFacts, ModelChoice, the ParamBy, ParamModel and ParamCount names and the doers, and the Game methods the entries call (GoOnSite, OrderPart, SwapPart, InstallSpare, SubscribeLine, OpenTicket, RebuildArray, ActionFailed); internal/session/act.go: targets other than boxes and offers, optional parameters, already_pending per target; internal/content/go_on_site.go, order_part.go, swap_part.go, install_part.go, open_ticket.go, rebuild_array.go: the entries; internal/sim/ports.go: the adapter; internal/sim/site/location.go, orders.go, tickets.go and rebuild.go: what ApplyOn calls.

## EXPECTATION
- A swap by remote_hands applies at its stamped tick and books their cost; the same swap by self from afar applies at the arrival tick and books the travel cost at the stamped tick.
- A swap_part and an open_ticket on the same part in one tick: the second is refused with already_pending.
- A swap_part sent without by applies with the listing's default doer.
- A replayed save applies every hardware action at the same tick with the same effect.
