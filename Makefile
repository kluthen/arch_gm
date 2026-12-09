# The one entry point for building and checking arch_gm (MS §5.5). Every
# target runs check-env first, here, in the development container and in CI.

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := build

# The one target. Set only when unset, so that check-env sees and refuses
# another target or level coming from the environment.
export GOOS ?= linux
export GOARCH ?= amd64
export GOAMD64 ?= v1

MODULE := github.com/kluthen/arch_gm

# The packages tested without the race detector (MS §17.2): the simulation
# packages (MS §5.1) and the validator. A package joins this list only if it
# starts no goroutine; a chunk adding a simulation package lists it here as
# well as in internal/detmath's rules test.
NO_RACE_PKGS := sim detmath rng money flow customers ledger content validate

.PHONY: check-env build test lint generate bench golden whole-game image-check

check-env:
	@tools/check-env.sh

build: check-env
	go build -o bin/archgm ./cmd/archgm
	go build -o bin/playtest ./tools/playtest

test: check-env
	go test -race $(filter-out $(addprefix $(MODULE)/internal/,$(NO_RACE_PKGS)),$(shell go list ./...))
	$(if $(NO_RACE_PKGS),go test $(addprefix ./internal/,$(NO_RACE_PKGS)))

lint: check-env
	@unformatted=$$("$$(go env GOROOT)/bin/gofmt" -l $$(go list -f '{{.Dir}}' ./...)); \
	if [ -n "$$unformatted" ]; then echo "gofmt: not formatted:" >&2; echo "$$unformatted" >&2; exit 1; fi
	go vet ./...
	@# The engine builds only at GOAMD64=v1 (MS §6.5): a build at v3 must
	@# fail, on internal/detmath's constraint, with its message.
	@if out=$$(GOAMD64=v3 go build ./... 2>&1); then \
		echo "lint: a build at GOAMD64=v3 succeeded; it must fail (MS §6.5)" >&2; exit 1; \
	elif ! grep -qF "arch_gm builds only for linux/amd64 at GOAMD64=v1" <<<"$$out"; then \
		echo "lint: a build at GOAMD64=v3 failed without the platform requirement's message:" >&2; echo "$$out" >&2; exit 1; \
	fi; \
	echo "lint: a build at GOAMD64=v3 fails, as required"

# The tick budget (MS §17.4): archgm bench on a scenario, by default the
# §10.4 example's six weeks, then the Go benchmark of the same loop. The
# figures that count are taken on the reference machine.
BENCH_SCENARIO ?= testdata/scenarios/valid/first-server/scenario.yaml

bench: build
	bin/archgm bench $(BENCH_SCENARIO)
	go test -run '^$$' -bench . -benchmem ./internal/sim

# Rewrites the golden replays (MS §15.3), the short set and the whole-game
# set: each hand-written case rebuilt from its scenario.yaml and
# actions.json, each recorded case re-recorded, and a reference solution of
# the whole-game set that no longer wins reported, naming its new end. The
# flag is the golden test's own, so it runs in that package only. A change
# to the files is a model change, said in its commit message.
golden: check-env
	go test -timeout 0 -tags wholegame ./internal/save/ -run '^(TestGolden|TestWholeGame)$$' -update-golden

# The whole-game checks (MS §17.1, §17.2), by hand only, never in CI's
# every-push jobs: archgm validate on every scenario, archgm replay
# --verify on every reference solution and playtest game, the whole-game
# golden set, every fuzz target for FUZZ_TIME, archgm bench on every
# scenario, and the game image's check (image-check, on the image's own
# scenarios). With no scenario yet each step but the image's says it had
# nothing to check. The folders can point elsewhere, at a fixture:
#   make whole-game WHOLE_GAME_SCENARIOS=<dir> WHOLE_GAME_SET=<dir>
WHOLE_GAME_SCENARIOS ?= scenarios
WHOLE_GAME_SET ?= testdata/wholegame
FUZZ_TIME ?= 1m

whole-game: build
	WHOLE_GAME_SCENARIOS=$(WHOLE_GAME_SCENARIOS) WHOLE_GAME_SET=$(WHOLE_GAME_SET) FUZZ_TIME=$(FUZZ_TIME) tools/whole-game.sh

# The game image's check (MS §5.7), by hand and in make whole-game, never in
# CI: builds the image, plays a game through the host's client against it,
# restarts it on the same volume, compares its references, then removes
# everything it made. By default it plays the image's own scenarios
# (first-server); a scenarios folder bind-mounted over them instead:
#   make image-check IMAGE_SCENARIOS=testdata/scenarios/valid IMAGE_SCENARIO=idle-run-won
IMAGE_SCENARIOS ?=
IMAGE_SCENARIO ?=

image-check: build
	tools/image-check.sh $(if $(IMAGE_SCENARIOS),$(IMAGE_SCENARIOS) $(or $(IMAGE_SCENARIO),$(error IMAGE_SCENARIO names the scenario played from IMAGE_SCENARIOS)))

# Rewrites every generated file. The list grows with the chunks that
# generate, and CLAUDE.md lists the same files.
generate: check-env
	go run ./cmd/archgm schema api > schema/api-v1.schema.json.tmp
	mv schema/api-v1.schema.json.tmp schema/api-v1.schema.json
	go run ./cmd/archgm schema scenario > schema/scenario-v1.schema.json.tmp
	mv schema/scenario-v1.schema.json.tmp schema/scenario-v1.schema.json
	go run ./cmd/archgm schema save > schema/save-v1.schema.json.tmp
	mv schema/save-v1.schema.json.tmp schema/save-v1.schema.json
	go run ./cmd/archgm schema stream > schema/stream-v1.schema.json.tmp
	mv schema/stream-v1.schema.json.tmp schema/stream-v1.schema.json
	go run ./cmd/archgm schema validation-report > schema/validation-report-v1.schema.json.tmp
	mv schema/validation-report-v1.schema.json.tmp schema/validation-report-v1.schema.json
	mkdir -p .claude/skills/scenario-catalog .claude/skills/player-cli
	go run ./cmd/archgm catalog --audience gm --format md > .claude/skills/scenario-catalog/catalog.md.tmp
	mv .claude/skills/scenario-catalog/catalog.md.tmp .claude/skills/scenario-catalog/catalog.md
	go run ./cmd/archgm catalog --audience player --format md > .claude/skills/player-cli/reference.md.tmp
	mv .claude/skills/player-cli/reference.md.tmp .claude/skills/player-cli/reference.md
