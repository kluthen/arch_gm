# arch_gm UI/UX: v0.2, frozen

v0.2 is the UI's first version: the browser UI the game gains beside the
command line. This folder is its design as approved by the owner on
2026-12-08, after the review of the component specimens, aligned on
2026-12-09 with v0.1's names, and corrected while it was built to
describe v0.2 as it shipped (see
[Corrections Since the Freeze](#corrections-since-the-freeze)). It is
frozen: nothing here is edited, except a correction that makes it match
what v0.2 actually shipped. The work in progress for the next version is
at the `ui_ux/` root.

The behaviour it serves is the
[v0.2 master spec](../../../specs/versions/v0.2/master-spec.md), for the
[personas](../../../specs/personas.md); the words are the
[lexicon](../../../docs/lexicon.md)'s.

## What Is Here

| Document | What |
|---|---|
| [strategy.md](strategy.md) | Tier 1: problem, context of use, mental models, trade-offs, edge-case policy, flow index |
| [ui_common.css](ui_common.css) | Tier 2: tokens and component classes, as approved |
| [motion.md](motion.md) | Tier 2: what moves and what must not |
| `flows/<name>/` | Tier 3: each flow's `intent.md` and `handoff.md` |
| `screens/<name>/` | Tier 3: each screen's `intent.md` and `handoff.md` |
| [specimens/](specimens/index.html) | Review material, not design source: the static pages the owner reviewed, drawing each key component in every state with this folder's `ui_common.css`. They predate the corrections listed under [Corrections Since the Freeze](#corrections-since-the-freeze) and are not redrawn for them; the handoffs and `ui_common.css` are authoritative where the two differ |

**The token source.** The build imports the live `ui_ux/ui_common.css`
at the root (Tailwind reads it). The copy here is its state at the
freeze; v0.2's release tag holds the state that shipped.

## Decisions Worth Keeping

- **A dark operations console.** Direction A, "Control Room", with a
  Projection display mode for a lit classroom projector.
  [strategy.md](strategy.md#mental-models), [ui_common.css](ui_common.css).
- **One game screen that fits 1280 × 720.** Top bar, banners, alert
  strip, then the map over the notices strip on the left and a rail on
  the right (summary, objectives, tabs Box, Costs, Customers, Alerts),
  the always-on figures above the fold.
  [screens/game](screens/game/handoff.md#layout-tree),
  [strategy.md](strategy.md#trade-off-analysis).
- **Gauges are neutral.** No threshold of the UI's colours a gauge; it
  turns amber only while the player's own rule on it fires, so the
  player learns to set alerts rather than read the UI's.
  [strategy.md](strategy.md#trade-off-analysis).
- **Alerts and notices never look alike.** The player's firing alert is
  a solid amber row under the top bar; the game's notice is a row with
  an outlined severity chip in the notices strip.
  [screens/game](screens/game/handoff.md#alert-strip),
  [screens/game](screens/game/handoff.md#notices-strip).
- **The UI words the notices.** One wording per notice kind, from its
  fields, in the game screen's formats; the server's `text` only as the
  fallback. [screens/game](screens/game/handoff.md#notice-wording).
- **One source for formats and wording.** The game screen's Formats are
  the only definition of how times, amounts, speeds and percentages are
  written; the briefing's Objective Wording the only wording of
  objectives. [screens/game](screens/game/handoff.md#formats),
  [screens/briefing](screens/briefing/handoff.md#objective-wording).
- **The speed control and run until.** The ladder as a segmented control
  plus "Run until"; held options stay focusable and name the holding
  alerts; a reason line follows each drop to x1 and each bound reached.
  [flows/control-speed](flows/control-speed/handoff.md).
- **Resize is confirmed, restart is not.** Restart is the incident
  response, one click; resize shows both sizes side by side before it
  is sent. [screens/box-details](screens/box-details/handoff.md).
- **Leaving is safe.** "Leave game" without confirmation; any in-app
  move away from a game this tab plays leaves first.
  [flows/leave-and-watch](flows/leave-and-watch/handoff.md).
- **Connection states the player can trust.** "Reconnecting" at once,
  game-changing controls wait until the state is re-read, stale data
  marked, "Server unreachable" with its next retry, "Game left" when the
  lease is lost. [flows/connection](flows/connection/handoff.md).
- **Refusals in words.** Every refusal code the server sends has its
  sentence and its place, an unknown code the generic one.
  [flows/connection](flows/connection/handoff.md#refusals-in-words).
- **The end of a game.** The result replaces the game screen; the final
  screen stays reachable read-only behind an "Ended" banner.
  [flows/game-end](flows/game-end/handoff.md).
- **Home is one page.** The games list first when games exist, then the
  scenarios, refreshed every 5 s while visible; no company name, the
  briefing names it. [screens/home](screens/home/handoff.md).
- **Terms marked once per panel.** On headings and labels, with a
  "Terms" drawer; the map's terms sit in a key under it, so no box adds
  a tab stop. [screens/glossary](screens/glossary/handoff.md).
- **Keyboard and screen readers.** No single-key shortcuts; arrow keys
  between boxes; the notices strip is not a live region, critical
  notices are announced politely.
  [strategy.md](strategy.md#trade-off-analysis),
  [screens/game](screens/game/handoff.md#focus-and-keyboard).
- **Motion only where it means something.** Decorative dots on lines,
  neutral and fixed in tempo, stopped by reduced motion or an in-page
  control; nothing animates a figure.
  [motion.md](motion.md#decorative-dots), [motion.md](motion.md#never-animated).
- **Named breakpoints.** compact (1280 to 1439 wide), standard, wide
  (1920 and up), short (under 860 high). [ui_common.css](ui_common.css).

## Corrections Since the Freeze

Each makes the design match what v0.2 ships, at the root and here alike.

- **A journal's `since` is inclusive** (2026-12-09), as the server reads
  it. [flows/connection](flows/connection/handoff.md#connecting).
- **Every refusal code accounted for** (2026-12-09): `shutting_down`
  has its words; the three codes the UI never meets take the unknown
  code's. [flows/connection](flows/connection/handoff.md#refusals-in-words).
- **Page not found** (2026-12-09) for a path no route matches.
  [flows/home-to-game](flows/home-to-game/handoff.md#opening-the-ui).
- **Still deletable check reads the games listing** (2026-12-09): only
  the listing tells a waiting game from one being played.
  [screens/home](screens/home/handoff.md#delete-dialog).
- **The last game's deletion message stays** (2026-12-09): the games
  section keeps its heading and message until the message clears.
  [screens/home](screens/home/handoff.md#layout-tree).
- **"vCPU" keeps its case** (2026-12-09): a term's first letter is
  raised only when the second is not a capital.
  [screens/glossary](screens/glossary/handoff.md#the-glossary-file).
- **Wrong address has a document title** (2026-12-09), "Wrong address
  · arch_gm". [flows/connection](flows/connection/handoff.md#refusals-in-words).
- **A chart may own its hatch pattern** (2026-12-09), under a unique
  id, set inline. [ui_common.css](ui_common.css) (6. Charts).
- **What chunks 9 and 10 settled** (2026-12-09): a chart summary with
  no valued minute, a failed follow-up read, and the retry schedule on
  home and the briefing.
  [screens/box-details](screens/box-details/handoff.md#history-chart),
  [screens/home](screens/home/handoff.md#states),
  [screens/briefing](screens/briefing/handoff.md#states).
- **The games message when nothing clears it** (2026-12-09): with no
  game, nothing on home may clear a kept message; it stays until home
  is left; it and
  Refresh failed share one line, each clearing by its own rule; with no
  game, a failed refresh shows the games section.
  [screens/home](screens/home/handoff.md#games).
- **The top bar is taller at wide** (2026-12-09): `--topbar-h` is 60 px
  at wide (72 px in Projection mode), so the clock, larger there, stays
  inside the bar; the clock's "+n" keeps its line's height
  (`.clock-more`). [ui_common.css](ui_common.css) (1.12, 1.13, 4.18),
  [screens/game](screens/game/handoff.md#responsive-behavior).
- **Without a game, no rail and no notices strip** (2026-12-09): Game
  not found and the opening read's Error show the stage alone, the
  message (the `h1`, focused unless a full page load just opened it)
  and the way out, with a document title; nothing claims a game.
  [screens/game](screens/game/handoff.md#without-a-game),
  [ui_common.css](ui_common.css) (3. Layout).
- **A briefing's single line break is a soft wrap** (2026-12-09):
  blank lines still separate paragraphs.
  [screens/briefing](screens/briefing/handoff.md#briefing-text),
  [screens/home](screens/home/handoff.md#scenarios).
- **" · last known" may wrap a stat's label** (2026-12-09), accepted
  while the connection is down.
  [screens/game](screens/game/handoff.md#states).
- **A firing alert re-reads the state** (2026-12-09): no `speed`
  message names the rules holding x1 when the speed was already x1.
  [screens/game](screens/game/handoff.md#stream-to-screen).
- **A map node's words sit beside its button** (2026-12-09): the
  button holds the shapes, the words are a hidden sibling, so the
  visible text never contradicts the accessible name (WCAG 2.5.3); the
  arrow, grid and map key take the specimen's values.
  [screens/game](screens/game/handoff.md#map).
- **A refusal whose control left** (2026-12-09) stays under the Box
  tab's actions head, and takes focus if its control had it.
  [screens/box-details](screens/box-details/handoff.md#components-and-content).
- **A segment opened from the map** (2026-12-09): a click moves focus
  to the segment's heading in the Customers tab; Enter or Space on the
  map leaves focus on the map.
  [screens/customers-and-cash](screens/customers-and-cash/handoff.md#opening-at-a-segment).
- **A chart's head is its figcaption** (2026-12-09): the caption, in a
  `span` that names the figure, sits in it beside the range switch, so
  the markup is valid and the chart's name is the caption alone.
  [screens/box-details](screens/box-details/handoff.md#history-chart).
- **A failed part's Try again** (2026-12-09) waits, with a hint naming
  why ("Connecting…", "Reconnecting…"), only while a connection is on
  its way; in Game left and Ended it reads.
  [screens/game](screens/game/handoff.md#a-failed-parts-try-again).
- **A number column's head sits right** (2026-12-09), over its figures
  (`.data-table th.num`); **the stage's one column shrinks**
  (`.layout-stage`, `minmax(0, 1fr)`), so the map's drawing never
  pushes it under the rail. [ui_common.css](ui_common.css) (3. Layout,
  4.10), [screens/result](screens/result/handoff.md#customers),
  [screens/costs](screens/costs/handoff.md), [screens/alert-rules](screens/alert-rules/handoff.md),
  [screens/home](screens/home/handoff.md#layout-tree).
- **The tentative calls are settled** (2026-12-09): every behaviour
  once marked proposed was built as written, and reads as settled: the
  result replacing the game screen in the history, "Return to the game"
  for a game this tab still holds, the notices strip's kept choice and
  its 200-row pages, the 3 s leave wait, the 5 s stalled stream, the
  briefing's Back during a start, among others.
  [flows/game-end](flows/game-end/handoff.md#routing-rules),
  [flows/leave-and-watch](flows/leave-and-watch/handoff.md#leaving),
  [screens/game](screens/game/handoff.md#notices-strip).
- **A held speed's three releases** (2026-12-09): the glossary's
  *firing* and the alert rules' empty text say the speed stays at x1
  until the player acknowledges the alert, deletes its rule, or it
  resolves, as the lexicon's *held* does; the empty text says the speed
  "is held there". The empty text's string (`web/src/messages.ts`)
  takes this wording at the release gate, before the tag.
  [screens/glossary](screens/glossary/handoff.md#glossary-entries),
  [screens/alert-rules](screens/alert-rules/handoff.md#rule-list).
- **The lexicon's words** (2026-12-09): "More actions locked" (not
  "More options locked"), "this action's parameters" (not "options"),
  and a chart's *gap* (not "no-data spell": "And 3 earlier gaps.").
  Their strings take this wording at the release gate, before the tag.
  [screens/box-details](screens/box-details/handoff.md#history-chart),
  [screens/glossary](screens/glossary/handoff.md#where-terms-are-marked).
