# Global review v0.5, part D: web UI code quality and maintainability

Snapshot: /home/bastien/work/arch_gm-wt/review (7bf43ef). I only read code: I ran no build, no tests and no install (node_modules is absent).
Paths below are relative to `web/src` unless they say otherwise.

## 0. Shape at a glance

- About 31.7k lines in total; about 29k without `api/types.gen.ts`. One runtime dependency (`vue` 3.5.46). There is no router library and no Pinia: `router.ts` is hand-written, and each store is a class around `reactive()`.
- Largest hand-written files (lines): `messages.ts` 2166, `components/map/layout.ts` 1407, `durability.ts` 1371, `components/rail/BoxTab.vue` 1330, `components/map/MapView.vue` 1120, `components/BackupPolicyDialog.vue` 1042, `stores/game.ts` 998, `notices.ts` 940, `components/rail/SiteTab.vue` 810, `components/map/Box.vue` 781, `components/HistoryChart.vue` 763.
- Growth by version (lines at the v0.3 baseline 07a33be, then v0.5 wave 1 1d218af, then now):
  - BoxTab.vue: 738, 1028, 1330
  - MapView.vue: 540, 656, 1120
  - layout.ts: 343, 688, 1407
  - stores/game.ts: 863, 962, 998
  - durability.ts: 0, 0, 1371
  
  BoxTab and the map have grown in every version.
- Layout of `src/`: 28 domain modules at the top level (`durability.ts`, `notices.ts`, `condition.ts`, `format.ts`, ...), plus `components/` (37 files), `components/map/`, `components/rail/`, `stores/` (game, home), `views/`, `api/` and `chart/`. There is no `composables/` folder. The `use*` composables are spread over `gameScreen.ts`, `viewport.ts`, `loading.ts`, `lostAck.ts` and `durability.ts:760`.
- Styling: no `.vue` file has a `<style>` block. Every class comes from `ui_ux/ui_common.css`, pulled in by `styles.css`, and Tailwind's own theme is switched off. `tokens.ts` reads the few values code needs from the CSS custom properties at run time.

---

## HIGH

### H1. The map re-renders whole at 60 Hz while the dots move
- **Evidence:** `components/map/MapView.vue:751-757` writes `phase.value` on every `requestAnimationFrame`. MapView's own template reads `phase` three times: `:phase="phase"` at lines 1029, 1053 and 1072. So MapView's render function runs again on every animation frame, about 60 times a second, whenever the game is running.
  - That template is 285 lines. It has `v-for` loops over frames, segments, thirds, `drawnLines` (twice: line layer and label layer) and boxes.
  - Every `MapLine` in both layers takes `phase` as a prop, so each one re-renders, and `Line.vue:107` reruns `dotsOn(...)`. The label layer (1033-1054) receives `phase` too, even though labels have no dots.
  - On top of this, every `MapBox` re-renders on each stream frame, because `:clock` and `:tick` change (1093-1094) and the `gaps` watcher (`Box.vue:439-451`) builds a new object every time.
- **Why it matters:** today's maps have about 6 boxes and this is cheap. v0.8–v0.12 bring modules, instances and regions, which multiply nodes and lines. The cost grows with the size of the whole map, not just the dots.
- **Fix:**
  - Keep `phase` out of MapView's template. Either provide it through `provide/inject` as a `shallowRef` read only inside `Line`/`Strands`, or let one small `<DotLayer>` component own it.
  - Do not pass `phase` to the label layer at all.
  - Better still, draw the dots with CSS (animate `stroke-dashoffset` on a dashed path). The tempo would then be a token, and Vue would do no work per frame.
- **Effort:** S–M (half a day to a day). Then re-run `tests/measure/m2-stream.spec.ts` on a scenario with many boxes (see L6).

### H2. `durability.ts` (1371 lines) mixes five concerns
- **Evidence:** in a single module:
  - **Store mutation:** `applyDurability` (66-110) writes into the store's `State` in place, and `courierArrived` (123) decides when to read again. Both are called from `stores/game.ts:787-792`.
  - **Selectors:** `policies`, `copies`, `sourceBox`, `policiesOfBox`, ...
  - **Wording:** `summary`, `lastRun`, `restoreProgress`, `whereWords`, ...
  - **Formatting used across the app:** `duration` (274) and `dataSize` (286). `notices.ts:32` imports both from here.
  - **The editor's form model:** `Draft`, `draftOf`, `newDraft`, `params`, prefills.
  - **Network:** a composable with timers (`useEstimate` at 760), plus `sendBackup` and `sendRestore` (1359-1371).

  It went from 0 to 1371 lines within v0.5. v0.4's hardware followed the same pattern with `hardware.ts` + `partRow.ts` + `suppliers.ts`.
