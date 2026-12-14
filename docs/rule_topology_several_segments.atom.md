---
id: rule_topology_several_segments
status: STABLE
priority: 2
human_name: The topology with several segments
type: RULE
layer: BUSINESS
version: 0.5
tags: [v0.3, scenario-format, validator, topology]
parents:
  - [[req_segments_and_journeys]]
dependents: []
---

# The topology with several segments

## INTENT
The engine plays any map a scenario describes up to its performance caps, and says plainly which maps it cannot play.

## THE RULE / LOGIC
The engine accepts any map of boxes and lines: servers, databases and object storage, with customer segments and third parties outside, each having lines to the boxes its traffic enters by, up to the caps (16 segments, 64 boxes, 32 workloads, 16 third parties). A map above a cap, or a call tree that breaks the call tree rules, is refused by the validator. The scenario format does not change: this is the same rule, widened again.

## TECHNICAL INTERFACE
Validator refusals at the references stage.

## EXPECTATION
- A map of six boxes with a gateway, three segments and a third party loads.
- One server and one database, as before, still load.
- A map above a cap is refused.
