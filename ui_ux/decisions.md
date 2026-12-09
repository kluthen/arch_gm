# Decisions

Append-only. Each entry: the ruling, why when it isn't obvious, the
question it closes, and where the design now states it. IDs come from
`doc-ids next ux D`; look an entry up by its ID, never read the log
whole. Cross-tree references are qualified (`spec D94`, `ux Q1`).

Decisions D2 to D27 were made by ux-writer under the owner's delegation
of v0.2's preparation (2026-12-08), without interrupting the owner; each
is listed for the owner's end review in
[specs/versions/v0.2/review.md](../specs/versions/v0.2/review.md).

- **D1 (2026-12-08): style direction A, Control Room.** The owner's
  ruling. The explorations' recommendation (Service Lines with borrowed
  pieces) is not taken; ideas may be borrowed only where they fit inside
  A. The dark theme's projection risk is answered inside A (D2). Closes
  Q1. Now in: [strategy.md](strategy.md#mental-models),
  [ui_common.css](ui_common.css).

- **D2 (2026-12-08): projection answered by a dark Projection display
  mode.** Larger type and strokes, no tertiary grey, edges instead of
  near-black steps; a toggle on the game's top bar, remembered per
  browser; `prefers-contrast: more` gets its inks. Under ambient light
  the contrast ratio is polarity-neutral; what projectors lose is small
  text and fine grey steps. Rejected: the light "day shift" theme as the
  answer (reopens the direction); kept as the fallback if the first
  classroom session shows Projection mode failing. Now in:
  [strategy.md](strategy.md#trade-off-analysis),
  [ui_common.css](ui_common.css) (1.13).

- **D3 (2026-12-08): ux Q2 to Q5 closed by the v0.2 spec.** Q2: the
  personas exist (settled v2). Q3: dots are decorative without
  monitoring, and every v0.2 line is unmonitored (spec §7.3). Q4: target
  and achieved speed both shown; run until bounded by month end or a
  chosen instant (spec §7.3); the control's design is D8, D27. Q5: the
  lifecycle is v0.1 §14.3; how an alert reaches the player is spec §7.4,
  designed in D7. Now in: [strategy.md](strategy.md),
  [motion.md](motion.md#decorative-dots).

- **D4 (2026-12-08): the game screen's layout.** Top bar; banners; the
  alert strip; then the map over a fixed notices strip on the left, and
  a rail on the right: a fixed summary (customers, MRR, cash with its
  overdraft, monthly cost), the objectives, then tabs Box, Costs,
  Customers, Alerts. Fits 1280×720 with the always-on figures above the
  fold. Now in: [strategy.md](strategy.md#trade-off-analysis),
  [screens/game/handoff.md](screens/game/handoff.md).

- **D5 (2026-12-08): gauges are neutral.** No UI threshold colours a
  gauge; it turns amber only while the player's own rule on that metric
  is firing. The min–max range is a whisker under the track. Now in:
  [ui_common.css](ui_common.css) (4.7),
  [strategy.md](strategy.md#trade-off-analysis).

- **D6 (2026-12-08): decorative dots.** Neutral colour, fixed tempo; they
  move only while the game runs, the tab is visible and motion is
  allowed; every line carries a "⊘ not monitored" tag. Now in:
  [motion.md](motion.md#decorative-dots).

- **D7 (2026-12-08): alerts and notices never look alike.** A firing,
  unacknowledged alert is a solid amber row in the alert strip under the
  top bar ("▲ ALERT" solid tag, Acknowledge); up to `--alert-rows-max`
  rows, then "+n more firing", which opens the Alerts tab. A notice is a
  row in the notices strip with an outlined severity chip (○ INFO,
  △ WARNING, ◆ CRITICAL). Now in: [ui_common.css](ui_common.css) (4.13,
  4.14), [screens/game/handoff.md](screens/game/handoff.md).

- **D8 (2026-12-08): the speed control.** The ladder as a segmented
  control plus "Run until"; held options stay focusable
  (`aria-disabled`) and open a popover naming the holding alerts, each
  with Acknowledge. The readout shows target and achieved; achieved is
  marked "behind" when under 90% of a ladder target for 2 s (a display
  rule, not a game rule). A reason line follows each drop to x1 and each
  bound reached. Now in:
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md),
  [screens/game/handoff.md](screens/game/handoff.md).

- **D9 (2026-12-08): resize is confirmed, restart is not.** The resize
  dialog shows current and chosen size side by side (specs, monthly
  price), the downtime sentence, initial focus on Cancel, and an alert
  slot; it computes no difference. Restart is one click with its
  downtime written under it: it is the incident response. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md).

- **D10 (2026-12-08): a box's share of the cost as two server
  figures.** "$15.00 of $80.00 a month" with a share bar; no percentage,
  since the UI computes no figure of its own. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md),
  [screens/costs/handoff.md](screens/costs/handoff.md).

- **D11 (2026-12-08): overlays never cover the top bar and the alert
  strip.** The briefing and the glossary are non-modal drawers over the
  map column; the resize dialog, the only modal, carries the firing
  alert inside it. Now in: [ui_common.css](ui_common.css) (4.15),
  [strategy.md](strategy.md#trade-off-analysis).

- **D12 (2026-12-08): leaving.** "Leave game" in the top bar, without
  confirmation (leaving is safe and resumable); any in-app move away
  from a game this tab plays sends leave first. Now in:
  [flows/leave-and-watch/handoff.md](flows/leave-and-watch/handoff.md).

- **D13 (2026-12-08): terms marked once per panel.** On headings and
  labels, not on every repeated figure; a "Terms" button opens the
  glossary drawer; tips follow WCAG 1.4.13. Every definition trigger is
  a tab stop, so marking every word would bury keyboard users. Now in:
  [screens/glossary/handoff.md](screens/glossary/handoff.md).

- **D14 (2026-12-08): no bundled web font.** System sans and monospace
  stacks. Now in: [ui_common.css](ui_common.css) (1.5).

- **D15 (2026-12-08): no single-key keyboard shortcuts in v0.2.** WCAG
  2.1.4 would require a way to turn them off, and the rule form takes
  typing. Now in: [strategy.md](strategy.md#trade-off-analysis).

- **D16 (2026-12-08): connection states.** A "Reconnecting" banner at
  once; controls that change the game wait (`aria-disabled`) until the
  state is re-read; shown data is marked not current after
  `--stale-after`. "Server unreachable" names the address, the next
  retry and "Retry now". A lease refused on reconnection, or a game
  found stopped, shows "Game left" and offers to join again. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md).

- **D17 (2026-12-08): home is one page.** The games list first when
  games exist, then the scenarios; the list refreshes every 5 s while
  visible; statuses in words, and a game held by a browser lease says a
  closed tab frees it within 30 seconds. Now in:
  [screens/home/handoff.md](screens/home/handoff.md).

- **D18 (2026-12-08): segments on the map open the Customers tab.**
  Players will click them; they are never selected (only boxes are). Now
  in: [screens/game/handoff.md](screens/game/handoff.md).

- **D19 (2026-12-08): history charts.** Own SVG; ranges 1 h, 6 h, 24 h
  (default) and 14 d; gaps hatched; the player's rule thresholds dashed;
  a keyboard cursor; a text summary with min, max, last and the no-data
  spells. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md).

- **D20 (2026-12-08): no box selected on entry.** Selecting a box opens
  the Box tab; Escape or a second click deselects. Now in:
  [flows/act-on-a-box/handoff.md](flows/act-on-a-box/handoff.md).

- **D21 (2026-12-08): the map's layout.** Columns in journey order, box
  size from tokens, scaled down to fit no lower than
  `--map-scale-min`; no pan or zoom in v0.2; arrow keys move between
  boxes. Now in: [screens/game/handoff.md](screens/game/handoff.md).

- **D22 (2026-12-08): the alert rule form.** Observable from the stream's
  `hello`, grouped by box and business; operators in words; "no data"
  for box metrics only; value with its unit; a proposed rule id the
  player may edit; a preview sentence with the raw condition; the server
  validates. Delete asks inline; acknowledge does not ask. Now in:
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md).

- **D23 (2026-12-08): the clock.** UTC date with weekday and time to the
  second; segment local times (two shown, then "+n"); the start and end
  dates with a thin progress line. The tab's title counts firing,
  unacknowledged alerts while in the background. Now in:
  [screens/game/handoff.md](screens/game/handoff.md).

- **D24 (2026-12-08): breakpoints.** compact (1280 to 1439 wide),
  standard, wide (1920 and up), and short (under 860 high). Now in:
  [ui_common.css](ui_common.css) (1.10).

- **D25 (2026-12-08): the notices strip.** Newest first; not a live
  region (it would flood a screen reader at speed), critical notices
  announced politely; collapsible to one line; a "new notices" button
  when scrolled. Now in: [screens/game/handoff.md](screens/game/handoff.md).

- **D26 (2026-12-08): the end of a game.** The result replaces the game
  screen; the final screen stays reachable read-only behind an "Ended"
  banner linking back; review from home opens the result. Now in:
  [flows/game-end/handoff.md](flows/game-end/handoff.md).

- **D27 (2026-12-08): run until.** A popover offering "the end of the
  month" (default) or "a chosen instant" (UTC date and time, before the
  game's end); when the bound is reached, the reason line says so. Now
  in: [flows/control-speed/handoff.md](flows/control-speed/handoff.md).

- **D28 (2026-12-08): the top bar fits 1280 by folding, not shrinking
  type.** The scenario title is the button that opens the briefing (no
  separate "Briefing" button); the clock's main line is `--text-lg`
  below wide; the speed readout takes two lines; at compact the product
  mark hides and "Terms" and "Projection" fold into a "View" menu;
  "Leave game" is always visible. Rejected: smaller type throughout,
  which projection cannot afford. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#top-bar).

- **D29 (2026-12-08): the summary figures are not buttons.** Their
  labels are terms (a term cannot sit inside a button), and the tabs
  just below are the way into each panel. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#rail).

- **D30 (2026-12-08): the rail's first tab.** A game opens on Alerts
  while it has no rule, otherwise on Customers; the tab shown is kept
  for the tab's session. A nudge towards the game's lesson that reveals
  nothing of any scenario. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#tab-switching).

- **D31 (2026-12-08): a map key under the map.** One line outside the
  SVG ("⊘ no data · ⊘ not monitored · ▲ firing · △ acknowledged")
  carries the map's term triggers, so no box or line adds a tab stop
  for a definition. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map),
  [screens/glossary/handoff.md](screens/glossary/handoff.md).

- **D32 (2026-12-08): the Box tab puts actions before reading.** Order:
  header, progress, gauges, actions, rules on this box, size and price,
  share, history. Restart must not need scrolling at 1280×720. The
  first listed size is preselected (the dialog is the safeguard); focus
  goes to the progress line on acceptance, back to "Review resize…" on
  refusal. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md).

