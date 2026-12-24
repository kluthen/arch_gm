# v0.6 pre-spec review: the design

Date: 2026-12-23, on `main` at 4ee5aff7. One of three reviews (product and
structure are beside this page). A review: nothing is designed or decided here.

## Summary

**Verdict: the direction holds, but the design is not ready to take v0.6.** Of
21 statements checked, 9 stand; 12 are contradicted, outdated, ambiguous or
only partly built. No document describes v0.6 as a whole.
1. **Going blind is not designed (U1).** "No data" looks the same whatever the
   reason, and an alert rule that loses its data reads "● RESOLVED" in the "all
   is well" colour. v0.6's own lesson, monitoring that fails, would show as good news.
2. **The map has no room left (U2).** Databases already use all three gauges the
   strategy allows. On the seven-box map, more gauges force scrolling (full
   form) or shrink each bar to 13–17 px (compact form).
3. **The plan for the moving dots contradicts itself (U3)** and rests on a
   figure v0.6 may not have: a line has no latency of its own before v0.8.
4. **New metrics would arrive badly worded (U5).** v0.5's disk usage already does.
5. **The rail and the top bar are full (U7),** so bought monitoring and the backup
   overview have no home. Before designing: spec answers S1–S7, then OQ1–OQ4.

## How this was checked

- **Verified by running:** a build of this commit, made outside the repository,
  played in Chromium on `api-gateway` (7 boxes, 3 segments, 1 third party),
  `power-cut` and `big-deal`. "+4 gauges" means I copied existing gauges into
  the running page to see how the layout reacts.
- **Verified by reading:** every file:line cited. Paths starting `components/`
  and bare `.ts` names are under `web/src/`.
- **Inferred:** marked so. **Not checked:** see the end.

## Findings

### Blocks the design

**U1. Nothing on screen says the player has gone blind.**
- Several situations end in the same hatch and "⊘ no data": the box is down,
  its site is unreachable, no minute has been sampled yet. At 00:00:02 of a new
  game every gauge says "no data", exactly as after a crash. v0.6 adds at least
  three more: a sensor just installed, a dead sensor, one no longer paid for
  (inferred).
- A threshold rule with no data counts as false (`specs/api.md:222`), so its
  alert resolves. The list then shows the teal "● RESOLVED" chip: only three
  states exist (`components/rail/AlertsTab.vue:342-346`). "⊘ no data" appears
  only in the small line under it.
- "No data" and "not monitored" share the glyph ⊘ (`components/map/MapKey.vue:65-66`)
  and one token, `--color-unknown` (`ui_ux/ui_common.css:119`).
- Limit to respect: v0.4 deliberately makes "unreachable" look like "dead".
  New states must not undo that.

**U2. The map cannot take more figures per box.**
- `strategy.md:614-616` allows three gauges a box. Databases already show three.
- Measured on `api-gateway`:

| Window | Opens as | Full form, today | Full form, +4 gauges | Compact, +4 gauges |
|---|---|---|---|---|
| 1366×768 | compact | scrolls | scrolls; 1097 high instead of 794 | bar 13 px wide, labels overlap |
| 1440×900 | full, at 0.78 | fits (the limit is 0.75) | scrolls | bar 15 px |
| 1920×1080 | full, at 0.99 | fits | scrolls | bar 17 px |

- Small maps have room: `power-cut` and `big-deal` still fit with +4.
- **What breaks first:** the full form at 1440×900, on a seven-box map.
- The Box tab holds 1,195–1,550 px of content in a 394 px window at 1366×768.
  Each new metric adds about 50 px of gauge and 150 px of chart.

**U3. The dots' future is contradictory.**
- `strategy.md:611-612` and `motion.md:75-77` promise density for rate, speed
  for latency, and colour for a hop over its threshold.
- In the Lanes view colour means whose traffic it is, never its health
  (`motion.md`, Lane dots; `screens/lanes/intent.md`, "Colour Is Identity").
- "Its threshold" has no owner. The strategy lets only the player's own rule
  turn a figure into a warning (`strategy.md:331`).
- Dots stop on the toggle and under reduced motion, and are hidden from screen
  readers. They can never be the only carrier of a figure.
- A line has no latency in v0.6: network delay arrives in v0.8
  (`specs/extension-points.md`, v0.8 row). What exists is the response time of
  the box called, or of a journey.
