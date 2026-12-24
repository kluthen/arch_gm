# The one entry point for building and checking arch_gm (MS §5.5, §11.3).
# Every target runs check-env first, here, in the development container and
# in CI: the whole of it (Go, Node, npm, Playwright) when the target runs
# Node, its Go part (check-env-go) when it runs Go alone, so that CI's Go
# jobs need no Node.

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
NO_RACE_PKGS := calendar sim detmath rng money flow customers ledger content validate hardware registry scenario
# The packages that start goroutines: a wave gate's race check (make test-race).
RACE_PKGS := cli httpapi live stream

.PHONY: check-env check-env-go web web-deps build build-go test test-go test-race test-web lint lint-go lint-web quality quality-baseline quality-chunk e2e check-lockfile check-reports generate bench golden whole-game image-check

check-env:
	@tools/check-env.sh

check-env-go:
	@tools/check-env.sh --go-only

# The UI's dependencies, installed with npm ci from the committed lockfile
# (MS §11.2), again whenever the lockfile or the manifest changes.
WEB_DEPS := web/node_modules/.package-lock.json

$(WEB_DEPS): web/package-lock.json web/package.json web/.npmrc
	npm --prefix web ci --no-audit --no-fund
	@touch $@

web-deps: check-env $(WEB_DEPS)

# The UI's build, into internal/webui/dist, which archgm embeds under the
# webui tag (MS §6).
web: web-deps
	npm --prefix web run build

# archgm with the UI built in; a plain go build gives the "UI not built" page.
define GO_BUILD
go build -tags webui -o bin/archgm ./cmd/archgm
go build -o bin/playtest ./tools/playtest
endef

build: web
	$(GO_BUILD)

# build's Go half, on a UI already built into internal/webui/dist: the game
# image's build stage, whose UI comes from its web stage (MS §11.4).
build-go: check-env-go
	$(GO_BUILD)

# The Go tests run without the webui tag (MS §11.3). internal/save's golden
# cases take some 13 minutes of one core under the race detector: they run in
# parallel, and the timeout leaves room for a slow or busy runner.
test: test-go test-web

test-go: check-env-go
	go test -race -timeout 30m $(filter-out $(addprefix $(MODULE)/internal/,$(NO_RACE_PKGS)),$(shell go list ./...))
	$(if $(NO_RACE_PKGS),go test $(addprefix ./internal/,$(NO_RACE_PKGS)))

test-web: web-deps
	npm --prefix web test
	node --test tools/quality/

# The race detector on the packages that start goroutines only: a wave gate's
# check, whose other Go tests run inside make quality. make test runs it all.
test-race: check-env-go
	go test -race $(addprefix ./internal/,$(RACE_PKGS))

# The UI's lint: ESLint, Prettier's check and the type check (vue-tsc).
lint: lint-go lint-web

lint-web: web-deps
	npm --prefix web run lint

lint-go: check-env-go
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

# The quality gate (docs/quality.md): golangci-lint, deadcode, the Go tests'
# coverage, ESLint's stricter config, knip, the UI's unit tests' coverage
# and jscpd, each at its pinned version, into quality-report.json; it fails
# when a figure is worse than the committed quality-baseline.json, or a Go
# type is over a per-type limit without a line in tools/quality/type-exceptions.txt,
# or the ownership check (tools/quality/ownership, also in make test-go) fails,
# or a Go package, a folder of web/ or sim.Game is over its planned size in
# tools/quality/package-sizes.txt (quality-chunk too, over every row).
# quality-baseline writes the baseline, only with a logged decision.
quality: web-deps
	tools/quality/quality.sh

quality-baseline: web-deps
	tools/quality/quality.sh --baseline

# A chunk's check (docs/quality.md): the same tools and ratchet, but only the
# tests of what changed since the merge base with BASE, the branch the chunk
# started from: make quality-chunk BASE=v0.5-w1
quality-chunk: web-deps
	tools/quality/quality.sh --chunk "$(BASE)"

