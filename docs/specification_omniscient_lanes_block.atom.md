---
id: specification_omniscient_lanes_block
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.5,stream,omniscient,lanes]
parents:
  - [[req_state_stream]]
  - [[rule_lanes_exist_without_monitoring]]
  - [[rule_omniscient_view_author_only]]
  - [[rule_workloads_beyond_customers]]
dependents: []
human_name: The omniscient lanes block
version: 0.5
priority: 2
---

# The omniscient lanes block

## INTENT
The author sees the traffic on every call, minute by minute, without the player seeing any of it, as a display feed that is not an observable.

## THE RULE / LOGIC
- The omniscient stream carries a lanes block each minute, one entry per call (one lane on one line), keyed by its source kind (segment; internal, a workload with no source; or third_party, a workload sourced by that third party), its source (the segment, the workload or the third party), its journey, its step id and the line's two ends (the calling box and the called box). Each entry holds the calls offered and admitted per second, as the minute's means.
- It is a display feed: not an observable, not in hello's names, not in alert conditions, history or run stop conditions, and absent from the player view and the player stream.
- A scenario with no call has no block, and a stream of a scenario without more boxes keeps its frames byte for byte.

## TECHNICAL INTERFACE
internal/view/lanes.go (the block's reads from the flow's per-call figures); internal/stream/messages.go, frames.go, schema.go (the frame and its schema); schema/stream-v1.schema.json and web/src/api/types.gen.ts regenerated.

## EXPECTATION
- The omniscient stream of ui-more-boxes carries lanes with an offered and an admitted rate on every call each minute.
- The player stream and view carry no lanes number.
