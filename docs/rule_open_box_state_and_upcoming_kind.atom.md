---
id: rule_open_box_state_and_upcoming_kind
status: DRAFT
human_name: Box state and upcoming kind are open strings
tags: [v0.4, api, schema]
parents:
  - [[req_engine_api]]
  - [[rule_api_grows_by_addition]]
version: 0.4
priority: 2
dependents: []
type: RULE
layer: BUSINESS
---

# Box state and upcoming kind are open strings

## INTENT
A closed set of box states would make every new reason for a box to be down a breaking change.

## THE RULE / LOGIC
In the API, the stream and the UI's types, a box's state is a string whose known values are listed in the schema's description, not an enum; so is an upcoming movement's kind. A client meets an unknown value without failing.

## TECHNICAL INTERFACE
The API and stream schemas: box state and upcoming kind as strings.

## EXPECTATION
The generated schemas declare box state and upcoming kind as strings, with their known values described.
