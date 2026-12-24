# Monitoring: handoff

> **New in v0.6.**

The "Monitoring" section of the observability window
([screens/observability](../observability/handoff.md)): what reads the
player's boxes today, what else could, and installing, subscribing to or
cancelling it. Why: [intent.md](intent.md). The steps around it:
[flows/get-monitoring](../../flows/get-monitoring/handoff.md).

Every visual value is a token or class of
[ui_common.css](../../ui_common.css) (4.54 above all); strings are
verbatim. The products, prices, set-up times and loads are the
scenario's, given by the server; the examples use the starting ones and
invented product names.

## Layout Tree

```
monitoring-section (div.obs-content of the window, data-nav="none")
├─ in-place               (section, aria-labelledby its h3)
│  ├─ head                (.panel .panel-head: h3 "Your monitoring" (tabindex -1) · .panel-figure "$90.00 a month")
│  ├─ ul
│  │  ├─ li.list-row.tool-row     basic metrics (first, always)
│  │  └─ li.list-row.tool-row     one per tool, oldest first
│  │     ├─ .list-row-head   .cluster: .kind-tag · h4 name (tabindex -1) · .chip state   |  cancel (.btn .btn-danger .btn-sm)
│  │     ├─ tool-reads       (.figure-list: the figures' labels)
│  │     ├─ dl.facts         Runs on · Watches · Reading · Cost
│  │     ├─ details          "Boxes watched"  (.coverage table)
│  │     └─ .inline-confirm  replaces the head's button while asking
│  └─ details cancelled      "Cancelled (1)"  (only when any)
├─ to-add                 (section; absent when watching or ended)
│  ├─ head                (.panel .panel-head: h3 "Add monitoring" (tabindex -1))
│  └─ .tool-offers        one article.tool-offer per product, in the server's order
│     ├─ .cluster: .kind-tag · h4 name
│     ├─ p                 what it is, one sentence (the server's)
│     ├─ .figure-list      the figures it gives; those nothing reads yet marked "new"
│     ├─ dl.facts          Runs on · Price · Ready · If it fails
│     └─ choose (.btn .btn-sm) "Install…" or "Subscribe…"
├─ form.tool-form         (in place of the offers' list, while open)
│  ├─ h4 "Install Metrics server"
│  ├─ field-host           (.field > .select "Runs on")       software
│  │  or fieldset boxes    (.choice list "Boxes to watch")    a service
│  │  or field-site        (.field > .select "Site")          the hardware sensor
│  ├─ coverage             (.coverage: Box | Would be watched)
│  ├─ dl.facts summary     Now · Each month · Ready · Uses
│  ├─ form-error           (.field-error)
│  └─ .cluster             confirm (.btn .btn-primary) · "Cancel" (.btn .btn-quiet)
└─ status                 (role=status, .visually-hidden)
```

## Components and Content

- **Source tag.** `.kind-tag`: "SOFTWARE" (bought), "SERVICE" (a
  provider's), "HARDWARE" (the hardware sensor). "HANDMADE" on the basic
  metrics.
- **Basic metrics.** The first row, no button: "Basic metrics", "CPU,
  memory, disk usage", Runs on "every box, for itself: scripts already
  there", Cost "free". Nothing to install, nothing to cancel.
- **Monthly total.** The head's figure: the sum the server gives of the
  tools' monthly fees; at zero, "nothing to pay each month" in
  `.panel-head-state`.
- **State chip.** What the tool's own figures do, never what the tool
  does, and never why:
  - setting up: `.chip .chip-info` "○ SETTING UP", then "ready at
    Wed 01-13 14:20:00 UTC · 23 h left";
  - every box read the last minute: `.chip .chip-neutral` "RUNNING";
  - some read: the same chip, the Reading line saying how many;
  - ready, and nothing read since: `.chip .chip-neutral` "○ NO READING
    YET", never "stopped": no figure was arriving;
  - none read, after it was: `.chip .chip-stopped` "■ FIGURES STOPPED".
- **Runs on.** The box's label, a `.link` that selects it; a service:
  "the provider's own servers, outside yours".
- **Watches.** "6 of 6 boxes", or "5 of 6 boxes · no path to Office
  files"; the sensor: "The office: 9 parts, 2 arrays, the power". Backup
  storage is in no count and in no list: no figure sold here exists for
  it.
- **Reading.** "6 of 6 boxes in the last minute", "4 of 6 boxes in the
  last minute", "none since 14:20:00 UTC"; "not yet" while setting up, or
  while nothing has ever been read. Counted by the server.
- **Cost.** Software: "$180.00 paid on 2027-01-12, nothing each month".
  A service: "$90.00 a month: 6 boxes at $15.00". The fee is the one agreed
  at purchase.
- **Boxes watched.** The `details` holds the coverage table: Box |
  Reading, one row per box in the map's order: "read", "■ stopped", "○ no
  reading yet", "no path from here". The state of its figures alone.
- **Offer.** One `article.tool-offer` per product the listing gives. A
  source with no product is not shown. Its Ready: "1 day after you install
  it", "15 min after you subscribe". Its Price: "$180.00 once", "$15.00 a
  month per box", "$50.00 per site, once". If it fails: "its box down, or
  cut off: every figure it gives stops" (software), "the provider has
  outages too" (a service), "a site cut off: its figures stop" (the
  sensor): the general rule, said before buying, never about a failure
  under way.
