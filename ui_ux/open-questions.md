# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes. Closed questions are archived: Q1 to Q5 in
[archive/2026-12-08-style-choice/](archive/2026-12-08-style-choice/README.md),
Q8 to Q17 in
[archive/2026-12-08-spec-answers/](archive/2026-12-08-spec-answers/README.md).

- **Q18 — notices as the engine words them (route to spec-writer).**
  The v0.1 engine's notice sentences carry raw values: amounts without
  "$" ("revenue 490.00"), box ids ("Restart of app…"), ISO instants,
  reason codes ("objective_failed:1"). The notices strip shows them as
  sent (screens/game/handoff.md, Notices Strip), so they read unlike
  every other figure on screen. Whether v0.2's server words notices for
  a player, and the create-game request's refusal codes (not in
  api.md; screens/briefing/handoff.md, Starting a Game: Create
  refused), are the spec's. Seen in specimens/alerts-and-notices.html
  and drawers-and-briefing.html.
- **Q19 — the map's line tag and box text at 1280 and in Projection.**
  "⊘ not monitored" is wider than `--map-col-gap` at compact and in
  Projection, runs under the boxes, and covers the line's dots at every
  width; the dots' order against it is unsaid. A box's progress row
  ("Restarting · up at 10:42:30 UTC") and a bold "⊘ no data" overflow
  the box at compact. See screens/game/handoff.md, Map (line, dots,
  box) and Gauge Values; specimens/map.html and game-screen.html. A
  design call is needed (a shorter tag, the tag beside the line, or a
  wider gap).
- **Q20 — the top bar and alert row in Projection.** At 1440 in
  Projection the bar does not fold and the title button keeps 0 to 50
  px; at 1280 the alert row wraps onto two lines. The fold's
  acceptance covers bp-min in the default display only
  (screens/game/handoff.md, Top Bar: Order and fit; Alert Strip).
  Seen in specimens/game-chrome.html.
- **Q21 — what Tier 2 must name.** The handoffs describe elements
  ui_common.css has no class for, and the specimens drew them with
  stand-ins: the notices strip's container, head and list; the top
  bar's right cluster, its no-wrap and truncation rules and the compact
  fold; the popovers' headings, rows and radios; the rail summary grid;
  `dl` specs and the glossary list; drawer and segment headings;
  objective words; `--text-sm` / `--text-lg` text; error and
  "Loading…" lines; table captions; tab heads' padding; a busy
  segmented control; the map box's inner geometry, selection and
  attention offsets. And the base reset the pages assume (Tailwind's
  preflight). Decide per element: a class here, or a named utility in
  the handoff. List from the specimens' `.spec-note`s.
- **Q22 — smaller handoff ambiguities the specimens found.** Each is
  marked with a `.spec-note` on its page: alerts fired in one tick
  (order); where a refusal sits in an alert row; "+n more firing"
  markup; several Acknowledge buttons with one accessible name; row
  times without "UTC" in the notices strip; the pinned "new notices"
  button over rows; the △ glyph meaning both a warning notice and an
  acknowledged alert; ‖ on held options (CSS comment, not drawn); a
  held option while reconnecting; the reason line's truncation width;
  the View menu's unchecked item alignment; the chart's y step rounding
  and gaps on money charts; the rule form's empty Condition and Value,
  its preview with only Value missing, Condition and Value side by side
  at rail width; the log table wrapping; the reconnecting hint in the
  Log view; Restart's hint while reconnecting; the dialog alert slot's
  Rules button; a delete refused as `no_such_game` with the dialog
  open; the result's numbered objectives in a flex list and its
  unresolved note; customers-table row headers; the opening's line
  breaks; the pages' banner slot (tree versus text); the compact page
  column; outcome wording with a second failure and with no words;
  the not-current accessible name; a box with no granted metric; dot
  speed when the map scales; an alert row's busy state (listed in
  ui_common.css, styled only on its button); the games table breaking
  a game id at its hyphen.
