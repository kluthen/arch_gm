---
id: specification_v04_view_documents
status: REVIEW
tags: [v0.4, visibility, api, stream, hardware]
dependents:
  - [[specification_ui_v04_store_slices]]
layer: ARCHITECTURE
parents:
  - [[req_hardware_player_view]]
  - [[req_player_view]]
  - [[req_state_stream]]
  - [[req_supplier_interface]]
  - [[rule_battery_ends_shown]]
  - [[rule_end_of_game_result]]
  - [[rule_hardware_notice_kinds]]
  - [[rule_hardware_rev_moves_on_known_change]]
  - [[rule_hardware_work_shown_on_box]]
  - [[rule_omniscient_box_cause]]
  - [[rule_part_shows_its_model_facts]]
  - [[rule_pending_swap_shown]]
  - [[rule_player_view_costs_block]]
  - [[rule_scenarios_listing]]
  - [[rule_segment_customers_at_start_shown]]
  - [[rule_shop_lists_what_can_be_bought_now]]
  - [[rule_two_views]]
type: SPECIFICATION
version: 0.4
priority: 2
human_name: The player view's v0.4 fields
---

# The player view's v0.4 fields

## INTENT
Everything the player may know of sites and hardware reaches the API, the stream and the command line under names fixed before the UI is built, so the UI and the golden streams read them and never derive, and a game without hardware is untouched.

