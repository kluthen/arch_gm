---
id: rule_old_scenarios_play_unchanged
status: DRAFT
layer: BUSINESS
version: 0.4
tags: [v0.3, v0.4, compatibility, scenario-format]
parents:
  - [[req_full_customer_model]]
  - [[req_scenario_contract]]
type: RULE
priority: 2
human_name: Old scenarios play unchanged
dependents: []
---

# Old scenarios play unchanged

## INTENT
A scenario written for the simplest customer model teaches the same lesson after the model grows.

## THE RULE / LOGIC
By default, a scenario that names only the simplest models (one segment, request_response, asymmetric_stock, linear_hazard, steady_rate, monthly_calendar, crash with fixed or windowed timing, survive, customer_count, keep_cash_above) plays exactly as before, its notices included: signals are off unless the scenario turns them on, and no new notice kind appears. A scenario without a hardware block has no site, part or hardware notice, and its boxes are billed as before. It validates with the same report as before. Such a scenario is not frozen, though: when a later version's new feature makes it play differently or no longer fit, it is upgraded (file changed, re-validated, replays re-recorded), with the reason said and logged, rather than the engine bent to keep it.

## TECHNICAL INTERFACE
archgm validate; the golden replays; first-server.

## EXPECTATION
first-server validates with the same report as before; its golden and whole-game saves are expected to replay to their committed checkpoints, kept as a proof rather than owed, and re-recorded with a logged reason when a change needs it.