- **D33 (2026-12-08): starting and reopening games.** A refused join
  after the create deletes the new game and says why; a join that gets
  no answer leaves it waiting in the list, said so. A running game this
  tab still holds a lease on offers "Return to the game", not "Watch".
  The result replaces the game screen in the browser history. An ended
  game opened with this tab's lease shows the result, without one the
  final screen. Now in:
  [flows/home-to-game/handoff.md](flows/home-to-game/handoff.md),
  [flows/game-end/handoff.md](flows/game-end/handoff.md).

- **D34 (2026-12-08): the Alerts tab's details.** Rules listed by id,
  never reordered by state; a one-line states key; a "Now: value" line
  in the form that never says whether the rule would fire; default
  conditions per kind of observable; the delete question worded by the
  alert's state; a "game word" note in tips for the lexicon's (game)
  terms. Now in:
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md),
  [screens/glossary/handoff.md](screens/glossary/handoff.md).

- **D35 (2026-12-08): connection timings.** The stream counts as
  stalled after 5 s without a message while the game runs; reconnection
  retries at 0, 1, 2, 4, 8 s, then every 10 s; leave waits at most 3 s
  before navigating (the lease covers a lost leave); the stream is read
  with `fetch` so a refusal's code is readable. A duplicated browser tab
  copies the lease and both play: accepted. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md),
  [flows/leave-and-watch/handoff.md](flows/leave-and-watch/handoff.md).