- The STABLE rule `rule_dots_decorative_until_monitored` says monitored dots
  *do* carry rate and latency, so a change needs the owner (OQ1).

**U4. What a reading belongs to is not decided** (spec O64). A line, a lane, a
journey, a box and a call each give a different screen. The map draws one line
for all calls between two boxes, and up to six strands of grouped lanes; the
Lanes panel has one row per journey. No reading can be placed until this is answered.

### Settle before the design

**U5. New observables arrive raw, and disk usage already does.**
- The handoff specifies "Main database: disk usage", in percent, in the box's
  group (`screens/alert-rules/handoff.md:357`). The built form offers
  `db-main-1.disk` under "Other", with no % and no "has no data" condition
  (`condition.ts:119`, `:181-184`, `:460`).
- The same handoff contradicts itself: its list of box metrics names only CPU
  and memory (`:313`).
- `screens/alert-rules/intent.md:57-60` counts on new sensors appearing "without
  a UI change". They would appear, unreadable to U1. The server should send each
  observable's label, unit, group and order.

**U6. Only percentages can be drawn as gauges.** `components/Gauge.vue:68,104`
clamps to 0–100; charts know percent, count and money
(`components/HistoryChart.vue:66`). Latency, rate and error rate have no unit
format, and latency has no natural "full". They need another component than a bar.

**U7. No free place for new screens.**
- **Rail:** its five tabs fill the 360 px at 1366×768; the strategy itself rules
  out a sixth (`strategy.md:326`).
- **Top bar:** at 1440×900 the title is cut to "Be…", and while an alert holds
  the speed, "Leave game" ends at 1,515 px, 75 px off screen. This is a defect today.
- **Homeless in v0.6:** the backup overview, what is installed and its cost, the
  shop for it, the capacity estimate. Silences and policies do fit the Alerts tab.
- **Fits as it is:** a recurring cost in Costs, whose Service fees table takes
  any labelled monthly line.

**U8. One failure would fire many alerts.** If monitoring dies, every "has no
data" rule fires together, up to 32. The strip shows two rows (one on windows
under 860 px high), then "+n more", and each alert is acknowledged alone. The
speed stays at x1 until the last one. "One alert" is the only case designed well.

**U9. Parts of the UI would ignore a new sensor.**
- Cloud storage's metrics are emptied in the client (`components/map/Box.vue:398`,
  `components/rail/box/context.ts:82`).
- The Box tab shows only `cpu`, `mem` and `disk`, while the map draws any metric
  under its raw name (`Box.vue:107`).
- The server already sends `monitored` per lane, but the panel, the line tags
  and the map's description always say "not monitored"
  (`components/map/LanesPanel.vue:241,280,311`; `components/map/Line.vue:149`;
  `messages.ts:357-365`).

**U10. Line tags are partly hidden today.** At 1440×900 in full form, four of
the seven tags visible on `api-gateway` are cut to "…monitored" by the box beside them.
The handoff's Tag place rule (`screens/game/handoff.md:1024`) allows it on short
runs. A figure in the same place would be unreadable.

**U11. The lanes' reading slot is too small for its planned content.** It is 183 px
wide at 1366×768, about 27 characters. The proposed author reading is 54
(`screens/lanes/handoff.md:230`). Journey names are already cut there ("Work on…").

**U12. The capacity estimate has no design material.** No slider or number-setting
component exists. "How many customers" also needs a scope (all, or per segment)
and a visible basis, or U1 will move it without understanding it.

**U13. v0.5's last design rounds were never validated.** D518 to D535 still await
`ux-critic` on four screens v0.6 extends (`ui_ux/todo.md:44-48`).

### Minor

- **U14.** On a storage bucket, "New rule on this box" opens a form with nothing
  chosen under Watch, yet a rule id "backups-1-cpu-above" (`AlertsTab.vue:381`).
- **U15.** The map orders gauges CPU, DISK, MEM; the handoff says CPU, MEM, DISK
  (`screens/game/handoff.md:777-779`). The likely cause is the server's
  alphabetical order, which would scatter v0.6's metrics too.
- **U16.** `api-gateway`'s objectives read "Objective: rpo_met" and "rto_met"
  (`objectives.ts:224`). No handoff words them.
