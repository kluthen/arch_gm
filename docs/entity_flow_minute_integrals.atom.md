---
id: entity_flow_minute_integrals
status: REVIEW
type: ENTITY
version: 0.1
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
What runs once a minute reads sums over the whole minute from the flow, so no tick inside the minute is lost.

## THE RULE / LOGIC
- Each tick's flow adds to the current minute: E += λ_1 (offered requests); XE += λ_1 · X; ErrE += λ_1 · error rate; Asum += A(t). A tick without exposure adds nothing to E, XE and ErrE, and its activity to Asum.
- Per box, over the ticks the box was up: the count of those ticks, the sum of its busy share, and the sum of its memory divided by its RAM.
- The simulation reads the integrals at the tick that ends a minute, after that tick's flow, then resets them for the next minute.
- Readers: the customer model (E, XE, Asum), the basic host metrics sensor (the per-box sums), and the omniscient view's minute error rate (ErrE / E).

## TECHNICAL INTERFACE
internal/flow/integrals.go: flow.Minute, the minute integrals (E, XE, ErrE, Asum, and per box, indexed by its step's position on the path, its up ticks, busy sum and memory share sum); Add adds one tick's Output, Reset empties it for the next minute.

## EXPECTATION
- A 20-second outage inside a minute lowers that minute's XE / E, and the down box's tick count for the minute is 40.
- A minute without arrivals has E = 0.
