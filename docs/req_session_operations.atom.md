---
id: req_session_operations
status: STABLE
type: REQUIREMENT
human_name: Session operations
parents:
  - [[req_engine_api]]
layer: BUSINESS
version: 0.1
priority: 1
tags: [v0.1, api, session]
dependents:
  - [[api_session]]
  - [[rule_journals_resume_exactly]]
---

# Session operations

## INTENT
The complete set of things any client can do with a game.

## THE RULE / LOGIC
- new(scenario): a game at tick 0, after the scenario is loaded and checked (parse, schema, references).
- load(save): replays a save to its tick, verifying checkpoints; starts from a valid snapshot when one is given.
- state(view): the current view.
- history(view, observable, from, to): the series of any player observable, the business figures included, in either view: minute samples over 14 days.
- actions(view): the available actions.
- act(kind, target, params): accepts an action for the current tick; returns "accepted, stamped tick n", or action_unavailable, invalid_params or already_pending.
- alert_set(rule, condition), alert_delete(rule), alert_ack(rule): the alert actions, stamped and logged like act.
- alerts(view): the alert rules and their alerts.
- notices(since), ledger(since), alert_log(since): the journals, since a tick.
- step(ticks, stop_on_alert): runs up to that many ticks; returns why it stopped.
- result(view): the end-of-game result, only once ended.
- save(): the save document.
- stream(view, cadence): the message stream.

## TECHNICAL INTERFACE
Exposed through the HTTP API and player commands (live games) and the author commands (save files).

## EXPECTATION
Each operation is reachable through at least one of the live or author interfaces and returns the same document through each.
