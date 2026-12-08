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

# The simulation packages (MS §5.1), tested without the race detector: they
# start no goroutine. A chunk adding one lists it here as well as in
# internal/detmath's rules test.
SIM_PKGS := sim detmath rng money flow customers ledger content

.PHONY: check-env build test lint generate bench golden

check-env:
	@tools/check-env.sh

build: check-env
	go build -o bin/archgm ./cmd/archgm

test: check-env
	go test -race $(filter-out $(addprefix $(MODULE)/internal/,$(SIM_PKGS)),$(shell go list ./...))
	$(if $(SIM_PKGS),go test $(addprefix ./internal/,$(SIM_PKGS)))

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

# Rewrites the golden replays (MS §15.3): each hand-written case rebuilt
# from its scenario.yaml and actions.json, each recorded case re-recorded.
# The flag is the golden test's own, so it runs in that package only. A
# change to the files is a model change, said in its commit message.
golden: check-env
	go test ./internal/save/ -run TestGolden -update-golden

# Rewrites every generated file. The list grows with the chunks that
# generate, and CLAUDE.md lists the same files.
generate: check-env
	go run ./cmd/archgm schema scenario > schema/scenario-v1.schema.json.tmp
	mv schema/scenario-v1.schema.json.tmp schema/scenario-v1.schema.json
	go run ./cmd/archgm schema save > schema/save-v1.schema.json.tmp
	mv schema/save-v1.schema.json.tmp schema/save-v1.schema.json
	go run ./cmd/archgm schema stream > schema/stream-v1.schema.json.tmp
	mv schema/stream-v1.schema.json.tmp schema/stream-v1.schema.json
	go run ./cmd/archgm schema validation-report > schema/validation-report-v1.schema.json.tmp
	mv schema/validation-report-v1.schema.json.tmp schema/validation-report-v1.schema.json