- **Figures in an offer.** Each figure's label; one nothing reads for the
  player yet has "new" after it, in `.chip .chip-neutral`. Software and
  the service give the same figures, on boxes and on journeys; the outside
  check is the service's alone. Under the list, `.field-hint`: "A
  journey's figures come with its first box."
- **Hardware sensor.** An offer only where the company has a site whose
  hardware nothing reads. Its form asks the site alone; its figures are
  the site's statuses
  ([screens/observability](../observability/handoff.md#hardware-of-a-site)).
- **Bought twice.** Software may be installed on a second box, never twice
  on one: that box is listed disabled, "(runs it already)". In the form's
  coverage a box something else reads says "● path · read by Metrics
  server too". A box the service already watches is not in its list; with
  none left, the offer's button gives way to "It watches every box."
- **Most tools.** At the server's most (16): "Install…" and
  "Subscribe…" are `aria-disabled`, described by "16 of 16 installed:
  cancel one to add another."
- **Install form.** Opens in place of the offers, the rest of the section
  staying. One at a time.
- **Runs on field.** A `.select` of the boxes the listing offers, in the
  map's order, "Choose a box…" first: nothing is preselected, since the
  choice is the lesson. A box the server refuses is listed disabled with
  its reason after its name ("Backups (not a server)").
- **Coverage before buying.** Once a box is chosen, `.coverage` lists
  every box it could read: "● runs here", "● path" or "– no path", with a
  count above, "From Service C: 6 of 6 boxes." and "It watches every box
  joined to this one by the map's lines, used by calls or not. Customers
  and third parties join nothing." The server computes it; the UI follows
  no line. A box joined to no other reads "From Spare: 1 of 6 boxes,
  itself."
- **Boxes to watch.** A service: one `.choice` per box it does not
  watch yet, all checked, the total under them following each press, as
  the listing prices it; "None" and "All" as `.btn .btn-quiet .btn-sm`.
  At least one. More boxes later is another purchase.
- **Summary.** Now "$180.00", Each month "nothing", Ready "Wed 01-13
  14:20:00 UTC, in 1 day", Uses "8% of one core and 896 MB of Service C's
  memory". Under it, that box's latest CPU and memory, as graphs show
  them, and its size. Memory it does not have is not refused: the figures
  stand side by side and the player judges. A service: Now "$58.06, the
  rest of January", Each month "$90.00: 6 boxes at $15.00, on the 1st",
  Uses "nothing on your boxes".
- **Confirm button.** Names the act and the price: "Install on Service C
  for $180.00", "Subscribe for $90.00 a month", "Install at The office for
  $50.00". `aria-disabled` until a box or a site is chosen, described by
  "Choose the box it runs on." or "Choose the site.".
- **Too little cash.** Never refused, and the form says nothing of it, as
  the hardware order form ([screens/site](../site/handoff.md#shop)): the
  purchase is booked, and the game ends in bankruptcy if the cash falls
  below the overdraft.
- **Accepted.** The form closes; the new row stands last in Your
  monitoring, "○ SETTING UP". The Figures it gives read "○ no reading yet"
  on every graph from then.
- **Refused.** A `.field-error` above the buttons, in the words of
  [flows/connection](../../flows/connection/handoff.md#refusals-in-words);
  a price changed since the listing: "The price is now $200.00. Nothing
  was bought." with the summary updated.
- **Cancel monitoring.** `.btn .btn-danger .btn-sm` "Cancel…", accessible
  name "Cancel Metrics server". It asks in place, `.inline-confirm`,
  saying what is lost, only the lines that apply: "Cancel Metrics server?
  Response time, requests and error rate stop being monitored on 6 boxes.
  4 alert rules on them stop being judged. 2 pinned graphs will read not
  monitored. Past readings stay up to 14 days. The $180.00 paid is not
  returned.", then "Cancel monitoring" (`.btn .btn-danger .btn-sm`) and
  "Keep it" (`.btn .btn-quiet .btn-sm`). A service's last line: "The month
  already paid is not returned." It takes effect at once. A figure another
  tool still reads is not among those lost. The word is "cancel", never
  "stop": a stopped figure is another thing.
- **Cancelled list.** A closed `details` "Cancelled (1)": name, source,
  "2027-01-12 to 2027-02-03", its cost. To have it again, buy it again.
- **Moving a tool.** Not offered: cancel it and install it on another
  box, at its price.

## What Follows a Cancellation

- **Past readings.** Never hidden, kept as long as any reading (14 days):
  the figure's card stays, its line up to the last reading, then open ground
  (`.chart-before`) with "not monitored since 14:20", never the hatch.
- **Pins.** A pinned figure keeps its place and reads "⊘ not monitored";
  the player unpins it. It counts among the three.
- **Alert rules.** Kept, not judged: "⊘ NOT MONITORED"
  ([screens/alert-rules](../alert-rules/handoff.md#states): Not
  monitored).
- **Installed again.** The same figures come back: readings, pins and
  rules resume, the time between left open.

## Focus and Keyboard

- **Section opened.** Focus stays on the section switch; from "See
  monitoring", it goes to the `h3` "Add monitoring".
- **Tab order.** Each tool's Runs on link, Cancel, its details; the
  cancelled list; each offer's button.
- **Form opened.** Focus to "Runs on", to "Site", or to the first box of
  Boxes to watch. Cancel and Escape close it, focus back to the offer's button.
- **Coverage announced.** Choosing a box says the count in `status`:
  "From Service C: 6 of 6 boxes."
- **Accepted focus.** To the new row's `h4`. `status`: "Metrics server is
  setting up. Ready at Wed 01-13 14:20:00 UTC."
- **Cancel question.** Focus to "Keep it"; Escape answers it. After the
  cancellation, focus to the `h3` "Your monitoring"; `status`: "Metrics
  server cancelled."
- **State changes.** Never announced: a tool's figures stopping is said
  nowhere but where they are read.

## Responsive Behavior

- **Compact.** Offers in one column when `--tool-offer-min` does not fit
  twice.
- **Standard.** Offers side by side, as many as fit.
- **Wide.** As standard.
- **Short.** The section scrolls sooner.
- **Projection mode.** Tokens only.

## States

- **Empty.** Only the basic metrics: the row, then the offers. A game that
  sells none: "This game offers no other monitoring." in place of Add
  monitoring, and the not-monitored lines lose "See monitoring".
- **Loading.** The tools come with the state; the offers show
  `.skeleton` rows, then "Loading…".
- **Error.** "Could not load what can be added." and "Try again"; Your
  monitoring stays.
- **Refused.** Per Components and Content: Refused.
- **No data.** "■ FIGURES STOPPED" on the tool; each figure per
  [screens/observability](../observability/handoff.md#states-of-a-figure).
- **No reading yet.** "○ SETTING UP", then "○ NO READING YET" until a
  first minute is read.
- **Limit reached.** Per Components and Content: Most tools.
- **Action in progress.** The confirm is `aria-busy` until answered; no
  second send.
- **Watching.** The rows, no Cancel and no Add monitoring.
- **Ended.** As Watching.
- **Game left.** As Watching.
- **Reconnecting.** The last data stays; "Install…", "Subscribe…", the
  confirms and "Cancel…" are `aria-disabled`, "Reconnecting…".
- **Server unreachable.** As Reconnecting.