- **Why it matters:** every later feature with this much detail (modules, regions) will copy the pattern. The store's frame overlay currently depends on a module about words.
- **Fix:** split it into `durability/slice.ts` (`applyDurability`, `courierArrived`, the selectors), `durability/words.ts`, `durability/draft.ts`, `durability/estimate.ts` (`useEstimate`) and `durability/send.ts`. Move `duration` and `dataSize` into `format.ts`. This is mechanical, and the existing tests (`backups-part`, `policy-editor`, `restore-dialog`) catch regressions.
- **Effort:** M (1 day).

### H3. Deciding when to re-read is hard-coded in the store, per notice kind, and it grows with every version
- **Evidence:** `stores/game.ts:158-224` keeps four hand-written sets of notice kinds: `LISTING_REREADS` (7), `STATE_REREADS` (9), `DURABILITY_REREADS` (8) and `HARDWARE_REREADS` (13).
  - `applyNotice` (857-874), `applyAction` (832-850), `applyLedger` (886-893) and `applyRule` (904) add special cases. Examples: "read the state when an alert fires", "read the state on a resize or go_on_site", "read the state when the UTC day changes" (`utcDay`, 227 and 765).
  - `courierArrived` (`durability.ts:123`) compares a disk's `arrives` time with the clock so that the client knows when to re-read.
  - Only hardware has a server-side signal for this (`hardware_rev`, used at `stores/game.ts:804-811`).
- **Why it matters:**
  - Every new kind of notice or action needs a matching edit in the UI store. If one is missed, the screen stays stale until some other notice happens to trigger a read, and no test fails, because the golden streams only cover kinds that already exist.
  - Knowing which server event changes which document is engine knowledge kept in the client. It sits close to `rule_ui_holds_no_rule`.
  - With more boxes and regions, every ledger line and many notices cause a full `GET /state` (`applyLedger` re-reads on every entry). Each of those replaces `model.state` and lays the map out again (see M5).
- **Fix:** do what `hardware_rev` already does, more widely. Either the frame carries revision counters per document (`state_rev`, `actions_rev`, and `alerts_rev` if needed), or each notice, action and ledger message carries an `invalidates: ["state","actions"]` field. The store then re-reads on a counter change and the four sets go away.
- **Effort:** M on the server (schema plus emitting the counters) and S in the UI. Needs a spec decision. Worth doing before v0.8 adds more kinds.

---

## MEDIUM

### M1. Rule leak: the UI sorts observables into kinds itself, and that already drifted (`<box>.disk`)
- **Evidence:** `condition.ts:115-155` (`observable()`) works out an observable's kind from the shape of its name.
  - It recognises `tail === "cpu" || tail === "mem"`, the fixed lists `SEGMENT_FIGURES` and `MONEY`, and `status`/`array`/`power` for hardware.
  - From that kind it decides:
    - the unit: `unitOf`, 390
    - which operators are offered: `opsFor`, 183, where "has no data" is offered only for box metrics and hardware
    - the default operator: `defaultOp`, 195
    - the Watch groups: `watchGroups`, 453, whose loop over metrics is hard-coded to `["cpu","mem"]` at 459
- **The drift:** the engine grants `<box>.disk` to the player (`internal/sim/observables.go:49,281`; `internal/view/lanes.go:217`).
  - In the UI it becomes kind `other`. It is listed under "Other" by its raw name (`db.disk`), with unit "number", so a value shows as `90` and not `90%`.
  - "has no data" is not offered for it, although the DISK gauge can show no data.
  - Its words read "db.disk is above 90". `tests/box-tab.test.ts:1402` builds a `db.disk>90` rule but does not check how it is worded.
