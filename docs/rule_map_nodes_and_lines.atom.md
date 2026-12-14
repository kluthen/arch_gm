---
id: rule_map_nodes_and_lines
status: STABLE
version: 0.5
tags: [v0.5,topology]
layer: BUSINESS
priority: 2
human_name: The map: boxes, lines and nodes outside
parents:
  - [[req_more_boxes]]
  - [[req_scenario_structure]]
dependents:
  - [[specification_scenario_call_tree_types]]
  - [[specification_scenario_third_parties]]
  - [[specification_ui_map_layout_inputs]]
type: RULE
---

# The map: boxes, lines and nodes outside

## INTENT
A map is as large as the lesson needs, and its edges are the customers and third parties.

## THE RULE / LOGIC
The nodes outside the service are customer segments and third parties (each with an id and a label), each with lines to the boxes its traffic enters by. Boxes keep an id, a label and a kind: server, database or object storage. One box is one part of the service; an API gateway is a server box that passes requests on, and naming such as api-gateway-1 is the game master's guidance, never a rule. A line is a connection usable by calls in either direction: a call from A to B and one from B back to A need one line. A segment may have lines to several boxes, and each of its journeys starts at a box the segment has a line to. Boxes and lines that nothing uses are allowed, with a validator warning unless a workload or a backup policy gives them a role.

## TECHNICAL INTERFACE
Scenario architecture: boxes, lines, third_parties.

## EXPECTATION
- A segment with lines to two boxes may start different journeys at each.
- A call in either direction along one line loads.
- An unused box is warned of, not refused.
