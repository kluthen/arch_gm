---
id: rule_lost_data_leaves_box_serving
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
human_name: A lost data leaves its box serving
tags: [v0.5,durability,data]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_flow_marks]]
type: RULE
---

# A lost data leaves its box serving

## INTENT
A silent loss must not show on the disk gauge.

## THE RULE / LOGIC
A lost data leaves its box serving with nothing in that share: that share of the calls at the box fails until a restore. A lost share does not shrink the data's size, so a silent loss does not show on the disk reading. A database brought back empty by its image has lost its whole data until restored.

## TECHNICAL INTERFACE
Flow at a data's box.

## EXPECTATION
- After a deletion of half a data, half the calls at its box fail and the disk gauge is unchanged.
