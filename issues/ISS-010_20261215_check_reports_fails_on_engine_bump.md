# Issue: `make check-reports` fails on every scenario once the engine version moves to 0.5.1

**ID:** `ISS-010_20261215_check_reports_fails_on_engine_bump`
**Ref:** `ISS-010`
**Date:** 2026-12-15
**Severity:** Medium
**Status:** Resolved
**Component:** `tools/check-reports.sh`
**Affects:** `Makefile` (`check-reports`, the plan's M2), `scenarios/*/validation.json`, the v0.5.1 release gate
**Seen on:** not seen yet; `main` at chunk 2's merge (029cd69) onward
**Reported by:** found while coding (senior-executor trial, a chunk-builder rerun of chunk 2 flagged it; the merged version has the same behaviour)

---

## Summary

`make check-reports` compares each scenario's freshly written
`validation.json` with the committed one byte for byte. Every report
carries `"engine": "0.5.0"`. When the release gate moves the engine
version to 0.5.1, all eight reports differ on that field alone, so M2
fails at the release gate for a change MS §4 allows.

---

## What happens

### Expected

MS §4 item 1 allows one set of bytes to move at the release gate: "the
release gate's engine version, the only other bytes that move (the saves'
`engine` field becomes `0.5.1`)". The reports' check (item 4) should pass
on an engine-version bump and fail on anything else.

### Observed

The check fails on all eight scenarios, each naming the `engine` line.

### How to reproduce

1. On `main`, change the engine version constant to `0.5.1` (guessed
   step: the constant the validator writes into `engine`).
2. `make check-reports`.
3. Every scenario is named; the diff shows only the `engine` line.

---

## Cause

**Confirmed** (read in the code): `tools/check-reports.sh` runs `cmp -s`
on the whole file; `scenarios/first-server/validation.json` line 4 is
`"engine": "0.5.0"`.

### Where this pattern exists today

The golden saves carry the same field; MS §4 item 1 already names their
re-record at the release gate. The reports are not named.

---

## Spec and intent

- Specs and decisions: v0.5.1 MS §4 items 1 and 4; build plan M2.
- Intent records: none specific.
- Verdict: **spec gap**: MS §4 names the saves' `engine` field moving at
  the release gate but not the reports'. Spec-writer settles whether the
  release gate regenerates the reports (`--update`) as its one allowed
  report change, or the check ignores `engine`.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | High: certain at the release gate |
| Impact | Low: a failed gate step, no product effect |
| Detectability | High: the check names every scenario |
| Current mitigation | none; the release gate's steps don't mention it |

---

## Recommended fix

**Short term:** the release gate regenerates the reports right after the
version bump, in their own commit, with a diff showing only `engine`
lines; MS §4 says so.

**Medium term:** `check-reports.sh` compares the reports with the
`engine` field masked, and a separate one-line check asserts it equals
the engine version.

**Test:** run `make check-reports` with the version bumped; it passes
only when nothing but `engine` moved.

---

## References

- `tools/check-reports.sh` (the `cmp -s` comparison)
- `scenarios/*/validation.json` (`engine` field)
- `specs/versions/v0.5.1/master-spec.md` §4
- `~/work/senior_trial/RESULTS.md` (chunk 2 comparison)

---

## Change log

- **2026-12-15**: filed.
- **2026-12-15**: resolved by v0.5.1 chunk 24 (branch `v0.5.1-c24-guards`, spec D571): MS §4 item 1 now names the reports' `engine` field among the bytes the version's commit rewrites; `tools/check-reports.sh` still compares byte for byte and, when a report differs only on its `engine` line, names it "only the engine version differs: the version's commit did not rewrite it". Covered by `make check-reports` (shown with `EngineVersion` at 0.5.1: all eight scenarios named with that message; a non-engine difference still named as a plain difference).