- **U17.** The whole map still re-renders on every animation frame
  (`components/map/MapView.vue:753-755`, `:1028`). Fix before adding readings.
- **U18.** Grouping notices is still needed: a recorded saturated game loses
  customers 39 times in two days, up to 22 notices in one. At x10,000 a day
  lasts 8.6 s and the strip shows about five rows.

## Verdict on each v0.6 statement

| Statement | Where | Verdict |
|---|---|---|
| Dots: density, speed, colour | `strategy.md:611`, `:340`; `motion.md:75` | Contradicted (U3) |
| "Not monitored" marks only lines without a sensor | `strategy.md:613` | Stands; tags need a new place (U10) |
| At most three gauges, chosen by the player | `strategy.md:615` | Ambiguous: all three are used, and who chooses for what is unsaid (U2) |
| The rest move to the Box tab | `strategy.md:615` | Stands; the tab needs an order (U2) |
| Silences and policies join the Alerts tab | `strategy.md:616`; `alert-rules/intent.md:183` | Stands |
| Lanes' reading slots take the figures | `strategy.md:617`; `lanes/handoff.md:171` | Stands in place, too small (U11) |
| Strand width may carry the rate | `strategy.md:618` | Ambiguous: a strand is a group of lanes, not one (U4) |
| Notices need grouping | `strategy.md:621` | Stands (U18) |
| Alerting on backups | `strategy.md:623` | Partly outdated: notices already say a run failed or shipping stopped; the rule is what is new |
| The backup overview, outside the five tabs | `strategy.md:645`, `:457` | Stands; no home (U7) |
| Five tabs fit the rail | `strategy.md:326` | Stands; no room for a sixth (U7) |
| Neutral gauges; colour only from the player's rule | `strategy.md:331` | Stands; v0.6 must keep it |
| New sensors appear without a UI change | `alert-rules/intent.md:57` | Contradicted by the build (U5) |
| Disk usage worded in the rule form | `alert-rules/handoff.md:357` | Contradicted by the build (U5) |
| "No basic sensor reads object storage" | `box-details/handoff.md:249` | Built; outdated once one can (U9) |
| Omniscient readings | `lanes/handoff.md:224` | Proposed only; do not copy for the player (U11) |
| Hidden without monitoring, backups part | `box-details/handoff.md:910` | Stands until the spec names the sensors |
| "N/M" for not monitored; Apdex per segment | `style-control-room.md:47`, `:65` | Outdated: "not monitored" was chosen; Apdex is hidden |
| Three to a dozen boxes fit until v0.6 | `style-control-room.md:103` | Outdated: seven already need compact at 1366×768 |
| Dots are decorative until monitored | the atom; `specs/ui.md:131` | Built; its last sentence is OQ1 |
| The capacity estimate, "probably with a slider" | `docs/roadmap.md:422` | Ambiguous (U12) |

Suppliers, Offers and Costs say nothing of v0.6. Their patterns can be reused.

## States with no design

| Situation | Today's word | Covered? |
|---|---|---|
| Zero | "0%", an empty bar | Yes |
| No sensor covers it | "⊘ not monitored" | Yes, but its glyph is shared with "no data" |
| Installed, no reading yet | "⊘ no data" | No. "Not yet known" exists for signals and could extend |
| Was reading, has stopped | "⊘ no data" | Yes for one box; no for monitoring as a whole |
| Monitoring itself down | none | No |
| Sensor removed or unpaid, with past readings | none | No: gauge, chart history and rules |
| A rule whose figure has gone blind | "● RESOLVED" | No, and misleading (U1) |
| A rule silenced; a silence about to end | none | No |
| A policy that keeps the speed | "Holds speed at x1" is fixed text | No |
| Bought, being installed | "Action in progress" | Probably reusable |
| Partly monitored line or lane group | none | No |
| Estimate set, no longer supported by readings | none | No |

A chart has the same gap: time before a sensor was installed would be hatched as
"no data" (inferred), as if something had failed.

## Accessibility and keyboard

1. **Settle Q85 first** (Tab cycles inside every dialog). v0.6 will add dialogs,
   and today two cycle (resize, delete) and two do not (policy editor, restore).
2. **Then Q86** (focus is not pulled back once the player has moved). Buying,
   silencing and removing all have the same "button disappears" moment.
