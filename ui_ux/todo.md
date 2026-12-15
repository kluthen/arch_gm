# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-14)

- **v0.5, "more boxes" (its first part): designed at the root,
  marked against v0.4** (ux D216–D230), **accepted by the owner**
  (D474); Q68–Q72 ruled and applied (D474–D477): data by label and
  id, the resize offer's disk marks, the month-to-date estimate.
- **v0.5, durability (its second part): designed at the root**
  (ux D478–D489): the Box tab's Backups section on every box kind,
  the policy editor (screens/backup-policy), the restore dialog
  (screens/restore), flows/protect-and-restore, restoring and
  encrypted on the map, the notices, the ledger's kinds. Q78–Q82
  answered (spec D482–D487) and applied (D491); no question open.
  Specimens `-v05` in [specimens/](specimens/index.html) for the
  owner's review.
- **v0.5 wave 4, chunks 18 and 19's design points: settled** (ux
  D498–D501): the glossary's "disk", the back line's two ends and its
  routing round stacked boxes, object storage's gauges. The fit
  choosing compact for the eight-box fixture at 1440×900 is the rule
  working, not a defect. No question raised.
- **v0.5 wave 5, chunk 21's calls: settled** (ux D502–D507): the
  ledger's kinds, disk rules in the count and the gauge's alert, the
  "disk usage" mark moved to the disk chart's caption (a code fix to
  make), the range line before the first frame, cloud or NAS by the
  inventory, the Data part on both. No question raised.
- **v0.5 wave 6, chunk 23's design point: settled** (ux D518, D519,
  D520): what each durability notice and frame re-reads (screens/game,
  Stream to Screen: Durability re-read), and the durability notices'
  fields and severities, re-aligned to spec D539 by D520 (gate G9
  done; Q83 closed). Not yet through `ux-critic`.
- **v0.5 wave 6, chunk 22's calls: settled** (ux D521–D528): throttle
  empty by default, the strip's money, one lock checkbox, the first
  destination, the twice re-read after Save and Delete, the order
  buttons' names, durations in the Duration form, the shared alert
  slot. Two code fixes to make (the lock's list words, the throttle
  hint). Not yet through `ux-critic`.
- **v0.5 wave 6, gate G10: done** (ux D529, 2026-12-15): the editor
  and the policy rows aligned to spec D542–D543 (the policy offer's
  choices, bounds and presets; prefills sent explicitly; a saved value
  off the presets kept as an option; "Shipping stopped" without its
  time; one broken sentence on every policy of the data or image;
  Limit reached from the offer), for chunk 24. Not yet through
  `ux-critic`.
- **v0.5 wave 6, chunk 23's unbuilt pieces and calls: settled** (ux
  D531–D535, 2026-12-15): placement ratified; compact names without
  a glyph; the copy from the state's restore (spec D545); every
  unbuilt piece required (room kept, encrypted line and map row, the
  actions words, focus after "Show all" and Back up now, ten glossary
  entries), as code fixes for the driver before the wave gate. No
  question raised. Not yet through `ux-critic`.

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
  - **G8**, v0.4's end review: D144 to D213, the delegated calls, the
    build's calls, the release gate's two focus corrections
    (D210, D211) and G11's two follow-ups (D212, D213)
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

The two met drawing v0.4's specimens (gate G11 of v0.4's build plan)
are settled (2026-12-11): a menu, popover or tip draws over the alert
strip while open, as the build already does (D212); the map
specimen's scaled frame stays a known flaw of review material (D213).
None is left.

## Next Unit of Work

0. v0.5: specimens approved (D492); at v0.5's freeze, move the `-v05`
   pages to `versions/v0.5/specimens/`. The
   spec's `rule_map_laid_out_from_architecture`
   atom needs the reading of screens/game, Map: Columns (documentalist,
   at the build).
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
   archive D144 to D213. A ruling on the release gate's keyboard pass
   or hand checks that changes the design is handled the same way.
5. Done for v0.5 (ux D216): v0.4's marks cleared. Before v0.6 / v0.8 /
   v0.9: the strategy's Growth Ahead section.
