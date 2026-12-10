---
id: specification_v03_stream_additions
status: REVIEW
human_name: The observables
type: SPECIFICATION
tags: [v0.3, stream, observables]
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
- The observables table carries no not-yet-streamed mark: every name v0.3 added is in hello's observables list, in the table's order, after every existing name, for the view the stream serves: the player stream holds <segment>.mrr, <segment>.tickets and social beside the existing names; the omniscient stream also holds the omniscient names (<segment>.remembered, .worst, .grievances, reputation, the per-journey names).
- hello lists every name the view holds or may hold (Session.Streamed), an inactive segment's business names included, as the player's history list does (specification_segment_activation). So a stream never meets a name hello did not list.
- Frames: v0.1's business figures keep their own fields (customers, mrr, cash, unbilled, each segment's customers in segments); every other business figure is a top-level key of the frame named by its observable, its value at the frame's end (money as a decimal string, a count as an integer); a segment not yet active has its figures left out of the frame, and carries them from its activation on. Technical and omniscient-only names keep their span aggregates.
- Notices in the stream carry their fields beside the text, each kind's fields as rule_notice_kinds states them; customers_won's source only when the scenario has a marketing_push event or a start_push effect.
- The speed message's reason and the wait's reason gain offer; the stream schema (schema/stream-v1.schema.json) and the UI's types are regenerated.
- The short golden set's stream.ndjson and result.json are re-recorded once by replaying their saves; TestGoldenFilesGainOnlyTheAddedFields compares them with the committed ones and accepts only added keys, new names in hello.observables and new top-level keys in frames; the replays' checkpoints are unchanged.

## TECHNICAL INTERFACE
internal/sim/observables.go: the observables table, unmarked; internal/session/observe.go: Session.Streamed and Session.Active; internal/view/observables.go: view.Streamed; internal/stream/frames.go, messages.go, schema.go: hello, frames' business figures, the reasons; internal/save/golden_test.go: the added-fields test extended to observables; testdata/golden/*/stream.ndjson and result.json.

## EXPECTATION
- A stream on a game with a delayed_signals segment carries <segment>.tickets and social in hello and in its frames.
- The golden streams differ from the committed ones only by added keys and names, and every golden replay reaches its checkpoints.