## THE RULE / LOGIC
- The view (internal/view) builds every v0.4 field from the game's reads (internal/sim's hardware accessors: the known-state projection, KnownSite, Attended, Location, ShownAction, Parts, PartPlace, PartLabel, PartFee, ArrayState, SitePower, Shelf, Deliveries, Shop, FailureCurve, ServiceFees, Suppliers, Tickets, RebuildHit, BoxCause, Upcoming) and the scenario alone; api stays 1; every addition is a new key or a new array element, never a renamed or retyped one. The hardware keys are optional keys: present with a hardware block, left out without one, so a game without one keeps its state, listing, result and frames byte for byte.
- State, player view, with a hardware block, after the v0.3 keys:
  - sites[], in scenario order: id, label, kind (an open string: office, shared), utc_offset, local_time (the instant in the site's offset), business_hours {from, to} (local HH:MM, Monday to Friday), travel {time (seconds), cost}, remote_hands {cost} or null, contractor {cost} or null, attended (bool), known (bool: attended, or covered by the hardware_health sensor and reached).
  - player: site (a site id or null), travelling (a site id or null), arriving (an instant or null), then[] (each waiting action: action, target, at, the arrival instant), started_at (a site id or null).
  - inventory[], one per site in scenario order: site; parts[] in the game's part order, each id, model, model_label, label (the part label), kind, its kind's fields (a disk's capacity_gb and medium; a UPS's runtime in seconds; a line's class, provider and repair, its repair clock in words), then price, the shop's price now, for a part bought once, or monthly, for a line only, the fee it pays, null for a line on a shared site (a support contract is no inventory part: it shows as a service fee row); box (a box id or null), installed, retires (or null), status (working, failed, or null where not known), pending {action, at} or null, and failure_curve where disclosed; arrays[] per site box: box, level, state (ok, degraded, rebuilding, lost, or null where not known), rebuild {progress (a whole percent, from the rebuild_array's tick in the action log, set by the session), ends} or null (where known); power (on, battery, off, or null where not known), battery_ends (an instant, only on battery where known, else null); spares[] {model, model_label, count}; orders[] {model, model_label, count, arriving}: the parts ordered in transit in placing order, then the lines subscribed not yet installed, count 1, in subscribing order.
  - failure_curve, on each part and each shop model when the scenario discloses failure_curve: {unit (afr, a percent a year, or per_year, outages a year), bands[] {from (an age in seconds), rate}}, the model's curve for the scenario's preset; left out otherwise.
  - shop {models[], sizes[]}: models in the scenario's order, those marked hidden left out of the player view's (the omniscient view lists them), each id, label, kind, its kind's fields (a support contract's provider and response, its response clock in words), price, lead_time (seconds; left out for a model without one), mark (shown, more, or hidden in the omniscient view), reason (with more), sites[] (where it may be ordered or installed), failure_curve where disclosed; sizes: the player's catalogue's sizes, each size object with its mark and its reason (with more); a size marked hidden or one an unaccepted unlock_sizes adds is out of the player's catalogue, and so of the shop, until a box has it as its size or in its resize list. The v0.1 catalogue key keeps its meaning.
  - suppliers[] {id (its kind, a colon, what it is one per), kind, label, covers {sites[], parts[]}, clock (the server's words: "within 9 business hours", "within 4 hours", "best effort, 3 business days" for a consumer line's ISP), business_hours[] {site, from, to} for each covered site, only when the clock counts business hours, left out for an always clock}; tickets[] {id, supplier, part, part_label, about (down, slow, other, or null when none), opened, status (open, resolved, no_fault_found, known_incident; an open string), expected_by, known_incident_at (or null), closed (or null)}; both [] until there are any, both kept for the whole game.
  - boxes[].action takes the kinds rebuild, reinstall and boot from Game.ShownAction, with up_at, started_tick (the work's start: the rebuild_array's tick for a rebuild or a reinstall, set by the session from the action log; the tick the box began restarting for a boot) and done_tick; kind stays a string.
  - costs.boxes[] adds owned: true on a site box, its price_per_month 0.00; costs.service_fees[] {subject (the line's or contract's id), label (the fee label naming its site or its box), amount} per internet line and support contract paid for, none for a line on a shared site, present only with a hardware block; total_per_month counts them. upcoming[] rows of kind service_fee as Upcoming gives them.
  - segments[] carry customers_start; customer_count objectives of and floor.
  - objectives name what they judge without an id: a push_prospects_lost_at_most objective carries segment, its push's target segment; an account_renews objective carries account_label, its account's label from the scenario, whether the account is held or not yet. Every scenario has them, hardware or not; the state's objectives and the scenarios listing's carry them through one struct both embed, as they carry their mode.
- Omniscient view: the same keys, with every site's part statuses, arrays and power read from the hardware state, never from the observables; and omniscient.hardware: parts[] {id, status, next_failure (an instant or null)}; rebuilds[] {box, ure_hit}, per site box with a rebuild in progress, whether the unrecoverable-read-error draw made at its start hit; boxes[] {id, cause (crash, part, power, unreachable, array_lost; null when the box serves)} from Game.BoxCause. The omniscient object's v0.1 boxes are unchanged. The omniscient view and the omniscient stream read Game.OmniscientValue wherever the player's read Game.Value; a site the sensor does not cover has no hardware observable in either view or stream.
- Actions listing: per by value delay (seconds) and cost, per model price and lead time, a part's entry labelled with the part's label, open_ticket's supplier, expected_by, cost 0.00, cost_note included and about's values {id} (api_hardware_listing_options).
- Scenarios listing: segments[].customers_start; objectives' segment and account_label, as the state's; with a hardware block, sites[] {id, label, kind, travel {time, cost}, remote_hands {cost} or null, contractor {cost} or null} and player_at (a site id, or null for elsewhere), both left out without one.
- Result: hardware_costs {purchases, travel, interventions, service_fees}, absent without a hardware block.
- Stream: each frame of a game with a hardware block carries hardware_rev (Game.HardwareRev, through Session.HardwareRev), the same in both views; a game without one carries none. A rebuild_array's action message carries the rebuild or reinstall it started, with its up_at. Every v0.4 notice kind's fields are declared in the API and stream schemas: arrived_on_site, parts_delivered, part_swapped, part_installed, line_installed, rebuild_started, rebuild_finished, rebuild_failed, reinstall_finished, action_failed, ticket_opened, ticket_updated, ticket_resolved, and action_started's action reinstall with up_at.
- Open strings in the schema: a part's status, a site's power, an array's state, a site's kind, a box action's kind, a ticket's status.
- The command line prints, in text, the sites, the player, the inventory, the shop, the suppliers and tickets and the service fees from these documents; its --json gives them as they are.

## TECHNICAL INTERFACE
internal/sim/hardware_view.go: the hardware accessors the view reads; internal/view/hardware.go, view.go, scenario.go, notices.go: the documents' v0.4 parts; internal/session/session.go, observe.go: a rebuild's start and progress, the views' readings, HardwareRev; internal/httpapi/scenarios.go, schema.go: the listing and the API schema (schema/api-v1.schema.json regenerated); internal/stream/messages.go, frames.go, schema.go: hardware_rev and the omniscient readings (schema/stream-v1.schema.json regenerated); web/src/api/types.gen.ts regenerated; internal/cli/game.go, author_state.go: their text.

## EXPECTATION
- ui-hardware's player view carries every field above; a shared site's line has monthly null and no service fee row.
- A scenario without a hardware block gives the same state, listing, result and frames as before, byte for byte (the golden streams).
- The omniscient view shows a dead box's cause, the player view none; with the player away and a site offline, the omniscient view and stream keep a site box's readings where the player view has no data.
- A site the sensor does not cover has no hardware_health observable in the omniscient frames, its parts' statuses still in the omniscient view.
- A rebuild in progress shows on its box with the rebuild_array's tick as its start, and on its array with its progress in whole percent; the stream's action message carries it.
- A size marked hidden is out of the player's shop until a box has it in its resize list; a disclosed failure_curve shows on each part and shop model, none otherwise.
- The API and stream schemas validate every document above, and declare each v0.4 notice kind's fields.
- A push_prospects_lost_at_most objective carries its push's target segment and an account_renews objective its account's account_label, in the state and in the scenarios listing, an account not yet held included.
