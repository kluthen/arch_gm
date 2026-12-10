# Customers and cash: handoff

> **Changes since v0.2**
> - *New:* a contract segment's accounts, the lost ones listed apart ([Components and Content](#components-and-content): Accounts)
> - *New:* a segment's tickets ([Components and Content](#components-and-content): Tickets)
> - *New:* an activated segment ([Components and Content](#components-and-content): An activated segment)
> - *New:* social mentions ([Components and Content](#components-and-content): Social mentions)
> - *New:* the next 30 days ([Components and Content](#components-and-content): Next 30 days)
> - *New:* receivables ([Components and Content](#components-and-content): Receivables)
> - *New:* what the panel needs read again ([Components and Content](#components-and-content): Re-read)
> - *New:* the accounts' button keys ([Focus and Keyboard](#focus-and-keyboard): Show all accounts)
> - *New:* the estimate state ([States](#states): Estimate)
> - *New:* a signal not yet known ([States](#states): Not yet known)
> - *Changed:* the panel's parts and their order ([Layout Tree](#layout-tree): Order)
> - *Changed:* where each figure comes from ([Components and Content](#components-and-content): Data sources)
> - *Changed:* a segment's head, facts and chart: kind, MRR, the annual plan's price, won from pushes ([Components and Content](#components-and-content): Segment)
> - *Changed:* figures in accounts ([Components and Content](#components-and-content): Figures)
> - *Changed:* the tab stops and updates ([Focus and Keyboard](#focus-and-keyboard): Tab stops; Updates)
> - *Changed:* long lists ([Responsive Behavior](#responsive-behavior): Compact; Short)
> - *Changed:* the new parts' states ([States](#states): Empty; Loading; Error; Watching; Ended; Reconnecting)
> - *Removed:* nothing

The rail's "Customers" tab panel in `rail-tabs`
([screens/game](../game/handoff.md)): customers in total and per
segment, MRR, cash and the overdraft, each with its history chart.
Satisfaction is hidden and has no place here. Reasoning:
[intent.md](intent.md).

**[v0.3 new]** Each segment also shows its kind, its MRR and its
tickets; a contract segment lists its accounts; social mentions follow
the segments; the next 30 days and the receivables follow the cash.

## Layout Tree

```
tabpanel "Customers"             (rail-tabs; scrolls in .layout-rail-scroll)
├─ cc-customers                  (.panel .stack)
│  ├─ .panel-head "Customers" + .panel-figure (total)
│  └─ history chart: customers   (screens/box-details, History Chart)
├─ cc-segments                   (.panel .stack-lg)
│  ├─ .panel-head "Segments"
│  └─ segment ×n                 (section id "segment-<id>", aria-labelledby its h3)
│     ├─ segment-head            (.spread)
│     │  ├─ segment-name         (v0.3 changed; div: h3.section-title, tabindex -1, then .kind-tag)
│     │  └─ .panel-figure        (the segment's customers; v0.3 changed: "3 accounts" for contract)
│     ├─ segment-facts           (v0.3 changed; dl.facts.data: Price, MRR, Local time, Won from marketing pushes)
│     ├─ segment-accounts        (v0.3 new; contract only; .stack)
│     │  ├─ h4.bold "Accounts"
│     │  ├─ hint                 (p .field-hint)
│     │  ├─ .account-list        (ul, id "accounts-<segment id>"; the active accounts)
│     │  │  └─ .account-item ×k  (li)
│     │  │     ├─ account-head   (.spread: .account-name, outlook .chip)
│     │  │     └─ account-facts  (dl.facts.data: Users, Contract value, Term, Invoicing)
│     │  ├─ show-all             (.btn .btn-quiet .btn-sm; only past --account-list-initial)
│     │  └─ lost-accounts        (only with a lost account; .stack)
│     │     ├─ h5.caps.ink-3 "Lost"
│     │     ├─ .account-list     (ul, id "lost-accounts-<segment id>")
│     │     │  └─ .account-item .account-lost ×j  (li: .account-name, p.account-loss)
│     │     └─ show-all-lost     (.btn .btn-quiet .btn-sm; only past --account-list-initial)
│     ├─ segment-tickets         (v0.3 new; only when hello lists <segment>.tickets; .stack)
│     │  ├─ .spread: "Tickets, last hour" + .panel-figure
│     │  └─ history chart: <segment>.tickets
│     └─ history chart: <segment>.customers
├─ cc-social                     (v0.3 new; only when hello lists social; .panel .stack)
│  ├─ .panel-head "Social mentions" + .panel-figure
│  ├─ hint                       (p .field-hint)
│  └─ history chart: social
├─ cc-mrr                        (.panel .stack)
│  ├─ .panel-head "MRR" + .panel-figure
│  └─ history chart: mrr
├─ cc-cash                       (.panel .stack)
│  ├─ .panel-head "Cash" + .panel-figure
│  ├─ overdraft                  (dl.facts.data: Overdraft)
│  ├─ bankruptcy sentence        (p .field-hint)
│  └─ history chart: cash
├─ cc-upcoming                   (v0.3 new; .panel .stack)
│  ├─ .panel-head "Next 30 days"
│  ├─ hint                       (p .field-hint)
│  └─ upcoming table             (table .data-table: Date | Movement | Amount)
└─ cc-receivables                (v0.3 new; .panel .stack; when it shows: Receivables)
   ├─ .panel-head "Receivables" + .panel-figure (the total)
   └─ receivables table          (table .data-table: Account | Amount | Issued | Due)
```

- **[v0.3 changed]** **Order.** Fixed as above; segments in the player
  view's order, which is the map's top-to-bottom order. Within a
  segment: its head, its facts, its accounts, its tickets, its
  customers chart. A part the game does not have (accounts, tickets,
  social mentions) is absent, and the parts after it close up.

## Components and Content

- **[v0.3 changed]** **Data sources.** The panel computes no figure.
  - **Business figures.** Customers in total, MRR and cash from the
    stream's frames (business figures) and the state.
  - **Segments.** Each segment's `label`, `kind`, `price_per_month`,
    `billing_period`, `annual_price`, `utc_offset` and `won_push` from
    the state's segments; its customers from the frames' `segments`
    (the state's `customers` until the first frame).
  - **MRR per segment.** The segment's MRR from the frames' business
    observable `<segment>.mrr`, a top-level key of the frame named by
    the observable (the state's segment `mrr` until a frame carries it:
    a segment not yet active has no key in the frames).
  - **Account fields.** A contract segment's `accounts`, each with its
    `label`, `users`, `contract_value`, `term_months`, `renewal`,
    `invoicing`, `payment_terms_days`, `outlook` and `status` (with
    `lost_at` and `cause` for a lost one), from the state's segment,
    which lists every account the game has had, lost ones included.
  - **Signals.** The latest value of `<segment>.tickets` and of
    `social` from the frames, which carry them as business figures,
    top-level keys named by the observable. The state does not carry
    them: until a frame does, each is Not yet known (States).
  - **Cash timing.** The next 30 days from the state's `upcoming`, the
    receivables from its `receivables` (`total` and `invoices`).
  - **Costs block.** The overdraft, from the state's costs block.
  - **Histories.** From `GET /v1/games/{id}/history/{observable}`.
- **[v0.3 new]** **Re-read.** The accounts and the cash timing change
  only when the state is read again
  ([screens/game](../game/handoff.md#stream-to-screen), Stream to
  Screen: State re-read). This panel needs that re-read on a `ledger`
  message; on the notices `renewal_upcoming`, `account_renewed`,
  `account_lost`, `segment_activated` and `offer_accepted`; and when
  the game clock passes 00:00 UTC (the daily batch issues invoices and
  moves the next 30 days even on a day it books nothing). Between
  re-reads the panel shows what it last read.
- **Customers.** `.panel-head` "Customers" ("Customers" marked as a
  term), `.panel-figure` the total ("10").
- **Customers chart.** History chart, caption "Customers", observable
  `customers`, count.
- **Segments heading.** `.panel-head` "Segments", "Segments" marked as a
  term (segment).
- **Segment.** One `section` per segment, `id` "segment-" + its id:
  - **[v0.3 changed]** **Segment head.** `h3.section-title` the
    segment's label ("Bakeries"), then on the line under it the
    segment's kind in `.kind-tag`: "SELF-SERVE" for `self_serve`,
    "CONTRACT" for `contract`, an unknown kind as sent (upper case by
    the class). At the right, `.panel-figure`:
    - **Self-serve figure.** Its customers, "10", `aria-label` "10
      customers".
    - **Contract figure.** Its customers, which are its accounts, with
      the word: "3 accounts" ("1 account").
    The count is the latest frame's `segments` entry, as the map
    segment's is ([screens/game](../game/handoff.md#stream-to-screen),
    Stream to Screen: Frame), so it agrees with the map and the total.
  - **[v0.3 changed]** **Price.** Self-serve only: `dl` row "Price",
    by the segment's `billing_period`:
    - **Monthly.** `month`, or none: `price_per_month` and " a month
      per customer": "$49.00 a month per customer".
    - **Annual plan.** `year`: `annual_price` and " a year per
      customer": "$490.00 a year per customer". The segment's MRR row
      gives the monthly figure; the UI divides nothing.
    A contract segment has no price row: each account has its own
    value.
  - **[v0.3 new]** **Segment MRR.** `dl` row "MRR", the segment's MRR:
    "$490.00" for Bakeries; "$1,000.00" for Accounting firms with Acme
    & Co alone. The word is not marked as a term here: the MRR panel
    marks it.
  - **Local time.** `dl` row "Local time", "10:42 (UTC+01:00)": the game
    time shifted by the segment's `utc_offset`, written per
    [screens/game](../game/handoff.md#formats) (Formats: Local time). It
    follows the game clock.
  - **[v0.3 new]** **Won from marketing pushes.** Self-serve only: `dl`
    row "Won from marketing pushes", the segment's `won_push` since the
    start: "12"; "0" before any push.
  - **Segment chart.** History chart, caption "Customers in
    Bakeries", observable `<segment>.customers`, count.
  - **[v0.3 new]** **Contract segment chart.** For a contract segment
    the same chart's caption is "Accounts in Accounting firms".
- **[v0.3 new]** **Accounts.** A contract segment only, after its
  facts: `segment-accounts`, a `.stack`.
  - **Accounts heading.** `h4.bold` "Accounts", "Accounts" marked as a
    term (account).
  - **Accounts hint.** Under the heading, `.field-hint` "Soonest renewal
    first. An account's outlook shows 30 days before its renewal.",
    "outlook" marked as a term (outlook) in the panel's first contract
    segment only. It also says why an account may have no chip.
  - **Active and lost.** An account whose `status` is `lost` is listed
    in the Lost part below; every other account (`active`, or a status
    this version does not know) in the list under the hint.
  - **Account order.** `.account-list` (`ul`) of `.account-item`
    (`li`), soonest renewal first; accounts renewing at the same
    instant keep the player view's order.
  - **Account head.** A `.spread`: `.account-name` the account's label
    ("Acme & Co"), then its outlook chip:
    - `on_track`: `.chip .chip-info` "○ ON TRACK";
    - `at_risk`: `.chip .chip-warn` "△ AT RISK";
    - no `outlook` (before the term's first renewal notice): no chip,
      and nothing in its place.
  - **Outlook name.** The chip's words are preceded by a
    `.visually-hidden` "Renewal outlook: ", so the item reads "Acme &
    Co, Renewal outlook: at risk". The chip is static text, never a
    button.
  - **Users.** `dl` row "Users", "120".
  - **Contract value.** `dl` row "Contract value", the account's
    `contract_value` (per year) per [screens/game](../game/handoff.md#formats) (Formats:
    Amount), then " a year": "$12,000.00 a year".
  - **Term.** `dl` row "Term", `term_months`, then
    "renews" and the `renewal` date per
    [screens/game](../game/handoff.md#formats) (Formats: Date): "12
    months, renews Tue 2027-06-01"; "1 month, renews …" for one month.
  - **Invoicing.** `dl` row "Invoicing", `invoicing` in words
    ("Annual", "Quarterly", "Monthly"; an unknown period as sent in
    `.data`), a comma, then `payment_terms_days` as "net" and the days:
    "Quarterly, net 60"; with 0 days, "Monthly, net 0".
  - **Account terms.** On the panel's first account only, "Users",
    "Contract value", "Term", "Invoicing" and the "net …" words are
    marked as terms (user, contract value, term, invoice, payment
    terms); on every other account they are plain text, so ten accounts
    do not add forty tab stops.
  - **Show all.** When the segment has more active accounts than
    `--account-list-initial`, the list shows that many, then
    `show-all`, `.btn .btn-quiet .btn-sm` "Show all 10 accounts" (the
    active accounts, as the segment's figure counts them), with
    `aria-expanded="false"` and `aria-controls` the list's id. Pressed,
    the list shows every account and the button reads "Show fewer",
    `aria-expanded="true"`. Its state is kept per segment while the
    game screen is open. At `--account-list-initial` accounts or fewer
    the button is absent.
  - **No account.** A contract segment with no account shows, in place
    of the list, `p.ink-2` "No accounts. Accounts join only through
    offers." With lost accounts only, the line reads "No active
    account. Accounts join only through offers.", and the Lost part
    follows it.
  - **Lost part.** After the active list and its button,
    `lost-accounts`, a `.stack`, present only when the segment has a
    lost account: `h5.caps.ink-3` "Lost", then a `ul.account-list`
    (id "lost-accounts-" + the segment's id) of `li.account-item
    .account-lost`, the most recent loss first (latest `lost_at`);
    accounts lost at the same instant keep the player view's order.
  - **Lost item.** The account's label in `.account-name` (ink-2 by
    the class), then `p.account-loss`: "Lost", the `lost_at` date per
    [screens/game](../game/handoff.md#formats) (Formats: Date), then
    the cause in the result's words: "Lost Tue 2027-06-01 · unhappy
    with the service" (`unhappy`), "Lost Tue 2027-06-01 · for other
    reasons" (`other`); a cause this version does not know as sent, in
    `.data`. No chip, no facts and no terms: the account has no outlook
    or renewal any more, and the segment's figures no longer count it.
  - **Show all lost.** Counted apart from the active list, with the
    same rule: past `--account-list-initial` lost accounts, the Lost
    list shows that many, then `show-all-lost`, `.btn .btn-quiet
    .btn-sm` "Show all 7 lost accounts", `aria-expanded="false"`,
    `aria-controls` the Lost list's id; pressed, "Show fewer",
    `aria-expanded="true"`. Its state is kept per segment, apart from
    the active list's.
  - **An account that left.** An account lost at renewal moves, at the
    next read, from the active list to the top of the Lost part,
    without motion; the `account_lost` notice says it. An account an
    accepted offer adds takes its place in the active list's order the
    same way.
- **[v0.3 new]** **Tickets.** Only when the stream's `hello` lists
  `<segment>.tickets`; after the accounts (contract) or the facts
  (self-serve):
  - **Tickets figure.** A `.spread`: `span.text-sm` "Tickets, last
    hour", "Tickets" marked as a term (support ticket), and
    `.panel-figure` the latest value ("4"), `aria-label` "4 tickets in
    the last hour".
  - **Tickets chart.** History chart, caption "Tickets from Bakeries,
    last hour", observable `<segment>.tickets`, count.
- **[v0.3 new]** **An activated segment.** A segment an accepted offer
  activates appears in its place in the player view's order at the
  next read, without motion; the `segment_activated` notice says it.
- **[v0.3 new]** **Social mentions.** Only when the stream's `hello`
  lists `social`; after the segments:
  - **Social head.** `.panel-head` "Social mentions" ("Social
    mentions" marked as a term), `.panel-figure` the latest value
    ("3"), `aria-label` "3 social mentions in the last hour".
  - **Social hint.** `.field-hint` "Mentions of the company in the
    last hour, all segments together."
  - **Social chart.** History chart, caption "Social mentions, last
    hour", observable `social`, count.
- **MRR.** `.panel-head` "MRR" ("MRR" marked as a term), `.panel-figure`
  "$490.00".
- **MRR chart.** History chart, caption "MRR", observable `mrr`, money.
- **Cash.** `.panel-head` "Cash" ("Cash" marked as a term),
  `.panel-figure` "$800.00"; a negative balance "−$120.00".
- **Overdraft.** `dl` row "Overdraft" ("Overdraft" marked as a term),
  the costs block's overdraft: "$500.00".
- **Bankruptcy sentence.** `.field-hint`, "Bankruptcy" marked as a term:
  "Bankruptcy if cash falls below −$500.00: the game is lost." The bound
  is the overdraft as sent with a minus sign; with an overdraft of
  "0.00": "Bankruptcy if cash falls below $0.00: the game is lost."
- **Cash chart.** History chart, caption "Cash", observable `cash`,
  money: its zero line shows when cash in the range goes below $0.
- **[v0.3 new]** **Next 30 days.** After the cash, `cc-upcoming`:
  - **Upcoming head.** `.panel-head` "Next 30 days"; no figure (a total
    would be a sum the UI computed).
  - **Upcoming hint.** `.field-hint` "Money the company knows will move
    in the next 30 days. Revenue and hosting are estimates: they change
    as customers come and go."
  - **Upcoming terms.** In the hint, "estimates" is marked as a term
    (estimate).
  - **Upcoming table.** `.data-table`, header cells "Date", "Movement",
    "Amount" (`th.num`, over its figures); one row per `upcoming` row,
    in the order sent (date order); rows on the same date keep that
    order. Rows are not interactive.
  - **Upcoming date.** The row's `date`, the 00:00 UTC instant of the
    day the movement is booked (RFC 3339), as its UTC date per
    [screens/game](../game/handoff.md#formats) (Formats: Date): "Fri
    2027-01-29", in a `.nowrap` cell. Never converted to the browser's
    time zone, which would move it to the day before west of UTC.
  - **Movement.** The row's `kind` in the ledger's words
    ([screens/costs](../costs/handoff.md#components-and-content):
    Ledger table: Kind), a colon, then its `label` as sent:
    "Subscription revenue: Bakeries, billing day 14", "Invoice payment:
    Acme & Co", "Recurring expense: Salaries". The kind says which way
    and why; the label says whose. An unknown kind shows its code in
    `.data`.
  - **Upcoming amount.** `td.num`, the row's `amount`, signed as the
    ledger's amounts are: "+$490.00", "−$40.00".
  - **Estimate mark.** A row whose `estimate` is true has, after its
    amount in the same cell, `span.estimate` holding the word
    "estimate": the cell reads "+$490.00 ≈ estimate". The "≈" comes
    from the class and is not read; the word is. It is a table cell, so
    the word is not marked; the hint above marks it.
  - **Long list.** The table shows the first `--upcoming-initial`
    movements, then a `.btn .btn-quiet .btn-sm` "Show all 42
    movements" (the count of `upcoming` rows), which shows the rest and
    becomes "Show fewer"; focus stays on the button. Anniversary
    billing can list a movement for most days of the month per
    segment.
- **[v0.3 new]** **Receivables.** After the next 30 days,
  `cc-receivables`. It shows when the game has a contract segment or
  the player view lists a receivable; otherwise it is absent.
  - **Receivables head.** `.panel-head` "Receivables" ("Receivables"
    marked as a term, receivable), `.panel-figure` the receivables'
    `total`; the UI never adds the rows up.
  - **Receivables table.** `.data-table`, header cells "Account",
    "Amount" (`th.num`), "Issued", "Due"; one row per entry of
    `invoices`, soonest `due` first, the same due date in the order
    sent. Rows are not interactive.
  - **Receivable account.** The label of the `account` in its
    `segment` ("Acme & Co"), from that segment's `accounts` in the
    state, which keeps a lost account (its invoices are still paid);
    an account the state does not list shows its id in `.data`. When the
    game has more than one contract segment, followed by `.ink-2` " ·
    {segment label}".
  - **Receivable amount.** `td.num`, the invoice's `amount`, unsigned:
    "$3,000.00" (owed to the company, not cash yet).
  - **Receivable dates.** `issued` and `due` per
    [screens/game](../game/handoff.md#formats) (Formats: Date), each in
    a `.nowrap` cell: "Fri 2027-01-01", "Tue 2027-03-02".
- **[v0.3 changed]** **Figures.** Per
  [screens/game](../game/handoff.md#formats) (Formats: Amount; Counts):
  money "−$120.00", counts as whole numbers, accounts as "1 account",
  "3 accounts".

## Opening at a Segment

- **From the map.** When the game screen opens this tab for a segment
  activated on the map, the panel scrolls that segment's `section` to
  the top of the scroll area, at once (no smooth scroll). Focus then
  depends on how the segment was activated:
  - **Pointer.** A `click` event on the segment (a mouse or a touch)
    moves focus to the segment's `h3`.
  - **Keys.** Enter or Space handled by the map's keys leaves focus on
    the map, on that segment, so the player can keep moving across it
    ([screens/game](../game/handoff.md#focus-and-keyboard): Map keys).
- **From the tab.** The panel opens at its top and focus stays where
  the game screen leaves it.
- **Unknown segment.** An id the panel does not have opens at the top.

## Focus and Keyboard

- **Segment heading.** Focusable by script only (`tabindex -1`), so
  "Opening at a Segment" can place focus; never a tab stop.
- **[v0.3 changed]** **Tab stops.** In document order: the terms (the
  first account's included), each contract segment's "Show all"
  buttons (the active list's, then the Lost part's), and each chart's
  range toolbar and plot (two per chart, the
  tickets and social charts included). The tables, their rows and the
  account items are not tab stops.
- **[v0.3 new]** **Show all accounts.** Enter or Space presses it;
  focus stays on the button as its words change. After "Show fewer",
  the button is scrolled into view if the shorter list left it outside
  the scroll area. If the button disappears while focused (an account
  left and the segment is back to `--account-list-initial` accounts or
  fewer), focus goes to the segment's `h3`. The Lost part's button
  behaves the same; it never disappears, since a lost account stays.
- **[v0.3 changed]** **Updates.** A figure that changes, an account
  that appears or leaves, a row of the next 30 days or of the
  receivables never moves focus and is not announced; the game
  screen's summary and notices announce what they announce.

## Responsive Behavior

- **[v0.3 changed]** **Compact.** `--rail-w` narrows; a long segment
  label wraps above its figure; the `dl` rows keep label and value on
  one line, except an account's Term and Invoicing values, which wrap
  within their `dd`. An account's outlook chip goes under its name when
  both do not fit on one line. In the next 30 days the movement wraps,
  the amount never does, and the estimate mark goes under the amount
  in its cell. A lost account's loss line wraps within its line. In the
  receivables, the Issued column is dropped and its
  date shows under the Due date in the same cell, `.ink-2`, as "issued
  Fri 2027-01-01".
- **Standard.** As designed.
- **Wide.** `--rail-w` widens; nothing reflows.
- **[v0.3 changed]** **Short.** `--chart-h` shrinks; with several
  segments the panel scrolls, and the total customers stays first. A
  long account list, active or lost, stays at `--account-list-initial`
  until the player asks for all; the next 30 days list every movement,
  and the panel
  scrolls.
- **Projection mode.** Tokens only.

## States

- **[v0.3 changed]** **Empty.** A segment, or the whole service, with
  no customer shows "0", never an empty state: zero customers is a
  value, and so are zero tickets and zero mentions. A contract segment
  without accounts shows its No account line. The next 30 days with no
  movement: `.empty-state` "Nothing is due in the next 30 days." in
  place of the table. The receivables with no open invoice:
  `.empty-state` "No invoice is waiting to be paid." in place of the
  table. Each chart per
  [History Chart](../box-details/handoff.md#history-chart): Empty.
- **[v0.3 changed]** **Loading.** The figures, the accounts, the next
  30 days and the receivables come with the state the game screen
  already holds and show at once; each chart per its Loading.
- **[v0.3 changed]** **Error.** Each chart per its Error, the tickets
  and social charts included; the figures, the accounts and the cash
  timing are not read separately and cannot fail here.
- **[v0.3 new]** **Not yet known.** A segment's tickets or the social
  mentions before any frame has carried them (a stopped game, joined or
  reloaded, sends none until it runs; a segment just activated has
  none until the next frame): the `.panel-figure` holds "not yet known"
  with `data-unknown="true"`, its `aria-label` "Tickets in the last
  hour: not yet known" or "Social mentions in the last hour: not yet
  known". Never "0". It takes the value from the first frame that
  carries the key, without motion. It gets neither `data-stale` nor
  " · last known" while Reconnecting: nothing was known. The chart
  beside it follows its own states. A segment's MRR and customers
  never show this state: they read the state's values until a frame
  carries theirs.
- **[v0.3 new]** **Estimate.** A movement whose `estimate` is true
  carries its estimate mark; nothing else on the panel is shown as an
  estimate, and the UI marks none by itself.
- **[v0.3 changed]** **Watching.** Unchanged: the panel has no control
  that changes the game. "Show all" stays: it changes only what the
  panel shows.
- **[v0.3 changed]** **Ended.** The charts stop following, and the
  local time stops with the game clock. The accounts, the next 30 days
  and the receivables stay as last read.
- **Game left.** Unchanged; the local time stops with the game clock.
  The charts read as in Ended
  ([screens/box-details](../box-details/handoff.md#states): Game left).
- **[v0.3 changed]** **Reconnecting.** After `--stale-after`, every
  `.panel-figure` of the panel (the segments', the tickets' and the
  social mentions' included) gets `data-stale="true"`
  (`.panel-figure[data-stale="true"]`: ink-2) and its head gains " ·
  last known"; each segment's MRR value gains " · last known" after it.
  The accounts and the tables keep their values unmarked: they come
  with the state, which a reconnection reads again. The charts per
  their Not current (`screens/box-details`, History Chart: Not
  current).
- **Server unreachable.** As Reconnecting.
