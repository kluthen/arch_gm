---
id: entity_state_document
status: STABLE
type: ENTITY
layer: ARCHITECTURE
human_name: The state document of a view
tags: [v0.1, architecture, visibility, api]
parents:
  - [[req_engine_api]]
  - [[req_player_view]]
  - [[rule_end_of_game_result]]
  - [[rule_player_view_costs_block]]
  - [[rule_segment_utc_offset_visible]]
  - [[rule_state_carries_scenario_text]]
  - [[rule_two_views]]
dependents: []
version: 0.4
priority: 2
---

# The state document of a view

## INTENT
Every client receives the same document for the same game, view and tick, so what a player is shown never depends on how they connect.

## THE RULE / LOGIC
- The state document's fields, in this order, which is the JSON's key order:
  - api, 1; view, player or omniscient; tick; time, the game's current instant; start, the scenario's start; end, the scenario's end; status, running or ended; until, the run-until bound in force, an instant, null when none (only a live game running at max has one, which the live driver sets); held_by, the ids of the alert rules holding the speed at x1 in the order the rules were set, [] when none: the rules whose alert is firing and unacknowledged, less any the live driver released by an acknowledgement or deletion accepted for the tick the game is at.
  - scenario: id, title, briefing, currency. The briefing describes the company: the scenario format has no field of its own for it.
  - objectives: per objective in file order, index, kind, params (its parameter block as the scenario's canonical JSON writes it, its keys in byte order) and status (pending, met, failed, unresolved).
  - boxes: per box in scenario order, id, kind, label, size (a size object), action (null, or the action in progress the view shows: the player's own, or on a site box the rebuild, reinstall or boot (rule_hardware_work_shown_on_box); kind, then size for a resize, the new size as a size object, then up_at, the instant the box is due up, started_tick and done_tick, the ticks it started and completes, started_tick the work's start) and metrics (an object holding each observable the box's sensors grant, by its short name such as cpu and mem: an integer percent, or null for no data).
  - lines: from, to, in scenario order.
  - segments: per segment in scenario order, id, label, price_per_month, utc_offset (the segment's fixed UTC offset, a string ±HH:MM as the scenario writes it, "+01:00"), customers. The offset is the player view's: a client shows times in the segments' local time from it.
  - catalogue: sizes, each a size object, in catalogue order; in the player view, less a size an offer's unlock_sizes adds, or a size the catalogue marks hidden, while no box has it as its size or in its resize list.
  - customers, mrr, cash, unbilled.
  - costs: recurring_expenses, per recurring expense line in scenario order, id, label and amount (its monthly amount); then overdraft. These are scenario constants, not observables. The block then carries, computed by view from state that exists: boxes, per box in scenario order, id and price_per_month, its monthly hosting price at the size it is billed at (its size, or the new size from the start of the player's own resize), and owned, true on a site box, whose price_per_month is 0.00; with a hardware block, service_fees, per internet line and support contract paid for, subject (the line's or contract's id), label and amount, none for a line on a shared site; hosting_per_month, expenses_per_month and total_per_month, the monthly hosting total, the expenses total and the total monthly cost, the service fees counted in it; and unbilled, the hosting not yet billed this month. It changes only on a resize, at a billing batch, as the unbilled hosting grows, and when a line or a support contract starts being paid for.
  - alerts: per rule in order, rule, condition, state (resolved, firing, acknowledged).
  - result: null while the game runs; then outcome, reason, failures (each bankrupt or objective_failed:<index>), end, cash, lowest_balance, unbilled, objectives (index, kind, status), segments (id, customers_start, customers_end, won, lost_unhappy, lost_other, not_won, mrr_start, mrr_end), and mrr, the total MRR at the end, the sum of the segments' mrr_end, computed by view.
  - omniscient, present only in the omniscient view: seed; gm_notes; boxes (id, state, a string whose known values are up, down, restarting and resizing, a later version possibly adding others, size, billed_size, own_action, pending_tick or null); events (id, kind, target, expect, tick, time, outcome as not_fired, fired_with_effect, fired_without_effect or left_out); observables (an object holding each omniscient-only observable by its name, a number or null for no data); result (null while the game runs, then segments: id, satisfaction, bad_service_customer_minutes).
- v0.4's fields: per objective, after its mode, judged push for an objective judged over a marketing push, with over, the push's period (from its start to the instant its last prospects arrive), given in the player view once the push is announced and always in the omniscient view, left out otherwise; then, for a customer_count only, of, the customers at the start it counts against (its segment's, its accounts for a contract segment; every segment's without a segment), and floor, true when its at_least is at most of, both left out for any other kind; per segment, customers_start, its customers at the start (its accounts for a contract segment, 0 for a segment an offer activated); with a hardware block, the hardware fields specification_v04_view_documents names, in both views, and in the omniscient object its hardware part.
- The fields added since v0.1 take their place in the order above as internal/view's types put them; no v0.1 field is renamed, moved or given another meaning, and none of them carries an omniscient-only quantity in the player view.
- A size object: id, vcpu, ram_mb, disk_gb, price_per_month.
- Values: money as a decimal string with the currency's two decimals ("49.00", "-12.50"); instants in RFC 3339 UTC, whole seconds; counts, percents and ticks as JSON integers; omniscient numbers as JSON numbers in their shortest exact form; an object keyed by names has its keys in byte order. An empty list is [], never null.

## TECHNICAL INTERFACE
The state operation's document in the CLI's --json output and the HTTP bodies; internal/view/view.go's document types, from which the API schema (schema/api-v1.schema.json) is generated with the other API documents.

## EXPECTATION
- The first scenario's player document at tick 0 has every field above, its metrics null, its result null, and no omniscient key.
- The omniscient document of the same game adds exactly the omniscient object.
- Each segment of the player document carries its scenario's utc_offset.
- The costs block's figures equal the ledger's at the next billing for a game with a resize mid-month.
- No field added since v0.1 carries an omniscient-only quantity in the player view.