3. **Then Q84** (a prefilled name is selected on focus). It applies equally to
   the rule id. Low risk; it can wait for the first new form.

The recommendations in `ui_ux/open-questions.md` are sound for all three. Also:
- Lines cannot take focus. A reading placed only on a line is out of keyboard
  reach; the map's description must say it too.
- The description names every line. Figures changing ten times a second must not
  become a live announcement.
- Many alerts firing at once would each be announced (U8).
- A slider needs typed entry beside it, for precision and for projection.
- Lane hues are identity. State needs a glyph and a word, not a fourth meaning
  for colour.

## Fit to the personas

- **U1, the Learner.** Seeing must be a choice with a price, understood before
  paying. The policy editor's pattern, cost beside effect, fits. "Golden
  signals", "RED" and percentiles are jargon: lead with the question answered
  ("How long do customers wait?"), then teach the term. Going blind silently
  (U1) would feel unfair, which is U1's stated boundary.
- **U2, the Teacher-Author.** Projection has less room than the sizes measured
  here, and dot density will not read from the back of a room.
- **U3, the Curious Player.** Needs a visible reason to want monitoring. "⊘ not
  monitored" is the natural place to say what could fill it, without hinting
  that something is wrong.

## Process and order

**Spec answers needed first**
- **S1.** Which sensor reveals what, and of which thing (O64, U4).
- **S2.** How monitoring is bought, installed, removed and billed, and whether
  the hardware sensor joins it (O52).
- **S3.** Where monitoring runs, and what the player may know when it dies.
- **S4.** What a rule does when its figure stops or its sensor goes.
- **S5.** Which alerts stay free (O6); what a silence and a policy do to the
  hold at x1.
- **S6.** The estimate: scope, unit, basis, effect, how often it may change.
- **S7.** Whether the list of observables grows during a game (O45), and whether
  a debrief is in v0.6: the global review proposes one, the roadmap has none.

**Order**
1. Fix what v0.6 builds on: U5's disk wording, U10, U14 and U7's top bar. Rule
   on Q85, Q86 and Q84. Run `ux-critic` on D518–D535 (U13).
2. Master spec with S1–S7. Personas checked for v0.6.
3. Clear v0.5's and v0.5.2's change marks at the root, once.
4. Strategy first (states, trade-offs), with OQ1–OQ4 answered.
5. Tokens and components, then flows, then screens.
6. **Specimens for the owner's review, before any UI is built.**
7. `ux-critic`, then the build plan.

**Specimens to review, each in every state**
- A box, full and compact, with its chosen figures; the seven-box map at
  1366×768, 1440×900 and in Projection mode.
- One reading in each state of the table above, side by side.
- A line and a lane, monitored, partly monitored and not.
- A latency, a rate and an error figure, with their charts.
- An alert rule: resolved, firing, acknowledged, silenced, blind. The alert strip
  when monitoring dies.
- Choosing and buying monitoring, with its cost; the list of what is installed.
- The capacity estimate; the backup overview; grouped notices.

## Questions for the owner

**OQ1. Should the moving dots carry real measurements?**
Today they are decoration, and a recorded rule says they become real once a line
is monitored.
- (a) Everything, as planned: how many, how fast, what colour.
- (b) Only how many requests pass, with the figure always written as well.
- (c) Nothing: they stay decoration, and figures are written.
- *Recommended:* (b). Speed and colour are easily misread, and dots can be stopped.
- *Blocks:* the map and lanes. *Reversing:* cheap before the build, moderate
  after. (b) and (c) amend the rule.

**OQ2. Which figures does a box show on the map?**
- (a) Always processor, memory and disk; everything else in the side panel.
- (b) The player picks up to three, the same for every box.
- (c) The player picks up to three for each box.
- *Recommended:* (b). Boxes stay comparable, and choosing what to watch is part
  of the lesson.
- *Blocks:* the box and its compact form. *Reversing:* cheap from (a) to (b),
  moderate from (c).

**OQ3. When a figure goes missing, how much does the game say?**
- (a) "No data" in every case, as now.
- (b) It separates what the player can know: never monitored, no reading yet,
  was reading and stopped. Never the cause.
- (c) It also says that monitoring itself has failed.
- *Recommended:* (b), with a rule that lost its figure saying so instead of
  "resolved". The player works out the cause from everything going quiet together.