# The browser tests (MS §12): Playwright against a freshly built archgm with
# the UI, which each test starts on the test scenarios of
# testdata/scenarios/ui/. E2E_SPEC picks spec files (paths under web/, or
# Playwright's filters); E2E_BROWSERS the browsers, by default Chromium and
# Firefox, or Chromium alone when E2E_SPEC is set (a chunk's check):
#   make e2e E2E_SPEC=tests/e2e/harness.spec.ts
#   make e2e E2E_BROWSERS=chromium
# Playwright's browsers must be installed (npx --prefix web playwright
# install chromium firefox): this checks them first.
E2E_SPEC ?=
E2E_BROWSERS ?= $(if $(E2E_SPEC),chromium,chromium firefox)

E2E_BROWSERS_CHECK := const pw = require("@playwright/test"), fs = require("node:fs"); const missing = process.argv.slice(1).filter((b) => !fs.existsSync(pw[b].executablePath())); if (missing.length > 0) { console.error("e2e: Playwright has no " + missing.join(" or ") + " installed: run npx --prefix web playwright install " + missing.join(" ")); process.exit(1); }

e2e: build
	@cd web && node -e '$(E2E_BROWSERS_CHECK)' $(E2E_BROWSERS)
	cd web && ARCHGM_BIN="$(CURDIR)/bin/archgm" npx playwright test $(addprefix --project=,$(E2E_BROWSERS)) $(E2E_SPEC)

# The lockfile's supply-chain check (MS §11.2) on web/package-lock.json, then
# the check itself on its fixtures: the refused ones it must refuse, the
# accepted one (an exempted install script) it must accept.
LOCKFILE_FIXTURES := not-registry no-sha512 install-script exempted-other-version exempted-other-integrity exempted-not-optional exempted-on-linux
LOCKFILE_ACCEPTED_FIXTURES := exempted

check-lockfile: check-env
	tools/check-lockfile.sh web/package-lock.json
	@for f in $(LOCKFILE_FIXTURES); do \
		if tools/check-lockfile.sh tools/testdata/lockfile/$$f.json 2>/dev/null; then \
			echo "check-lockfile: the fixture $$f.json passed; it must fail" >&2; exit 1; \
		fi; \
	done; \
	echo "check-lockfile: the fixtures $(LOCKFILE_FIXTURES) are refused, as required"
	@for f in $(LOCKFILE_ACCEPTED_FIXTURES); do \
		tools/check-lockfile.sh tools/testdata/lockfile/$$f.json >/dev/null || { \
			echo "check-lockfile: the fixture $$f.json failed; it must pass" >&2; exit 1; }; \
	done; \
	echo "check-lockfile: the fixture $(LOCKFILE_ACCEPTED_FIXTURES) is accepted, as required"

# The validation reports' check (v0.5.1 MS §4, item 4): each scenario of
# scenarios/ validated into a scratch folder, its validation.json compared
# byte for byte with the committed one; each that differs is named.
check-reports: check-env-go
	tools/check-reports.sh

# The tick budget (MS §17.4, v0.3 MS §15.3, v0.4 MS §17.3, v0.5 MS §26): archgm
# bench on each scenario of BENCH_SCENARIOS, by default the §10.4 example's
# six weeks, the v0.3 and v0.4 reference scenarios' eight weeks, the v0.5
# reference scenario (M3) and the cap scenario (M4)
# (BENCH_SCENARIO=<path> benches that one alone), then the Go benchmarks of
# the same loop on each. The figures that count are taken on the reference
# machine.
BENCH_SCENARIOS ?= testdata/scenarios/valid/first-server/scenario.yaml \
	testdata/scenarios/valid/v03-reference/scenario.yaml \
	testdata/scenarios/valid/v04-reference/scenario.yaml \
	scenarios/api-gateway/scenario.yaml \
	testdata/scenarios/valid/caps/scenario.yaml

