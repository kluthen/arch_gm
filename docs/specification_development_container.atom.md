---
id: specification_development_container
status: REVIEW
human_name: The development container
tags: [v0.1, architecture, build, toolchain]
parents:
  - [[req_development_environment]]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.1
priority: 2
---

# The development container

## INTENT
The development environment is one container image that describes the toolchain exactly, downloads nothing at build time beyond its pinned base and security updates, and carries nothing but the build tools.

## THE RULE / LOGIC
- .devcontainer/devcontainer.json and .devcontainer/Dockerfile describe it.
- The Dockerfile starts from the pinned golang:1.27.4-trixie image for linux/amd64 (by digest), which already carries make, git and the C compiler the race detector needs, and applies the Debian security updates the pinned image lacks (apt-get update and upgrade) when it builds.
- Its environment sets GOTOOLCHAIN=local, so no toolchain is downloaded, and GOAMD64=v1.
- It uses no devcontainer features: each would be a dependency pulled from a registry.
- The repository is mounted into it; make runs identically inside it and on the host. It holds no agent and no credential.

## TECHNICAL INTERFACE
.devcontainer/devcontainer.json; .devcontainer/Dockerfile; docker build .devcontainer.

## EXPECTATION
- docker build .devcontainer succeeds.
- make check-env lint test pass inside the container with the repository mounted, as on the host.
