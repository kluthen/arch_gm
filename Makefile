# The one entry point for building and checking arch_gm (MS §5.5). Every
# target runs check-env first, here, in the development container and in CI.
# @spec-link [[specification_make_targets]]
# @spec-link [[specification_toolchain_pins]]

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
SIM_PKGS :=

.PHONY: check-env build test lint generate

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

# Rewrites every generated file. None yet: the list grows with the chunks
# that generate, and CLAUDE.md lists the same files.
generate: check-env
	@:
