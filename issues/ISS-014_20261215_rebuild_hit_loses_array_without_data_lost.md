# Issue: a rebuild lost to an unreadable sector loses the array without `data_lost`

**ID:** `ISS-014_20261215_rebuild_hit_loses_array_without_data_lost`
**Ref:** `ISS-014`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Open
**Component:** `internal/sim/rebuild.go` (`endRebuild`)
**Affects:** `internal/sim/losses.go` (the data on a lost array), `internal/sim/hardware.go` (`failPart`)
**Seen on:** v0.5.2-w1 at 48428ae9, linux/amd64, Go 1.27.5; a probe in the order tests' hardware game, not committed
**Reported by:** found while coding (v0.5.2 wave 1, chunk 3's order tests, a senior-executor's resume)

---

## Summary

When a rebuild hits an unreadable sector, `endRebuild` sets `a.lost = true`
(rebuild.go:386), settles the box and sends `rebuild_failed`, but never
calls `arrayLostData`. `failPart` does call it when a part's failure loses
an array (hardware.go:318). In a probe, box `db`, which holds data
`ledger`, lost its array to a rebuild hit: `rebuild_failed`, no
`data_lost`.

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
