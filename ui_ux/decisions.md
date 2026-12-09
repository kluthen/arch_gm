# Decisions

Append-only. Each entry: the ruling, why when it isn't obvious, the
question it closes, and where the design now states it. IDs come from
`doc-ids next ux D`; look an entry up by its ID, never read the log
whole. Cross-tree references are qualified (`spec D94`, `ux Q1`).

Archived ranges, whose IDs keep their meaning and are never reused:
D1 to D82 (v0.2's design, approved by the owner on 2026-12-08, aligned
with v0.1 and frozen) in
[archive/v0.2/decisions-D1-D82.md](archive/v0.2/decisions-D1-D82.md),
indexed with where each now lives in
[archive/v0.2/README.md](archive/v0.2/README.md).

D83 to D108 stay here: v0.2's corrections while it was built, design
calls taken under the owner's delegation while the owner was
unavailable. They wait for the owner's end review (G11,
[specs/versions/v0.2/review.md](../specs/versions/v0.2/review.md));
archive them once that review closes.

- **D83 (2026-12-09): a journal's `since` is inclusive** (wave 2
  preflight; spec D177, master spec §8). The server reads the entries at
  or after `since`; the design said exclusive (D51), so Apply would have
  held tick `since` twice. Each read now covers from tick `since` itself;
  the cut-offs were already right for an inclusive read. A correction to
  match v0.2, made at the root and in `versions/v0.2/`. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting).

- **D84 (2026-12-09): `shutting_down` gets words; three codes never
  reach the UI** (wave 2 preflight). A request during the server's
  shutdown is refused `shutting_down`: its own sentence next to the
  control, and on a connection attempt it counts as failed, like a
  server error; a failed state read under Game left shows Game left
  over the last state held. `view_forbidden`, `author_only` and `playtest_limit`
  answer requests the UI never sends or a playtest server, which does
  not serve the UI: the unknown-code words. A correction to match v0.2,
  root and `versions/v0.2/`. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#refusals-in-words).

