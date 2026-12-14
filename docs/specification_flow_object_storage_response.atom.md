---
id: specification_flow_object_storage_response
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: The flow response of an object storage call
parents:
  - [[rule_object_storage_kind]]
tags: [v0.5,architecture,flow-model,object-storage]
dependents: []
---

# The flow response of an object storage call

## INTENT
A call to object storage costs its disk queue and a fixed first-byte latency, nothing else.

## THE RULE / LOGIC
- A class at an object storage box has no processor or memory stage; its response time is the I/O wait plus its own I/O service time plus the box's latency_ms, a fixed delay that uses no capacity and queues nowhere.
- Its admitted share is the I/O queue's alone; it is a leaf of its tree, its hold time equal to its response time.

## TECHNICAL INTERFACE
internal/flow/io.go; the box's input gains latency_ms.

## EXPECTATION
- A static-file journey's response time is the I/O wait, the I/O service time and the latency, and the box shows no processor load.
