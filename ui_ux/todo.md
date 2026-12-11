# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-11)

- **v0.2: released and frozen as built** in
  [versions/v0.2/](versions/v0.2/README.md); its working record in
  [archive/v0.2/](archive/v0.2/README.md).
- **v0.3: frozen at its release gate** (2026-12-10, branch `v0.3-rg`)
  in [versions/v0.3/](versions/v0.3/README.md), checked against the
  build: the clock's "+n" name (D142) and the rule form's "Now: 10
  customers" (D143) match `Clock.vue` and `RuleForm.vue`; the H1
  keyboard pass's two notes (an offer confirmation's Accept or Decline
  before "Keep deciding"; an empty chart's message in the plot's place,
  not a tab stop) are the design's. Its working record (Q26 to Q45, the
  status record and Tier 3 progress) is in
  [archive/v0.3/](archive/v0.3/README.md).
- **v0.4, "Sites and hardware": frozen at its release gate**
  (2026-12-11, branch `v0.4-rg`) in
  [versions/v0.4/](versions/v0.4/README.md), with the specimens the
  owner approved (D185) moved into
  [versions/v0.4/specimens/](versions/v0.4/specimens/index.html); spot
  checked against the build ("Rebuild array", the objectives' names, a
  part's Watch option). Its working record (the status entry and unit
  table) is in [archive/v0.4/](archive/v0.4/README.md); its questions,
  Q47 to Q67, were archived as they closed. The root keeps v0.4's
  marks until design work on the next version starts.
- **Waiting on the owner, under the delegation:**
  - **G11**, v0.2's end review: D83 to D108
    ([specs/versions/v0.2/review.md](../specs/versions/v0.2/review.md),
    calls X16 to X18).
  - **G6**, v0.3's end review: D110 to D143's delegated calls
    ([specs/versions/v0.3/review.md](../specs/versions/v0.3/review.md)),
    among them the "not yet known" state of a signal no frame has
    carried (D137; [strategy.md](strategy.md#edge-case-mapping)).
  - **G7**, the review of v0.3's specimens in
    [specimens/](specimens/index.html).
  - **G8**, v0.4's end review: D144 to D211, the delegated calls, the
    build's calls and the release gate's two focus corrections
    (D210, D211)
    ([specs/versions/v0.4/review.md](../specs/versions/v0.4/review.md));
    approving the specimens (D185) did not cover them.

## Complete

- v0.2, the UI's first version: style choice, the three tiers, the
  specimens, the owner's approval, the build's corrections and the
  freeze as built. Record in [archive/v0.2/todo.md](archive/v0.2/todo.md).
- v0.3: offers, several segments, accounts, signals, cash timing; every
  Tier 3 unit written and validated (ALIGNED), the specimens drawn,
  the build's corrections, the freeze. Record in
  [archive/v0.3/todo.md](archive/v0.3/todo.md).
- v0.4: sites and hardware; every unit written and validated
  (ALIGNED), the specimens drawn and approved, the build's calls
  settled, the freeze with its specimens. Record in
  [archive/v0.4/todo.md](archive/v0.4/todo.md).

## Small Follow-ups

Met drawing v0.4's specimens, not yet settled (gate G11 of v0.4's
build plan; neither is v0.4's design):

- The View menu and the run-until popover draw under a firing alert's
  strip (`--z-topbar` below `--z-alert-strip`), hiding their items: a
  v0.2 layering to revisit with "overlays never cover the alert strip".
  A change becomes a correction to the design and the build.

- The map specimen's whole-screen frame draws boxes at the origin when
  scaled in Chromium (review page only). The page is now frozen in
  `versions/v0.4/specimens/`: a fix there is a recorded correction, or
  is left as a known flaw of review material.

## Next Unit of Work

1. When G11 closes: apply any call the owner changes (at the root, and
   to `versions/v0.2/` only as a recorded correction if v0.2 ships it),
   then archive D83 to D108 (skill milestone-archive).
2. When G6 closes: apply any call the owner changes, at the root and
   as a recorded correction in `versions/v0.3/` if v0.3 ships it, then
   archive D110 to D143.
3. When G7 closes: a change the owner asks for becomes a correction to
   the design and the build; then move `specimens/` into
   `versions/v0.3/specimens/`, as v0.2's were, recorded in
   `versions/v0.3/README.md`.
4. When v0.4's end review (G8) closes: apply any call the owner
   changes, at the root and as a recorded correction in
   `versions/v0.4/` (its specimens included) if v0.4 ships it, then
   archive D144 to D211. A ruling on the release gate's keyboard pass
   or hand checks that changes the design is handled the same way.
5. The two small follow-ups above.
6. When design work on the next version starts: clear v0.4's marks at
   the root in one pass, then mark the new version's against
   `versions/v0.4/`. Before v0.6 / v0.8: the strategy's Growth Ahead
   section.