- *Blocks:* every reading, the alert list. *Reversing:* costly: it touches every
  screen, the glossary and the scenarios' difficulty.

**OQ4. Where do the backup overview and the monitoring setup live?**
- (a) Drawers sliding over the map, as Suppliers does. The top bar must first be
  reorganised to hold their buttons.
- (b) Views in the map's place, beside "Boxes" and "Lanes".
- (c) New tabs in the side panel, replacing or merging existing ones.
- *Recommended:* (b) for the overview, which is a wide table; (a) for the
  monitoring setup, so the map stays partly visible while choosing.
- *Blocks:* both screens and the top bar. *Reversing:* moderate; v0.8 also adds
  a map view.

**OQ5. When many alerts fire together, can the player acknowledge them all at once?**
- (a) No, one by one.
- (b) Yes, one button for all those firing.
- *Recommended:* (b), listing them first. Real tools offer it, and thirty clicks
  teach nothing.
- *Blocks:* the alert strip. *Reversing:* cheap.

**OQ6. How is the capacity estimate entered?**
- (a) A slider only.
- (b) A typed number, with a bar showing the measured peak beside it.
- (c) Both, tied together.
- *Recommended:* (b). It is precise, works by keyboard and shows what the claim
  rests on.
- *Blocks:* that one component. *Reversing:* cheap.

**OQ7. May Q85, Q86 and Q84 be applied as recommended?** They are the three
keyboard points left from v0.5.
- (a) Yes, all three, now. (b) Wait for v0.5's end review.
- *Recommended:* (a). *Blocks:* every new dialog. *Reversing:* cheap.

## Proposed corrections (none applied)

| File and line | Correction |
|---|---|
| `ui_ux/strategy.md:611-612`, `:340-341`; `ui_ux/motion.md:75-77` | Follow OQ1; drop "a line's latency" and name whose threshold |
| `ui_ux/strategy.md:614-616` | Say three are already in use on a database; follow OQ2 |
| `ui_ux/strategy.md:623-628` | Say which backup events are already notices |
| `ui_ux/screens/alert-rules/handoff.md:313` | Add `<box>.disk` to the box metrics, as line 357 has it |
| `ui_ux/screens/alert-rules/intent.md:57-60` | Drop "without a UI change", or require labels from the server |
| `ui_ux/screens/box-details/handoff.md:459` | Say what the button does on a box with no metric (U14) |
| `ui_ux/screens/game/handoff.md:1024` | A tag never stands under a box (U10) |
| `ui_ux/screens/game/handoff.md:299` | The top bar must also fit while the speed is held (U7) |
| `ui_ux/screens/briefing/`, `screens/game/` | Word `rpo_met` and `rto_met` (U16) |
| `ui_ux/screens/glossary/handoff.md:237` | "In this version no line is monitored" goes when v0.6 ships |
| `ui_ux/screens/glossary/handoff.md:238` | "They never change the speed": an offer's arrival does (spec D219) |
| `ui_ux/todo.md:49-55` | ISS-007 now waits for v0.7.2 (owner, 2026-12-22) |
| `docs/lexicon.md:161` | "In v0.2 every line…" to be updated with v0.6 |

Code to match the existing design: U5 (`condition.ts`), U14, U15.

## Notes for the other reviews

**For spec-writer**
- S1–S7 above. S4 is the most urgent: "no data counts as false" is right for one
  crashed box and misleading for dead monitoring.
- The roadmap's "what is not monitored is not shown" differs from the screen,
  which shows it, marked "not monitored". Keep the screen's reading.
- `specs/personas.md` was last checked for v0.4.
- The lexicon lacks golden signals, RED, percentile, headroom and "dead sensor".

**For architect**
- The UI needs, per observable, its label, unit, group, order and whether it can
  have no data (U5, U15).
- One `monitored` flag per lane cannot say which figures are granted (U9).
- Absent, not yet read and stopped readings must be distinct in the view for
  OQ3 (b). Today it has a missing key or an empty value.
- The list of observables is sent once, at connection.
- Which notices refresh which screens is still a hand-kept list
  (`stores/game.ts:152-218`); v0.6 adds kinds to it.

## Not checked

Projection mode, Firefox, a screen reader, and maps above seven boxes (the cap is
64). Nothing was timed for U17. U8 was seen with five rules firing, not 32.
