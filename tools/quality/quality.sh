#!/usr/bin/env bash
# make quality, make quality-baseline, make quality-chunk (docs/quality.md):
# runs the quality tool set, each at its pinned version, writes
# quality-report.json at the root, then either compares it with the
# committed quality-baseline.json and fails on any figure worse than the
# baseline, or (--baseline) writes it as the new baseline. --chunk <base>
# runs the tests of what changed since the merge base with <base> only
# (the static tools still see the whole tree), writes
# .quality/chunk-report.json and compares it the same way.
#
#   tools/quality/quality.sh [--baseline | --chunk <base>]
#
# The Go tools come from go install at the versions below (the command is
# in the error when one is missing or another version); the web tools are
# web/package.json's devDependencies. Raw outputs stay in .quality/.
set -u
cd "$(dirname "$0")/../.." || exit 1

GOLANGCI_LINT_VERSION=2.15.0
XTOOLS_VERSION=v0.53.0

baseline=0
chunk_base=""
case "${1:-}" in
"") ;;
--baseline) baseline=1 ;;
--chunk)
	chunk_base="${2:-}"
	if [ -z "$chunk_base" ]; then
		echo "quality: --chunk needs the branch the chunk started from (make quality-chunk BASE=<wave branch>)" >&2
		exit 2
	fi
	;;
*)
	echo "quality: unknown argument $1" >&2
	exit 2
	;;
esac

# The project's Go first on the PATH: the analysers type-check the standard
# library at the version of the go command they find there.
PATH="$(go env GOROOT)/bin:$PATH"
gobin="$(go env GOPATH)/bin"

need() {
	echo "quality: $1; install it with: GOTOOLCHAIN=$(go env GOVERSION) go install $2" >&2
	exit 1
}
golangci="$gobin/golangci-lint"
[ -x "$golangci" ] || need "golangci-lint is not in $gobin" "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$GOLANGCI_LINT_VERSION"
"$golangci" version 2>/dev/null | grep -q "version $GOLANGCI_LINT_VERSION built with $(go env GOVERSION) " ||
	need "golangci-lint is not v$GOLANGCI_LINT_VERSION built with $(go env GOVERSION)" "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$GOLANGCI_LINT_VERSION"
deadcode="$gobin/deadcode"
[ -x "$deadcode" ] || need "deadcode is not in $gobin" "golang.org/x/tools/cmd/deadcode@$XTOOLS_VERSION"
go version -m "$deadcode" | grep -q "golang.org/x/tools[[:space:]]$XTOOLS_VERSION[[:space:]]" ||
	need "deadcode is not golang.org/x/tools $XTOOLS_VERSION" "golang.org/x/tools/cmd/deadcode@$XTOOLS_VERSION"

out="$PWD/.quality"
rm -rf "$out" && mkdir -p "$out"
web_bin=web/node_modules/.bin

