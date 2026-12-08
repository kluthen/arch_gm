---
id: rule_targeted_tests_every_push
status: DRAFT
type: RULE
version: 0.1
priority: 2
human_name: Targeted tests on every push
tags: [v0.1, quality, ci]
dependents:
  - [[specification_ci_jobs]]
layer: BUSINESS
parents:
  - [[req_quality]]
---

# Targeted tests on every push

## INTENT
Every push is checked quickly.

## THE RULE / LOGIC
On every push and pull request CI runs, all through make, so make check-env holds each job to the pinned toolchain and to linux/amd64 at GOAMD64=v1: lint (formatting, vet, and a build at GOAMD64=v3 that must fail); every test marked "every push", with the race detector on the packages outside the simulation set; a regeneration of the generated files followed by a check that nothing changed; and, when the development container, go.mod or the Makefile changed, a build of the development container with make check-env run inside it. No test runs on any other architecture.

## TECHNICAL INTERFACE
.github/workflows/ci.yml; make check-env, make lint, make test, make generate.

## EXPECTATION
A push that uses math/rand or math.Exp in a simulation package, or builds for another target or level, fails CI.
