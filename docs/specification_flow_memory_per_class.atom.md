---
id: specification_flow_memory_per_class
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: The flow memory per class
tags: [v0.5,architecture,flow-model,memory]
parents:
  - [[rule_box_used_twice_counts_twice]]
  - [[rule_step_memory_cost]]
dependents: []
---

# The flow memory per class

## INTENT
A box's memory is the sum of what each of its call classes holds, so one heavy step can fill it.

## THE RULE / LOGIC
- A box's memory in use is its base memory plus, over its classes, the class's admitted calls per second times its hold time times its memory per call; the memory per call is the step's mem_mb, or the box's memory per in-flight request when the step gives none. With no mem_mb anywhere the expression is today's, bit for bit.
- A box that appears twice in a tree has two classes and holds both; the sum is over every class at the box, in the box's class order.
- The out-of-memory signal is raised as today, when the box serves and its memory exceeds its RAM.

## TECHNICAL INTERFACE
internal/flow/flow.go (the memory pass; Class gains its memory per call, 0 for the box's own).

## EXPECTATION
- One journey whose step has a large mem_mb raises the out-of-memory signal alone.
- Scenarios without mem_mb keep their memory to the bit.
