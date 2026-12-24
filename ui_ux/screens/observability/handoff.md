# Observability window: handoff

> **New in v0.6.**

Where the player reads every figure, chooses the graphs kept at hand,
sets alerts on what a graph shows, reviews the backups and installs
monitoring. A view of the game screen's `map` region
([screens/game](../game/handoff.md#map): View switch), beside "Boxes"
and "Lanes". Why it is shaped this way: [intent.md](intent.md). Getting
there and back is [flows/watch-and-pin](../../flows/watch-and-pin/handoff.md).

Three of its sections have their own screens:
[screens/alert-rules](../alert-rules/handoff.md) (Alerts, and the alert
form used here too),
[screens/backup-overview](../backup-overview/handoff.md) (Backups) and
[screens/monitoring](../monitoring/handoff.md) (Monitoring). Every
visual value is a token or class of
[ui_common.css](../../ui_common.css); strings are verbatim; examples use
the game screen's worked example.


## Layout Tree

```
section.obs                       (in region "map", in place of the drawing; aria-labelledby obs-title)
├─ div.obs-head
│  ├─ h2 obs-title                "Observability" (tabindex -1; .term)
│  ├─ section-switch              (.view-switch .seg-control, aria-label "Section":
│  │                              "Graphs" · "Alerts" · "Backups" · "Monitoring")
│  └─ show-on-map                 (.btn .btn-quiet .btn-sm; Graphs, with a box current)
└─ div.obs-body                   (data-nav="none" in Alerts, Backups and Monitoring)
   ├─ nav.obs-nav                 (aria-label "What to watch"; Graphs only)
   │  ├─ div.obs-nav-find         label "Find" (.visually-hidden) + .input (type=search)
   │  └─ ul.obs-nav-list          one tab stop, arrows inside
   │     ├─ li > .obs-nav-item    "All boxes"
   │     ├─ li.obs-nav-caption    "Service" · one item per journey
   │     ├─ li.obs-nav-caption    "Boxes" · one item per box
   │     ├─ li.obs-nav-caption    "Hardware" · one item per site
   │     └─ li.obs-nav-caption    "Business" · its items
   └─ div.obs-content             (the only part that scrolls, with the list)
      ├─ content-head             (.panel .spread; obs-content has data-view="table" for All boxes)
      │  ├─ .cluster: .kind-tag · h3 content-title (tabindex -1) · .data .ink-2 id
      │  └─ range                 (.seg-control .view-switch, role=toolbar "Range")
      ├─ pin-bar                  (.pin-bar, tabindex -1; a box, or All boxes)
      ├─ div.obs-grid             of article.graph-card  (a box, a service item, a business item)
      │  or table.data-table      (All boxes)
      │  or ul of .list-row       (a site)
      ├─ not-monitored            (.panel; what could be read here and is not)
      └─ obs-status               (role=status, .visually-hidden: the results of the player's own presses)

article.graph-card                (aria-labelledby its name)
├─ div.graph-card-head            h4.graph-card-name · .figure · pin (.btn .btn-sm, aria-pressed)
├─ p.field-hint                   the question it answers
├─ svg.chart                      (screens/box-details, History Chart, without its own range)
├─ p.chart-summary
├─ ul card-alerts                 one li per alert rule on this figure
└─ set-alert (.btn .btn-sm) "Set an alert"   or   form.alert-form
```

- **Place.** The window fills the `map` region. The rail stays beside
  it, the notices strip and the map bar under it, the top bar and the
  alert strip over it. It is not a drawer, not a dialog and not another
  browser tab.
- **Headings.** `h2` for the window, `h3` for what is shown, `h4` per
  card.
- **Scrolling.** The list and the content scroll separately; the head,
  the map bar and the page never do.

## Components and Content

### Opening and Closing

- **Opening.** Pressing "Observability" on the map bar's view switch,
  or a link that names what to show: the Box tab's "All graphs", a
  pinned graph's name, "Set an alert" in the Box tab, the alert strip's
  "Graph" and "See alerts", the Lanes panel's "Graphs". What each opens:
  [flows/watch-and-pin](../../flows/watch-and-pin/handoff.md#routing-rules).
- **What it opens on.** By the switch: the section and the item last
  shown on this page; the first time, Graphs on the selected box, or on
  "All boxes" with none selected.
- **Closing.** Pressing "Boxes" or "Lanes" on the same switch. The map
  comes back as it was: its form, its scroll, its selection. There is no
  close button and Escape does not close it: it is a view, as Lanes is.
- **Show on map.** "Show on map", with a box current: switches to the
  Boxes view with that box selected and in view.
- **Not kept over a reload.** A reload opens on Boxes, as the view
  switch says; the pins are kept (Pins: Kept).
- **One selection.** Making a box current in the list selects it, as on
  the map: the Box tab beside shows it, its cost row is marked.
  Selecting a box elsewhere while the window shows Graphs makes it
  current here. Deselecting it makes "All boxes" current. The other
  items select nothing and leave the box selected as it is.

### Watch List

- **Find.** Filters the items by the letters typed, anywhere in their
  label or id, as they are typed; captions with no item left go. Nothing
  matches: "Nothing named "{text}"." in `.empty-state`. Escape empties
  it.
- **All boxes item.** The first item, always: the table of every box
  ([All Boxes](#all-boxes)).
- **Service.** One item per journey ("Log in", with its segment after it
  in `.ink-2` when two share a label): the journey as its customers get
  it, and its outside check
  ([Graphs of a Journey](#graphs-of-a-journey)). One that nothing reads
  opens on its not-monitored line. A journey of a segment not yet active
  is not listed. There is no total over the journeys.
- **Boxes.** Every box, in the map's order (columns left to right, then
  top to bottom), its site after its name in `.ink-2` when two boxes
  share a label.
- **Hardware.** One item per site whose power, parts or arrays the
  player can watch. Absent when there is none.
- **Business.** "Customers", "Support tickets and mentions", "MRR",
  "Cash", "Unbilled hosting": each opens the graphs the game has of
  them. They are the game's own figures, not monitoring, and are never
  marked not monitored.
- **Alert mark.** At an item's end, `.alert-mark`: "▲" while a critical
  alert on one of its figures is firing and unacknowledged, else "!"
  for a warning, else "△" when all its firing alerts are acknowledged.
  Its accessible name adds "critical alert firing", "warning alert
  firing" or "alert acknowledged".
- **Order never moves.** No item moves with a value or an alert.

### Graphs of a Box

- **Cards.** One `.graph-card` per figure the box has or had a reading
  of, in the server's order: CPU, memory and disk usage first, then what
  monitoring adds ([Figure Words](#figure-words)).
- **One range.** The range switch in the content head, "1 h", "6 h", "24
  h", "14 d", "24 h" pressed at first, holds for every graph of the
  window and is kept while the page is open. The cards have no range of
  their own: graphs read together must show the same minutes.
- **One cursor.** Hovering a graph, or moving its keyboard cursor, draws
  `.chart-cursor` at the same minute on every graph shown, each writing
  its own readout.
- **Value.** `.figure` in the card's head: the latest reading, or its
  state in words ([States of a Figure](#states-of-a-figure)).
- **Question.** Under the head, the plain question the figure answers
  ("How busy is its processor?").
- **Chart.** The history chart of
  [screens/box-details](../box-details/handoff.md#history-chart) (axes,
  gaps, thresholds, cursor, keys, summary, states), at `--obs-chart-h`,
  without its caption row. The card's `h4` names it.
- **Off screen.** A card scrolled out of view does not re-read until it
  is back in view, so the cost follows what is on screen.
- **Not monitored here.** Under the grid, when figures exist that
  nothing reads on this box: "⊘ Not monitored here: response time,
  requests, error rate." No empty card is drawn for them, and nothing
  says the player should have them.
  A figure that does not exist for this box (logged warnings on a box no
  journey starts at, disk usage on a server) is named nowhere.
- **Nothing at all.** Backup storage (cloud object storage), for which no
  figure exists: "Nothing is measured on this box. What it holds is in
  Backups.", "Backups" a `.link` to that section. It is not marked "not
  monitored": nothing is missing.
- **How many cards.** As many as the server describes for the box; no
  layout here counts on a number. A figure described during a game joins
  the end.

### Graphs of a Journey

- **Cards.** Requests, error rate and response time of the whole journey,
  every box included, a request that timed out counting as an error. No
  Pin: pins are a box's.
- **Beside the box's.** A box's response time leaves out the boxes it
  calls, the journey's takes them in: their questions say so
  ([Figure Words](#figure-words)), and no total is drawn from the parts.
- **Outside check answer.** With the outside check, one `.list-row` over
  the cards: "Outside check", its answer in words ("answered", "no
  answer"), since when, its alerts and "Set an alert", which opens the
  form in the Alerts section
  ([screens/alert-rules](../alert-rules/handoff.md#opening-the-section):
  Open the form on a figure). An answer is not a quantity: no graph.
- **Outside check time.** Then a card "Outside check: response time", its
  line broken where there was no answer.
- **Not monitored line.** "⊘ Not monitored: the outside check." A journey
  is monitored when its first box is: "⊘ Not monitored: monitoring on API
  gateway, its first box, reads it." With "See monitoring".

### All Boxes

- **Table.** `.data-table` in a `.table-scroll.obs-table`, which scrolls
  both ways in the height left by the pin bar: one row per box in the
  list's order, its head and its first column staying in view. Columns:
  "Box", then one per figure read on at least one box, in the cards'
  order, right-aligned ("CPU", "Memory", "Disk usage", "Response time").
  A figure read on no box has no column; the not-monitored line under
  the table names it.
- **Cells.** `.figure`: the latest value or its state; "–" where the
  box's kind has no such figure (disk usage on a server), its accessible
  text "does not apply". An alert on the figure marks its cell "▲ 96%"
  or "! 84%".
- **Box cell.** A `.link` button with the box's label: makes that box
  current. Its accessible name "Graphs of {label}".
- **No sorting.** The rows keep the list's order: at speed, a sorted
  table would move under the pointer. The marks point at what an alert
  found.

### Pins

- **What a pin is.** A graph kept at hand: shown in the Box tab
  ([screens/box-details](../box-details/handoff.md#pinned-graphs)) and,
  as its latest value, on the box on the map
  ([screens/game](../game/handoff.md#map): Gauges). Three at
  most per box (`--pins-max`), figures of that box only.
- **Pin button.** In each card's head on a box: `.btn .btn-sm` "Pin",
  `aria-pressed`, its accessible name "Pin CPU on App server". Pressed,
  it pins at the end; pressed again, it unpins. Nothing is sent to the
  server and the game is not changed, so it works in every mode.
- **Full.** With three pinned, each unpressed Pin is
  `aria-disabled="true"`, described by "3 of 3 pinned: unpin one to pin
  another." Pressing it all the same shows those words in the bar, in
  place of the count, until the next pin or unpin.
- **Default.** One selection of up to three figures holds for every box
  that has no selection of its own. At a game's start: CPU, memory, disk
  usage. A figure the default names and a box's kind cannot have is
  skipped on that box; one nothing monitors there shows as not
  monitored.
- **A box's own.** The first pin or unpin on a box following the default
  gives that box its own selection: the default's, with that change.
- **Bar on a box.** `.pin-bar`: "Pinned: " (the group's accessible name "Pinned graphs of App server") then one
  `.pin-chip` per graph with its "×" (accessible name "Unpin CPU"), then
  the count "2 of 3", then whose choice it is:
  - following the default: "The default for all boxes.";
  - its own: "This box's own." and two buttons in one `.cluster`, which
    wraps whole: "Make this the default" and "Use the default".
- **Empty selection.** Nothing pinned: "Nothing pinned."
  and the same buttons, "Make this the default" `aria-disabled`,
  described by "Pin a graph first."
- **Make this the default.** At once: the default becomes this box's
  selection, this box follows it, and every box following the default
  shows it. Boxes with their own selection keep it. The bar
  then says "Default changed on 5 boxes. 2 keep their own pins." with
  "Apply to all boxes" when any keeps its own.
- **Use the default.** Drops the box's own selection.
- **Apply to all boxes.** Asks inline, `.inline-confirm
  .inline-confirm-neutral`: "Replace the pins of Main database and API
  gateway with the default?" (over three names, "the pins of 7 boxes"),
  "Replace" and "Cancel". Replacing drops every box's own selection.
- **Bar on All boxes.** "Default pins: CPU, memory, disk usage." then
  "5 boxes follow it, 2 have their own." and "Apply to all boxes" when
  any has its own.
- **No bar.** Service, Hardware and Business items have no Pin and no
  bar.
- **Announced.** `obs-status` says the result of each: "CPU pinned on
  App server, 2 of 3.", "Default changed on 5 boxes."
- **Kept.** In this browser, per game (`localStorage`,
  `archgm.pins.<game id>`): a reload and a return keep them; another
  browser, a watcher's included, has its own. A box or a figure that no
  longer exists is skipped.

### Alerts on a Graph

- **Alerts listed.** `card-alerts`: one `.cluster` per rule on this figure:
  its state chip with its level, its condition in short ("above 95%,
  average over 5 min"), Acknowledge when it is firing and
  unacknowledged, Delete. Chips, words, buttons and the delete question
  are [screens/alert-rules](../alert-rules/handoff.md#rule-list)'s.
- **Set an alert.** `.btn .btn-sm` "Set an alert", accessible name "Set
  an alert on App server CPU": opens the alert form in the card, its
  Watch fixed to this figure
  ([screens/alert-rules](../alert-rules/handoff.md#alert-form)). One form
  is open at a time in the window: opening another closes an untouched
  one; otherwise the button just pressed is replaced, where it stands, by
  an `.inline-confirm`: "Discard the alert you were writing on Main
  database CPU?" (with no figure chosen yet, "Discard the alert you were
  writing?"), "Discard" and "Keep writing".
- **No alert to set.** On a figure nothing monitors any more (States of a
  Figure: Cancelled), "Set an alert" is absent: the server would refuse
  it. The rules already on it stay listed. On a figure with no reading
  yet it is present.
- **Thresholds drawn.** Each rule's threshold is a line on the graph,
  dashed for critical, dotted for warning, labelled "▲ 95%" or "! 80%",
  with " avg 5 min" when the rule watches an average. While the form is
  open its values are drawn too (`data-draft="true"`).
- **Average against readings.** The graph draws each minute; a rule on
  an average compares the average, so a minute above the line need not
  fire it. The rule's observed value is the average, and says so.

### Hardware of a Site

- **Status rows.** One `.list-row` per status the player can watch (each
  part, each array, the power), as the alert form names it, with its
  value in words ("1, degraded"), its alerts and "Set an alert", which
  opens the form in the Alerts section, as the outside check's answer
  does. No graph: a code is not a quantity. A part ordered in play joins
  the end.

### Monitoring Section

- **Own screen.** [screens/monitoring](../monitoring/handoff.md): what
  reads the player's boxes, what else could, and buying or cancelling it.
- **See monitoring.** The not-monitored line ends with "See monitoring"
  (`.link`), which opens it on what can be added. Absent when the game
  sells none, and in Watching and Ended.

## States of a Figure

The policy is the strategy's
([Edge-case Mapping](../../strategy.md#edge-case-mapping)); these are its
words. The server says how a figure arrives, by one of five names; the UI
never infers it, and never says why.

| State | Arrives as | Value (`.figure`) | Graph | Pinned in the Box tab |
|---|---|---|---|---|
| Never monitored | `not_monitored`, no past reading | "⊘ not monitored" | no card; named in the not-monitored line | the words, no chart |
| No reading yet | `waiting` | "○ no reading yet" | an empty plot: "No reading yet." | the words, an empty plot |
| Reading | `arriving` | "84%" | the line | the value, the chart |
| Zero | `arriving` | "0%", "0 ms", "0 a minute" | the line on the axis | as any reading |
| No requests | `nothing_to_measure` | "– no requests" | the line, open where there was none, no hatch | the words, the chart |
| Stopped | `stopped` | "■ stopped" | the line, then the hatch from the last reading to now | the words, the hatch |
| Cancelled | `not_monitored`, with past readings | "⊘ not monitored" | the line up to its last reading, then open ground: "not monitored since 14:20" | the words, no chart |

- **Last reading.** Stopped, the card's summary opens "Stopped. Last
  reading 84% at 14:20:00 UTC."
- **Before the first reading.** Minutes before a figure was first read
  have no ground (`.chart-before`) and the words "not monitored before
  14:00": never the hatch, which would say something failed.
- **During setup.** The same words, whatever the wait: when the
  monitoring is ready is in the Monitoring section, not on each graph.
- **No requests.** The minute was read and no request came, so there is
  no response time and no error rate. Never the hatch, never "stopped",
  never "0 ms". The requests' own graph reads "0/s" beside it. In the plot
  the line breaks with open ground, without words
  ([screens/box-details](../box-details/handoff.md#history-chart): No
  requests). The words are the server's, by figure: the outside check's
  response time reads "– no answer", a backup figure of a data without a
  policy "– no policy".
- **Read again.** The value returns; the gap stays hatched.
- **Same for every cause.** A crashed box, a box out of reach and
  monitoring that died all read "■ stopped". No word, colour or hint
  tells them apart.
- **Many at once.** Monitoring software is installed once, on a
  box the player chooses, and watches every box it has a path to along
  the map's lines, while the network lets it reach them; when its
  box dies, every figure it gave stops in the same minute, across boxes.
  The basic metrics of the boxes still up keep arriving.
  Each graph, cell, pin and gauge then says "■ stopped" for itself. All
  boxes keeps its columns and order, so whole columns read "■ stopped"
  beside those another source still reads: the pattern is there to be
  seen, and no banner or message states it (the Alerts section counts the
  rules it cannot judge, without tying them together). The window never says
  on a figure which box its monitoring runs on.

## Figure Words

Labels, questions, units, short names, order and whether a figure can
stop come from the server with the list of figures: a figure added or
dropped changes no screen. The words below are the ones it should send.

| Figure | Question | Value | Short name |
|---|---|---|---|
| CPU | How busy is its processor? | "84%" | CPU |
| Memory | How full is its memory? | "41%" | MEM |
| Disk usage | How full is its disk? | "62%" | DISK |
| Requests | How many requests arrive here? | "41.2/s" | REQ |
| Error rate | What share of them does this box fail? | "0.4%" | ERR |
| Response time | How long does a request spend in this box, without the boxes it calls? | "240 ms" | RESP |
| Disk busy share | How much of its disk's working capacity is used? | "35%" | IO |
| Logged errors | How many errors did its software log? | "12/min" | LOGE |
| Logged warnings | How many slow answers did its software log? | "3/min" | LOGW |
| Requests of a journey | How many times is it asked for? | "4.1/s" | none |
| Error rate of a journey | What share of customers' requests fail? | "0.4%" | none |
| Response time of a journey | How long do customers wait, every box included? | "310 ms" | none |
| Outside check | Does it answer, seen from outside? | "answered", "no answer" | none |
| Outside check: response time | How long does it take, seen from outside? | "290 ms" | none |

- **Logged errors and warnings.** Counts, nothing more: no text, no type,
  no cause, no link to a list. Two graphs, never one figure. Always
  "logged warning" or "logged error" in full: a warning alert is another
  thing.
- **Logged warnings' box.** The first box of a journey alone logs them,
  one per answer slower than the journey's threshold; no other box has the
  figure.
- **Error rate and logged errors.** Two figures that may differ; each
  card's question says what it counts. A journey's first box also logs
  what failed further on.

## Focus and Keyboard

- **Tab order.** The section switch, Show on map, Find, the list (one
  stop), the range, the pin bar, the cards in order (for All boxes, the
  table's scroller when it overflows, then its links), then the map bar.
- **Opened by the switch.** Focus stays on the switch, which stands after
  the window; `obs-status` says "Observability, shown before this
  switch."
- **Opened by a link.** Focus goes to what the link names: a card's
  `h4` (`tabindex="-1"`), scrolled into view and marked
  `data-target="true"`; the form's warning value; or the section's
  heading.
- **List keys.** Up and Down move between items across captions, Home and
  End to the first and last; Enter or Space makes the item current and
  keeps focus on it. In Find, Down goes to the first item left.
- **Show on map.** Focus goes to the box on the map.
- **Discard question.** Focus goes to "Keep writing", which goes to the
  unfinished form where it is, on its graph or at the top of the Alerts
  section, with focus on its first filled field; "Discard" opens the new
  form; Escape restores the button and its focus. When the new form was
  asked for from outside the window, the question stands above the
  unfinished form's buttons, and Escape answers "Keep writing".
- **Card stops.** The name's term, Pin, the plot, each alert's buttons, Set an alert.
  Nothing else in a card is a stop.
- **Plot keys.** As the history chart's; the shared cursor follows.
- **Pinning.** Focus stays on Pin. After "×" on a chip, to the next
  chip's "×", else to the bar.
- **Default buttons.** After "Make this the default" or "Use the
  default", to the bar, whose words are the result. After "Replace",
  the same; after "Cancel", back to "Apply to all boxes".
- **Form focus.** As
  [screens/alert-rules](../alert-rules/handoff.md#focus-and-keyboard):
  closing returns to Set an alert.
- **Box cell activated.** Focus goes to the new box's `h3`.
- **Escape.** Closes the innermost open thing: a tip, a delete, replace or discard
  question, the form, the text in Find; then deselects, as the game
  screen's Escape order.
- **Not announced.** Values changing are never a live region; an alert is
  announced by the alert strip alone.
- **Graphs in words.** The summary gives the figure's state, last,
  lowest and highest reading and its gaps; All boxes is a real table
  with row and column headers.

## Responsive Behavior

- **Compact.** `--obs-nav-w` narrows; two columns of cards; the heading
  and the section switch share one line.
- **Standard.** Two columns of cards.
- **Wide.** `--obs-nav-w` widens; three columns.
- **Short.** `--obs-chart-h` shrinks; the content scrolls sooner.
- **Projection mode.** Tokens only: fewer columns (`--obs-card-min`).

## States

Each state's name is the strategy's.

- **Empty.** Backups or alerts with none: their screens' words.
- **Loading.** The list and values come from what the game screen holds
  and show at once; each graph loads per the history chart.
- **Error.** A graph that cannot be read: its card's chart message with
  "Try again"; the other cards keep working.
- **Refused.** Only the alert form and the alerts' buttons send:
  [screens/alert-rules](../alert-rules/handoff.md#states).
- **No data.** "■ stopped", per [States of a Figure](#states-of-a-figure).
- **No reading yet.** Per States of a Figure.
- **Zero.** Per States of a Figure: a reading like any other.
- **No requests.** Per States of a Figure.
- **Not monitored.** The not-monitored line; an item nothing reads shows
  it alone, with the item's question.
- **Not yet known.** A business figure no frame has carried: "not yet
  known", as [screens/customers-and-cash](../customers-and-cash/handoff.md#states).
- **Limit reached.** Set an alert is `aria-disabled`, described by "128 of
  128 alert rules: delete one to set another." (the server's limit).
- **Watching.** Everything reads; Pin works. Set an alert, Acknowledge
  and Delete are absent.
- **Ended.** As Watching; the graphs stop following.
- **Game left.** As Watching, until the game is joined again.
- **Reconnecting.** The last data stays; after `--stale-after` each
  figure reads "last known 84%" (`data-stale="true"`) and each graph is
  not current. Set an alert, Acknowledge and Delete are `aria-disabled`,
  "Reconnecting…"; the list, the range and Pin keep working.
- **Server unreachable.** As Reconnecting.
- **Many boxes.** At 64 boxes the list and the table scroll, and Find
  reaches a box by name; nothing is hidden behind a page or a "more".
