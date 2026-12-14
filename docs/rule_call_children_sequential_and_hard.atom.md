---
id: rule_call_children_sequential_and_hard
status: STABLE
priority: 2
human_name: Children are called one after the other, every call is a hard dependency
parents:
  - [[req_flow_model]]
  - [[req_more_boxes]]
type: RULE
layer: BUSINESS
version: 0.5
tags: [v0.5,call-tree,flow]
dependents:
  - [[specification_flow_call_tree]]
---

# Children are called one after the other, every call is a hard dependency

## INTENT
The tree's failure lesson needs a simple, honest rule: if something you depend on is gone, the request fails.

## THE RULE / LOGIC
Children of a step are called one after the other; there is no parallel fan-out. Every call is a hard dependency: a call whose failure the caller absorbs is a later release's. A later sibling is not called once an earlier sibling's subtree reaches a box that does not serve, or a call that cannot reach its box, decided from the boxes' states and reach at the start of the tick. Rejections by a full queue do not stop later siblings: a documented approximation, like work at earlier steps not being refunded.

## TECHNICAL INTERFACE
Internal to the flow.

## EXPECTATION
- With the first child's box down, the later children's boxes see none of that request's calls.
- With the first child's queue full, the later children are still called.
