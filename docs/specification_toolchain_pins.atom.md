---
id: specification_toolchain_pins
status: DRAFT
human_name: The toolchain pins and check-env
parents:
  - [[req_deterministic_simulation]]
  - [[req_development_environment]]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.1, architecture, build, toolchain]
version: 0.1
priority: 2
---

# The toolchain pins and check-env

## INTENT
One Go toolchain version and one target are declared in a few pinned places that move together, and every make call checks them, so a compiler change never slips into a build unnoticed.

## THE RULE / LOGIC
- The pins: go.mod's go 1.27 and toolchain go1.27.4 lines; the development container's Dockerfile FROM line; the game image's build-stage FROM line. Both FROM lines name golang:1.27.4-trixie for linux/amd64, pinned by digest with the tag kept before the @ so check-env can read the version. A newer Go patch release moves all three pins in one change, and the golden replays must then pass unchanged or the change is a model change.
- make check-env stops, naming the cause, unless the go in use is go.mod's toolchain version, the target is linux/amd64, GOAMD64 is v1, and each of the two Dockerfiles that exists names that toolchain's version in its FROM line.
- On the host, GOTOOLCHAIN=auto fetches the pinned toolchain from go.mod's toolchain line; CI installs Go from that line; the development container and the game image's build stage start from the pinned image.

## TECHNICAL INTERFACE
go.mod (go, toolchain lines); .devcontainer/Dockerfile and the repository root Dockerfile (FROM lines); make check-env.

## EXPECTATION
- make check-env passes on the host and inside the development container at the pinned toolchain.
- It stops, naming the cause, under another toolchain (GOTOOLCHAIN=go1.27.3), at GOAMD64=v3, and with a FROM line naming another Go version.
