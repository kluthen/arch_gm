---
id: specification_game_image
status: DRAFT
tags: [v0.1, architecture, image, server]
parents:
  - [[req_game_image]]
  - [[rule_host_and_origin_checked]]
  - [[rule_server_loopback_by_default]]
layer: ARCHITECTURE
human_name: The game image: layout and command
dependents: []
type: SPECIFICATION
version: 0.1
priority: 2
---

# The game image: layout and command

## INTENT
Anyone builds the whole game into one image from the repository and serves it with one command, as a non-root process that keeps its games on a volume and exposes nothing beyond the host's loopback.

## THE RULE / LOGIC
- Dockerfile at the repository root, two stages, each FROM pinned by its linux/amd64 digest with the tag kept before the @ (so make check-env reads the golang version). Build stage: golang:1.27.4-trixie; archgm built through the Makefile (make check-env applies), static (CGO_ENABLED=0), linux/amd64, GOAMD64=v1. Runtime stage: gcr.io/distroless/static-debian13:nonroot: no shell, no package manager, run as its non-root user (nonroot, 65532).
- The runtime layout: /usr/local/bin/archgm, the binary; /game/scenarios/, the repository's scenarios/ folder as committed, every scenario folder with its playtest/; /game/reference/, the game master's catalogue (catalog.md) and the player reference (reference.md), byte for byte what make generate writes, and schema/, the repository's committed JSON Schemas; /data, a volume, the server's data directory, owned by and writable by the image's user.
- The default command: archgm serve --addr 0.0.0.0:8765 --data /data --scenarios /game/scenarios, with ARCHGM_PUBLIC_ADDR=127.0.0.1:8765 in the image's environment and port 8765 exposed. It passes no --author, so the omniscient view, save downloads and creating a game from a document or a save are refused; an author may start the image with --author.
- The one command that starts it: docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm, after docker build -t arch_gm . The container binds 0.0.0.0 inside and is published on the host's loopback only. A player plays through the host's archgm game, whose default server is 127.0.0.1:8765, or through docker exec <container> archgm game. A published port other than 8765 needs ARCHGM_PUBLIC_ADDR set to it, or the server refuses the client's Host with forbidden_origin.
- Stopping the container sends a terminate signal: a normal shutdown, every running game left and saved with shutdown in its live log; a new container on the same volume reloads every unfinished game, stopped until joined.
- .dockerignore keeps out of the build context .git, bin/, .archgm/, .playtest/, .claude/, docs/, specs/ and ui_ux/; the image holds none of them, nor the playtest launcher or any agent.
- make image-check (tools/image-check.sh), run by make whole-game and by hand: builds the image, starts it on a free loopback port with a fresh volume, plays through the host's client (game new, join, one act, wait, leave), stops the container, starts a new one on the same volume and finds the game there, then removes the containers, the volume and the image. The image is built locally only; nothing is tagged for or pushed to a registry.

## TECHNICAL INTERFACE
Dockerfile, .dockerignore (repository root); docker build -t arch_gm .; docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm; /usr/local/bin/archgm, /game/scenarios/, /game/reference/{catalog.md, reference.md, schema/}, /data; ARCHGM_PUBLIC_ADDR; make image-check, tools/image-check.sh; make whole-game; make check-env (tools/check-env.sh reads the Dockerfile's golang FROM line).

## EXPECTATION
docker build succeeds from a clean clone; the image is linux/amd64 and runs as a non-root user; started with its default command it serves a game the host's client creates, joins, acts in, waits on and leaves, and refuses the omniscient view; stopping it writes every game's save with shutdown in its live log, and a new container on the same volume finds the game; the image holds none of the paths .dockerignore leaves out; make image-check passes.
