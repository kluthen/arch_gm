---
id: req_performance_budget_sites_and_hardware
status: DRAFT
type: REQUIREMENT
layer: BUSINESS
priority: 2
human_name: Performance budget with sites and hardware
tags: [v0.4, performance, quality]
parents:
  - [[req_performance_budget]]
  - [[req_quality]]
version: 0.4
dependents:
  - [[specification_hardware_instants_queue]]
---

# Performance budget with sites and hardware

## INTENT
Hardware adds nothing to a quiet tick's cost worth measuring.

## THE RULE / LOGIC
- first-server keeps its budget.
- The v0.4 reference scenario (the richest customer models plus sites and hardware) ticks in at most 5 µs on average and validates in at most 3 minutes.
- A quiet tick adds one comparison: the clock against the earliest pending hardware instant.

## TECHNICAL INTERFACE
archgm bench; make bench (BENCH_SCENARIOS holds testdata/scenarios/valid/v04-reference); the Go benchmarks BenchmarkTickV04Reference and BenchmarkTickHardware against BenchmarkTickHardwareLeftOut (internal/sim/bench_test.go); testdata/scenarios/valid/v04-reference, the reference scenario.

## EXPECTATION
The benchmark meets both budgets on the reference machine.
