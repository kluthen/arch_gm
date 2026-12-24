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

D110 to D143 stay here too: v0.3's design, frozen in
[versions/v0.3/](versions/v0.3/README.md). Nearly all are delegated
calls waiting for the owner's end review of v0.3 (G6,
[specs/versions/v0.3/review.md](../specs/versions/v0.3/review.md));
archive them once that review closes. The questions they closed are
archived in [archive/v0.3/](archive/v0.3/README.md).

D547 onwards is v0.6's design, approved by the owner with its specimens
(D571), the calls marked delegated or proposed included.

D144 to D213 stay here as well: v0.4's design, the build's calls and
the release gate's corrections,
frozen in [versions/v0.4/](versions/v0.4/README.md). Nearly all are
delegated calls waiting for the owner's end review of v0.4 (G8,
[specs/versions/v0.4/review.md](../specs/versions/v0.4/review.md));
archive them once that review closes. The questions they closed are
archived in
[archive/2026-12-10-v0.4-spec-answers/](archive/2026-12-10-v0.4-spec-answers/README.md).

D215 on: after v0.4's freeze, the next version's (no D214 was issued).

D215 to D535 stay here too: v0.5's design (more boxes and
durability), the build's calls and the owner's rulings among them,
frozen in [versions/v0.5/](versions/v0.5/README.md). Most are
delegated calls waiting for the owner's end review of v0.5
([specs/versions/v0.5/release-notes.md](../specs/versions/v0.5/release-notes.md),
"Not done"; the calls listed in
[specs/versions/v0.5/wave-log.md](../specs/versions/v0.5/wave-log.md));
archive them once that review closes. The questions they closed are
archived in
[archive/2026-12-14-v0.5-more-boxes-review/](archive/2026-12-14-v0.5-more-boxes-review/README.md),
[archive/2026-12-14-v0.5-durability-answers/](archive/2026-12-14-v0.5-durability-answers/README.md)
and [archive/v0.5/](archive/v0.5/README.md). Entries after D535 come
after v0.5's freeze (D546 was reserved by v0.5's archive pass and not
issued).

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

## v0.3's design (2026-12-09, under the owner's delegation)

Every entry below is a **delegated call (owner unavailable), for the
owner's end review**: the recommended option taken in the owner's stead,
its question closed by delegation in
[open-questions.md](archive/v0.3/open-questions-Q26-Q45.md). Sources: master spec v0.3 §14
([specs/versions/v0.3/master-spec.md](../specs/versions/v0.3/master-spec.md)),
and the wave driver's relay of spec-writer's amendment (an account's
outlook is a player-view field; a lost renewal counts as `unhappy`;
refunds are self-serve only).

- **D110 (2026-12-09): offers live in a fifth rail tab, "Offers"**
  (closes ux Q26). Box · Costs · Customers · Offers · Alerts; an open
  offer puts "◇ n" on the tab. Rejected: an offer strip under the alert
  strip (competes with the alert's one loud treatment, costs map height
  at 720p); a modal on arrival (the game keeps running; one modal only);
  offers inside Customers (buried). Now in:
  [screens/offers/handoff.md](screens/offers/handoff.md),
  [screens/game/handoff.md](screens/game/handoff.md#rail).

- **D111 (2026-12-09): an offer's arrival claims no more than the drop**
  (closes ux Q27). Reason line "Dropped to x1: an offer arrived.", the
  `offer_received` notice with "Read the offer", the tab badge; the tab
  never switches by itself and nothing pulses. Rejected: switching to
  Offers (overrides the player's choice of tab); the attention pulse
  (the player's alerts' own). Now in:
  [flows/offers/handoff.md](flows/offers/handoff.md),
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md#reason-lines).

- **D112 (2026-12-09): accepting and declining both confirm inline**
  (closes ux Q28). The answer buttons give way to a neutral inline
  confirm ("Accept this offer? Its effects apply at once." / "Decline
  this offer? It closes for good.") with "Keep deciding". Both answers
  are irreversible and accepting may book money and add objectives.
  Rejected: no confirmation; a modal dialog. Now in:
  [screens/offers/handoff.md](screens/offers/handoff.md).

- **D113 (2026-12-09): the deadline as an instant and a neutral time
  left** (closes ux Q29). "Answer by Thu 2027-02-04 09:00 UTC" over
  "2 d 23 h 14 min left", following the game clock, no colour as it
  runs out. Rejected: amber near the deadline (a threshold the game
  would decide, against the neutral-gauge rule). Now in:
  [screens/offers/handoff.md](screens/offers/handoff.md).

- **D114 (2026-12-09): a game entered with an open offer opens on
  Offers** (closes ux Q30). The initial tab is Offers when an offer is
  open, before v0.2's Alerts/Customers rule; the drop line is not
  replayed. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#tab-switching).

- **D115 (2026-12-09): several segments fan in to the server** (closes
  ux Q31). Segments stack in the first column in the player view's
  order; with two or more, their lines join one trunk and carry one
  "not monitored" tag; one segment keeps v0.2's straight line. The node
  shows its kind (SELF-SERVE, CONTRACT), customers or accounts, local
  time; tickets and MRR stay in the rail. Rejected: straight converging
  lines (steep, tags collide). Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map).

- **D116 (2026-12-09): an activated segment appears without motion**
  (closes ux Q32). The map is laid out again in one step; the
  `segment_activated` notice says it. Rejected: the attention pulse.
  Now in: [motion.md](motion.md#never-animated),
  [screens/game/handoff.md](screens/game/handoff.md#map).

- **D117 (2026-12-09): accounts as a list, soonest renewal first**
  (closes ux Q33). Per contract segment, each account with its outlook
  chip (the player view's field), users, value, term and renewal,
  invoicing; five shown, then "Show all n accounts". Rejected: a table
  (five columns do not fit the rail). Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md).

- **D118 (2026-12-09): signals in the Customers tab and the rule form**
  (closes ux Q34). Tickets per segment and social mentions company-wide,
  each a figure with its chart, shown when `hello` lists the observable;
  the rule form gains a "Signals" group. Rejected: signals on the map
  (the map is the architecture). Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md),
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#composing-the-condition).

- **D119 (2026-12-09): cash timing sits beside cash** (closes ux Q35).
  "Next 30 days" and "Receivables" follow the Cash panel in the
  Customers tab; estimates carry "≈ estimate"; the ledger's new kinds
  are in Costs. Rejected: a sixth "Cash" tab (the bar would not fit at
  compact); Costs (what the service costs, not when cash moves). Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md),
  [screens/costs/handoff.md](screens/costs/handoff.md).

- **D120 (2026-12-09): objectives name their instant or period; no
  progress** (closes ux Q36). The new kinds worded; `during` as "from …
  to …"; the rail's list scrolls past about four rows; an offer's
  objective is appended. The spec gives no progress figure, so none is
  shown. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording),
  [screens/game/handoff.md](screens/game/handoff.md#rail).

- **D121 (2026-12-09): the result's table grows by rows and scrolls
  sideways** (closes ux Q37). Rows for won from pushes, won through
  offers, accounts renewed, lost and pending ("–" where a segment's kind
  has none); past the column's width the table scrolls with its row
  labels kept. Now in:
  [screens/result/handoff.md](screens/result/handoff.md).

- **D122 (2026-12-09): the briefing lists the segments** (closes ux
  Q38). A "Customers" list of the active segments: label, kind, UTC
  offset. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md).

- **D123 (2026-12-09): unlocked actions and sizes appear in place,
  unmarked** (closes ux Q39). The listing is re-read on an accepted
  offer; the Box tab shows only entries targeting a box. Rejected: a
  "new" mark (the offer's effect words already said it). Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md).

- **D124 (2026-12-09): specimens for the owner's later review; the
  build does not wait** (closes ux Q40). v0.3's new components are drawn
  in [specimens/](specimens/index.html); in this run the build plan
  proceeds without the owner's specimen review, which follows. Now in:
  [README.md](README.md).

- **D125 (2026-12-09): the next 30 days shows ten movements, then "Show
  all"** (write-up of ux D119). Anniversary billing lists a movement
  for most days of the month per segment; the list is cut at
  `--upcoming-initial` as the accounts are. Delegated call (owner
  unavailable), for the owner's end review. Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content).

- **D126 (2026-12-09): the briefing and objectives read the fields spec
  D225 settled** (closes ux Q41). The page names segments and accounts
  from the scenarios listing's `segments` and `accounts`; every
  objective is worded from its explicit `on`, `during` or `judged`,
  with no default applied by the UI. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#the-customers-part).

- **D127 (2026-12-09): self-serve, outlook, estimate and acquisition
  are glossary terms** (closes ux Q42; the lexicon gained them, spec
  D225). A chip or a table cell carries no mark, so "outlook" is marked
  in a new hint under a contract segment's accounts, "estimate" in the
  next 30 days' hint, "self-serve" on the result's column head.
  Delegated call (owner unavailable), for the owner's end review. Now
  in: [screens/glossary/handoff.md](screens/glossary/handoff.md#per-screen-and-region).

- **D128 (2026-12-09): the handoffs read spec D225 and D226's field
  names, and drop what those fields settle** (G4 of the v0.3 build
  plan). The billing notice shows its non-zero parts ("nothing due"
  when all are zero); a next-30-days movement reads its kind in the
  ledger's words, then its label; an annual plan's price reads "a year
  per customer"; push notices drop prospects and duration (not sent);
  a segment's MRR is a watchable money observable. Delegated call,
  for the owner's end review. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording),
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content).

- **D129 (2026-12-09): the result shows won by acquisition, an
  account in term, and a lost account's cause** (spec D226: the result
  gives `won_acquisition`, outcome `in_term` and `cause`). With the
  row, the three "won" rows under "Won" account for its total without
  the UI subtracting. Delegated call, for the owner's end review. Now
  in: [screens/result/handoff.md](screens/result/handoff.md#customers).

- **D130 (2026-12-10): a lost account keeps the label last read, else
  shows its id** (stopgap pending ux Q44). In play the state drops a
  lost account; the receivables panel and the objective words use the
  label the screen last read, else the id in `.data`; the result reads
  its own `accounts`. Delegated call (owner unavailable), for the
  owner's end review. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording),
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content).

- **D131 (2026-12-10): a lost account's label comes from the state's
  accounts; D130's stopgap is retired** (closes ux Q44; spec D233).
  Lost accounts stay in the state, so receivables and objectives name
  them from `segments[].accounts` by id; an id no source holds still
  shows in `.data`. The result and the briefing page are otherwise
  unchanged. Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording).

- **D132 (2026-12-10): lost accounts are listed apart on the Customers
  tab,** after the active ones under "Lost", newest first, with date and
  cause; each list has its own "Show all", so the active one agrees with
  the segment's figure. Rejected: dimmed in place (mixes what can still
  be saved with what is gone); behind a toggle (hides a loss the game
  counts). Delegated call (owner unavailable), for the owner's end
  review. Now in:
  [screens/customers-and-cash/intent.md](screens/customers-and-cash/intent.md#accounts-as-a-list),
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content),
  [ui_common.css](ui_common.css) 4.20.

