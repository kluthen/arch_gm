#!/usr/bin/env bash
# make check-env: stops, naming the cause, unless the Go in use is go.mod's
# toolchain, the target is linux/amd64 at GOAMD64=v1, and every Dockerfile
# that exists names that toolchain's version in its golang FROM lines; then,
# for the UI's toolchain (MS §11.3), unless the Node in use is .node-version's,
# the npm in use is web/package.json's engines.npm, web/package.json and the
# Dockerfiles name the same, and Playwright, once installed in web/, is the
# version web/package.json pins. Playwright's browsers are make e2e's check.
#
#   tools/check-env.sh [--go-only]
#
# --go-only checks the Go toolchain alone: the make targets that run no Node
# (the Go tests, lint and generation), so that CI's Go jobs need no Node.
set -u
cd "$(dirname "$0")/.." || exit 1

go_only=0
case "${1:-}" in
"") ;;
--go-only) go_only=1 ;;
*)
	echo "check-env: unknown argument $1" >&2
	exit 2
	;;
esac

failed=0
fail() {
	echo "check-env: $*" >&2
	failed=1
}

want=$(sed -n 's/^toolchain[[:space:]]\{1,\}\(go[0-9.]\{1,\}\)[[:space:]]*$/\1/p' go.mod)
if [ -z "$want" ]; then
	echo "check-env: go.mod has no toolchain line" >&2
	exit 1
fi

if ! have=$(go env GOVERSION 2>/dev/null); then
	fail "the go command failed: $(go env GOVERSION 2>&1 >/dev/null)"
elif [ "$have" != "$want" ]; then
	fail "the Go in use is $have, go.mod's toolchain is $want (GOTOOLCHAIN=$(go env GOTOOLCHAIN))"
fi

goos=$(go env GOOS 2>/dev/null) || goos=unknown
goarch=$(go env GOARCH 2>/dev/null) || goarch=unknown
goamd64=$(go env GOAMD64 2>/dev/null) || goamd64=unknown
[ "$goos" = linux ] || fail "GOOS is $goos, the target is linux"
[ "$goarch" = amd64 ] || fail "GOARCH is $goarch, the target is amd64"
[ "$goamd64" = v1 ] || fail "GOAMD64 is $goamd64, the target level is v1"

for dockerfile in .devcontainer/Dockerfile Dockerfile; do
	[ -f "$dockerfile" ] || continue
	versions=$(sed -n 's/^[[:space:]]*FROM[[:space:]].*golang:\([0-9][0-9.]*\)\([-@[:space:]].*\)\{0,1\}$/\1/Ip' "$dockerfile")
	if [ -z "$versions" ]; then
		fail "$dockerfile has no FROM line naming a golang image version"
	fi
	for v in $versions; do
		[ "go$v" = "$want" ] || fail "$dockerfile's FROM line names golang $v, go.mod's toolchain is $want"
	done
done

if [ "$go_only" -eq 1 ]; then
	if [ "$failed" -ne 0 ]; then
		exit 1
	fi
	echo "check-env: $want $goos/$goarch GOAMD64=$goamd64"
	exit 0
fi

node_want=$(tr -d '[:space:]' <.node-version 2>/dev/null)
if [ -z "$node_want" ]; then
	echo "check-env: .node-version names no Node version" >&2
	exit 1
fi

if ! node_have=$(node --version 2>/dev/null); then
	fail "no node command: Node $node_want is a prerequisite (.node-version)"
	node_have=none
elif [ "$node_have" != "v$node_want" ]; then
	fail "the Node in use is $node_have, .node-version's is v$node_want"
fi

# web/package.json's fields, read with the Node just checked.
manifest() {
	node -e 'const p = require("./web/package.json"); const v = process.argv[1].split(".").reduce((o, k) => (o == null ? undefined : o[k]), p); process.stdout.write(v == null ? "" : String(v));' "$1" 2>/dev/null
}
npm_want=
playwright_want=
if [ "$node_have" != none ]; then
	npm_want=$(manifest engines.npm)
	playwright_want=$(manifest devDependencies.@playwright/test)
	[ -n "$npm_want" ] || fail "web/package.json declares no engines.npm"
	engines_node=$(manifest engines.node)
	[ "$engines_node" = "$node_want" ] || fail "web/package.json's engines.node is ${engines_node:-missing}, .node-version's is $node_want"
fi

if [ -n "$npm_want" ]; then
	if ! npm_have=$(npm --version 2>/dev/null); then
		fail "no npm command: npm $npm_want is a prerequisite (web/package.json)"
	elif [ "$npm_have" != "$npm_want" ]; then
		fail "the npm in use is $npm_have, web/package.json's is $npm_want"
	fi
fi

# The development container copies Node from the node image and installs
# npm over it; the game image, once it builds the UI, does the same.
for dockerfile in .devcontainer/Dockerfile Dockerfile; do
	[ -f "$dockerfile" ] || continue
	versions=$(sed -n 's/^[[:space:]]*FROM[[:space:]].*node:\([0-9][0-9.]*\)\([-@[:space:]].*\)\{0,1\}$/\1/Ip' "$dockerfile")
	if [ -z "$versions" ]; then
		[ "$dockerfile" = .devcontainer/Dockerfile ] && fail "$dockerfile has no FROM line naming a node image version"
		continue
	fi
	for v in $versions; do
		[ "$v" = "$node_want" ] || fail "$dockerfile's FROM line names node $v, .node-version's is $node_want"
	done
	if [ -n "$npm_want" ]; then
		npms=$(grep -o 'npm@[0-9][0-9.]*' "$dockerfile" | sed 's/^npm@//')
		[ -n "$npms" ] || fail "$dockerfile installs no npm@<version>"
		for v in $npms; do
			[ "$v" = "$npm_want" ] || fail "$dockerfile installs npm $v, web/package.json's is $npm_want"
		done
	fi
done

playwright_have=
if [ -n "$playwright_want" ] && [ -f web/node_modules/@playwright/test/package.json ]; then
	playwright_have=$(node -p 'require("./web/node_modules/@playwright/test/package.json").version' 2>/dev/null)
	[ "$playwright_have" = "$playwright_want" ] || fail "the Playwright installed in web/ is ${playwright_have:-unreadable}, web/package.json's is $playwright_want (run npm --prefix web ci)"
fi

if [ "$failed" -ne 0 ]; then
	exit 1
fi
echo "check-env: $want $goos/$goarch GOAMD64=$goamd64, Node $node_have, npm $npm_want, Playwright ${playwright_have:-$playwright_want (not installed in web/)}"