- **D85 (2026-12-09): Page not found for a path no route matches**
  (wave 2 preflight). The server answers any non-asset path with the
  UI's page, so `/foo` needs a state: a page built as Wrong address is,
  with "Back to games", reading nothing. A correction to match v0.2,
  root and `versions/v0.2/`. Now in:
  [flows/home-to-game/handoff.md](flows/home-to-game/handoff.md#opening-the-ui).

- **D86 (2026-12-09): the Still deletable check reads the games
  listing** (wave 2, chunk 10). The game's state has status
  `running|ended` only, so it cannot tell a waiting game from one being
  played; the listing's entry (`stopped|running|ended`) can, and a game
  missing from it is Game gone. The design named the state read; chunk
  10 built the listing read, which this accepts. A correction to match
  v0.2, root and `versions/v0.2/`. Now in:
  [screens/home/handoff.md](screens/home/handoff.md#delete-dialog).

- **D87 (2026-12-09): the last game gone keeps the games section for
  its message** (wave 2, chunk 10). Deleting the last game, or finding
  it gone, would remove the section and its live region with the
  message; the section stays, heading and message only, until the
  message clears. A correction to match v0.2, root and
  `versions/v0.2/`. Now in:
  [screens/home/handoff.md](screens/home/handoff.md#layout-tree).

- **D88 (2026-12-09): a term's first letter is raised only when the
  second is not a capital** (wave 2, chunk 7). The plain rule turned
  "vCPU" into "VCPU". A correction to match v0.2, root and
  `versions/v0.2/`. Now in:
  [screens/glossary/handoff.md](screens/glossary/handoff.md#the-glossary-file).

- **D89 (2026-12-09): Wrong address's document title is "Wrong address
  · arch_gm"** (wave 2, chunk 7), as Page not found's. Root and
  `versions/v0.2/`. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#refusals-in-words).

- **D90 (2026-12-09): each chart may own its hatch pattern** (wave 2,
  chunk 9). Several charts on a page would repeat a single `#hatch` id;
  a chart defines its pattern under a unique id and sets its gap's fill
  inline. `.chart-gap` keeps `url(#hatch)` as the default the specimens
  use; its comment now says so. Root and `versions/v0.2/`. Now in:
  [ui_common.css](ui_common.css) (6. Charts).

- **D91 (2026-12-09): chunk 9's and 10's settled silences confirmed**
  (wave 2). A chart with no valued minute summarises "min no data, max
  no data, last no data."; a failed follow-up read keeps the series,
  only a failed full read shows Error. Home and the briefing retry an
  unreachable server on the connection flow's schedule, each attempt
  the page's listing read; home's 5-second refresh pauses meanwhile.
  Root and `versions/v0.2/`. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart),
  [screens/home/handoff.md](screens/home/handoff.md#states),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#states).

- **D92 (2026-12-09): a kept games message stays while nothing clears
  it** (wave 3 design pass; wave 2 follow-up). Delegated call (owner
  unavailable), for the owner's end review (G11). With no game, nothing
  may clear a deletion or game-gone message (Retry now does not count),
  so it stays until home is left. Rejected: a dismiss control (the section's
  only control, for a true line) and a time-out (a slow reader loses
  it). Root and `versions/v0.2/`. Now in:
  [screens/home/handoff.md](screens/home/handoff.md#games) (Nothing
  left to act on).

- **D93 (2026-12-09): a kept message and Refresh failed share one
  line** (wave 3 design pass; wave 2 follow-up). Delegated call (owner
  unavailable), for G11. Kept message first, then Refresh failed's
  sentence; each clears by its own rule. With no game, a failed refresh
  shows the section, heading and sentence only; a row error's hidden
  words clear with their row; an unreachable row error goes on
  reconnection (follow-up fixes to chunk 10). Atomic re-reading
  accepted. Root and `versions/v0.2/`. Now in:
  [screens/home/handoff.md](screens/home/handoff.md#games),
  [screens/home/handoff.md](screens/home/handoff.md#layout-tree).

- **D94 (2026-12-09): the top bar grows at wide to hold the clock**
  (wave 3 design pass; chunk 11 finding). Delegated call (owner
  unavailable), for G11. The clock overflowed at wide: `--topbar-h` is
  60 px there (72 px in Projection). The "+n" becomes `.clock-more`,
  text-high with a `--hit-min` hit area, so its line stays text-high.
  Rejected: main line at `--text-lg` at wide (undoes D28's larger
  clock); tighter leading (still over in Projection). Root and
  `versions/v0.2/`. Now in: [ui_common.css](ui_common.css) (1.12, 1.13, 4.18),
  [screens/game/handoff.md](screens/game/handoff.md#top-bar),
  [screens/game/handoff.md](screens/game/handoff.md#responsive-behavior).

- **D95 (2026-12-09): a firing alert re-reads the state** (wave 3
  design pass; chunk 11 finding). Delegated call (owner unavailable),
  for G11. Records what v0.2 ships: an alert firing at x1 sends no
  `speed` message, so the state supplies the holding rules. Root and
  `versions/v0.2/`. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#stream-to-screen).

- **D97 (2026-12-09): a map node's words sit beside its button, not
  in it** (wave 3; chunk 12 finding). Delegated call (owner
  unavailable), for G11. Records what v0.2 ships: with the words inside
  `g.map-box-hit`, axe failed WCAG 2.5.3 (Label in Name), the visible
  "SERVER App server vm-1 …" not being the name. The button holds the
  shapes; the words are an `aria-hidden`, `pointer-events="none"`
  sibling (a box's in a `g[data-box]`). Also records the specimen's
  values chunk 12 filled: arrow, grid dot spacing, map key padding and
  toggle gap. Root and `versions/v0.2/`. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map).

- **D98 (2026-12-09): a refusal whose control left stays under the
  actions' head** (wave 3; chunk 13 finding). Delegated call (owner
  unavailable), for G11. The re-read listing can drop the refused
  action, taking the control the words sat under. They show as a
  `.field-error` under the head (`data-refusal`), as chunk 13 built;
  focus, if it was on the control that left, moves to them, so it is
  never dropped to the page. Rejected: the Actions head (says nothing).
  Root and `versions/v0.2/`. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content),
  [flows/act-on-a-box/handoff.md](flows/act-on-a-box/handoff.md#refusals).

- **D99 (2026-12-09): a segment opened from the map takes focus on a
  click, not on the map's keys** (wave 3 gate; chunks 12 and 14
  disagreed). Delegated call (owner unavailable), for G11. A `click`
  event moves focus to the segment's `h3`; Enter or Space through the
  map's keys leaves it on the map, so a keyboard player keeps moving
  across the map. Rejected: the `h3` in every case (pulls the keyboard
  player off the map). Cost, for G11: tabbing into the panel after
  Enter starts at its top, not at the segment. Root and
  `versions/v0.2/`. Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#opening-at-a-segment),
  [screens/game/handoff.md](screens/game/handoff.md#focus-and-keyboard).

- **D100 (2026-12-09): a chart's head is its figure's figcaption**
  (wave 3 gate; invalid markup, commit 3ab1c58). Delegated call (owner
  unavailable), for G11. Records what v0.2 ships: a `figcaption` inside
  `div.chart-head` is invalid (it must be a child of its `figure`), so
  `.chart-head` is the `figcaption`, the caption a `span` beside the
  range switch, and the figure is labelled by that `span`, its name the
  caption alone. Look unchanged. Root and `versions/v0.2/`. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart).

- **D101 (2026-12-09): a failed part's Try again waits only for a
  connection on its way** (wave 4; wave 3 disabled it whenever not
  live). Delegated call (owner unavailable), for G11. Connecting: disabled,
  "Connecting…"; Reconnecting, Server unreachable: disabled,
  "Reconnecting…"; Game left, Ended: enabled, reads once, no hint (no
  connection comes, so a disabled one would strand the part; the
  banner says why). One rule for every part, charts included. Rejected:
  disabled with no hint where a banner shows (dead control to a screen
  reader). Root and `versions/v0.2/`. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#a-failed-parts-try-again).

- **D102 (2026-12-09): with no game, no rail and no notices strip**
  (release gate; the build drew "⊘ no data" stats and skeleton
  objectives and notices under Game not found). Delegated call (owner
  unavailable), for G11. Game not found and the opening read's Error
  render the stage alone (`data-frame="bare"`), the message its `h1`,
  with a document title. "No data" and a skeleton both claim a game.
  Rejected: an empty rail frame (a game's
  shape, an empty landmark). Root and `versions/v0.2/`. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#without-a-game),
  [ui_common.css](ui_common.css) (3. Layout).

- **D103 (2026-12-09): a briefing's single line break is a soft wrap**
  (release gate; lines orphaned in the drawer). Delegated call (owner
  unavailable), for G11. Scenario briefings are hard-wrapped near 70
  columns in YAML, so a kept break orphans words in any narrower
  column. A single break becomes a space; blank lines still separate
  paragraphs; home's opening keeps one break per paragraph break.
  Supersedes D74's kept line breaks. Root and `versions/v0.2/`. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#briefing-text),
  [screens/home/handoff.md](screens/home/handoff.md#scenarios).

- **D104 (2026-12-09): " · last known" stays on each stat's label**
  (release gate; it wraps the compact rail's labels). Delegated call
  (owner unavailable), for G11. Kept: each figure, read alone, must say
  it may be old, and the state lasts only until the connection returns.
  Cost: uneven stat rows while stale. Rejected: one note for the whole
  summary (a stat read alone loses it). Root and `versions/v0.2/`. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#states),
  [screens/game/intent.md](screens/game/intent.md#modes-and-honesty).

- **D105 (2026-12-09): a number column's head sits right; the stage
  has one shrinkable column** (release gate; the code patched both with
  utilities). Delegated call (owner unavailable), for G11. `.data-table
  th.num` is right-aligned like `td.num`, so a head sits over its
  figures: result, costs, alert log, home's Game time (home's head
  was plain; it moves too). `.layout-stage` gets
  `grid-template-columns: minmax(0, 1fr)`, as `.layout-game` and
  `.layout-game-body` have: its implicit `auto` column grew to the map
  drawing and pushed the map under the rail. Agrees with D102's bare
  stage, which sets rows only. Root and `versions/v0.2/`. Now in:
  [ui_common.css](ui_common.css) (3. Layout, 4.10), the result, costs,
  alert-rules and home handoffs.

- **D106 (2026-12-09): the `(proposed)` marks the build settled are
  dropped** (release gate). Delegated call (owner unavailable), for G11.
  Every one was built as written (checked in `web/src`): the result
  replacing the history entry and opening for an ended game this tab
  held; "Return to the game"; the notices strip's stored choice and
  200-row pages; the duplicated tab accepted; the 3 s leave wait; the
  5 s stalled stream; the resize and other-action hints; the spells
  overflow line; the briefing's Back and its preloaded scenario. Root
  and `versions/v0.2/`. Now in: the game-end, home-to-game,
  leave-and-watch and connection handoffs; the game, home, briefing,
  box-details and glossary screens (the glossary's marking test).

- **D107 (2026-12-09): a firing alert's held speed names its three
  releases** (release gate; the glossary file was fixed in 1553797).
  Delegated call (owner unavailable), for G11. Acknowledge, delete its
  rule, or it resolves, as the lexicon's *held* says; "until you
  acknowledge it" alone taught a wrong rule. The glossary's *firing* and
  the alert rules' empty text. Root and `versions/v0.2/`. Now in:
  [screens/glossary/handoff.md](screens/glossary/handoff.md#glossary-entries),
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#rule-list).

- **D108 (2026-12-09): the UI follows the lexicon's gaps** (spec D198,
  release gate). "More options locked" becomes "More actions locked";
  "this action's options" becomes "this action's parameters"; a
  "no-data spell" is a *gap* ("And 3 earlier gaps.", "And 1 earlier
  gap."). The alert rules' empty text takes the wave driver's wording,
  superseding D107's for that string: "…the speed drops to x1 and is
  held there until you acknowledge the alert, delete its rule, or it
  resolves." Adopted: it names *held* and says which "it" is
  acknowledged. Root and `versions/v0.2/`. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart),
  [screens/box-details/intent.md](screens/box-details/intent.md),
  [screens/glossary/handoff.md](screens/glossary/handoff.md#where-terms-are-marked),
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#rule-list).
