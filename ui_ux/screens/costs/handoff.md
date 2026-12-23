# Costs: handoff

> **Changes since v0.5**
> - *Changed:* a monitoring tool's monthly fee is a service fee ([Components and Content](#components-and-content): Service fees table)
> - *New:* the ledger's word for monitoring bought once ([Components and Content](#components-and-content): Kind of a monitoring purchase)
> - *Changed:* words that follow from the above ([Components and Content](#components-and-content): Unknown kind)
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
│  │  ├─ hosting row ×box        (tr, data-selected on the selected box's row;
│  │  │                           a site box's row per Site box row)
│  │  └─ tr.row-total            "Hosting total"
│  ├─ .share-bar                 (aria-hidden)
│  ├─ service fees table         (only when the costs block has a
│  │                              service fee row; table .data-table,
│  │                              caption "Service fees")
│  │  ├─ thead                   Service | Per month
│  │  └─ service fee row ×line   (tr: an internet line or a support contract)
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
  - **Due rules.** Each line of the costs block's
    `recurring_expenses` carries its `due`: `first_of_month` or
    `last_working_day`.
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
  - **Site box row.** A box on a site is owned, not
    billed hosting: the costs block gives its hosting as 0, labelled
    `owned`. Its "Per month" cell reads "Owned, no hosting charge" in a
    `span.ink-2` inside its `td.num`, in place of an amount; its size
    cell shows the size id as any row. The row stays, so every box on
    the map has its line of the bill; selection marks it as any row.
  - **Object storage row.** Cloud object storage is
    billed per GB stored, averaged over the month and charged on the
    1st with the hosting. Its row: the box's label ("Backups"), in the
    size cell `span.data` "per GB-month · $0.023" (the price from the
    costs block), and in "Per month" the amount the costs block gives
    for it: before the 1st, the server's month-to-date estimate (the
    month's stored GB-days so far × its price) as "$9.48 so far" with
    the "≈ estimate" marking of the Estimate state after it (one "≈"
    only); when the block gives none (the month's first minutes),
    "Billed per GB stored" in a `span.ink-2`. The hosting total and the monthly cost
    are the server's, as they come. The ledger's charge on the 1st is
    the server's line, as labelled ("Hosting: Backups, 412.3
    GB-month"). A NAS is owned: the Site box row's "Owned, no hosting
    charge".
  - **Hosting total.** `tr.row-total`: "Hosting total", the costs block's
    hosting total ("$40.00").
- **Share bar.** `.share-bar` under the hosting table,
  `aria-hidden`: one `i` per box in the table's order, then one per
  service fee row in the Service fees table's order, then one for the
  expenses total, each sized by its own costs-block amount as a
  flex-grow factor (a site box's `i`, at no amount, takes no length); the selected
  box's `i` has `data-selected="true"`. The same bar as the Box tab's
  share ([screens/box-details](../box-details/handoff.md), Components and
  Content: Share).
- **Service fees table.** Each internet line and each
  support contract is a monthly cost row of the costs block, a service
  fee. The table is shown when the block has at least one; a game with
  neither has none, with nothing in its place. Between the share bar
  and the expenses table: `.data-table` with `caption` "Service fees"
  ("service fee" marked as a term), header cells "Service", "Per month"
  (`th.num`, over its figures).
  - **Service fee row.** One per internet line or support contract, in
    the block's order: the label the server gives (the internet line's
    or the support contract's: "Office internet line", "App server
    support contract") and its monthly amount in `td.num` ("$45.00").
    No due day: service fees are paid on the 1st, as the hosting.
  - **[v0.6 new]** **Monitoring fee row.** One per monitoring service, in
    the block's order: its label ("Watchtower monitoring") and its
    monthly amount. Software bought once has none: its price is a ledger
    line. Two purchases of one service are two rows.
  - **Landlord's line.** A line on shared premises has no row: the
    rent covers it, and the costs block books no service fee for it.
    The UI adds no row of its own for it, priced or "not billed".
    When the landlord's lines are a game's only lines and it has no
    support contract, the table is not shown.
  - **No service fees total.** The table has no total row: the UI adds
    nothing up. The total monthly cost, which includes the service
    fees, stays the expenses table's last row, the block's own figure.
- **Expenses table.** `.data-table` with `caption` "Recurring expenses"
  ("Recurring expenses" marked as a term), header cells "Expense", "Per
  month" (`th.num`, over its figures).
  - **Expense row.** One per recurring expense line, in the costs block's
    order: its label and its monthly amount in `td.num` ("Software
    subscriptions", "$40.00").
  - **Due day.** When at least one line's `due` is not
    `first_of_month`, each line's
    label cell shows under the label, `span.text-sm.ink-2`, when it is
    paid: `first_of_month` "paid on the 1st", `last_working_day` "paid
    on the last working day"; an unknown rule shows its code in
    `.data`. When every line is due on the 1st, no row shows it (as
    v0.2). The hosting is always billed on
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
  - **[v0.6 changed]** **Kind.** In words: `subscription_revenue`
    "Subscription revenue", `hosting_charge` "Hosting charge",
    `recurring_expense` "Recurring expense", `invoice_payment` "Invoice
    payment", `refund` "Refund", `offer_payment` "Offer payment",
    `hardware_purchase` "Hardware purchase", `travel` "Travel",
    `remote_hands_fee` "Remote hands fee", `contractor_fee` "Contractor
    fee", `service_fee` "Service fee";
  - **[v0.6 new]** **Kind of a monitoring purchase.** "Monitoring
    purchase", for software or a hardware sensor paid once (the code is
    the server's); a service's payments are "Service fee".
  - **[v0.6 changed]** **Unknown kind.** An unknown kind shows its code
    in `.data`. A cell is a value, so it carries no term: "remote
    hands", "contractor", "hardware purchase", "travel cost" and
    "service fee" are in the glossary drawer.
  - **Durability kinds.** `storage` "Storage": cloud
    object storage, per GB-month on the month's mean stored size,
    booked on the 1st with the hosting; `egress` "Egress": data leaving
    the cloud for a site, booked as it moves, once the month's 100 GB
    free are used; `courier` "Courier": one trip of a carried disk, at
    its site's travel cost, as the server books it. Each row's Label is the server's
    as sent (which object storage, which transfer, which disk and
    site); the UI adds nothing to it. No costs block row comes with
    them beyond the object storage row: egress and couriers follow
    from what policies and restores move, not from anything rented, so
    they are read in the ledger, and "egress" and "courier" are in the
    glossary drawer.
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

- **Empty.** No recurring expense: the expenses table's body holds one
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