- **Also:**
  - `MapView.vue:489` and `:508` split `rule.observable` on `"."` to find the box. That breaks as soon as observables get deeper names, which instances may bring (`box.instance.metric`).
  - `condition.ts:327-339` and the `hardwareWords` tables keep the engine's ordered list of hardware status values (0 = ok, ...) on the client.
- **Fix:** the hello's observable list (or the catalogue) should carry each observable's `unit`, `subject` (box, segment or part), `group`, `nodata_allowed` and, for hardware, the value words. The UI then only renders. As a stopgap, add `disk` to the `box-metric` branch, `metric`'s type and `watchGroups`, and add a wording test.
- **Effort:** S for the stopgap; M for the proper fix (schema plus `condition.ts`).

### M2. Rule leak, recorded as a decision but missing from the rule: the policy editor's defaults are the client's
- **Evidence:** `durability.ts:601-604` reads "The design's own figures (ux D529), not the offer's: the UI holds and sends them".
  - `prefills()` (645-655) hard-codes `14` days of retention, `"7d"` for `full_every`, `"1d"` for `every`, `"02:00"` and `"7d"` for `test_every`.
  - `newDraft` (664-697) chooses `incremental` for data and `full` for an image. It also picks "the first object storage box" as the destination.
  - `AlertsTab.vue:67` falls back to `?? 32` for the rules limit.
- **Conflict:** `docs/rule_ui_holds_no_rule.atom.md` says "Every figure, label, default ... comes from the server". D529 is a recorded exception, but neither the atom nor `specification_ui_v05_durability_slices` mentions it. That is drift between the code and its declared intent.
- **Fix:** pick one of two.
  - (a) Put `default` on each `set_policy` parameter in the listing (the registry already sends `presets`, `min` and `max`), and let the UI use it.
  - (b) Add a named exception, "editor prefills", to the atom through documentalist.
  
  Option (a) fits the rule and v0.8's new kinds better. Drop the `?? 32` either way.
- **Effort:** S for (b); M for (a).

### M3. Duplicated helpers: time spans, labels and lookups
- **Splitting seconds into days, hours and minutes** is written three times with different message keys:
  - `format.ts:268` (`timeLeft`)
  - `format.ts:317` (`span`)
  - `durability.ts:274` (`duration`)
  
  Two more converters from durations to words sit at `durability.ts:244-271` (`settingSeconds`, `settingWords`, `everyWords`), plus `partRow.ts:137` (`YEAR`).
- **Two exported functions named `sizeWords`** do different things: `actions.ts:90` and `components/map/Box.vue:83`.
- **Data sizes:** `dataSize` (`durability.ts:286`, with thousands separators) and `capacityText` (`Box.vue:72`, GB/TB, without them). Several places also call `fill(messages.box.gigabytes, …)` directly: `actions.ts:106,110`, `Box.vue:73`.
- **Label lookups:**
  - `boxLabel` exists three times: `durability.ts:226`, `suppliers.ts:36`, `components/rail/RepairForm.vue:82`.
  - `siteLabel` exists three or more times: `durability.ts:238`, `suppliers.ts:35`, `ShopSection.vue:62`, `RepairForm.vue:79`, `LocationChip.vue:34`.
  - `siteOfBox` exists twice, with the same body: `hardware.ts:68` and `durability.ts:47`.
  - There are 24 linear lookups of the form `boxes.find((b) => b.id === …)` across `src`.
- **Progress percent** is rounded in four places: `Box.vue:182`, `PolicyRow.vue:83`, `durability.ts:1258`, `Progress.vue:48`.
- **Helpers exported from a component's `<script>`:** `BoxTab.vue:102` imports `capacityText` and `kindWord` from `map/Box.vue`.
- **Fix:**
  - One `span(seconds, style)` in `format.ts`, plus a `size(gb)` that every caller uses.
  - A `view/index.ts` built once per state read, holding `boxById`, `siteById`, `siteOfBox` and `labelOf` as Maps. All `*Label` helpers read from it. This also removes O(n) lookups inside loops over all boxes (see M5).
- **Effort:** M (1 day).

### M4. BoxTab.vue (1330 lines) and SiteTab.vue (810) collect one more part per version
- **Evidence:**
  - BoxTab has 22 distinct `data-part` sections (gauges, actions, size, share, rules, history, hardware, array-state, data, disk-in-use, encrypted-line, restore-progress, ...), 43 `computed`s and about 99 top-level functions. Its header comment (1-49) reads as a changelog: "v0.5: a database's and a NAS's DISK gauge ...".
  - Only Backups (`BackupsPart.vue`) and part rows (`PartRow.vue`) were split out.
  - BackupPolicyDialog.vue has 38 `computed`s over 1042 lines.
