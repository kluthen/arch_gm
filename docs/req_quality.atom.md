---
id: req_quality
status: STABLE
priority: 1
tags: [v0.1, quality]
parents: []
type: REQUIREMENT
layer: BUSINESS
version: 0.1
human_name: Quality: tests to the point, CI, whole-game checks
dependents:
  - [[req_performance_budget]]
  - [[req_performance_budget_customers_in_depth]]
  - [[req_performance_budget_more_boxes]]
  - [[req_performance_budget_sites_and_hardware]]
  - [[rule_golden_replays]]
  - [[rule_whole_game_checks_by_hand]]
  - [[specification_quality_shared_lists]]
  - [[specification_sim_join_reads]]
  - [[specification_sim_package_views]]
---

# Quality: tests to the point, CI, whole-game checks

## INTENT
Confidence that the engine is right and stays deterministic, at a cost that keeps every push fast: tests stay to the point.

## THE RULE / LOGIC
- Every push runs the tests that target what changed, on small inputs, on the one supported platform.
- Full scenarios are not played at every push, nor at every milestone, but by dedicated whole-game checks run by hand.
- The LLM playtest is never automated.
- Test layers: unit (each package, the flow equations against exact closed forms, the engine's exponential against the standard library's, the random generator's fixed vectors, money and billing at their limits, the customer model's accumulators); invariants (randomised checks over seeded inputs); loader fuzzing; validator fixtures; determinism (golden replays, snapshots, the determinism rules' source test); alerts and live play (with the clock injected); server guards; command line and HTTP end to end; generated files; whole-game checks, the game image included; the playtest summary.

## TECHNICAL INTERFACE
The test suites; the whole-game checks.

## EXPECTATION
The tests that target a change run on every push; full scenarios run only in the whole-game checks.
