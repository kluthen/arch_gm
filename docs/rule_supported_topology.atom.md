---
id: rule_supported_topology
status: STABLE
layer: BUSINESS
version: 0.3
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
The current engine accepts 1 to 8 segments, exactly one server box and exactly one database box, a line from every segment to the server and one line from the server to the database; every journey's steps are the server, then optionally the database. Any other topology is rejected by the validator with topology_not_supported. Later engines widen the rule without changing the format.

## TECHNICAL INTERFACE
Validator finding at the references stage.

## EXPECTATION
A scenario with two servers, a ninth segment, or a journey whose first step is the database, is rejected as an unsupported topology; three segments, each with a line to the one server, which has a line to the one database, load, and so does a journey whose only step is the server.
