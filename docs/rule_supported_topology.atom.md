---
id: rule_supported_topology
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
human_name: The topology the engine supports
tags: [v0.1, scenario-format, validator]
parents:
  - [[req_scenario_contract]]
dependents:
  - [[specification_scenario_caps]]
type: RULE
---

# The topology the engine supports

## INTENT
The format describes any map of boxes and lines; the engine says plainly which maps it can play.

## THE RULE / LOGIC
The current engine accepts any map of boxes and lines: servers, databases and object storage, with customer segments and third parties outside, each having lines to the boxes its traffic enters by, up to the caps (16 segments, 64 boxes, 32 workloads, 16 third parties, 16 backup policies). A map above a cap, or a call tree that breaks the call tree rules, is refused by the validator. Later engines widen the rule without changing the format.

## TECHNICAL INTERFACE
Validator findings at the references stage.

## EXPECTATION
A map of six boxes (a gateway, three services and two databases) with three segments and a third party loads, and so do one server with one database and a journey whose only step is the server; a map above a cap, or a journey whose first step is a database, is refused.
