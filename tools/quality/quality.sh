#!/usr/bin/env bash
# make quality, make quality-baseline (docs/quality.md): runs the quality
# tool set, each at its pinned version, writes quality-report.json at the
# root, then either compares it with the committed quality-baseline.json
# and fails on any figure worse than the baseline, or (--baseline) writes
# it as the new baseline.
#
#   tools/quality/quality.sh [--baseline]
#
# The Go tools come from go install at the versions below (the command is
# in the error when one is missing or another version); the web tools are
# web/package.json's devDependencies. Raw outputs stay in .quality/.
set -u
cd "$(dirname "$0")/../.." || exit 1

GOLANGCI_LINT_VERSION=2.15.0
XTOOLS_VERSION=v0.53.0

baseline=0
case "${1:-}" in
"") ;;
--baseline) baseline=1 ;;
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

echo "quality: golangci-lint"
"$golangci" run --issues-exit-code=0 --output.json.path="$out/golangci.json" --output.text.path=/dev/null ./... || exit 1

echo "quality: deadcode"
"$deadcode" -test ./... >"$out/deadcode.txt" || exit 1

echo "quality: go test -cover"
go test -count=1 -json -cover -coverprofile="$out/go-cover.out" ./... >"$out/go-test.json" 2>"$out/go-test.err"
go tool cover -func="$out/go-cover.out" >"$out/go-cover-func.txt" || exit 1

echo "quality: ESLint (eslint.quality.config.js)"
(cd web && node_modules/.bin/eslint -c eslint.quality.config.js -f json -o "$out/eslint.json" .)
[ -s "$out/eslint.json" ] || exit 1

echo "quality: knip"
(cd web && node_modules/.bin/knip --reporter json --no-exit-code --no-progress >"$out/knip.json") || exit 1

echo "quality: vitest --coverage"
(cd web && node_modules/.bin/vitest run --reporter=json --outputFile="$out/vitest.json" \
	--coverage.enabled --coverage.provider=v8 --coverage.reporter=json-summary \
	--coverage.reportsDirectory="$out/web-coverage" \
	'--coverage.include=src/**/*.{ts,vue}' --coverage.exclude=src/api/types.gen.ts >/dev/null)
[ -s "$out/web-coverage/coverage-summary.json" ] || exit 1

echo "quality: jscpd"
"$web_bin/jscpd" --min-tokens 50 --format go,typescript,vue --absolute --no-tips --silent \
	--ignore "**/node_modules/**,**/*_test.go,**/testdata/**,web/src/api/types.gen.ts,internal/webui/dist/**,**/*.d.ts" \
	--reporters json -o "$out/jscpd" cmd internal tools web/src || exit 1

node tools/quality/report.mjs report "$out" "$golangci" "$deadcode" >quality-report.json || exit 1
echo "quality: wrote quality-report.json"

if [ "$baseline" = 1 ]; then
	cp quality-report.json quality-baseline.json
	echo "quality: wrote quality-baseline.json; commit it with the decision that moved it (docs/quality.md)"
elif [ -f quality-baseline.json ]; then
	node tools/quality/report.mjs compare quality-baseline.json quality-report.json
else
	echo "quality: no quality-baseline.json to compare with: make quality-baseline writes one" >&2
	exit 1
fi
