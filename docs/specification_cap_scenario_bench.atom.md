---
id: specification_cap_scenario_bench
status: REVIEW
priority: 2
human_name: The cap scenario and the bench that sets the caps
tags: [v0.5,architecture,performance,caps,bench]
parents:
  - [[req_performance_budget_more_boxes]]
  - [[rule_topology_caps_are_performance_limits]]
type: SPECIFICATION
dependents: []
layer: ARCHITECTURE
version: 0.5
---

# The cap scenario and the bench that sets the caps

## INTENT
The caps are set by measurement: one committed scenario with every cap full is benched against its budget, so a cap comes down only because a figure says so.

## THE RULE / LOGIC
- The cap scenario fills every cap at once: 64 boxes, 16 segments, 6 journeys in a segment, 12 steps in a call tree, 32 workloads, 16 third parties, and 16 backup policies with three targets each, with one restore running per box that holds data. It validates, with no refusal, at the caps as they stand.
- make bench runs, beside the earlier scenarios, the v0.5 reference scenario and the cap scenario, each through archgm bench and the Go benchmark of the same loop; a further benchmark runs the cap scenario with a restore on every box that holds data. The reference scenario's budget is 10 us a tick on average with a ceiling of 30 us; the cap scenario's is 100 us on average with a ceiling of 250 us. Transfers are counted at their bound.
- When the cap scenario misses its budget, the caps come down until it meets it: steps per tree and journeys per segment first, each a constant of the scenario package (the policies cap, a constant of the policy registry), lowered with the decision logged; no format version changes. The cap scenario is then rewritten to the lowered caps, so it stays a scenario at every cap.
- The caps in force, and the figures that set them, are those the benchmark gave on the reference machine at the chunk's gate and again at the release gate; the validator refuses above them, naming the cap.
- Measured, one run of archgm bench on the cap scenario (AMD Ryzen 5 PRO 8640HS, go1.27.5 linux/amd64, GOAMD64=v1): 75,801 ns a tick on average at 12 steps per tree and 6 journeys per segment, against 228 us at the earlier caps of 16 steps and 12 journeys. The ceiling of 250 us is not measured; the budget's average is what set the caps.
- The quiescent macro-step's trigger is read on the reference scenarios, not on the cap scenario.

## TECHNICAL INTERFACE
testdata/scenarios/valid/caps/scenario.yaml (the cap scenario), the v0.5 reference scenario under scenarios/api-gateway/, the Makefile's bench target and its scenario list, internal/sim/bench_test.go (the benchmarks), internal/scenario/types.go (the cap constants), internal/registry/policy.go (the policies cap), internal/scenario/semantics.go (the checks). The measured figures and the caps they set are recorded here when measured.

## EXPECTATION
- make bench reports the reference scenario within 10 us a tick on average and 30 us at its ceiling, and the cap scenario within 100 us and 250 us, or the caps are lowered until it does.
- The cap scenario validates at the caps in force, and the same scenario with one item more is refused, naming the cap.
- Every earlier scenario keeps its budget.