# The chunk's scope: every file changed since the merge base, committed or
# not. A Go package is in scope when one of its files or its testdata
# changed; a UI source file when it changed itself.
go_pkgs="./..."
web_src=""
web_tests=1
if [ -n "$chunk_base" ]; then
	merge_base="$(git merge-base "$chunk_base" HEAD)" || {
		echo "quality: no merge base between $chunk_base and HEAD" >&2
		exit 2
	}
	changed="$({
		git diff --name-only "$merge_base"
		git ls-files --others --exclude-standard
	} | sort -u)"
	printf '%s\n' "$changed" | sed '/^$/d' >"$out/changed.txt"
	go_pkgs="$(grep -E '\.go$|/testdata/' "$out/changed.txt" | grep -v '^web/' |
		sed -E 's#/testdata/.*##; s#/[^/]*\.go$##; s#^[^/]*\.go$#.#' | sort -u |
		while read -r d; do ls "$d"/*.go >/dev/null 2>&1 && echo "./$d"; done | tr '\n' ' ')"
	web_src="$(grep -E '^web/src/.*\.(ts|vue)$' "$out/changed.txt" | grep -v '^web/src/api/types.gen.ts$' |
		while read -r f; do [ -f "$f" ] && echo "$f"; done | tr '\n' ' ')"
	grep -qE '^web/(src|tests)/' "$out/changed.txt" || web_tests=0
	echo "quality: chunk since $merge_base ($chunk_base): Go packages: ${go_pkgs:-none}; UI files: ${web_src:-none}"
fi

echo "quality: golangci-lint"
"$golangci" run --issues-exit-code=0 --output.json.path="$out/golangci.json" --output.text.path=/dev/null ./... || exit 1

echo "quality: deadcode"
"$deadcode" -test ./... >"$out/deadcode.txt" || exit 1

if [ -n "$go_pkgs" ]; then
	echo "quality: go test -cover $go_pkgs"
	# The engine's packages (internal/sim and under) are exercised mostly by
	# package sim's tests, so their coverage counts every test of the run
	# (-coverpkg scoped to them), and a package moved under internal/sim keeps
	# its figure. Every other package counts its own tests alone. One profile
	# is merged from both runs, and each package's figure is read from it.
	# shellcheck disable=SC2086 # one word per package
	all_pkgs="$(go list $go_pkgs)"
	rest_pkgs="$(printf '%s\n' "$all_pkgs" | grep -vE '/internal/sim(/|$)' | tr '\n' ' ')"
	sim_pkgs="$(printf '%s\n' "$all_pkgs" | grep -E '/internal/sim(/|$)' | tr '\n' ' ')"
	: >"$out/go-test.json"
	: >"$out/go-test.err"
	echo "mode: set" >"$out/go-cover.out"
	if [ -n "$rest_pkgs" ]; then
		# shellcheck disable=SC2086
		go test -count=1 -json -coverprofile="$out/go-cover-rest.out" $rest_pkgs >>"$out/go-test.json" 2>>"$out/go-test.err"
		tail -n +2 "$out/go-cover-rest.out" >>"$out/go-cover.out"
	fi
	if [ -n "$sim_pkgs" ]; then
		# A chunk in a sub-package of the engine also runs package sim's tests,
		# which exercise it; only the chunk's packages are reported.
		sim_run="$sim_pkgs"
		[ -z "$chunk_base" ] || sim_run="$sim_pkgs github.com/kluthen/arch_gm/internal/sim"
		# shellcheck disable=SC2086
		go test -count=1 -json -coverpkg=./internal/sim/... -coverprofile="$out/go-cover-sim.out" $sim_run >>"$out/go-test.json" 2>>"$out/go-test.err"
		tail -n +2 "$out/go-cover-sim.out" >>"$out/go-cover.out"
	fi
	# Per package: the statements of the merged profile's distinct blocks,
	# covered when any run of the block counted it.
	printf '%s\n' "$all_pkgs" >"$out/go-cover-pkgs.txt"
	awk 'NR == FNR { want[$1] = 1; next }
		FNR > 1 { n[$1] = $2; if ($3 > 0) hit[$1] = 1 }
		END {
			for (b in n) {
				f = b; sub(/:.*/, "", f); sub(/\/[^\/]*$/, "", f)
				if (!(f in want)) continue
				s[f] += n[b]; if (b in hit) c[f] += n[b]
			}
			for (f in s) printf "%s %.1f\n", f, 100 * c[f] / s[f]
		}' "$out/go-cover-pkgs.txt" "$out/go-cover.out" | sort >"$out/go-cover-pkg.txt"
	[ -n "$chunk_base" ] || { go tool cover -func="$out/go-cover.out" >"$out/go-cover-func.txt" || exit 1; }
fi

echo "quality: shape (tools/quality/shape)"
# It also fails on a type over a per-type limit that tools/quality/type-exceptions.txt
# does not list, or over its ceiling.
# -game adds sim.Game's figures for the size budget, checked below.
go run ./tools/quality/shape -types tools/quality/type-exceptions.txt -game tools/quality/ownership/owners.txt \
	cmd internal tools >"$out/shape.json" || exit 1

