# Issue: a rebuild lost to an unreadable sector loses the array without `data_lost`

**ID:** `ISS-014_20261215_rebuild_hit_loses_array_without_data_lost`
**Ref:** `ISS-014`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/sim/site/rebuild.go` (`Work.endRebuild`, :431)
**Affects:** `internal/sim/site/front.go` (`Hardware.FailPart`, :257, which records `FactDataLost`), `internal/sim/facts.go:47` (`FactDataLost` routed to durability), `internal/sim/durability/losses.go:379` (`arrayLost`, the data on a lost array); `internal/sim/rebuild_test.go:84-130` and the order tests pin today's behaviour
**Seen on:** v0.5.2-w1 at 48428ae9, linux/amd64, Go 1.27.5; a probe in the order tests' hardware game, not committed
**Reported by:** found while coding (v0.5.2 wave 1, chunk 3's order tests, a senior-executor's resume)
**Parallel to v0.6:** yes — the fix records the array's data lost in `internal/sim/site/rebuild.go`'s rebuild hit and updates the tests that pin today's behaviour (`internal/sim/rebuild_test.go`, the order tests); it adds a `data_lost` notice where a game meets the case, so any golden it changes is rewritten in its own commit, best before v0.6's first wave that rewrites goldens; it must not touch `internal/sim/monitoring` or the observables

---

## Summary

When a rebuild hits an unreadable sector, `Work.endRebuild`
(`internal/sim/site/rebuild.go:431`) loses the array (`loseArray`),
records `FactBoxChanged` and sends `rebuild_failed`, but records no
`FactDataLost`. `Hardware.FailPart` (`internal/sim/site/front.go:257-267`)
does record it when a part's failure loses an array, and `sim/facts.go:47`
routes it to durability's `arrayLost` (`durability/losses.go:379`). In a
probe (v0.5.2 wave 1), box `db`, which holds data `ledger`, lost its array
to a rebuild hit: `rebuild_failed`, no `data_lost`. Read again on main
e2a43d36 (2026-12-22): unchanged.

## Expected

losses.go:538 says "a lost array loses the data on it where data is
declared". By that rule the rebuild's loss should lose `ledger`, as a
part's failure would. Unless losing the array this way is meant to keep
the data, which no rule found says.

## The owner's ruling (2026-12-16)

A bug: a lost array loses its data whatever lost it. Fixed after
v0.5.2, with ISS-013.

## Why it is not fixed now

Fixing it changes behaviour (notices, the data's state, possibly golden
replays). v0.5.2 is a refactor that changes no byte, so it is for the
owner to rule on and a later version to fix. The order tests pin today's
behaviour (chunk 3's point 10).

## Change log

- **2026-12-15**: filed.
- **2026-12-16**: the owner ruled it a bug, fixed after v0.5.2 with ISS-013.
- **2026-12-22**: triage: still real at main e2a43d36 (read in the code); Component, Affects and summary brought to the package paths. Parallel to v0.6 annotated: yes.
- **2026-12-22**: resolved in 630d1d41. The rebuild's hit records the array's data lost, as a part's failure does; no golden or report moved. Covered by `TestRebuildHitLosesTheDataOnTheArray` (`internal/sim/rebuild_test.go`).
