# Issue: the felt ablation misreads customers lost on a renewal at a game's last tick

**ID:** `ISS-002_20261210_validator_ablation_misses_renewal_tick`
**Ref:** `ISS-002`
**Date:** 2026-12-10
**Severity:** Medium
**Status:** Resolved
**Component:** `internal/validate/ablation.go`
**Affects:** `ablate` (the felt/unnoticed check of each event, stage 7), `unnoticed_event_felt` findings, the per-event "customers lost" figure in validation reports; scenarios whose game ends on an `account_renews` objective judged at a renewal
**Seen on:** v0.3 wave 6, chunk 23 (branch v0.3-c23-scenarios), drafting `scenarios/two-time-zones/`
**Reported by:** found while coding (the game master, writing `two-time-zones`)

---

## Summary

When a game ends at a contract account's renewal (the renewal decides an
`account_renews` objective, so the game ends on that tick, off a minute's
end), the ablation compares the ablated run's customers at its last tick
with the idle run's customers recorded at the last minute's end, which
predate the account lost on the renewal tick. An event that changes nobody
is then reported as costing "-1 customers", and is refused as
`unnoticed_event_felt`; a felt event reports one customer fewer lost than
it cost.

---

## What happens

### Expected

An event's felt measure compares the whole customer state of the run
without it and the idle run at the same instants
(`rule_felt_on_whole_customer_state`); an event nobody is active for is
unnoticed, and the customers it cost are counted, renewals included.

### Observed

- A weekend crash with nobody active anywhere (largest satisfaction
  difference exactly 0) was refused as `unnoticed_event_felt` with
  "-1 customers lost".
- `two-time-zones`' `sydney-morning` crash reports "0 customer(s) lost"
  where the idle run loses the Harbourside account at its renewal.

### How to reproduce

1. Take `scenarios/two-time-zones/scenario.yaml` and add a crash on a
   weekend with no segment active, declared `unnoticed`.
2. `bin/archgm validate <copy>/scenario.yaml`.
3. See the `unnoticed_event_felt` finding with -1 customers lost.
   (Steps 1-3 as the game master reported them; not re-run by the chunk
   owner.)

---

## Cause

**Lead** (read in the code, consistent with the observations): `ablate`'s
minute hook records `last[k]` at every hook call, including the run's stop,
but the idle run's customers are sampled only at minute ends. The comment
states the assumption that renewals break:

```go
// ... Customers move only at a minute's
// end, so the idle run's customers at a run's end are those of the last
// minute's end before it.
```

A renewal resolves at its own tick (00:00:01 in `two-time-zones`), so the
idle run's last recorded count misses it.

### Where this pattern exists today

Any other comparison in `internal/validate/ablation.go` that reads the idle
run's per-minute samples at a run's end (`idle.customers`, `idle.accounts`).

---

## Spec and intent

- Intent records: `rule_felt_on_whole_customer_state`, contracts' renewal
  rules (v0.3).
- Verdict: **code bug**.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Medium: any scenario ending on a renewal objective |
| Impact | Medium: a valid scenario refused, or a wrong figure in the report |
| Detectability | High: the finding shows in the validation report |
| Current mitigation | `two-time-zones` dropped its rehearsal crash |

---

## Recommended fix

**Short term:** none in scenarios; a game master avoids an unnoticed event
in a scenario ending on a renewal.

**Medium term:** sample the idle run's customers at its end tick as well,
and compare the ablated run's end with that, not with the last minute's
end.

**Long term:** drop the "customers move only at a minute's end" assumption
from the ablation.

**Test:** a validator fixture ending on a renewal with an unnoticed event
in an inactive window; it validates, and a felt event's lost count includes
the renewal.

**Fix (done):** the idle run records each segment's customers at its end
tick (`Run.endCustomers`); `ablate` compares the ablation run's customers
at its end with the idle run's at that same tick (`idleCustomersAt`: the
end, a minute's end, or the idle run replayed to an off-minute tick when
the ablation run ends first). Covered by `TestAblationAtARenewalEnd` and
the fixture `testdata/scenarios/valid/ends-on-renewal/` (a weekend crash,
unnoticed, in a game ending on a lost renewal).

---

## References

- `internal/validate/ablation.go` (`ablate`, around lines 513-560)
- `scenarios/two-time-zones/`

---

## Change log

- **2026-12-10**: filed.
- **2026-12-10**: resolved on branch v0.3-w6-fixes (commit "v0.3 wave 6
  fixes: ISS-002, the ablation at a renewal end"); `two-time-zones`'
  `sydney-morning` now reports 1 customer lost (`validation.json`).
