# Issue: a policy editor test asks for the estimate twice on a loaded host

**ID:** `ISS-015_20261222_policy_editor_estimate_test_flaky_under_load`
**Ref:** `ISS-015`
**Date:** 2026-12-22
**Severity:** Low
**Status:** Resolved
**Component:** `web/tests/policy-editor.test.ts`
**Affects:** `web/src` policy editor (the live estimate), `make quality`, `make test-web`
**Seen on:** host (AMD Ryzen 5 PRO 8640HS), load average ~10 from parallel Go test runs; `make quality` on branch `quality-owners-coverage` (no change under `web/`), 2026-12-22
**Reported by:** found while coding (a coding agent's `make quality` run)
**Parallel to v0.6:** yes — if the fix stays in the test (`web/tests/policy-editor.test.ts`, awaiting the editor's settled state); a fix in the editor itself (`web/src/components/BackupPolicyDialog.vue`, `PolicyEstimate.vue`, `rail/BackupsPart.vue`) waits until v0.6's overview of every backup policy has settled those files; it touches no engine code, schema or golden

---

## Summary

The UI test "asks at once for the draft as preset, create included,
nothing saved" failed once with `expected 1, got 2` estimate requests,
then passed three runs out of three alone and on the full rerun. A gate
that fails at random on a busy machine costs a re-run and hides real
failures.

---

## What happens

### Expected

Opening a new policy asks the server for the estimate once, for the
draft as preset (`web/tests/policy-editor.test.ts:321`).

### Observed

Two estimate requests recorded, once, under load; never reproduced on a
quiet run.

### How to reproduce

1. Load the host (parallel `go test ./internal/...` runs, load ~10). *(guessed)*
2. `make test-web`, or the test file alone, several times.
3. Look for `expected 1, got 2` at line 327.

---

## Cause

**Lead.** The test already uses fake timers, so the 600 ms debounce
cannot fire late; a second ask must come from another trigger: a
watcher firing again as `openNew()` settles (the draft set twice, or a
mount-time ask beside the watcher's) when microtasks interleave
differently under load. Not confirmed.

```
web/tests/policy-editor.test.ts:321-327
  vi.useFakeTimers();
  const { estimates, actions } = serve();
  await openNew();
  expect(estimates.length).toBe(1);
```

### Where this pattern exists today

Other tests that count requests right after an `await` of a mount
helper in `web/tests/` (not surveyed).

---

## Spec and intent

- Specs and decisions: the policy editor's live estimate (v0.5 UI).
- Intent records: none checked.
- Verdict: **code bug** if the editor can really ask twice (a duplicate
  request); otherwise a test bug (the count read before the editor
  settles).

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Low: seen once, under heavy load |
| Impact | Low: a gate re-run; at worst one extra estimate request |
| Detectability | High: the test names it |
| Current mitigation | a re-run passes |

---

## Recommended fix

**Short term:** run the file in a loop under load (`stress`, or parallel
`go test`) to reproduce and log what triggered each request.

**Medium term:** if the editor asks twice, make the ask idempotent for
the same draft; if the test reads early, await the editor's settled
state before counting.

**Long term:** a helper that waits for the component to be idle before
counting requests.

**Test:** the same test, repeated under load without a failure.

---

## Extra data

The failing run: `make quality` in `/home/bastien/work/arch_gm-wt/quality-owners-coverage`,
2026-12-22; then 3/3 passes alone and the full rerun green.

---

## References

- `web/tests/policy-editor.test.ts:321-343`

---

## Change log

- **2026-12-22**: filed.
- **2026-12-22**: triage: not reproduced in 26 runs of the test (8 in a row, then 18 in six parallel runs, load ~2.7); kept Open as a lead. Parallel to v0.6 annotated: yes.
- **2026-12-22**: resolved in 29a4ce45. Cause confirmed: a test bug, not the editor. Editors left mounted by earlier tests kept their real 600 ms rest, which ended inside this test; `enableAutoUnmount` unmounts them. Covered by the same test, `asks at once for the draft as preset`, run with 700 ms of stall before it.
