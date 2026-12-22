#!/usr/bin/env bash
# @test-link [[req_game_image]]
# @test-link [[rule_server_writes_saves]]
# @test-link [[rule_server_reloads_unfinished_games]]
# @test-link [[rule_omniscient_view_author_only]]
# make image-check: the game image's whole-game check (MS §5.7, §17.1;
# v0.2 MS §11.4, §12).
#
#   tools/image-check.sh [<scenarios-dir> <scenario-id>]
#
# Builds the image, starts it on a free loopback port with a fresh volume,
# plays through the host's client (game new, join, one act, wait, leave),
# checks the omniscient view is refused, joins again and stops the
# container (a normal shutdown: the save written, shutdown in the live
# log), starts a new container on the same volume and finds the game there,
# compares the image's /game/reference/ byte for byte with the committed
# references and its /game/hardware/ with hardware/, checks its default
# command names /game/hardware, and checks the image holds none of the
# paths .dockerignore
# leaves out. Then the UI step: on a new container on the same volume, the
# browser plays first-server from its briefing to its end
# (web/tests/e2e/whole-game.spec.ts), on Chromium, then on Firefox, each
# browser's outcome reported. Then removes the containers, the volume and
# the image.
#
# Given a scenarios folder and an id, the folder is bind-mounted read-only
# over /game/scenarios, and the hardware/ folder beside it, when there is
# one, over /game/hardware; with none, the image's own scenarios/ is played,
# with first-server. The UI step plays the image's own first-server only:
# with a scenarios folder it is skipped, and says so. The image is built
# locally only and never pushed.
#
# IMAGE_CHECK_REPORT, when set, names a file that receives one line per
# browser of the UI step: "<browser> passed", "<browser> failed" or
# "<browser> skipped" (make whole-game's summary reads it).
set -u
cd "$(dirname "$0")/.." || exit 1

