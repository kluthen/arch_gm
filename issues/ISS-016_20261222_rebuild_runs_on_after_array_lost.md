# Issue: a rebuild runs on to its scheduled end after a disk failure loses the array

**ID:** `ISS-016_20261222_rebuild_runs_on_after_array_lost`
**Ref:** `ISS-016`
**Date:** 2026-12-22
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/sim/site/front.go` (`Hardware.FailPart`), `internal/sim/site/rebuild.go` (`Work.endRebuild`)
**Affects:** `rebuild_array`'s availability, the `rebuild_failed` notice, the box's shown action, `internal/sim/rebuild_test.go`
**Seen on:** main 3aee5d39, linux/amd64, Go 1.27.5; `TestDiskFailingMidRebuildLosesTheDataAndFiresTheAlerts`
**Reported by:** documentalist's preflight for ISS-014 (`data_lost` against `rule_rebuild_window`), then the owner's ruling

---

## Summary

A disk failing mid-rebuild beyond the array's tolerance loses the array and
its data at once (`data_lost`), but the rebuild stayed in progress for hours,
`rebuild_failed` came only at its scheduled end, and `rebuild_array` was not
listed until then.

## Expected

The owner's ruling, 2026-12-22: "if the disks fails mid rebuild, the data
lost should be announced at once. (disk failing should halt the rebuild and
trigger alerts)".

## Observed

`data_lost` on the failure's tick; the work still in progress after it;
`rebuild_failed` (`member_failed`) at the scheduled end. Alert rules on the
array already fired.

## Cause

**Confirmed.** `FailPart` left the box's work alone; only the scheduled end
(`endRebuild`) looked at the lost array. As specified until the ruling (spec
D373).

## Spec and intent

- `rule_rebuild_window`, `rule_rebuild_array_action`,
  `rule_hardware_notice_kinds`; spec D373, amended by the ruling.
- Verdict: **spec gap**, settled by the owner.

## Recommended fix

`FailPart` halts the rebuild when the failure loses the array.
**Test:** `TestMemberFailingMidRebuildHaltsIt`,
`TestDiskFailingMidRebuildLosesTheDataAndFiresTheAlerts`.

## Change log

- **2026-12-22**: filed.
- **2026-12-22**: resolved in 3de242dd. Ruling recorded as spec D652. A disk failing within the tolerance is ISS-017. Covered by the two tests above (`internal/sim/rebuild_test.go`).
