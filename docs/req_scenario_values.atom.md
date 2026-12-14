---
id: req_scenario_values
status: STABLE
version: 0.1
human_name: Scenario value syntax
tags: [v0.1, scenario-format]
parents:
  - [[req_scenario_contract]]
dependents:
  - [[entity_parameter_specification]]
  - [[entity_scenario]]
type: REQUIREMENT
layer: BUSINESS
priority: 1
---

# Scenario value syntax

## INTENT
Every value in a scenario has one exact reading, whoever wrote it.

## THE RULE / LOGIC
- Identifier: [a-z][a-z0-9-]{0,39}, unique within its block; boxes, segments and, in a hardware block, its parts and sites share one namespace; customers, mrr, cash, unbilled, time, journey, social and workload are reserved (observable names).
- Decimal: a YAML number or string, read from its text into an exact decimal, then converted once to the engine's type (0.5, "0.03"); no exponents, no .inf or .nan.
- Money: a string with at most six decimals ("49.00"), converted to micro-units within the field's range.
- Integer: a YAML integer within the parameter's range.
- Duration: a string of integer-and-unit parts, units ms, s, m, h, d ("90s", "1h30m", "3d"); ms only where the parameter is a latency, otherwise whole seconds.
- Instant: RFC 3339 in UTC (Z), whole seconds ("2027-01-20T10:30:00Z"); within [start, end) unless stated; start and end themselves on whole minutes.
- UTC offset: a string ±HH:MM with the sign always written ("+01:00", "-05:30"); whole minutes, minutes 00 to 59, from -12:00 to +14:00; -00:00 is refused (+00:00 is written instead).
- Text: a string, block scalars allowed (briefing, labels, notes).

## TECHNICAL INTERFACE
Every scenario field, per its type in the schema.

## EXPECTATION
A value outside its syntax or range is rejected with its path and line; the same decimal text always gives the same engine value.