bench: build
	@set -e; for s in $(or $(BENCH_SCENARIO),$(BENCH_SCENARIOS)); do \
		echo "bin/archgm bench $$s"; bin/archgm bench $$s; echo; \
	done
	go test -run '^$$' -bench . -benchmem ./internal/sim

# Rewrites the golden replays (MS §15.3), the short set and the whole-game
# set: each hand-written case rebuilt from its scenario.yaml and
# actions.json, each recorded case re-recorded, and a reference solution of
# the whole-game set that no longer wins reported, naming its new end. The
# flag is the golden test's own, so it runs in that package only. A change
# to the files is a model change, said in its commit message.
golden: check-env-go
	go test -timeout 0 -tags wholegame ./internal/save/ -run '^(TestGolden|TestWholeGame)$$' -update-golden

# The whole-game checks (MS §17.1, §17.2), by hand only, never in CI's
# every-push jobs: archgm validate on every scenario, archgm replay
# --verify on every reference solution and playtest game, the whole-game
# golden set, every fuzz target for FUZZ_TIME, archgm bench on every
# scenario, and the game image's check (image-check, on the image's own
# scenarios) with its UI step on Chromium and Firefox, each reported. With
# no scenario yet each step but the image's says it had nothing to check.
# The folders can point elsewhere, at a fixture:
#   make whole-game WHOLE_GAME_SCENARIOS=<dir> WHOLE_GAME_SET=<dir>
WHOLE_GAME_SCENARIOS ?= scenarios
WHOLE_GAME_SET ?= testdata/wholegame
FUZZ_TIME ?= 1m

whole-game: build
	WHOLE_GAME_SCENARIOS=$(WHOLE_GAME_SCENARIOS) WHOLE_GAME_SET=$(WHOLE_GAME_SET) FUZZ_TIME=$(FUZZ_TIME) tools/whole-game.sh

# The game image's check (MS §5.7), by hand and in make whole-game, never in
# CI: builds the image, plays a game through the host's client against it,
# restarts it on the same volume, compares its references, plays
# first-server to its end in the browser on it (the UI step, Chromium then
# Firefox, which need Playwright's browsers), then removes everything it
# made. By default it plays the image's own scenarios (first-server); a
# scenarios folder bind-mounted over them instead, without the UI step:
#   make image-check IMAGE_SCENARIOS=testdata/scenarios/valid IMAGE_SCENARIO=idle-run-won
IMAGE_SCENARIOS ?=
IMAGE_SCENARIO ?=

image-check: build
	tools/image-check.sh $(if $(IMAGE_SCENARIOS),$(IMAGE_SCENARIOS) $(or $(IMAGE_SCENARIO),$(error IMAGE_SCENARIO names the scenario played from IMAGE_SCENARIOS)))

# The short golden set's cases (MS §15.3), whose saves give the UI's golden
# streams (MS §12).
GOLDEN_CASES := $(notdir $(patsubst %/,%,$(sort $(dir $(wildcard testdata/golden/*/game.save.json)))))

# Rewrites every generated file. The list grows with the chunks that
# generate, and CLAUDE.md lists the same files. It runs Node, for the UI's
# API types, so it needs the whole check-env and the UI's dependencies.
generate: web-deps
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
	@# The hardware references, from the catalogue under hardware/; the
	@# command writes each file whole.
	mkdir -p .claude/skills/hardware-catalogue
	go run ./cmd/archgm catalog --audience hardware --format md --hardware hardware --out .claude/skills/hardware-catalogue
	@# The UI's API types, from the schemas just written.
	node web/scripts/generate-types.mjs
	@# The UI's golden streams: each short golden save replayed into its
	@# player-view stream, a frame every game hour.
	rm -rf web/tests/golden && mkdir -p web/tests/golden
	for c in $(GOLDEN_CASES); do \
		go run ./cmd/archgm replay testdata/golden/$$c/game.save.json --view player --cadence 1h --stream web/tests/golden/$$c.ndjson >/dev/null; \
	done
