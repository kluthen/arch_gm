---
id: entity_flow_minute_integrals
status: STABLE
type: ENTITY
version: 0.4
priority: 2
tags: [v0.1, architecture, flow-model]
parents:
  - [[req_flow_model]]
  - [[rule_slow_layers_read_minute_integrals]]
layer: ARCHITECTURE
human_name: The flow minute integrals
dependents: []
---

# The flow minute integrals

## INTENT
What runs once a minute reads sums over the whole minute of the flow's outputs, so no tick inside the minute is lost.

## THE RULE / LOGIC
- Each tick's flow adds to the current minute, per journey of the flow's input: E_j += λ_1 (its offered requests); XE_j += λ_1 · X; ErrE_j += λ_1 · error rate. A tick without exposure adds nothing to a journey's sums. Per active segment: Asum_s += A_s(t), its own activity, every tick.
- Per box, over the ticks the box was up: the count of those ticks, the sum of its busy share, and the sum of its memory divided by its RAM, from the box's own outputs; a box no active journey reaches, and an up box that does not serve (its callers cannot reach it), gives idle readings (busy 0, memory at its base): a box's host metrics follow its own state, never whether it serves. No data for the player comes from the player's reach (rule_player_reaches_site_box), never from these sums; the omniscient view keeps the readings.
- The simulation keeps these integrals (specification_segment_minute_integrals), reads them at the tick that ends a minute, after that tick's flow, then empties them for the next minute. With one segment with one journey they are E, XE, ErrE and Asum of the single journey, bit for bit.
- Readers: the customer model (each segment's weighted E and XE and its Asum, entity_customer_minute_inputs), the basic host metrics sensor (the per-box sums, as flow.BoxMinute), and the omniscient view's minute Apdex and error rate per journey (XE_j / E_j, ErrE_j / E_j).

## TECHNICAL INTERFACE
internal/sim/figures/figures.go (Figures.AddMinute, the boxes', feeding the fleet's sums), internal/sim/market/segments_minute.go (addMinute and addJourneyMinute, the segments' and a journey's minute) and internal/sim/market/push.go (the pushes'): the integrals per journey, per segment and per box, the boxes' sums as flow.BoxMinute (internal/flow/integrals.go: up ticks, busy sum and memory share sum).

## EXPECTATION
- A 20-second outage inside a minute lowers that minute's XE / E, and the down box's tick count for the minute is 40.
- A minute without arrivals has E = 0.
