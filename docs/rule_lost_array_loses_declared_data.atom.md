---
id: rule_lost_array_loses_declared_data
status: STABLE
type: RULE
priority: 2
human_name: A lost array loses its data
dependents: []
layer: BUSINESS
version: 0.5
tags: [v0.5,durability,hardware]
parents:
  - [[req_data_durability]]
  - [[rule_array_levels_and_states]]
---

# A lost array loses its data

## INTENT
A lost array is no longer only an outage when the data on it is worth something.

## THE RULE / LOGIC
Where data is declared on a box, losing its array loses that data. The box comes back by an image restore or a reinstall, and the data by a restore.

## TECHNICAL INTERFACE
Disk failure events of the hardware catalogue.

## EXPECTATION
- A lost array on a database with declared data leaves the data lost until restored.
