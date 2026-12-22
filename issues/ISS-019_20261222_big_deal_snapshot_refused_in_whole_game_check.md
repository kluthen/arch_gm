# Issue: big-deal-solution's middle snapshot is refused in the whole-game check

**ID:** `ISS-019_20261222_big_deal_snapshot_refused_in_whole_game_check`
**Ref:** `ISS-019`
**Date:** 2026-12-22
**Severity:** High
**Status:** Open
**Component:** not known; seen by `internal/save/golden_test.go` (`resume`, `sweep`)
**Affects:** `TestWholeGame/big-deal-solution`, so `make whole-game` and `make golden`; perhaps resuming a real game of big-deal
**Seen on:** main b9abf3c3 and branch `iss-017-rebuild-onto-failed-disk`, the same failure on both, linux/amd64, Go 1.27.5
**Reported by:** found while coding (ISS-017)

---

## Summary

The whole-game check of `big-deal-solution` fails: "the snapshot at tick
2937600 was refused: restored, it does not hash to its checkpoint, or it is
not valid for the save". The case's scenario has no hardware. No check run
on a push plays it, so it can have been failing for some time. If the
snapshot is at fault rather than the check, a saved game loses its
snapshot, or resumes into another state.

## How to reproduce

    go test -timeout 0 -tags wholegame ./internal/save/ -run '^TestWholeGame$/^big-deal-solution$'

About 40 seconds.

## Cause

**Lead** only: not investigated. Some state big-deal uses at that tick is
encoded or decoded with a loss, or the check is wrong. A bisection on the
command above says since when.

## Spec and intent

- `specs/versions/v0.5.1/` (the snapshot sweep, MS v0.5.1 §4, item 2).
- Verdict: **code bug**, in the engine or in the check.

## Recommended fix

**Short term:** none. **Medium term:** bisect, then fix the encoding with a
short failing test. **Test:** the short test, beside the whole-game check.

## Change log

- **2026-12-22**: filed.
