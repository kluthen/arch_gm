---
id: specification_flow_call_tree
status: REVIEW
human_name: The flow over a call tree
parents:
  - [[req_flow_model]]
  - [[rule_call_children_sequential_and_hard]]
  - [[rule_failure_follows_call_tree]]
  - [[rule_more_boxes_changes_nothing_for_old_games]]
tags: [v0.5,architecture,flow-model,call-tree]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
---

# The flow over a call tree

## INTENT
The flow computes a journey that is a tree as it computes a chain, and a chain, or a box with one class, comes out bit for bit as it did.

## THE RULE / LOGIC
- A journey's path stays a list of call classes in the scenario's step order; each class gains its caller: the index in the list of the class that makes the call (none for the first). A chain is the list in which every class's caller is the one before it.
- Per tick the flow computes, for each class n: a_n, its admitted share (0 when its box does not serve or its call cannot reach it, else one minus the box's rejection share, times the same for the I/O queue when the class has I/O); down(n) (a_n is 0 for the first reasons, or some child is down); reach(n) (1, unless an earlier child of its caller is down); its offered calls (its caller's admitted calls times the step's calls, if reached, else 0); its response time R_n; and its hold time, its own response time plus, for each reached child in list order, the child's calls times the child's hold. The journey's response time is the first class's hold; its admitted share is the product of the classes' a_n.
- Reach and down are decided from the boxes' serving state and reach at the start of the tick, never from this tick's queue rejections.
- Outputs per class gain reach and a_n beside the admitted calls, response and hold times of today; per journey the outputs are today's.
- Single-class reduction kept: a chain gives the flow's results of today bit for bit, with the same expressions in the same order; a box with one class takes that class's CPU per call undivided. Back edges and the boxes' order are the layout's, not the flow's.

## TECHNICAL INTERFACE
internal/flow/tree.go (reach, down and hold over a tree), flow.go (Run, eachClass, checkInput extended to a class's caller); the sim's flow input is the layout chunk's.

## EXPECTATION
- A chain's results equal today's on every existing flow test, bit for bit.
- A sibling after a subtree that reaches a down box has no calls; a sibling after a queue rejection still does.
- A box appearing twice carries both classes in its one queue.
