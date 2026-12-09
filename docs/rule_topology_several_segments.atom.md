---
id: rule_topology_several_segments
status: DRAFT
priority: 2
human_name: The topology with several segments
type: RULE
layer: BUSINESS
version: 0.3
tags: [v0.3, scenario-format, validator, topology]
parents:
  - [[req_segments_and_journeys]]
dependents: []
---

# The topology with several segments

## INTENT
The engine plays every map a scenario with several kinds of customer needs at this stage, and says plainly which maps it cannot play.

## THE RULE / LOGIC
The engine accepts 1 to 8 segments, exactly one server box and exactly one database box, a line from every segment to the server and one line from the server to the database; every journey's steps are the server, then optionally the database. Any other topology is refused by the validator with topology_not_supported. The scenario format does not change: this is the same rule, widened.

## TECHNICAL INTERFACE
Validator finding topology_not_supported at the references stage.

## EXPECTATION
- Three segments, each with a line to the one server, which has a line to the one database, load.
- A ninth segment, a second server, or a journey whose first step is the database, is refused with topology_not_supported.
- A journey whose only step is the server loads.
