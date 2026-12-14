---
id: specification_omniscient_lanes_block
status: REVIEW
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
- The omniscient stream carries a lanes block, omniscient.lanes, one entry per call (one lane on one line), each {source_kind, source, journey, step, from, to, offered, admitted}: source_kind is segment, internal (a workload with no source) or third_party (a workload sourced by that third party); source the segment, the workload or the third party; journey the journey, the workload's id for a workload's entry, left out for a segment's single journey; step the step's id; from and to the line's two ends (the calling box, for a tree's first call the segment or third party it comes from, left out for internal traffic's first step; and the called box); offered and admitted the calls per second, as the minute's means.
- Each frame carries the latest whole minute's means, null before the first minute ends.
- The block is present only on a map with something of this version: a third party, a workload, a data, object storage, a requires, or a call tree no v0.4 map could write.
- It is a display feed: not an observable, not in hello's names, not in alert conditions, history or run stop conditions, and absent from the player view and the player stream.
- A scenario with no call has no block, and a stream of an earlier map keeps its frames byte for byte.

## TECHNICAL INTERFACE
internal/view/lanes.go (the block's reads from the flow's per-call figures); internal/stream/messages.go, frames.go, schema.go (the frame and its schema); schema/stream-v1.schema.json and web/src/api/types.gen.ts regenerated.

## EXPECTATION
- The omniscient stream of ui-more-boxes carries lanes with an offered and an admitted rate on every call each minute.
- The player stream and view carry no lanes number.
- A frame before the first minute ends carries the entries with null offered and admitted.
