---
id: rule_supported_topology
status: STABLE
layer: BUSINESS
version: 0.1
priority: 2
human_name: The topology the engine supports
tags: [v0.1, scenario-format, validator]
parents:
  - [[req_scenario_contract]]
dependents: []
type: RULE
---

# The topology the engine supports

## INTENT
The format describes any map of boxes and lines; the engine says plainly which maps it can play.

## THE RULE / LOGIC
The current engine accepts exactly one segment, one server box, one database box, the lines segment → server → database, and a journey whose steps are the server then the database. Any other topology is rejected by the validator with "topology not supported by this engine version". Later engines widen the rule without changing the format.

## TECHNICAL INTERFACE
Validator finding at the references stage.

## EXPECTATION
A scenario with two servers, or a journey that skips the database, is rejected as an unsupported topology.
