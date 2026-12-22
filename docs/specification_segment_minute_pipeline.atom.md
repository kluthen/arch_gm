---
id: specification_segment_minute_pipeline
status: REVIEW
priority: 2
parents:
  - [[rule_inactive_segment]]
  - [[rule_segment_feels_weighted_journeys]]
  - [[rule_segment_minute_order]]
dependents: []
version: 0.3
tags: [v0.3, customer-model, segments]
human_name: The per-segment minute pipeline and its hook table
type: SPECIFICATION
layer: ARCHITECTURE
---

# The per-segment minute pipeline and its hook table

## INTENT
Every segment lives its minute through one fixed sequence of stages, each a replaceable hook, so each customer mechanic plugs into its own place and a scenario of the simplest models lives its minutes exactly as before.

## THE RULE / LOGIC
- At each minute's end, after the minute's last flow, the minute layer first recovers the company's reputation by one minute, then runs the pipeline for every active segment in scenario order: one segment runs all its stages before the next segment starts. A segment that is not active runs nothing.
- A segment's minute starts from its own minute inputs (specification_segment_minute_integrals): its customer-minutes of bad service grow when it had traffic and felt an Apdex below its adequacy, by its customers times its active share.
- Then the stages, in this order: satisfaction, signals, churn, acquisition, conversion of a marketing push's visitors. Each stage is one entry of a hook table held in internal/sim/market/market_front.go, one entry per stage, in that order; the table is the only place the order is written.
- Each stage emits its own notices as it runs (customers_lost from churn, customers_won from acquisition and conversion), so the order of notices within a segment follows the order of stages.
- The satisfaction, churn and acquisition hooks run the segment's own trait models as the single segment's minute step does, with the same inputs and the same notices; the acquisition hook gives its model the company's reputation as it is at that point of the minute, so what an earlier segment's stage did to it reaches the later segments the same minute. The signals and conversion hooks are stubs that change nothing. A scenario naming only the simplest models therefore lives every minute bit for bit as with one segment.
- A mechanic fills its stage by replacing that stage's entry and no other. A stage a segment's kind does not use does nothing for that segment (a contract segment's churn).
- After every segment's pipeline: each box's sensor readings, each journey's last-minute Apdex and error rate kept, the conditional events evaluated (specification_conditional_event_state), then every minute integral emptied for the next minute.

## TECHNICAL INTERFACE
internal/sim/market/market_front.go: the per-segment minute pipeline and its hook table, with the stages' work in internal/sim/market/segments_minute.go, called from the minute layer in internal/sim/tick.go.

## EXPECTATION
- Every committed game of one segment replays to its checkpoints, results and streams.
- With two segments, the first segment's customers_lost and customers_won notices of a minute come before the second's.
- Replacing one stage's hook leaves the other stages' results unchanged.
