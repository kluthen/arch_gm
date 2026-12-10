---
id: specification_added_observable_names
status: REVIEW
human_name: The observables v0.3 adds
layer: ARCHITECTURE
priority: 2
tags: [v0.3, observables, segments]
type: SPECIFICATION
version: 0.3
parents:
  - [[rule_business_observables_history]]
  - [[rule_inactive_segment]]
  - [[rule_omniscient_customer_observables]]
dependents: []
---

# The observables v0.3 adds

## INTENT
The observables v0.3 adds have their names, units and grants fixed before any is computed, and none reaches the stream before the stream is ready for them, so games recorded before stay identical and every mechanic names its figures the same way.

## THE RULE / LOGIC
- Added names, units and grants:
  - business, granted by the game: <segment>.mrr (money; a self_serve segment's customers times its monthly price, a contract segment's active accounts' yearly values over 12), for every segment, with history at one-minute resolution as mrr.
  - omniscient-only, without a grant: per journey of a journey_mix segment, <segment>.<journey>.apdex (number, the minute's request-weighted Apdex), <segment>.<journey>.rate (number, its requests per second offered at the last tick, no data before a tick has run), <segment>.<journey>.error_rate (number, the minute's request-weighted error rate), no data for a minute without its traffic; per segment, <segment>.remembered, <segment>.worst and <segment>.grievances (numbers); reputation (number, company-wide).
- A request_response segment has no per-journey names, its one journey having no id; a segment wanting them is written as a journey_mix of one journey.
- The journey.* names keep their meaning and exist only in a scenario of one segment with one journey.
- Every existing name keeps its place in the observables table; every added name comes after them, and the table's order stays fixed for a game's life.
- A segment's observables are in the table from the start whether the segment is active or not; while it is not active, its business observables are out of the player view.
- Not yet streamed: each added name carries a mark in the observables table. The stream's hello list and its frames leave marked names out; alert conditions, the observables listing, conditional triggers, run stop conditions and the omniscient view read the whole table. Removing the mark is what puts a name in the stream.

## TECHNICAL INTERFACE
internal/sim/observables.go: the observables table and its not-yet-streamed mark; internal/stream/frames.go: hello and frames skip marked names. Names as specification_observable_names defines them.

## EXPECTATION
- Every committed game's hello list and frames are unchanged while the added names carry the mark.
- A conditional trigger or an omniscient read finds <segment>.<journey>.apdex and <segment>.mrr in a game of two journey_mix segments.
- On a scenario of one segment with one journey, journey.apdex and the existing names read as before, in the same order.
