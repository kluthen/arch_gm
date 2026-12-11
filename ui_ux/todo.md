# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-10)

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
- **v0.4, "Sites and hardware": designed** (branch `v0.4-prep`, from
  the master spec, approved by the owner on 2026-12-10, section 16),
  with the owner's supplier interface (spec §12.2) and the player
  character (specs/player-character.md). v0.3's marks cleared at the
  root; v0.4's marked against `versions/v0.3/`. Delegated calls D144
  onward. Spec questions Q47 to Q62 answered by master spec §12.3
  (spec D310 to spec D312) and folded in (D179 to D182); Q63 to Q65 by
  spec D313 (D183); Q66 by spec D349 (D186: the rent covers the
  landlord's line). Gate G12, the "Reach at least" words (spec D316),
  cleared by D187.
  **Specimens approved by the owner** (2026-12-10, D185), no change
  asked; they move to `versions/v0.4/specimens/` at v0.4's freeze.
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
  - **v0.4's delegated calls**, D144 to D183: the owner's end review
    is still to come; approving the specimens (D185) did not cover
    them.

## Complete

- v0.2, the UI's first version: style choice, the three tiers, the
  specimens, the owner's approval, the build's corrections and the
  freeze as built. Record in [archive/v0.2/todo.md](archive/v0.2/todo.md).
- v0.3: offers, several segments, accounts, signals, cash timing; every
  Tier 3 unit written and validated (ALIGNED), the specimens drawn,
  the build's corrections, the freeze. Record in
  [archive/v0.3/todo.md](archive/v0.3/todo.md).

## v0.4 Units

| Unit | Documents | State |
|---|---|---|
| Strategy | strategy.md | written |
| Design system | ui_common.css, motion.md | written |
| Game screen: map, tabs, notices, Suppliers button | screens/game | written |
| Site tab (new) | screens/site | written |
| Suppliers drawer (new) | screens/suppliers | written |
| Box tab: hardware | screens/box-details | written |
| Repair hardware flow (new); act on a box | flows/repair-hardware, flows/act-on-a-box | written |
| Business screens; objective words | costs, customers-and-cash, result, briefing, alert-rules, glossary, offers | written |
| Spec §12.3 fold-in | all of the above | written; specimens in line |
| Specimens | specimens/*-v04.html, index | drawn (six pages), touched up after the corrections |
| ux-critic validation | all of the above | three passes before §12.3; after the fold-in, DRIFT twice (fixed), then ALIGNED |
| Owner's review | specimens, delegated calls | specimens approved (D185), no change asked; delegated calls D144 to D183 waiting |
| Build gaps, wave 5 (chunk 17a) | screens/game, customers-and-cash | settled D188 to D192, the built words kept |
| Build calls, wave 5 (chunks 17b to 22a) | screens/site, box-details, game, suppliers, briefing | settled D194 to D203: confirmed, but for "Rebuild array" (D198) and the Box tab's "Open site" focus (D201), corrected for the wave gate or chunk 22b |
| Build gaps, wave 5 (chunk 22b) | screens/briefing, alert-rules | settled D205 (a push's objective words), D206 (a part's Watch option); Q67 (a push has no label) answered by spec D393 |
| Gate G15 (chunk 25) | screens/briefing, briefing intent, suppliers, flows/repair-hardware | settled D207 (a push named by its segment; D205 revised, Q67 closed), D208 (an account by `account_label`), D209 (the ticket form's read as it opens); waiting on the owner's end review with the other delegated calls |

Small follow-ups met drawing the specimens, not yet settled:

- The View menu and the run-until popover draw under a firing alert's
  strip (`--z-topbar` below `--z-alert-strip`), hiding their items: a
  v0.2 layering to revisit with "overlays never cover the alert strip".

- The map specimen's whole-screen frame draws boxes at the origin when
  scaled in Chromium (review page only).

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
4. v0.4: the owner's end review of the delegated calls D144 to D183,
   and of the build's calls D188 to D203 (D198 first: the server's
   action labels leak ids, "Rebuild_array App server", sent to
   spec-writer)
   (the specimens are approved, D185); apply any call the owner
   changes, in the design and the specimens. Then the two small
   follow-ups above. At
   v0.4's freeze, the `-v04` pages and the index's v0.4 part move to
   `versions/v0.4/specimens/` (D185).
5. Before v0.6 / v0.8: the strategy's Growth Ahead section.
