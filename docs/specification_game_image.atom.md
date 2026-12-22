---
id: specification_game_image
status: STABLE
tags: [v0.1, architecture, image, server]
parents:
  - [[req_game_image]]
  - [[rule_host_and_origin_checked]]
  - [[rule_server_loopback_by_default]]
layer: ARCHITECTURE
human_name: The game image: layout and command
dependents: []
type: SPECIFICATION
version: 0.4
priority: 2
---

# The game image: layout and command

## INTENT
Anyone builds the whole game into one image from the repository and serves it with one command, as a non-root process that keeps its games on a volume and exposes nothing beyond the host's loopback.

## THE RULE / LOGIC
- Dockerfile at the repository root, three stages, each FROM pinned by its linux/amd64 digest with the tag kept before the @ (so make check-env reads the golang and node versions) and a constant --platform=linux/amd64, which its first line, # check=skip=FromPlatformFlagConstDisallowed, keeps the build check from warning about. Web stage: node:26.15.1-trixie-slim, the development container's Node, with npm 12.2.3 (web/package.json's engines.npm) installed over it; the UI's dependencies installed with npm ci from the committed lockfile under web/.npmrc's rules, ui_ux/ui_common.css (the design tokens) copied beside web/, and npm run build writing internal/webui/dist. Build stage: golang:1.27.5-trixie, the development container's base; the UI copied from the web stage into internal/webui/dist, and archgm built through the Makefile's Go half (make build-go, the webui-tagged build, so make check-env's Go part applies), static (CGO_ENABLED=0), linux/amd64, GOAMD64=v1, GOTOOLCHAIN=local. Runtime stage: gcr.io/distroless/static-debian13:nonroot: no shell, no package manager, no Node, run as user 65532:65532 (nonroot). The image is about 17.6 MB (17,575,166 B as built); the embedded UI adds 355,376 B to the binary.
- The references are generated in the build stage by its own archgm catalog with make generate's arguments (--audience gm and --audience player, --format md), so they are byte for byte the committed ones while the build context holds nothing of .claude/.
- The runtime layout: /usr/local/bin/archgm, the binary, which serves the UI; /game/scenarios/, the repository's scenarios/ folder as committed, every scenario folder with its playtest/; /game/hardware/, the repository's hardware/ folder (the hardware catalogue, specification_hardware_directory); /game/reference/, catalog.md (the game master's catalogue) and reference.md (the player reference) from the build stage, and schema/, the repository's committed JSON Schemas; /data, a volume, the server's data directory, owned by and writable by 65532.
- The default command: archgm serve --addr 0.0.0.0:8765 --data /data --scenarios /game/scenarios --hardware /game/hardware, with ARCHGM_PUBLIC_ADDR=127.0.0.1:8765 in the image's environment and port 8765 exposed. It passes no --author, so the omniscient view, save downloads and creating a game from a document or a save are refused; an author may start the image with --author.
- The one command that starts it: docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm, after docker build -t arch_gm . The container binds 0.0.0.0 inside and is published on the host's loopback only. A player plays through the host's archgm game, whose default server is 127.0.0.1:8765, or through docker exec <container> archgm game. Published on another host port, the server needs that address as its public one (-e ARCHGM_PUBLIC_ADDR=127.0.0.1:<port>), or it refuses the client's Host with forbidden_origin; the host's client is then pointed there with `ARCHGM_SERVER=http://127.0.0.1:<port>`.
- Stopping the container sends a terminate signal: a normal shutdown, every running game left and saved with shutdown in its live log; a new container on the same volume reloads every unfinished game, stopped until joined.
- .dockerignore keeps out of the build context .git, bin/, .archgm/, .playtest/, .claude/, .agent/, docs/, specs/, ui_ux/* except ui_ux/ui_common.css, and the UI's host outputs web/node_modules/, web/test-results/, web/playwright-report/ and internal/webui/dist/ (the web stage installs and builds its own); the image holds none of them, nor the playtest launcher or any agent.
- make image-check (tools/image-check.sh), by hand and as make whole-game's sixth step, never in CI, checks the image as built: linux/amd64, a non-root user; nothing .dockerignore leaves out under /game or /data; /game/reference/ byte for byte the committed references and schemas; /game/hardware/ byte for byte the repository's hardware/, and the default command naming --hardware /game/hardware; a game played through the host's client on a free loopback port with ARCHGM_PUBLIC_ADDR set to it; the omniscient view refused; the save and shutdown written on stop, and the game found by a new container on the same volume; then the UI step on a new container on the same volume, first-server played to its end in the browser on Chromium, then on Firefox, each browser's outcome reported. Then it removes the containers, the volume and the image. It plays the image's own first-server, or a scenarios folder bind-mounted read-only over /game/scenarios (IMAGE_SCENARIOS and IMAGE_SCENARIO; the fixture testdata/scenarios/valid/, idle-run-won), and the hardware/ folder beside it, when there is one, over /game/hardware, with which the UI step is skipped and says so. Nothing is tagged for or pushed to a registry.

## TECHNICAL INTERFACE
Dockerfile (stages web, build and the runtime), .dockerignore (repository root); docker build -t arch_gm .; docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm; /usr/local/bin/archgm, /game/scenarios/, /game/hardware/, /game/reference/{catalog.md, reference.md, schema/}, /data; ARCHGM_PUBLIC_ADDR, ARCHGM_SERVER; make build-go; make image-check [IMAGE_SCENARIOS=<dir> IMAGE_SCENARIO=<id>], tools/image-check.sh [<scenarios-dir> <scenario-id>], IMAGE_CHECK_REPORT (one line per browser of the UI step); make whole-game (tools/whole-game.sh, step 6); make check-env (tools/check-env.sh reads the Dockerfile's golang and node FROM lines).

## EXPECTATION
docker build succeeds from a clean clone; the image is linux/amd64, runs as user 65532 and holds no Node; its /game/reference/ is byte for byte the committed references and schemas, and its /game/hardware/ the repository's hardware/; started with its default command it serves the UI and a game the host's client creates, joins, acts in, waits on and leaves, and refuses the omniscient view; published on another port with ARCHGM_PUBLIC_ADDR set to it, the client reaches it there; stopping it writes every game's save with shutdown in its live log, and a new container on the same volume finds the game; the image holds none of the paths .dockerignore leaves out under /game or /data; make image-check passes on the image's own first-server, its UI step passing on Chromium and on Firefox, and on a fixture folder bind-mounted over /game/scenarios, its UI step skipped.
