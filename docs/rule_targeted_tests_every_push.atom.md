---
id: rule_targeted_tests_every_push
status: DRAFT
type: RULE
version: 0.1
priority: 2
human_name: Targeted tests on every push, on both architectures
tags: [v0.1, quality, ci]
dependents: []
layer: BUSINESS
parents:
  - [[req_quality]]
---

# Targeted tests on every push, on both architectures

## INTENT
Every push is checked quickly and on both architectures the game must replay on.

## THE RULE / LOGIC
On every push and pull request CI runs: lint (formatting, vet, the determinism analyzer); every test marked "every push" on amd64, with the race detector on the packages outside the simulation set; the same tests on arm64, the short golden set included; and a regeneration of the generated files followed by a check that nothing changed. arm64 runs under user-mode emulation on the amd64 runner by default (which executes the arm64 instructions the compiler emitted, fused multiply-adds included, with their exact arm64 results), or natively when a repository variable names a native arm64 runner; the workflow works either way.

## TECHNICAL INTERFACE
.github/workflows/ci.yml; make test-arm64 runs the emulated form locally; repository variable ARM64_RUNNER.

## EXPECTATION
A float product left unrounded in a simulation package fails CI on arm64 or in the analyzer.