- **D36 (2026-12-08): one drawer at a time.** Opening the briefing
  drawer closes the glossary drawer and the reverse. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#layout-tree).

- **D37 (2026-12-08): one source for formats and wording.** The game
  screen's Formats section is the only definition of how times, amounts,
  speeds and percentages are written; the briefing's Objective Wording
  the only wording of objectives. Every other screen cites them. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#formats),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#objective-wording).

- **D38 (2026-12-08): the games list's statuses and order.** Chips
  "○ Waiting for its player", "● Being played", "● Ended · won",
  "◆ Ended · lost"; being played first, then waiting, then ended, the
  newest game id first in each. Now in:
  [screens/home/handoff.md](screens/home/handoff.md).

- **D39 (2026-12-08): the history chart's drawing rules.** Each pixel
  column draws its minutes' min–max, and a no-data minute keeps its
  hatch at any range; round axis steps; the text summary lists the five
  newest no-data spells; a displayed chart re-reads new minutes at most
  once a second. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart).

- **D40 (2026-12-08): segment counts refresh on customer notices.** The
  UI re-reads the state on each `customers_lost` and `customers_won`
  notice too, so a segment's count never disagrees with the total or
  its chart. Fixes the provisional design of Q13. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#stream-to-screen).

- **D41 (2026-12-08): an in-page control stops the dots.** A
  "Moving dots" toggle (`aria-pressed`, fixed label) in the map key,
  remembered per browser; its default follows the reduced-motion
  setting, and the player's choice wins. WCAG 2.2.2
  needs a way to stop decorative motion on the page, not only in the
  system's settings. Now in: [motion.md](motion.md#decorative-dots),
  [screens/game/handoff.md](screens/game/handoff.md#map).

- **D42 (2026-12-08): a hold that ends by the alert resolving.** The
  reason line keeps naming the alert and adds when it resolved ("x1
  since alert app-nodata fired at 03:00:00 UTC. It resolved at
  03:25:00 UTC."); the held explanation drops each alert as it resolves
  and closes when none holds. Reason lines come from `speed` and
  `alert` messages both. Now in:
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md).

- **D43 (2026-12-08): the screens decide which terms are shown.** The
  glossary's marking list follows what each screen shows; "run until"
  gets a visible home: the run-until popover's heading, a term. Now in:
  [screens/glossary/handoff.md](screens/glossary/handoff.md),
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md).