if [ $# -ne 0 ] && [ $# -ne 2 ]; then
	echo "usage: tools/image-check.sh [<scenarios-dir> <scenario-id>]" >&2
	exit 2
fi
scenarios_dir=${1:-}
scenario=${2:-first-server}
archgm=bin/archgm

tag=archgm-image-check:$$
volume=archgm-image-check-$$
containers=()
work=$(mktemp -d)

cleanup() {
	for c in ${containers[@]+"${containers[@]}"}; do docker rm -f "$c" >/dev/null 2>&1; done
	docker volume rm -f "$volume" >/dev/null 2>&1
	docker image rm -f "$tag" >/dev/null 2>&1
	rm -rf "$work"
}
trap cleanup EXIT

say() { printf '== image-check: %s\n' "$*"; }
fail() {
	echo "image-check: FAILED: $*" >&2
	for c in ${containers[@]+"${containers[@]}"}; do
		echo "-- docker logs $c" >&2
		docker logs "$c" >&2 2>&1
	done
	exit 1
}

# free_port: a loopback port nothing listens on.
free_port() {
	local p
	for _ in $(seq 100); do
		p=$((20000 + RANDOM % 40000))
		if ! (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null; then
			echo "$p"
			return 0
		fi
	done
	return 1
}

# start: a new container of the image on the volume, published on a free
# loopback port with that port as its public address; sets cid and
# ARCHGM_SERVER, and waits until the server answers.
# @test-link [[specification_game_image]]
# @test-link [[specification_whole_game_ui_step]]
start() {
	local port mount=()
	port=$(free_port) || fail "no free loopback port"
	if [ -n "$scenarios_dir" ]; then
		mount=(-v "$(realpath "$scenarios_dir"):/game/scenarios:ro")
		if [ -d "$scenarios_dir/../hardware" ]; then
			mount+=(-v "$(realpath "$scenarios_dir/../hardware"):/game/hardware:ro")
		fi
	fi
	cid=$(docker run -d -p "127.0.0.1:$port:8765" -e "ARCHGM_PUBLIC_ADDR=127.0.0.1:$port" \
		-v "$volume:/data" "${mount[@]}" "$tag") || fail "docker run"
	containers+=("$cid")
	export ARCHGM_SERVER=http://127.0.0.1:$port
	for _ in $(seq 50); do
		if "$archgm" game list >/dev/null 2>&1; then
			echo "container ${cid:0:12} serving $ARCHGM_SERVER"
			return 0
		fi
		sleep 0.2
	done
	fail "the container did not serve $ARCHGM_SERVER"
}

say "docker build"
docker build -t "$tag" . || fail "docker build"

say "the image: linux/amd64, a non-root user"
platform=$(docker image inspect -f '{{.Os}}/{{.Architecture}}' "$tag")
user=$(docker image inspect -f '{{.Config.User}}' "$tag")
size=$(docker image inspect -f '{{.Size}}' "$tag")
echo "platform $platform, user $user, size $((size / 1000000)) MB"
[ "$platform" = linux/amd64 ] || fail "the image is $platform, not linux/amd64"
case ${user%%:*} in "" | 0 | root) fail "the image runs as root (user '$user')" ;; esac

say "the image's files"
docker create --name "archgm-image-check-files-$$" "$tag" >/dev/null || fail "docker create"
containers+=("archgm-image-check-files-$$")
docker export "archgm-image-check-files-$$" | tar -t >"$work/files" || fail "docker export"
# What the build adds: the binary, /game and /data. The base image's own
# files (its /bin among them) are not the repository's.
grep -E '^(game|data)/' "$work/files" >"$work/added"
grep -qx 'usr/local/bin/archgm' "$work/files" || fail "no /usr/local/bin/archgm"
for p in .git bin .archgm .playtest .claude .agent docs specs ui_ux; do
	if grep -qE "(^|/)${p//./\\.}(/|$)" "$work/added"; then
		fail "the image holds $p, which .dockerignore leaves out"
	fi
done
echo "none of the paths .dockerignore leaves out under /game or /data"
docker cp "archgm-image-check-files-$$:/game/reference" "$work/reference" || fail "docker cp /game/reference"
for pair in catalog.md:.claude/skills/scenario-catalog/catalog.md \
	reference.md:.claude/skills/player-cli/reference.md \
	models.md:.claude/skills/hardware-catalogue/models.md \
	kinds.md:.claude/skills/hardware-catalogue/kinds.md; do
	cmp "$work/reference/${pair%%:*}" "${pair#*:}" || fail "/game/reference/${pair%%:*} differs from ${pair#*:}"
done
diff -r "$work/reference/schema" schema || fail "/game/reference/schema differs from schema/"
echo "/game/reference/ byte-identical to the committed references and schemas"
docker cp "archgm-image-check-files-$$:/game/hardware" "$work/hardware" || fail "docker cp /game/hardware"
diff -r "$work/hardware" hardware || fail "/game/hardware differs from hardware/"
echo "/game/hardware/ byte-identical to hardware/"
cmd=$(docker image inspect -f '{{json .Config.Cmd}}' "$tag")
grep -qF '"--hardware","/game/hardware"' <<<"$cmd" || fail "the default command does not name /game/hardware: $cmd"
echo "the default command names /game/hardware"

from=${scenarios_dir:-/game/scenarios}
say "a game through the host's client ($from, $scenario)"
start
game=$("$archgm" game new "$scenario") || fail "game new $scenario"
export ARCHGM_GAME=$game
echo "game $game"
"$archgm" game join || fail "game join"
action=$("$archgm" game actions | sed -n 's/^\([a-z_]\{1,\} [^:]\{1,\}\): .*/\1/p' | head -n 1)
[ -n "$action" ] || fail "no action available at the start of $scenario"
# shellcheck disable=SC2086 # kind and target, two words
"$archgm" game act $action || fail "game act $action"
"$archgm" game wait --timeout 2s || fail "game wait"
"$archgm" game leave || fail "game leave"

say "the omniscient view, refused"
if out=$("$archgm" game state --view omniscient 2>&1); then
	fail "the omniscient view was served: $out"
fi
grep -q view_forbidden <<<"$out" || fail "the omniscient view was refused otherwise than view_forbidden: $out"
echo "$out"

say "stopping the container: a normal shutdown"
"$archgm" game join || fail "game join, again"
docker stop "$cid" >/dev/null || fail "docker stop"
docker cp "$cid:/data/games" "$work/games" || fail "docker cp /data/games"
[ -f "$work/games/$game.save.json" ] || fail "no save for $game on the volume"
cat "$work/games/$game.live.ndjson"
tail -n 1 "$work/games/$game.live.ndjson" | grep -q '"reason":"shutdown"' ||
	fail "the live log's last line is not a leave with the reason shutdown"

say "a new container on the same volume"
start
list=$("$archgm" game list) || fail "game list"
echo "$list"
grep -q "$game" <<<"$list" || fail "the new container does not hold $game"
"$archgm" game state || fail "game state"
docker stop "$cid" >/dev/null || fail "docker stop"

# @test-link [[rule_whole_game_checks_by_hand]]
# @test-link [[specification_whole_game_ui_step]]
report() { [ -z "${IMAGE_CHECK_REPORT:-}" ] || echo "$1 $2" >>"$IMAGE_CHECK_REPORT"; }

ui_failed=()
if [ -n "$scenarios_dir" ]; then
	say "the UI step: skipped, it plays the image's own first-server"
	report chromium skipped
	report firefox skipped
else
	say "the UI step: first-server played in the browser"
	start
	for browser in chromium firefox; do
		echo "-- $browser"
		if (cd web && ARCHGM_E2E_URL=$ARCHGM_SERVER npx playwright test \
			--project="$browser" --workers=1 tests/e2e/whole-game.spec.ts); then
			report "$browser" passed
		else
			report "$browser" failed
			ui_failed+=("$browser")
		fi
	done
	docker stop "$cid" >/dev/null || fail "docker stop"
	[ ${#ui_failed[@]} -eq 0 ] || fail "the UI step failed on ${ui_failed[*]}"
fi

say "passed (image size $((size / 1000000)) MB)"
