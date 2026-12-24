---
id: module_sim_figures
status: DRAFT
tags: [v0.6, monitoring]
dependents: []
type: MODULE
layer: ARCHITECTURE
human_name: sim/figures: adds up the minute
parents:
  - [[rule_box_request_figures]]
  - [[rule_figures_read_once_a_minute]]
  - [[rule_slow_layers_read_minute_integrals]]
version: 0.6
priority: 2
---

# sim/figures: adds up the minute

## INTENT
A figure is not a tool: one package adds up, over the minute, what happened, and knows neither who is watching nor how a figure is gated.

## THE RULE / LOGIC
- internal/sim/figures adds up, over the minute, what each watched box and journey did. It owns the current minute's sums and the last minute's readings of requests, errors, response time, disk busy share, logged errors and logged warnings.
- It owns the rule that says whether a box is up for its minute sums, which the coordinator does not hold, and feeds the fleet's existing sums by a command; the fleet hands out no storage for them, and the saved bytes do not move.
- A box's memory share takes its resident memory from traffic's read of that box, never from its base size itself. That read also fills the flow's input and answers for a box no request reaches, so a host cut off keeps the gauge its tools' memory gives it.
- No sum is kept for what nobody watches.
- It reads traffic, the boxes' life and the boxes, imports neither monitoring nor tools, and is joined to monitoring by the coordinator's adapters.

## TECHNICAL INTERFACE
internal/sim/figures. Its place in the order: after traffic, workloads, durability, market and books, below tools and the coordinator. It joins the package direction, ownership and determinism checks.

## EXPECTATION
- No rule on a box's state is left in the coordinator's tick.
