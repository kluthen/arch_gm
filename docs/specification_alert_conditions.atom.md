---
id: specification_alert_conditions
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.1, architecture, alerting]
parents:
  - [[rule_alert_actions_are_player_actions]]
  - [[rule_alert_condition_forms]]
version: 0.1
priority: 2
human_name: The alert condition grammar and its judgment
dependents: []
---

# The alert condition grammar and its judgment

## INTENT
An alert condition is written one way, read one way and judged one way, so the player, the engine and a replay always agree on what it means.

## THE RULE / LOGIC
- A condition is text without spaces: an observable's name, an operator (<, <=, > or >=) and a limit; or a sensor observable's name followed by =nodata. A name has the form of specification_observable_names: [a-z][a-z0-9-]*, then optionally a dot and [a-z][a-z0-9_]*.
- The limit fits the observable's unit: for a percent, an integer from 0 to 100 (app.cpu>80); for a count, an integer of at least 0 (customers<9); for money, an optional minus sign, an integer and at most two decimals (cash<100.00, cash<-50, unbilled>=12.5). Integers are written without a sign of their own (money aside) and without leading zeros. =nodata applies only to an observable a sensor grants (app.cpu=nodata).
- Refusals, checked in this order: text outside this syntax is invalid_condition; a name that is not a player observable of this game (omniscient-only, naming a box or segment the game lacks, or granted by nothing) is unknown_observable; a limit that does not fit the unit, or =nodata on a business observable, is invalid_condition.
- Judgment: on a value with data, the comparison of the value with the limit in the observable's unit, exactly (money in micro-units); a threshold against no data is false; =nodata is true exactly when the value is no data. A crashed box's cpu>80 is therefore false and its cpu=nodata true.
- A condition is kept as the text the player set: the save records it and the state encoding hashes it. Two texts of the same meaning (cash<100 and cash<100.00) judge alike and are still two different conditions to the hash.
- ParseCondition(text) checks the syntax alone. Game.CheckCondition(text) checks all three against the game's player observables, which are the player view's: the session's check of alert_set and the alert engine both call it, so a condition accepted at submission always applies.

## TECHNICAL INTERFACE
internal/sim/conditions.go: Condition, ParseCondition(text string) (Condition, error), Game.CheckCondition(text string) (Condition, error), and *ConditionError{Code, Condition, Reason}, its Code one of CodeInvalidCondition (invalid_condition) and CodeUnknownObservable (unknown_observable).

## EXPECTATION
- On the first scenario, app.cpu>80, db.mem>=90, app.cpu=nodata, customers<9, bakeries.customers<=5 and cash<100.00 are accepted; app.backlog>3 and web.cpu>80 are refused with unknown_observable; app.cpu>80.5, app.cpu>101, cash=nodata, cash<1.001 and "app.cpu >80" with invalid_condition.
- A threshold condition on a box with no data is false, and its nodata condition true.
