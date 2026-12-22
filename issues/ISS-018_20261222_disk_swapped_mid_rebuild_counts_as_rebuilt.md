# Issue: a disk swapped while a rebuild runs counts as rebuilt at its end

**ID:** `ISS-018_20261222_disk_swapped_mid_rebuild_counts_as_rebuilt`
**Ref:** `ISS-018`
**Date:** 2026-12-22
**Severity:** Medium
**Status:** Open
**Component:** `internal/sim/site/arrays.go` (`Arrays.syncWorking`)
**Affects:** `internal/sim/site/rebuild.go` (`Work.endRebuild`), `internal/sim/site/orders.go` (`Orders.SwapPart`), `rebuild_finished`
**Seen on:** branch `iss-017-rebuild-onto-failed-disk`, linux/amd64, Go 1.27.5; a temporary test, not committed
**Reported by:** found while coding (ISS-017)

---

## Summary

A disk swapped in while a rebuild runs is in sync at that rebuild's
scheduled end, however late it came. On a mirror of two disks, a new disk
put in 5 seconds before the end gives "Rebuild of App server's array
finished." and an array ok: hours of copying are skipped.

## How to reproduce

1. In `internal/sim`, `newHardwareGame(t, noDraws)`, step 60,
   `degradedAndSwapped`, then `rebuild_array` on `app`, with no read error.
2. Five seconds before the scheduled end, `ReplacePart` on `d1` again.
3. Step past the end: `rebuild_finished`, array `ok`.

In play (read in the code, not played): `swap_part` is offered on a working
disk whenever a spare is on the shelf, and nothing holds it back during a
rebuild. A vendor's replacement goes through the same `ReplacePart`.

## Cause

**Confirmed.** `Arrays.ReplacePart` marks the new disk out of sync but does
not touch the rebuild in progress; `endRebuild` then calls `syncWorking`,
which puts every working member in sync, not only those present at the
rebuild's start.

**A second effect, on a mirror** (seen on `main` and a60a58a5 by the
pre-release review): swapping the good disk while the other rebuilds gives a
state `sim.Restore` refuses, "an array beyond its tolerance and not lost".
`office-server` can reach it. On load, the game is replayed in full.

**A related note:** queueing an image restore and `rebuild_array` on one box
in one tick, directly in `sim`, now also gives a refused state. A player
cannot (`already_pending`). `RebuildArray` could recheck for a running
restore.

## Spec and intent

- `rule_rebuild_window`: a rebuild lasts the replacement disk's capacity
  divided by its rebuild rate. `specs/sites-and-hardware.md` §5 is silent on
  a swap during a rebuild.
- Verdict: **spec gap**. To settle: a swap of a disk the rebuild copies onto
  halts it (as its failure does, D656), restarts it, or is refused.

## Recommended fix

**Short term:** none. **Medium term:** once settled, end or restart the
rebuild on such a swap, and at a rebuild's end sync only the disks it copied
onto (a mirror of 3 or 4 disks can have another disk swapped meanwhile).
**Test:** the reproduction above.

## Change log

- **2026-12-22**: filed.
- **2026-12-22**: the v0.5.2 pre-release review added the mirror's good disk
  swapped mid-rebuild (a state `sim.Restore` refuses), and the note on an
  image restore queued with `rebuild_array`.
