# Issue: the same-tick order test does not pin the order between hardware kinds

**ID:** `ISS-011_20261215_same_tick_test_misses_hardware_ranks`
**Ref:** `ISS-011`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/sim/queue_order_test.go`
**Affects:** `internal/sim/queue.go` (`entryKinds` ranks), v0.5.1 chunk 16 (site hardware extracted) and every later change to the queue
**Seen on:** not seen yet; `main` after chunk 10's merge (6ced88c)
**Reported by:** found while coding (senior-executor trial: a planted rank swap went uncaught)

---

## Summary

`TestSameTickOrder` pins a box completion against a hardware instant,
an event against its announcement and an offer's push, and the contract
step against the daily batch. It never puts two hardware kinds on one
tick. Swapping the ranks of a ticket and a delivery in `entryKinds`
passes every test in `internal/sim` and `internal/save`, goldens
included. The order the hardware kinds apply in is therefore unguarded
while chunk 16 moves the hardware's methods.

---

## What happens

### Expected

MS §4 item 3: the queue's order on same-tick collisions is pinned by a
table test written against today's code; a refactor that changes it
fails.

### Observed

A ticket ↔ delivery rank swap is caught by nothing.

### How to reproduce

1. In `internal/sim/queue.go`, swap the ranks of the ticket and delivery
   kinds in `entryKinds`.
2. `go test ./internal/sim ./internal/save`.
3. Everything passes.

---

## Cause

**Confirmed** (shown by the trial's mutation run, on both the merged
code and a rerun's): the test's hardware case has one hardware instant
against box completions; no case has two hardware kinds due together,
and no golden case reaches such a tick.

### Where this pattern exists today

Any pair of kinds within one class that no case puts together. The
event/offer-push and announcement pairs are covered; the hardware ranks
(power, arrival, delivery, ticket, rebuild, failure) are not, pairwise.

---

## Spec and intent

- Specs and decisions: v0.5.1 MS §4 item 3; build plan chunk 2.
- Intent records: `rule_tick_processing_order`,
  `specification_hardware_instants_queue`.
- Verdict: **code bug** (the guard is narrower than MS §4 item 3 asks).

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Medium: chunk 16 rewrites the hardware's queue entries |
| Impact | Medium: a silent change of simulation order in hardware scenarios |
| Detectability | Low: no test fails |
| Current mitigation | the goldens, which reach no such tick |

---

## Recommended fix

**Short term:** add a case to `TestSameTickOrder` with every hardware
kind due on one tick (plus a box completion), pinning today's order,
before chunk 16 starts.

**Medium term:** derive the expected order from a hand-written list and
assert it against `entryKinds` for every pair.

**Test:** the trial's rank swap (ticket ↔ delivery) must fail the new
case.

---

## References

- `internal/sim/queue_order_test.go` (`TestSameTickOrder`)
- `internal/sim/queue.go` (`entryKinds`)
- `~/work/senior_trial/RESULTS.md` (chunk 10, mutations)

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: resolved by v0.5.1 chunk 24 (branch `v0.5.1-c24-guards`, spec D571): `TestSameTickOrder` gains "a completion with every hardware kind" (a box's completion with a power, ticket, delivery, arrival, rebuild and failure instant on one tick), pinning today's order. The ticket ↔ delivery rank swap in `entryKinds` now fails it.
