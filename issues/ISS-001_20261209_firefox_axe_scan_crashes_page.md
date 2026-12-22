# Issue: Firefox's page crashes when axe and Playwright both read ARIA element references

**ID:** `ISS-001_20261209_firefox_axe_scan_crashes_page`
**Ref:** `ISS-001`
**Date:** 2026-12-09
**Severity:** Medium
**Status:** Resolved
**Component:** `web/tests/e2e/fixtures.ts`
**Affects:** every E2E spec's axe scan on Firefox (`expectAccessible`); `web/tests/e2e/home.spec.ts` showed it first
**Seen on:** Linux x86-64 (armenelos); Firefox 159.0, Playwright 1.65.2 rev 1572, headless; `@axe-core/playwright` 4.14.1; wave branch `v0.2-w2` at 0aa7090
**Reported by:** found while coding (v0.2 wave 2's gate)
**Parallel to v0.6:** yes — nothing to fix in the project until a Playwright whose Firefox no longer crashes; the check and the workaround's removal touch `web/tests/e2e/fixtures.ts` only, and the upgrade `web/package.json` and `web/package-lock.json` (after security-advisor's check, on its own branch, not while a v0.6 chunk changes the UI's dependencies); it touches no engine code, no schema, no golden

---

## Summary

Firefox 159's content process segfaults when Playwright's utility world and
the page's own world both read an element's ARIA element-reference property
(for example `ariaLabelledByElements`). It's a browser bug, not the app's,
but it crashed three E2E tests at the wave gate. A workaround in the test
harness keeps the axe scan running on Firefox. The workaround must go once
Firefox is fixed, because it changes what axe reads.

---

## What happens

### Expected

Every screen's axe scan runs on Chromium and Firefox (v0.2 plan, chunk 8;
MS §12), and passes or reports findings.

### Observed

On Firefox, `new AxeBuilder({ page }).analyze()` fails with
`frame.evaluate: Page crashed`. Under `DEBUG=pw:browser` the content
process "exited on signal 11". Chromium passes.

### How to reproduce

1. Firefox from Playwright 1.65.2 (rev 1572).
2. `page.setContent('<section id=s aria-labelledby=h><h2 id=h>Title</h2></section>')`.
3. `await page.getByRole('region', { name: 'Title' }).count()`. This is
   Playwright's name computation, which reads `ariaLabelledByElements` in
   its utility world.
4. `await page.evaluate(() => s.ariaLabelledByElements)`. The page crashes.
   The reverse order crashes too.

---

## Cause

**Confirmed**, outside the project: Firefox crashes when one element's
reflected ARIA element-reference property is read from two JS worlds.

- Playwright reads it in `getAriaLabelledByElements` (playwright-core, role
  engine) when it computes a name for `getByRole(..., { name })`, and when it
  polls `getByRole("alert")`.
- axe-core 4.14 reads it in `getIdrefsValue`, which reads `actualNode[prop]`
  before the attribute. In the failing tests the first read was in the
  `aria-allowed-attr` rule, through `getRole`, `hasAccessibleName` and
  `arialabelledbyText`.

### Where this pattern exists today

Any spec that queries by role with a name, or polls a role, before calling
`expectAccessible` on a page with `aria-labelledby` (every
`<section aria-labelledby>` on home and the briefing).

It also crashes without axe: a page-world evaluation (`evaluateAll`,
`allTextContents`) on a locator built with `getByLabel` or a named
`getByRole` runs that selector engine in the page's world, so the
element references are read there as well as in Playwright's utility
world. Found at v0.3 wave 5's gate in `web/tests/e2e/alerts.spec.ts`
("a rule on a signal", the rule form's `aria-labelledby`); the test now
reads the option groups through a CSS locator. The harness workaround
does not cover this case: a spec's page-world read goes through CSS.

---

## Spec and intent

- Specs and decisions: v0.2 build plan, chunk 8 (the harness fails on any
  serious axe finding, on both browsers) and spec D185.
- Intent records: none; test tooling stays out of ATD (the owner's rule).
- Verdict: neither a code bug nor a spec gap in the project. It is a
  third-party browser bug with a workaround in place.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | High on Firefox 159 for any spec that queries by role before scanning |
| Impact | Low for players (the app is unaffected). The workaround could hide an axe finding that depends on element reflection, but none was found: the results matched rule by rule |
| Detectability | High: the crash fails the test |
| Current mitigation | 27fd1d8. On Firefox, `expectAccessible` wraps the scan in `withoutElementReflection`, so the element-reference getters on `Element.prototype` return `null` for the scan's duration. axe then reads the `aria-*` attributes, the only way the UI sets references. The scan's results on the briefing page were identical with and without it, rule by rule, on both browsers |

---

## Recommended fix

**Short term:** keep the workaround (done, 27fd1d8).

**Medium term:** after each Playwright upgrade, run the repro above on its
Firefox. Once it no longer crashes, remove `withoutElementReflection` from
`web/tests/e2e/fixtures.ts`.

**Long term:** report the crash upstream (Mozilla, or Playwright for its
Firefox build). Not done yet.

**Test:** the repro above, as a short Firefox-only spec, once the workaround
is removed; `make e2e` on Firefox.

---

## Extra data

Before the fix, the failing tests in `web/tests/e2e/home.spec.ts` were
:180, :192 and :283. After it, `make e2e` passes on both browsers: 38
passed, 6 skipped.

---

## References

- `web/tests/e2e/fixtures.ts` (`expectAccessible`, `withoutElementReflection`)
- `web/tests/e2e/home.spec.ts`
- `specs/versions/v0.2/build-plan.md`, chunk 8; `specs/versions/v0.2/wave-log.md`, wave 2's gate

---

## Change log

- **2026-12-09**: filed at v0.2 wave 2's gate; workaround in 27fd1d8.
- **2026-12-11**: seen again at v0.4 wave 5's gate, `web/tests/e2e/hardware-money.spec.ts`: a page-world `evaluateAll` under a named `getByRole("form")` crashed Firefox; the test now reads the option groups through a CSS locator, as `alerts.spec.ts` does.
- **2026-12-22**: triage: still real. The repro above, run on main e2a43d36's Playwright (still 1.65.2, Firefox rev 1572), still ends in `page.evaluate: Page crashed`; the workaround is in place (`web/tests/e2e/fixtures.ts:221`, `withoutElementReflection` at :256). Parallel to v0.6 annotated: yes.
- **2026-12-22**: resolved in e1466bf6. Playwright 1.66.0's Firefox 162 no longer crashes on the reproduction; the workaround is removed. Covered by `lets a named role query and the page both read element references` (`web/tests/e2e/harness.spec.ts`).
