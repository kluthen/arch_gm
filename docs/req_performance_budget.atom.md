---
id: req_performance_budget
status: STABLE
version: 0.3
priority: 1
human_name: Performance budget, measured
tags: [v0.1, quality, performance]
dependents:
  - [[req_performance_budget_customers_in_depth]]
  - [[req_performance_budget_more_boxes]]
  - [[req_performance_budget_sites_and_hardware]]
  - [[rule_topology_caps_are_performance_limits]]
type: REQUIREMENT
layer: BUSINESS
parents:
  - [[req_quality]]
---

# Performance budget, measured

## INTENT
The game must be fast enough to run at x10,000 and to validate quickly; the cost per tick is measured, not assumed.

## THE RULE / LOGIC
archgm bench runs a scenario headless and reports nanoseconds per tick, overall and per layer, and ticks per second; a Go benchmark runs the same loop. Budgets are measured on the reference machine (the owner's development machine, whose processor and Go version are recorded with the figures):
- mean tick on the simplest scenario's topology (one segment, one journey) at most 2 µs (ceiling 10 µs);
- idle run of a six-week scenario (3.6 million ticks) at most 10 s;
- full validation of the simplest scenario at most 60 s;
- load and resume from a snapshot, at any point of a game up to 366 days, at most 1 s;
- a full verified replay of a 60-day game without snapshot at most 15 s;
- a live game at x10,000 achieves at least 95% of its target;
- a player's request in a live game, at any speed, applied or answered within 50 ms;
- memory for a one-year game held by the server at most 200 MB.
A scenario of the richer customer model has its own budget beside these. A quiescent macro-step is built only when a measured mean tick on a supported topology exceeds its ceiling, or a year-long validation exceeds 10 minutes. The measured figures are recorded in the release notes.

## TECHNICAL INTERFACE
archgm bench <scenario.yaml> [--days <n>]; make bench.

## EXPECTATION
On the reference machine the measured figures meet each budget, or the corresponding remedy is built.