echo "quality: ownership (tools/quality/ownership)"
# A hard check, in both forms: a function touching another owner's state, a
# table naming what is gone, or an engine package the table does not list.
go test -count=1 ./tools/quality/ownership || exit 1

echo "quality: ESLint (eslint.quality.config.js)"
(cd web && node_modules/.bin/eslint -c eslint.quality.config.js -f json -o "$out/eslint.json" .)
[ -s "$out/eslint.json" ] || exit 1

# A hard check, in both forms and under --baseline, over every row, not the
# changed ones: two chunks can each fit and not fit together.
echo "quality: sizes (tools/quality/package-sizes.txt)"
node tools/quality/report.mjs sizes tools/quality/package-sizes.txt "$out/shape.json" "$out/eslint.json" || exit 1

echo "quality: knip"
(cd web && node_modules/.bin/knip --reporter json --no-exit-code --no-progress >"$out/knip.json") || exit 1

if [ -z "$chunk_base" ]; then
	echo "quality: vitest --coverage"
	(cd web && node_modules/.bin/vitest run --reporter=json --outputFile="$out/vitest.json" \
		--coverage.enabled --coverage.provider=v8 --coverage.reporter=json-summary \
		--coverage.reportsDirectory="$out/web-coverage" \
		'--coverage.include=src/**/*.{ts,vue}' --coverage.exclude=src/api/types.gen.ts >/dev/null)
	[ -s "$out/web-coverage/coverage-summary.json" ] || exit 1
elif [ "$web_tests" = 1 ]; then
	# The unit tests that import a changed file, and the changed files'
	# coverage alone.
	include=()
	for f in $web_src; do include+=("--coverage.include=${f#web/}"); done
	echo "quality: vitest --changed --coverage"
	(cd web && node_modules/.bin/vitest run --changed "$merge_base" --passWithNoTests \
		--reporter=json --outputFile="$out/vitest.json" \
		--coverage.enabled="$([ ${#include[@]} -gt 0 ] && echo true || echo false)" \
		--coverage.provider=v8 --coverage.reporter=json-summary \
		--coverage.reportsDirectory="$out/web-coverage" "${include[@]}" >/dev/null)
	[ -s "$out/vitest.json" ] || exit 1
fi

echo "quality: jscpd"
"$web_bin/jscpd" --min-tokens 50 --format go,typescript,vue --absolute --no-tips --silent \
	--ignore "**/node_modules/**,**/*_test.go,**/testdata/**,web/src/api/types.gen.ts,internal/webui/dist/**,**/*.d.ts" \
	--reporters json -o "$out/jscpd" cmd internal tools web/src || exit 1

if [ -n "$chunk_base" ]; then
	node tools/quality/report.mjs report "$out" "$golangci" "$deadcode" "$chunk_base" "$merge_base" >"$out/chunk-report.json" || exit 1
	echo "quality: wrote .quality/chunk-report.json"
	[ -f quality-baseline.json ] || {
		echo "quality: no quality-baseline.json to compare with" >&2
		exit 1
	}
	exec node tools/quality/report.mjs compare quality-baseline.json "$out/chunk-report.json"
fi

node tools/quality/report.mjs report "$out" "$golangci" "$deadcode" >quality-report.json || exit 1
echo "quality: wrote quality-report.json"

if [ "$baseline" = 1 ]; then
	if [ -n "${QUALITY_ALLOW:-}" ] && [ -f quality-baseline.json ]; then
		# The figures QUALITY_ALLOW names keep their committed values when worse.
		node tools/quality/report.mjs baseline quality-baseline.json quality-report.json >"$out/baseline.json" || exit 1
		mv "$out/baseline.json" quality-baseline.json
	else
		cp quality-report.json quality-baseline.json
	fi
	echo "quality: wrote quality-baseline.json; commit it with the decision that moved it (docs/quality.md)"
elif [ -f quality-baseline.json ]; then
	node tools/quality/report.mjs compare quality-baseline.json quality-report.json
else
	echo "quality: no quality-baseline.json to compare with: make quality-baseline writes one" >&2
	exit 1
fi
