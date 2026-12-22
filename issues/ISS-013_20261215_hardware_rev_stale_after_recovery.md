# Issue: `hardware_rev` does not move when a recovery ends

**ID:** `ISS-013_20261215_hardware_rev_stale_after_recovery`
**Ref:** `ISS-013`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/sim/tick.go` (`Game.runPhase`, :192)
**Affects:** `internal/sim/site/known.go` (`Known.TouchKnown`, `FollowKnown`), `internal/sim/durability/front.go` (`Front.Phase`), `internal/sim/durability/recovery.go` (`finishReinstall`, `bootAfterRecovery`); the stream's frame (`internal/stream/frames.go`); clients that read the state again on `hardware_rev`
**Seen on:** main 120b56f4, linux/amd64, Go 1.27.5; a temporary test on `siteImageGame` (`internal/sim/recovery_test.go`), not committed
**Reported by:** found while coding (v0.5.2's coupling map)
**Parallel to v0.6:** yes — a one-call fix in `internal/sim/tick.go`'s run phase (mark the projection when durability's phase ends a recovery) and a test in `internal/sim`; it moves `hardware_rev` in saved state where a game meets the case, so any golden it changes is rewritten (`make golden`) in its own commit, best before v0.6's first wave that rewrites goldens; it must not change `internal/sim/site/known.go`'s projection or `internal/sim/monitoring`, which v0.6's sensors may change

---

## Summary

When an image restore ends on a site box whose hardware the player can
see, the array goes from lost to ok and the box starts booting, but
`hardware_rev` does not move. It moves only when something else is applied
from the queue: in the test, 60 ticks later, when the boot ended. A client
that reads the state again on `hardware_rev` shows the array as lost until
then.

---

## What happens

### Expected

`rule_hardware_rev_moves_on_known_change`: it moves when anything of the
hardware the player view shows changes, an array's state included, and
"whenever a box action the view shows starts or ends (a rebuild, a
reinstall, a boot)".

### Observed

The restore ended in tick 3068 (array ok, box restarting) with
`hardware_rev` at 1 and the kept projection different from the state's. It
moved to 2 after 60 more ticks, at the boot's end.

### How to reproduce

1. In `internal/sim`, `siteImageGame`'s scenario (`recovery_test.go:41`)
   with the edit `playerOn("office")` (`reach_test.go:79`) added, so
   `HardwareRev()` is on.
2. Lose the array and swap both disks (`loseArray(t, g, true)`), then queue
   the image restore (`restoreBlock(t, g, siteImage())`) and step one tick
   at a time until `RestoreRunning(boxApp)` is false.
3. Read `HardwareRev()`, then step one tick at a time until it moves.

Rerun on main e2a43d36 (2026-12-22, a temporary test, not committed): the
restore ended at tick 3070 (array ok, box restarting) with `hardware_rev`
at 1; it moved to 2 at tick 3130, at the boot's end.

---

## Cause

**Confirmed** for the image restore. `Known.FollowKnown`
(`internal/sim/site/known.go:188`) computes the projection only on a tick
marked by `Known.TouchKnown`, which has two callers: `applyDue` (per queue
entry, `internal/sim/tick.go:222`) and the out-of-memory kill
(`tick.go:367`). The run phase (`Game.runPhase`, `tick.go:192`, calling
`durability.Front.Phase`) runs after the queue's entries and marks
nothing, though it ends restores and reinstalls, which remake the array
and boot the box.

### Where this pattern exists today

**Lead,** read in the code and not run: `recovery.finishReinstall`
(`internal/sim/durability/recovery.go:154`), the same path for a
reinstall from the restore button.

---

## Spec and intent

- Specs and decisions: v0.4's `hardware_rev` (`specs/decisions.md`).
- Intent records: `rule_hardware_rev_moves_on_known_change` (DRAFT),
  `specification_known_hardware_projection`.
- Verdict: **code bug**.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Low: an image restore or reinstall of a site box, its site known to the player |
| Impact | Low: a stale array state on screen for the length of the boot |
| Detectability | Low: no test compares the projection after the run phase |
| Current mitigation | the boot's end is a queue entry, so the revision catches up then |

---

## Recommended fix

**Short term:** mark the projection (`touchKnown`) when the run phase ends a
recovery or changes a box's state.

**After v0.5.2, as its own change** (the owner's ruling, 2026-12-15):
`hardware_rev` is in the state encoding, so the fix changes state hashes
wherever a game meets this case, and v0.5.2 requires byte-identical
outputs. The refactor keeps today's behaviour.

**Test:** the reproduction above, as a test in `internal/sim`: after the
tick that ends the recovery, `hardware_rev` has moved.

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: the owner ruled it fixed after v0.5.2.
- **2026-12-22**: triage: still real, reproduced on main e2a43d36 (v0.5.2 is done, so the ruling's "after v0.5.2" is now); Component, Affects, Cause and How to reproduce brought to the package paths. Parallel to v0.6 annotated: yes.
- **2026-12-22**: resolved in cc654af3. The run phase marks the projection when a box's life changed in it; no golden or report moved. Covered by `TestHardwareRevMovesWhenARecoveryEnds` (`internal/sim/known_test.go`).
