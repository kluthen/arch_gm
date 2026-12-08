---
id: specification_ci_jobs
status: DRAFT
version: 0.1
priority: 2
tags: [v0.1, architecture, ci]
type: SPECIFICATION
layer: ARCHITECTURE
human_name: The CI jobs
parents:
  - [[rule_ci_never_gated_on_wall_clock]]
  - [[rule_targeted_tests_every_push]]
dependents: []
---

# The CI jobs

## INTENT
Every push and pull request is checked by the same make targets a developer runs, and nothing in CI fails on speed.

## THE RULE / LOGIC
- .github/workflows/ci.yml runs on every push and pull request, with four jobs, each through make so check-env holds it to the pinned toolchain and target:
  - lint: make lint;
  - test: make test, with Go installed from go.mod's toolchain line;
  - generated: make generate, then git diff --exit-code;
  - devcontainer: only when .devcontainer/, go.mod or the Makefile changed, builds the development container and runs make check-env inside it.
- Actions are pinned by commit.
- No job fails on a timing; jobs may print timings.
- The whole-game checks have their own workflow, .github/workflows/whole-game.yml, started by hand.

## TECHNICAL INTERFACE
.github/workflows/ci.yml; .github/workflows/whole-game.yml.

## EXPECTATION
- ci.yml has exactly the four jobs lint, test, generated and devcontainer, the last one conditional on its inputs changing.
- No step in ci.yml compares a duration to a threshold.
