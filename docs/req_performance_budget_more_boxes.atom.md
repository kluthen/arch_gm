---
id: req_performance_budget_more_boxes
status: STABLE
layer: BUSINESS
dependents:
  - [[specification_cap_scenario_bench]]
type: REQUIREMENT
version: 0.5
priority: 1
human_name: Performance budget with more boxes
tags: [v0.5,performance,quality]
parents:
  - [[req_performance_budget]]
  - [[req_quality]]
---

# Performance budget with more boxes

## INTENT
A bigger map must stay cheap enough to play fast.

## THE RULE / LOGIC
- Every earlier scenario keeps its budget (at most 2 µs a tick for the first scenario, 5 µs for the v0.3 reference).
- The v0.5 reference scenario ticks in at most 10 µs on average (ceiling 30 µs).
- The cap scenario, every cap full, ticks in at most 100 µs on average (ceiling 250 µs); the caps come down until it does.
- The promise of a live game at x10,000 achieved at least 95% applies to a scenario whose mean tick is within 95 µs; beyond it the speed shown is the speed achieved.

## TECHNICAL INTERFACE
make bench.

## EXPECTATION
The benchmarks meet these budgets on the reference machine.
