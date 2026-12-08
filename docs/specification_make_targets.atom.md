---
id: specification_make_targets
status: DRAFT
version: 0.1
priority: 2
human_name: The make targets
tags: [v0.1, architecture, build]
parents:
  - [[req_development_environment]]
  - [[req_quality]]
type: SPECIFICATION
layer: ARCHITECTURE
dependents: []
---

# The make targets

## INTENT
Every build, test and check runs through one entry point, make, held to one toolchain and one target wherever it is called: on the host, in the development container, in CI.

## THE RULE / LOGIC
- The Makefile exports GOOS=linux, GOARCH=amd64 and GOAMD64=v1.
- Every target runs check-env first and stops if it fails.
- Targets: check-env (the toolchain and target check of specification_toolchain_pins); build (bin/archgm, and bin/playtest once the playtest launcher exists); test (every test marked every push, with the race detector on the packages outside the simulation set); lint (gofmt, go vet, and a build at GOAMD64=v3 that must fail); generate (rewrites every generated file); golden (rewrites the golden replays); bench (the performance benchmark); whole-game (the whole-game checks, run by hand, never in CI's per-push workflow).
- A target exists once the thing it runs exists: generate starts empty and grows as generated files appear.

## TECHNICAL INTERFACE
Makefile; make check-env | build | test | lint | generate | golden | bench | whole-game; bin/archgm, bin/playtest.

## EXPECTATION
- make build produces bin/archgm.
- Every target fails before doing its work when check-env fails.
- make lint fails if the build at GOAMD64=v3 succeeds.