- **Fix:** split BoxTab into `BoxGauges`, `BoxActions` (with the resize flow), `BoxHardwarePart`, `BoxDataPart` and `BoxSizeShare`, each reading `useGameScreen()` as BackupsPart already does. Strip the version history from the header comments: git holds it.
- **Effort:** M (1–2 days). `box-tab.test.ts` (68 KB) uses `data-part` selectors, which should survive the split.

### M5. Every state read lays the whole map out again
- **Evidence:** `MapView.vue:243-256`. The `architecture` computed builds a new object from `state.value` each time, so every `GET /state` (see H3) reruns `layOut()`, plus the compact form's layout when it is shown.
  - The new `points` arrays then re-render every `MapLine`.
  - `siteOfBox` (an inventory scan) runs for each box inside it (line 246).
  - `layOut` (`layout.ts:1068`) is pure and tested, but it is 1407 lines of heuristics. There is `columnsOf2` (1123) beside `columnsOf` (274), and the column order uses a single barycentre pass (`sortColumns`, 452).
- **Fix:**
  - Memoise `architecture` on a structural key, for example a JSON string of ids, sites, lines and calls, so the layout only reruns when the architecture changes.
  - Before v0.8, decide in the layout's input how instance groups and regions nest (a region frame containing site frames). `Architecture` (`layout.ts:31`) only knows flat boxes and `site?`.
- **Effort:** S for the memo; the layout model for regions is an L design item.

### M6. Acknowledging an alert is written five times
- **Evidence:** `AlertStrip.vue:125-150`, `DialogAlerts.vue:70-88`, `rail/AlertsTab.vue:278-288`, `SpeedControl.vue:372` and `ResizeDialog.vue:150` all call `api.ackAlert`, each with its own handling of busy state and errors.
  - They already differ. AlertStrip treats a non-`ApiError` as `messages.briefing.unreachable` and drops the error once the row has gone. DialogAlerts passes the error straight to `fieldWords`.
- **Similar duplication:** the four modal dialogs each repeat showModal-on-mount, `@cancel` with `preventDefault`, and closing on a mode change (`RestoreDialog.vue:389-410`, `BackupPolicyDialog.vue:454-462`, `ResizeDialog.vue:182-205`, `DeleteDialog.vue:27`). Four popovers each place themselves by hand (`SpeedControl.vue:217`, `TopBar.vue:81`, `ControlTip.vue:34`, `TermTip.vue:137`).
- **Fix:** `useAck(model)` for acknowledgements, `useModalDialog()` for the dialogs and `usePopoverPlacement()` for the popovers, in a new `composables/` folder.
- **Effort:** S–M.

### M7. Type gaps where the schema does not describe what the client reads
- **Evidence:**
  - `stores/game.ts:934-945` (`frameFigure`) casts `frame as unknown as Record<string, unknown>` to read top-level frame keys such as `"bakeries.mrr"` and `"social"`. The server adds these outside the schema (`internal/stream/frames.go:62,222`), so `FrameMessage` in `types.gen.ts` does not have them.
  - `durability.ts:89` casts `f.phase as Restore["phase"]`. The frame's restore `phase` is a plain `string`, while the state's is an enum.
  - `stores/game.ts:880` reads `m.fields` through a structural cast.
  - `objectives.ts:87` reads objective params as `Record<string, unknown>`.
  - `api/stream.ts:57` and `api/client.ts:122` cast with `JSON.parse(...) as T` and check nothing at run time. That is acceptable with a same-origin server, but worth noting.
- **Fix:**
  - Describe the frame's business figures in the stream schema, for example as `figures: {[observable]: string|number}` or as `patternProperties`, and make `phase` an enum in both places.
  - Then the only `as unknown` cast in `src` disappears.
- **Effort:** S–M (Go schema plus `make generate`).

### M8. Absent values shown as zero outside the gauges
`rule_no_data_never_looks_like_zero` is kept carefully for metrics:
- `Gauge.vue:104` is guarded by `v-if="!noData"`.
- `chart/reduce.ts` draws gaps as bands.
- `condition.ts:409` uses `valueWords` for null.

