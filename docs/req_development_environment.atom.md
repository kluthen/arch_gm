---
id: req_development_environment
status: DRAFT
version: 0.1
tags: [v0.1, quality, toolchain]
parents:
  - [[req_quality]]
type: REQUIREMENT
layer: BUSINESS
priority: 2
human_name: One development environment
dependents:
  - [[specification_development_container]]
  - [[specification_make_targets]]
  - [[specification_toolchain_pins]]
---

# One development environment

## INTENT
The build and the tests behave the same wherever make is called: in the development container, on the host, in CI and in the game image's build.

## THE RULE / LOGIC
- One development environment, described by .devcontainer/: the official Go image at the pinned toolchain, linux/amd64, GOTOOLCHAIN=local (nothing is downloaded), GOAMD64=v1.
- It is the single description of the toolchain: make check-env holds the host, CI and the game image's build to its pins, so make works identically inside the container and on the host.
- Builds and tests run wherever make is called. Claude Code (developer sessions, the game master, the playtester) runs on the host, never in the container; the container holds no agent and no credential.

## TECHNICAL INTERFACE
.devcontainer/devcontainer.json and .devcontainer/Dockerfile; make check-env.

## EXPECTATION
- make check-env passes inside the development container and on the host at the pinned toolchain, and stops on any other toolchain, target or level.
- When .devcontainer/, go.mod or the Makefile changes, CI builds the development container and runs make check-env inside it.
