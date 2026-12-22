---
id: specification_segment_minute_integrals
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
priority: 2
tags: [v0.3, customer-model, flow, segments]
parents:
  - [[rule_push_visitors_are_not_customers]]
  - [[rule_segment_feels_weighted_journeys]]
  - [[rule_slow_layers_read_minute_integrals]]
dependents: []
human_name: The minute integrals per segment
---

# The minute integrals per segment

## INTENT
Each segment reads its own minute, made of the journeys it cares about, and a push's visitors are kept apart from the customers, so what runs once a minute sees each segment's whole minute and nobody else's.

## THE RULE / LOGIC
- Per active segment s, over the minute's ticks, from its journeys' outputs: E_s, the sum over ticks and journeys of the journey's weight times its arrivals; XE_s, the same sum times the journey's Apdex; Asum_s, the sum of the segment's own activity. A tick in which a journey has no arrivals adds nothing to E_s and XE_s for that journey. With one journey of weight 1 these are the single journey's E, XE and Asum, bit for bit.
- The segment's minute inputs (customers.MinuteInputs) are filled from its own E_s, XE_s and Asum_s; its felt Apdex is XE_s / E_s and its active share Asum_s / 60; with E_s below 1e-9 it had no traffic that minute.
- Per journey, over the minute: its arrivals, its arrivals times its Apdex and its arrivals times its error rate, unweighted, for its minute Apdex and error rate as observables.
- Per marketing push running, over the minute: E_p and XE_p, the same weighted sums over the journeys carrying its visitors. They are read only by the push's conversion; they count in no segment's E_s or XE_s.
- Per box: the sums its sensors' samples need, taken once per tick from the box's own fields, over the ticks it was up. A box no active journey reaches is still metered, with idle readings: busy 0 and its memory at its base, over the ticks it was up.
- Every integral is emptied after the minute layer, ready for the next minute.

## TECHNICAL INTERFACE
The simulation's minute integrals, kept per segment, per journey, per push and per box (internal/sim/market/segments_minute.go, internal/sim/market/push.go and internal/sim/tick.go); a segment's customers.MinuteInputs.

## EXPECTATION
- A segment with one journey of weight 1 reads each minute exactly as the single segment did.
- A push's visitors leave every segment's E_s and XE_s unchanged.
- A minute in which one segment has traffic and another none leaves the second's satisfaction unchanged.