But elsewhere an absent value turns into a figure:
- `rail/ShopSection.vue:144` shows `amount(o.price ?? "0.00", …)`, so a missing price reads as `$0.00`.
- `ShopSection.vue:145` and `RepairForm.vue:140,147` use `leadTime(o.lead_time ?? 0)`, which renders "under 1 min" for a part kind with no lead time (`types.gen.ts:2950`: "left out for a kind that takes none").
- `durability.ts:532` uses `max_policies ?? 0`.

**Fix:** leave the clause out, or show `messages.data.noData`, when the value is absent. **Effort:** S.

---

## LOW

- **L1. The game store also holds UI state:** `selectedBox` and `selectedSite` (`stores/game.ts:107-108`, 379-390). It also mixes connection and lease handling, read orchestration (cut-offs, buffers, sequence numbers), frame overlay and read-only helpers (`frameFigure`, `accountOf`, `openOffers`, `listingEntries`, 934-998). Split the selectors into `stores/selectors.ts` and the selection into the game screen context. S.
- **L2. `condition.ts:15` imports `columnsOf` from `components/map/layout`** just to order boxes for the Watch field, so the alert words depend on the map's layout code. Pass the box order in, or compute it once in the view index (M3). S.
- **L3. Notice wording is held twice, in Go and in TypeScript** (`notices.ts` 940 lines, about 60 kinds, `WORDED_KINDS` at 207). This was decided (D133/D177), and the golden streams check that every notice they emit is worded by the UI (`tests/notices.test.ts:126-137`). But a new kind needs a matching edit in four places: `notices.ts`, `messages.ts`, `notices.test.ts:139` and the reread sets of H3. `notices.ts` also has the highest complexity in the web code (`word`, 49, according to the baseline). Accept this, and add a test that fails when the server's kind registry has a kind missing from `KINDS`, by generating the list next to `catalog.md`. S.
- **L4. Hard-coded lists that tests must keep in step:** `tests/game-store.test.ts:347-378` and `tests/notices.test.ts:139` list the golden cases and kinds by hand. That is good as a checklist, but every new golden case needs a hand edit. Acceptable.
- **L5. Waits on real time in tests:**
  - Unit tests: `tests/box-tab.test.ts:458` (`setTimeout 50`), `tests/components.test.ts:501` (`setTimeout 10`), and `tests/game-store.test.ts:110-115`, whose `flush` runs 40 microtask turns and whose `settle` runs 10 macrotask turns. These magic counts break once the store adds one more `await` level.
  - E2E: `waitForTimeout(1500)` to prove "nothing more was sent" (`e2e/act.spec.ts:192`, `e2e/speed.spec.ts:200`), and real-time dot travel (`e2e/map.spec.ts:76`).
  - Move the two unit sleeps to `vi.useFakeTimers()`, as wave 6 did for its flake. Replace the magic counts with `vi.waitFor` on the condition being tested. S.
- **L6. The performance measure runs only on a small scenario:** `tests/measure/m2-stream.spec.ts` follows `ui-quiet`, about 6 boxes. Add a synthetic test scenario with 40–60 boxes over three sites, to put a number on H1 and M5 before v0.8. S.
- **L7. Focus moved through global DOM queries:** `rail/BackupsPart.vue:148` and `NoticesStrip.vue:207` call `document.querySelector('[role="tabpanel"] h2[data-part="panel-title"]')`, which ties them to the Rail's markup. Ask the game screen instead (`useGameScreen().focusPanelTitle()`). S.
- **L8. The quality baseline is out of date:** `quality-baseline.json` still records v0.3 (07a33be, 2026-12-10): `web_code` 15578, 517 tests, 15 functions over complexity 15, and unit coverage of `MapView.vue` at 0.43% and `Line.vue` at 2.43%. The ratchet has therefore not recorded anything about v0.4 or v0.5. Moving it is the owner's call (a logged decision, `docs/quality.md`). Raise it at the release gate.
- **L9. Behind-schedule threshold in the client:** `speed.ts:41-43` (`BEHIND_SHARE = 0.9`, `BEHIND_AFTER_MS = 2000`) decides when the achieved speed shows as "behind". It is presentation over server figures, but it is a threshold the client owns. Keep it if the UX spec names it; otherwise make it a token.

