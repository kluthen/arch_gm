---
id: specification_v03_stream_additions
status: DRAFT
human_name: The observables
type: SPECIFICATION
tags: [v0.3
dependents: []
layer: ARCHITECTURE
version: 0.3
priority: 2
parents:
  - [[rule_api_grows_by_addition]]
  - [[rule_business_observables_history]]
  - [[rule_notice_kinds]]
  - [[rule_offer_drops_speed_to_x1]]
---

# The observables

## INTENT
The observables v0.3 added to the simulation enter the stream at once, in one change that the golden streams are re-recorded for and the added-fields test can express (spec D229).

## THE RULE / LOGIC
- The not-yet-streamed mark is removed from the observables table (sim's NotStreamed and the session's copy go): every name v0.3 added is in hello's observables list and in frames, in the table's order, after every existing name, for the view the stream serves: the player stream holds <segment>.mrr, <segment>.tickets and social beside the existing names; the omniscient stream also holds the omniscient names (<segment>.remembered, .worst, .grievances, reputation, the per-journey names).
- Delegated (spec silent on a segment activated after hello): hello lists every name the view holds or may hold, an inactive segment's business names included, as the player's history list does (specification_segment_activation); a frame carries such a name's value as no data, or leaves it out as the frame does for a name without data, while the segment is inactive, and its figures from the activation on. So a stream never meets a name hello did not list.
- Notices in the stream carry their fields beside the text, each kind's fields as MS v0.3 11.1 item 6 lists them; customers_won's source only when the scenario has a marketing_push event or a start_push effect.
- The speed message's reason and the wait's reason gain offer; the stream schema (schema/stream-v1.schema.json) and the UI's types are regenerated.
- The short golden set's stream.ndjson and result.json are re-recorded once by replaying their saves; TestGoldenFilesGainOnlyTheAddedFields compares them with the committed ones and accepts only added keys, new names in hello.observables and new dotted keys in frames; the replays' checkpoints are unchanged.

## TECHNICAL INTERFACE
internal/sim/observables.go: the mark removed; internal/session/observe.go; internal/stream/frames.go, messages.go, schema.go: hello, frames, the reasons; internal/save/golden_test.go: the added-fields test extended to observables; testdata/golden/*/stream.ndjson and result.json.

## EXPECTATION
- A stream on a game with a delayed_signals segment carries <segment>.tickets and social in hello and in its frames.
- The golden streams differ from the committed ones only by added keys and names, and every golden replay reaches its checkpoints.
