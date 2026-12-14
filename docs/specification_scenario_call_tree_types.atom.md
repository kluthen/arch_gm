---
id: specification_scenario_call_tree_types
status: REVIEW
layer: ARCHITECTURE
version: 0.5
priority: 2
dependents: []
type: SPECIFICATION
human_name: The scenario types for a call tree
tags: [v0.5,architecture,scenario-format,call-tree]
parents:
  - [[rule_call_tree_start_points]]
  - [[rule_journey_call_tree]]
  - [[rule_map_nodes_and_lines]]
---

# The scenario types for a call tree

## INTENT
A call tree is written in the scenario as the flat step list it already is, with two optional fields, so every earlier file reads and hashes as before and the loader holds the tree as a typed value.

## THE RULE / LOGIC
- A journey's step gains two optional fields: id (a string, its name in its tree, the box id when absent) and from (the id of an earlier step in the same list that makes this call; absent, the step just before it). The step list stays flat and in file order; the tree is read from from, never from nesting.
- The loaded step holds its resolved id and the index of its calling step (none for the first). Children of a step are the steps naming it, in list order.
- Stage 3 refuses, each with its own code and the path of the step: an id used twice in one tree, a from naming no step, a from naming a step that is not earlier, a step whose box has no line to its caller's box, a first step at a box that cannot start the journey's tree (customer journey: a server or object storage box; third party: a server; workload: any box), a call made by a database or object storage box, and a box calling itself directly. A box that repeats in a tree needs distinct ids.
- The number of steps in a tree is capped (see the caps specification); a step list over the cap is refused.
- A step with neither field is written and canonicalised exactly as before: id and from appear in the canonical JSON only when the file gave them.

## TECHNICAL INTERFACE
internal/scenario/types.go (the step type's id and from, and its resolved caller index), decode.go (reading them), semantics.go (the stage-3 rules; topology() lifted from one server and one database to any map), canonical.go (written only when given); schema/scenario-v1.schema.json regenerated.

## EXPECTATION
- The six-box fixture loads with a step called by a step that is not the one before it.
- Each refusal above has a fixture in testdata/scenarios/invalid/ and is reported with its code and path.
- A v0.1 to v0.4 scenario's canonical JSON and hash are unchanged by the call tree fields (the rates of the hardware models it names are the one thing that moves them).
