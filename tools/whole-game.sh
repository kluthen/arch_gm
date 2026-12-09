#!/usr/bin/env bash
# @spec-link [[rule_whole_game_checks_by_hand]]
# @spec-link [[specification_whole_game_ui_step]]
# make whole-game: the whole-game checks (MS §17.1, §17.2; v0.2 MS §12),
# run by hand.
# Every step runs, even after one has failed; each says what it checked
# and whether it passed, or that it had nothing to check, and the summary
# at the end lists every step's outcome. Exit status 1 when a step failed.
#
# Environment, set by the Makefile:
#   WHOLE_GAME_SCENARIOS  the scenarios' folder (scenarios)
#   WHOLE_GAME_SET        the whole-game golden set's folder (testdata/wholegame)
#   FUZZ_TIME             how long each fuzz target runs (go test -fuzztime)
set -u
cd "$(dirname "$0")/.." || exit 1

scenarios=${WHOLE_GAME_SCENARIOS:-scenarios}
set_dir=${WHOLE_GAME_SET:-testdata/wholegame}
fuzz_time=${FUZZ_TIME:-1m}
archgm=bin/archgm

shopt -s nullglob
summary=()
failed=0

# step NAME OUTCOME: records a step's outcome (passed, failed, or empty,
# with what it counted).
step() {
	summary+=("$(printf '%-12s %s' "$1" "$2")")
	case $2 in failed*) failed=1 ;; esac
}

say() { printf '\n== whole-game: %s\n' "$*"; }

# 1. archgm validate on every scenario.
say "archgm validate on every $scenarios/*/scenario.yaml"
files=("$scenarios"/*/scenario.yaml)
if [ ${#files[@]} -eq 0 ]; then
	echo "no scenario under $scenarios/: nothing to validate"
	step validate "empty: no scenario"
else
	status=passed
	for f in "${files[@]}"; do
		echo "-- $f"
		"$archgm" validate "$f" || status=failed
	done
	step validate "$status (${#files[@]} scenario(s))"
fi

# 2. archgm replay --verify on every reference solution and playtest game.
say "archgm replay --verify on every reference solution and playtest game"
saves=("$scenarios"/*/playtest/solution.save.json "$scenarios"/*/playtest/games/*.save.json)
if [ ${#saves[@]} -eq 0 ]; then
	echo "no reference solution or playtest game under $scenarios/: nothing to replay"
	step replay "empty: no save"
else
	status=passed
	for f in "${saves[@]}"; do
		echo "-- $f"
		"$archgm" replay "$f" --verify || status=failed
	done
	step replay "$status (${#saves[@]} save(s))"
fi

# 3. The whole-game golden set, behind its build tag. An empty set skips
# and says so.
say "the whole-game golden set in $set_dir"
log=$(mktemp)
trap 'rm -f "$log"' EXIT
go test -count=1 -timeout 0 -tags wholegame -run '^TestWholeGame$' -v ./internal/save/ \
	-args -whole-game-set="$(realpath -m "$set_dir")" 2>&1 | tee "$log"
if [ "${PIPESTATUS[0]}" -ne 0 ]; then
	step golden failed
elif grep -q -- '--- SKIP: TestWholeGame' "$log"; then
	step golden "empty: no case"
else
	step golden passed
fi

# 4. Loader fuzzing, every fuzz target for FUZZ_TIME each.
say "fuzzing, $fuzz_time per target"
status=passed
targets=0
names=()
if ! list=$(go test -list '^Fuzz' ./... 2>&1); then
	echo "$list"
	status=failed
fi
while IFS= read -r line; do
	case $line in
	Fuzz*) names+=("$line") ;;
	ok*)
		pkg=$(awk '{print $2}' <<<"$line")
		for name in "${names[@]}"; do
			targets=$((targets + 1))
			echo "-- $pkg $name"
			go test -run '^$' -fuzz "^${name}\$" -fuzztime "$fuzz_time" "$pkg" || status=failed
		done
		names=()
		;;
	esac
done <<<"$list"
if [ $targets -eq 0 ] && [ $status = passed ]; then
	echo "no fuzz target"
	step fuzz "empty: no target"
else
	step fuzz "$status ($targets target(s))"
fi

# 5. archgm bench on every scenario: the figure of record (MS §17.4). The
# Go benchmark is not run here: BenchmarkTick restarts at tick 0.
say "archgm bench on every $scenarios/*/scenario.yaml"
if [ ${#files[@]} -eq 0 ]; then
	echo "no scenario under $scenarios/: nothing to bench"
	step bench "empty: no scenario"
else
	status=passed
	for f in "${files[@]}"; do
		echo "-- $f"
		"$archgm" bench "$f" || status=failed
	done
	step bench "$status (${#files[@]} scenario(s))"
fi

# 6. The game image (MS §5.7): built, started with one command, a game
# played through the host's client, reloaded by a new container on the
# same volume. It plays the image's own scenarios. 7. Its UI step (v0.2
# MS §12): first-server played to its end in the browser on the image, on
# Chromium and on Firefox, each reported; not run when the image's check
# stopped before it.
say "the game image, and its UI step"
ui_report=$(mktemp)
trap 'rm -f "$log" "$ui_report"' EXIT
if IMAGE_CHECK_REPORT=$ui_report tools/image-check.sh; then
	step image passed
else
	step image failed
fi
for browser in chromium firefox; do
	outcome=$(sed -n "s/^$browser //p" "$ui_report")
	step "ui-$browser" "${outcome:-failed (not run: the image's check stopped before it)}"
done

say "summary"
printf '%s\n' "${summary[@]}"
exit $failed
