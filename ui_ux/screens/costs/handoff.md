# Costs: handoff

> **Changes since v0.2**
> - *New:* an expense line's due day ([Components and Content](#components-and-content): Expenses table)
> - *Changed:* the ledger's kinds in words ([Components and Content](#components-and-content): Ledger table)
> - *Changed:* where the costs block's due rules come from ([Components and Content](#components-and-content): Data sources)
> - *Changed:* the empty ledger's words ([States](#states): Empty)
> - *Removed:* nothing

The rail's "Costs" tab panel in `rail-tabs` ([screens/game](../game/handoff.md)):
the total monthly cost, the hosting per box, the recurring expenses, the
unbilled hosting and its history, and the ledger. Reasoning:
[intent.md](intent.md).

## Layout Tree

```
tabpanel "Costs"                 (rail-tabs; scrolls in .layout-rail-scroll)
├─ costs-head                    (.panel)
│  └─ .panel-head "Monthly cost" + .panel-figure (total monthly cost)
├─ costs-bill                    (.panel .stack)
│  ├─ hosting table              (table .data-table, caption "Hosting")
│  │  ├─ thead                   Box | Size | Per month
│  │  ├─ hosting row ×box        (tr, data-selected on the selected box's row)
│  │  └─ tr.row-total            "Hosting total"
│  ├─ .share-bar                 (aria-hidden)
│  └─ expenses table             (table .data-table, caption "Recurring expenses")
│     ├─ thead                   Expense | Per month
│     ├─ expense row ×line       (tr)
│     ├─ tr.row-total            "Expenses total"
│     └─ tr.row-total            "Total monthly cost"
├─ costs-unbilled                (.panel .stack)
│  ├─ .panel-head "Unbilled hosting" + .panel-figure
│  ├─ hint                       (p .field-hint)
│  └─ history chart: unbilled    (screens/box-details, History Chart)
└─ costs-ledger                  (.panel .stack)
   ├─ .panel-head "Ledger"
   └─ ledger table               (table .data-table: Time (UTC) | Kind | Label | Amount)
```

- **Order.** Fixed as above: the figure, the bill, what is accruing, what
  has moved.

## Components and Content

