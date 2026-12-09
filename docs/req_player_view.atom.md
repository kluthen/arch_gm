---
id: req_player_view
status: DRAFT
type: REQUIREMENT
version: 0.1
priority: 1
tags: [v0.1, visibility]
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[entity_state_document]]
  - [[module_view]]
  - [[rule_player_view_costs_block]]
  - [[rule_segment_utc_offset_visible]]
  - [[rule_state_carries_scenario_text]]
  - [[specification_observable_names]]
layer: BUSINESS
human_name: What the player view shows and hides
---

# What the player view shows and hides

## INTENT
The player runs the service on what its owner could really know: business figures and basic host metrics, not the simulation's internals.

## THE RULE / LOGIC
Visible:
- the calendar time and tick, the game status, the speed (target and achieved), the run-until bound in force, and what holds the speed at x1 (the ids of the alert rules holding it);
- the scenario's title, start, end, currency and briefing (which names the company), its objectives (kind and parameters) and their status;
- the architecture: boxes (id, kind, label, size and its specs), lines, segments (id, label, price, UTC offset);
- the catalogue entries the scenario makes available, with prices;
- each box's sensor metrics: cpu and mem per minute, or no data, with 14 days of history;
- what the player started: an action in progress on a box, with its kind, the instant the box is due up, the ticks it started and completes, and the new size for a resize ("app restarting, up at 10:42:30"), and the action log;
- customers (per segment and in total), monthly recurring revenue (count × price), cash balance, the ledger, the unbilled hosting of the current month;
- what the scenario fixes of the company's economy: the recurring expense lines (id, label, monthly amount) and the overdraft. They are scenario constants, not observables: no alert rule watches them;
- notices; the player's alert rules, their alerts' states and the alert log;
- the available actions; at the end, the player result.

Hidden: whether a box is up or down unless the player's own action is in progress on it; request rates, latency, errors, Apdex, backlogs, memory beyond the sensor's percentage; satisfaction and the customer accumulators; the activity tables and journey parameters (the briefing may describe them in words); the events, their timing, the game master's notes and the seed. Customers not won are told only at the end, in the result.

## TECHNICAL INTERFACE
The state, history, notices, ledger, alerts and result operations in the player view; the player stream.

## EXPECTATION
The player view shows exactly the observables listed as visible; no hidden quantity appears in any player document.
