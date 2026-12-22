# Issue: big-deal-solution's middle snapshot is refused in the whole-game check

**ID:** `ISS-019_20261222_big_deal_snapshot_refused_in_whole_game_check`
**Ref:** `ISS-019`
**Date:** 2026-12-22
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/sim/monitoring/codec.go` (`Monitoring.Decode`), called by `internal/sim/decode.go` (`decodeState`)
**Affects:** `TestWholeGame/big-deal-solution`, so `make whole-game`; loading any game with an alert rule on a segment an offer activated
**Seen on:** main b9abf3c3 and branch `iss-017-rebuild-onto-failed-disk`, the same failure on both, linux/amd64, Go 1.27.5
**Reported by:** found while coding (ISS-017)

---

## Summary

The whole-game check of `big-deal-solution` fails: "the snapshot at tick
2937600 was refused: restored, it does not hash to its checkpoint, or it is
not valid for the save". The case's scenario has no hardware. No check run
on a push plays it, so it can have been failing for some time. The
snapshot's bytes are right; the decoder refuses them. A real game in that
state loads without its snapshot, by a full replay: slower, never into
another state.

## How to reproduce

    go test -timeout 0 -tags wholegame ./internal/save/ -run '^TestWholeGame$/^big-deal-solution$'

About 40 seconds.

## Cause

**Confirmed.** `sim.Restore` refuses the state with: `alert rule
"chain-tickets": unknown_observable: "chains.tickets>=3": chains.tickets is
not an observable of the player's view`. The segment `chains` is declared
`active: false` and an accepted offer activates it. The encoding holds the
alerts in section 10 and the segments' active flags after it, in the
optional section `segments_active`. `Monitoring.Decode` checks each rule's
condition in the player scope as it reads it, when `chains` still has the
scenario's flag, not active, so its observables are not in the player view.
No field is lost and no order changed.

**Since** 4dbb2d0e (v0.3 chunk 12b), which made `activate_segment` work;
its parent 57113415 panics on that effect ("not built yet"). The order of
the check and of the flag dates from 9531ec69 (v0.3 chunk 4b), when nothing
could activate a segment. The whole-game check could first see it at
14056528 (v0.5.1 chunk 2, the snapshot sweep), and fails there. v0.5.2 is
not the cause.

## Spec and intent

- `specs/versions/v0.5.1/` (the snapshot sweep, MS v0.5.1 §4, item 2).
- `specification_state_encoding`, `specification_snapshot_validity`: a
  state encodes, decodes and encodes to the same bytes.
- Verdict: **code bug**, in the engine's decoder. The encoding stays as it
  is, so no golden is re-recorded.

## Recommended fix

**Fixed** in 959dbc95, `internal/sim/monitoring`: `Decode` reads the rules
without checking their conditions, and `CheckRules` checks them in the
player scope once `decodeState` has read the optional sections. A rule on a
segment not active is still refused. **Test:**
`TestRuleOnActivatedSegmentRestores` and `TestRuleOnInactiveSegmentRefused`
(`internal/sim/activation_test.go`), in the normal `go test`.

## Change log

- **2026-12-22**: filed.
- **2026-12-22**: cause confirmed, since 4dbb2d0e; the fix is in
  `internal/sim/monitoring`, to be cleared before it is written.
- **2026-12-22**: resolved in 959dbc95, covered by
  `TestRuleOnActivatedSegmentRestores`; the whole-game set passes, all 8
  cases, nothing re-recorded. Severity High to Medium: a load falls back to
  a full replay, never into a wrong state.
