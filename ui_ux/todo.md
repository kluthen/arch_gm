# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-09)

v0.2's design, prepared under the owner's delegation (no owner dialogue;
every call logged in [decisions.md](decisions.md) for the owner's end
review).

- **Style direction: chosen** (A, Control Room; D1).
- **Tier 1 [strategy.md](strategy.md): written**, scoped to v0.2.
- **Tier 2 [ui_common.css](ui_common.css), [motion.md](motion.md):
  written.** Contrast verified for the default palette and Projection
  mode.
- **Tier 3: written** (four delegated ux-writer runs from D4 to D27),
  then consolidated across units (D28 to D39: top bar fit, summary,
  map key, one source for formats and objective wording). Product gaps
  logged as Q8 to Q17 were answered by the spec (spec D104) and closed
  in D46 to D55; the design now reads them as settled. Drawing the
  specimens opened Q18 to Q22 (one for the spec, four design calls)
  and fixed what was clearly a defect in D65 and D66.
- **Validation by ux-critic: ALIGNED** (round 3, commit 1730e95; rounds
  1 and 2 returned DRIFT, fixed in D40 to D45). Its residual
  non-blocking notes were applied.
- **Re-validation of the Q8 to Q17 closure: ALIGNED** (round 7).
  Rounds 1 to 6 returned DRIFT, fixed in D56 to D63; round 7's
  non-blocking notes applied in D64, which round 8 found ALIGNED.
- **Component specimens: written**
  ([versions/v0.2/specimens/](versions/v0.2/specimens/index.html)),
  for the owner's review before integration: one page per group of
  components, every state each handoff specifies, with a review
  checklist matching review.md's X items. Review material only.
  Reviewed once by ux-critic against the handoffs; its findings were
  fixed in the specimens, and the design defects it surfaced in D67.
  D65 to D67 were validated by that pass (one stale state comment,
  fixed in D67), not by a separate ux-validate round.
- **Owner's review: approved** (D68). The owner reviewed the
  specimens and approved the judgement calls (D2 to D55; spec review.md
  X1 to X15): "for v0.2 it lays the groundwork quite well".
- **Q19 to Q22: settled** (D69 to D74, archived in
  [archive/2026-12-08-specimen-review/](archive/2026-12-08-specimen-review/README.md)):
  the map's line tag above the line and wider column gaps, the box's
  progress word, Projection's top bar fold and one-line alert rows
  (checked headless at 1280 × 720 and 1440 × 900, both display modes),
  the classes ui_common.css was missing, and the small ambiguities.
  The specimens show the fixes (every page loads without errors, and
  no top bar overflows, at 1280 and 1440 in both display modes).
