# Issue: a rebuild onto a disk that fails runs on and is announced finished

**ID:** `ISS-017_20261222_rebuild_finishes_onto_a_failed_disk`
**Ref:** `ISS-017`
**Date:** 2026-12-22
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/sim/site/rebuild.go` (`Work.endRebuild`)
**Affects:** `rebuild_finished` and `rebuild_failed` (`internal/content/notice_kinds.go`, `web/src/messages.ts`), `rebuild_array`'s availability
**Seen on:** branch `iss-016-rebuild-halts-on-disk-failure`, linux/amd64, Go 1.27.5; a temporary test, not committed; the same code on main 3aee5d39
**Reported by:** found while coding (ISS-016)
**Parallel to v0.6:** after a decision: the owner says whether this halts the rebuild and what the player is told; the fix then touches `internal/sim/site/rebuild.go`, the notice's wording (ux-writer, `web/src/messages.ts`) and not `internal/sim/monitoring`

---

## Summary

On a mirror of two disks, the replacement fails while the rebuild copies
onto it. The healthy disk keeps the array degraded, not lost, so the
rebuild runs on for hours and ends with "Rebuild of App server's array
finished." while the array is still degraded and its new disk dead.

## How to reproduce

1. In `internal/sim`, `newHardwareGame(t, noDraws)`, step 60,
   `degradedAndSwapped`, then `rebuild_array` on `app`.
2. An hour later, fail `d1`, the replacement.
3. Step to the scheduled end: the array reads rebuilding until then, then
   `rebuild_finished`, array `degraded`, `d1` failed.

## Cause

**Confirmed.** `FailPart` halts a rebuild only when the array is lost
(ISS-016), and `endRebuild` says finished whatever the array's state after
`syncWorking`, which skips a failed disk.

## Spec and intent

- `rule_rebuild_window` speaks only of a member failing beyond the
  tolerance. The owner's ruling of 2026-12-22 ("disk failing should halt
  the rebuild") may cover this case; it was given about a lost array.
- Verdict: **spec gap**. Proposed: any disk's failure that leaves the
  rebuild nothing to copy onto halts it at once, with `rebuild_failed` and
  words that say the array is degraded, not lost.

## Recommended fix

**Short term:** none. **Medium term:** halt as ISS-016 does, once the owner
and the wording (today "failed: the array is lost") are settled.
**Test:** the reproduction above.

## Change log

- **2026-12-22**: filed.
- **2026-12-22**: resolved in d43df3a4, after the owner's ruling (spec D656):
  the failure of a disk the rebuild copies onto halts it on that tick,
  `rebuild_failed` with the new cause `replacement_failed`, "the
  replacement disk failed, and the array is still degraded". Of two
  replacements copied onto at once, either one's failure halts it: our
  reading, wider than "nothing to copy onto" above. Covered by
  `TestReplacementFailingMidRebuildHaltsIt` and
  `TestOneOfTwoReplacementsFailingHaltsTheRebuild`
  (`internal/sim/rebuild_test.go`) and the UI's row in
  `web/tests/notices.test.ts`.
