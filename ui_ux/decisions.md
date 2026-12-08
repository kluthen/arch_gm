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