- **D133 (2026-12-10): the billing notice reads spec D234's parts:**
  `charges` (shown "hosting") replaces `hosting`, and `invoice_payments`
  comes only in a scenario with day-level cash, an absent part reading
  as zero; the non-zero rule and "nothing due" stay. Amends D128. The
  yearly start spread (spec D234) changes no screen. Delegated call
  (owner unavailable), for the owner's end review. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording).

- **D134 (2026-12-10): an effect's amounts read as the server writes
  them** ("36000.00 a year"; spec D247), never reformatted to the
  screen's money format; the examples and the specimens quote the
  engine's sentences. Rejected: finding and reformatting amounts in the
  sentence (the UI would parse server English it does not own).
  Delegated call (owner unavailable), for the owner's end review. Now
  in: [screens/offers/handoff.md](screens/offers/handoff.md#open-offers),
  [screens/offers/intent.md](screens/offers/intent.md#what-was-left-out).

- **D135 (2026-12-10): the Watch field leaves out a segment not yet
  active** (spec D246: `hello` names its observables from the start),
  recognised as `<id>.customers|tickets|mrr` with `<id>` neither a box
  nor a state segment; offered once the state lists it. Rejected:
  offering it under "Other" (a raw id, and it announces the offer).
  Delegated call (owner unavailable), for the owner's end review. Now
  in: [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#composing-the-condition),
  [screens/alert-rules/intent.md](screens/alert-rules/intent.md#setting-a-rule-without-knowing-the-syntax).

- **D136 (2026-12-10): spec D249's JSON shapes and spec D246's always-present
  lists need no design change;** two wordings made explicit: an
  upcoming row's `date` (a 00:00 UTC instant) shows as its UTC date,
  and a segment's MRR uses the state's until a frame carries its key.
  The offers, next 30 days and receivables empty states already key on
  an empty list. Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content).

- **D137 (2026-12-10): a signal no frame has carried yet reads "not
  yet known"** (`.panel-figure[data-unknown="true"]`, ink-2, small), on
  the Customers tab and the alert form's now line; never 0, never a
  skeleton (a stopped game sends no frame). MRR and customers fall back
  to the state, so the map has no such state. From the wave 5 preflight.
  Delegated call (owner unavailable), for the owner's end review. Now
  in: [strategy.md](strategy.md#edge-case-mapping),
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#states),
  [ui_common.css](ui_common.css) 4.5.

- **D138 (2026-12-10): a re-read called for while one of the same part
  is in flight coalesces:** no restart, one more read once it lands,
  at most one in flight and one waiting per part, abandoned on a
  stream drop. Rejected: restarting (at x10,000 `customers_won` comes
  every game minute, so a read would never land). From the wave 5
  preflight. Delegated call (owner unavailable), for the owner's end
  review. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting).

- **D139 (2026-12-10): the frame's `segments` carries counts only;**
  a contract segment's accounts come from the state (game handoff's
  Frame item corrected; the map's count falls back to the state). The
  added objective's effect sentence follows spec D252 (closes ux Q45).
  Now in: [screens/game/handoff.md](screens/game/handoff.md#stream-to-screen),
  [screens/offers/handoff.md](screens/offers/handoff.md#open-offers).

- **D140 (2026-12-10): recorded correction to `versions/v0.2/`: its
  glossary handoff matches the glossary v0.2 shipped** (spec D198's
  release gate): run until and recurring expense as shipped, and the
  18 terms shipped without a row (behind, billing, bound, CPU, …, local
  time) added with their forms. The root takes the same rows. Now in:
  [versions/v0.2/screens/glossary/handoff.md](versions/v0.2/screens/glossary/handoff.md#glossary-entries).

- **D141 (2026-12-10): billing, billing date, recurring expense,
  subscription and subscription revenue reworded for v0.3's daily
  batch, billing dates (a sign-up pays at the next batch) and
  payroll,** in the lexicon and the glossary; local time takes
  v0.3's wording. Rejected: keeping v0.2's "paid on the 1st" (false for
  payroll, `last_working_day`). Delegated call (owner unavailable), for
  the owner's end review. Now in:
  [screens/glossary/handoff.md](screens/glossary/handoff.md#glossary-entries),
  [docs/lexicon.md](../docs/lexicon.md).

- **D142 (2026-12-10): the clock's "+n" is named its visible text
  first, then the hidden local times** ("+1, other segments' local
  times: Accounting firms 00:20 (UTC+10:00)", several joined by ", "),
  confirming chunk 18's fix for axe `label-content-name-mismatch` (WCAG
  2.5.3); its tip is for sight only, with no accessible description, so
  the list is not read twice (a code follow-up).
  Delegated call (owner unavailable), for the owner's end review. Now
  in: [screens/game/handoff.md](screens/game/handoff.md#top-bar).

- **D143 (2026-12-10): the alert form's now line always carries the
  unit,** "Now: 10 customers", as the handoff has said since v0.2; the
  UI's "Now: 10" (chunk 20) is a code defect, a follow-up applies it.
  Reason: "4 tickets" beside "10" would read as two kinds of figure.
  Delegated call (owner unavailable), for the owner's end review. Now
  in: [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#alert-form).

D144 onward: v0.4's design, "Sites and hardware"
([specs/versions/v0.4/master-spec.md](../specs/versions/v0.4/master-spec.md),
section 16), drafted 2026-12-10 while the master spec awaits the
owner's approval. Every call here is delegated (the owner asked for
autonomous work), for the owner's end review with v0.4's specimens.

- **D144 (2026-12-10): v0.4's specimens sit beside v0.3's** in
  `specimens/`, pages suffixed `-v04`, the index listing v0.4 first:
  v0.3's still wait for the owner's review (G7). Each set moves to its
  `versions/` folder once reviewed. Delegated call. Now in:
  [specimens/index.html](specimens/index.html).

- **D145 (2026-12-10): sites are frames on the map;** each site box
  sits inside its site's frame, cloud boxes in a "Cloud" frame, and a
  game without sites draws no frame (v0.3's map). The site's network
  gear and UPS are chips in the frame's head, never nodes (spec D271).
  A site with no box is a head-only frame under the last column.
  Delegated call. Now in: [screens/game/handoff.md](screens/game/handoff.md#map).

- **D146 (2026-12-10): the first rail tab shows the map's selection,
  "Box" or "Site";** one thing selected at a time, the tab's label
  following its kind. Rejected: a sixth "Site" tab (five tabs and two
  badges already fill the compact rail); a site's parts repeated in
  every box's tab (a site may have no box). Delegated call. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#tab-switching),
  [screens/site/handoff.md](screens/site/handoff.md).

- **D147 (2026-12-10): where the player is, always on the map:** a
  location chip at the map's top left ("You: elsewhere", "You: at The
  office", "You: travelling to The office · arrives 11:22") and a "You
  are here" mark on that site's frame. Go on site is one press in the
  Site tab, its time and cost under the button, as restart (no
  confirmation; the ledger records it). Delegated call. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map),
  [screens/site/handoff.md](screens/site/handoff.md).

- **D148 (2026-12-10): three part statuses, never two:** "● WORKING",
  "◆ FAILED", "? NOT KNOWN" (a dashed neutral chip, `.chip-unknown`);
  not known never reads as working (spec §12.1). The map stays quiet:
  only known failed, degraded, lost, rebuilding, on battery and power
  off show there. A box with no data looks the same whatever the cause.
  Delegated call. Now in: [ui_common.css](ui_common.css),
  [screens/site/handoff.md](screens/site/handoff.md#part-row).

- **D149 (2026-12-10): the asset inventory lives in the Site tab,**
  grouped by where each part is installed (the site, then each box);
  a site box's Box tab shows the same part rows for that box. Install
  date, expected retirement and any disclosed data sit behind each
  part's "More info" disclosure, closed by default (owner's ruling,
  spec D264). Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#part-row).

- **D150 (2026-12-10): a repair needing hands opens an inline repair
  form** on the part row: the replacement, the doers as a radio group
  in the listing's order with its default checked, each with the
  server's delay and cost, one sentence restating the choice, and one
  confirm button. Rejected: a modal (the game runs; the alert strip
  and the map stay in view); a second confirmation. Delegated call.
  Now in: [screens/site/handoff.md](screens/site/handoff.md#repair-form).

- **D151 (2026-12-10): rebuild and open a repair ticket are one
  press,** a hint under the button, as restart: neither books money
  and both are the incident response. Delegated call. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md),
  [screens/site/handoff.md](screens/site/handoff.md#part-row).

- **D152 (2026-12-10): repair tickets and support tickets never
  meet.** Repair tickets live only in the Site tab, as "Repair ticket"
  rows naming supplier, part and expected time; the customers' signal
  reads "Support tickets" on screen in every game; neither is ever a
  bare "ticket". Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md),
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md).

- **D153 (2026-12-10): the shop is the Site tab's "Buy parts" part:**
  shown models by kind with price, lead time and their kind's figures,
  each orderable with a count (1 to 10, "2 × $110.00 each": the UI
  multiplies nothing); a "More: n not available now" disclosure lists
  the `more` models with their reason and no order control; hidden
  models are never hinted. The `more` items stand apart, so O24
  answered otherwise removes them alone. Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#shop).

- **D154 (2026-12-10): an array's state and rebuild show where the box
  shows,** in the Box tab's Hardware part and, when not ok, on the map
  box (its progress row: "Rebuilding · ends 18:20"), only when known.
  Delegated call. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md),
  [screens/game/handoff.md](screens/game/handoff.md#map).

- **D155 (2026-12-10): power in the site's head:** "Power on" as
  quiet text, "△ ON BATTERY" (warn), "◆ POWER OFF" (crit), "? NOT
  KNOWN"; a UPS is a part row with its runtime. The battery's end
  shows only if the server gives it (ux Q48). Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md),
  [screens/game/handoff.md](screens/game/handoff.md#map).

- **D156 (2026-12-10): the hardware sensor's observables form a
  "Hardware" group in the rule form,** each named by its part, box or
  site, with its values' words beside the threshold ("0 working, 1
  failed"). Delegated call. Now in:
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md).

- **D157 (2026-12-10): the v0.4 notices' wording and severities:**
  `rebuild_failed` critical, `action_failed` warning, the rest info;
  each names its site or box and carries "Open site" or "Open box";
  "could not reach" never says why. Delegated call. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording).

- **D158 (2026-12-10): money:** the five ledger kinds' labels, service
  fees in the next 30 days, a site box's cost row "Owned, no hosting
  charge", the result's totals for hardware, travel and interventions.
  Delegated call. Now in:
  [screens/costs/handoff.md](screens/costs/handoff.md),
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md),
  [screens/result/handoff.md](screens/result/handoff.md).

- **D159 (2026-12-10): the briefing's Sites part and the glossary's
  v0.4 terms,** every term the lexicon's "Sites and hardware" section
  holds that a screen shows. Delegated call. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md),
  [screens/glossary/handoff.md](screens/glossary/handoff.md).

- **D160 (2026-12-10): a new flow, "Repair hardware":** go on site,
  order, swap with a doer, rebuild, open a repair ticket, install, and
  their notices. Act on a box keeps restart and resize, and gains the
  site box's limits (no resize; a remote restart may fail "could not
  reach"). Delegated call. Now in:
  [flows/repair-hardware/intent.md](flows/repair-hardware/intent.md).

- **D161 (2026-12-10): shared premises as the spec's lean scope:** the
  landlord's switch and line show a "LANDLORD'S" chip and only the
  repair-ticket action the listing gives; no carrier-grade NAT or
  static IP anywhere, so O26 answered otherwise adds a part without
  reworking one. Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md).

- **D162 (2026-12-10): installing a part (O25) uses the repair form,**
  from "Install a part" in the Box tab's Hardware part (a power supply
  into a free bay) and the Site tab (a switch, a UPS, a line; a line
  with its monthly fee and no doer). The items stand apart, so O25
  answered "no" removes them alone. Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#repair-form).

- **D163 (2026-12-10): v0.4 opens with v0.3's marks cleared** at the
  root in one pass, and marks its own changes "v0.4 new" / "v0.4
  changed" against [versions/v0.3/](versions/v0.3/README.md).
  Now in: [README.md](README.md).

- **D164 (2026-12-10): on a site box, the Hardware part comes before the
  actions, and restart may need a scroll** at the smallest window
  (`bp-min` × `bp-short`), where v0.3 kept it in view: at an incident
  on owned hardware the array and the failed part are the first
  reading, and a restart cannot fix a dead part. The box's site line
  reads "Site: …", since "on site" is the player's location.
  Delegated call. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content).

- **D165 (2026-12-10): the v0.4 design system:** the cloud frame is
  dotted (a site's is solid, a segment's dashed); "Power on" is quiet
  ink-2 text on the map and the "● POWER ON" chip in the Site tab's
  Power part; hardware disclosures and forms open at once, unanimated;
  the doer option's focus ring wraps the whole option. Delegated call.
  Now in: [ui_common.css](ui_common.css), [motion.md](motion.md).

- **D166 (2026-12-10): "Power on" is quiet text in the Site tab too**
  ("● Power on", ink-2), as on the map, replacing D165's chip there;
  only on battery, power off and not known are chips. A rebuild starts
  from the Box tab only; the Site tab's array summary links to it.
  Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#power).

- **D167 (2026-12-10): the owner confirmed O24, O25 and O26 as
  recommended** (spec's register): the shop's three marks, installing
  a part during play, shared premises lean. The designs D153, D161 and
  D162 stand as written; their items stay apart, as any design's do.
  Now in: [screens/site/intent.md](screens/site/intent.md).

- **D168 (2026-12-10): a "Suppliers" drawer is where the player sends
  and follows repair tickets** (the owner's new requirement): one card
  per supplier the game has (the landlord, an ISP, a hardware vendor
  under a support contract), its open repair tickets with their status
  and expected time, its resolved ones (fixed, no fault found), and
  "New repair ticket" with a short form and one confirm. Shaped to
  grow: a supplier is a kind, a ticket a thread of dated events, so a
  cloud provider's support case is one more kind later. A non-modal
  drawer, as the briefing and glossary, opened from the top bar, the
  Site tab and the ticket notices. Rejected: a sixth rail tab (no
  room); keeping tickets only in the Site tab (a cloud provider has no
  site). Delegated call. Now in:
  [screens/suppliers/handoff.md](screens/suppliers/handoff.md).

- **D169 (2026-12-10): "Open repair ticket" on a part row opens the
  Suppliers drawer's form on that part,** replacing D151's one press
  for tickets: sending a ticket happens in one place, where it is then
  followed. Rebuild stays one press. Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#part-row).

- **D170 (2026-12-10): one wait wording** for every hardware wait (a
  trip, a rebuild, a reinstall, an order, a repair ticket, a battery):
  on the map the verb and clock time ("ends 18:20"), in the rail the
  instant then the time left in minutes, without seconds ("ends
  18:20:00 UTC · 7 h 38 min left"); the site frame's markup as one
  tree in the handoff and the token source (ux-critic's findings).
  Delegated call. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#formats).

- **D171 (2026-12-10): the Suppliers drawer reads the spec's supplier
  interface** (spec §12.2): the form's optional "What is wrong" when
  the listing offers `about`; four statuses, "○ OPEN", "● FIXED",
  "● NO FAULT FOUND" (neutral: nothing was broken), "△ KNOWN INCIDENT"
  (counts as open), any other as sent; notices and Site rows link "Open
  in Suppliers", never a bare "ticket"; focus goes to the heading, the
  ticket or the form's part, by opener. Delegated call. Now in:
  [screens/suppliers/handoff.md](screens/suppliers/handoff.md).

- **D172 (2026-12-10): objectives worded as the player character's:**
  "Keep at least 8 customers …" ("of your 10" when the source gives
  the start), "Keep Hartley Group (Accounting firms) at its renewal"
  (the player character's rule OW, its audit's A1 and A2). Delegated
  call. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording).

- **D173 (2026-12-10): the Site and Box tabs as drawn** (fixes from the
  specimens): "More info" keeps its words when open, a ▸/▾ glyph
  marking it (label-in-name, WCAG 2.5.3; the CSS alt-text form needs
  Firefox 128 or later); a row's refusal under its actions, a form's
  under its buttons; the order count checked by the server only; a
  free power supply bay is its own row after the power supplies; the
  new classes `.part-row-title`, `.panel-head-state`, `.group-head`,
  `.block-head`, `.wait-left`. Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#part-row),
  [ui_common.css](ui_common.css).

- **D174 (2026-12-10): the Site tab lists its site's open repair
  tickets only,** each with "Open in Suppliers"; the drawer keeps the
  whole record. A neutral "●" now also means a repair ticket closed
  with no fault found; labels and hints on the info tint use ink-2;
  thread items carry `data-event` and `data-future`, a former
  supplier's card `data-gone`. Delegated call. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#repair-tickets),
  [ui_common.css](ui_common.css).

- **D175 (2026-12-10): the map as the specimens found it:** side-by-side
  frames stand a column gap apart, a line's tag on its stretch outside
  every frame; an array row never cuts its end, wrapping it to a
  second line every site box keeps room for, so the layout still never
  moves with a state; "unreachable" is marked on the words "Could not
  reach" in its notice, never beside a box's "no data". Delegated
  call. Now in: [screens/game/handoff.md](screens/game/handoff.md#map).

- **D176 (2026-12-10): closes ux Q49 against spec §12.2** (the listing's
  `open_ticket` names the supplier and the expected-by instant), and
  records that D168, D169 and D174 supersede D151's one press for a
  repair ticket and D152's "only in the Site tab": a repair ticket is
  sent and followed in the Suppliers drawer, a site's open ones also
  listed in its Site tab. A known incident is worded as a network
  outage at the part's site, never as the supplier's network (spec
  §10). Now in: [screens/suppliers/handoff.md](screens/suppliers/handoff.md),
  [strategy.md](strategy.md#trade-off-analysis).

- **D177 (2026-12-10): in a game with a supplier the top bar folds below
  wide** ("Suppliers", "Terms" and "Projection" into "View"): with a
  speed reason, the unfolded bar overflows 1440 px (found drawing the
  specimens). A wait breaks before its time left, never inside the
  instant. Delegated call. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#top-bar).

- **D179 (2026-12-10): closes ux Q47, Q48, Q50 to Q62 against spec D310,
  D311 and D312** (master spec v0.4 §12.3): every "(proposed)" field
  in the design set becomes the settled field. The shop reads each
  model's `sites`, not the site's kind; tickets read `ticket` from
  their notices; known incidents come with `ticket_updated`. Now in:
  [screens/site/handoff.md](screens/site/handoff.md),
  [screens/suppliers/handoff.md](screens/suppliers/handoff.md),
  [archive/2026-12-10-v0.4-spec-answers/](archive/2026-12-10-v0.4-spec-answers/README.md).

- **D180 (2026-12-10): each hardware element has one source** in the
  view: the array chip and degraded or lost come from the inventory's
  `state`; a rebuild's or reinstall's bar and end from the box's
  `action` and its `up_at`. A known loss outranks a running rebuild's
  end; the Box tab shows a reinstall in its top progress line, a
  rebuild only in Hardware; `boot` reads "Booting". Delegated call.
  Now in: [screens/game/handoff.md](screens/game/handoff.md#map),
  [screens/box-details/handoff.md](screens/box-details/handoff.md).

- **D181 (2026-12-10): small calls folding spec §12.3 in.** On the map
  the battery's end ("runs out 11:32") is dropped whole where line 3 is
  short; a landlord's line shows no fee (the rent covers it); a line's
  repair clock goes in More info, and a repair ticket hint with no
  expected-by instant reads the clock ("Fibrelink repairs it within 9
  business hours"); "Open in Suppliers" sits last in a ticket row,
  start-aligned, and the every-ticket button at its content width.
  Delegated call. Now in: [screens/site/handoff.md](screens/site/handoff.md#part-row).

- **D182 (2026-12-10): a line's fee shows as the server gives it;
  supersedes D181's "a landlord's line shows no fee"** (ux-critic: no
  spec exemption; the Site tab must agree with Costs). A line tagged
  LANDLORD'S leaves out its provider and repair clock: the landlord
  repairs it, on the clock the Suppliers drawer shows. Whether that
  line is billed is asked of spec-writer. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#part-row).

- **D183 (2026-12-10): closes ux Q63 to Q65 against spec D313.** The
  briefing page shows each site's travel, remote hands and contractor
  before a game, from the scenarios listing ("None" where a cost is
  null); `ticket_opened` names its `expected_by`; a known incident's
  close keeps `known_incident`; a boot's end is read through
  `hardware_rev`, with no notice. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#the-sites-part).

- **D185 (2026-12-10): the owner approves v0.4's specimens,** with no
  change asked: "i've reviewed specimens for v0.4 and approve them"
  (the six `specimens/*-v04.html` pages and the index's v0.4 part).
  The owner's ruling. It approves the specimens only: the delegated
  calls D144 to D183, v0.3's specimens (G7) and Q66 stay open. The
  pages stay in `specimens/` until v0.4's freeze and move then to
  `versions/v0.4/specimens/` with the index's v0.4 part, as v0.2's
  moved at its freeze (D82), not at its approval (D68): until then
  they draw with the root's stylesheet and follow the build's
  corrections. Refines D144's "once reviewed". Now in: [todo.md](todo.md).

- **D186 (2026-12-10): closes ux Q66 against spec D349: the rent
  covers the landlord's line.** On shared premises the line shows no
  fee (its `monthly` null) and has no Costs or next-30-days row; a
  null, missing or zero `monthly` shows nothing in its place; a word
  for it, where needed, is "not billed". Now in:
  [screens/site/handoff.md](screens/site/handoff.md#network).

- **D187 (2026-12-10): clears gate G12 (spec D316): "Reach at least"
  when `floor` is false,** without the start; "Keep at least" when
  true or absent; an offer's added objective keeps the server's verb
  (row A14). Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording),
  [screens/offers/handoff.md](screens/offers/handoff.md#components-and-content).

- **D188 (2026-12-11): the hardware re-read compares frames, not the
  state read (spec D389).** The state document carries no
  `hardware_rev`; only frames do. The first frame of a connection that
  passes the opening read's cut-off always calls for a re-read of the
  state and the listing; after that, a frame whose `hardware_rev`
  differs from the latest one the connection received does. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#stream-to-screen).

- **D189 (2026-12-11): a reinstall's start is worded "Reinstall of App
  server started. It is due up at 22:40:00 UTC."** (chunk 17a's words,
  kept). The server announces it by `action_started` with kind
  `rebuild_array` (spec D371); that kind, and `reinstall` should the
  server use it, reads "Reinstall". Info, no link, like any
  `action_started`. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording).

- **D190 (2026-12-11): the Customers tab's unknown support tickets are
  read out "Support tickets in the last hour: not yet known"** (chunk
  17a's words, kept): never a bare "tickets" (spec D387). Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#states).

- **D191 (2026-12-11): a `rebuild_failed` cause the UI does not know
  adds nothing; the row keeps its words** (chunk 17a's build, kept).
  The array lost and the box to open do not depend on the cause. A
  repair ticket's unknown status likewise keeps its row (shown as
  sent). Plan revision R17.4's "the fallback covers a rebuild_failed
  cause … a ticket status" is wrong on both; an `action_failed` reason
  does fall back. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording).

- **D192 (2026-12-11): a known incident's `ticket_updated` whose part
  the inventory does not hold falls back to the server's text**
  (chunk 17a's build, kept): the site comes from the inventory, and
  the server words the notice the same way. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording).

- **D193 (2026-12-11): no visible text inside a named map control
  unless its name starts with it** (chunk 18's axe finding, WCAG 2.5.3
  Label in Name; the chunk owner's proposal, kept). A frame head's
  words move out of its button into a sibling group, as the box's; the
  stale colour reaches them through `~`. The location chip's name
  starts with its visible words; "last known" follows them. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map) (Frame head;
  Location chip) and [ui_common.css](ui_common.css) 5.4.

- **D194 (2026-12-11): chunk 17b's part row and repair form interface
  confirmed as built.** The panel holds the open form (one at a time,
  the Box tab's Hardware part too); the form reports `sent`,
  `refused` and `cancelled`, so the row keeps a refusal's words once
  the form closes; the first row of a kind marks its term; unknown
  statuses, kinds and doers show as sent. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content)
  (Hardware: Parts).

- **D195 (2026-12-11): a failure curve of one band from age 0 shows
  its rate alone; the failure curve is the only disclosure** (chunk
  17b, kept). The view's `disclose` holds `failure_curve` alone, so
  "Other keys" gives way to a later version's own design. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#part-row)
  (Disclosed data).

- **D196 (2026-12-11): a date's distance counts game days (UTC
  dates), not instants** (chunk 17b, kept): "today" on the clock's
  game day, "in 1 day" on the next whatever the hour. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#part-row)
  (More info: Distance).

- **D197 (2026-12-11): the repair form's words as built** (chunk 17b):
  a disk's option names its capacity alone; "an" before a vowel letter
  or 8, 11, 18 as a number, else "a" (a label the rule misreads is the
  game master's to word); a line's data line "$70.00 a month ·
  installed in 10 days". Now in:
  [screens/site/handoff.md](screens/site/handoff.md#repair-form).

- **D198 (2026-12-11): "Rebuild array" is the UI's own words, not the
  entry's `label`** (corrects chunk 20). The server's labels read
  "Rebuild_array App server" (spec D376 as built); the UI words its
  hardware buttons itself ("Swap…", "Install a part…"), so the button
  reads "Rebuild array", named "Rebuild array of App server". The
  label leaking an id is still a server defect, sent to spec-writer:
  no underscore in a label. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content)
  (Rebuild array).

- **D199 (2026-12-11): the Box tab's Hardware part announces an
  accepted swap or install in its own `hardware-status`** (chunk 20,
  kept), as the Site tab's `site-status`. The free bay row stays in
  Watching, name only; the disks are the box's disk parts, in the
  inventory's order (the view's array lists none), counted for the
  summary. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content)
  (Hardware).

- **D200 (2026-12-11): chunk 18's map calls confirmed.** A trip's
  `then` is not on the map (its part row says it); head-only frames
  stand under the last box column, in a column of their own only when
  no box is drawn. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map) (Site with no
  box; Location chip: Swap on arrival).

- **D201 (2026-12-11): a cross-tab link focuses the rail's tab panel**
  (chunk 19's "Open box", kept; the Box tab's "Open site" corrected to
  match: it left focus on a removed button). Also kept from 19: the
  order count's `max` is the listing's `max_count`; a spare at 0 has
  no row. Now in:
  [screens/site/handoff.md](screens/site/handoff.md#focus-and-keyboard)
  (Open box),
  [screens/box-details/handoff.md](screens/box-details/handoff.md#focus-and-keyboard)
  (Open site).

- **D202 (2026-12-11): chunk 21's Suppliers drawer calls confirmed.**
  A multi-site supplier's hours per site joined with "; "; a box
  part's summary "… Disk d1 in App server"; a stale chip reads "Last
  known: OPEN" (the hidden lead inside the chip); waits follow Formats:
  Wait, so to the second on the clock's day; Part gone moves focus in
  the form to the card's name. Now in:
  [screens/suppliers/handoff.md](screens/suppliers/handoff.md#supplier-card)
  (Business hours), its New Repair Ticket (Summary; Part gone),
  Repair Ticket (Wait) and States (Reconnecting: Not current).

- **D203 (2026-12-11): a travel time writes every unit once the
  largest is, "2 h 0 min", "1 d 4 h 0 min"** (chunk 22a's `span()`,
  kept), as every duration in the game screen; the briefing's "1 d 4
  h" example was wrong. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#the-sites-part)
  (Site facts: Travel).

- **D205 (2026-12-11): a push's objective, "Lose at most {N} of
  {push}'s prospects to poor service", then " over the launch" without
  `over`, " from {over.from} to {over.to}" with it** (chunk 22b's gap;
  spec §15.1, R22.4). The push named once, by its id in `.data`: the
  view gives a push no label (ux Q67). `at_most` 0 "Lose none of …".
  Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording)
  (Push prospects lost; Names: A push).

- **D206 (2026-12-11): a part's Watch option is "{part label} status"**
  ("Disk d1 of App server status"; corrects chunk 22b): the server's
  part label already names its box or site (spec D376), so the UI adds
  none. Now in:
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#composing-the-condition)
  (Hardware observables; Observable words); specimens in line.

- **D207 (2026-12-11): a push's objective names the push by its
  segment, "Lose at most {N} of the {segment} marketing push's
  prospects to poor service"** (spec D393; revises D205, closes Q67).
  The rule OW skeleton kept, the push called as its notices call it;
  no id anywhere. The objective's `segment` missing: Unknown kind; a
  segment the source does not hold: its id in `.data`, as for any
  objective. Rejected: "… prospects from the marketing push for
  Bakeries …", whose "from" collides with the period's " from … to
  …". Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording)
  (Push prospects lost; Names: A push).

- **D208 (2026-12-11): an account's renewal names the account by the
  objective's `account_label`, held or not, "Keep Northwind Books
  (Accounting firms) at its renewal"** (spec D393; replaces chunk 22b's
  "Keep `northwind` (…)"). No `account_label`: Unknown kind, never the
  id. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording)
  (Account renews; Names: An account).

- **D209 (2026-12-11): the repair ticket form, reading the listing as
  it opens, shows no expected-by instant and holds Send until the read
  answers; a failed read words the row and lets Send work** (spec
  D395). The form is the review, so never the held listing's instant;
  the part row's hint keeps it, a preview. Now in:
  [screens/suppliers/handoff.md](screens/suppliers/handoff.md#new-repair-ticket)
  (Fresh read; Figures: Expected by; Send: While reading) and its
  States (Reading).

- **D210 (2026-12-11): Escape's deselection from the Box or Site tab
  moves focus to that box or site's head on the map, as Deselect does**
  (release gate H1: focus fell to the page, the panel being replaced;
  the executor's proposal, kept). On the map, Escape still leaves focus
  on the node. Delegated call, for G8; a correction to the frozen v0.4.
  Now in: [screens/game/handoff.md](screens/game/handoff.md#focus-and-keyboard)
  (Escape order), [screens/site/handoff.md](screens/site/handoff.md#focus-and-keyboard)
  (Escape), [screens/box-details/handoff.md](screens/box-details/handoff.md#focus-and-keyboard)
  (Escape).

- **D211 (2026-12-11): an accepted Join game or Join again moves focus
  to the speed control's pressed option, "x1"** (release gate H1: focus
  fell to the page as the banner went). The game resumes at x1 and the
  speed is the first thing the player now in charge may change; the map
  was the alternative, rejected as having no one node to land on. A
  refusal keeps focus on its button, or follows the mode change rule.
  Delegated call, for G8; a correction to the frozen v0.4. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#focus-and-keyboard)
  (Banner actions: Joined from a banner).

- **D212 (2026-12-11): a menu, popover or term tip draws over the alert
  strip while open; no token value changes** (G11's first follow-up).
  The build already draws them from the document root (`Teleport to
  body`) at `--z-popover` and `--z-tip`, above `--z-alert-strip`; only
  the specimens drew the View menu inside the top bar's layer, under
  the strip. "Overlays never cover the alert strip" keeps its drawers
  and dialog; a moment's menu, hidden under the strip, could not be
  used. Rejected: raising `--z-topbar` above the strip (any future
  overflow of the strip upward would hide). Delegated call, for G8; a
  correction to the frozen v0.4. Now in:
  [strategy.md](strategy.md#trade-off-analysis) (Overlays never cover
  the alert strip: Menus, popovers and tips), [ui_common.css](ui_common.css) (1.8).

- **D213 (2026-12-11): the map specimen's scaled whole-screen frame
  stays as drawn, a known flaw of review material** (G11's second
  follow-up). In Chromium the 0.75-scaled frame draws the boxes at the
  origin; only the review page scales the screen that way (a CSS
  transform on its frame), not the build. A frozen page is edited only to match
  what shipped, and this one is approved review material. Now in:
  [versions/v0.4/README.md](versions/v0.4/README.md) (The specimens).

- **D215 (2026-12-11): the roadmap's v0.8 forward references, merged
  after v0.4's freeze, are marked as v0.5 changes; `versions/v0.4/`
  keeps the numbering v0.4 shipped with** (spec D406, the merge of
  `roadmap-v0.8-architecture`). v0.4 shipped with the earlier roadmap,
  so this is no correction to the frozen copy; marked against it, in a
  "Changes since v0.4" block above v0.4's own, until the next
  version's pass clears v0.4's marks. Now in:
  [strategy.md](strategy.md#growth-ahead) (v0.8, the service's software
  architecture; The map's logical view; v0.9, scaling out; v0.12, regions).

- **D216 (2026-12-14): v0.5's design starts at the root.** v0.4's marks
  cleared in one pass (ux D215's v0.5 marks kept); v0.5's changes marked
  against `versions/v0.4/`; its specimens drawn in `specimens/`,
  suffixed `-v05`. Delegated call, for the owner's review. Now in:
  [README.md](README.md#the-root).

- **D217 (2026-12-14): the map's columns are call depth.** A box's
  column is one more than its deepest caller's, counting forward calls
  only; order in a column by the callers' mean row, ties in the
  engine's box order; a line skipping columns runs through waypoints.
  Layout from the architecture only. Rejected: scenario-given
  positions (the spec has none; every author would draw every map).
  Delegated call. Now in: [screens/game](screens/game/handoff.md#map)
  (Columns; Waypoints).

- **D218 (2026-12-14): sites packed in band rows.** A site shares a
  band row with sites whose columns do not overlap its own, else opens
  a row below; cloud last. v0.4's maps keep their side-by-side look.
  Delegated call. Now in: [screens/game](screens/game/handoff.md#map)
  (Site frames: Band rows).

- **D219 (2026-12-14): no zoom; a compact box form and scrolling.** The
  fit picks full or compact (compact when full would fall under
  `--map-scale-min`); the player's "Full · Compact" holds for the page;
  the map scrolls and drags; no line tags in compact. Rejected: free
  zoom (slider, wheel conflict, keyboard trap, unreadable text), a
  minimap (no room at 1280×720). Delegated call. Now in:
  [strategy.md](strategy.md#trade-off-analysis) (A compact form, not a
  zoom); [screens/game](screens/game/handoff.md#map) (Fit; Compact form).

- **D220 (2026-12-14): the new kinds' words.** Kind tags "OBJECT
  STORAGE" (cloud) and "NAS" (site); DISK gauge after CPU and MEM on a
  database or NAS; cloud object storage shows "⊘ not monitored" and
  its price per GB-month as its size line. Delegated call. Now in:
  [screens/game](screens/game/handoff.md#map) (Box);
  [screens/box-details](screens/box-details/handoff.md#components-and-content).

- **D221 (2026-12-14): third parties are first-column nodes, not
  buttons.** Dotted outline, "THIRD PARTY", "Inbound events"; their
  lines never join a fan-in. Rejected: a tab (nothing to show at v0.5).
  Delegated call. Now in: [screens/game](screens/game/handoff.md#map)
  (Third party).

- **D222 (2026-12-14): back lines.** A line whose calls only run back is
  an arc over the nodes with "↺"; a line used both ways has two arrows;
  the map key adds "↺ calls back". Delegated call. Now in:
  [screens/game](screens/game/handoff.md#map) (Line; Back line).

- **D223 (2026-12-14): the Lanes view.** A second map view: lines drawn
  as strands, one per group; colour by segment (default) or journey;
  three lane hues (validated all pairs on the canvas, apart from the
  state hues), then "Other customers"; internal and third-party traffic
  by pattern in a neutral ink, a deviation from the spec's "each kind
  in its own colours" for want of hues; at most six strands a line.
  Delegated call. Now in: [screens/lanes](screens/lanes/handoff.md#strands);
  [ui_common.css](ui_common.css) (1.4, 5.8).

- **D224 (2026-12-14): the lanes panel.** Docked in the map, rows by
  source kind, a reading slot "⊘ not monitored" (v0.6's hook, spec O64
  left open), one route shown at a time with its call order on the
  boxes and in words; a selected box filters the panel. Delegated call.
  Now in: [screens/lanes](screens/lanes/handoff.md#lanes-panel);
  [flows/read-the-lanes](flows/read-the-lanes/handoff.md).

- **D225 (2026-12-14): disk and data in the Box tab.** DISK gauge with
  "of 50 GB"; a Data part naming each data ("data orders"), no per-data
  size (Q68); a disk usage chart; no warning beyond the neutral gauge.
  Delegated call. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Gauges: Disk gauge; Data; History charts).

- **D226 (2026-12-14): a backups place on every box kind** (owner's
  update via the coordinator, 2026-12-14: backups apply to servers,
  databases and object storage; a policy summary and "Back up now",
  "Restore"). Kept empty after the actions until the durability part.
  Now in: [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Backups place).

- **D227 (2026-12-14): a resize below the data.** The dialog shows the
  disk in use beside the new disk without judging; the refusal says
  why, code pending (Q69). Delegated call. Now in:
  [screens/box-details](screens/box-details/handoff.md#resize-confirmation);
  [flows/connection](flows/connection/handoff.md#refusals-in-words)
  (Data larger than the disk).

- **D228 (2026-12-14): cloud object storage on the bill.** Its hosting
  row shows "per GB-month · $0.023" and the server's month estimate as
  "≈", else "Billed per GB stored" (Q70). Delegated call. Now in:
  [screens/costs](screens/costs/handoff.md#components-and-content)
  (Object storage row).

- **D229 (2026-12-14): the omniscient readings, proposed.** Lane and
  journey figures in the reading slots, strand width by offered rate,
  IO gauge and backlog, per-data size, an "OMNISCIENT" chip; built only
  with an omniscient view in the UI (spec O12; Q72). Delegated call.
  Now in: [screens/lanes](screens/lanes/handoff.md#omniscient-readings);
  [screens/box-details](screens/box-details/handoff.md#omniscient-readings).

- **D230 (2026-12-14): lexicon.** "lanes view" added; "customer type"
  listed under segment's "instead of" (the owner's word for a segment).
  Now in: [docs/lexicon.md](../docs/lexicon.md).

- **D474 (2026-12-14): the owner accepts D216 to D230** (via the
  coordinator; spec master spec approved). Q71 closed: no choice of
  lane colours, showing a route is enough. Q72 closed: no omniscient
  view in v0.5's UI; its readings stay on file, marked (proposed). No
  change to the design. Now in:
  [screens/lanes](screens/lanes/handoff.md#omniscient-readings).

- **D475 (2026-12-14): a box's data listed by label and id** (owner's
  ruling, closes Q68): "Orders" then "data.orders"; sizes stay the
  omniscient view's. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Data).

- **D476 (2026-12-14): the resize offer marks the sizes too small for
  the disk in use** (owner's ruling, closes Q69; disk only, no CPU or
  memory). The offer shows "Disk in use: 31 GB of 50 GB (62%)", each
  option its disk; a marked size is a disabled option "· too small for
  31 GB in use"; `disk_too_small` stays the backstop. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Resize: Disk in use; Too small);
  [flows/connection](flows/connection/handoff.md#refusals-in-words).

- **D477 (2026-12-14): cloud object storage's month-to-date estimate**
  (owner's ruling, closes Q70): "$9.48 so far ≈ estimate" before the
  1st; "Billed per GB stored" while the block gives none. Now in:
  [screens/costs](screens/costs/handoff.md#components-and-content)
  (Object storage row).

- **D478 (2026-12-14): backups live in the source box's Box tab.** A
  policy shows in the backups part of the box holding what it copies
  (a data's box, an image's box, a copied policy's first destination);
  no sixth rail tab (five already share the rail's width) and no
  backup mark on the map beyond a restore's or a test's progress row
  and the encrypted row. Delegated call; an overview is Q81. Now in:
  [screens/box-details](screens/box-details/handoff.md#backups).

- **D479 (2026-12-14): the backups part.** Each data's tier, one row per
  policy (its settings in one sentence, its last run as reported, its
  next run, "Back up now", "Edit…", a disclosure of its copies and
  runs), one "Restore…" per box, "New policy…", the copies held here
  and the box's removable disks. Delegated call. Now in:
  [screens/box-details](screens/box-details/handoff.md#backups).

- **D480 (2026-12-14): the policy editor is a wide modal dialog.** The
  settings in the spec's order on the left, the estimate on the right
  with the tier beside it, and an estimate strip in the foot that every
  range keeps in view; settings that cannot apply are absent, not
  disabled; Save stays enabled with nothing changed, since re-saving is
  the fix of a broken backup. Delegated call. Now in:
  [screens/backup-policy](screens/backup-policy/handoff.md).

- **D481 (2026-12-14): the estimate beside the tier.** The server's
  estimate, requested as the settings change (Q78), shown line by line,
  marked "≈ estimate"; worst-case RPO beside the RPO target and restore
  time beside the RTO target, "✓ within the target" or "△ over the
  target" (a comparison of two server figures, no arithmetic). Over-
  protection shows in the money, not as a warning. Delegated call. Now
  in: [screens/backup-policy](screens/backup-policy/handoff.md#estimate).

- **D482 (2026-12-14): "destination" for where copies go.** The spec's
  `where` targets are "destinations" on screen; "target" stays the
  tier's RPO and RTO, so one word never means two things on one
  dialog. Delegated call. Now in:
  [docs/lexicon.md](../docs/lexicon.md) (backup destination).

- **D483 (2026-12-14): the restore dialog.** One modal: what, the copy
  (or a point in time in the restorable window), the mode, and into
  (this box, a recovery; another box, a test), then what it will do in
  one sentence; "Restore" is `.btn-danger`, "Start test" `.btn-primary`.
  On a box down for a lost array or encryption it offers the image or
  a reinstall. Delegated call; its API surface is Q79. Now in:
  [screens/restore](screens/restore/handoff.md);
  [flows/protect-and-restore](flows/protect-and-restore/handoff.md).

- **D484 (2026-12-14): restoring, testing and encrypted boxes.** The
  map's progress row: "○ Restoring · ≈ ends 14:20", "○ Restore paused",
  "○ Testing a copy"; "◆ Encrypted" as the array row's known trouble.
  The Box tab: the phase, its progress and expected end in the
  progress line; an "◆ ENCRYPTED" chip in the header with what brings
  it back. Delegated call. Now in:
  [screens/game](screens/game/handoff.md#map);
  [screens/box-details](screens/box-details/handoff.md#components-and-content).

- **D485 (2026-12-14): copies and runs as the tool reports them.** A
  run's result is in a "Reported" column ("succeeded", "failed: …"),
  so a silently broken backup reads as the tool said; a copy is "●
  PROVED", "○ UNTESTED" or "◆ FAILED TEST", never "OK" untested.
  Achieved RPO and RTO stay on the box's last restore. Delegated call.
  Now in: [screens/box-details](screens/box-details/handoff.md#backups).

- **D486 (2026-12-14): durability notices,** worded per the spec's list
  under proposed kinds (Q80): runs failed, shipping stopped and caught
  up, tests, restores started to failed with achieved RPO and RTO,
  encryption and data lost. A slow corruption has none. Delegated call.
  Now in: [screens/game](screens/game/handoff.md#notice-wording).

- **D487 (2026-12-14): the bill's new lines.** The ledger's kinds
  "Storage", "Egress" and "Courier", worded as sent; no new costs
  block row beyond object storage's. Delegated call. Now in:
  [screens/costs](screens/costs/handoff.md#components-and-content).

- **D488 (2026-12-14): lexicon.** Added: backup destination, backup
  run, proved copy (with untested and failed test), restoring (box
  state), egress. Now in: [docs/lexicon.md](../docs/lexicon.md).

- **D489 (2026-12-14): the write-up's own calls in the durability
  part.** A test into another box hides Mode (a test restores the whole
  copy); a refused restore keeps its dialog open (several choices to
  correct), unlike a resize; instants in Short time ("Mon 02:00:00
  UTC"); "Copies held here" counts copies, sums no size; a restore test
  starting raises no notice, only its end; refusal codes proposed and
  worded in their dialogs. Delegated call. Now in:
  [screens/restore](screens/restore/handoff.md);
  [flows/connection](flows/connection/handoff.md#refusals-in-words)
  (Durability refusals).

- **D490 (2026-12-14): the points found drawing the durability
  specimens, settled.** A too-small size's mark right after its id; all
  sizes marked, the select disabled; " · " between parts; a failed or
  skipped run's words; image and copy-policy lines in Copies held here;
  Short time for every instant; a cloud destination is "in the same
  cloud" (a region's outage reaches both), not "off site"; restore
  copies as two-line rows, not a five-column table; CSS fixes to
  4.43–4.45. Delegated call. Now in:
  [specimens/index.html](versions/v0.5/specimens/index.html#v05-durability-points).

- **D491 (2026-12-14): spec-writer's and the owner's answers applied**
  (closes Q78 to Q82; spec D482 to spec D487). The estimate request
  is `POST …/policies/estimate`, its refusal marking a field; the
  restore offer's choices as the spec lists them, partial only for a
  loss the player was told of; the notices on the spec's kinds and
  fields, `region_outage` added; a deleted policy's copies kept to
  their retention and lock; `encrypted: true` and a run's progress
  share settled; `too_many_policies` under Name; the overview of every
  policy is v0.6's. Now in:
  [screens/game](screens/game/handoff.md#notice-wording);
  [screens/restore](screens/restore/handoff.md#components-and-content);
  [screens/backup-policy](screens/backup-policy/handoff.md#estimate).

- **D492 (2026-12-14): the owner approves v0.5's specimens,** more
  boxes and backups, with no change asked: "agreed with ux" (via the
  coordinator; the six `specimens/*-v05.html` pages, `map-v05.js` and
  the index's v0.5 part). The owner's ruling. The pages stay in `specimens/` until
  v0.5's freeze and move then to `versions/v0.5/specimens/` with the
  index's v0.5 part, as v0.4's did. Now in:
  [specimens/index.html](versions/v0.5/specimens/index.html).

- **D493 (2026-12-14): the resize's `disk_too_small` refusal path is
  `params.size`,** not `size`, as spec D507 rules (an action
  parameter's path is written `params.<name>`, as `invalid_params`
  writes it). Correction only. Now in:
  [flows/connection](flows/connection/handoff.md#refusals-in-words);
  [specimens/box-v05.html](versions/v0.5/specimens/box-v05.html).

- **D494 (2026-12-14): `set_policy`'s `policy_exists` and
  `too_many_policies` refusals have path `target`,** not `id`, as spec
  D508 rules (a refusal path names the request's field; the name is
  sent as the action's target). Both still show under Name.
  Correction only. Now in:
  [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content);
  [specimens/policy-editor-v05.html](versions/v0.5/specimens/policy-editor-v05.html).

- **D495 (2026-12-14): the policy editor's New sends `create: true`
  in `set_policy`'s params; Edit sends none,** as spec D510 rules: a
  name that already has a policy is then refused `policy_exists`
  (path `target`, under Name) instead of being replaced. The estimate
  carries the same params; there `create` changes nothing. Now in:
  [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content);
  [screens/backup-policy](screens/backup-policy/handoff.md#estimate).

- **D496 (2026-12-14): a run stopped by its policy's change reads
  "stopped: the policy was changed",** on Last run's line and in the
  Runs table (End when it stopped, Size "—", no glyph: the player's
  own change, nothing failed), as spec D516 adds the `stopped`
  outcome. Now in:
  [screens/box-details](screens/box-details/handoff.md#policy-rows);
  [screens/box-details](screens/box-details/handoff.md#copies-and-runs);
  [specimens/backups-v05.html](versions/v0.5/specimens/backups-v05.html).

- **D497 (2026-12-14): a continuous policy's editor shows one
  destination, and its delete says the log goes,** as spec D518 and
  spec D519 rule (one target, refused otherwise; a delete drops the
  log and its window; a change drops it only when `what` or the
  target changes). Rows 2 and 3 are hidden, not discarded, so
  switching Kind back loses nothing; an edit that would drop the log
  says so before Save. Now in:
  [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content).

- **D498 (2026-12-14): the glossary's "disk" says its use shows,** as
  the lexicon does from v0.5 (spec D429): "A box's storage, part of
  its size. On a box that holds data, its use shows as DISK; when it
  is full, writes fail. On a site, also a part: a drive that can
  fail, alone or in an array." Raised by chunk 18. Now in:
  [screens/glossary](screens/glossary/handoff.md#glossary-entries).

- **D499 (2026-12-14): a back line enters the callee's left edge, as
  the handoff said and chunk 19 built;** the specimen, which drew it
  into the callee's top (over a box stacked above it), is corrected.
  Now in: [screens/game](screens/game/handoff.md#map) (Back line);
  [specimens/map-v05.html](versions/v0.5/specimens/map-v05.html).

- **D500 (2026-12-14): a back line never crosses a node at either
  end.** It leaves the caller's right edge and rises in the gap after
  its column, instead of rising from its top over a box stacked above
  it; it leaves and enters `--space-3` below the boxes' middles (tags
  stand above their lines), and line tags are drawn after every line.
  A line drawn behind a box would read as that box's call. Raised by
  chunk 19. Now in: [screens/game](screens/game/handoff.md#map) (Back
  line); [ui_common.css](ui_common.css) 5.6; the specimen.

- **D501 (2026-12-14): object storage has no CPU or MEM gauge,
  whatever the state carries:** cloud object storage stays "⊘ not
  monitored", a NAS shows DISK alone, on the map and the Box tab
  (master spec 11.5 and 21.1: cpu and mem on servers and databases
  only). The player view sending them for object storage is the
  engine's departure from the spec, reported to the wave. Now in:
  [screens/game](screens/game/handoff.md#map) (Box, Gauges);
  [screens/box-details](screens/box-details/handoff.md#components-and-content).

- **D502 (2026-12-14): the ledger's "Storage", "Egress" and "Courier"
  are the design's own words,** as chunk 21 built them; nothing to
  change. Raised by chunk 21. Now in:
  [screens/costs](screens/costs/handoff.md#components-and-content)
  (Ledger table: Durability kinds).

- **D503 (2026-12-14): a box's disk rules count and mark like its cpu
  and mem rules:** the alert rules line counts rules on `<box>.disk`,
  and a firing one marks the DISK gauge (`data-state="alert"`, ▲/△),
  as chunk 21 built. A rule the player set on DISK is the only way a
  full disk shows; leaving it out of the count would hide it. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Alert rules line; Gauges: Disk alert).

- **D504 (2026-12-14): "disk usage" is marked on the disk chart's
  caption, not on the DISK gauge.** A gauge is one `role="img"` with
  its words hidden; a tip there is a hidden focusable (axe). The
  caption "Disk usage" is the term's own words, on every box with a
  DISK gauge, through the chart's caption slot as the Costs tab does.
  Corrects the design; raised by chunk 21. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Gauges: Disk gauge; History charts);
  [screens/glossary](screens/glossary/handoff.md#per-screen-and-region)
  (Box details: Box tab disk).

- **D505 (2026-12-14): before the first frame the DISK range line is
  absent, capacity included,** as CPU's and MEM's are, as chunk 21
  built; it comes with the first frame. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Gauges: Disk gauge).

- **D506 (2026-12-14): object storage is a NAS when the asset
  inventory places a part or an array on it, cloud otherwise,** as
  the map reads it and chunk 21 built (the player view's box carries
  no site of its own). Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Kind tag: Cloud or NAS).

- **D507 (2026-12-14): the Data part shows on object storage, cloud
  or NAS alike,** as the design meant ("8 TB" on a NAS, "No limit" in
  the cloud) and chunk 21 built; the wording now says so. Now in:
  [screens/box-details](screens/box-details/handoff.md#components-and-content)
  (Data).

- **D509 (2026-12-14): the location chip stands over the drawing's
  top left, beside the lanes panel,** in a positioned frame around the
  scroller, as chunk 20 built: over the region's top left it covered
  the collapsed panel's button. Corrects the design. Now in:
  [screens/game](screens/game/handoff.md#map) (Location chip);
  [screens/lanes](screens/lanes/handoff.md#layout-tree) (Location chip).

- **D510 (2026-12-14): the lanes panel's live region stands before the
  panel, not in it,** as chunk 20 built: the collapsed panel hides all
  but its head, so a status inside would announce nothing. Now in:
  [screens/lanes](screens/lanes/handoff.md#layout-tree) (Status).

- **D511 (2026-12-14): the collapsed lanes head hides its heading and
  colour switch by name (`:is(h2, .seg-control)`), not "all but
  `.btn`";** the collapse button's tip wrapper keeps its box. Corrects
  chunk 20's Tailwind `contents` on the wrapper: a `display: contents`
  anchor has no rect, so the tip opened at the window's corner. Now
  in: ui_common.css 4.42;
  [screens/lanes](screens/lanes/handoff.md#lanes-panel) (Head).

- **D512 (2026-12-14): route in words,** as chunk 20 built: a "From
  {source}" line first, none for a workload; each journey of a segment
  route under a line of its label, numbered from 1; the filter
  announced "Lanes through {box}: {n}." Now in:
  [screens/lanes](screens/lanes/handoff.md#lanes-panel) (Route in
  words); [Lanes Through a Box](screens/lanes/handoff.md#lanes-through-a-box)
  (Filter announced).

- **D513 (2026-12-14): a segment route's order marks are the union of
  its journeys' call places on each box, ascending, each once,** as
  chunk 20 built; per-journey marks would stack on shared boxes, and
  the words give each journey's own. Now in:
  [screens/lanes](screens/lanes/handoff.md#route-on-the-map) (Shown
  route).

- **D514 (2026-12-14): while a route is shown, the strands it runs
  over carry no dots; a dimmed strand's dots stand still,** by a route
  or a box's filter, as chunk 20 built and the design meant. Wording
  only. Now in: [motion.md](motion.md#decorative-dots) (Lane dots).

- **D515 (2026-12-14): a third party's row reads "{party}: inbound
  events",** as the design says and chunk 20 built; nothing to change.
  In: [screens/lanes](screens/lanes/handoff.md#lanes-panel) (Third
  party row).

- **D516 (2026-12-14): the colour groups' slots are kept for the
  page,** as chunk 20 built: a reload or reopening the game assigns
  them afresh in first-reach order, which only differs from the kept
  slots if a group left meanwhile. Now in:
  [screens/lanes](screens/lanes/handoff.md#strands) (Groups).

- **D517 (2026-12-14): the lanes panel has no Loading or Error state
  of its own.** The map, Lanes view included, is drawn only after the
  state's opening read, whose Loading and Error are the map region's;
  a failed re-read keeps the last lanes, as the map keeps its boxes.
  Corrects chunk 20, whose panel showed "Could not load the lanes." on
  any failed state re-read (and skeletons on a lane-less game's
  re-read), the strands still drawn. Now in:
  [screens/lanes](screens/lanes/handoff.md#states) (Loading; Error);
  ui_common.css 4.42.

- **D518 (2026-12-15): what each durability notice and frame re-reads,**
  for chunk 23: state and listing on `backup_failed`, `test_finished`,
  `restore_started`, `restore_finished`, `restore_failed`,
  `box_encrypted`, `data_lost`, `region_outage`; the state alone on
  the two shipping notices; no read on `restore_paused` and
  `restore_resumed` (the frames carry them). A run's start and a good
  run's end raise no notice, so a change in a frame's runs or restores
  re-reads both; a courier's arrival too. A copy's expiry waits for the
  next read; the expected end is the start notice's. Now in:
  [screens/game](screens/game/handoff.md#stream-to-screen) (Durability
  re-read); [screens/box-details](screens/box-details/handoff.md#restore-progress)
  (Restore progress line; Restore ends).

- **D519 (2026-12-15): the durability notices' fields and severities
  are the build's** (`internal/sim`): `restore_started` and
  `test_finished` carry `policy`, `from`, `at`; `restore_finished`
  `rpo_hours`, `rpo_gb`, `rto`; `restore_failed` and `region_outage`
  are warnings, `test_finished` info. A test's `restore_started`, not
  told apart, falls back to its text. The design's wish (an unusable
  copy and a failed restore announced, a `test` field, a moving
  expected end) goes to spec-writer as Q83. Now in:
  [screens/game](screens/game/handoff.md#notice-wording) (Durability
  notices: test_finished to region_outage).

- **D520 (2026-12-15): the durability notices and the expected end
  follow spec D539** (closes Q83, gate G9; supersedes D518's and
  D519's lines on them): an unusable test and a failed restore
  critical; a test's start told by `test`, in its own words; the end
  read from the latest state or frame. Paused, no end shows: the
  server's figure then slides each frame. Now in:
  [screens/game](screens/game/handoff.md#notice-wording) (Durability
  notices), [Stream to Screen](screens/game/handoff.md#stream-to-screen)
  (Durability re-read), [Formats](screens/game/handoff.md#formats)
  (Expected end); [screens/box-details](screens/box-details/handoff.md#restore-progress).

- **D521 (2026-12-15): the throttle starts empty** (chunk 22's call,
  ratified): its placeholder the estimate's source rate, empty sends
  nothing and the server reads at the disk's rate, so a resize is
  followed. The hint says it in words; `.input::placeholder` gets ink-3.
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content)
  (Throttle; Number fields); ui_common.css 4.9.

- **D522 (2026-12-15): the strip's money is the server's amounts joined
  with " + "** (chunk 22's call, ratified): the destinations that cost,
  then " a month"; none, "no storage cost"; the UI adds no prices.
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#estimate)
  (Lines; Estimate strip: Money).

- **D523 (2026-12-15): one lock checkbox for every object storage
  destination** (chunk 22's call, ratified; corrects the design's one
  each): `object_lock` is one setting. Its words join the names with
  ", " and " and ", not " and " alone (a correction for three).
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content)
  (Object lock: Several object storages).

- **D524 (2026-12-15): a new policy's first destination is the first
  object storage box** (chunk 22's call, ratified), else the first
  other destination, else a local copy.
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content)
  (Destinations: First destination).

- **D525 (2026-12-15): Save and Delete re-read twice** (chunk 22's
  call, ratified): state and listing at once, then once a frame passes
  the answer's tick, since the action applies at the next tick.
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content)
  (Applied); [flows/protect-and-restore](flows/protect-and-restore/handoff.md#setting-a-policy).

- **D526 (2026-12-15): the order buttons' names start with their
  visible words** (chunk 22's call, ratified; corrects the design):
  "Move up destination 2", "Move down destination 2" (WCAG 2.5.3).
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content)
  (Order buttons).

- **D527 (2026-12-15): the editor's durations follow the Duration
  form** (chunk 22's call, ratified; corrects the design's examples):
  zero parts dropped, 86,400 s reads "1 d", not "24 h".
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#estimate)
  (Lines), [intent](screens/backup-policy/intent.md#the-focal-point).

- **D528 (2026-12-15): the editor's alert slot is the resize
  confirmation's, in a shared component** (chunk 22's call, ratified):
  the design asks for the same slot, not a shared file, so ResizeDialog
  keeping its own copy is no design drift; moving it onto the shared
  component is a code follow-up for the driver, not a correction.
  Design unchanged: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content) (Alert slot).

- **D529 (2026-12-15): the editor and the rows read spec D542's policy
  offer and spec D543's marks** (gate G10): choices, bounds, presets,
  the throttle's placeholder and Limit reached from the listing; the
  prefills stay the design's, sent explicitly; a saved value off the
  presets shows as one more option in place (my call: snapping it
  would change the policy unasked); "Shipping stopped" loses its time,
  the chip stopped until caught up; one broken sentence, on every
  policy of the data or image, cleared by any one's re-save.
  Now in: [screens/backup-policy](screens/backup-policy/handoff.md#components-and-content)
  (Data sources; Broken note; States: Limit reached),
  [intent](screens/backup-policy/intent.md#the-offer-exactly);
  [screens/box-details](screens/box-details/handoff.md#policy-rows)
  (Continuous; Broken backup revealed; Restore and New Policy);
  [flows/protect-and-restore](flows/protect-and-restore/handoff.md#setting-a-policy).

- **D531 (2026-12-15): held copies, removable disks and the last
  restore in BackupsPart, the restore's progress line in BoxTab**
  (chunk 23's call, ratified): the layout tree already puts the three
  under `box-backups` with Restore… and the dialog, and the progress
  line in `box-progress`; the build follows it.
  Design unchanged: [screens/box-details](screens/box-details/handoff.md#layout-tree).

- **D532 (2026-12-15): compact map boxes show the restore bar alone;
  its words live in the names, without a glyph** (chunk 23's call,
  ratified, and corrected): bar only is the compact form's rule. The
  build's names keep "○"; they drop it, and the build's percentage and
  "about" are adopted. A code fix for the driver.
  Now in: [screens/game](screens/game/handoff.md#components-and-content) (Map: Restore and encrypted names).

- **D533 (2026-12-15): the restore line's copy comes from the state's
  restore, and drops out when absent** (chunk 23's call, corrected):
  reading it from the latest `restore_started` notice was a workaround
  for the gap spec D545 closes (the state's restore carries `policy`,
  `from`, `at`); spec D545's web fix replaces the notice reading.
  Now in: [screens/box-details](screens/box-details/handoff.md#backups) (Restore progress line: No copy given).

- **D534 (2026-12-15): chunk 23's unbuilt pieces are required for
  v0.5, none trimmed**: the room kept for a restore, the Box tab's
  encrypted line, the focus after "Show all" and after Back up now;
  and three more the review found: the map's encrypted row and name,
  the "Restoring or encrypted" actions words, ten durability glossary
  entries. The encrypted state is the ransomware lesson's only sign;
  a lost focus breaks the keyboard floor. Code fixes for the driver.
  Design unchanged: [screens/box-details](screens/box-details/handoff.md#focus-and-keyboard), [screens/game](screens/game/handoff.md#components-and-content) (Map: Encrypted row), [screens/glossary](screens/glossary/handoff.md).

- **D535 (2026-12-15): two readings made exact**: "restore available
  or unlockable" is, for the player, a state carrying a durability
  block; a reinstall running says "Actions return when the box is
  up.", as any action (a reinstall is not a restore).
  Now in: [screens/game](screens/game/handoff.md#components-and-content) (Map: Room kept for a restore);
  [screens/box-details](screens/box-details/handoff.md#components-and-content) (No actions).

- **D547 (2026-12-23): v0.6's design starts at the root; v0.5's and
  v0.5.2's marks cleared** in one pass; `versions/v0.5/` and the tag
  `v0.5.2` keep them.
  Now in: [README.md](README.md#the-root).

- **D548 (2026-12-23): observability is the map region's third view**
  (spec D662 asks for a window apart from the side column). It keeps the
  strip, speed, notices and rail in view and gives graphs the widest
  region. Rejected: a drawer, a modal, a sixth rail tab, a top-bar
  button, a second browser tab. Delegated call; the owner sees it at the
  specimens.
  Now in: [strategy.md](strategy.md#trade-off-analysis) (Observability in the map's place); [screens/observability](screens/observability/handoff.md).

- **D549 (2026-12-23): the rail's Alerts tab moves into the window**, and
  the rail keeps four tabs: alerts are set on the graphs, one list has
  one home. Delegated call; the owner sees it at the specimens (Q88).
  Now in: [screens/alert-rules](screens/alert-rules/intent.md#why-it-left-the-rail); [screens/game](screens/game/handoff.md#rail) (Tab bar).

- **D550 (2026-12-23): how pins work**: three per box, that box's figures
  only; a box follows the default until its first pin; a changed default
  leaves customised boxes alone and "Apply to all boxes" overwrites them,
  naming them (spec O96, confirmed: D571); kept in the browser per game, not
  in the save.
  Now in: [screens/observability](screens/observability/handoff.md#pins).

- **D551 (2026-12-23): the Box tab's pinned graphs replace its gauges and
  its history charts**, small enough to keep Restart in view; the full
  graphs are the window's.
  Now in: [screens/box-details](screens/box-details/handoff.md#pinned-graphs).

- **D552 (2026-12-23): the map's gauges follow the pins** (Q87, confirmed:
  D571).
  A figure that is not a share is written without a bar. The default pins
  keep today's map.
  Now in: [screens/game](screens/game/handoff.md#map) (Gauges); [strategy.md](strategy.md#trade-off-analysis) (Pins drive the map).

- **D553 (2026-12-23): one form, a warning value and a critical value,
  one rule each** (spec O98's proposal). A critical alert keeps every
  loud treatment the game had; "Set an alert" sits on each graph.
  Now in: [screens/alert-rules](screens/alert-rules/handoff.md#alert-form).

- **D554 (2026-12-23): warnings share one quiet line** under the critical
  rows, which also remembers those that passed unseen. Rejected: a row
  each (the layout would jump at speed), the window alone (unseen).
  Now in: [screens/game](screens/game/handoff.md#alert-strip) (Warnings line).

- **D555 (2026-12-23): the states of a figure**: not monitored ⊘, no
  reading yet ○, stopped ■, zero a plain value; ⊘ means nothing else and
  loses the hatch. A stopped figure's alert reads "FIGURE STOPPED", never
  resolved, never why (spec D669).
  Now in: [strategy.md](strategy.md#edge-case-mapping); [screens/observability](screens/observability/handoff.md#states-of-a-figure).

- **D556 (2026-12-23): the map's dots stay decorative in v0.6**, against
  the earlier plan: no line has a figure of its own (spec O64's
  recommendation).
  Now in: [strategy.md](strategy.md#trade-off-analysis) (Decorative dots); [motion.md](motion.md#decorative-dots) (Later).

- **D557 (2026-12-23): "Acknowledge all" names every alert it takes** and
  sends one request each; warnings are not in it.
  Now in: [screens/alert-rules](screens/alert-rules/handoff.md#header-and-view-switch) (Acknowledge all).

- **D558 (2026-12-23): the backup overview is read only and grouped by
  data** (spec D482), a section of the window; acting stays in the Box
  tab. Its 3-2-1 line is reserved (spec O100).
  Now in: [screens/backup-overview](screens/backup-overview/handoff.md).

- **D559 (2026-12-23): `ux-critic`'s findings on D518 to D535 applied**:
  a restore into another box is always a test; `restore_failed`'s copy
  and `ransomware`, an unknown end, `restore_resumed`'s end; Durations
  drop their zero parts; "about" in every spoken expected end; the broken
  mark in the strategy. Corrected in [versions/v0.5/](versions/v0.5/README.md)
  too where v0.5 shipped so: the test sentence, `restore_resumed`, the
  broken mark. `ransomware`'s words are new: v0.5 shows none.
  Now in: [screens/game](screens/game/handoff.md#notice-wording) (restore_started; restore_failed).

- **D560 (2026-12-23): the v0.6 review's factual corrections applied**:
  the top bar folds below wide in every game (it did not fit held), a tag
  never stands under a box, gauge order CPU, MEM, DISK is the design's,
  the words of `rpo_met` and `rto_met`, `<box>.disk` among the box
  metrics.
  Now in: [screens/game](screens/game/handoff.md#top-bar) (Folded); [screens/briefing](screens/briefing/handoff.md#objective-wording) (Recovery objectives).

- **D561 (2026-12-23): many figures stopped at once stay many**, each
  saying "stopped" for itself, whatever stopped them (spec O97, ruled (a)
  on 2026-12-23: bought monitoring runs on one box and watches those
  connected). The Alerts section counts the rules that cannot be judged;
  alerts fired on one tick are announced in one sentence. Rejected: a
  "monitoring lost" message, which would give the cause.
  Now in: [flows/alerts](flows/alerts/handoff.md#the-figure-stops) (Many at once); [screens/observability](screens/observability/handoff.md#states-of-a-figure).

- **D562 (2026-12-23): `ux-critic`'s verdict on v0.6's first part, DRIFT,
  applied**: dialogs take critical alerts only; an alert's tag has a
  thick left edge, so it never looks like a warning notice; every line
  keeps a "not monitored" mark, "⊘" alone where the words do not fit,
  the compact map included;
  the passed-warnings count starts with the browser tab; the All boxes
  head stays in view; focus targets and marks completed. Tag place
  completes D560.
  Now in: [strategy.md](strategy.md#mental-models) (An alert is mine); [screens/game](screens/game/handoff.md#alert-strip); [screens/observability](screens/observability/handoff.md#focus-and-keyboard).

- **D563 (2026-12-23): the window takes the map's place and the Alerts tab
  moves into it (the owner agrees); closes Q88.** Confirms D548 and D549,
  relayed by the coordinator with the approval of the v0.6 structural
  design.
  Now in: [screens/observability](screens/observability/intent.md#why-a-view-in-the-maps-place); [screens/alert-rules](screens/alert-rules/intent.md#why-it-left-the-rail).

- **D564 (2026-12-23): the Monitoring section designed; closes Q91.** What
  the player has first, then what can be added, both in the same four
  facts (runs on, price, ready, if it fails). No box is preselected; the
  form lists the boxes it would watch before buying. A tool's row says
  "figures stopped", never why. A cancelled figure reads "not
  monitored"; its readings, pins and rules stay. Rejected: installing
  from the box's tab, a dialog, coverage drawn on the map.
  Now in: [screens/monitoring](screens/monitoring/handoff.md); [flows/get-monitoring](flows/get-monitoring/handoff.md).

- **D565 (2026-12-23): "nothing to measure" is a state of its own**, read
  "– nothing to measure", open ground in a graph: neither stopped nor
  zero. The figures' descriptions and states come from the engine
  (structural design §3.1, §3.6); closes Q89, narrows Q90.
  Now in: [screens/observability](screens/observability/handoff.md#states-of-a-figure).

- **D566 (2026-12-23): the design follows the draft v0.6 master spec;
  closes Q92 to Q95.** "No requests" replaces D565's "nothing to
  measure"; averages are judged after their first period; 128 rules;
  nothing handmade to install; a hardware sensor per site; graphs of a
  journey, its outside check with them, no total; backup age and 3-2-1
  counts without verdict; a dashed line for boxes no call joins; backup
  storage is not marked "not monitored". The draft awaits the owner.
  Now in: [screens/observability](screens/observability/handoff.md#graphs-of-a-journey); [screens/monitoring](screens/monitoring/handoff.md); [screens/alert-rules](screens/alert-rules/handoff.md#states); [screens/backup-overview](screens/backup-overview/handoff.md); [screens/game](screens/game/handoff.md#map).

- **D567 (2026-12-23): `ux-critic`'s third pass, DRIFT, applied**: a graph
  no longer promises a reading within a minute during a setup; an average
  over quiet minutes is not "stopped"; an alert on a cancelled figure has
  its own words in the strip and the Alerts flow; the compact map's words
  are stated; every item changed since v0.5 is marked, checked by a
  comparison of each document with its v0.5 copy.
  Now in: [flows/alerts](flows/alerts/handoff.md#the-figure-stops); [screens/game](screens/game/handoff.md#gauge-values) (In the compact form).

- **D568 (2026-12-23): what rendering the v0.6 specimens changed.** On a
  short window each pinned graph is one line, so Restart stays in view at
  1280 × 720 with three pins and one critical alert (it did not); the
  pinned graphs follow the window's range instead of having their own; a
  value beside mini gauges keeps its width; a box's name never wraps in
  All boxes; the pin bar is shorter; six boxes show in a coverage list.
  Rejected: hiding the small charts when short.
  Now in: [screens/box-details](screens/box-details/handoff.md#responsive-behavior) (Short); [screens/observability](screens/observability/handoff.md#pins).

- **D569 (2026-12-23): `ux-critic`'s fourth pass applied** (DRIFT, five
  findings): one quiet minute never resolves a rule on an average; value
  hints for error rates and rates; a tool that is ready and has read
  nothing says "○ NO READING YET"; charts and dialogs say "stopped", not
  "no data"; the tag "not monitored" is on lines that carry calls; the
  lanes' reading slot stays empty after v0.6; change blocks completed.
  Also the correction in `versions/v0.5/` that D559 announced and missed.
  Now in: [screens/alert-rules](screens/alert-rules/handoff.md#states) (No requests); [screens/monitoring](screens/monitoring/handoff.md#components-and-content) (State chip); [screens/box-details](screens/box-details/handoff.md#history-chart) (Summary).

- **D570 (2026-12-23): `ux-critic`'s fifth pass applied** (DRIFT, five text
  findings): the stream's alert message is split by level; a journey's,
  an outside check's and a backup's figures are kinds of their own in the
  alert form, and "has no data" is kept for what can stop; the last "no
  data" shown on screen reads "stopped"; two tags; two specimen strings.
  Now in: [screens/game](screens/game/handoff.md#stream-to-screen) (Alert message); [screens/alert-rules](screens/alert-rules/handoff.md#composing-the-condition) (Observable kinds).

- **D571 (2026-12-23): v0.6's design and specimens approved by the owner**
  (spec D689); closes Q87. A box on the map shows its pinned figures (spec
  D691), changing the default pins leaves customised boxes alone and
  "Apply to all boxes" replaces theirs (spec D690): D552 and D550 stand,
  as do the calls marked delegated from D547 on. The set is frozen in
  `versions/v0.6/` at the release (corrected by D577: the reason given
  here, that people play first, no longer holds).
  Now in: [screens/game](screens/game/handoff.md#map) (Gauges); [screens/observability](screens/observability/handoff.md#pins).

- **D572 (2026-12-23): `ux-critic`'s seventh pass applied** (DRIFT, five
  findings and four stale texts): a figure without a graph sets its alert
  in the Alerts section; kinds and a segment not yet active come from a
  figure's description, never its name; a long proposed rule id keeps its
  value, so two levels never share one; no "Set an alert" on a figure no
  longer monitored; a "has no data" rule is not counted as unjudged; the
  map key explains the compact form's "○" and "–". Not validated again.
  Now in: [screens/alert-rules](screens/alert-rules/handoff.md#opening-the-section); [screens/observability](screens/observability/handoff.md#alerts-on-a-graph).

- **D573 (2026-12-24): the names other programs read, written in** (the
  owner, spec D694); narrows Q90 to the list of figures. The wording
  shown does not change. Added here: words for `not_sold`, which had
  none, and `invalid_params` on the box for one that cannot run it. Too
  little cash is marked "(proposed)": the ruling rests on a refusal
  hardware orders do not have (Q98).
  Now in: [flows/connection](flows/connection/handoff.md#refusals-in-words) (Monitoring not bought); [flows/control-speed](flows/control-speed/handoff.md#reason-lines); [screens/observability](screens/observability/handoff.md#states-of-a-figure); [screens/alert-rules](screens/alert-rules/handoff.md#log).

- **D574 (2026-12-24): `ux-critic`'s eighth pass applied** (DRIFT, five
  findings; two of D572's fixes were incomplete): a proposed rule id
  turns "_" into "-" too, or backup and logged-error ids were refused;
  gauges and charts read how a figure arrived, never a bare `null`, so a
  quiet minute is not hatched; a "has no data" rule has its firing chip
  alone everywhere; the warnings line says "Rule" without a graph; the
  stream's `stopped` and `read_again`; words for a sensor's site refused.
  Not validated again.
  Now in: [screens/game](screens/game/handoff.md#gauge-values); [screens/box-details](screens/box-details/handoff.md#history-chart); [screens/alert-rules](screens/alert-rules/handoff.md#composing-the-condition) (Proposed rule id); [flows/connection](flows/connection/handoff.md#refusals-in-words).

- **D575 (2026-12-24): monitoring is never refused for too little cash**
  (the owner, spec D696); closes Q98. The "Not enough cash" words, marked
  "(proposed)" in D573, are removed. The form shows no balance and no
  warning, because the hardware order form shows none.
  Now in: [screens/monitoring](screens/monitoring/handoff.md#components-and-content) (Too little cash).

- **D577 (2026-12-24): one tick, one reason; the player sessions no longer
  come first** (the owner, spec D697 and spec D699). The speed's reason is
  the first of critical alert, data loss, offer. The build does not wait
  for the sessions, which corrects D571; the freeze stays at the release.
  Now in: [flows/control-speed](flows/control-speed/handoff.md#drop-to-x1) (A data loss); [screens/game](screens/game/handoff.md#stream-to-screen) (Speed message).