- **Data sources.** Every amount from the state's costs block (per box
  monthly hosting price; the recurring expense lines, label and monthly
  amount; the hosting total, the expenses total, the total monthly cost;
  the unbilled hosting), re-read when the state is, except the unbilled
  hosting, which also follows each frame's `unbilled` (business
  figures) as it grows; box labels and size ids from the state's boxes; the ledger
  from the ledger journal, read as every journal is
  ([flows/connection](../../flows/connection/handoff.md#connecting),
  Connecting), and the stream's `ledger` messages.
  The panel adds nothing up.
  - **[v0.3 new]** **Due rules.** An expense line's due rule
    (`first_of_month`, `last_working_day`) from the costs block, when
    the block gives one.
- **Monthly cost.** `.panel-head` "Monthly cost", "Monthly cost" marked
  as a term; `.panel-figure` the total monthly cost, "$80.00".
- **Hosting table.** `.data-table` with `caption` "Hosting" ("Hosting"
  marked as a term) and header cells "Box", "Size", "Per month"
  (`th.num`, over its figures).
  - **Hosting row.** One per box, in the map's order: the box's label
    ("App server"), its size id in `.data` ("vm-1"), and its monthly
    hosting price in `td.num` ("$15.00").
  - **Selected row.** The selected box's row has `data-selected="true"`:
    the raised background and the selection bar, the same mark as the
    map. Its first cell holds `.visually-hidden` "Selected: " before the
    label. No row is marked when no box is selected. Rows are not
    interactive.
  - **Hosting total.** `tr.row-total`: "Hosting total", the costs block's
    hosting total ("$40.00").
- **Share bar.** `.share-bar` under the hosting table, `aria-hidden`: one
  `i` per box in the table's order, then one for the expenses total, each
  sized by its own costs-block amount as a flex-grow factor; the selected
  box's `i` has `data-selected="true"`. The same bar as the Box tab's
  share ([screens/box-details](../box-details/handoff.md), Components and
  Content: Share).
- **Expenses table.** `.data-table` with `caption` "Recurring expenses"
  ("Recurring expenses" marked as a term), header cells "Expense", "Per
  month" (`th.num`, over its figures).
  - **Expense row.** One per recurring expense line, in the costs block's
    order: its label and its monthly amount in `td.num` ("Software
    subscriptions", "$40.00").
  - **[v0.3 new]** **Due day.** When the costs block gives the lines'
    due rules and at least one line is not due on the 1st, each line's
    label cell shows under the label, `span.text-sm.ink-2`, when it is
    paid: `first_of_month` "paid on the 1st", `last_working_day` "paid
    on the last working day"; an unknown rule shows its code in
    `.data`. When every line is due on the 1st, or the block gives no
    rule, no row shows it (as v0.2). The hosting is always billed on
    the 1st and its rows never show it.
  - **Expenses total.** `tr.row-total`: "Expenses total", the costs
    block's expenses total ("$40.00").
  - **Total monthly cost.** The table's last `tr.row-total`: "Total
    monthly cost", the costs block's total ("$80.00").
- **Unbilled hosting.** `.panel-head` "Unbilled hosting" (marked as a
  term), `.panel-figure` the unbilled hosting ("$12.34"): whichever is
  newer by tick, the latest frame's `unbilled` or the costs block's (a
  stopped game sends no frames, so a state read after a reconnection
  wins there).
  Under it `.field-hint` "Hosting used this month, billed on the 1st of
  next month."
- **Unbilled chart.** One history chart
  ([screens/box-details](../box-details/handoff.md#history-chart),
  History Chart): caption "Unbilled hosting", observable `unbilled`,
  money.
- **Ledger heading.** `.panel-head` "Ledger", marked as a term.
- **Ledger table.** `.data-table`, header cells "Time (UTC)", "Kind",
  "Label", "Amount" (`th.num`, over its figures); one row per entry,
  newest first; every entry kept,
  no paging in v0.2.
  - **Time.** The entry's game time, written per
    [screens/game](../game/handoff.md#formats) (Formats: Row time):
    "02-01 00:00:00"; the header says UTC. The full instant (Formats:
    Game instant) is in a `.visually-hidden` span.
  - **[v0.3 changed]** **Kind.** In words: `subscription_revenue`
    "Subscription revenue", `hosting_charge` "Hosting charge",
    `recurring_expense` "Recurring expense", `invoice_payment` "Invoice
    payment", `refund` "Refund", `offer_payment` "Offer payment"; an
    unknown kind shows its code in `.data`.
  - **Label.** The entry's label as sent.
  - **Amount.** `td.num`, signed, per
    [screens/game](../game/handoff.md#formats) (Formats: Amount) with a
    "+" before an amount in: "+$490.00", "−$15.00". The sign, not a
    colour, says in or out.
  - **New entry.** A `ledger` message adds its row at the top at once,
    without motion.
- **Figures.** Money per [screens/game](../game/handoff.md#formats)
  (Formats: Amount).

## Focus and Keyboard

- **Opening the tab.** Focus stays on the tab (the game screen's tab
  rule); the panel's first tab stop is the first term.
- **Tab stops.** The terms, the unbilled chart's range toolbar and plot,
  the ledger's term; the tables and rows are not tab stops.
- **Selection changes.** Marking a row never moves focus.

## Responsive Behavior

- **Compact.** `--rail-w` narrows: the hosting table's "Size" column
  stays; a long label wraps within its cell; the ledger's "Label" column
  wraps, the amount never does.
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **Short.** `--chart-h` shrinks.
- **Projection mode.** Tokens only; `--color-rule` becomes the edge
  colour, so row separators show on a projector.

## States

- **[v0.3 changed]** **Empty.** No recurring expense: the expenses table's body holds one
  row "No recurring expenses.", and its totals still show. No ledger
  entry: `.empty-state` "No money has moved yet. Revenue, invoices,
  hosting and expenses are entered as they fall due." The unbilled
  chart per its Empty.
- **Loading.** The costs block comes with the state the game screen
  already holds, so the bill shows at once; the ledger shows three
  `.skeleton` rows until its first read, a `p.loading-line` "Loading…"
  after `--skeleton-label-after`; the chart per its Loading.
- **Error.** A failed ledger read: a `.load-error`, "Could not load the
  ledger." with `.btn .btn-sm` "Try again", in place of the ledger
  table; the bill and the chart keep working. The chart per its Error.
- **No box selected.** No row has `data-selected`; no share-bar segment
  is in the selection colour.
- **Watching.** Unchanged: the panel has no control that changes the
  game.
- **Ended.** Unchanged; the chart stops following. A failed ledger's
  "Try again" stays enabled and reads the ledger
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Ended).
- **Game left.** Unchanged; a failed ledger's "Try again" stays enabled
  and reads the ledger
  ([screens/game](../game/handoff.md#a-failed-parts-try-again): Game
  left).
- **Connecting.** A failed ledger's "Try again" is
  `aria-disabled="true"`, described by a `.field-hint` "Connecting…",
  last in its `.load-error`
  ([screens/game](../game/handoff.md#a-failed-parts-try-again):
  Connecting).
- **Reconnecting.** A failed ledger's "Try again" is
  `aria-disabled="true"`, in every mode, described by a `.field-hint`
  "Reconnecting…", last in its `.load-error`. After `--stale-after`, the monthly cost and the
  unbilled hosting `.panel-figure`s get `data-stale="true"`
  (`.panel-figure[data-stale="true"]`: ink-2) and their panel heads gain
  " · last known"; the tables keep their values; the chart per its Not
  current (`screens/box-details`, History Chart: Not current).
- **Server unreachable.** As Reconnecting.
