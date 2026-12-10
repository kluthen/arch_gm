# Issue: the healthy run's overall Apdex and response time print "none" for multi-journey or multi-segment scenarios

**ID:** `ISS-003_20261210_validator_healthy_apdex_none_multi_segment`
**Ref:** `ISS-003`
**Date:** 2026-12-10
**Severity:** Low
**Status:** Resolved
**Component:** `internal/validate/ablation.go`
**Affects:** the validation report's healthy-run summary lines ("lowest active Apdex", "mean response time"); `.claude/skills/scenario-writing/example-v03.yaml`'s report
**Seen on:** v0.3 wave 6, chunk 23: `scenarios/two-time-zones/` (two segments), `scenarios/launch-week/` (one `journey_mix` segment)
**Reported by:** found while coding (the game masters, writing both scenarios)

---

## Summary

The healthy run's overall lines read "lowest active Apdex none (no active
minute)" and "mean response time none (no traffic)" for a scenario with
several segments or a `journey_mix` segment, while each segment's line has
its figures (for example 0.9992 and 0.074 s). The summary reads the
single-journey observable, which such scenarios do not have. A game master
who reads only the summary sees no healthy-run figure.

---

## What happens

### Expected

The summary gives the healthy run's lowest active Apdex and mean response
time whatever the segments and journeys, or names the per-segment lines.

### Observed

"none" in the summary; the per-segment lines are correct.

### How to reproduce

1. `bin/archgm validate scenarios/launch-week/scenario.yaml`
2. Read the healthy run's summary lines and the per-segment line.

---

## Cause

**Confirmed** (read in the code): in the healthy watch, the overall figures
come only from `rd.apdex`, which resolves to no observable for these
scenarios, so the summary is skipped:

```go
if rd.apdex < 0 {
    break
}
```

---

## Spec and intent

- Specs: v0.3 MS §5 (v0.1 scenarios report as before); v0.3 MS §12,
  validator, **Report**: "the healthy run's top-level
  `lowest_active_apdex` and `mean_response_time` keep v0.1's meaning for
  one segment with one journey and are null otherwise; the per-segment
  figures carry them for every shape". The generated
  `schema/validation-report-v1.schema.json` says the same ("null ...
  beyond one segment with one journey").
- Verdict: **spec gap**, not a code bug. The JSON is as the spec states:
  the spec defines no overall figure for several segments or a
  `journey_mix` segment. What misleads is the text report, which prints
  that null with v0.1's reasons, "none (no active minute)" and "none (no
  traffic)", though there were active minutes and traffic; the spec does
  not say what the text prints then.
- Open for spec-writer (owner's call): either (a) the text report prints
  the null beyond one segment with one journey as "none (see each
  segment below)" (recommended: text only, JSON and v0.1 reports
  unchanged), or (b) the spec defines an overall figure (for example the
  lowest over the segments' minute Apdex, and the arrival-weighted mean
  response time over every segment), which changes the JSON of v0.3
  reports.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | High: every multi-segment or `journey_mix` scenario |
| Impact | Low: the figures are in the per-segment lines |
| Detectability | High: shown in the report |
| Current mitigation | read the per-segment lines |

---

## Recommended fix

**Short term:** the scenario-writing skill tells the game master to read
the per-segment lines.

**Medium term:** compute the overall figures from the segments' minute
Apdex (the lowest over segments) when there is no single-journey
observable, keeping v0.1 scenarios' output byte-identical.

**Test:** a validator test on a two-segment fixture checks the summary
carries a figure; `first-server`'s report unchanged.

**Fix (done), option (a)**, ruled by the v0.3 wave 6 driver under the
owner's delegation: the text report prints the healthy run's top-level
null as "none (see each segment below)" when the scenario is not one
segment with one journey (`Run.Journey` false: no `journey.*`
observable); for one segment with one journey it keeps "none (no active
minute)" / "none (no traffic)". The JSON and every committed
`validation.json` are unchanged. Covered by
`TestReportTextHealthyNoneBySegment` (the `two-segments` fixture, and
`few-days` with no active minute).

---

## References

- `internal/validate/ablation.go` (healthy watch, around lines 330-352)

---

## Change log

- **2026-12-10**: filed.
- **2026-12-10**: v0.3 wave 6 fixes: not fixed. The spec defines the
  top-level figures as null beyond one segment with one journey, so the
  JSON is right; the text wording needs a spec decision (options a and b
  under Spec and intent). Verdict changed to spec gap.
- **2026-12-10**: resolved on branch v0.3-w6-iss003 (commit "v0.3 wave 6:
  ISS-003, the healthy run's none by segment in the text report"),
  option (a).
