# Box details: handoff

> **Changes since v0.2**
> - *New:* actions and sizes an accepted offer unlocks appear in place, unmarked ([Components and Content](#components-and-content): Unlocked in place)
> - *New:* the chart's uses for tickets and social mentions ([History Chart](#history-chart))
> - *Changed:* the actions come from the listing's entries targeting a box ([Components and Content](#components-and-content): Data sources)
> - *Changed:* an unlocked action of a kind this interface does not know ([Components and Content](#components-and-content): Other action)
> - *Changed:* "More actions locked" follows the current availability ([Components and Content](#components-and-content): Locked entry)
> - *Removed:* nothing

The rail's "Box" tab panel in `rail-tabs` ([screens/game](../game/handoff.md)):
the selected box's header, the player's action in progress, gauges,
actions, alert rules, size and price, share of the monthly cost, and
history; and the resize confirmation dialog. The game screen owns
selection and tab switching; this panel shows whatever box is selected.
The [History Chart](#history-chart) section is the one specification of
the history chart, used here and by [screens/costs](../costs/handoff.md)
and [screens/customers-and-cash](../customers-and-cash/handoff.md).
Reasoning: [intent.md](intent.md).

## Layout Tree

```
tabpanel "Box"                    (rail-tabs; scrolls in .layout-rail-scroll)
├─ box-none                       (.empty-state; only when no box is selected)
└─ box-details                    (section, aria-labelledby box-title)
   ├─ box-header                  (.panel .spread)
   │  ├─ .cluster
   │  │  ├─ kind-tag              (.kind-tag)
   │  │  ├─ box-title             (h2, .panel-figure)
   │  │  └─ box-id                (.data .ink-2)
   │  └─ deselect                 (.btn .btn-quiet .btn-sm)
   ├─ box-progress                (.panel .stack; only while the player's action is in progress)
   │  ├─ progress-text            (p .data, tabindex -1)
   │  └─ .progress > .progress-fill
   ├─ box-gauges                  (.panel .stack)
   │  ├─ .panel-head "Utilisation"
   │  ├─ gauge-cpu                (.gauge) + range line (.stat-sub)
   │  └─ gauge-mem                (.gauge) + range line (.stat-sub)
   ├─ box-actions                 (.panel .stack-lg; absent in Watching, Ended, Game left)
   │  ├─ .panel-head "Actions"
   │  ├─ reconnect-hint           (.field-hint; while reconnecting or unreachable "Reconnecting…"; while connecting, with a failed listing shown, "Connecting…")
   │  ├─ refusal-orphan           (.field-error, tabindex -1; only when a refused action left the listing)
   │  ├─ action-restart           (.stack)          one per listing entry,
   │  ├─ action-resize            (.stack .field)   in the listing's order
   │  ├─ action-other             (.stack)
   │  ├─ actions-none             (.empty-state; when the listing has none for this box)
   │  ├─ actions-loading          (.skeleton rows, then p.loading-line) / actions-error (.load-error)
   │  └─ action-locked            (p .ink-2; only when more_locked)
   ├─ box-alert-rules             (.panel .spread)
   │  ├─ rules-line               (a .link, or p when no rule)
   │  └─ new-rule                 (.btn .btn-quiet .btn-sm; absent in Watching, Ended, Game left)
   ├─ box-size                    (.panel)
   │  ├─ .panel-head "Size" + .panel-figure (monthly price)
   │  └─ specs                    (dl.facts.data)
   ├─ box-share                   (.panel .stack)
   │  ├─ .panel-head "Share of monthly cost"
   │  ├─ share-text               (p .data)
   │  └─ .share-bar               (aria-hidden)
   └─ box-history                 (.panel .stack-lg)
      ├─ history chart: CPU       (see History Chart)
      └─ history chart: memory
resize-confirmation               (.dialog, modal; see Resize Confirmation)
```

- **Order.** The order above is fixed: what the box is, what the player's
  action is doing to it, how it is doing, what can be done, then the
  slower reading. In the default display mode, the actions sit above
  the fold at `bp-min` × `bp-short` whenever no action is in progress.
  In Projection mode at compact, with a firing alert row in the strip,
  the actions may need a scroll; the panel's one scroll keeps them
  next after the gauges.
- **One scroll.** The whole panel scrolls inside `.layout-rail-scroll`;
  no part of it scrolls on its own, and the dialog is outside the rail.

## Components and Content

- **[v0.3 changed]** **Data sources.** Kind, label, id, size and specs from the state's
  boxes (`GET /v1/games/{id}`); the monthly price and the total monthly
  cost from the state's costs block; gauges from the stream's frames;
  the action in progress from the state's actions in progress; actions
  from the listing (`GET /v1/games/{id}/actions`), its entries whose
  `target_kind` is `box` and whose `target` is this box's id (the
  entries targeting an offer are the Offers tab's,
  [screens/offers](../offers/handoff.md)); alert rules from the alert rules
  (`GET /v1/games/{id}/alerts`). The panel holds no figure the server
  did not send.
- **No box selected.** `box-none`, `.empty-state`: "No box selected.
  Select a box on the map to see its gauges, its actions and its
  history." The word "box" in "No box selected." is a `.term` (box).
- **Kind tag.** `.kind-tag` with the box's kind in words: `server`
  "server", `database` "database"; any other kind shows its id. The
  uppercase comes from `.kind-tag`, not the string.
- **Title.** `h2` in `.panel-figure`: the box's label ("App server").
- **Box id.** `.data .ink-2`: the box's id ("app"), as alert rules name
  it.
- **Deselect.** `.btn .btn-quiet .btn-sm` "Deselect", `aria-label`
  "Deselect App server". Deselects the box (the game screen's
  deselection), which shows `box-none`.
- **Progress line.** `progress-text`, `.data`, from the box's action in
  progress (`kind`, `started_tick`, `done_tick`, and `size` for a
  resize; in the state and the `action` message): restart "Restarting ·
  up at 10:42:30 UTC"; resize "Resizing to vm-2 · up at 10:44:00 UTC",
  the up-at time being `done_tick`'s instant. The up-at time is written per
  [screens/game](../game/handoff.md#formats) (Formats: Short time),
  which also gives it its weekday and month-day when it falls on another
  game day than the clock's: "up at Wed 01-13 00:12:00 UTC". Same words
  as the box on the map.
- **Progress bar.** `.progress` with `.progress-fill`, `role="progressbar"`,
  `aria-valuetext` "Up at 10:42:30 UTC". Its fill is the share of game time
  elapsed between `started_tick` and `done_tick`, drawn from those two
  server ticks (presentation); it moves only as game time moves.
- **Gauges.** `gauge-cpu` labelled "CPU" and `gauge-mem` labelled "MEM",
  `.gauge`, with the same data and states as the box's gauges on the map
  ([screens/game](../game/handoff.md)): last value "23%", the whisker
  from the frame's min to max, "⊘ no data" on a hatched track for no
  data, `data-state="alert"` while one of the player's rules on that
  metric is firing, with "▲" before the value while its alert is
  unacknowledged and "△" once acknowledged. The panel head
  "Utilisation" is marked as a term.
  - **Range line.** Under each gauge, `.stat-sub`: "Range 18 to 31%"
    from the frame's min and max, per
    [screens/game](../game/handoff.md#formats) (Formats: Percentage);
    "No data" when the value is no data. It is the gauge's accessible
    description.
- **Actions heading.** `.panel-head` "Actions", "Actions" marked as a term
  (action).
- **Restart.** For a listing entry of kind `restart`: one `.btn` with the
  entry's `label` ("Restart App server"), and under it `.field-hint`
  "The box is down while it restarts." (its `aria-describedby`). Pressing
  it sends `POST /v1/games/{id}/actions` `{kind: "restart", target, params: {}}`
  at once, with no confirmation; the button is `aria-busy` until the
  answer.
- **Resize.** For a listing entry of kind `resize`: a `.field` whose
  `.field-label` is the entry's `label` ("Resize App server"), then a
  `.select` labelled "New size" (`aria-label`) whose options are the
  entry's `params.size` enum values in the listing's order, each worded
  "vm-2 · 2 vCPU · 4 GB · $30.00/mo"; the first is chosen by default.
  Then `.btn` "Review resize…", which opens the
  [Resize Confirmation](#resize-confirmation) for the chosen size. When
  the enum is empty: `.field-hint` "No other size is available for this
  box." and no button.
- **[v0.3 changed]** **Other action.** A listing entry targeting a box, of a kind this version does not know
  (none in v0.2; in v0.3 only an action kind an offer unlocks could
  be one): with empty `params`, a `.btn` with its `label` that
  sends it like restart; with parameters, its `label` as text and
  `.field-hint` "This interface cannot set this action's parameters yet."
- **[v0.3 new]** **Unlocked in place.** When an accepted offer unlocks
  actions or sizes, the listing re-read that follows the
  `offer_accepted` notice ([screens/game](../game/handoff.md#stream-to-screen):
  Listing re-read) brings them, and they appear where the listing puts
  them: a new action as its own control in the listing's order, a new
  size as one more option of the resize select, in the entry's order.
  Nothing marks them as new (no chip, no highlight, no motion): the
  offer's effects already said what it unlocks. A size the player had
  chosen in the select stays chosen while it is still offered; focus
  stays where it was. An open
  [Resize Confirmation](#resize-confirmation) is not changed by the
  re-read.
- **No actions.** `actions-none`, `.empty-state`, when the listing has no
  entry for this box: "Actions return when the box is up." while the
  player's action is in progress on it; otherwise "No actions are
  available on this box."
- **[v0.3 changed]** **Locked entry.** When the listing's `more_locked` is true, last in
  `box-actions`: `p .ink-2` "⋯ More actions locked", the words "More
  actions locked" a `.term` for "locked action". Inert: no button, no
  link; the term is its only focusable part. `more_locked` is the
  server's, against the current availability, which accepted offers
  widen: the line follows each re-read listing, and goes when the
  listing says nothing is locked any more.
- **Action refusal.** A refused action shows its words in `.field-error`
  under that action's control (its `aria-describedby`), worded from the
  refusal's code per
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words)
  (Refusals in Words). It stays until the player sends another action
  on this box, or another box is selected. Never retried.
  - **Control gone.** When the re-read listing no longer offers the
    refused action (after `action_unavailable`, say), its control
    leaves and the words stay: `refusal-orphan`, a `.field-error` with
    `data-refusal="<kind>"` and `tabindex="-1"`, directly under the
    actions' head (after the "Reconnecting…" hint when it shows). If
    the listing offers the action again while the words stand, they
    return under its control.
- **Alert rules line.** `rules-line`, counting the player's rules whose
  condition names this box's `cpu` or `mem`:
  - **No rule.** `p .ink-2` "No alert rules on this box.", the words
    "alert rules" marked as a term (alert rule).
  - **Rules.** `.link` "Alert rules on this box: 2", then, when any
    applies, " · ▲ 1 firing" (firing, unacknowledged) and " · △ 1
    acknowledged". It opens the Alerts tab
    ([screens/alert-rules](../alert-rules/handoff.md)). A link's own
    words carry no term (`screens/glossary`, The Marking Rules: Never
    on a control's own label).
- **New rule on this box.** `.btn .btn-quiet .btn-sm` "New rule on this
  box": opens the Alerts tab's new-rule form with the observable
  prefilled to this box's CPU (`app.cpu`).
- **Size and price.** `.panel-head` "Size" (marked as a term), with the
  box's monthly price from the costs block in `.panel-figure`:
  "$15.00/mo".
- **Specs.** `dl.facts.data`, two columns: "Size" vm-1, "vCPU" 1, "Memory"
  2 GB, "Disk" 40 GB; the "vCPU" label is marked as a `.term` (vCPU).
  Memory is `ram_mb` written per
  [screens/game](../game/handoff.md#formats) (Formats: Memory): 2048 →
  "2 GB", 512 → "512 MB".
- **Share.** `.panel-head` "Share of monthly cost"; `share-text` "$15.00
  of $80.00 a month": the box's monthly hosting price and the total
  monthly cost, both from the costs block. `.share-bar`, `aria-hidden`:
  one `i` per box in map order, then one for the recurring expenses
  total, each sized by its own costs-block amount (as a flex-grow
  factor: the lengths are presentation, not a figure), the selected box's `i`
  `data-selected="true"`.
- **History charts.** Two history charts ([History Chart](#history-chart)):
  "CPU utilisation" (`<box>.cpu`) and "Memory utilisation" (`<box>.mem`),
  percentages.
- **Figures.** Money is written per
  [screens/game](../game/handoff.md#formats) (Formats: Amount):
  "$1,250.00", "−$12.00"; a figure is never rounded or recomputed.

## Resize Confirmation

The `.dialog` (modal, `showModal`) opened by "Review resize…". Its
backdrop covers the alert strip, so it carries the firing alerts itself.

```
resize-confirmation  (.dialog, aria-labelledby its head)
├─ .dialog-alert-slot     (firing, unacknowledged alerts; empty: hidden)
├─ .dialog-head           "Resize App server"
├─ .dialog-body
│  ├─ comparison          (table .data-table: Now | New size)
│  └─ downtime sentence   (p)
└─ .dialog-foot           Cancel (.btn) · Resize (.btn-primary)
```

- **Title.** `.dialog-head`: the listing entry's `label` ("Resize App
  server").
- **Comparison.** `.data-table` with a header row "", "Now", "New size"
  and the rows "Size" (vm-1 | vm-2), "vCPU" (1 | 2), "Memory" (2 GB |
  4 GB), "Disk" (40 GB | 80 GB), "Monthly price" ($15.00 | $30.00). "Now"
  is the box's current size and its costs-block price; "New size" is the
  chosen enum value's specs and `price_per_month`. No difference, no
  percentage, no total.
- **Downtime sentence.** `p`: "The box will be down while it restarts at
  its new size. It is billed at the new size from now."
- **Buttons.** `.btn` "Cancel" and `.btn-primary` "Resize", in
  `.dialog-foot`. Cancel closes and sends nothing.
- **Sending.** "Resize" sends `POST /v1/games/{id}/actions`
  `{kind: "resize", target, params: {size: "<id>"}}`; it is `aria-busy`
  until the answer, and Cancel stays usable (closing does not withdraw
  a request already sent).
- **Accepted.** The dialog closes; the panel shows the progress line
  "Resizing to vm-2 · up at 10:44:00 UTC" once the state carries it.
- **Refused.** The dialog closes and the refusal's words show under the
  resize action ([Components and Content](#components-and-content):
  Action refusal).
- **Alert slot.** `.dialog-alert-slot` holds one `.alert-row` per firing,
  unacknowledged alert, as in the alert strip
  ([screens/game](../game/handoff.md)), each with its `.btn-alert`
  "Acknowledge" and without the strip's "Rules" (it would switch a tab
  behind the modal); its parts wrap and its condition is shown whole
  (ui_common.css 4.15); beyond `--alert-rows-max` rows, a
  `div.alert-more` holding the plain text "+n more firing", not a
  button, for the same reason. An
  alert that fires while the dialog is open enters it with the strip's
  entering and attention motion; an acknowledged row leaves it.
- **Game ends while open.** The dialog closes without sending; the game
  screen's Ended mode takes over.
- **Selection changes while open.** It cannot: the dialog is modal, and
  Escape closes the dialog before it can deselect.

## History Chart

The one history chart of the UI: a box's `cpu` and `mem` here, the
unbilled hosting in [screens/costs](../costs/handoff.md), and customers,
each segment's customers, MRR and cash in
[screens/customers-and-cash](../customers-and-cash/handoff.md). Each
use names its caption, observable and value kind (percent, count or
money); everything else is here.

**[v0.3 new]** Two more uses, in
[screens/customers-and-cash](../customers-and-cash/handoff.md): each
segment's tickets and the company's social mentions, counts.

```
history-chart          (figure .stack, aria-labelledby the caption's id)
├─ chart-head          (figcaption .chart-head: caption and range switch)
│  ├─ caption          (span data-part="caption", with an id: e.g. "CPU utilisation", term marked by the using screen)
│  └─ range            (.seg-control .view-switch, role="toolbar", aria-label "Range for CPU utilisation")
│     └─ .seg-option ×4   "1 h" · "6 h" · "24 h" · "14 d"   (aria-pressed)
├─ cursor-readout      (.data .ink-2; only while a cursor is shown)
├─ plot                (svg .chart, tabindex 0, role="slider"; data-stale while not current;
│                       in Empty and Error, a div.chart-message in its place)
│  ├─ .chart-plot, .chart-gridline, .chart-axis-label
│  ├─ .chart-zero      (money that goes below zero)
│  ├─ .chart-gap       (each gap)
│  ├─ .chart-line      (the series)
│  ├─ .chart-point     (a lone valued minute between two gaps)
│  ├─ .chart-threshold + .chart-threshold-label  (each player rule)
│  └─ .chart-cursor
└─ summary             (p .chart-summary, id referenced by the plot's aria-describedby)
```

- **Data.** `GET /v1/games/{id}/history/{observable}?from=&to=`: one
  sample per game minute, a value or `null` for no data, from the start
  of the range to the game's current time. The chart draws samples as
  they are; it computes no game figure.
- **Chart head.** `.chart-head` is the figure's `figcaption`, its first
  child (a `figcaption` is a direct child of its `figure`): the caption
  on the left, in a `span`, the range switch on the right. The figure
  is labelled by the caption's `span` (`aria-labelledby`), so its
  accessible name is the caption alone, without the range options.
- **Range.** `.seg-control .view-switch` of four `.seg-option`: "1 h",
  "6 h", "24 h", "14 d"; "24 h" pressed by default. Each chart keeps its own range for
  as long as the game screen is open. Choosing a range re-reads the
  series for it.
- **Y axis.** Two labels, `.chart-axis-label`, at the top and bottom of
  the plot, in a gutter at its left, and a `.chart-gridline` at each
  (placement: ui_common.css 6).
  - **Percent.** Always 0% to 100%.
  - **Count.** From 0 to the top: the larger of the range's highest
    sample and the highest threshold drawn, rounded up to a multiple of
    a step, the step being the largest of 1, 2, 5, 10, 20, 50… (1, 2 or
    5 × a power of ten) that is at most a fifth of that value, and never
    below 1 (presentation). 11 customers give a step of 2 and a top of
    12; a top is never below 1.
  - **Money.** As a count, from $0: $539.00 gives a step of $100 and a
    top of $600.00; $1,262.87 a step of $200 and a top of $1,400.00.
    When a sample or a threshold in the range is below zero, the axis
    runs from that lowest value, rounded down to a multiple of the same
    step, and `.chart-zero` is drawn at $0 with the label "$0".
- **X axis.** `.chart-axis-label` at the left and right ends, under the
  plot, written
  per [screens/game](../game/handoff.md#formats): for 1 h, 6 h and 24 h
  a Short time, "10:42:00 UTC" ("Mon 01-11 10:42:00 UTC" on an earlier
  game day than the clock's); for 14 d a Date, "Mon 2027-01-04". The
  right end is the game's current minute.
- **Series.** `.chart-line`, one point per minute, joined; a `null`
  breaks the line.
- **Lone minute.** A valued minute between two gaps is a `.chart-point`,
  so it shows although no segment joins it.
- **Gaps.** Each gap, a run of consecutive no-data minutes, is a
  `.chart-gap` band, the plot's full height, from half a minute before
  the gap's first minute to half a minute after its last (a one-minute gap is
  one minute wide): a gap, hatched, never a line at zero. Every chart
  draws the `null`s its series holds, whatever its value kind; money
  and counts normally hold none.
- **Coarse ranges.** When a range has more minutes than the plot has
  pixel columns (6 h and up at rail width), each column draws the
  lowest and highest sample of its minutes as a vertical stroke of the
  line, so a one-minute spike survives; a column holding any no-data
  minute also draws its `.chart-gap` band, so a short gap is never
  averaged away.
- **Thresholds.** For each of the player's alert rules whose condition
  compares this observable with a number (`app.cpu>80`, `customers<9`,
  `cash<100.00`), a `.chart-threshold` dashed line at that number across
  the plot, with `.chart-threshold-label` at its right end: the rule id
  ("app-cpu-high"). A `=nodata` rule draws no line. Lines follow the
  rules as they are set and deleted.
- **Cursor.** Hovering the plot, or moving the keyboard cursor, shows
  `.chart-cursor` at that minute and `cursor-readout` "03:10:00 UTC ·
  23%" (the minute as a Short time,
  [screens/game](../game/handoff.md#formats)), or "· no data" in a gap.
  Leaving the plot with the pointer
  hides the hover cursor; a keyboard cursor stays until the plot loses
  focus.
- **Keys.** The plot is one tab stop, `role="slider"`, `aria-valuetext`
  the readout's words. On focus the cursor is on the last minute. Left
  and Right move one minute; Shift+Left and Shift+Right one hour; Home
  the first minute of the range; End the last. The range toolbar is one
  tab stop; Left and Right move between its options, Enter or Space
  chooses.
- **Summary.** `summary`, `.chart-summary`, visible under the plot and
  the plot's `aria-describedby`: "Last 24 h to 10:42:00 UTC: min 12%,
  max 88%, last 23%." then each gap, newest first: "No data
  from 03:00:00 UTC to 03:25:00 UTC." Every time in it is a Short time
  ([screens/game](../game/handoff.md#formats)), so one on an earlier
  game day than the clock's gains its weekday and month-day: "No data
  from Mon 01-11 23:50:00 UTC to 00:10:00 UTC." Min, max and last
  are samples of the series, picked, not computed. Over five gaps, the
  five newest, then "And 3 earlier gaps." ("And 1 earlier gap.") When the
  last minute is no data, "last no data". When no minute in the range
  has a value, each figure is "no data": "Last 24 h to 10:42:00 UTC:
  min no data, max no data, last no data." then the gaps as usual.
- **Value words.** Per [screens/game](../game/handoff.md#formats)
  (Formats: Percentage; Amount): percent "23%"; count "10"; money
  "−$12.00". The readout, the summary and the axis use the same words.
- **Following the game.** While the chart is on screen and the game
  runs, it re-reads the series from its last minute to the game's
  current minute whenever a frame closes a new minute, at most once per
  real second; the range's left edge moves with it. A cursor on the last
  minute stays on the last minute; a cursor elsewhere stays on its
  minute, and goes to the first minute when its minute leaves the range.
  A chart that is not displayed (another tab) does not re-read until it
  is shown. A failed follow-up read keeps the series shown and changes
  nothing on screen; the next minute reads again. Only a failed full
  read (the first, a range change, Try again) shows Error.
- **Loading.** The first read shows the chart frame with a `.skeleton`
  block the size of the plot and the range toolbar usable; after
  `--skeleton-label-after`, the summary reads "Loading…". A range change
  keeps the old series until the new one arrives.
- **Error.** A `div.chart-message` in the plot's place holds a
  `p.ink-1` "Could not load the CPU utilisation
  history." (the caption's words, lower case but for "CPU", "MRR" and
  a box's or segment's label: "the cash history", "the customers in
  Bakeries history") and under it `.btn .btn-sm` "Try again"; the
  range toolbar stays usable. That "Try again" waits while a connection
  is on its way, and reads in Game left and Ended
  ([screens/game](../game/handoff.md#a-failed-parts-try-again)); while
  it waits, a `.field-hint` under it says why: "Connecting…" or
  "Reconnecting…".
- **Younger than the range.** When the game began after the range's
  start, the x axis starts at the game's first minute and its left label
  is "start"; the pressed range stays; the summary opens "Since the
  start, Mon 2027-01-04 · 00:00:00 UTC:" (Formats: Game instant). Before the game, nothing is drawn: it
  is not a gap.
- **Empty.** Before the game's first minute has a sample: a
  `div.chart-message` in the plot's place holds "No history yet: the
  first minute is recorded at 00:01:00 UTC." (the game's first minute,
  as a Short time).
- **Not current.** While reconnecting, after `--stale-after` without a
  frame, the plot has `data-stale="true"` (`.chart[data-stale="true"]`:
  its line in ink-3), the summary gains "Not current: reconnecting.",
  and the chart stops re-reading until the state has been read again.
  While Reconnecting or Server unreachable, a chart's Error "Try again"
  is `aria-disabled="true"`, described by its `.field-hint`
  "Reconnecting…", as a failed journal's
  ([screens/game](../game/handoff.md#a-failed-parts-try-again)); the
  chart is read again once the state has been.

## Focus and Keyboard

- **Selecting a box.** Focus stays where the player selected it (the box
  on the map); the game screen announces the selection and opens this
  tab.
- **Deselect.** Activating "Deselect" moves focus to the box on the map
  that was selected.
- **Escape.** Escape in the panel deselects (the game screen's rule),
  except when a select is open, a term tip is open, or the dialog is
  open: those close first.
- **Restart accepted.** Focus moves to `progress-text`, since the restart
  button leaves with the re-read listing.
- **Restart refused.** Focus stays on the restart button; its
  `.field-error` is read through `aria-describedby` and announced in the
  game screen's polite live region.
- **Refused control gone.** When the re-read listing removes the control
  that holds focus (or "Review resize…", focus's place after a refused
  resize), focus moves to the refusal's words under the actions' head
  ([Components and Content](#components-and-content): Action refusal),
  so it is never dropped to the page. If the player has moved focus
  elsewhere by then, it stays there. When a later re-read offers the
  action again while focus is on those words, focus moves to the
  returned control, which the words now sit under and describe.
- **Dialog opens.** Initial focus on "Cancel"; tab order: the alert
  slot's Acknowledge buttons, Cancel, Resize; focus stays in the dialog.
- **Dialog closes.** On Cancel or Escape, focus returns to "Review
  resize…"; on an accepted resize, to `progress-text`; on a refused
  resize, to "Review resize…".
- **Acknowledge in the dialog.** After the row leaves, focus moves to
  "Cancel". A new row never takes focus.
- **New rule on this box.** Switches to the Alerts tab; the alert rules
  screen places focus in its form.
- **Alert rules line.** Switches to the Alerts tab; the alert rules
  screen places focus.
- **Charts.** Two tab stops per chart: its range toolbar and its plot
  ([History Chart](#history-chart): Keys).

## Responsive Behavior

- **Compact.** `--rail-w` narrows; the specs `dl` keeps two columns; the
  resize `.select` takes the field's full width; the dialog keeps
  `--dialog-w`.
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **Short.** `--chart-h` shrinks; the order keeps the actions above the
  history.
- **Projection mode.** Tokens only: type, `--gauge-h`, `--chart-h`,
  `--stroke-chart` and the focus ring grow; the range line and the
  summary use ink-2, which Projection keeps at full legibility.

## States

- **No box selected.** `box-none` only; the dialog cannot be open.
- **Empty.** The actions show `actions-none`; the alert rules line shows
  "No alert rules on this box."; each chart per
  [History Chart](#history-chart): Empty.
- **Loading.** The header, size, share and gauges come from data the
  game screen already holds and show at once; the actions show two
  `.skeleton` rows until the listing arrives, with a `p.loading-line`
  "Loading…" after `--skeleton-label-after`; each chart per its Loading.
- **Error.** A failed listing read: `box-actions` holds a `.load-error`,
  "Could not load the actions for this box." with `.btn .btn-sm` "Try
  again"; the rest of the panel keeps working. Charts per their Error.
- **Refused.** The refusal's words under the action that caused it, or
  under the actions' head when the re-read listing no longer offers it
  ([Components and Content](#components-and-content): Action refusal).
- **No data.** Each gauge: hatched track, "⊘ no data", range line "No
  data"; the charts draw the gap. Nothing else changes: the actions stay
  as listed.
- **Action in progress.** `box-progress` shown, under the header; the
  actions are as listed (normally `actions-none` "Actions return when
  the box is up."); the gauges show what the frames carry, usually no
  data while the box is down. On the `action_completed` notice
  `box-progress` leaves, and the panel re-reads the state (the new size
  and price) and the listing.
- **Held.** Nothing changes here: holding concerns the speed only, and
  the actions stay usable.
- **Watching.** `box-actions`, `new-rule` and the dialog are absent; the
  rest is complete, the progress line included.
- **Ended.** As Watching; charts stop following. A failed actions
  listing is not shown (the actions are absent); a chart's "Try again"
  reads ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Ended).
- **Game left.** As Watching, until the game is joined again. The
  charts read their history as in Ended, with no connection to wait
  for, and a chart's "Try again" reads
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Game
  left).
- **Reconnecting.** Every control that changes the game (restart, the
  resize select and "Review resize…", Other action's button, "New rule on
  this box", the dialog's Resize and Acknowledge), and the "Try again"
  of a failed actions listing, is `aria-disabled`, described by
  `reconnect-hint`, one `.field-hint` "Reconnecting…" under the
  "Actions" head (the "New rule on this box" button, in another panel,
  points to the same hint). A control keeps its own hint as well:
  Restart's description is "Reconnecting…" then "The box is down while
  it restarts."; after
  `--stale-after` the gauges and the size's monthly price go stale
  (`data-stale="true"` on each `.gauge` and on the price's
  `.panel-figure`); the charts per their Not current.
- **Server unreachable.** As Reconnecting.
- **Connecting.** The controls follow the screen's mode. A failed
  actions listing's "Try again", when `box-actions` is shown, is
  `aria-disabled="true"`, described by `reconnect-hint` with the words
  "Connecting…"; nothing else in the actions is disabled for it. A
  chart's "Try again" waits with "Connecting…"
  ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Connecting).
- **Limit reached.** "New rule on this box" is `aria-disabled` exactly
  when the alert rules screen's own new-rule control is, with the same
  reason as its `.field-hint`
  ([screens/alert-rules](../alert-rules/handoff.md), States: Limit
  reached).