- **D44 (2026-12-08): one drawer pattern.** Both drawers are
  `role="dialog"` with `aria-modal="false"`, labelled by their heading.
  Now in: [screens/game/handoff.md](screens/game/handoff.md#layout-tree).

- **D45 (2026-12-08): the system's reduced motion beats the dots
  toggle.** While the system asks for reduced motion the dots never
  move and the toggle is unavailable; otherwise the stored choice
  applies, pressed by default. Replaces D41's "the player's choice
  wins", which master spec §10 rules out. Toggle buttons gain a visible
  pressed state. Now in: [motion.md](motion.md#decorative-dots),
  [screens/game/handoff.md](screens/game/handoff.md#map),
  [ui_common.css](ui_common.css) (4.1).

- **D46 (2026-12-08): a frame with no new sample leaves the gauge as it
  was.** Per spec D104, `samples` 0 repeats the latest sample and `null`
  means only "no data". Design call: such a frame keeps the gauge's
  range and gap mark from the last frame with samples, rather than
  collapsing the whisker to a tick for a tenth of a second. Closes ux
  Q8. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#gauge-values).

- **D47 (2026-12-08): the gap mark reads `nodata_minutes`.** Shown when
  the field is above 0 and the value is not `null` (spec D104). Closes ux
  Q9. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#gauge-values).

- **D48 (2026-12-08): which texts come worded.** As assumed (spec D104):
  notices and the briefing come worded, objectives, ledger entries and
  the result as codes and parameters the UI words; `speed` reasons are
  spec §8's closed list, one reason line each, `leave`, `lease_expired`
  and `shutdown` none. A release's line still takes its wording from
  the `alert` message, since `alert_released` does not say how. Closes ux
  Q10. Now in:
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md#reason-lines).

- **D49 (2026-12-08): progress from the action's own fields.** The
  progress line and bar read `{kind, started_tick, done_tick, size}`
  from the `action` message or the state; only the listing is re-read at
  the start, the state again at completion (new size and costs). Closes
  ux Q11. Now in:
  [flows/act-on-a-box/handoff.md](flows/act-on-a-box/handoff.md#progress-and-completion),
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content).

- **D50 (2026-12-08): the rules as the endpoint gives them.** Observed,
  since and `limit` from the rules endpoint; a listed rule is worded
  from `observable`, `op`, `value`, never by parsing `condition`; a
  refusal is placed by its `path`, a malformed id (`invalid_condition`,
  `path` `rule`) under Rule id with its own words. Closes ux Q12. Now in:
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md),
  [flows/connection/handoff.md](flows/connection/handoff.md#refusals-in-words).

- **D51 (2026-12-08): frames carry segments and objectives; journals
  re-read by index.** Segment counts and objective statuses follow the
  frames, so the state is re-read only on an action completed or a
  billing batch (replaces D40). Design call: the first connection reads
  each journal whole; later ones read from one tick before the last tick
  received (`since` is exclusive, and that tick may be partly received)
  and skip entries by `n`. Closes ux Q13. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#stream-to-screen),
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting).

- **D52 (2026-12-08): deleting, ordering, and a start someone else
  joined.** The API deletes a game being played (spec D104); the UI
  keeps its pre-delete read and accepts the narrow race. Games are
  ordered by `created`. Design call: a start whose join is refused
  `already_joined` keeps the game (it is theirs) and says it can be
  watched from the games list, staying on the briefing. Closes ux Q14.
  Now in: [screens/home/handoff.md](screens/home/handoff.md),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#starting-a-game).

- **D53 (2026-12-08): the in-game briefing from the game's state.** The
  drawer reads the scenario text from the state, so it has no loading
  or error of its own and never reads the scenarios listing. Closes ux
  Q15. Now in:
  [screens/briefing/handoff.md](screens/briefing/handoff.md#briefing-text).

- **D54 (2026-12-08): run until's bound is known to every tab.** The
  instant is RFC 3339 UTC; the UI's own check stays and a refusal with
  `path` `until` shows under the fields; the reason lines name the bound
  from `until`, so a watcher reads what the player reads; the held state
  follows the holding rule ids. Closes ux Q16. Now in:
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md).

- **D55 (2026-12-08): `no_such_game`, objectives from 0, total MRR.**
  Game not found is the code `no_such_game`; objective indexes count
  from 0 and show plus 1; every failure of the final tick is listed.
  Design call: the result's total MRR, at the start and the end, is two
  money stats beside the cash, the table keeping per-segment MRR. The
  games listing's reason is worded with the result's table. Closes ux
  Q17. Now in: [screens/result/handoff.md](screens/result/handoff.md),
  [flows/connection/handoff.md](flows/connection/handoff.md#refusals-in-words).

- **D56 (2026-12-08): journals re-read by tick, not by `n`.** On a
  reconnection each journal's read replaces the rows held from its first
  tick on, and a buffered journal message applies only after the read's
  last tick; reads hold whole ticks (v0.1's live loop). Replaces D51's
  skip by `n`: the stream's `alert` messages, which feed the alert log,
  carry no journal index. The alerts flow and the ledger point to this
  one rule. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting).

- **D57 (2026-12-08): what follows the frames, and what re-reads.** The
  Costs tab's unbilled hosting follows each frame's `unbilled`, not the
  costs block, now read only on an action completed or a billing batch;
  a resize's `action` message re-reads the state, so its new price shows
  from the tick it applies, for a watcher too. Now in:
  [screens/costs/handoff.md](screens/costs/handoff.md#components-and-content),
  [flows/act-on-a-box/handoff.md](flows/act-on-a-box/handoff.md#progress-and-completion).

- **D58 (2026-12-08): home words an ended game's objective from its own
  state.** Read once per ended game whose reason names an objective,
  kept for the page; the short form until then. No screen depends on
  the scenario file any more. A release line shows only when no rule
  holds the speed (the Held line names the ones left otherwise). Now
  in: [screens/home/handoff.md](screens/home/handoff.md),
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md#reason-lines).

- **D59 (2026-12-08): every stream message meets its read's cut-off.**
  The reads wait for the stream to be accepted; each read's cut-off
  holds for every message of the connection, not only the buffered ones:
  frames, `speed` and `action` at or after the state's tick (a read at
  tick n holds nothing of tick n), an `alert` after its rule's `since`,
  a journal message after its read's last tick; a failed journal sets
  its cut-off on Try again. Unbilled hosting takes the newer of frame
  and state. Also: the result shows "MRR at the start" only when the
  result gives that total (narrows D55). Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting),
  [screens/costs/handoff.md](screens/costs/handoff.md#components-and-content),
  [screens/result/handoff.md](screens/result/handoff.md#money).

- **D60 (2026-12-08): a retried read buffers like the first.** A failed
  journal or rules read applies its messages as they come; its Try
  again buffers that part's messages while in flight, then filters them
  by the cut-off it sets, so an in-flight message is never wiped. `hello`
  and `end` have no cut-off; an alert's cut-off compares ticks. A Game
  left whose state read finds the game ended opens the result. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting).

- **D61 (2026-12-08): each journal remembers where it is complete.** A
  journal's `since` comes from the last connection where its own read
  succeeded, so a failed read is made good by the next connection; a
  Try again in flight at a drop is abandoned. A refused lease whose
  state read finds the game ended opens the result, in the flow diagram
  and the routing rules too. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting),
  [flows/game-end/handoff.md](flows/game-end/handoff.md).

- **D62 (2026-12-08): no Try again while disconnected.** A failed
  part's Try again is unavailable while Reconnecting or Server
  unreachable; the next connection reads it anyway. Game-end's diagram
  and routing rules gain the reconnection route. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#connecting),
  [flows/game-end/handoff.md](flows/game-end/handoff.md#routing-rules).

- **D63 (2026-12-08): the screens disable a failed part's Try again
  too.** ux-critic round 6: D62's rule lived only in the connection
  flow, and the game screen still said read-only modes have nothing to
  disable. The game screen's Reconnecting mode and each tab holding a
  read part (actions, ledger, rules, log) now say it, in every mode;
  the alert rules tab keeps one hint, "Reconnecting…", in both
  connection states. A result reached by reconnection is read, with its
  Loading. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#controls-by-mode),
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#states),
  [screens/box-details/handoff.md](screens/box-details/handoff.md#states),
  [screens/costs/handoff.md](screens/costs/handoff.md#states),
  [flows/game-end/handoff.md](flows/game-end/handoff.md).

- **D64 (2026-12-08): round 7's notes: charts too, and the result's
  Loading.** ux-critic round 7 returned ALIGNED. Its notes applied: a
  history chart's Try again is disabled while disconnected, like a
  failed journal's; the result screen and game-end's reopening case say
  a result reached without an `end` message shows its Loading. Now in:
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart),
  [screens/result/handoff.md](screens/result/handoff.md#states),
  [flows/game-end/handoff.md](flows/game-end/handoff.md).

- **D65 (2026-12-08): the handoffs' examples are the first scenario's.**
  Drawing the specimens showed examples that the scenario contradicts:
  the title is "Ten customers, one server", the segment "Bakeries", vm-1's
  disk 40 GB (scenario-format §4). The alert strip and its announcement
  word a condition as the rules list does ("App server CPU has no
  data"); a glossary key's spaces become "-" in its definition's id.
  Now in: [screens/game/handoff.md](screens/game/handoff.md#alert-strip),
  [screens/box-details/handoff.md](screens/box-details/handoff.md#components-and-content),
  [screens/glossary/handoff.md](screens/glossary/handoff.md#layout-tree),
  and the examples of home, briefing, result, alert-rules and
  customers-and-cash.

- **D66 (2026-12-08): ui_common.css fixes found by the specimens.** A
  term keeps a caps label's case; a link drawn as a button has no
  underline and keeps its text colour on hover (a primary link went
  white on white); a button drawn as a link loses its button look; a
  select can be `aria-disabled`; an expanded button is raised;
  `[hidden]` beats a component's display; the inline confirmation, the
  dialog's alert slot and banner actions wrap or hold their labels;
  `.layout-game` never widens past the window. Now in:
  [ui_common.css](ui_common.css).

- **D67 (2026-12-08): what the specimens' review found in the design.**
  The segment chart's caption is "Customers in Bakeries"; a chart's
  error words its caption in lower case; the drawer is the game body's
  first child (the glossary's Tab order needs it) and the glossary
  filter a text filter; the button block lists its expanded state; a
  danger button keeps its crit edge on hover. Now in:
  [screens/customers-and-cash/handoff.md](screens/customers-and-cash/handoff.md#components-and-content),
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart),
  [screens/game/handoff.md](screens/game/handoff.md#layout-tree),
  [ui_common.css](ui_common.css).

- **D68 (2026-12-08): the owner approves v0.2's design calls.** Having
  reviewed the specimens, the owner said: "it is quite good. I saw no
  obvious defect as is. Of course it is still raw and limited, and as
  the game evolves the display will have to evolve as well. But for
  v0.2 it lays the groundwork quite well", then agreed that this counts
  as approval of the judgement calls (spec review.md X1 to X15, ux D2 to
  D55). Recorded for the spec in specs/versions/v0.2/review.md. Not yet
  frozen: `versions/v0.2/` waits for Q18 to close and for v0.2's build
  to start, after v0.1 concludes (the owner's ruling). Now in:
  [todo.md](todo.md).

- **D69 (2026-12-08): the line tag sits above the line; the box shows
  its action's word only.** The "⊘ not monitored" tag moves above the
  line's midpoint, clear of the line, its arrow and its dots, and
  `--map-col-gap` grows to hold it (120 default, 144 in Projection, 128
  wide). The map box's progress row keeps the action's word ("Restarting")
  over its bar: "up at" did not fit a compact or Projection box; it stays
  in the accessible name and the Box tab. A gauge's value column grows to
  its text. A box with no granted metric shows "⊘ not monitored". Dots
  are in the drawing's units. Closes Q19. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#map),
  [ui_common.css](ui_common.css) (1.9, 4.7, 5.1, 5.3),
  [motion.md](motion.md#decorative-dots).

- **D70 (2026-12-08): Projection folds the top bar up to wide; an alert
  row is always one line.** In Projection mode below wide the bar folds
  as at compact (mark hidden, View menu); the bar never wraps, the title
  gives way first down to `--topbar-title-min`, the reason line is cut
  at `--speed-reason-w` (28ch), and the bar's gap is `--space-4`, so the
  title keeps room at 1440. An alert row's condition takes what is left
  and is cut; a refusal is the row's second line. Held options lose the
  undrawn ‖ (it cost the bar 80 px): hatch and edge mark them. Checked
  in a headless browser at 1280 × 720 and 1440 × 900, both modes.
  Closes Q20. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#top-bar),
  [ui_common.css](ui_common.css) (4.2, 4.13, 4.18).

- **D71 (2026-12-08): ui_common.css names what the handoffs describe.**
  A base reset matching Tailwind's preflight (margins, heading sizes,
  list markers); utilities (`.text-*`, `.bold`, `.nowrap`, `.truncate`,
  `.pre-line`, `.list-numbered`); `.loading-line` and `.load-error`;
  `.stat-grid`, `.facts`, `.term-list`, `.tip-note`, row headers and
  captions of `.data-table`; the notices strip (`.notices*`); the top
  bar's parts and fold; popover parts and `.choice`; the sending speed
  control; `.chart-message`; the map node's geometry tokens; a chip
  keeps its width; `button.stat` removed (stats are figures). Each
  handoff names the class. Closes Q21. Now in:
  [ui_common.css](ui_common.css), and the handoffs.

- **D72 (2026-12-08): the game screen's small calls.** Same-tick alerts
  by rule id; "+n more firing" is a button in `div.alert-more`;
  Acknowledge, Rules and Delete names add the rule id; busy is the
  button's only; the notices head says "Game time, UTC"; the new-notices
  button floats opaque over the list; notice skeletons fill the row's
  columns; a held option while reconnecting keeps its marks and does
  nothing; sending shows "…" on the option sent; View's items share a
  mark slot; "Last known" sentences keep their range; △ stays for both
  warning and acknowledged, never without a word. Part of Q22. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#alert-strip),
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md#held).

- **D73 (2026-12-08): the rail tabs' small calls.** Rule form:
  Condition starts on "Choose…", Value with no unit; the preview asks
  for a value once the rest is chosen; Condition sits above Value at
  every width. Log: Time and Change never wrap, a long rule id may. The
  "Reconnecting…" hint sits under each view's heading, and under
  "Actions" in the Box tab, beside a control's own hint. The resize
  dialog's alert slot has no "Rules" and its "+n more" is text. Chart:
  the top is a multiple of a 1-2-5 step of at most a fifth of it;
  gaps run half a minute either side; labels left and under. Part of
  Q22. Now in:
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md#new-rule-form),
  [screens/box-details/handoff.md](screens/box-details/handoff.md#history-chart).

- **D74 (2026-12-08): the pages' small calls.** The banner slot is
  before `main`, full width; the page column keeps `--page-w` at compact;
  game id and game time never wrap; the opening keeps line breaks
  (`.pre-line`); a delete refused because the game is gone closes the
  dialog; objectives are numbered on every screen (`ol.list-numbered`,
  the row inside the li), the unresolved note under the words; row
  labels are `th scope="row"`; further failures by number only; with no
  words, the long form keeps its instant; the result's header stays in
  Error only; no running note while the drawer loads. Closes Q22. Now
  in: [screens/home/handoff.md](screens/home/handoff.md#layout-tree),
  [screens/result/handoff.md](screens/result/handoff.md#outcome-wording),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#in-game-drawer).

- **D75 (2026-12-08): ux-critic round 9's drift fixed.** The intents
  and strategy say why the map box shows only its action's word and why
  Projection folds the bar below wide; the bar's acceptance cites
  `bp-min`, `bp-standard` and `bp-wide` (checked at 1920 in Projection
  too); the held options' words are the strip row's "‖ Holds speed"
  wherever the reason line is hidden; the result's Error keeps a header
  only when the game's state was read, without the end instant; the
  dialog's "+n more firing" is text in `div.alert-more`; the pages'
  banner slot is a labelled region. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#top-bar),
  [screens/result/handoff.md](screens/result/handoff.md#states),
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md#held).

- **D76 (2026-12-08): the View menu is "while the bar is folded"
  everywhere.** ux-critic round 10 found three places still saying
  "compact only" for the View menu; they now follow the fold rule (at
  compact, and in Projection mode below wide). Now in:
  [screens/glossary/handoff.md](screens/glossary/handoff.md#glossary-drawer),
  [screens/game/handoff.md](screens/game/handoff.md#layout-tree).

- **D77 (2026-12-08): a game not found keeps the fold rule.** ux-critic
  round 11's one low finding: the Game not found state showed the
  product mark unconditionally; it now shows it only where the bar is
  not folded, as the Error state does, the way home being in the map
  region. Fixed after the third round, not re-validated. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#states).

- **D78 (2026-12-08): what the specimens' update found.** A drawer's
  body is `.drawer-body` (its `--space-4` padding had no class); a
  `.field-hint` inside a `.load-error` takes its own line under Try
  again (the ledger's "Reconnecting…"); the result's late "Loading…"
  sits once, above the outcome's skeleton. The specimens now draw the
  settled design (D69 to D77); they keep their Q18 notes. Now in:
  [ui_common.css](ui_common.css) (2, 4.15),
  [screens/glossary/handoff.md](screens/glossary/handoff.md#layout-tree),
  [screens/result/handoff.md](screens/result/handoff.md#states).

- **D79 (2026-12-09): the design keeps v0.1's codes and names** (spec
  D177, gate G12). A run-until instant refused is `invalid_params`
  (`path` `until`), a malformed rule id `invalid_params` (`path`
  `rule`), a create for a missing scenario `invalid_params` (`path`
  `scenario`), one that does not load `internal_error`; `invalid_speed`
  and `invalid_condition` keep only the speed and the condition. The
  speed reason is `alert`; `ended` gets its row. Run until no longer
  bounds the instant at the end: one past it runs to the end. Now in:
  [flows/connection/handoff.md](flows/connection/handoff.md#refusals-in-words),
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md#run-until),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#starting-a-game).

- **D80 (2026-12-09): no company name on home or the briefing** (spec
  D178). The "company · dates" line is the dates alone; the briefing
  text names the company. Now in:
  [screens/home/handoff.md](screens/home/handoff.md#components-and-content),
  [screens/briefing/handoff.md](screens/briefing/handoff.md#page).

- **D81 (2026-12-09): the UI words notices; `text` is the fallback**
  (closes Q18; spec D133, D177). One wording per v0.1 notice kind from
  its `fields`, in the screen's formats; an unknown kind, or fields the
  wording cannot use, shows the notice's `text`. The specimens still
  show the server's sentences. Now in:
  [screens/game/handoff.md](screens/game/handoff.md#notice-wording).

- **D82 (2026-12-09): v0.2's design frozen** (gate G6; the owner's
  approval, spec D132). The tier documents are copied to `versions/v0.2/`
  (`strategy.md`'s links out of `ui_ux/` re-pointed for the depth), with
  a README of the decisions worth keeping; the specimens moved there,
  their notices redrawn with the Notice Wording. The root stays as v0.2
  until the next version's design starts. Now in:
  [versions/v0.2/README.md](versions/v0.2/README.md).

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
