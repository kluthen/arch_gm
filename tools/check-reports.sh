#!/usr/bin/env bash
# make check-reports (v0.5.1 MS §4, item 4): every scenario's committed
# validation report must be what the validator writes today. Each
# <scenarios>/<id>/scenario.yaml is copied into a scratch folder of the same
# name (the validator checks the id against the folder's name), validated
# there with --write against the hardware catalogue, and the validation.json
# written compared byte for byte with the committed one. Every scenario is
# checked; each whose report differs, or has none committed, is named with
# the difference. A report that differs only on its "engine" line is named
# as such (MS §4, items 1 and 4, spec D571): the version's commit rewrites
# the reports' engine version, and did not; it fails all the same. Exit
# status 1 when one differs, 2 when the validator could not run.
#
#   tools/check-reports.sh [scenarios-dir]    (default: scenarios)
set -u
cd "$(dirname "$0")/.." || exit 1

scenarios=${1:-scenarios}
shopt -s nullglob
files=("$scenarios"/*/scenario.yaml)
if [ ${#files[@]} -eq 0 ]; then
	echo "check-reports: no scenario under $scenarios/" >&2
	exit 2
fi

# engineless is the report in file $1 with its top-level "engine" line's
# value blanked.
engineless() {
	sed -E 's/^  "engine": "[^"]*",$/  "engine": "",/' "$1"
}

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
if ! go build -o "$scratch/archgm" ./cmd/archgm; then
	echo "check-reports: archgm does not build" >&2
	exit 2
fi

differ=()
for f in "${files[@]}"; do
	dir=$(dirname "$f")
	id=$(basename "$dir")
	mkdir -p "$scratch/reports/$id"
	cp "$f" "$scratch/reports/$id/scenario.yaml"
	# Exit status 1 is an invalid scenario, whose report is written all the
	# same; only 2, a usage or I/O error, stops the check.
	"$scratch/archgm" validate "$scratch/reports/$id/scenario.yaml" --write --hardware hardware >/dev/null
	if [ $? -eq 2 ]; then
		echo "check-reports: archgm validate failed on $f" >&2
		exit 2
	fi
	committed=$dir/validation.json
	if [ ! -f "$committed" ]; then
		echo "check-reports: $id: no committed $committed" >&2
		differ+=("$id")
		continue
	fi
	written=$scratch/reports/$id/validation.json
	if ! cmp -s "$committed" "$written"; then
		if cmp -s <(engineless "$committed") <(engineless "$written"); then
			echo "check-reports: $id: only the engine version differs: the version's commit did not rewrite it ($committed)" >&2
		else
			echo "check-reports: $id: the report differs from $committed:" >&2
		fi
		diff -u --label "$committed" --label "validated now" "$committed" "$written" | head -40 >&2
		differ+=("$id")
	fi
done

if [ ${#differ[@]} -gt 0 ]; then
	echo "check-reports: ${#differ[@]} of ${#files[@]} report(s) differ: ${differ[*]}" >&2
	exit 1
fi
echo "check-reports: the ${#files[@]} scenarios' reports are identical to the committed ones"
