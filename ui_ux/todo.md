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
- **v0.4, "Sites and hardware": design in progress** (branch
  `v0.4-prep`, from the master spec draft, section 16). v0.3's marks
  cleared at the root; v0.4's marked against `versions/v0.3/`.
  Delegated calls D144 to D163; spec questions Q47 to Q51 for
  spec-writer.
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
| Design system | ui_common.css, motion.md | in progress |
| Game screen: map, tabs, notices | screens/game | in progress |
| Site tab (new) | screens/site | in progress |
| Box tab: hardware | screens/box-details | in progress |
| Repair hardware flow (new); act on a box | flows/repair-hardware, flows/act-on-a-box | in progress |
| Business screens | costs, customers-and-cash, result, briefing, alert-rules, glossary | in progress |
| Specimens | specimens/*-v04.html | to do |
| ux-critic validation | all of the above | to do |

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
4. v0.4: finish the units above, then ux-critic, then the owner's
   review of the specimens and the delegated calls. When spec-writer
   answers Q47 to Q51, turn the "(proposed)" fields into facts.
5. Before v0.6 / v0.7: the strategy's Growth Ahead section.
