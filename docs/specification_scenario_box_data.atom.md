---
id: specification_scenario_box_data
status: REVIEW
priority: 2
tags: [v0.5,architecture,scenario-format,data]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
human_name: A database box declares its data
parents:
  - [[rule_data_named_apart_from_box]]
dependents: []
---

# A database box declares its data

## INTENT
The data a box holds has its own id and starting size, written on the box and never confused with the box.

## THE RULE / LOGIC
- A database box gains an optional data: {id, gb, label}, the id of the data, its size in GB at the start and an optional label, the name the player's view shows, the id by default (the label is not yet built: the format has no label field, and the view shows the id). Ids are unique across the scenario; the data is referred to as data.<id> wherever a policy, an observable or an event names it, never by its box.
- The field is accepted on a database box only; a data on a server or an object storage box is refused. Absent, nothing is written in the canonical JSON.
- This specification covers the field only; growth, capacity and loss are the simulation's, and the policies naming the data come with the durability chunk.

## TECHNICAL INTERFACE
internal/scenario/types.go (box), decode.go, semantics.go, canonical.go; the database entry's parameter specification in internal/content/database.go; schema regenerated.

## EXPECTATION
- A database with data {id: main, gb: 50} loads; a duplicate data id is refused.
- A database without data keeps its canonical JSON.
