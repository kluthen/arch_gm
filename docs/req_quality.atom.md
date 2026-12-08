---
id: req_quality
status: DRAFT
priority: 1
tags: [v0.1, quality]
parents: []
type: REQUIREMENT
layer: BUSINESS
version: 0.1
human_name: Quality: tests to the point, CI, whole-game checks
dependents:
  - [[req_development_environment]]
  - [[req_performance_budget]]
  - [[rule_bugs_fixed_test_first]]
  - [[rule_change_definition_of_done]]
  - [[rule_ci_never_gated_on_wall_clock]]
  - [[rule_golden_replays]]
  - [[rule_targeted_tests_every_push]]
  - [[rule_whole_game_checks_by_hand]]
  - [[specification_make_targets]]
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
make check-env, make test, make golden, make generate, make lint, make bench, make whole-game; the CI workflows ci.yml (every push and pull request) and whole-game.yml (by hand).

## EXPECTATION
CI runs lint, the tests, the generated-files check on every push and pull request, and the development container's check when its inputs change.
