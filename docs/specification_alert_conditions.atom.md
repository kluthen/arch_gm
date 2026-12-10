---
id: specification_alert_conditions
status: STABLE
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
- A condition is text without spaces: an observable's name, an operator (<, <=, > or >=) and a limit; or an observable's name followed by =nodata. A name has the form of specification_observable_names: [a-z][a-z0-9-]*, then optionally a dot and [a-z][a-z0-9_]*.
- The limit fits the observable's unit: for a percent, an integer from 0 to 100 (app.cpu>80); for a count, an integer of at least 0 (customers<9, bakeries.tickets>0, social>=3); for money, an optional minus sign, an integer and at most two decimals (cash<100.00, cash<-50, unbilled>=12.5, bakeries.mrr<490.00); for a number, which only the omniscient scope holds, a decimal: an optional minus sign, digits, optionally a point and digits, its integer part without leading zeros (journey.apdex<0.85), read as the binary64 nearest that decimal. Integers are written without a sign of their own (money and numbers aside) and without leading zeros. =nodata applies to an observable that can lack data (a sensor's reading, an omniscient quantity), never to the game's business figures (cash=nodata, customers=nodata refused).
- Refusals, checked in this order: text outside this syntax is invalid_condition; a name that is not an observable of the condition's scope (in the player scope: omniscient-only, naming a box or segment the game lacks, or granted by nothing) is unknown_observable; a limit that does not fit the unit, or =nodata on a business figure, is invalid_condition.
- Scopes: the player scope holds exactly the game's player observables, the player view's, which are what an alert rule may watch; the omniscient scope holds every observable of the game. The simulation takes a scope flag, never a view.
- Judgment: on a value with data, the comparison of the value with the limit in the observable's unit, exactly: counts, percents and money (in micro-units) as integers, a number as the value's binary64 against the limit's nearest binary64; a threshold against no data is false; =nodata is true exactly when the value is no data. A crashed box's cpu>80 is therefore false and its cpu=nodata true. In an alert rule, a =nodata condition is also false until the game's first minute has ended, since no sensor has reported yet: the alert step applies this wait (module_alert_engine), and Condition.Holds judges the value alone. A stop condition on the author path is judged only at a minute's end, never inside that wait.
- A condition is kept as the text the player set: the save records it and the state encoding hashes it. Two texts of the same meaning (cash<100 and cash<100.00) judge alike and are still two different conditions to the hash.
- ParseCondition(text) checks the syntax alone. Game.CheckConditionIn(text, omniscient) checks all three in a scope. Game.CheckCondition(text) is the player scope, CheckConditionIn(text, false): the session's check of alert_set and the alert engine both call it, so a condition accepted at submission always applies and an alert rule never watches an omniscient-only observable. The author path's stop conditions reach either scope through the session's CheckCondition(view, text), and are judged with Condition.Holds, the alert rules' own judgment.

## TECHNICAL INTERFACE
internal/sim/conditions.go: Condition, ParseCondition(text string) (Condition, error), Game.CheckConditionIn(text string, omniscient bool) (Condition, error), Game.CheckCondition(text string) (Condition, error), Condition.Holds(v Value) bool (Value.Float for the number unit), and *ConditionError{Code, Condition, Reason}, its Code one of CodeInvalidCondition (invalid_condition) and CodeUnknownObservable (unknown_observable).

## EXPECTATION
- On the first scenario, app.cpu>80, db.mem>=90, app.cpu=nodata, customers<9, bakeries.customers<=5 and cash<100.00 are accepted; app.backlog>3 and web.cpu>80 are refused with unknown_observable; app.cpu>80.5, app.cpu>101, cash=nodata, cash<1.001 and "app.cpu >80" with invalid_condition.
- journey.apdex<0.85 is accepted in the omniscient scope and refused unknown_observable in the player scope, so an alert rule on it is still refused; journey.apdex<00.85 is refused invalid_condition; cash=nodata is refused invalid_condition in either scope.
- A threshold condition on a box with no data is false, and its nodata condition true.
- On the first scenario, bakeries.tickets>0, social>=1 and bakeries.mrr<490.00 are accepted in either scope and judged on the values now; social>1.5 is refused invalid_condition.
