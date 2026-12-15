# Issue: the snapshot sweep misses some decode losses the golden cases never reach

**ID:** `ISS-012_20261215_snapshot_sweep_misses_some_decode_losses`
**Ref:** `ISS-012`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/save/golden_test.go`
**Affects:** `internal/sim/decode.go`, the optional sections' decoders (`internal/sim/disk.go`, …), v0.5.1 extraction chunks 14–22
**Seen on:** not seen yet; `main` after chunk 2's merge (029cd69)
**Reported by:** found while coding (senior-executor trial: planted decode bugs)

---

## Summary

MS §4 item 2 adds the snapshot sweep because "a section decoded wrongly
after a move would pass" the goldens. Of seven planted decode losses,
the sweep catches four and misses three: a box's backlog, a journey's
float compensation term (`errE`), and the disk's I/O backlog. The older
restore tests in `internal/sim` catch all three today, so nothing slips
through the suite as a whole, but the sweep is weaker than the spec
assumes while the extraction chunks move every decoder.

---

## What happens

### Expected

A wrongly decoded section fails the sweep (MS §4 item 2).

### Observed

| planted loss | sweep |
|---|---|
| `b.backlog` discarded (`decode.go`, boxes) | not caught |
| `j.errE` discarded (`decode.go`, minute integrals) | not caught |
| `g.disk.ioBacklog[i]` discarded (`disk.go`) | not caught |
| `s.badMinutes` discarded | caught, 13 cases |
| ship `since`, ship log `kb` discarded | caught, 1 case each |

Every catch is the snapshot being refused (the restored state does not
hash to its checkpoint); none comes from the final-save comparison.

### How to reproduce

1. In `internal/sim/decode.go`, replace `b.backlog = d.float()` with
   `_ = d.float()`.
2. `go test ./internal/save -run '^TestGolden$'`: passes.
3. `go test ./internal/sim`: fails (`TestRestoreDuringAPush`, …).

---

## Cause

**Lead:** at each case's middle daily checkpoint the lost value is
probably zero (no box backlog, no I/O backlog at midnight in any golden
case), or its loss does not change the checkpoint hash or the rest of
the run. Not confirmed which; the `errE` miss is the surprising one.

---

## Spec and intent

- Specs and decisions: v0.5.1 MS §4 item 2; build plan chunk 2.
- Intent records: `rule_daily_state_checkpoints`,
  `specification_snapshot_validity`.
- Verdict: **spec gap**: the sweep does what chunk 2 specified (the
  middle checkpoint of each golden case); its reach depends on what the
  golden cases hold at that tick, which MS §4 does not ask about.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Low: the restore tests in `internal/sim` still catch these |
| Impact | High if it slips: a resumed game diverges from a replayed one |
| Detectability | Low for the sweep alone |
| Current mitigation | `TestRestoreDuringAPush`, `TestRestoreGivesTheSameGame`, `TestDataAndIOBacklogResumeAcrossASave` and kin |

---

## Recommended fix

**Short term:** say in `docs/quality.md` that the sweep does not replace
the restore tests; extraction chunks keep them passing unchanged (they
already must).

**Medium term:** sweep every daily checkpoint, or a checkpoint chosen
where backlogs are non-zero, and assert the restored state re-encodes to
the same bytes as the original state at that tick.

**Test:** the three planted losses above fail the sweep.

---

## References

- `internal/save/golden_test.go` (`resume`)
- `internal/sim/decode.go`, `internal/sim/disk.go`
- `~/work/senior_trial/eval/mutations/c2/` (M4, M5, M8)
- `~/work/senior_trial/RESULTS.md` (chunk 2, mutation catches)

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: resolved by v0.5.1 chunk 24 (branch `v0.5.1-c24-guards`, spec D571). Cause confirmed: the sweep only decoded the middle checkpoint, and a journey's `errE` is zero at every minute's end, so at every checkpoint; no golden case holds a disk I/O backlog at any tick. `TestGolden`'s `sweep` now decodes every daily checkpoint's snapshot and, between checkpoints, the stepped game's state every ten minutes, half a minute in, re-encoding it to the same bytes. The planted `b.backlog` loss fails 3 cases, the `j.errE` loss 8; the `ioBacklog` loss fails `TestDataAndIOBacklogResumeAcrossASave` (`internal/sim`), the restore test whose state holds it, as `docs/quality.md` says. `TestGolden` 35.5 s → 47.2 s (bound +20 s).
