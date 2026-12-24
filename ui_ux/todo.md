# UI/UX work: where it stands

Read this first. Then [open-questions.md](open-questions.md).

## Status (2026-12-24)

- **v0.6, observability and alerting: approved by the owner with its
  specimens** (2026-12-23; spec D689 to spec D691, ux D571; designed in ux
  D547 to ux D570). Marked `v0.6` at the root. Being built. The player
  sessions do not hold up the build (spec D699): held whenever people are
  available, their notes change the waves not yet built.
  - **Written:** the strategy, the tokens and classes (ui_common.css 4.46
    to 4.54), motion; the window
    ([screens/observability](screens/observability/handoff.md)), its
    [Monitoring section](screens/monitoring/handoff.md), the alert rules,
    the [backup overview](screens/backup-overview/handoff.md); the flows
    [Watch and pin](flows/watch-and-pin/handoff.md) and
    [Get monitoring](flows/get-monitoring/handoff.md); and their effects on
    the game screen, the Box tab, lanes, costs, the glossary, the speed
    control and the other flows. It follows `specs/versions/v0.6/design.md`
    and the master spec, both approved.
  - **Specimens:** [specimens/index-v06.html](specimens/index-v06.html),
    rendered in Chromium at 1440×900 and 1280×720 and in Projection mode;
    what rendering changed is ux D568. Not checked: keyboard, a screen
    reader, live behaviour, Firefox.
  - **Validation:** seven `ux-critic` passes, 2026-12-23, the last on the
    approved set: DRIFT, its findings applied the same day (D572). An
    eighth, 2026-12-24, on those fixes and the names of D573: DRIFT, five
    findings, applied the same day (D574), checked by the format lint, not
    by a ninth pass.
  - **Ruled 2026-12-24:** the names other programs read (spec D694,
    D573); about two whole graphs at 1440×900 kept, judged on the built
    window at the build's second stop (spec D695): if it annoys, shorten
    the graphs (`--obs-chart-h`).
    Monitoring is never refused for too little cash (spec D696, D575).
  - **Rendered again 2026-12-24,** after D572 to D575: every `-v06` page
    and framed screen in Chromium, 1440×900 and 1280×720, both display
    modes. Two pages were wider than the window in Projection mode, and one
    time disagreed with its alerts: fixed.
  - **Found by that render, not applied:** the top bar folds below wide in
    every game (D560, [screens/game](screens/game/handoff.md#top-bar)),
    but ui_common.css 4.18 still unfolds it from 1440 px outside
    Projection mode, so the specimens do too. The game of today loads that
    file: change it during v0.6's build, before chunk 20.
  - **Waiting:** the figures' short names, units and groups,
    with chunk 7 (Q90); spec O103 (who listens with a screen reader).
  - **For documentalist:** the STABLE atom
    `specification_whole_game_ui_step` names the "Alerts tab", which moves
    into the window.
  - **For the lexicon, when v0.6 is built** (docs/ is not this tree's):
    entries for "logged error" and "logged warning"; "stopped" as the
    display word of "no data"; the **(later)** marks of observability,
    warning alert, critical alert, outside check and pinned graph
    removed, which the glossary's Lexicon test needs.
- **v0.5.2, the engine reorganized: released** (2026-12-22, branch
  `v0.5.2-release`), with no design round. Two handoffs changed, for
  ISS-016 and ISS-017 (spec D652, spec D656): a disk failure halts a
  rebuild and says so
  ([flows/repair-hardware](flows/repair-hardware/handoff.md#rebuilding),
  [screens/game](screens/game/handoff.md#notice-wording)). The
  `v0.5.2` marks were cleared when v0.6's design started. No `versions/v0.5.2/`: the release tag holds
  the root as shipped. No correction in `versions/v0.5/` either: v0.5
  shipped the earlier behaviour. Nothing to archive: no question,
  decision or todo item of this tree belonged to v0.5.2. v0.5.1
  changed nothing here.
- **v0.5.2, still open:**
  - spec D656's reading, not confirmed by the owner: when two
    replacements are copied onto at once, either one's failure halts
    the rebuild. The handoffs say "the replacement disk" and follow
    the ruling if it changes.
  - ISS-018 ([issues/](../issues/README.md)): a disk swapped while a
    rebuild runs counts as rebuilt. Its fix may change
    [flows/repair-hardware](flows/repair-hardware/handoff.md#rebuilding).
- **v0.5, "more boxes" and durability: released and frozen** at its
  milestone archive (2026-12-15, branch `v0.5-archive`, after the
  release gate merged as 51d5012) in
  [versions/v0.5/](versions/v0.5/README.md), with the specimens the
  owner approved (D492) moved into
  [versions/v0.5/specimens/](versions/v0.5/specimens/index.html). Its
  working record (the status entries of its design rounds, D216 to
  D535, and Q83) is in [archive/v0.5/](archive/v0.5/README.md); its
  other questions, Q68 to Q82, were archived as they closed. The root's
  v0.5 marks were cleared when v0.6's design started (D547).
- **v0.5, open at the freeze** (the design does not settle them yet;
  each change becomes a correction at the root and in
  `versions/v0.5/`, since v0.5 shipped without it):
  - **H1's three focus points:** Q84 (the policy editor's prefilled
    Name selected on focus), Q85 (which focus trap "focus stays in the
    dialog" means), Q86 ("Back up now" leaves focus where the player
    moved it), each with a recommended answer in
    [open-questions.md](open-questions.md), for the owner's end review.
  - **The wave 6 rounds through `ux-critic`** (2026-12-23): DRIFT, five
    findings on D518 to D535, applied by D559. Left for the build:
    `restore_failed` for `ransomware` has no words in v0.5's UI
    (`web/src/notices.ts`); some map names in
    `versions/v0.5/specimens/backups-v05.html` predate D532.
  - **ISS-007, the shop sells no removable disk or NAS enclosure**
    ([issues/](../issues/README.md), ISS-007): a design gap in
    [screens/site](screens/site/handoff.md#shop), whose shop groups
    models by kind and has no group for either, though v0.5's off-site
    copies by courier need them. Not designed now: the Shop needs a
    group (or a rule for any kind the listing offers) for both. Waits
    for v0.7.2 (spec roadmap).
  - **The v0.5 global review's UI findings**
    ([specs/versions/v0.5/global-review.md](../specs/versions/v0.5/global-review.md),
    section 2, "The web UI"), noted, not designed now. Those that
    touch the design: an observable whose name the UI cannot sort
    (`<box>.disk`) filed under "Other" with its raw name (item 4: the
    alert rules' Watch list needs observable metadata, or a rule);
    the policy editor's prefills held in the client (item 5: the
    listing supplies them, or the design admits the exception; see
    screens/backup-policy, Prefills); an absent price shown as $0.00
    and an absent lead time as "under 1 min" (item 7: the edge-case
    policy's "no data never looks like zero" applied to the shop);
    which notices stale which screens (item 2: a spec call before
    v0.8; screens/game, Stream to Screen). Items 1, 3 and 6 are code
    only.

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
  Q47 to Q67, were archived as they closed.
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
  - **v0.5's end review:** D215 to D535's delegated and build calls
    (the owner's rulings D474 to D477 and D492 among them, already
    made), the calls the wave log lists for it (among them D520, a
    paused restore shows no end, and D529, an off-preset saved value
    shown as one more option;
    [specs/versions/v0.5/wave-log.md](../specs/versions/v0.5/wave-log.md)),
    and H1's three focus points, Q84 to Q86
    ([specs/versions/v0.5/release-notes.md](../specs/versions/v0.5/release-notes.md),
    "H1" and "Not done"); approving the specimens (D492) did not cover
    them.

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
- v0.5: more boxes and durability; every unit written, the more-boxes
  set accepted and the specimens approved by the owner, the build's
  calls settled round by round, the freeze with its specimens. Record
  in [archive/v0.5/todo.md](archive/v0.5/todo.md).

## Small Follow-ups

The two met drawing v0.4's specimens (gate G11 of v0.4's build plan)
are settled (2026-12-11): a menu, popover or tip draws over the alert
strip while open, as the build already does (D212); the map
specimen's scaled frame stays a known flaw of review material (D213).
None is left.

## Next Unit of Work

- **v0.6, next:** during the build, fold the top bar in ui_common.css
  4.18 before chunk 20 (Status) and answer the gaps its chunks report.
  Whenever a player session is held
  ([specs/versions/v0.6/player-sessions.md](../specs/versions/v0.6/player-sessions.md)),
  apply what it teaches to the waves not yet built, then `ux-critic` on
  what moved. At the release, freeze the version in `versions/v0.6/` with
  its `-v06` specimens.

0. v0.5, open at the freeze (Status above): as the owner rules, Q84 to Q86, ISS-007's
   shop groups and the global review's UI items, each applied at the
   root and as a recorded correction in `versions/v0.5/` if v0.5 ships
   it.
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
6. When v0.5's end review closes: apply any call the owner changes, at
   the root and as a recorded correction in `versions/v0.5/` (its
   specimens included) if v0.5 ships it, then archive D215 to D535.
7. Done (D547): v0.5's and v0.5.2's marks cleared at the root.
