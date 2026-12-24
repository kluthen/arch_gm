# Game screen: handoff

> **Changes since v0.5**
> - *New:* a third view of the map region, Observability, and its badge ([Map](#map): View switch; Observability badge; [Layout Tree](#layout-tree))
> - *New:* the warnings line ([Alert Strip](#alert-strip): Warnings line)
> - *Changed:* the strip's rows are critical alerts; "Graph" replaces "Rules" ([Alert Strip](#alert-strip): Alert row; Tag; Observed; Actions; More firing; Announcement; Tab title)
> - *Changed:* a box on the map shows its pinned figures, and warnings ([Map](#map): Gauges; Alert glyph; Map key; Compact form; Box attributes; Box accessible name; Encrypted row; No hardware hint)
> - *Changed:* four rail tabs; what opens what ([Rail](#rail): Tab bar; [Tab Switching](#tab-switching): Links open the window; Initial tab)
> - *Changed:* a gauge's states ([Gauge Values](#gauge-values): No data; No reading yet; No requests; Not monitored gauge; Not a share; In the compact form; Held value; Gap in span; Alert; No-data alert)
> - *Changed:* the bar is folded below wide in every game ([Top Bar](#top-bar): Folded; [Responsive Behavior](#responsive-behavior): Standard); the tag never stands under a box ([Map](#map): Tag place)
> - *New:* a line between two boxes no call uses ([Map](#map): Line no call uses)
> - *Changed:* restore notices and formats, corrected ([Notice Wording](#notice-wording): action_failed; restore_started; restore_failed; restore_resumed; [Formats](#formats): Percentage; Duration of a request; Rate; Expected end; Duration)
> - *Changed:* the modes and keyboard follow ([Controls by Mode](#controls-by-mode); [Focus and Keyboard](#focus-and-keyboard): Switches from the rail and strip; Map bar keys)
> - *Changed:* words that follow from the above ([Game screen: handoff](#game-screen-handoff); [Stream to Screen](#stream-to-screen): Alert message; Speed message; [Alert Strip](#alert-strip): Warnings and the strip's height; [States](#states): No reading yet; Held or not; Not monitored; Background tab; [Top Bar](#top-bar): Acceptance; [Map](#map): Rebuilding; [Controls by Mode](#controls-by-mode); [Without a Game](#without-a-game); [Focus and Keyboard](#focus-and-keyboard): After acknowledging; [Responsive Behavior](#responsive-behavior): Short)
> - *Removed:* the [Alerts tab and its badge](../../versions/v0.5/screens/game/handoff.md#rail); the strip's ["Rules" button](../../versions/v0.5/screens/game/handoff.md#alert-strip)

The game screen at `/games/{id}`: the top bar, the banners, the alert
strip, the map over the notices strip, and the rail's frame. The map's Lanes view is specified in its own screen,
[screens/lanes](../lanes/handoff.md).

Examples of what v0.5 adds use the owner's worked
example, extended: the segments "Bakeries" and "Accounting firms" call
`api-gateway-1` ("API gateway"), which calls `db-auth-1` ("Auth
database") and then `service-a-1`, `service-b-1` or `service-c-1`
("Service A", "B", "C"), each calling `db-main-1` ("Main database");
`service-a-1` calls back to `api-gateway-1` in one journey (a circular
dependency); the third party "Payment provider" sends inbound events
to `api-gateway-1`; a nightly internal workload "Nightly export" reads
`db-main-1`; `backups-1` ("Backups") is cloud object storage serving
the static files of the journey "Catalogue images".

The rail's
tab panels are specified in their own screens: `screens/box-details`
(Box), `screens/site` (Site, the first tab while a site is selected),
`screens/costs` (Costs), `screens/customers-and-cash`
(Customers), `screens/offers` (Offers). **[v0.6 changed]** The map
region's Observability view is
[screens/observability](../observability/handoff.md), which holds the
alert rules. The drawers are specified
in `screens/briefing` ("In game" variant), `screens/glossary` and, in a
game with a supplier, `screens/suppliers`. The
flows that drive this screen are `flows/control-speed`,
`flows/leave-and-watch`, `flows/connection`, `flows/act-on-a-box`,
`flows/alerts`, `flows/watch-and-pin`, `flows/offers`, `flows/game-end` and, in a game with
sites, `flows/repair-hardware`. Why it is shaped this way:
[intent.md](intent.md).

Every visual value is a token or class of
[ui_common.css](../../ui_common.css); every string below is given
verbatim and goes into the message file. Example data is v0.1's first
scenario, "Ten customers, one server".

Examples of what v0.3 adds use its "two time zones"
shape, at the same clock (14:20 UTC): the segment "Bakeries"
(self-serve, UTC+01:00, 10 customers) and the segment "Accounting
firms" (contract, UTC+10:00), with the account "Acme & Co" (120 users,
$12,000.00 a year, quarterly, net 60) and the offer "Hartley Group
wants a pilot" (business, 400 users, $36,000.00 a year, answer within
3 days).

Examples of what v0.4 adds use a game with two sites
at the same clock (14:20 UTC): "The office" (office, UTC+01:00, so
15:20 local) holding `app` ("App server", a RAID 1 of two disks, two
power supplies) with a switch, one internet line and a UPS; and
"Hartley incubator" (shared premises, UTC+01:00) holding `db`
("Database") behind the landlord's switch and line.

## Layout Tree

```
div.layout-game                                  (whole viewport)
  header.layout-game-topbar.topbar               region "topbar"
    a.brand.topbar-unfolded  product mark "arch_gm" (link to /; hidden while folded)
    h1                     holds the title button
      button.topbar-title  b title / span.data.ink-2.text-sm.topbar-detail game id; opens drawer-briefing
    div.clock              clock-main / clock-sub (local times) / clock-sub (dates) + .progress.progress-neutral
    div.topbar-speed       speed group: .seg-control (x1 … x10,000, Run until) + readout column
      div                  .speed-readout (two lines: target / achieved) / .speed-reason.topbar-detail
    div.topbar-actions     Suppliers (with a supplier only), Terms, Projection (.topbar-unfolded)
                           · View (.topbar-folded) · Leave game
  div.layout-game-banners                         region "banners" (0 to 2 .banner)
  section.layout-game-alerts.alert-strip          region "alert-strip" (absent when no row)
    div.alert-row × up to --alert-rows-max
    div.alert-more         holds the "+n more critical" button
    div.warnings-line      the warning alerts, on one line (v0.6 new)
    div.visually-hidden    polite live region (firing alerts)
  div.layout-game-body
    div.drawer             first child: drawer-briefing, drawer-glossary or drawer-suppliers
                           (drawer-suppliers in a game with a supplier; one at a time, over the stage;
                           role=dialog, aria-modal=false, aria-labelledby its heading)
    main.layout-stage                             region "stage"
      section              region "map"   (a row: div.lanes-panel in the
                           Lanes view only (screens/lanes), then div.map-scroller holding the svg;
                           in the Observability view, section.obs alone (screens/observability; v0.6 new))
        button.location-chip  (a game with sites only: where the player is,
                           over the drawing's top left, beside the lanes panel in the
                           Lanes view; a plain span when it names no site)
        svg.map-canvas     (first, behind everything, the frames, none in a
                           game without sites:
                           g.map-site[data-site] per site, holding
                             rect.map-site            the frame (takes no pointer)
                             g.map-site-hit           the head's button (role=button,
                                                      aria-pressed, aria-label; data-selected,
                                                      data-stale), holding the shapes only:
                               rect.map-focus         around the whole frame (no pointer)
                               path.map-select        brackets around the whole frame (no pointer)
                               rect.map-site-head     the head band: the hit area
                             g aria-hidden            the head's words, after the button, its
                                                      sibling (pointer-events none):
                                                      text.map-site-kind, text.map-site-here,
                                                      text.map-site-name, text.map-site-sub,
                                                      text.map-power, text.map-gear × n
                           g.map-site[data-kind="cloud"] holding rect.map-site and a
                           g aria-hidden with its text.map-site-kind only)
                           segments (g.map-segment-hit, then their words),
                           third parties (g.map-third-party-node, not a button),
                           lines (routed through waypoints; back lines last),
                           in the Lanes view strands instead (screens/lanes),
                           boxes (g[data-box]: g.map-box-hit, then the box's words;
                           data-form="compact" in the compact form)
                           (segments, then third parties, stacked in the first column;
                           boxes one column per call depth; segments calling one box fan in)
        div.map-bar        map-key: p.map-bar-legend (the map's glyphs and their
                           terms) · div.map-bar-controls: view switch "Boxes | Lanes | Observability" (v0.6 changed),
                           box form "Full | Compact" (Boxes view), dots toggle
                           (.btn .btn-quiet .btn-sm, aria-pressed)
      section.notices      region "notices-strip"
        div.notices-head   h2.caps "Notices" · span.text-sm.ink-2 "Game time, UTC" · Collapse
        div.notices-body
          ol.notices-list  .notice-row, newest first
          button.btn.btn-sm.notices-new   "↑ 3 new notices" (only while new rows wait above)
    aside.layout-rail                             region "rail"
      section rail-summary     .panel > div.stat-grid of 4 div.stat
      section rail-objectives  .panel: head "Objectives" + ol.stack.list-numbered.rail-objectives-list
                               of objectives (scrolls past --rail-objectives-max-h)
      div.tabs                 rail-tabs: Box · Costs · Customers · Offers (v0.6 changed)
                               (the first reads "Site" while a site is selected)
      div.layout-rail-scroll   the selected tab's panel (sibling screens)
    div.popover            run-until popover, held explanation (anchored to the speed group);
                           the View menu (anchored to its button, only while the bar is folded)
```

- **Region names.** The regions are named exactly `topbar`, `banners`,
  `alert-strip`, `stage` (the `map` over the `notices-strip`) and `rail`
  (`rail-summary`, `rail-objectives`, `rail-tabs`); other documents cite
  them by these names. In the DOM they are `data-region` attributes.
- **Landmarks and headings.** The top bar is the page's `header`; the
  stage is `main`; the rail is an `aside` labelled "Business and
  details". The `h1` holding the title button is the page's only `h1`. The map, the
  notices strip, the summary and the objectives each have an `h2`: "Map"
  and "Business" are `.visually-hidden`; "Notices" and "Objectives" are
  visible.
- **Scrolling.** The page never scrolls at or above `bp-min`. Only the
  notices list, the rail's tab panel (`.layout-rail-scroll`) and, when
  it cannot fit at `--map-scale-min`, the map region scroll.
- **Drawers.** A drawer opens inside `.layout-game-body`, over the stage
  and never over the top bar or the alert strip (`--z-drawer` is below
  both). There are three: `drawer-briefing`, `drawer-glossary` and, in
  a game with a supplier, `drawer-suppliers`. Only one drawer is open
  at a time: opening one closes the one that was open. All follow one
  pattern: a `div.drawer` with `role="dialog"`,
  `aria-modal="false"` and `aria-labelledby` its heading; non-modal, so
  the rest of the screen stays usable while it is open
  (`screens/briefing`, In-game Drawer; `screens/glossary`, Glossary
  Drawer; [screens/suppliers](../suppliers/handoff.md#layout-tree),
  Layout Tree: One drawer at a time).

## Components and Content

### Top Bar

- **Product mark.** `a.brand.topbar-unfolded` linking to `/`, holding
  "arch_gm". Hidden while the bar is folded (Order and fit, below).
  While this tab plays the game,
  following it sends leave first (`flows/leave-and-watch`, Leaving), and
  its accessible name is "arch_gm, games list. Leaves the game."; in
  every other mode it is "arch_gm, games list".
- **Title button.** The scenario title is the button that opens the
  briefing: an `h1` holding `button.topbar-title`, which shows the
  scenario's title in a `b` ("Ten customers, one server") and under it the game id
  in a `span.data.ink-2.text-sm.topbar-detail` ("first-server-1"). It
  has the hover and `:focus-visible` treatment of `.btn-quiet`, with the
  title kept in ink-1.
  - **Opens the briefing.** Pressing it opens `drawer-briefing`, or
    closes it when open; it has `aria-expanded` and `aria-controls` the
    briefing drawer. There is no other briefing button on the top bar;
    the game-started notice's "Read the briefing" also opens the drawer
    ([Notices Strip](#notices-strip): Notice row).
  - **Accessible text.** Its accessible name is the title and the game
    id, "Ten customers, one server, game first-server-1", whether or not the game id
    line is shown; its accessible description is "Opens the briefing."
  - **Truncation.** The title and the game id truncate with an
    ellipsis, never below `--topbar-title-min`; the full text stays in
    the accessible name.
- **Clock.** `.clock`, three lines, with no tween on any figure:
  - **Main line.** `.clock-main`: the game instant, "Tue 2027-01-12 ·
    14:20:05 UTC" ([Formats](#formats): Game instant). It is set at
    `--text-lg` below `bp-wide` and at `--text-xl` at wide, where the
    bar is taller to hold it (`--topbar-h` at wide).
  - **Local times.** `.clock-sub`: each segment's local time from its
    UTC offset, "Bakeries 15:20 (UTC+01:00)", two segments at
    most, separated by " · ", then "+n" (`.data`) for the others, in the
    segments' order in the player view. The "+n" is a button
    (`.btn .btn-quiet .clock-more`, set in the line's own type so the
    line keeps its height; its hit area is still `--hit-min` square)
    whose accessible name starts with its visible text, then lists every
    hidden segment's local time, as the line writes it, several joined
    by ", ": with the example's two segments in Projection mode below
    wide, where the line keeps one, "+1, other segments' local times:
    Accounting firms 00:20 (UTC+10:00)". Its tip (`.tip`, opened like a term tip) shows them
    one per line, for sight only (`aria-hidden="true"`): the button has
    no accessible description, since its name already says them.
  - **Dates.** `.clock-sub`: "Mon 2027-01-04 → Mon 2027-02-15", the
    game's start and end dates, with a `.progress .progress-neutral`
    line under it whose `.progress-fill` runs from start to end as the
    game time moves.
  - **Accessible text.** The clock is a `role="group"` labelled "Game
    clock"; it is not a live region (it changes ten times a second).
- **Speed control.** `.seg-control` (`role="group"`, labelled "Speed")
  holding six `.seg-option` buttons: "x1", "x10", "x100", "x1000",
  "x10,000", "Run until". The option of the current target has
  `aria-pressed="true"` ("Run until" while the target is run until).
  "Run until" has `aria-haspopup="dialog"` and `aria-expanded`. What
  each option does, held options and the popovers:
  `flows/control-speed`.
- **Speed readout.** `.speed-readout`, the first two lines of the column
  to the right of the control: "target x100" over "achieved x100". The
  word "achieved" is a `.term` (the glossary's "speed"). Run until reads
  "target run until" over "achieved x41,200". When the achieved speed is
  behind (`flows/control-speed`, Target and Achieved), the readout has
  `data-behind="true"` and the second line, in `.speed-achieved`, reads
  "achieved x612 · behind". With the game's status `stopped` it reads
  "clock stopped" on one line.
- **Speed reason.** `.speed-reason.topbar-detail`, the column's last
  line: the latest reason line (`flows/control-speed`, Reason Lines), or
  empty. It is cut with an ellipsis at `--speed-reason-w`; its full text
  is the speed group's accessible description (`aria-describedby`) and
  shows in a `.tip` on hover or focus of the readout column. A refusal of a speed change
  replaces it with a `.field-error` line until the next speed change.
  In Projection mode below wide the reason line is not shown
  ([Responsive Behavior](#responsive-behavior): Projection mode), but a
  refusal still is: the `.field-error` line takes the reason line's
  place until the next speed change.
- **Suppliers button.** `.btn .btn-sm .topbar-unfolded`
  "Suppliers", with `aria-expanded` reflecting the drawer and
  `aria-controls="drawer-suppliers"`; toggles `drawer-suppliers`
  ([screens/suppliers](../suppliers/handoff.md#opening-the-drawer):
  Suppliers button). Present only while the player view gives at least
  one supplier; absent, never disabled, otherwise, and absent in every
  game without one. It reads only, so it is present in every mode.
  Replaced by the View menu while the bar is folded.
- **Terms button.** `.btn .btn-quiet .topbar-unfolded` "Terms",
  `aria-expanded` and `aria-controls` the glossary drawer; toggles
  `drawer-glossary`. Replaced by the View menu while the bar is folded.
- **Projection toggle.** `.btn .btn-sm .topbar-unfolded` "Projection", with
  `aria-pressed`. Pressing it sets `data-display="projection"` on
  `<html>` (unpressing removes it) and stores the choice in
  `localStorage` under `archgm.display` (`projection` or `default`). The
  app applies the stored value on every page at load, before the first
  paint; the toggle itself is only on this top bar. Replaced by the
  View menu while the bar is folded.
- **View menu.** While the bar is folded, "Suppliers"
  (when present), "Terms" and "Projection" fold
  into one `.btn .btn-sm .topbar-folded` "View", with
  `aria-haspopup="menu"` and `aria-expanded`. It opens a `.popover` with
  `role="menu"`, anchored under the button, holding two `.menu-item`s,
  three in a game with a supplier, in the bar's order
  (their labels aligned on the same mark slot):
  - **Suppliers item.** `role="menuitem"` "Suppliers",
    present only while the Suppliers button would be: closes the menu
    and opens `drawer-suppliers` (or closes it when open).
  - **Terms item.** `role="menuitem"` "Terms": closes the menu and
    opens `drawer-glossary` (or closes it when open).
  - **Projection item.** `role="menuitemcheckbox"` "Projection display",
    `aria-checked` reflecting the display mode; activating it does what
    the Projection toggle does and closes the menu.
- **Leave game.** `.btn` "Leave game", with the accessible description
  "Stops the clock. The game resumes from the games list." shown in a
  `.tip` on hover or focus. No confirmation. What it sends:
  `flows/leave-and-watch`, Leaving.
- **Order and fit.** Left to right: product mark, title button, clock,
  `div.topbar-speed` (speed control, readout column), then
  `div.topbar-actions` pushed to the right edge: "Suppliers" (in a game
  with a supplier), "Terms", "Projection"
  and "Leave game" ("View" and "Leave game" while folded). The bar
  never wraps and fits by folding, never by type smaller than this
  section states: the title gives way first (down to
  `--topbar-title-min`), and the speed reason is cut at
  `--speed-reason-w`.
  - **[v0.6 changed]** **Folded.** Below wide, in every game and both
    display modes (with the held options and a reason line, the unfolded
    bar does not fit `bp-standard`): the
    product mark is hidden and "Suppliers", "Terms" and "Projection"
    become "View"
    (`.topbar-unfolded` / `.topbar-folded`, ui_common.css 4.18). The
    rules per range are in [Responsive Behavior](#responsive-behavior).
  - **Leave game stays.** "Leave game" is visible at every width and in
    both display modes.
  - **[v0.6 changed]** **Acceptance.** At `bp-min` (short), at `bp-standard` and at
    `bp-wide`, in the default and the Projection display modes, the
    speed free and held, the
    bar's content fits on one line without overlap, the title shows
    at least `--topbar-title-min`, and the clock's three lines and its
    progress line stay inside the bar's height (`--topbar-h`).

### Banners

The `banners` region holds at most two `.banner`s: a connection banner
(Reconnecting, Server unreachable or Game left) above a mode banner
(Watching, Waiting for its player or Ended). Each opens with its glyph
and a `.banner-lead` word; actions sit in `.banner-actions`. A banner
appears and disappears at once, without motion. The banners region is
a polite live region, so a banner's lead and text are read when it
appears.

- **Watching banner.** `.banner .banner-info`: "○" + lead "Watching."
  + "This game is being played elsewhere: from the command line, by an
  agent or in another tab. You see what its player sees; you cannot
  change anything." Action: "Back to games" (`.btn .btn-quiet
  .btn-sm`, to `/`). The lead's word "Watching" is a `.term` (the
  glossary's "watching").
- **Waiting banner.** `.banner .banner-info`, when the game has no
  player and has not ended: "○" + lead "Waiting for its player." +
  "Nobody is playing this game: its clock is stopped." When it follows
  the watched game's player leaving, the text is instead "Its player
  left. The clock is stopped; you can join the game and play it from
  here." Actions: "Join game" (`.btn .btn-primary .btn-sm`) and "Back to
  games" (`.btn .btn-quiet .btn-sm`). What Join game does:
  `flows/leave-and-watch`, Joining a Watched Game.
- **Ended banner.** `.banner .banner-ended`: "●" + lead "Ended: won." or
  "◆" + lead "Ended: lost." + "This is the game's final screen,
  read-only." Action: "See the result" (`.btn .btn-quiet .btn-sm`, to
  `/games/{id}/result`).
- **Reconnecting banner.** `.banner .banner-warn`: a `.spinner` (static
  "…" under reduced motion) + lead "Reconnecting." + "The connection to
  the server dropped." While this tab plays the game, it adds "The game
  keeps running on the server. If the connection is not back within 30
  seconds, the server leaves the game." Once the shown data is marked
  not current, it adds "What you see is from Tue 2027-01-12 · 14:20:05
  UTC." (the last game instant received). No action.
- **Unreachable banner.** `.banner .banner-crit`: "◆" + lead "Server
  unreachable." + "Cannot reach the server at 127.0.0.1:8765. Is the
  game server still running? Next try in 8 s." The address is the
  page's own host; the count is whole seconds, updated each second.
  During an attempt the last sentence reads "Trying again…". Action:
  "Retry now" (`.btn .btn-sm`).
- **Game left banner.** `.banner .banner-info`: "○" + lead "Game left."
  + "The game stopped without you leaving it: the server restarted, the
  connection was down for more than 30 seconds, or another client left
  it. Its clock is stopped where it was." Actions: "Join again" (`.btn
  .btn-primary .btn-sm`) and "Back to games" (`.btn .btn-quiet
  .btn-sm`).
- **Banner refusal.** A refusal of Join game or Join again shows as a
  `.field-error` line inside the banner, after its text, worded from
  `flows/connection` (Refusals in Words).

### Alert Strip

**[v0.6 changed]** The `alert-strip` region (`.alert-strip`), present only while a critical
alert is firing and unacknowledged, or a warning has something to say
([Alert Strip](#alert-strip): Warnings line). A critical alert that
resolved, or that the player acknowledged, leaves the strip at once.

- **[v0.6 changed]** **Alert row.** `.alert-row`, one per critical alert
  firing and unacknowledged,
  newest firing first (alerts that fired on the same tick by rule id,
  in code-point order, as the rules list sorts them), up to
  `--alert-rows-max` rows. Its content is one line at every width and in
  both display modes (a refusal adds a second line, below): every part
  keeps its width and the condition takes what is
  left, cut with an ellipsis (its full words stay in the DOM, and
  "Graph" leads to the whole rule). Its content, left to right,
  each part a direct child of the row:
  - **[v0.6 changed]** **Tag.** `.chip .chip-alert` "▲ CRITICAL".
  - **Rule id.** The rule id in `.data` at `--weight-bold`
    ("app-nodata").
  - **Condition.** A `span.alert-row-condition`: the condition in
    words, then the raw condition in a `span.alert-row-meta`: "App
    server CPU has no data (app.cpu=nodata)",
    "App server CPU is above 80% (app.cpu>80)", "There are fewer than
    9 customers (customers<9)", "Cash is below $100.00 (cash<100.00)".
    The wording is
    the rules list's (`screens/alert-rules`, Composing the Condition:
    Wording a listed rule).
  - **Observed.** In `.alert-row-meta`: "observed 92%", "observed 7",
    "observed $84.20", or, its figure stopped, "■ stopped", or, its
    monitoring cancelled, "⊘ not monitored". A rule on an
    average: "observed 96% on average". A hardware observable's
    value is followed by its word, as the rules list writes it
    (`screens/alert-rules`, Composing the Condition: Value words):
    "observed 1, degraded".
  - **Fired.** In `.alert-row-meta`: "fired 14:12:00 UTC", or "fired
    Mon 01-11 14:12:00 UTC" when it fired on an earlier game day
    ([Formats](#formats): Short time).
  - **Hold.** In `.alert-row-meta`: "‖ Holds speed at x1". On the
    first row only, "Holds" is a `.term` (the glossary's "held"); on
    the others it is plain text.
  - **[v0.6 changed]** **Actions.** In `.alert-row-actions`:
    "Acknowledge" (`.btn .btn-alert .btn-sm`) and "Graph" (`.btn
    .btn-quiet .btn-sm`), which opens the observability window on the
    figure's graph; on a figure without a graph (a hardware status, the
    outside check's answer, a backup's figure), it
    reads "Rule" and opens the rule in the Alerts section. Their
    accessible names add the rule id,
    "Acknowledge app-nodata" and "Graph for app-nodata" (`aria-label`),
    since two rows repeat the same words.
- **Acknowledge.** Sends `POST /v1/games/{id}/alerts/{rule}/ack`; the
  button has `aria-busy="true"` until the answer (the row itself is not
  marked). Accepted: the row
  leaves when the alert's `acknowledged` message arrives. Refused: a
  `.field-error` as the row's last child, which the row shows as its
  second line, worded from `flows/connection` (Refusals in Words). No
  confirmation (acknowledging is safe).
- **[v0.6 changed]** **More firing.** A `div.alert-more` holding one `.btn .btn-quiet
  .btn-sm`, "+1 more critical" or "+3 more critical", that opens the
  window's Alerts section, where they can be acknowledged together. Rows
  counted here have no attention animation.
- **[v0.6 new]** **Warnings line.** One `.warnings-line`, last in the
  strip, for every warning together, so that warnings move the layout
  once at most. What it says:
  - **One firing.** `.chip .chip-warning` "! WARNING ALERT", the rule id, the
    condition in words, the observed value, "fired …"; "Acknowledge"
    (`.btn .btn-sm`) and "Graph", or "Rule" on a figure without a graph,
    as an alert row's Actions.
  - **Several firing.** The chip "! 3 WARNING ALERTS", then their rule ids,
    newest first, cut with "+n more"; "See alerts" (`.btn .btn-quiet
    .btn-sm`, the window's Alerts section).
  - **Fired and gone.** None firing, but one fired and resolved since the
    player last dismissed the line: `data-state="passed"`, "! 1 warning alert
    fired and resolved since 14:12:00 UTC" with "See alerts" and
    "Dismiss" (`.btn .btn-quiet .btn-sm`). At x1000 a warning can come
    and go between two looks. It counts from when this browser tab first
    showed the game, or from the last dismissal, never the whole log. Not
    shown when Watching or Ended.
  - **Leaves.** Once every warning is acknowledged, deleted or, after
    resolving, dismissed. "See alerts" dismisses what has passed. What
    was dismissed is kept for the tab's session: a reload brings nothing
    back that was seen.
  - **Never.** It does not pulse, hold the speed, or say "Holds".
- **[v0.6 new]** **Warnings and the strip's height.** The critical rows
  keep `--alert-rows-max`; the line is over and above them.
- **Row attention.** A row for an alert that fires while this screen is
  open, received as a live `alert` message, enters with
  `data-new="true"` (slide, then `--attention-cycles` attention cycles,
  per [motion.md](../../motion.md), Alert Attention). A row learned
  from a read (on entry, after a reload or a reconnection) appears
  steady.
- **[v0.6 changed]** **Announcement.** A `.visually-hidden` polite live region in the strip
  reads, once per firing: "Critical alert app-nodata firing: App server CPU has
  no data. The speed is held at x1." It is not repeated on a reload
  or a reconnection. Several fired on the same tick are one sentence:
  "12 critical alerts firing: app-nodata, db-nodata, gw-nodata and 9 more.
  The speed is held at x1." A warning: "Warning alert app-cpu-above-80: App server CPU
  is above 80%.", when a rule joins the line, not each time it fires
  again while the line stands.
- **[v0.6 changed]** **Tab title.** While the page is hidden (`document.visibilityState`
  is `hidden`) and critical alerts are firing and unacknowledged, the document
  title is "(2) ▲ Ten customers, one server — arch_gm" (the count of firing,
  unacknowledged critical alerts, then the scenario title); warnings do not
  change it. Otherwise, and when
  the page becomes visible again, it is "Ten customers, one server — arch_gm". It
  never alternates or blinks.

### Map

The `map` region: one `svg.map-canvas` filling the region above the map
key, with the canvas's dot grid (`.map-grid-dot`, a dot every
`--space-6` across and down). It is a
`role="group"` labelled "Map", described by a `.visually-hidden` text
listing the lines.

- **Columns.** The segments form the first column,
  every segment the player view lists, in its order, stacked with
  `--map-row-gap` between them, then the third parties under them
  ([Map](#map): Third party). The boxes follow, one column per call
  depth, so the map still reads left to right in the order requests
  reach the boxes:
  - **Call depth.** A box's column is one more than the deepest column
    among the boxes and outside nodes that call it, counting only calls
    to a later column: a box the segments or third parties call
    directly is column 1, a box called only by column-1 boxes column 2,
    and so on. A back call does not count: one the engine orders
    against the boxes' order, which happens only inside a circular
    dependency ([Map](#map): Back line); so a cycle never moves a box.
    A box no call reaches (one only a workload starts at, or one
    nothing uses) stands in column 1.
  - **Vertical place.** Each column's stack is centred on the drawing's
    height (in a game with sites, on its band row's), as v0.2's
    columns are.
  - **Order in a column.** Boxes in one column stack with
    `--map-row-gap` between them, in the order of the mean row of
    their callers in the earlier columns; ties, and boxes with no
    caller, in the engine's order of the boxes (callers before callees,
    then first reached by the journeys, then the workloads, then the
    rest in scenario order), which the state lists the boxes in. One
    pass, left to right.
  - **Unchanged maps.** v0.1's map is still "Bakeries", then `app`,
    then `db`; the "two time zones" map "Bakeries" over "Accounting
    firms", then `app`: a chain gives one box per column, as before.
  - **Geometry.** Columns are `--map-col-gap` apart; every node is
    `--map-box-w` wide; the drawing has `--map-pad` around it. The
    layout depends only on the architecture and the sites, so a game
    always draws the same map, whatever happens in it.
- **Waypoints.** A line between two columns that are not
  side by side passes a waypoint in each column it crosses: an
  invisible slot `--map-waypoint-h` high in that column's stack, placed
  in the stack's order as a box would be, by the row of its line's
  earlier end (the later end is not placed yet in the one pass), and
  in that end's band row. The line runs through its waypoints with turns rounded by
  `--map-line-radius` (ui_common.css 5.6), so it never crosses a node.
- **Third party.** Each third party the player view lists
  is a node of the first column, under the last segment,
  `--map-group-gap` below it, in the view's order, `--map-row-gap`
  apart: a `g.map-third-party-node` holding `rect.map-third-party`
  (dotted, ui_common.css 5.5) and its words, `aria-hidden`: the
  `text.map-kind` "THIRD PARTY", the `text.map-name` its label
  ("Payment provider") and the `text.map-sub` "Inbound events". A line
  runs from it to each box its traffic enters by, as a segment's does,
  with its own arrow; third parties' lines never join the segments'
  fan-in. It is not a button and not a node of the map's keys: the
  player has no action on it, its lost events are hidden, and it has
  no tab. Its name is in the map's description
  ([Map](#map): Line description) and in the lanes panel.
- **[v0.6 changed]** **Map key.** `map-key`, the line under the map
  inside the `map` region, now a `div.map-bar` (ui_common.css 4.41):
  its legend, `p.map-bar-legend`, on the left, its controls,
  `div.map-bar-controls`, on the right. In the Boxes view the legend
  reads "■ stopped · ⊘ not monitored · ▲ critical · ! warning · △
  acknowledged",
  then, only while a box in the compact form shows one, " · ○ no reading
  yet" and " · – no requests",
  then, only on a map with a call back to an earlier column, " · ↺
  calls back". The words
  "stopped", "not monitored", "critical", "warning", "acknowledged" and "calls
  back" are each a `.term` (the glossary's "no data", "not
  monitored", "critical alert", "warning alert", "acknowledge", "circular
  dependency"); the
  glyphs and separators are not. In the Lanes view the legend is the
  strands' ([screens/lanes](../lanes/handoff.md#map-bar-in-the-lanes-view),
  Map Bar in the Lanes View). It is the map's only place for
  definitions: nothing inside the SVG is a term trigger. It shows
  whatever the map holds, from entry on. The controls, in order: the
  view switch, the box form (Boxes view only), the dots toggle (not in
  the Observability view). In the Observability view the legend's place
  is empty: the window writes its states in words.
  - **[v0.6 changed]** **View switch.** A `.view-switch .seg-control`
    labelled "View" (`aria-label`), options "Boxes", "Lanes" and
    "Observability",
    each a `.seg-option` with `aria-pressed`; "Boxes" is pressed on
    entry. Pressing "Lanes" shows the Lanes view
    ([screens/lanes](../lanes/handoff.md)); pressing "Observability"
    shows the observability window
    ([screens/observability](../observability/handoff.md)); pressing "Boxes" returns.
    The choice holds for the page, not stored: a reload opens on
    Boxes. It changes nothing in the game, so it is present in every
    mode.
  - **[v0.6 new]** **Observability badge.** The option carries, as the
    Offers tab carries its own: `.tab-badge .tab-badge-alert` "▲ 2" while
    critical alerts are firing and unacknowledged; else a plain
    `.tab-badge` "! 1" for warnings; else "△ 1" while every firing alert
    is acknowledged. While the game has no alert rule and can be changed,
    it reads "no alert set" in the plain badge. Its accessible name adds
    "2 critical alerts firing", "1 warning alert firing", "1 alert
    acknowledged" or "no alert set". One badge at a time; it appears and
    goes without motion.
  - **Box form.** In the Boxes view only: a
    `.view-switch .seg-control` labelled "Boxes" (`aria-label` "Box
    form"), options "Full" and "Compact" ([Map](#map): Compact form).
    On entry the pressed option is the form the fit chose
    ([Map](#map): Fit); the player's press holds for the page, not
    stored, and the fit no longer changes it. The Lanes view always
    draws compact boxes, so the control is absent there.
  - **Dots toggle.** At the line's end, `--space-2` after the last
    word, a `.btn .btn-quiet .btn-sm`
    with a fixed label, "Moving dots", and `aria-pressed` (`"true"`
    while the player's choice is that they move, `"false"` while the
    player has stopped them); a screen reader reads "Moving dots,
    toggle button, pressed". The pressed state follows
    the player's choice, not whether the dots move at that moment (they
    also stand still when the game is not running). The choice is
    stored in `localStorage` under `archgm.dots` (`moving` or
    `stopped`); with nothing stored, it is pressed. The system wins:
    while `prefers-reduced-motion: reduce` holds, the dots never move,
    and the toggle is unpressed and `aria-disabled="true"`, with the
    `.tip` "Dots stay still while your system asks for reduced
    motion.", which is also its accessible description
    (`aria-describedby`). The stored choice applies again when the system stops
    asking. It changes nothing in the game, so it is present in every
    mode, Watching and Ended included.
- **Fit.** The drawing sits in `div.map-scroller`
  (ui_common.css 5.9) and scales down uniformly to fit it, never below
  `--map-scale-min` and never above 1; centred when it fits.
  - **Form chosen by the fit.** On entry, and at each new layout
    (a segment appearing, a site opened) until the player presses a
    form, the map is drawn in its full form when that form fits at
    `--map-scale-min` or above, and in its compact form otherwise
    ([Map](#map): Compact form). A map of v0.4's size is always full.
  - **Pan.** When the drawing at `--map-scale-min` is still larger than
    the region, the scroller scrolls both ways, with its native
    scrollbars, and `data-pannable="true"`: a press and drag on the
    canvas, not on a node, pans it (`data-panning="true"` while
    dragging). The wheel and the trackpad scroll it as any scrolling
    area; Ctrl or pinch with the wheel is the browser's page zoom,
    never the map's.
  - **No zoom.** The map has no zoom of its own: its scale is the
    fit's, and the compact form is how a large map gets smaller.
  - **Into view.** Focus moving to a node out of view, a box selected
    from the rail, a notice's "Open box" or an alert's box scrolls the
    scroller so the node is in view, with the least movement
    ([motion.md](../../motion.md#never-animated): Panning).
- **Compact form.** Every box drawn as
  `g.map-box-hit[data-form="compact"]` (ui_common.css 5.7),
  `--map-box-w-compact` wide, columns `--map-col-gap-compact` apart
  and boxes `--map-row-gap-compact`; segments, third parties and frame
  heads keep their full form and width. A compact box holds its kind
  tag and alert glyph in its band, its label, and one mini gauge per
  pinned figure, without numbers for a share, its value alone for the
  others (**[v0.6 changed]**); cloud object storage shows none, and no
  mark. Its progress is a bar under the
  gauges; its array row's words and every number stay in its
  accessible name, which is the full box's, unchanged, and in the Box
  tab. In the compact form each line's tag is "⊘" alone (the
  gap does not hold the words), which the map key and the line
  description spell out. Selection, alerts, attention, busy and stale marks are the
  full box's.
  - **Compact fan-in.** Before the first box column, the
    gap is `--map-col-gap-compact` plus `--map-fan-x` for each trunk
    and each segment's own turned line, so trunks never touch.
  - **Room kept.** An idle compact box keeps its
    progress bar's room, so the layout never moves with a state.
- **Site frames.** In a game whose player view lists
  sites, every box on a site sits inside its site's frame, a
  `g.map-site` (`data-site` the site's id) whose `rect.map-site`
  encloses the boxes' columns with `--map-site-pad` around them and the
  head band (`--map-site-head-h`) across its top. A game without sites
  draws no frame: the map is v0.3's. The columns keep the journey's
  left-to-right order; a frame only encloses the columns its boxes
  stand in.
  - **Band rows.** From v0.5 a site's boxes may stand
    in any columns, and two sites may share a column. Frames are packed
    into band rows, top to bottom: each site, in the player view's
    order and the cloud last, goes into the first band row where no
    frame already there spans a column it spans, and otherwise opens a
    new band row under the last, `--map-site-gap` below it. In each
    column, the boxes are stacked by band row, then by the column's
    order ([Map](#map): Columns), so each frame is one rectangle and
    frames never overlap. A frame spans every column from its first
    box's to its last's, holding waypoints of other lines where it
    has no box. v0.4's maps keep their look: their two sites span
    columns apart, so they share one band row, side by side.
  Where a frame's edge falls between two columns, that frame's
  `--map-site-pad` is added outside the column, on top of the gap
  between the columns: two adjacent frames stand the full
  `--map-col-gap` apart, edge to edge, and the segment column stands
  `--map-col-gap` (`--map-col-gap-fan` with a fan-in) from the first
  frame's edge, so a line's stretch outside every frame holds its tag.
  `--map-site-gap` is only the space between stacked frames ([Map](#map):
  Site with no box). All frames of one band row share one top edge, so
  their boxes stay level with each other. Segments and third parties
  are never inside a frame. A game has at most four sites. Frames are drawn first, behind the lines and the
  nodes. The layout still depends only on the architecture and the
  sites, so a game always draws the same map.
- **Cloud frame.** In a game with sites, every box not
  on a site sits inside one `g.map-site[data-kind="cloud"]` frame,
  drawn as a site's, whose head holds only its kind tag, "CLOUD": no
  gear, no power, no local time, no "you are here". It is not a button,
  not focusable and never selected; its words are `aria-hidden` (each
  box's name says "in the cloud"). A game with sites and no cloud box
  draws no cloud frame.
- **Site with no box.** A site the player view lists
  that holds no box is a head-only frame (the head band and its pad,
  enclosing nothing), stacked under the last box column,
  `--map-site-gap` below what stands there, in the player view's site
  order. When the map draws no box, the head-only frames take a column
  of their own after the segments, from the drawing's top pad. It is a
  full head: everything in [Map](#map): Frame head applies.
- **Frame head.** The head band of a site's frame,
  and the frame's one pointer target. In the `g.map-site`, after
  `rect.map-site` (the frame, which takes no pointer), the button: a
  `g.map-site-hit`, `role="button"`, `aria-pressed` for selection, in
  the map's roving tabindex, holding in order `rect.map-focus` and
  `path.map-select` (the focus ring and the corner brackets, drawn
  around the whole frame, `--map-focus-offset` and `--map-select-offset`
  outside it, taking no pointer), `rect.map-site-head` (the head band,
  `--map-site-head-h` high across the frame's top, transparent: the
  hit area). The button holds the shapes only. After it, its sibling
  in the `g.map-site`, the head's words: a `g` with
  `aria-hidden="true"` and `pointer-events="none"` over the band, so a
  pointer on the words reaches the band under them. The words stay
  outside the button as the box's do ([Map](#map): Box): a button
  holding visible text must have that text in its accessible name
  (WCAG 2.5.3, Label in Name), and the head's name is worded for
  listening, not read off its four lines. The button's hooks reach the
  frame and the words from outside: hover draws the frame's stroke in
  `--color-ink-2`; `.map-focus` shows on `:focus-visible`;
  `data-selected="true"` shows `.map-select`; `data-stale="true"` on
  the button while the data is not current draws every word of the
  head in `--color-ink-2`, glyphs kept, through the sibling
  (ui_common.css 5.4). The words, in four lines, each cut with an
  ellipsis where it does not fit:
  - **Site kind.** Line 1, `text.map-site-kind`: the site's kind from
    the player view, `office` "OFFICE", `shared` "SHARED PREMISES"; any
    other kind shows its id, upper-cased. At the line's right end,
    "You are here" when it applies; the kind is cut first.
  - **You are here.** `text.map-site-here` "◉ YOU ARE HERE" while the
    player view says the player is on this site; nothing while the
    player is elsewhere or travelling (the location chip says that).
    Never cut.
  - **Site name.** Line 2, `text.map-site-name`: the site's label
    ("The office").
  - **Site time.** Line 3, `text.map-site-sub`: the site's local time
    from its UTC offset, as the clock's local times are worked out,
    "15:20 local" ([Formats](#formats): Local time, without the
    offset, which the Site tab gives).
  - **Power.** On line 3, after the local time and " · ",
    `text.map-power` with `data-power` from the site's power: `on`
    "Power on", quiet (`--ink-2`); `battery` "△ On battery" (warn);
    `off` "◆ Power off" (crit). When the player view does not know the
    site's power (`null`), `data-power="unknown"` and nothing is
    written, and the " · " goes with it: the map says nothing about
    what is not known; the Site tab says "not known".
  - **Battery end.** On battery, after "△ On battery", " · " and the
    site's `battery_ends` in the map's wait form ([Formats](#formats):
    Wait), "runs out 11:32", in the same `text.map-power`. Where line 3
    does not fit, this end is left out whole, never cut, before the
    local time is cut: the Site tab's Power gives it in full.
  - **Gear chips.** Line 4: one `text.map-gear` per switch, internet
    line and UPS of the site (the landlord's included), in that order,
    then the inventory's order, `--space-3` apart; a word, no box
    around it. Its word is the part kind's short name,
    "Switch", "Line" or "UPS", followed by the part's id when the site
    has two of that kind ("Line line1", "Line line2"). `data-status`
    from the part's status: `failed` "◆ Line" in the crit colour;
    `working` and `unknown` (status `null`) quiet and alike, the word
    alone: the map shows only a known failure, and the Site tab tells
    working from not known. No line is drawn to a gear chip. When the
    chips do not fit: [Responsive Behavior](#responsive-behavior):
    Gear chips that do not fit.
  - **Head activation.** Activating the head selects the site and
    shows the first rail tab as "Site" on it
    ([Tab Switching](#tab-switching): Site opens Site); activating the
    selected site's head deselects it.
  - **Head accessible name.** Its `aria-label`, rebuilt as values
    change (not a live region): the label, the kind in words, the local
    time, the power when known ("power on", "on battery, runs out at
    11:32 UTC", "power off"),
    "you are here" when it applies, then each gear chip by its short
    name and status word ("working", "failed", "not known"), then what
    it does: "The office, office, 15:20 local, power on, you are here,
    switch working, line not known, UPS working. Opens the Site tab." /
    "Hartley incubator, shared premises, 15:20 local, switch not known,
    line not known. Opens the Site tab." Not current: it opens with
    "Last known: ".
- **Location chip.** In a game with sites, a
  `.location-chip` over the drawing's top left (the scroller's frame,
  not the `map` region's: in the Lanes view it stands beside the lanes
  panel, never over it), where the player
  is, from the player view; the fit leaves the drawing clear of it.
  Absent in a game without sites. As a button, its `aria-label` starts
  with its visible words, exactly as shown (WCAG 2.5.3, Label in
  Name: a speech-input user says what they see), then adds what the
  words leave out. `data-where`:
  - **Elsewhere.** `elsewhere`, a plain `span`, "You: elsewhere"; not
    focusable. Only before the player's first trip, in a game that
    starts them on no site: once on a site, the player stays there
    until going to another, and no action returns them elsewhere.
  - **At a site.** `site`, a `button`, "You: at The office";
    activating it selects that site and shows the Site tab on it
    ([Tab Switching](#tab-switching): Site opens Site). Accessible
    name "You: at The office. Opens the Site tab."
  - **Travelling.** `travelling`, a `button`, "You: travelling to The
    office · arrives 11:22": the player view's arriving instant as the
    map writes a wait ([Formats](#formats): Wait), no time left (the
    Site tab's where line gives it). Activating it opens that site, as
    above. Accessible name "You: travelling to The office · arrives
    11:22 UTC. Opens the Site tab."
  - **Location not current.** While shown data is not current, the
    chip carries `data-stale="true"` and its accessible name gains
    ", last known" right after the visible words, so it still starts
    with them: "You: at The office, last known. Opens the Site tab." /
    "You: travelling to The office · arrives 11:22 UTC, last known.
    Opens the Site tab." The span ("You: elsewhere") has no name of
    its own and changes only its colour.
  - **Swap on arrival.** A swap waiting for the arrival (the trip's
    `then`) is not on the map, in the chip or in its name: its part
    row says it ([screens/site](../site/handoff.md#part-row): Pending
    swap).
- **Box.** A `g[data-box]` (the box's id) holding two groups. First the
  button: a `g.map-box-hit`, `role="button"`, `aria-pressed` for
  selection, holding the shapes only, in order: `rect.map-attention`,
  `rect.map-focus`, `path.map-select` (corner brackets), `rect.map-box`
  (`--radius-sm`), the header band `rect.map-box-head`. Then the box's
  words: a `g` with `aria-hidden="true"` and `pointer-events="none"`
  holding the content below, drawn over the shapes; a pointer on the
  words reaches the button under them. The button holds no visible
  text, so its accessible name is the only label a screen reader or
  speech input meets (WCAG 2.5.3, Label in Name, counts text inside a
  named button against its name). Its geometry
  (band height, paddings, the gaps between lines, and the offsets of
  the focus ring, attention outline and selection brackets) is
  ui_common.css 5.1's, from the `--map-*` tokens of 1.9.
  - **Kind tag.** `text.map-kind`, from the box's
    kind, upper-cased: "SERVER", "DATABASE", and for `object_storage`
    "OBJECT STORAGE" in the cloud or "NAS" on a site; any other kind
    shows its id.
  - **Label.** `text.map-name`: the box's label ("App server").
  - **[v0.6 changed]** **Alert glyph.** `text.map-glyph-alert` at the header's right end:
    "▲" while a critical rule on one of the box's figures, pinned or not,
    is firing and unacknowledged, else "!" while a warning is, else "△"
    while its firing rules are all acknowledged,
    nothing otherwise.
  - **Size line.** `text.map-sub`: "vm-1 · 1 vCPU · 2
    GB" (size id · vCPU · RAM, [Formats](#formats): Memory). Object
    storage has no vCPU or memory: in the cloud, its price, "$0.023 per
    GB-month", from the costs block; a NAS, its size id and usable
    capacity, "nas-2 · 8 TB".
  - **[v0.6 changed]** **Gauges.** One `.gauge` per pinned figure of the
    box, three at most, in the pins' order
    ([screens/observability](../observability/handoff.md#pins)). The
    default pins give what the map showed before pins existed: CPU, MEM
    and DISK, in that order (the design's, whatever order the server
    lists them in), each where the box's kind has it. A NAS shows
    DISK alone, and a cpu or mem reading the state carries for object
    storage is not drawn. Nothing pinned on a monitored box: no gauge and
    no words. A change of the pins lays the map out again at once, like
    a box added. Inside a
    `foreignObject` in the box's words group, in a `.stack`. Cloud object
    storage, for which no figure exists, shows nothing in their place and
    no "not monitored" mark: nothing is missing, and its backups are in
    the window. `.gauge-label` the figure's short name, "CPU", "MEM",
    "DISK"
    (`<box>.disk`, the share of the box's capacity its data fills),
    "RESP"
    ([screens/observability](../observability/handoff.md#figure-words));
    the track with `.gauge-fill` from 0 to the last value and
    `.gauge-whisker` from the span's minimum to its maximum;
    `.gauge-value` "23%". Values and marks: [Gauge Values](#gauge-values).
  - **Progress row.** While the box has an action
    in the state (its `action`, `data-busy="true"`): a
    `div.map-progress` after the gauges, in the same `.stack`, holding
    the action's word in `.map-progress-label` (one line, cut with an
    ellipsis), and a `.progress` under it whose fill runs from the
    action's start to its `up_at` instant as game time moves. The
    words by the action's kind: `restart` "Restarting", `resize`
    "Resizing to vm-2", `boot` "Booting"; `rebuild` and `reinstall`
    are the array and reinstall rows below. The "up at" time is not on
    the map for these: a box is too narrow for it at compact and in
    Projection mode. It is in the box's accessible name and in the Box
    tab (`screens/box-details`). The row shows what the `action` gives,
    nothing more: the player's own actions and the boot after the
    player's swap always come with it; a boot the player did not start
    (power returning) comes only where the site's state is known, and
    otherwise the box simply shows its data again once up.
  - **Array row.** On a site box, the progress row also
    says an array's trouble, in the same `div.map-progress`, from two
    sources, each read for one thing:
    - **[v0.6 changed]** **Rebuilding.** The box's `action` of kind `rebuild`: "○
      Rebuilding · ends 18:20" ([Formats](#formats): Wait), its end the
      action's `up_at`, with the `.progress` under it, its fill from
      the action's start to `up_at` as game time moves. It shows
      whether or not the inventory knows the array's state: the
      player's own rebuild always shows, until its scheduled end or
      the disk failure that halts it.
    - **Array state.** With no `rebuild` or `reinstall` action, the
      inventory's array `state`: `degraded` "△ Array degraded";
      `lost` "◆ Array lost"; nothing when `ok` or not known (`null`):
      the map shows only a known trouble. A `rebuilding` state with no
      `rebuild` action shows "○ Rebuilding" with the array's own
      progress and end when the inventory gives them.
    - **Known loss.** When the inventory knows the array `lost` while
      the `rebuild` action still runs, the row reads "◆ Array lost":
      a known loss outranks a scheduled end, as the Site and Box tabs'
      chips say.
    - **Other action.** Another action on the box (a restart, a boot)
      takes the row's place while it runs.
    - **End never cut.** Unlike an action's word, this row
      never cuts its end: its `.map-progress-label` carries
      `data-row="array"` and holds the words, then the end in a
      `span.map-progress-end` ("ends 18:20") that never breaks inside. In
      Projection mode the words before the end shorten first, "○ Rebuild
      · ends 18:20"; where the line still does not fit (in Projection
      mode or at compact), the end wraps to a second line inside the
      progress row. A site box always keeps room for that second line
      (`--text-xs` at `--leading-tight`), whether it is used or not, so
      the map's layout still depends only on the architecture and never
      moves with a state. The accessible name keeps the full words.
  - **Reinstall row.** The box's `action` of kind
    `reinstall`, after a lost array: "○ Reinstalling · ends 22:40"
    ([Formats](#formats): Wait), its end the action's `up_at`, with
    its bar from the action's start, in place of "◆ Array lost". Its
    end never cuts, as the array row's: "○ Reinstall · ends 22:40" in
    Projection mode, the end wrapping where it still does not fit. The
    boot that follows is the progress row's "Booting".
  - **Restore row.** A restore or a restore test writing
    into the box, on any box kind, in the same `div.map-progress`, from
    the backup tool's report of it (its phase, progress and expected
    end; the phase itself is the Box tab's,
    [screens/box-details](../box-details/handoff.md#backups)):
    - **Restoring.** A full or point-in-time restore into the box, an
      image restore included: "○ Restoring · ≈ ends 14:20"
      ([Formats](#formats): Wait), with the
      `.progress` under it. The bar's fill is the restore's reported
      progress, never a share of time between its start and its end: a
      restore's pace moves with the load on the disks and lines it
      uses, so its end is the server's estimate, marked "≈", and moves
      when the server's estimate does. The box is `restoring`, serving
      nothing.
    - **Partial restore.** A partial restore leaves the box in its own
      state, serving, its gauges as usual: "○ Partial restore · ≈ ends
      14:20", never "Restoring"; paused, "○ Partial restore paused".
    - **Restore paused.** A restore that waits for a line or for the
      copy's destination: "○ Restore paused", the bar held where it
      stopped with `data-paused="true"` (as the Box tab's), no end. It never says why: a line down and a
      destination down look alike from afar.
    - **Testing.** A restore test into the box (the restore's `test`
      true): "○ Testing a copy · ≈
      ends 14:20"; paused, "○ Test paused". A data test leaves the box
      serving its own data; an image test's spare box is `restoring`
      for the test and reads "Testing a copy" all the same, since
      nothing on it is being recovered.
    - **No end given.** Until the report gives an expected end, the
      words alone with the bar: "○ Restoring", "○ Partial restore",
      "○ Testing a copy".
    - **Reinstall by the restore button.** With no usable image, the
      restore button's reinstall is the reinstall row above, unchanged.
      The boot after an image restore or a reinstall is the progress
      row's "Booting".
    - **Precedence.** While it runs the restore row takes the place of
      the array row and of the encrypted row; restart and resize are
      not offered on a `restoring` box, so no other action competes
      for the row.
    - **End never cut.** As the array row's: the
      `.map-progress-label` carries `data-row="array"` (ui_common.css
      5.1's hook for a row whose end never cuts) and the end is a
      `span.map-progress-end` holding its own separator, "· ≈ ends
      14:20", so an end that wraps never leaves a " · " hanging at the
      end of the first line. In Projection mode the
      words shorten first, "○ Restore · ≈ ends 14:20", "○ Partial · ≈
      ends 14:20", "○ Test · ≈ ends 14:20"; where the line still does
      not fit, the end wraps to a second line inside the progress row,
      at the default display too ("○ Testing a copy · ≈ ends 14:20"
      does not fit a full box there): the room kept for that line
      holds it.
    - **Room kept for a restore.** In a game whose state carries a
      durability block (the player's reading of a game where `restore`
      is available or unlockable), every server and database box keeps
      its progress row's room, the second line included, used or not,
      as a site box does, so the map's layout never moves with a
      restore, a test or the encrypted row.
  - **[v0.6 changed]** **Encrypted row.** While the player view marks the
    box encrypted by ransomware (the box's `encrypted: true`, from the
    ransom note until an image restore or a reinstall clears it; the
    omniscient view's `cause` stays the author's), on a server or database box, site or cloud: "◆
    Encrypted", a known trouble, as "◆ Array lost", in the array row's
    place and with its hook; steady, no end and no bar. The box is
    down, so its gauges show "■ stopped". It stays until
    an image restore or a reinstall ends, which take its place while
    they run (the restore row, the reinstall row). On a site box it
    outranks the array state's words: an encrypted box's array is not
    lost. In the compact form its words are in the accessible name, as
    the array row's.
- **Box attributes.** On the `g.map-box-hit`, where the CSS hooks of
  ui_common.css 5.1 read them: `data-selected="true"` when selected;
  `data-alert="firing"` (critical), `"warning"` (**[v0.6 new]**) or
  `"acknowledged"` as for the alert glyph;
  `data-new="true"` for the attention pulse, set only by a live `alert`
  message and only for `--attention-cycles` cycles, in step with the
  strip's row; `data-busy="true"` while the box has an action, a
  rebuild, reinstall or boot included, and while a restore or a test
  writes into it (never for the encrypted row alone);
  `data-stale="true"` while the data is not current.
- **[v0.6 changed]** **Box accessible name.** Its `aria-label`, rebuilt as values change
  (it is not a live region): label, kind, size, each gauge, then the
  alert and the action. "App server, server, size vm-1, 1 vCPU, 2 GB.
  CPU 23%, range 18 to 31%. MEM 41%, range 41 to 41%. No alert." With
  no data: "CPU stopped"; not read yet, "CPU no reading yet"; not
  monitored, "Response time not monitored". With a gap in the span: "CPU 23%, range 18 to
  31%, with minutes of no data". Alert: "Critical alert firing:
  app-nodata.", "Warning alert firing: app-cpu-above-80." or
  "Alert acknowledged: app-nodata." Action: "Restarting, up at
  10:42:30 UTC." A disk gauge reads as the others: "DISK 62%, range 61
  to 62%." Object storage: "Backups, object storage, in the cloud,
  $0.023 per GB-month. No alert." / "File store, NAS,
  on The office, size nas-2, 8 TB. DISK 40%, range 40 to 40%. No
  alert." Not current: each gauge's sentence opens with "Last
  known" and keeps its range: "Last known CPU 23%, range 18 to 31%.",
  "Last known CPU stopped."
- **Site box accessible name.** In a game with sites,
  the box's name adds where it stands after its kind ("on The office",
  "in the cloud"), and, when the array row shows, its sentence before
  the alert: "App server, server, on The office, size vm-1, 1 vCPU, 2
  GB. CPU 23%, range 18 to 31%. Array rebuilding, ends 18:20 UTC. No
  alert." / "Array rebuilding, end not known." (no end given) / "Array
  degraded." / "Array lost." / "Reinstalling, ends
  22:40 UTC." A boot is the action sentence: "Booting, up at 22:44:00
  UTC." The array words open with "Last known" while not current,
  as the gauges'.
- **Restore and encrypted names.** While the restore row
  or the encrypted row shows, the box's accessible name, on any box
  kind, says it before the alert, with the restore's progress and no
  glyph: "Restoring, 45%, expected end about 14:20 UTC." /
  "Restoring, 45%." (no end given) / "Restore paused, 45%." /
  "Partial restore, 45%, expected end about 14:20 UTC." / "Partial
  restore paused, 45%." / "Testing a copy, 45%, expected end about
  14:20 UTC." / "Test paused, 45%." / "Encrypted." The row's bar is
  named with the same glyph-free words and the box's label
  ("Restoring App server"). The words open with "Last known" while
  not current, as the array words do.
- **[v0.6 changed]** **No hardware hint.** A box the player cannot reach
  and a box that is down both show "■ stopped", exactly as a crashed box
  does ([Gauge Values](#gauge-values): No data): no frame mark, no
  gear colour and no word on the box says which. The map shows a
  hardware cause only where the player view itself states one: a known
  failed gear chip, a known power state, a known array state.
- **Segment.** Built as the box: a `g.map-segment-hit`, `role="button"`,
  no `aria-pressed`, holding the shapes only, in order: `rect.map-focus`
  (drawn outside the segment on `:focus-visible`, as on the box) and
  `rect.map-segment` (dashed); then, at the same place, a sibling `g`
  with `aria-hidden="true"` and `pointer-events="none"` holding the
  words:
  - **Segment kind.** `text.map-kind`, the segment's kind from the
    player view: `self_serve` "SELF-SERVE", `contract` "CONTRACT"; any
    other kind shows its id, upper-cased.
  - **Segment label.** `text.map-name` "Bakeries".
  - **Segment count.** `text.map-sub`, the segment's customers: "10
    customers" for a self-serve segment, its accounts for a contract
    segment, "3 accounts" ([Formats](#formats): Counts). From the latest
    frame's `segments` entry, the state's `customers` until a frame
    carries the segment (one just activated has none until the next
    frame), so the count is never unknown. The map shows no signal and
    no MRR, so it has no Not yet known state.
  - **Segment local time.** `text.map-sub` "15:20 local (UTC+01:00)",
    as in v0.2.
  - **Segment activation.** Activating it opens the
    Customers tab at that segment ([Tab Switching](#tab-switching)); a
    segment is never selected.
  - **Segment accessible name.** Label, kind, count, local time, then
    what it does: "Bakeries, self-serve segment, 10 customers, local
    time 15:20. Opens the Customers tab." / "Accounting firms, contract
    segment, 3 accounts, local time 00:20. Opens the Customers tab."
    Support tickets and MRR are not on the map: they are in the
    Customers tab. "Support tickets", never a bare "tickets": a repair
    ticket is another thing.
- **Segment appearing.** A segment absent from the player
  view (declared inactive) is not drawn, and the map is laid out
  without it. When it is activated, the next state read lists it, and
  the map is laid out again at once, the new segment in its place in
  the first column and the other nodes in their new places in one step
  ([motion.md](../../motion.md#never-animated): A segment appearing).
  Nothing marks it on the map: the `segment_activated` notice says it
  ([Notice Wording](#notice-wording): segment_activated). Focus on a
  map node stays on that node.
- **Line.** `path.map-line` from the right edge's middle of the node a
  request leaves to the left edge's middle of the node it reaches,
  ending in `path.map-line-arrow` at the receiving end, a triangle
  `--space-2` long and `--space-1` either side of the line. Above its
  midpoint, centred on it, a `rect.map-line-tag-bg` behind
  `text.map-line-tag` "⊘ not monitored", the background's bottom
  `--map-tag-lift` above the line, so the tag never covers the line,
  its arrow or its dots; `--map-col-gap` is sized to hold the tag
  between the columns in every range and display mode. Lines are not
  interactive and not focusable. With one segment,
  its line into the server is exactly this straight line; with two or
  more, the segments' lines fan in ([Map](#map): Fan-in).
  - **One line per pair.** A line is a connection: the
    map draws one per pair of nodes the architecture links, whatever
    the number of calls over it. It is drawn from its earlier column's
    node to its later one's, through its waypoints; when calls run
    over it both ways (one tree calls from the earlier box, another
    from the later), it has an arrow at each end
    (`path.map-line-arrow[data-end="start"]` too, ui_common.css 5.6).
  - **[v0.6 changed]** **Tag place.** The tag stands on the line's longest
    straight horizontal run outside every frame, centred on it, where it
    covers no box and no other tag; a line with no run that long takes
    its next longest, the tag drawn over the run's turn; a tag that would
    still stand under or over a box is drawn as "⊘" alone, at the clear
    point nearest its line's middle, and the line description says it:
    no line with moving dots goes unmarked. In the compact form every
    tag is "⊘" alone ([Map](#map): Compact form).
  - **Shared entry.** A third party's line into a box a
    fan-in trunk also enters reaches the box's left edge `--space-3`
    below the trunk's point, so the two lines and their tags stay
    apart.
  - **[v0.6 new]** **Line no call uses.** The scenario may join two boxes
    that no call links (a spare box kept for monitoring). The line is
    drawn, since monitoring follows it: `data-calls="none"`, dashed, no
    arrow, no dots, no "not monitored" tag (it carries no request to
    monitor). It places its boxes in the columns as a call from its first
    box to its second would. The map key gains "┄ joined, no call" while
    the map has one; the line description says "Service C and Spare,
    joined, no call between them." In the Lanes view it is drawn the same,
    under the strands.
  - **Through frames.** A line between boxes in two
    band rows may cross a frame in its way, as a line between two
    sites crosses frame edges; it is drawn over the frame, never
    routed around it.
- **Back line.** A line whose every call is a back call
  (`data-back="true"`, ui_common.css 5.6) and whose callee stands in
  an earlier column than its caller, or the same one, runs as an arc
  that never crosses a node, whatever stands above the caller or the
  callee in their columns. It leaves its caller's right edge
  `--space-3` below the box's middle, runs right to `--space-3` past
  the middle of the gap after the caller's column (the map's right
  margin, `--map-pad`, counted from there when the caller stands in
  the last column), rises there to `--map-back-lift` above the highest
  node or frame of the columns it spans, runs left above them, then
  descends at the middle of the gap before the callee's column and
  enters the callee's left edge `--space-3` below its middle (or
  `--space-3` below a third party's shared entry, when the callee has
  one: Line, Shared entry above), with its arrow there. Below,
  not above: a line's tag stands above its line, so the arc's
  stretches beside the two boxes stay clear of the tags of the lines
  at their middles; the offset past the gap's middle keeps its riser
  apart from a back line descending in the same gap. A back call whose
  callee stands in a later column is drawn as any line.
  Its tag, at the arc's top, reads "↺ ⊘ not monitored" (the "↺" in
  `text.map-line-tag-back`). A line used both ways because one of its
  calls runs back to an earlier column (a cycle through it) is drawn
  as a line used both ways, not arced, its tag "↺ ⊘ not monitored"
  too. The map key gains "↺ calls back" while the map has either.
  Back lines are drawn after the other lines, under
  the nodes; every line's tag is drawn after all the lines, back
  lines included, so a line that crosses a tag (an arc's riser or
  descent in a gap) passes under the tag's background and the tag
  stays legible.
- **Lines across frames.** With sites, a line is drawn
  as above and over the frames: a segment's line runs from outside
  every frame into the frame of the box it calls, through its edge, to
  the box; a line between boxes in two frames crosses both edges. The
  fan-in's trunk stands in the gap before the first frame, outside it.
  A line's "⊘ not monitored" tag is centred on the stretch of the line
  outside every frame, not on the whole line's midpoint, which can fall
  on a frame's edge or its pad; with a fan-in, on the last stretch's
  part outside the frame. It keeps `--map-tag-lift` above the line.
  No line is drawn to a frame head or a gear chip: the gear is part of
  the site, not a step of the journey.
- **Several entry boxes.** From v0.5 the segments
  may call several boxes. The segments calling one box fan in to it,
  as below, one trunk per box they call, the trunks `--map-fan-x`
  apart in the gap, in their boxes' order; a segment calling two
  boxes has a line in each trunk. A box only one segment calls gets
  that segment's own line, straight or turned once. Third parties'
  lines never join a trunk.
- **Fan-in.** With two or more segments, each segment's
  `path.map-line` (`data-fan="true"`) leaves its right edge's middle
  horizontally, turns `--map-fan-x` right of the segment column into
  one shared vertical trunk, and the trunk's last stretch runs
  horizontally to the server's left edge's middle, as ui_common.css 5.3
  draws it. Each segment's line is still its own path, carrying its own
  dots; where the paths overlap they draw as one. There is one
  `path.map-line-arrow`, at the server, and one "⊘ not monitored" tag
  (`rect.map-line-tag-bg` and `text.map-line-tag`), above the last
  stretch's midpoint, `--map-tag-lift` above it. The gap between the
  segment column and the server's column is then `--map-col-gap-fan`
  instead of `--map-col-gap`, so the last stretch holds the tag with
  the trunk clear of it; the other columns keep `--map-col-gap`.
- **Line description.** The map's `.visually-hidden`
  description lists each line: first the segments' and then the third
  parties' in their order, then the boxes' lines in the order of their
  earlier end: "Lines, in the direction of requests: Bakeries to App
  server, not monitored. Accounting firms to App server, not
  monitored." The v0.2 map reads "Lines, in the direction of requests:
  Bakeries to App server, not monitored. App server to Database, not
  monitored." From v0.5: a third party's "Payment provider, third
  party, to API gateway, not monitored."; a line used both ways by a
  cycle "API gateway to Service A, and back, a circular dependency,
  not monitored." (a database and object storage make no calls, so
  such a line always joins two servers); a back line "Service A calls
  back to Service B, a circular dependency, not monitored."
- **Dots.** `circle.map-dot` along each line, `--flow-dot-r`, spaced
  `--flow-dot-gap`, travelling at `--flow-dot-speed` from the customers'
  end in the direction of the line's calls (both ways on a line used
  both ways, back towards the callee on a back line), by one shared
  animation-frame loop. In the Lanes view they travel along the
  strands instead ([motion.md](../../motion.md#decorative-dots): Lane
  dots). These
  are the drawing's units: when the map scales down to fit, the dots,
  their spacing and their speed scale with it. They
  move only while the game's status is running, this tab is visible,
  the system does not ask for reduced motion, and the map key's dots
  toggle is pressed ([Map](#map): Map key); otherwise they stand still,
  evenly spaced. They are `aria-hidden`. Rules:
  [motion.md](../../motion.md), Decorative Dots.
- **Selection.** At most one thing is selected on
  the map, a box or a site. Activating a box selects it
  (`data-selected`, `aria-pressed="true"`) and opens the Box tab;
  activating a site's frame head selects the site (`data-selected` on
  its `g.map-site-hit`, `aria-pressed="true"`, the brackets drawn round
  the head) and opens the Site tab. Selecting one deselects the other.
  Activating the selected box or head, or Escape, deselects it. Nothing
  is selected on entry, and the selection is not kept across a reload.
  The selection of a box marks its cost row at once (`screens/costs`);
  a site's marks none. Selection: `flows/act-on-a-box`,
  `flows/repair-hardware`.

### Notices Strip

The `notices-strip` region: a `section.notices` at `--notices-h` under
the map, with a head (`.notices-head`) and a body (`.notices-body`)
holding the scrolling list (`ol.notices-list`). It is not a live
region.

- **Head.** One line: an `h2.caps` "Notices" whose word is a `.term`
  (the glossary's "notice"); then `span.text-sm.ink-2` "Game time, UTC",
  which gives the rows' times their zone ([Formats](#formats): Row
  time); then, at the right, a `.btn .btn-quiet .btn-sm` toggle,
  "Collapse" when open, "Expand" when collapsed, with `aria-expanded`
  and `aria-controls` the list.
- **Collapsed.** The stage gets `data-notices="collapsed"`: the strip
  shrinks to its head and the newest notice's row; the list does not
  scroll. The choice lasts for the tab's session, in `sessionStorage`
  under `archgm.notices` (`collapsed` or `open`).
- **Notice row.** An `ol` of `.notice-row`, newest first, each:
  - **Time.** `.notice-time`: the notice's game time, "01-12 14:20:05"
    ([Formats](#formats): Row time), with the full instant in a
    `.visually-hidden` span.
  - **Severity.** An outline chip, never `.chip-alert`: `.chip
    .chip-info` "○ INFO", `.chip .chip-warn` "△ WARNING", `.chip
    .chip-crit` "◆ CRITICAL".
  - **Words.** `.notice-text`: the notice worded by the UI from its
    `kind` and `fields`, per [Notice Wording](#notice-wording), by
    interpolation (never as markup). A customers-lost notice carries
    its reasons: "2 customers in Architecture practices cancelled their
    subscription: 1 unhappy with the service, 1 for other reasons."
  - **Briefing link.** The game-started row adds, after its words, a
    `.link` button "Read the briefing" that opens `drawer-briefing`.
  - **Offer link.** An `offer_received` row adds, after
    its words, a `.link` button "Read the offer", whose accessible name
    adds the offer's title ("Read the offer: Hartley Group wants a
    pilot"). It opens the Offers tab on that offer, open or answered
    ([Tab Switching](#tab-switching): Offer opens Offers). It reads
    only, so it is present in every mode.
  - **Site and box links.** A v0.4 hardware notice
    row, and a v0.5 durability notice row that names one box, adds,
    after its words, a `.link` button "Open site" or "Open box", as
    [Notice Wording](#notice-wording): Hardware notices and Durability
    notices give for its kind, whose accessible name adds the site's or the box's label
    ("Open site: The office", "Open box: App server"). It selects that
    site or box and shows its tab ([Tab Switching](#tab-switching):
    Site opens Site; Notice opens Box). It reads only, so it is present
    in every mode. When the site or box it names is not in the state,
    there is no link.
  - **Suppliers link.** A `ticket_opened`,
    `ticket_updated` or `ticket_resolved` row adds, after its words, a
    `.link` button "Open in Suppliers", whose accessible name adds the
    repair ticket's part ("Open in Suppliers: repair ticket on Internet
    line line1"). It opens `drawer-suppliers` at the notice's `ticket`
    ([screens/suppliers](../suppliers/handoff.md#opening-the-drawer):
    From a notice): repair tickets and suppliers stay in the view for
    the whole game, so the link always has its repair ticket. It reads
    only, so it is present in every mode.
- **New notices.** A new notice is added at the top without motion.
  When the list is scrolled away from its top, new rows get
  `data-new="true"` and a `.btn .btn-sm .notices-new` "↑ 3 new notices"
  ("↑ 1 new notice") appears, floating over the list's top, centred,
  opaque; activating it scrolls to the top. Rows lose `data-new` once
  the list is back at its top, and the button goes.
- **Long lists.** The list renders the newest 200 rows; a
  `.btn .btn-quiet .btn-sm` "Show older notices" at its end renders 200
  more. The notices are kept in memory for the whole game.
- **Critical notices announced.** A separate `.visually-hidden` polite
  live region reads each critical notice as it arrives: "Critical
  notice: " then its words. Info and warning notices are not
  announced, except the offer notices below.
- **Offer notices announced.** The same live region
  reads `offer_received` and `offer_lapsed` as they arrive: "Offer: "
  then the notice's words. An offer's deadline runs in game time, so a
  player who cannot see the strip must still hear that one arrived and
  that one lapsed; the answers the player gives are announced by the
  Offers tab itself (`screens/offers`, The Panel: Answer results
  announced).

### Rail

The `rail` region (`.layout-rail`): the summary and the objectives are
fixed; the tabs and the selected tab's panel follow, and only the panel
scrolls.

- **Summary.** `rail-summary`: a `.panel` whose `h2` "Business" is
  `.visually-hidden`, holding four `div.stat` in a 2×2 `.stat-grid`, each with
  `.stat-label`, `.stat-value` and, for cash, `.stat-sub`. The stats are
  figures, not buttons: the tabs just below are the way into each panel.
  Each `.stat-label` is a `.term`:
  - **Customers stat.** "Customers" (the glossary's "customer"), "10".
  - **MRR stat.** "MRR" (the glossary's "MRR"), "$490.00".
  - **Cash stat.** "Cash" (the glossary's "cash"), "$800.00", sub-line
    "overdraft $0.00", whose word "overdraft" is also a `.term` (the
    glossary's "overdraft").
  - **Monthly cost stat.** "Monthly cost" (the glossary's "monthly
    cost"), "$80.00" (the costs block's total monthly cost).
  - **Stat names.** Each stat reads in order as its label, value and
    sub-line: "Cash $800.00, overdraft $0.00". A term's definition is its
    trigger's description (`screens/glossary`, Term Tip: Term trigger).
  - **Stat values.** Every figure is the server's, formatted
    ([Formats](#formats): Amount); the UI adds nothing up.
- **Objectives.** `rail-objectives`: a `.panel` whose `.panel-head` is
  an `h2` "Objectives" (a `.term`, the glossary's "objective"), then an
  `ol.stack.list-numbered.rail-objectives-list`, one `li` per objective in the scenario's
  order, numbered as on the briefing; each `li` holds a `div.spread`
  row: the objective in words (`span.text-sm.ink-1`), and its status
  chip.
  - **Objectives list scroll.** Past
    `--rail-objectives-max-h` (about four rows) the list scrolls on its
    own, so the tabs stay on a 1280×720 screen. While it overflows it
    is focusable (`tabindex="0"`, labelled "Objectives") so the keyboard
    can scroll it, with the focus ring of ui_common.css 4.22; while it
    fits it takes no Tab stop.
  - **Objectives an offer adds.** An objective an
    accepted offer adds is appended after the scenario's, in the
    player view's order, numbered after them (the first one added to a
    three-objective scenario is 4), worded and chipped as the others.
    It appears with the state read that follows the acceptance, without
    motion; the list does not scroll to it.
  - **Objective words.** As
    [screens/briefing/handoff.md](../briefing/handoff.md#objective-wording)
    (Objective Wording) words them; this screen has no wording of its
    own: an objective's instant or period, and v0.3's kinds
    (`mrr_at_least`, `customers_lost_at_most`, `account_renews`), are
    worded there. No progress figure is shown.
  - **Status chip.** `.chip .chip-neutral` "○ PENDING", `.chip
    .chip-ok` "● MET", `.chip .chip-crit` "◆ FAILED", `.chip
    .chip-neutral` "– UNRESOLVED".
  - **Objective names.** Each item reads "Objective 1: at least 8
    customers on Mon 2027-02-15. Pending."
- **[v0.6 changed]** **Tab bar.** `rail-tabs`: `.tabs` (`role="tablist"`, labelled
  "Details") with four `.tab`s (`role="tab"`), exactly "Box", "Costs",
  "Customers", "Offers", each controlling one `role="tabpanel"` in
  `.layout-rail-scroll`. The first tab's label follows the map's
  selection: "Site" while a site is selected, its panel then
  `screens/site`; "Box" while a box or nothing is selected. It stays
  the first tab in place, one tab with one panel, so the tab bar's keys
  and the stored tab are unchanged. The panels' contents: `screens/box-details`,
  `screens/costs`, `screens/customers-and-cash`, `screens/offers`. The
  tabs share the rail's width as
  ui_common.css 4.3 lays them out, the badge included, at every
  range. The Offers tab is present in every game, with or without an
  offer.

- **Offers tab badge.** While offers are open, the
  Offers tab carries `.tab-badge .tab-badge-offer` "◇ 1" (the count of
  the state's `offers` whose `status` is `open`), outlined, never filled; with none open,
  no badge. The tab's accessible name adds "1 open offer" or "2 open
  offers". The badge appears and goes without motion, and does not
  pulse.

## Tab Switching

The game screen owns which tab is shown. A switch selects the tab at
once (no transition beyond `--ease-out-fast` on the tab itself).

- **Box opens Box.** Selecting a box on the map
  shows the first tab, labelled "Box", with that box. Deselecting
  (a box or a site) leaves the first tab shown, labelled "Box", with
  its empty state.
- **Site opens Site.** Activating a site's frame head,
  the location chip when it names a site, or a notice row's "Open
  site" selects that site (deselecting any box) and shows the first
  tab, labelled "Site", with that site (`screens/site`).
- **Notice opens Box.** A notice row's "Open box"
  selects that box (deselecting any site) and shows the Box tab with
  it, as selecting it on the map does.
- **Segment opens Customers.** Activating a segment shows the Customers
  tab, scrolled to that segment's part (the panel receives the segment
  id, and whether a click or the map's keys activated it: focus follows
  `screens/customers-and-cash`, Opening at a Segment).

- **[v0.6 changed]** **Links open the window.** "Graph" in the alert
  strip, "+n more critical", "See alerts" there and in the held
  explanation, and the Box tab's "All graphs", pinned names, "Alert
  rules on this box" and "Set an alert" switch the map region to the
  Observability view; no rail tab changes. What each opens:
  [flows/watch-and-pin](../../flows/watch-and-pin/handoff.md#routing-rules).
- **Offer opens Offers.** "Read the offer" in an
  `offer_received` notice row shows the Offers tab on that offer
  ([screens/offers](../offers/handoff.md#opening-the-tab): Open on an
  offer), whether it is still open or already answered or lapsed.
- **The player's choice stays.** A tab the player chose stays shown
  until another switch; a firing alert never switches the tab, and
  neither does an arriving offer: its notice, its badge and the speed's
  reason line say it.
- **[v0.6 changed]** **Initial tab.** On entering a game in this tab:
  the Offers tab while an offer is open, the Customers tab otherwise;
  that no alert is set, the Observability option says ([Map](#map):
  Observability badge). The shown
  tab is kept for the tab's session in `sessionStorage` under
  `archgm.tab.<game id>` and restored on a reload, before these rules:
  a reload keeps the player's choice. Entering with an offer open does
  not replay the drop's reason line. The summary switches no tab.

## Controls by Mode

Every part of the game screen, the sibling tab panels included, honours
the mode the screen is in.

**[v0.6 changed]** "Controls that change the game" are: the
speed control and its popovers, Leave game, the alert strip's
Acknowledge, the box actions, "Set an alert", the alert form,
Acknowledge and Delete on rules (pins are not among them: they are kept
in the browser), and an offer's Accept and Decline (the Offers tab, with their
inline confirmations).

In a game with sites they also include the Site tab's
and the Box tab's hardware actions (`screens/site`,
`screens/box-details`): Go on site, ordering parts, a swap's or an
install's repair form and its confirm, Rebuild, and the Suppliers
drawer's New repair ticket form and its Send (`screens/suppliers`).
Selecting a box or a site, the location chip, the notice
rows' "Open site", "Open box" and "Open in Suppliers", the Suppliers
button and a part row's "Open repair ticket" (which only opens the
form) only read, so they are not among them.

- **Playing.** This tab holds the game's lease: every control is
  present and enabled.
- **[v0.6 changed]** **Watching.** Another client plays the game. Every control that
  changes the game is absent from the DOM, not disabled. The speed
  readout and reason line stay; the alert strip shows its rows with
  "Graph" and without "Acknowledge". The title button, Suppliers,
  Terms, Projection (the View menu while the bar is folded), the map
  key's dots toggle, the
  tabs, box and site selection (the frame heads, the location chip,
  "Open site" and "Open box"), "Open in Suppliers" and every read stay.
- **Waiting for its player.** The game has no player (and this tab
  holds no lease): as Watching, with the Waiting banner and its Join
  game.
- **Game left.** As Waiting for its player, with the Game left banner
  and its Join again.
- **Ended.** As Watching, and the speed group (control, readout and
  reason) is absent; the clock shows the final instant.
- **Reconnecting.** The controls that change the game stay in place
  with `aria-disabled="true"` and the accessible description
  "Reconnecting…"; activating one does nothing. This applies on top of
  Playing. A failed part's "Try again" follows [A Failed Part's Try
  Again](#a-failed-parts-try-again), in every mode.

## A Failed Part's Try Again

The "Try again" of a part whose read failed, wherever that part is
shown: the notices strip, the Box tab's actions, the ledger, the rules
and the alert log, and a history chart; and the game's state, whose
map region Error comes only from the opening read (Opening read,
below). It waits only while a connection is on its way or not yet
made; with none to come, it reads.

The Offers tab's answers (its read of the listing,
`screens/offers`, States: Error) follow the same rules.

- **Opening read.** On the first load the state is read before any
  stream opens (`flows/leave-and-watch`, Opening a Game: Read first).
  When that read fails, no connection is on its way: the map region's
  "Try again" is enabled, with no hint, and reads the state again as
  the opening read.
- **Connecting.** The screen's connection is being made, from the
  stream's opening until every read of that connection has answered:
  on the first load, after Join game or Join again, or when a left
  game is found played and followed again. A part that failed before this connection waits because
  the connection reads it anyway; a part that failed in this
  connection's own reads waits because the connection is made, and the
  screen Connected, only once every read has answered. Either way the
  "Try again" is `aria-disabled="true"`, described by the hint
  "Connecting…"; activating it does nothing; it is enabled when the
  screen is Connected (or reads, in Ended).
- **Reconnecting.** As Connecting, the hint "Reconnecting…".
- **Server unreachable.** As Reconnecting, the hint "Reconnecting…":
  the banner says the server is unreachable and when the next attempt
  is.
- **Game left.** The "Try again" is enabled, with no hint: no
  connection comes until the player joins again, and the banner says
  why. It reads the part once, with no stream to buffer against; an
  answer still in flight when Join again opens a connection is
  ignored, and that connection reads the part.
- **Ended.** As Game left: the game no longer changes, and no
  connection comes. This applies whatever the connection's status.
- **Connected.** Enabled, with no hint
  (`flows/connection`, Connecting: A read fails).
- **Hint.** A `.field-hint` holding the words, the button's
  `aria-describedby`, shown only while the button is disabled. Where it
  sits: last in the part's `.load-error` (the notices strip; the
  ledger); in a chart's
  `div.chart-message`, under its "Try again"; for the Box tab's actions,
  the shared `reconnect-hint` under the "Actions" head
  (`screens/box-details`); for the rules and the log, the shared
  `reconnect-hint` under the shown view's heading
  (`screens/alert-rules`).

## Gauge Values

What a gauge on the map shows, from the stream's frames. The history
chart (`screens/box-details`, History Chart) shows every minute instead.

- **Value.** `.gauge-value` shows the observable's `last` as a whole
  percent, "23%"; the fill runs 0 to `last`.
- **Range.** `.gauge-whisker` runs from `min` to `max` of the frame's
  span, with end ticks; when they are equal it is a single tick. The
  range is not written on the map; it is in the box's accessible name.
- **[v0.6 changed]** **No data.** A figure that stopped sets `data-state="nodata"`: hatched
  track, no fill, no whisker, `.gauge-value` "■ stopped". Never 0%.
- **[v0.6 new]** **No reading yet.** `data-state="waiting"`: an empty
  outlined track, "○ none yet".
- **[v0.6 new]** **No requests.** `data-state="idle"`: no track, "– no
  requests".
- **[v0.6 new]** **Not monitored gauge.** A pinned figure nothing reads
  on this box: `data-state="unmonitored"`, no track, "⊘ not monitored".
- **[v0.6 new]** **Not a share.** A figure that is not a percentage has no
  track (`data-form="text"`): its short name and its value, "RESP 240
  ms". Stopped, it reads "■ stopped" without the hatch.
- **[v0.6 new]** **In the compact form.** A share arriving shows its track
  alone; a share stopped, its hatch alone; a value that is not a share,
  itself; every other state, its glyph alone: "■" (without a track), "○",
  "–", "⊘". The words are in the box's accessible name.
- **[v0.6 changed]** **Held value.** A frame whose span holds no new minute sample for the
  observable (its `samples` is 0, as in most live frames at x100 and
  below)
  repeats the latest sample, so it leaves the gauge as it was: its value,
  its range and its gap mark stay until a frame with `samples` above 0
  replaces them. Which state shows is how the latest sample arrived, by
  the server's name for it
  ([screens/observability](../observability/handoff.md#states-of-a-figure)),
  whether or not the frame has a new one. A `null` value alone never
  means stopped: only `stopped` shows No data.
- **[v0.6 changed]** **Gap in span.** `data-gap="true"` when the latest
  sample has a value and some minutes of the frame's span were stopped
  (`nodata_minutes` above 0). A minute with no requests, or one before
  the first reading, is not a gap.
- **[v0.6 changed]** **Alert.** `data-state="alert"` while a rule on this observable is
  firing, acknowledged or not: amber fill, and before the value "▲"
  while a critical alert is unacknowledged ("▲ 92%"), else "!" for a
  warning ("! 84%"), "△" once it is
  acknowledged ("△ 92%"), as on the box's header and in the map key.
  When the observable has no data, `nodata` wins: the hatched
  track and "■ stopped" show, and the box's edge and header glyph carry
  the alert.
- **[v0.6 changed]** **No-data alert.** When the rule firing on this observable is a "no
  data" rule (its condition `=nodata`), acknowledged or not, the gauge
  has `data-state="nodata"` and `data-alert="true"`: the hatched track
  and "■ stopped" in amber at `--weight-bold`.
- **Not current.** `data-stale="true"` while the screen marks data as
  not current ([States](#states): Reconnecting).

## Stream to Screen

Which stream message updates which part, once the connection's reads
are applied (`flows/connection`, Connecting).

- **Frame.** Clock, status, speed readout (`speed.target`,
  `speed.achieved`), gauges, summary figures, each segment's customer
  count, the count of accounts for a contract segment (`segments`,
  counts only: the map segments and the Customers tab's segment heads;
  the accounts themselves, their fields and outlook, come from the
  state, State re-read), each segment's MRR (the business figure
  `<segment>.mrr`), the signals (`<segment>.tickets` and `social`, for
  the Customers tab's figures and charts), the objectives' statuses,
  the clock's progress line, the action progress rows. A business
  figure is a top-level key of the frame named by its observable; one
  no frame has carried yet is as
  [screens/customers-and-cash](../customers-and-cash/handoff.md#states)
  (States: Not yet known) says. No tween: each value is replaced.
- **Notice message.** A new row at the top of the notices strip; a
  critical one is announced.
- **[v0.6 changed]** **Alert message.** Its change, then its level, decide.
  A rule's figure `stopped` or `read_again`: its row or the warnings line
  shows "■ stopped", or the observed value again, its chip and the log
  follow; no attention, no announcement, no speed change. A critical
  alert firing: a strip row with attention, the box mark, the view
  switch's badge, the announcement, the tab title. A warning firing: the
  strip's warnings line, the box mark, the badge while no critical alert
  is firing, a polite announcement; no attention, no tab title. Both: a
  re-read of the state (State re-read, below). Acknowledged,
  resolved or rule deleted: the row leaves, or the warnings line drops
  it (a resolved one is then Fired and gone, [Alert Strip](#alert-strip):
  Warnings line), the marks update, and, when
  that alert was holding the speed, it stops holding at once, whether
  this message or the `speed` message of the same tick comes first:
  the speed options lose `data-held` once no alert holds, the held
  explanation drops the alert's row, and once the last holding alert
  has ended (while another still holds, the line is as
  `flows/control-speed`, Reason Lines, says: the Held line naming the
  ones left, or its drop line) the
  reason line takes the released or the hold-ended line, its wording
  from this message (`flows/control-speed`, Reason Lines; Drop to x1:
  Hold ended by resolution).
- **[v0.6 changed]** **Speed message.** Status, target speed, the run-until bound
  (`until`), the rule ids holding the speed, and the reason line
  (`flows/control-speed`, Reason Lines), the reasons `offer` and
  `data_loss` included: an offer opened, or a data loss was reported, and
  the speed dropped to x1, once, with nothing
  holding it. When a critical alert fires on that same tick, the
  reason is `alert`, never either of them; when a data loss and an offer
  fall on one tick, it is `data_loss`. A status of `stopped` while
  this tab plays: Game left; while watching: Waiting for its player.
- **Action message.** The box's progress row starts from the message's
  action in progress (`kind`, `started_tick`, `done_tick`, and `size`
  for a resize); the actions listing is re-read, and for a resize the
  state too, since the costs block changes on a resize
  (`flows/act-on-a-box`).
- **Ledger message.** Passed to the Costs and Customers panels.
- **End message.** The game-end flow (`flows/game-end`): the result
  replaces this screen.
- **Listing entries.** Each entry of the actions
  listing carries its `target_kind`: entries targeting a box (`box`)
  feed the Box tab (`screens/box-details`), entries targeting an offer
  (`offer`, the accept and decline actions, once per open offer) feed
  the Offers tab (`screens/offers`). Entries targeting a site (`site`)
  feed the Site tab (`screens/site`); entries targeting a part
  (`part`) feed the part's row, in the Site tab and, for a part in a
  box, in that box's Box tab too. An entry of another target kind is
  shown nowhere. `more_locked` is the Box tab's.
- **Sites and hardware.** In a game with sites, the
  player view's sites (label, kind, local offset, business hours,
  travel, remote hands, contractor, attended), the player's location
  (on a site, or travelling to one with the arriving instant and, for
  a swap waiting for the arrival, its `then`; elsewhere only before
  the first trip), the asset inventory (parts with their model facts,
  statuses and a pending swap's `pending` instant, each site box's
  array, each site's power and, on battery, its `battery_ends`,
  spares, orders), the boxes' `action` (now also `rebuild`,
  `reinstall` and `boot`), the game's one shop (`models`, each with the
  `sites` it may be ordered for, and `sizes`), and the `suppliers` and
  `tickets` the Suppliers drawer reads
  and the Suppliers button's presence follows, come from the state,
  its opening read and its re-reads.
  They feed the frames, the frame heads, the location chip, the array
  rows, and the Site and Box tabs. Frames carry what they carried
  before: gauges keep coming from them, and the hardware sensor's
  observables, as any observable, feed the alert rules. A trip is the
  player's own action in progress: its `action` message re-reads the
  state, which says where the player is travelling and when they
  arrive.
- **Hardware re-read.** The actions listing and the
  state are re-read on every v0.4 hardware notice
  ([Notice Wording](#notice-wording): Hardware notices): each changes
  the inventory, the player's place or a repair ticket, and with them
  what the listing offers. A part's status, an array's state, a site's
  power, an order delivered or a repair ticket's status can also change
  with no notice (a failure produces none): every frame carries the
  counter `hardware_rev`, and when it differs from the latest one
  received on the connection, the state and the listing are re-read;
  the first frame of a connection after its opening read always calls
  for that re-read, so a change between the opening read and that
  frame is never missed. A change
  the player cannot know does not move the counter, so the re-read
  reveals nothing the player could not see.
- **Durability re-read.** In a game whose state holds
  its durability section, the backups' notices and frames call for
  these reads ([Notice Wording](#notice-wording): Durability notices):
  - **State and listing.** Both are re-read on `backup_failed`,
    `test_finished`, `restore_started`, `restore_finished`,
    `restore_failed`, `box_encrypted`, `data_lost` and `region_outage`.
    Each starts or ends a run, a test or a restore, or changes a box,
    its copies or its data, and with them what the listing offers: the
    `backup` entry comes back when a run ends, the `restore` entry's
    copies, test results, modes and test boxes move, and a box
    restoring or encrypted loses its other actions. The policy rows,
    copies, reports, broken-backup marks, last restore, removable
    disks and the costs block's storage and egress lines follow the
    state.
  - **State alone.** On `shipping_stopped` and `shipping_caught_up`:
    the policy's shipping chip and its "Shipping stopped" line come
    from the state (the policy's `shipping`); the listing offers the
    same as before.
  - **No read.** On `restore_paused` and `restore_resumed`: each
    frame's restore carries its phase, its progress and `paused`, and
    the progress lines follow the frames.
  - **Runs and restores in frames.** A run's start, scheduled or by
    Back up now, and a run's end that went well raise no notice. Each
    frame's `durability` block lists the runs in progress (by policy)
    and the restores and tests in progress (by box and what): when
    that set differs from the one the store holds, from the latest
    state read or frame, whichever is later, the state and the listing
    are re-read. A run's progress, a restore's phase, progress and
    pause, its `test` and its expected end, and the continuous
    windows call for no read: the frame carries them, and the policy
    rows and progress lines follow it.
  - **Courier arrival.** When a frame's time passes a removable disk's
    `arrives` instant in the state, the state and the listing are
    re-read: the disk's place and the restore offer's copy on it
    change on arrival, with no notice.
  - **Copy expiry.** A copy leaving at the end of its retention raises
    no notice and changes no frame: it leaves at the next read of the
    state and of the listing, the 00:00 UTC state read at the latest.
    A restore sent on a copy already gone is refused, or fails when it
    applies, in the server's words (`copy_gone`).
  - **Expected end.** A restore's or a test's expected end is the
    `expected_end` of the box's restore in the latest state read or
    frame, whichever is later: the server works it out again on each
    read, so it moves with the restore (after a pause, a slower
    phase, a disk's courier trip) and a reconnection finds it in its
    opening read. The start notice's figure is only the first; the
    progress lines and the map never read it. While the restore is
    paused, the server's figure is the end if the way came back now,
    which slides with every frame: the progress lines and the map
    give no end then, and take the frame's again when it carries on.
    A reinstall's is its fixed end.
- **Listing re-read.** The actions listing is re-read,
  with the state, on the notices `offer_received`, `offer_accepted`,
  `offer_declined`, `offer_lapsed`, `segment_activated`,
  `account_renewed` and `account_lost`: an offer's answers come and go
  with it, and an accepted offer may unlock actions and sizes, which
  then appear in the Box tab in place.
- **State re-read.** The state is re-read when an action completed
  (`action_completed`) or a billing batch notice arrives, on any day: the costs
  block, the boxes' sizes and the actions in progress come from it.
  It is re-read too, with the listing, on the notices Listing re-read
  names: the offers (`offers`, each with its `status`), the active
  segments, each contract segment's accounts with their outlook, the
  objectives (an accepted offer may add some), `receivables` and
  `upcoming` come from it. The state alone is re-read on
  `renewal_upcoming` (the account's outlook changes), and on
  `customers_won` and `customers_lost` (a segment's `won_push` and the
  next 30 days' revenue move with its customers).
  It is re-read on a `ledger` message (a refund or an offer's payment
  is booked outside a batch), and when the game clock passes 00:00 UTC
  (the daily batch may issue invoices and move the next 30 days
  without booking anything, so without a billing notice).
  It is re-read too on every alert message that reports a firing
  alert, whatever the speed: an alert firing while the speed is
  already x1 changes no speed, so no `speed` message lists the rules
  now holding it, and the state, which lists them, gives the held
  options and the held explanation their alerts (`flows/control-speed`,
  Held).
  Segment customers and objective statuses need no re-read: the frames
  carry them. The unbilled hosting follows the frames too
  (`screens/costs`).

## Formats

How the game screen writes the server's values. The sibling screens use
the same formats.

- **Game instant.** Weekday (three letters, English), ISO date, " · ",
  time to the second, " UTC": "Tue 2027-01-12 · 14:20:05 UTC".
- **Date.** Weekday and ISO date: "Mon 2027-02-15".
- **Short time.** Time to the second with " UTC": "14:12:00 UTC"; when
  the instant is on another game day than the clock's (an earlier one
  for a past event, a later one for an "up at" time), prefixed with
  weekday and month-day: "Mon 01-11 14:12:00 UTC".
- **Row time.** Month-day and time, no zone: "01-12 14:20:05": the
  notices strip, whose head says "Game time, UTC", and the alert log,
  whose column header says "Time (UTC)".
- **Minute instant.** Weekday, ISO date, hours and minutes, " UTC":
  "Wed 2027-01-20 14:32 UTC". For instants a player reads away from
  the clock: the games list's game time, an objective's instant when it
  is not midnight, the result's instants.
- **Local time.** Hours and minutes: "15:20", the offset as the server
  gives it: "(UTC+01:00)".
- **Clock time.** A game instant shown on the map where
  a box or the location chip is too narrow for a Short time: hours and
  minutes, game time, no zone: "18:20"; when the instant is on another
  game day than the clock's, prefixed with weekday and month-day: "Wed
  01-13 18:20". Its accessible text adds " UTC". For a rebuild's end, a
  reinstall's end, a trip's arrival and a battery's end, worded as a
  Wait below.
- **Speed.** "x1", "x10", "x100", "x1000", "x10,000". An achieved speed
  is rounded to a whole number with thousands separators: "x612",
  "x41,200".
- **Amount.** The server's decimal string with the scenario's currency
  symbol and thousands separators, two decimals: "$1,234.50"; negative
  as "−$12.00". No arithmetic.
- **[v0.6 changed]** **Percentage.** A whole percent: "23%". A range: "18
  to 31%" in words. An error rate keeps one decimal below 10%: "0.4%";
  above zero and under 0.05%, "under 0.1%", never "0.0%".
- **[v0.6 new]** **Duration of a request.** Whole milliseconds under a
  second, "240 ms"; from a second, one decimal, "1.2 s".
- **[v0.6 new]** **Rate.** Requests a second, "41.2/s", one decimal under
  100, whole above, "1,240/s"; its accessible text "41.2 a second". A
  count a minute, "12/min", "12 a minute".
- **Memory.** A size's RAM in GB when it is a whole number of GB ("2
  GB"), otherwise in MB ("512 MB").
- **Counts.** "1 customer", "10 customers"; "1
  account", "3 accounts"; "1 user", "120 users"; "1 support ticket", "3
  support tickets"; "1 mention", "4 mentions"; "1 refund", "2 refunds";
  "1 spare", "2 spares". Thousands separators as in Amount.
- **Time left.** Game time until an instant, following
  the clock: as [screens/offers](../offers/handoff.md#time-left) (Time
  Left) writes it, "2 d 23 h 14 min left". It is the one figure the UI
  computes, from the deadline and the clock, as it does a local time.
- **Wait.** An instant the player waits for (a trip's
  arrival, a rebuild's or a reinstall's end, an order's arrival, a
  repair ticket's expected time, the battery's end), always the
  server's instant after its verb ("arrives", "ends", "expected by",
  "runs out at"). On the map, where a box or the location chip is
  narrow: the verb and the Clock time above alone, no time left:
  "arrives 11:22", "ends 18:20", "runs out 11:32" (the map drops the
  battery's "at"). In the rail (the Site and Box tabs):
  the verb, the instant as a Short time when it falls on the clock's
  game day and as a Minute instant otherwise, then " · " and the time
  left in the Time left form above without its seconds (a wait is
  read in minutes; under a minute, "under 1 min left"): "arrives
  11:22:00 UTC · 40 min left", "ends 18:20:00 UTC · 7 h 38 min left", "arrives Thu
  2027-02-11 10:00 UTC · 2 d 23 h 18 min left". Once the instant is
  past, the time left goes and the instant stays; "overdue" shows only
  when the server says so. The same wait reads the same in both places;
  the examples, here and in the documents that cite this format, are
  at the clock Mon 2027-02-08 10:42:00 UTC: a trip arriving 11:22, a
  rebuild ending 18:20, a reinstall ending 22:40, an order arriving Thu
  2027-02-11 10:00, a repair ticket expected Wed 2027-02-10 17:00, a
  battery running out at 11:32.
  - **[v0.6 changed]** **Expected end.** A restore's or a restore test's
    end is the server's estimate, which moves with the load on the
    disks and lines it uses: on the map "≈ " before the verb, "≈ ends
    14:20", its accessible text "expected end about 14:20 UTC"; in the rail
    the Box tab's progress line words it, "expected end ≈ 14:20:00 UTC"
    ([screens/box-details](../box-details/handoff.md#backups): Restore
    progress line). It is the `expected_end` of the box's restore in
    the latest state read or frame, whichever is later
    ([Stream to Screen](#stream-to-screen): Durability re-read),
    never counted down or worked out by the UI.
- **[v0.6 changed]** **Duration.** A span of game time the server measures
  (a restore's time, an achieved RTO or RPO, a test's measured restore
  time), in the Time left form without "left", the parts at zero dropped
  ("1 d", not "1 d 0 h 0 min") and, from a day up, the minutes too: "6 h
  40 min", "3 d 2 h", "under 1 min". The UI computes none.
- **Data size.** An amount of data (data lost, a copy's
  size, a run's size) as the server sends it, in GB, with thousands
  separators: "1.2 GB", "1,450 GB". The UI rounds and converts
  nothing.
- **Invoicing.** An account's invoicing and payment
  terms: `annual` "Annual", `quarterly` "Quarterly", `monthly`
  "Monthly" (an unknown period as sent), then ", net" and the payment
  terms in days: "Quarterly, net 60"; "Monthly, net 0".

## Notice Wording

The UI words each notice itself, from its `kind` and its `fields` (a
list of name and value pairs, each value in its canonical form), in
this screen's [Formats](#formats); the notice's `text` is the server's
sentence for the command line and the agents. Every wording below goes
into the message file. Boxes and segments are named by their labels
from the game's state; objectives as the briefing words them
([screens/briefing](../briefing/handoff.md), Objective Wording),
numbered from 1 (the field's index plus 1).

Accounts are named by their labels from their contract
segment's accounts in the state; offers by the notice's `title`, in
curly quotes (“Hartley Group wants a pilot”). Each v0.3 kind below
lists its fields by their API names; every field listed is always
present. The severity chip is the notice's own; the expected one is
given for each kind.

- **game_started.** "The game has started." followed by the Read the
  briefing link. The `briefing` field is not shown in the row: the
  drawer holds it.
- **customers_lost.** `segment`, `unhappy`, `other`: "{n customers} in
  {segment} cancelled their subscription: {unhappy} unhappy with the
  service, {other} for other reasons." (n is unhappy plus other,
  worded per Formats: Counts). When one of the two is 0, its part goes
  and the colon with it: "1 customer in Architecture practices
  cancelled their subscription, unhappy with the service." or "…, for
  other reasons."
- **customers_won.** `segment`, `count`, `source`:
  `acquisition` "{n customers} in {segment} subscribed."; `push` "12
  customers in Bakeries subscribed, from the marketing push."
- **billing.** `revenue`, `charges`, `expenses`,
  `balance`, and `invoice_payments` only in a scenario with day-level
  cash, each per Formats: Amount: "Billing: revenue $490.00, hosting
  $60.00, expenses $30.00; cash now $400.00." A batch now comes on any
  day and books only what falls due that day; every part it carries is
  sent, zero when nothing of it was due. `invoice_payments` is in every
  batch of a scenario with day-level cash and absent from every batch
  of any other; an absent part reads as zero. The row shows the parts
  that are not zero, in this order: `revenue` "revenue" (subscription
  revenue), `invoice_payments` "invoice payments", `charges` "hosting",
  `expenses` "expenses" (recurring expenses, payroll included):
  "Billing: invoice payments $3,000.00; cash now
  $3,400.00." / "Billing: expenses $4,000.00; cash now −$600.00." With
  every part zero: "Billing: nothing due; cash now $400.00."
- **action_started.** `kind`, `target`, then `size` for a resize and
  `up_at` when the box is due up: "Restart of App server started." or
  "Resize of App server to vm-2 started.", followed, with `up_at`, by
  " It is due up at 10:42:30 UTC." (Formats: Short time).
- **Reinstall started.** A reinstall, the
  `rebuild_array` that a lost array calls for, is announced by
  `action_started` (its `kind` per Action kinds) with `up_at`, and
  worded as any `action_started`, with no link: "Reinstall of App
  server started. It is due up at 22:40:00 UTC." Without `up_at`, the
  first sentence alone. A rebuild of a degraded array never comes this
  way: it has `rebuild_started`.
- **action_completed.** `kind`, `target`: "Restart of App server
  completed; it is up." / "Resize of App server completed; it is up."
- **objective_met.** `index`, `kind`: "Objective 2 met: At least 8
  customers on Mon 2027-02-15." Without the objective's words:
  "Objective 2 met."
- **objective_failed.** `index`, `kind`: "Objective 2 failed: At least
  8 customers on Mon 2027-02-15." Without the objective's words:
  "Objective 2 failed."
- **offer_received.** `offer`, `title`, `deadline`
  (info): "Offer: “Hartley Group wants a pilot”. Answer by Thu
  2027-02-04 09:00 UTC." (Formats: Minute instant), followed by the
  Read the offer link, which opens the offer by its `offer` id
  ([Notices Strip](#notices-strip): Notice row).
- **offer_accepted.** `offer`, `title` (info): "You
  accepted the offer “Hartley Group wants a pilot”."
- **offer_declined.** `offer`, `title` (info): "You
  declined the offer “Hartley Group wants a pilot”."
- **offer_lapsed.** `offer`, `title` (warning): "The
  offer “Hartley Group wants a pilot” lapsed: it was not answered in
  time."
- **marketing_push_announced.** `segment`, `starts`
  (info): "A marketing push for Bakeries starts Wed 2027-01-20 14:32
  UTC." (Formats: Minute instant).
- **marketing_push_started.** `segment`, `ends` (info):
  "A marketing push for Bakeries has started; it runs until Sat
  2027-01-23 14:32 UTC." (Formats: Minute instant).
- **support_tickets.** `segment`, `count`, `since`
  (warning): "3 support tickets from Accounting firms since 14:12:00
  UTC." / "1 support ticket from Bakeries since Mon 01-11 22:40:00
  UTC." (Formats: Counts; Short time). Never a bare "ticket", in every
  game.
- **social_spike.** `mentions`, those of the last 15
  minutes (warning): "A spike of social mentions: 9 mentions in 15
  minutes."
- **refund_requested.** `segment`, `count`, `amount`
  (warning): "2 refunds requested in Bakeries: $98.00." / "1 refund
  requested in Bakeries: $49.00."
- **renewal_upcoming.** `segment`, `account`,
  `renewal` (a date), `outlook`: `on_track` (info) "Acme & Co in
  Accounting firms renews on Mon 2027-03-01. The account manager
  expects it to renew."; `at_risk` (warning) "Acme & Co in Accounting
  firms renews on Mon 2027-03-01. The account manager thinks it is at
  risk." (Formats: Date). An outlook not listed here falls back to the
  text.
- **account_renewed.** `segment`, `account`,
  `next_renewal` (info): "Acme & Co in Accounting firms renewed its
  contract. Next renewal Wed 2028-03-01." (Formats: Date).
- **account_lost.** `segment`, `account`, `cause`
  (critical, so announced): `unhappy` "Acme & Co in Accounting firms
  did not renew, unhappy with the service. It leaves; invoices already
  sent will still be paid."; `other` "…did not renew, for other
  reasons. It leaves; …".
- **segment_activated.** `segment` (info): "Accounting
  firms is now a customer segment." The segment's label comes from the
  state read the notice triggers ([Stream to Screen](#stream-to-screen):
  Listing re-read); until that read lands, the row shows the notice's
  text, then its wording.
- **game_ended.** `outcome`, `reason`: "The game has ended: won." or
  "The game has ended: lost.", then the reason's short form from the
  result's [Outcome Wording](../result/handoff.md#outcome-wording):
  "The game has ended: lost. Bankrupt: cash fell below the overdraft."
- **Hardware notices.** The thirteen kinds that follow,
  `arrived_on_site` to `action_failed`, come with v0.4, in a game with
  sites, their fields as the master spec names them. Sites and boxes
  are named by their labels from the state's sites. A part model is
  named by the notice's `model_label` ("4 TB NAS hard drive"), never
  looked up. A part (`part`) is named as its row names it
  ([screens/site](../site/handoff.md#part-row): Name), the kind word
  and the part's id, then its box after " of " or its site after
  " at ", from the inventory: "Disk d1 of App server", "Power supply
  p2 of App server", "Switch sw1 at The office", "Internet line line1
  at The office", "UPS ups1 at The office"; a part the inventory no
  longer holds by the notice's `part_label` as sent. The doer, `by`:
  `self` "by you", `remote_hands` "by remote hands", `contractor` "by
  the contractor". The supplier by the notice's `supplier_label`
  ("Fibrelink", "Hartley Properties", "Serverline"), as the Suppliers
  drawer names it
  ([screens/suppliers](../suppliers/handoff.md#supplier-card): Name),
  never by `supplier_kind`. A field a wording reads for one
  clause only, when absent, drops that clause and its punctuation: the
  row never fills in a value the notice does not give. Each row
  carries the link its kind names ([Notices Strip](#notices-strip):
  Notice row). A failure itself never produces a notice: nothing below
  reports a part failing, a power cut or a network outage.
- **arrived_on_site.** `site` (info), "Open site":
  "You are on site at The office."
- **parts_delivered.** `site`, `model_label`, `count` (info),
  "Open site": "2 spares delivered to The office: 4 TB NAS hard
  drive." / "1 spare delivered to …" (Formats: Counts).
- **part_swapped.** `part`, its box or site,
  `model_label` (the spare put in), `by` (info), "Open box" for a part
  in a box, "Open site" otherwise: "Disk d1 of App server swapped by
  the contractor (4 TB NAS hard drive)." / "Switch sw1 at The office
  swapped by you (8-port switch)."
- **part_installed.** `part`, its box or site, `model_label`,
  `by` (info), the link as for a swap: "Power supply p2 of App server
  installed by you (550 W power supply)." / "UPS ups1 at The office
  installed by the contractor (1,500 VA UPS)."
- **line_installed.** `site`, `part` (info), "Open
  site": "The ISP installed Internet line line2 at The office."
- **rebuild_started.** `box`, the rebuild's end (info),
  "Open box": "Rebuild of App server's array started; it ends at
  18:20:00 UTC." (Formats: Short time). Without the end: "Rebuild of
  App server's array started."
- **rebuild_finished.** `box` (info), "Open box":
  "Rebuild of App server's array finished."
- **rebuild_failed.** `box`, `cause` (critical, so
  announced), "Open box": "Rebuild of App server's array failed: the
  array is lost.", except for `replacement_failed`. Then, by `cause`:
  - **Unreadable sector.** `unreadable_sector` adds " A disk could not
    read a sector back (an unrecoverable read error)."
  - **Member failed.** `member_failed` adds " Another disk of the
    array failed during the rebuild."
  - **Replacement failed.** `replacement_failed` has its own whole
    row, the array not being lost: "Rebuild of App server's array
    failed: the replacement disk failed, and the array is still
    degraded."
  - **Other cause.** Any other cause adds nothing, and the row keeps
    its array-lost words: an unlisted cause never sends the row to the
    fallback.
- **reinstall_finished.** `box` (info), "Open box":
  "Reinstall of App server finished."
- **Repair ticket notices.** `ticket_opened`,
  `ticket_updated` and `ticket_resolved` carry `ticket`, the
  supplier's `supplier`, `supplier_kind` and `supplier_label`, `part`,
  `part_label` and `status`. Their row's "Open in Suppliers" opens the
  Suppliers drawer at the notice's `ticket`
  ([Notices Strip](#notices-strip): Suppliers link); repair tickets
  are sent and followed in the Suppliers drawer.
- **ticket_opened.** `part`, `supplier_label` and
  `expected_by` (info), "Open in Suppliers": "Repair ticket opened with
  Fibrelink for Internet line line1 at The office; expected by Wed
  2027-01-13 11:00 UTC." (Formats: Minute instant). Where
  `expected_by` is missing, the clause after the semicolon goes.
- **ticket_updated.** `part`, `supplier_label`,
  `status` (info), "Open in Suppliers", worded by status:
  - **Known incident update.** `known_incident`: "Repair ticket for
    Internet line line1 at The office: known incident, a network
    outage at The office. It closes when the outage ends." The outage's
    site is the part's site in the inventory; when the inventory does
    not hold the part, the row falls back to the text, which the
    server words the same way.
  - **Any other update.** "Repair ticket for Internet line line1 at
    The office: " then the status as sent, underscores as spaces, then
    ".".
- **ticket_resolved.** `part`, `supplier_label`, `status`
  (info), "Open in Suppliers", worded by status, the same four the
  Suppliers drawer shows, a known incident's close included
  ([screens/suppliers](../suppliers/handoff.md#repair-ticket): Status):
  - **Resolved.** `resolved`: "Repair ticket for Internet line line1
    at The office closed: fixed by Fibrelink."
  - **No fault found status.** `no_fault_found`: "Repair ticket for
    Internet line line1 at The office closed: no fault found. Fibrelink
    found it working."
  - **Known incident status.** `known_incident`, the close when the
    outage ends: "Repair ticket for Internet line line1 at The office
    closed: known incident, the outage is over."
  - **Any other status.** "Repair ticket for Internet line line1 at
    The office closed: " then the status as sent, underscores as
    spaces, then ".": "closed: replaced under warranty."
- **[v0.6 changed]** **action_failed.** `kind`, `target`, `reason`
  (warning): `unreachable` "Could not reach App server.", "Open box",
  and nothing more, whatever the action and whatever the cause: the
  row never says why. "Could not reach" is a `.term` (the glossary's
  "unreachable"), the notice's only one: it is the place the player
  meets the word, while a box's "stopped" carries none, so nothing
  there hints whether a box is unreachable or down. `no_replacement` "Rebuild of App server's array
  did not start: no replacement disk is in place yet.", "Open box".
  `array_ok` "Rebuild of App server's array did not start: the array
  is ok.", "Open box". A reason not listed here falls back to the
  text.
- **Durability notices.** The kinds that follow,
  `backup_failed` to `region_outage`, come with v0.5's durability part,
  in a game whose state holds its durability section, with the kinds
  and fields of the master spec (§21.4); a policy's `target` field is
  worded "destination" (Destination, below). Every sentence is the
  backup tool's own report or the provider's, never a hidden figure.
  Naming:
  - **Policy.** By its id, as sent, in parentheses after what it
    copies: "Orders (orders-nightly)".
  - **What.** A data by its label from the state ("Orders"); a box's
    image as "Main database's image"; another policy's copies as
    "orders-nightly's copies".
  - **Destination.** Where a policy writes, always "destination",
    never "target" (a target is a tier's RPO or RTO): an object
    storage or database box by its label ("Backups"), the box itself
    as "Main database itself (a local copy)", removable disks as "the
    removable disks of Office server", one disk as "Removable disk r1",
    a carried one's place as "at Home (offline)", as the Box tab and
    the dialogs name them.
  - **Copy.** By its point in time, as a Minute instant: "the copy of
    Mon 2027-02-08 02:00 UTC"; a point-in-time restore's moment the
    same way.
  - **Figures.** Durations and data sizes per
    [Formats](#formats): Duration; Data size; an expected end per
    Formats: Wait (Expected end), in words: "expected to end about
    14:20:00 UTC".
  - **Open box.** The row's "Open box" opens the box where the player
    reads the outcome: for a run or a test, the box holding what the
    policy copies (its backups are listed there); for a restore, the
    box restored into; for an encryption, the box encrypted. A notice
    naming several boxes, or none, has no link.
  - **Clauses.** A field a wording reads for one clause only, when
    absent, drops that clause and its punctuation, as for the hardware
    notices.
  - **Terms.** None: a notice's text carries no term
    ([screens/glossary](../glossary/handoff.md#where-terms-are-marked)),
    and RPO, RTO, restore test and the rest are marked in the Box tab's
    backups part and the dialogs.
- **backup_failed.** `policy`, `target`, `reason` (warning), "Open
  box"; what the policy copies read from the state's policy: "Backup
  of Orders (orders-nightly) failed: " then, by `reason`:
  - **Destination full.** `target_full` "the destination Backups is
    full."
  - **Destination unreachable.** `unreachable` "the destination
    Backups could not be reached."
  - **Line down.** `line_down` "a line on the way to Backups is
    down." The backup tool's own report: it knows its transfer
    stopped on a line.
  - **Source down.** `source_down` "its source, Main database, did not
    answer." It never says whether the source was down or out of
    reach: from afar the two look alike.
  - **Other reason.** Any other reason falls back to the text.
  - **Reported success.** A broken backup's run reports success and
    raises nothing: no notice says a backup is broken until a test or
    a restore meets one of its copies.
- **shipping_stopped.** `policy`, `target` (warning),
  "Open box": "Continuous backup of Orders (orders-wal) stopped
  shipping log segments to Backups. What is written now is not
  protected until it catches up."
- **shipping_caught_up.** `policy` (info), "Open box": "Continuous
  backup of Orders (orders-wal) caught up: every log segment is
  shipped." (what it copies from the state's policy).
- **test_finished.** `policy`, `from` (the copy's destination), `at`
  (the copy's point in time), `box` (the box tested into), `usable`
  and `duration` (seconds, sent either way, read only when usable),
  all as sent; info when the copy is usable, critical (so announced)
  when it is unusable, as the server sends it; what the policy copies
  read from the state's policy; "Open box" (the source's box). If the
  state no longer lists the policy, the wording falls back to the
  text:
  - **Usable copy.** "Restore test of Orders' copy of Mon
    2027-02-08 02:00 UTC into Test database: usable, restored in 1 h
    12 min. The copy is proved."
  - **Unusable copy.** "Restore test of
    Orders' copy of Mon 2027-02-08 02:00 UTC into Test database: the
    copy is unusable. The backup that made it is broken, though its
    runs reported success." The broken backup is revealed here, and
    only here or by a restore; announced, it reaches a player whose
    eyes are elsewhere at the moment it happens.
- **restore_started.** `box`, `what`, `mode`, `policy`, `from` (the
  copy's destination) and `at` (the copy's point in time, or the
  point-in-time restore's moment), `test` (true for a restore test)
  and `expected_end` (info); a reinstall sends `box`, `what`, `mode`,
  `test` (false) and `expected_end` alone. `expected_end` is the
  first figure of an end that moves (Stream to Screen: Durability
  re-read); the notice keeps the one it was sent with. "Open box",
  worded by mode, a test by Test start:
  - **Full.** `full` "Full restore of Orders on Main database started
    from the copy of Mon 2027-02-08 02:00 UTC; what was written since
    is lost. It is expected to end about 14:20:00 UTC."
  - **Partial.** `partial` "Partial restore of Orders on Main database
    started from the copy of Mon 2027-02-08 02:00 UTC: only what was
    lost. It is expected to end about 14:20:00 UTC."
  - **Point in time.** `point_in_time` "Restore of Orders on Main
    database to Mon 2027-02-08 09:41 UTC started. It is expected to end
    about 14:20:00 UTC."
  - **Image.** An image restore: "Image restore of Main database
    started from the copy of Mon 2027-02-08 02:00 UTC. It is expected
    to end about 14:20:00 UTC."
  - **Reinstall.** A reinstall by the restore button, no usable image
    left: "Reinstall of Main database started: no usable image. It is
    expected to end about 18:40:00 UTC."
  - **Test start.** `test` true: a restore test starting, `box` the
    box tested into, "Open box" the source's box (as `test_finished`):
    "Restore test of Orders' copy of Mon 2027-02-08 02:00 UTC into
    Test database started. It is expected to end about 14:20:00 UTC."
    Its end is `test_finished`, never `restore_finished`. Any restore
    into another box is a test, a restore sent Into another box
    included: `test` is true and nothing of the source is lost.
  - **[v0.6 changed]** **End not known.** `expected_end` `none`: the
    sentence "It is expected to end…" is left out.
- **restore_paused.** `box`, `reason` (warning), "Open box": "Restore of
  Orders on Main database paused: its copy cannot be reached. It
  carries on once it can." Whatever the `reason`, a line down or the
  copy's destination down, the words are the same: the restore waits
  either way. An image restore: "Image restore of Main
  database paused: …".
- **[v0.6 changed]** **restore_resumed.** `box` (info), "Open box": "Restore of Orders on
  Main database resumed." (what is restored read from the box's
  restore in the state), then, when the state or the frame gives an
  expected end, " It is expected to end about 14:20:00 UTC."
- **restore_finished.** `box`, `what`, `mode`, then the achieved RPO
  as `rpo_hours` and `rpo_gb` and the achieved RTO as `rto` (seconds),
  worded as Durations and Data sizes (info), "Open box": "Restore of
  Orders on Main database finished. Achieved RPO: 6 h 40 min of writes
  lost (1.2 GB). Achieved RTO: 3 h 5 min from the loss to service
  back." An image restore or a reinstall: "Image restore of Main
  database finished; it boots." / "Reinstall of Main database
  finished; it boots.", then, on a database box, " Its data is empty
  until restored."
- **[v0.6 changed]** **restore_failed.** `box`, `what`, `reason`, and the
  copy it read, `policy`, `from`, `at`, absent for a reinstall (critical,
  so announced,
  whatever the reason: the box is left without what it was waiting
  for), "Open box": "Restore of Orders on Main database failed."
  Then, by `reason`:
  - **Copy unusable.** `copy_unusable` adds " The copy of Mon
    2027-02-08 02:00 UTC is unusable, found after the whole restore
    time. The backup that made it is broken, though its runs reported
    success."
  - **Power lost.** `power_lost` adds " Main database lost its power.
    The box is as it was before the restore; start it again once the
    power is back."
  - **Region outage.** `region_outage` adds " Main database's cloud
    region went out. The box is as it was before the restore; start it
    again once the region is back."
  - **Array lost during a restore.** `array_lost` adds " Main
    database's array was lost during the restore."
  - **[v0.6 changed]** **Encrypted during a restore.** `ransomware` adds
    " Main database was encrypted by ransomware during the restore."
  - **Other failure.** Any other reason adds nothing, and the row
    keeps its words, as a `rebuild_failed` cause does.
- **box_encrypted.** `box` (critical, so announced), "Open box", one
  notice per box: "Main database is encrypted by ransomware. It is down
  until its image is restored or it is reinstalled; a restart does not
  bring it back."
- **data_lost.** `data`, `cause`, `share` (critical, so announced),
  one notice per data lost, "Open box" (the data's box, from the
  state), then by cause:
  - **Operator's error.** `data_deleted`: "An operator's mistake
    deleted 30% of Orders on Main database. Its copies elsewhere are
    untouched." The whole data (`share` 1): "An operator's mistake
    deleted Orders on Main database. …" (Formats: Percentage).
  - **Ransomware.** `ransomware`: "Ransom note: ransomware deleted
    Orders on Main database, and every copy of it not under an object
    lock or on a carried disk." Each encrypted box has its own
    `box_encrypted`.
  - **Region outage.** `region_outage`: "Orders on Main database is
    lost in the region outage, and every copy of it stored in that
    region."
  - **Array lost.** `array_lost`: "Orders on Main database is lost
    with its array."
  - **Other cause.** Any other cause falls back to the text.
- **region_outage.** `until` (warning), no link: "The
  cloud provider reports a region outage: every cloud box is out of
  reach until Tue 02-09 18:00:00 UTC." (Formats: Short time). Without
  `until`: "… out of reach until further notice."
- **Slow corruption.** A loss the team did not see happen raises no
  notice: no row, no chip, no mark on the map. Customers' support
  tickets are its only sign, and copies taken after it hold it.
- **Restoring or encrypted reasons.** `action_failed` gains two
  reasons, for an action queued before the box became so (warning),
  "Open box": `restoring` "Restart of Main database did not run: a
  restore is writing into it."; `encrypted` "Restart of Main database
  did not run: it is encrypted." (the action's word per Action kinds).
- **Action kinds.** `restart` reads "Restart",
  `resize` "Resize", `rebuild_array` "Reinstall" (its only
  `action_started` is a reinstall), and `reinstall` "Reinstall" too,
  should the server name the action so.
- **Fallback to the text.** A kind not in this list, or a notice whose
  fields the wording cannot use (a field it needs is missing, a field
  it does not know is present, a box, segment, account, offer or site
  id the state does not have, a part neither the inventory nor the
  notice's `part_label` names, a doer or a failed action's reason not
  listed above, an action kind not listed above, an outlook, a
  customers-won source or a lost account's cause not listed above, an
  outcome or end reason the
  result's Outcome Wording does not know, a known incident's part the
  inventory does not hold), shows the notice's `text` as
  the server words it, by interpolation. Its severity chip and time
  are shown as for any notice. Three unlisted values keep the row's
  words instead: a `rebuild_failed` cause and a `restore_failed`
  reason (each adds nothing) and a repair ticket's status (shown as
  sent).

## Without a Game

**[v0.6 changed]** What the screen shows when it has no game to show: Game not found, and
the opening read's Error ([States](#states)). Nothing on it may look
like a game: "■ stopped" says a live game lost a reading, a skeleton
says a read is on its way, and neither is true here.

- **Body.** `.layout-game-body` gets `data-frame="bare"`: one column,
  the stage alone. The `rail` region (`aside.layout-rail`: summary,
  objectives, tab bar, panel) is not rendered, nor is the
  `notices-strip`; the stage is the `map` region alone, holding only its
  message. No skeleton, no "no data", no stat, objective, tab or notice.
- **Top bar.** The product mark only, where shown (while the bar is
  folded it holds nothing; the way home is in the region). No title,
  clock, speed group or actions.
- **Banners and alert strip.** None.
- **Heading.** The message's first line is the page's only `h1`
  (`tabindex="-1"`; headings inherit their type, so it looks as the line
  around it): "Game not found." in Game not found; inside the
  `.load-error`, "Could not load the game." in Error. The map's
  `.visually-hidden` `h2` "Map" is not rendered.
- **Document title.** "Game not found · arch_gm"; "Could not load the
  game · arch_gm". No alert count.
- **Open things close.** Reached while the game was shown (Game not
  found on a later read), every drawer, popover, the View menu and any
  term tip close with it, without returning focus to their opener.
- **Focus.** When this state follows the Loading of a full page load
  (the address typed, a reload), the browser's default; nothing is
  focused. In every other case focus moves to the `h1`, so the message
  is read out: after a page change inside the app, after Error's "Try
  again" (its Loading removed the button), and when the state replaces
  a game that was shown.
- **Leaving it.** Error's "Try again" takes the screen back to Loading,
  which draws the whole frame with its skeletons; a read that succeeds
  then fills it. Game not found has no way back but "Back to games".

## Focus and Keyboard

No single-key shortcuts. Every control is reachable by Tab in reading
order: top bar, banners, alert strip, map, notices strip, rail.

- **On entry.** Focus starts at the top of the page, as for any page
  load; nothing is focused programmatically. After a page change inside
  the app, focus moves to the `h1` (the scenario title, `tabindex="-1"`;
  with no game, the message's, per [Without a Game](#without-a-game):
  Focus).
- **Speed control keys.** The control is one Tab stop (roving
  tabindex, on the pressed option); Left and Right move between
  options, Home and End to the first and last; Enter or Space activates.
  Held options stay focusable.
- **Map keys.** The map is one Tab stop (roving tabindex over its
  segments, frame heads and boxes, starting on the selected box or
  site head, else the first segment). A frame head is a node of its
  frame's first column, just above its boxes, so it comes before them
  in the map's order; a head-only frame is a node of the column it
  stands in (the last box column, or its own when the map draws no
  box), under what stands there, in the player view's site order; the cloud
  frame is not a node. Left and Right move between columns (to the node nearest in
  height), Up and Down within a column, Home and End to the first and
  last node. Enter or Space activates: a box or a frame head toggles
  its selection, a segment opens the Customers tab. Escape deselects
  the selected box or site.
  Focus stays on the map after any of these keys, so the player can
  keep moving across it; the segment's accessible name says it opens
  the Customers tab, and Tab reaches the panel past the notices strip
  and the tab bar. A pointer click on a segment moves focus to the
  segment's heading instead
  ([screens/customers-and-cash](../customers-and-cash/handoff.md#opening-at-a-segment)).
  - **At v0.5's scale.** Columns are call depths, so
    Left and Right still move one column, to the node nearest in
    height; a waypoint is never a node. Third parties are not nodes:
    the keys pass over them. Moving to a node out of view scrolls it
    into view ([Map](#map): Fit); the scroller itself is never a Tab
    stop. In the compact form the keys and the order are the same.
- **Map focus ring.** `rect.map-focus` drawn outside the box (or
  segment) on `:focus-visible`; on a frame head, outside the whole
  frame ([Map](#map): Frame head); the selection brackets and the focus
  ring can show together.
- **Location chip keys.** When it is a button, the
  location chip is one Tab stop, before the map's; Enter or Space opens
  its site, and focus stays on the chip. As a plain span it takes no
  Tab stop.
- **Dots toggle keys.** The map key's dots toggle is one Tab stop, after
  the map key's terms; Enter or Space toggles it, and focus stays on it.
- **[v0.6 changed]** **Map bar keys.** In the Observability view the
  window's stops come before the bar's. After the legend's terms and before
  the dots toggle: the view switch, then the box form, each option a
  Tab stop (as the chart ranges' `.view-switch`); Enter or Space
  presses one and focus stays on it. Switching the view keeps focus on
  the switch, and the map's roving stop keeps its node. In the Lanes
  view the lanes panel's stops come before the map's
  ([screens/lanes](../lanes/handoff.md#focus-and-keyboard)).
- **Tab bar keys.** The tab bar is one Tab stop; Left and Right move and
  select (automatic activation), Home and End to the first and last;
  Tab moves into the panel.
- **[v0.6 changed]** **Switches from the rail and strip.** When a link
  opens the Observability view ([Tab Switching](#tab-switching): Links
  open the window), the window places focus
  ([screens/observability](../observability/handoff.md#focus-and-keyboard):
  Opened by a link). A
  switch from the map leaves focus on the map, except a click on a
  segment, which moves it to the segment's heading
  ([screens/customers-and-cash](../customers-and-cash/handoff.md#opening-at-a-segment)).
- **Open site and Open box focus.** When a notice
  row's "Open site" or "Open box" switches the first tab, focus moves
  to the panel's heading (`tabindex="-1"`): the Site tab's site title
  (`screens/site`) or the Box tab's box heading
  (`screens/box-details`). A switch from a frame head or the location
  chip leaves focus where it was, as a switch from the map does.
- **Read the offer focus.** When a notice row's "Read the
  offer" switches to Offers, the Offers panel places focus on that
  offer ([screens/offers](../offers/handoff.md#opening-the-tab): Open
  on an offer).
- **Objectives list keys.** While the objectives list
  overflows, it is one Tab stop between the objectives' heading and
  the tab bar; Up and Down, Page Up and Page Down scroll it.
- **[v0.6 changed]** **After acknowledging.** When an alert row leaves after its
  Acknowledge, focus moves to the next row's Acknowledge, else to the
  warnings line's first button; after that line's "Dismiss", or when the strip
  is gone, to the speed control's pressed option (x1), since choosing a
  speed is what the player does next.
- **Drawers.** The title button moves focus to the briefing drawer's
  heading; Terms moves focus to the glossary drawer's filter input (it
  is a text filter, `screens/glossary`); Suppliers moves focus to the
  suppliers drawer's heading, and its other openers to the repair
  ticket or the form they open it at
  ([screens/suppliers](../suppliers/handoff.md#focus-and-keyboard):
  Opened plainly; Opened at a ticket; Opened at the form). Escape
  closes any of them and returns focus to the control that
  opened it: the title button, "Terms", "Suppliers", or "View" when the drawer was
  opened from the View menu. Opening the briefing from a notice row
  returns focus to that row's link, and "Open in Suppliers" to its
  own. When the opener of the suppliers drawer is gone (a notice row
  scrolled out of the strip, a part row no longer offering its
  action), focus goes to the Suppliers button, or to "View" while the
  bar is folded.
- **View menu keys.** "View" opens the menu with Enter, Space or Down,
  focus on its first item; Up and Down move between the items, Enter or
  Space activates one, Escape or Tab closes the menu. On closing without
  opening a drawer, focus returns to "View".
- **Popovers.** The run-until popover and the held explanation move
  focus into themselves and close on Escape, returning focus to their
  option (`flows/control-speed`).
- **Escape order.** Escape closes the innermost open thing first: a
  term tip, then a popover, then a drawer, then deselects the box or
  the site, when focus is on the map or in the Box or Site tab panel.
  On the map focus stays on the node; from the panel, which the
  deselection replaces, focus moves to that box or that site's head on
  the map, as the panel's Deselect does.
- **New notices button.** After it scrolls the list to the top, focus
  moves to the newest row (each row is focusable, `tabindex="-1"`).
- **Banner actions.** A banner that appears does not take focus; its
  actions are next in Tab order after the top bar. When the screen
  changes mode (to Watching, Game left or Ended) while focus was on a
  control that is now absent, focus moves to the new banner's first
  action.
  - **Joined from a banner.** When Join game or Join again is
    accepted, its banner goes and the game runs at x1 ("Game resumed
    at x1."): focus moves to the speed control's pressed option, "x1",
    the first thing the player now in charge may change. A refusal
    keeps focus on the button that sent it, its words in the banner;
    one that changes the mode (already joined: Watching) follows the
    rule above.

## Responsive Behavior

The page needs at least `bp-min` wide; below it, it scrolls sideways.
Ranges are those of [ui_common.css](../../ui_common.css) (1.10); the
token overrides of 1.12 apply on their own.

- **Compact.** Rail at its compact `--rail-w`; map nodes at the compact
  `--map-box-w`. Top bar folded ([Top Bar](#top-bar): Order and fit):
  the product mark is hidden; "Suppliers", "Terms" and "Projection" fold into the
  View menu; "Leave game" stays visible, as `.btn-sm`; the clock's main
  line is at `--text-lg`; the title gives way first.
- **[v0.6 changed]** **Standard.** As specified above: the design size.
  Top bar folded, as at compact. The clock's main
  line is at `--text-lg`.
- **Wide.** Wider rail and nodes, taller notices strip (`--notices-h`),
  taller top bar (`--topbar-h`), from the tokens. The clock's main line
  is at `--text-xl`, and the taller bar holds it; the clock
  shows two segments' local times, as at standard. The map's scale
  stays at most 1, so extra width is margin.
- **[v0.6 changed]** **Short.** Notices strip at the short `--notices-h`; one alert row
  before "+n more critical" (`--alert-rows-max`). When two banners show,
  both stay; the map region gives up the height.
- **Map key.** One line at every range and in both
  display modes, the controls at its end; its type is never reduced at
  short (the map region gives up the height). Where the line cannot
  hold the legend and the controls (compact, Projection mode below
  wide), the legend is cut at its end with an ellipsis, its whole text
  the bar's description (`aria-describedby` on the map), and the
  controls never shrink.
- **Compact form by range.** The fit chooses the form
  at the range in use ([Map](#map): Fit), so the same map may open full
  at wide and compact at compact; a resize of the window lays it out
  again and chooses again until the player has pressed a form.
- **Gear chips that do not fit.** A frame head is as
  wide as its frame, so a one-column frame at compact, or in
  Projection mode below wide, may not hold every gear chip on its
  line. The chips then show the known failed ones first, then as many
  others as fit, then "+n" (`text.map-site-sub`) for the rest; a failed
  chip is never hidden behind "+n". The head's accessible name always
  lists every chip, and the Site tab every part. The head's other
  lines cut with an ellipsis; "◉ YOU ARE HERE" is never cut.
- **Projection mode.** `data-display="projection"`: the tokens of 1.13
  apply (larger type, heavier strokes, taller top bar and alert rows,
  no tertiary ink). The range rules above apply as well; the
  right-hand buttons are `.btn-sm`. State stays carried by glyph and
  word as well as hue.
  - **Below wide.** The top bar is folded at standard as well as at
    compact (product mark hidden, the View menu). The game id line
    under the title is hidden (`.topbar-detail`; it stays in the title
    button's accessible name); the clock shows one segment's local
    time, then "+n"; the speed reason line is not shown
    (`.topbar-detail`) and its text moves into a `.tip` on the readout
    column, opened on hover or focus. Its text stays the speed group's
    accessible description, so assistive technology still reads it.
  - **At wide.** The top bar is not folded and shows the game id, two
    segments' local times and the speed reason line, as in the default
    display mode.
  - **Alert rows.** One line, as at every width: the condition is cut
    first ([Alert Strip](#alert-strip): Alert row).

## States

Each state's name is the strategy's ([Edge-case
Mapping](../../strategy.md#edge-case-mapping)) or this screen's own.
Limit reached does not apply here (`screens/alert-rules`).

- **Playing:** this tab holds the lease and the stream is live. Every
  control per [Controls by Mode](#controls-by-mode): Playing.
- **Loading:** on the first load, the layout's frame with `.skeleton`
  blocks: the title, the clock's three lines, the four stats, two
  objective rows, three notice rows (each a `.notice-row` whose three
  columns each hold a `.skeleton` line; the head and its Collapse are
  shown); the map region shows no node. After
  `--skeleton-label-after` without data, a `p.loading-line` "Loading
  the game…" in the map region. No control that changes the game is
  shown until the state is read. A refresh of shown data marks nothing.
- **Error:** the game's state cannot be read on the opening read (an
  error answer that is not a refusal): the map region shows a
  `.load-error`, "Could not load the game." with a "Try again" `.btn`
  and a "Back to games" `.btn-quiet` (the product mark is hidden while
  the bar is folded, so the way home is in the region itself); the
  rest of the screen is [Without a Game](#without-a-game). "Try again"
  goes back to Loading, its skeletons included. A journal that fails to load shows its error inside
  its own part: the notices strip's body holds a `.load-error`, "Could
  not load the notices." with "Try again" (`.btn .btn-sm`); the rest
  keeps working. Each "Try again" follows [A Failed Part's Try
  Again](#a-failed-parts-try-again).
- **Empty:** the notices strip with no notice yet: `.empty-state` "No
  notices yet. The game's messages appear here, newest first: customers
  won or lost, bills, actions finished." The alert strip with no row is
  absent, not empty.
- **Refused:** a refusal shows next to its control, worded from
  `flows/connection` (Refusals in Words): under the speed group, in an
  alert row, in a banner. The UI never retries it.
- **No data:** a gauge per [Gauge Values](#gauge-values): No data.
- **[v0.6 new]** **No reading yet:** a gauge per Gauge Values: No reading
  yet.
- **[v0.6 new]** **Held or not:** only a critical alert holds the speed;
  with warnings alone the speed control is free (`flows/control-speed`,
  Held).
- **[v0.6 changed]** **Not monitored:** the "⊘ not monitored" tag of
  every line that carries calls; on a fan-in, the one tag on its last stretch; a back line's
  "↺ ⊘ not monitored". In the compact form, "⊘" alone, spelled out by the map key and the
  line description. A pinned figure nothing reads on its box. In the
  Lanes view, every lane's reading slot
  ([screens/lanes](../lanes/handoff.md#states)).
- **Not known:** on the map, a gear chip whose part's
  status is not known is quiet, like a working one; a site's power not
  known writes nothing; an array not known shows no array row, except
  the box's own `rebuild` or `reinstall` action, which always shows
  ([Map](#map): Frame head; Box). The head's accessible name says "not
  known" for each such chip. "? NOT KNOWN" itself is the Site and Box
  tabs' (`screens/site`, `screens/box-details`). Never "working",
  never a "no data" hatch.
- **Waiting on a supplier:** nothing on the map marks
  an order in transit or an open repair ticket: they are rows in the
  Site tab (`screens/site`), a repair ticket also in the Suppliers
  drawer (`screens/suppliers`), and their ends arrive as notices
  (`parts_delivered`, `ticket_resolved`). A trip under way is the
  location chip's "travelling" with its arrival
  ([Map](#map): Location chip); its time left is the Site tab's.
- **Action in progress:** the box's progress row and
  `data-busy="true"`; the box's details say the same
  (`screens/box-details`).
- **Restoring:** the box's restore row ("○ Restoring · ≈
  ends 14:20", "○ Restore paused", "○ Testing a copy · ≈ ends 14:20")
  and `data-busy="true"`; its gauges show what its readings give, as
  any box's; the phase and the progress in the Box tab
  ([Map](#map): Box; `screens/box-details`).
- **Partial restore:** the box's restore row ("○ Partial
  restore · ≈ ends 14:20", "○ Partial restore paused") and
  `data-busy="true"`; the box is not `restoring`: it serves, its gauges
  as usual.
- **Encrypted:** the box's "◆ Encrypted" row, steady,
  until an image restore or a reinstall takes its place; what brings it
  back is the Box tab's ([Map](#map): Box; `screens/box-details`).
- **Held:** the faster speeds and Run until shown held, the reason line
  naming the alerts (`flows/control-speed`, Held).
- **Watching:** the Watching banner; controls per [Controls by
  Mode](#controls-by-mode): Watching. In a game with sites, the frame
  heads, the location chip and the notices' "Open site" and "Open box"
  still select and open their tab; the hardware actions are absent
  there as every control that changes the game is.
- **Waiting for its player:** the Waiting banner with Join game;
  controls as Watching. The dots stand still.
- **Ended:** the Ended banner with See the result; controls per
  [Controls by Mode](#controls-by-mode): Ended, frame heads and the
  location chip still selecting as in Watching; a failed part's "Try
  again" enabled ([A Failed Part's Try Again](#a-failed-parts-try-again):
  Ended). Reached from the result or from home's review
  (`flows/game-end`).
- **Connecting:** a failed part's "Try again" per [A Failed Part's Try
  Again](#a-failed-parts-try-again): Connecting; no banner of its own
  (on the first load, the Loading state shows).
- **Reconnecting:** the Reconnecting banner at once; controls
  `aria-disabled` per [Controls by Mode](#controls-by-mode):
  Reconnecting, and a failed part's "Try again" in every mode per [A
  Failed Part's Try Again](#a-failed-parts-try-again): Reconnecting;
  dots still. After `--stale-after` without a frame,
  shown data is marked not current: `data-stale="true"` on the stats
  (" · last known" follows the label's term: "Cash · last known";
  wherever it wraps, the compact `--rail-w` included, the label takes
  two lines and only that stat's value and sub-line move down, so the
  grid's rows go uneven), the gauges and the
  boxes, and the banner gains its "What you see is from…" sentence.
  In a game with sites, the location chip and each frame head (its
  power and gear chips) are marked not current too: `data-stale="true"`
  on `.location-chip` and on each `g.map-site-hit`; a frame head's
  accessible name opens with "Last known: ", the chip's gains ", last
  known" after its visible words
  ([Map](#map): Frame head; Location chip).
- **Server unreachable:** the Unreachable banner in place of
  Reconnecting, with its countdown and Retry now; controls and a failed
  part's "Try again" stay disabled as in Reconnecting; shown data
  stays, marked not current.
- **Game left:** the Game left banner with Join again; controls as
  Watching; a failed part's "Try again" enabled ([A Failed Part's Try
  Again](#a-failed-parts-try-again): Game left); dots still. Its
  causes: `flows/connection`, Game Left.
- **Game not found:** the game id names no game on this server, on the
  opening read or on a later one (the game deleted while shown): in the
  map region, "Game not found." and "There is no game first-server-1
  on this server. It may have been deleted." with "Back to games"
  (`.btn .btn-primary`); the rest of the screen is [Without a
  Game](#without-a-game), whatever was shown before.
- **[v0.6 changed]** **Background tab:** while the page is hidden, the tab title counts
  firing, unacknowledged critical alerts ([Alert Strip](#alert-strip): Tab
  title); the dots stop.
