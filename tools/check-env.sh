#!/usr/bin/env bash
# make check-env: stops, naming the cause, unless the Go in use is go.mod's
# toolchain, the target is linux/amd64 at GOAMD64=v1, and every Dockerfile
# that exists names that toolchain's version in its golang FROM lines.
# @spec-link [[specification_toolchain_pins]]
set -u
cd "$(dirname "$0")/.." || exit 1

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

if [ "$failed" -ne 0 ]; then
	exit 1
fi
echo "check-env: $want $goos/$goarch GOAMD64=$goamd64"
