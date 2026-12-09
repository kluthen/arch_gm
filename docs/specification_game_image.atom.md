---
id: specification_game_image
status: REVIEW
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
- Dockerfile at the repository root, two stages, each FROM pinned by its linux/amd64 digest with the tag kept before the @ (so make check-env reads the golang version) and a constant --platform=linux/amd64, which its first line, # check=skip=FromPlatformFlagConstDisallowed, keeps the build check from warning about. Build stage: golang:1.27.5-trixie, the development container's base; archgm built through the Makefile (make build, so make check-env applies), static (CGO_ENABLED=0), linux/amd64, GOAMD64=v1, GOTOOLCHAIN=local. Runtime stage: gcr.io/distroless/static-debian13:nonroot: no shell, no package manager, run as user 65532:65532 (nonroot). The image is about 17 MB (16.9 MB as built).
- The references are generated in the build stage by its own archgm catalog with make generate's arguments (--audience gm and --audience player, --format md), so they are byte for byte the committed ones while the build context holds nothing of .claude/.
- The runtime layout: /usr/local/bin/archgm, the binary; /game/scenarios/, the repository's scenarios/ folder as committed, every scenario folder with its playtest/; /game/reference/, catalog.md (the game master's catalogue) and reference.md (the player reference) from the build stage, and schema/, the repository's committed JSON Schemas; /data, a volume, the server's data directory, owned by and writable by 65532.
- The default command: archgm serve --addr 0.0.0.0:8765 --data /data --scenarios /game/scenarios, with ARCHGM_PUBLIC_ADDR=127.0.0.1:8765 in the image's environment and port 8765 exposed. It passes no --author, so the omniscient view, save downloads and creating a game from a document or a save are refused; an author may start the image with --author.
- The one command that starts it: docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm, after docker build -t arch_gm . The container binds 0.0.0.0 inside and is published on the host's loopback only. A player plays through the host's archgm game, whose default server is 127.0.0.1:8765, or through docker exec <container> archgm game. Published on another host port, the server needs that address as its public one (-e ARCHGM_PUBLIC_ADDR=127.0.0.1:<port>), or it refuses the client's Host with forbidden_origin; the host's client is then pointed there with `ARCHGM_SERVER=http://127.0.0.1:<port>`.
- Stopping the container sends a terminate signal: a normal shutdown, every running game left and saved with shutdown in its live log; a new container on the same volume reloads every unfinished game, stopped until joined.
- .dockerignore keeps out of the build context .git, bin/, .archgm/, .playtest/, .claude/, .agent/, docs/, specs/ and ui_ux/; the image holds none of them, nor the playtest launcher or any agent.
- make image-check (tools/image-check.sh), by hand and as make whole-game's sixth step, never in CI, checks the image as built: linux/amd64, a non-root user; nothing .dockerignore leaves out under /game or /data; /game/reference/ byte for byte the committed references and schemas; a game played through the host's client on a free loopback port with ARCHGM_PUBLIC_ADDR set to it; the omniscient view refused; the save and shutdown written on stop, and the game found by a new container on the same volume. Then it removes the containers, the volume and the image. It plays the image's own first-server, or a scenarios folder bind-mounted read-only over /game/scenarios (IMAGE_SCENARIOS and IMAGE_SCENARIO; the fixture testdata/scenarios/valid/, idle-run-won). Nothing is tagged for or pushed to a registry.

## TECHNICAL INTERFACE
Dockerfile, .dockerignore (repository root); docker build -t arch_gm .; docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm; /usr/local/bin/archgm, /game/scenarios/, /game/reference/{catalog.md, reference.md, schema/}, /data; ARCHGM_PUBLIC_ADDR, ARCHGM_SERVER; make image-check [IMAGE_SCENARIOS=<dir> IMAGE_SCENARIO=<id>], tools/image-check.sh [<scenarios-dir> <scenario-id>]; make whole-game (tools/whole-game.sh, step 6); make check-env (tools/check-env.sh reads the Dockerfile's golang FROM line).

## EXPECTATION
docker build succeeds from a clean clone; the image is linux/amd64 and runs as user 65532; its /game/reference/ is byte for byte the committed references and schemas; started with its default command it serves a game the host's client creates, joins, acts in, waits on and leaves, and refuses the omniscient view; published on another port with ARCHGM_PUBLIC_ADDR set to it, the client reaches it there; stopping it writes every game's save with shutdown in its live log, and a new container on the same volume finds the game; the image holds none of the paths .dockerignore leaves out under /game or /data; make image-check passes on the image's own first-server and on a fixture folder bind-mounted over /game/scenarios.
