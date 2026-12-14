---
id: specification_scenario_journey_requires
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
human_name: The scenario field that gates a journey
tags: [v0.5,architecture,scenario-format,gates]
dependents: []
priority: 2
parents:
  - [[rule_journey_requires_another]]
---

# The scenario field that gates a journey

## INTENT
A journey names the journey it needs first with one optional field, so a gate is a line of the scenario and nothing else.

## THE RULE / LOGIC
- A journey (under journey_mix) gains an optional requires: the id of one other journey of the same segment. It is held as a reference resolved at load to that journey's index in the segment.
- Stage 3 refuses a requires naming no journey, naming a journey of another segment, or closing a cycle through the chain; a chain of several is allowed.
- Absent, nothing is written: the canonical JSON carries requires only when given.

## TECHNICAL INTERFACE
internal/content/request_response.go (journeyParams gains requires; its parameter specification, default none); internal/scenario/semantics.go (the references and cycle checks); schema regenerated.

## EXPECTATION
- A login journey required by two others loads; a requires across segments or a cycle is refused with its code and path.
- A journey without requires has the canonical JSON it had.