---

## By question

1. **Structure.**
   - Two stores. `game.ts` is large but cohesive about the stream; its read helpers and the selection should move out (L1). Most domain logic lives in top-level modules, which is good for tests: about 710 `it()` blocks, many over pure functions.
   - There is little prop drilling: 29 components read `useGameScreen()` (provide/inject). `MapBox` takes 20 props, which is acceptable for a pure SVG node.
   - The composables are scattered; create `composables/` (M6).
   - The biggest files are big because they accrete one section per version: BoxTab (M4), durability (H2), layout and MapView (H1, M5).
2. **Rule leaks.**
   - None in money: no `.reduce` over amounts, no `parseFloat` on prices; `ShareBar` only draws proportions.
   - The leaks are classifying observables (M1, with a real drift on `<box>.disk`), the editor's prefills (M2), deciding re-reads per kind (H3) and holding the hardware value enum in the client (M1).
3. **Duplication.** Money and instants are well centralised in `format.ts`. Durations, sizes, label lookups, acknowledgement, dialogs and popovers are duplicated (M3, M6).
4. **Type safety.**
   - Strong settings: `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`. No `any` in `src`, no non-null `!`, one `as unknown`.
   - Most of the 133 `as` casts are index narrowing in `layout.ts` (28) and `messages.ts` (60, literal typing).
   - The gaps are where the schema is loose (M7). No-data handling is very good for metrics, weaker for absent shop fields (M8).
5. **Tests.**
   - Good split: pure modules (layout, reduce, condition, notices, durability) under vitest; rendering, keyboard use and axe (49 `scan(page)` calls) under Playwright on Chromium and Firefox.
   - The golden streams are the strongest asset. They check that the store ends equal to the stream's last frame, also after a cut and re-read, over all 30 cases (`tests/game-store.test.ts:383-433`), and that the UI words every notice they emit.
   - E2E selectors are stable `data-part`/`data-region` hooks plus 441 role, label or text queries. CSS-class selectors are rare.
   - Timing risks are listed in L5.
6. **Accessibility and tokens.**
   - No hex, rgb or hsl colour anywhere in `src`. No arbitrary Tailwind values. Inline `:style` only for geometry (popover placement, gauge widths).
   - Native `<dialog>` with `showModal`, a roving tabindex on the map, `prefers-reduced-motion` respected (`MapView.vue:739-747`), 16 `aria-live` regions, and axe failing on serious or critical findings.
   - The few weak points are L7 and the hand-written Tab trap in `ResizeDialog.vue:194-205`, which a modal `<dialog>` already mostly provides.
7. **Scaling.** The main risks, in order: the map re-rendering every animation frame (H1), a full state read plus a new layout for many notices and every ledger line (H3, M5), and lookups that rescan the box list inside loops over all boxes (M3).
   - Notice lists are paged at 200 (`NoticesStrip.vue:95`), but `model.notices` grows without limit over a long game.
   - The layout input has no place for instance groups or regions (M5).

## What is genuinely good
- Every module and component opens with a comment giving its intent and its `@spec-link`s. The code is easy to trace to the spec.
- The token discipline is strict, enforced by how the CSS is built (Tailwind's theme is switched off) and not just by convention.
- The store gets a cut stream back right: reads with cut-offs, buffering while a read is in flight, re-reading journals with `since`. The golden streams prove it.
- No-data handling for gauges and history, including gaps drawn as gaps.
- The map layout is pure and deterministic, with its own unit tests (`layout.test.ts`, `layout-v05.test.ts`).
- Lean dependencies: one runtime dependency, and the bundle is about 212 kB gzipped against a 1 MiB ceiling.

## Suggested order
1. H1, the map's frame-rate fix (S–M).
2. The M1 stopgap for `<box>.disk` (S), with a wording test.
3. M8 (S).
4. H2, the durability split (M).
5. M4, the BoxTab split (M).
6. M3 and M6, the shared helpers and composables (M).
7. Before v0.8, decide H3 (revision counters on the server), M1-proper (observable metadata in the hello), M2 (defaults in the listing, or an amended atom) and the layout model for regions (M5). These are spec or owner decisions.
