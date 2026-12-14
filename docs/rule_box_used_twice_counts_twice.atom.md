---
id: rule_box_used_twice_counts_twice
status: STABLE
human_name: A box used twice is its load twice
parents:
  - [[req_more_boxes]]
type: RULE
layer: BUSINESS
tags: [v0.5,call-tree,flow]
dependents:
  - [[specification_flow_memory_per_class]]
  - [[specification_sim_class_index]]
version: 0.5
priority: 2
---

# A box used twice is its load twice

## INTENT
A service called twice per request really is loaded twice, and holds its memory twice.

## THE RULE / LOGIC
A box that appears more than once in a call tree has each appearance as its own call class at that box, sharing its queues. Every appearance counts on the box: its processor, its queues (one backlog and one wait for all), and its memory, the capacity held twice when one appearance sits inside the other. The box's host metrics show the sum. Under load its memory climbs twice as fast and the out-of-memory kill comes early. Thread and connection exhaustion and deadlock are a later release's.

## TECHNICAL INTERFACE
Internal to the flow; host metrics cpu and mem.

## EXPECTATION
- A box called twice per request at a given rate shows twice the processor and memory of the same box called once.