- **Validation of D67 to D77: ux-critic, three rounds.** Round 1
  DRIFT (intents not updated, result Error header, acceptance
  breakpoints, held words in Projection; fixed in D75), round 2 DRIFT
  (View menu wording; fixed in D76), round 3 DRIFT with one low finding
  (Game not found's product mark), fixed in D77 after the cap of three
  rounds and not re-validated. D78 (the specimens' update: drawer body,
  hint in a load error, the result's Loading line) came after and had
  no round either; the next ux-validate covers D77 and D78.
- **G12, alignment with v0.1's names (spec D177) and no company (spec
  D178): written** (D79 to D81, 2026-12-09), Q18 closed by D81 (the UI
  words notices; `text` the fallback). Validation by ux-critic:
  round 1 DRIFT (two low findings: game_ended's unknown reason, the
  home-to-game diagram's create step; fixed), round 2 ALIGNED. G12
  clears.
- **Frozen: v0.2** (D82, gate G6, 2026-12-09) in
  [versions/v0.2/](versions/v0.2/README.md): the tier documents, a
  README of the decisions worth keeping, and the specimens, their
  notices redrawn with the Notice Wording. The root is identical to the
  frozen copy and stays so while v0.2 is built.
- **Wave 2 preflight corrections** (D83 to D85, 2026-12-09), at the
  root and in `versions/v0.2/`: `since` inclusive, `shutting_down`'s
  words and the codes the UI never meets, Page not found.
- **Wave 2 chunk owners' points** (D86 to D91, 2026-12-09), root and
  `versions/v0.2/`: the delete check reads the games listing, the last
  game's deletion message keeps the games section, "vCPU" keeps its
  case, Wrong address's title, a chart's own hatch pattern, and chunks
  9 and 10's settled silences confirmed.
- **Wave 3 design pass** (D92, D93, 2026-12-09), root and
  `versions/v0.2/`: home's games message when no action can clear it,
  and with Refresh failed. Delegated calls, for the owner's G11 review.
  Build follow-up for wave 3: with no game, a failed refresh must show
  the games section (`HomeView.vue` hides it today), and the games
  message's hidden row-error words clear when a refresh removes their
  row; an unreachable row error clears when the server answers again.
  Validation by ux-critic: rounds 1 to 3 DRIFT (low findings, fixed),
  round 4 ALIGNED.
- **Wave 3 chunk 11's points** (D94, D95, 2026-12-09), root and
  `versions/v0.2/`: the top bar grows at wide (60 px, 72 px in
  Projection) to hold the clock; a firing alert re-reads the state.
  Delegated calls, for the owner's G11 review. Build follow-up: apply
  the `--topbar-h` change (the app imports ui_common.css, so no code
  change for the token), and the clock's "+n" button takes
  `.btn .btn-quiet .clock-more` instead of `.btn-sm` (`Clock.vue`).
  Validation by ux-critic: round 1 DRIFT ("+n" made its clock line
  24 px tall; fixed with `.clock-more`), round 2 ALIGNED.
- **Wave 3 chunks 12 and 13's points** (D97, D98, 2026-12-09), root and
  `versions/v0.2/`: a map node's words sit beside its button (WCAG
  2.5.3), with the arrow, grid, map key values chunk 12 filled; a
  refusal whose control left the listing stays under the actions' head.
  Delegated calls, for the owner's G11 review. Build follow-up:
  `BoxTab.vue` gives the orphaned words `tabindex="-1"` and moves focus
  to them when the control holding focus leaves (today focus drops to
  the page), and back to the control if it returns while they hold
  focus. Validation by ux-critic: round 1 DRIFT (focus on the words
  dropped when the control returned; fixed with a focus rule), round 2
  ALIGNED.
- **Wave 3 gate: focus after a segment opens Customers** (D99,
  2026-12-09), root and `versions/v0.2/`: a click on a map segment
  moves focus to its `h3`; Enter or Space on the map keeps focus on the
  map. Delegated call, for the owner's G11 review. Build follow-up:
  `CustomersTab.vue`'s `open()` focuses the `h3` only when the map
  passes a click activation (today it always does, failing
  `map.spec.ts:77`). Validation by ux-critic: round 1 DRIFT ("A switch
  from the map leaves focus on the map" had no exception; a screen
  reader's activation was promised as a click), round 2 ALIGNED.
- **Wave 3 gate: a chart's head is its figcaption** (D100, 2026-12-09),
  root and `versions/v0.2/`: records the markup fix of commit 3ab1c58
  (`figure > figcaption.chart-head`, the caption a `span` naming the
  figure). Delegated call, for the owner's G11 review. No build
  follow-up; the v0.2 specimens keep the old markup (review material).
  Validation by ux-critic: ALIGNED.
- **Wave 4 design pass: a failed part's Try again** (D101, 2026-12-09),
  root and `versions/v0.2/`: it waits, with "Connecting…" or
  "Reconnecting…", only while a connection is on its way; in Game left
  and Ended it reads, with no hint. Delegated call, for the owner's G11
  review. Build follow-up: the store reads a part with no connection
  in Game left and Ended; the hint shows in the notices strip and
  (visibly) a chart; the opening state read's Try again stays enabled
  (it precedes any stream); the declared-intent atom
  `specification_game_screen_modes` follows (documentalist).
  Validation by ux-critic: rounds 1 to 4 DRIFT (Box tab actions in
  Connecting, first-load reasons, the opening state read, the flow
  diagram; fixed), round 5 ALIGNED.
- **Release gate design pass** (D102 to D104, 2026-12-09), root and
  `versions/v0.2/`: with no game (Game not found, the opening read's
  Error) the game screen drops the rail and the notices strip
  (`data-frame="bare"`); a briefing's single line break is a soft wrap;
  " · last known" keeps wrapping stat labels, accepted. Delegated
  calls, for G11. Build follow-up: the bare frame, and the briefing's
  soft wrap on the page, in the drawer and in home's opening.
- **Release gate token corrections** (D105, 2026-12-09), root and
  `versions/v0.2/`: `.data-table th.num` right-aligned; `.layout-stage`
  gets one `minmax(0, 1fr)` column. Delegated call, for G11. Build
  follow-up: drop the `text-right` utility in `ResultView.vue` and
  `grid-cols-[minmax(0,1fr)]` in `GameView.vue`; home's Game time head
  takes `th.num` (`HomeView.vue`). Validation by ux-critic: round 1
  DRIFT (other number heads unnamed; fixed).
- **Frozen as built: v0.2** (D106 to D108, 2026-12-09, release gate):
  `versions/v0.2/` describes v0.2 as it ships. Every correction since
  the G6 freeze (D83 to D108) is applied there and listed in its
  README's Corrections Since the Freeze; the `(proposed)` marks the
  build settled are dropped (D106); the glossary's *firing* and the
  alert rules' empty text name the held speed's three releases (D107);
  the UI takes the lexicon's gaps (spec D198): "More actions locked",
  "parameters", *gap* (D108).
  The specimens are left as reviewed; the frozen README says they
  predate the corrections. Root and frozen copy identical (only
  relative link depths differ). Delegated calls, for G11. Build
  follow-up (a coding-executor applies it at the release gate):
  `web/src/messages.ts` takes D108's strings. **The root is ready for the next version's design
  work**: clear nothing (there are no change marks), and mark the next
  version's changes from its first edit.

## Next Unit of Work

1. When v0.2 is released: archive its working record
   (`archive/v0.2/`, skill milestone-archive).
2. The next version's design work, at the root, marked against
   `versions/v0.2/` (change blocks, `[v0.3 new]`-style tags). A design
   fix v0.2 itself still needs goes to the root and, as a recorded
   correction, to `versions/v0.2/`.
3. Before v0.6 / v0.7: the strategy's Growth Ahead section.

## Tier 3 Progress

| Unit | State |
|---|---|
| screens/game, flows/control-speed, flows/leave-and-watch, flows/connection | written, validated |
| screens/box-details, screens/costs, screens/customers-and-cash, flows/act-on-a-box | written, validated |
| screens/alert-rules, screens/glossary, flows/alerts | written, validated |
| screens/home, screens/briefing, screens/result, flows/home-to-game, flows/game-end | written, validated |
