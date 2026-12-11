# Economy: money, ledger, billing, bankruptcy (v0.1)

Status: draft v3 (2026-12-09, v0.3's cash timing, §5, under the owner's
delegation: spec D212); v2 (2026-12-08, boundary cases settled). §1–§4
feed the v0.1 master spec §9, §5 the v0.3 master spec §9; the master
specs are authoritative.

Cash decides the game: it is lost when the money runs out. v0.1 keeps the
booking rules minimal (everything settles on the 1st of the month) but
gives the ledger the shape the realistic rules of v0.3 and v0.11 need:
usage meters, rate lines, dated cash entries of registered kinds.

## 1. Money — D34

- **A scenario declares one currency** (`currency`, an ISO 4217 code;
  default `USD`, the research's price basis). It is a label: no exchange.
  v0.1 accepts only currencies with two decimals (ISO 4217 minor unit 2;
  the engine embeds the list); any other code is rejected (D49).
- **Amounts are integers in micro-units** (one millionth of the currency
  unit) in an `int64`: about ±9.2 trillion units of range, exact per-second
  pricing later, and no rounding in any sum.
- **In files, amounts are decimal strings** with at most six decimals
  (`"49.00"`, `"0.0125"`), parsed exactly from their text, never through a
  float ([scenario-format.md](scenario-format.md) §3).
- **Display** rounds half away from zero to the currency's two decimals;
  the API also returns the exact micro-unit integer.
- **Ranges keep every product inside an `int64`** (D49): a size's
  `price_per_month` is at most 1,000,000.00 (its micro-units times the
  seconds of a 31-day month must fit); a segment's `price_per_month` at
  most 100,000.00; `starting_cash`, `overdraft`, an expense's `amount`
  and an objective's `amount` at most 1,000,000,000.00 in absolute value.

## 2. Ledger — D16

The ledger is an append-only journal of cash entries:
`(tick, kind, subject, description, amount, balance_after)`, `amount`
signed. Entry kinds form a registry ([catalogue.md](catalogue.md) §8);
v0.1 has three:

| Kind | Sign | Booked |
|---|---|---|
| `subscription_revenue` | + | on the 1st at 00:00 UTC, one entry per segment: customers present × monthly price |
| `hosting_charge` | − | on the 1st at 00:00 UTC, one entry per box: the previous month's usage |
| `recurring_expense` | − | on the 1st at 00:00 UTC, one entry per scenario expense line, for the month starting |

### Usage meters

Every tick, in the flow phase, each box adds one second to the meter of
the size it is billed at in that tick (its current size; during a
resize, the new size), so a resize applied at tick `n` bills the new size
from tick `n`. A box is billed in every state, crashed included: the
provider still runs the machine.

At billing, a box's charge for the month just ended is, per size it used:

```
charge = price_per_month · seconds_used / seconds_in_that_calendar_month
```

computed in integers (micro-units × seconds, divided once, rounded down to
the micro-unit), so a full month costs exactly the size's monthly price
whatever the month's length, and a resize is pro-rated to the second.

### Billing order on the 1st

In the Queue phase of the tick starting the month ([engine.md](engine.md) §3),
in this order: subscription revenue, hosting charges, recurring
expenses. Then the cash checks (§3) run once, on the resulting balance.
An entry whose amount is zero (no customers, say) is still booked: it is
a line of the bill.

### Boundary rules

- **Customers present at start** have paid for the current month before
  the game began; the starting balance already reflects it. The first
  billing is the first 1st strictly after `start`: a game that starts at
  00:00 on a 1st has no billing at tick 0.
- **Hosting before `start` is outside the game:** the meters start at
  tick 0, so the first hosting charge covers only the seconds since
  `start`.
- **A customer who joins mid-month pays nothing until the next 1st**:
  the partial month works as a trial. A customer who leaves mid-month is
  not refunded.
- **Recurring expenses** are paid in advance for the month starting; the
  current month's were paid before `start`.
- **At the end of the game**, the current month's unbilled hosting is
  reported in the result as `unbilled`, not booked.
- `unbilled` is also visible during play: the hosting accrued so far this
  month, at the same formula.

## 3. Cash checks — D17

After every batch of cash entries in a tick:

- **Bankruptcy:** if `balance < −overdraft`, the game ends, lost,
  reason `bankrupt`. `overdraft` is a scenario amount, default `"0.00"`,
  so a balance of exactly zero survives.
- **Cash objectives** (`keep_cash_above`) are checked on the same balance
  ([catalogue.md](catalogue.md) §6). When several failures fall on one
  tick, bankruptcy comes first, then the objectives in file order; all
  are listed in the result.

Cash only moves on the 1st in v0.1, so bankruptcy can only happen then.
The player can see the cliff coming: the balance, the overdraft, the
monthly revenue, the recurring expense lines and the unbilled hosting
are all in the player view (D111).

## 4. What v0.1 leaves out, and where it goes

| Realistic rule (the owner's settled time model; time-model §4.4) | v0.1 | Comes with |
|---|---|---|
| Self-serve billed at signup and each monthly anniversary, annual plans upfront | calendar-month billing on the 1st | v0.3 (billing models are a segment trait) |
| Enterprise invoices at net 30/60 | — | v0.3 |
| Cloud usage charged on day 3 of the next month | charged on the 1st | v0.3 or v0.11 (rate cards per provider) |
| Payroll on the last working day | recurring expenses on the 1st | v0.3 |
| Hardware paid at order, depreciated in a P&L view | — | v0.4 / v0.11 |
| Refunds, SLA credits | — | v0.3, v0.13 |
| Egress, storage, per-request pricing | — | with the components that need them |

## 5. v0.3: cash at realistic times (D212)

v0.3 brings the time model's booking rules (time-model §4.4) as new
billing models, expense schedules and ledger kinds. A scenario that
uses none of them books exactly as v0.1 did.

### 5.1 The daily batch

Every day at 00:00 UTC (the Queue phase's billing class, as the 1st's
billing is), the engine books what falls due that day, in this order:
v0.1's billing of the 1st (§2, unchanged); then subscription revenue of
`anniversary` segments; then invoice payments received; then recurring
expenses due that day by their schedule. The cash checks (§3) run once
after the batch. Entries outside the batch (a refund, an offer's
payment) are booked at their tick and checked at once. Bankruptcy can
therefore happen on any day, and on a refund or an offer's payment.

A `billing` notice sums each batch that booked anything.

### 5.2 Billing model `anniversary` (self-serve)

A customer pays at sign-up and then on the same day each month (or
year): the **billing date** is their own.

| Parameter | Default | Meaning |
|---|---|---|
| `period` | `month` | `month` or `year` |
| `annual_price` | 12 × `price_per_month` | with `year`: what a customer pays each year (an annual plan's discount is written here) |

- **Customers are held in groups by billing day** (`month`: day of the
  month 1–31; `year`: month and day), counts only, so the cost is
  bounded whatever the customers. A group whose day is missing from a
  month (the 31st, the 29th of February) pays on that month's last day.
- **Sign-ups pay at the next daily batch** (the first period, up
  front); that day becomes their billing day. A `subscription_revenue`
  entry per segment per batch counts the group due and the sign-ups.
- **Customers present at `start`** have paid their current period;
  they are spread evenly: customer `k` of `N` (0-based) bills on day
  `1 + floor(k · 28 / N)` of the month (`month`), or on `start`'s date
  plus `1 + floor(k · 365 / N)` days (`year`; spec D234), all in the
  year after `start`.
- **A customer who leaves** is taken from the largest group (ties: the
  earliest billing day) and is not refunded, unless a refund request
  follows (§5.5).
- MRR stays customers × `price_per_month` (`year`: `annual_price` / 12,
  rounded down to the micro-unit).

### 5.3 Billing model `contract_invoice`

*Amended (D220, D223): the term's total, periods that do not divide
the term, and the payment day are as the v0.3 master spec §9.3 states;
it supersedes the paragraph below where they differ.*

Per account ([customer-model.md](customer-model.md) §10): an **invoice**
is issued at the start of each invoicing period of the term (`annual`:
the whole `contract_value`; `quarterly`: a quarter; `monthly`: a
twelfth; amounts rounded down to the micro-unit, the term's last
invoice taking the remainder), and **paid `payment_terms_days` later**,
at that day's batch, as an `invoice_payment` entry. An invoice is not
cash: until paid it is a **receivable**.

- Invoices issued before `start` whose payment falls on or after
  `start` are receivables at `start`; earlier ones were paid.
- An account that does not renew still pays the invoices already
  issued. Late payers and bad debt are not modelled.

### 5.4 Expense schedules: payroll

A recurring expense line gains `due`: `first_of_month` (default, v0.1's
rule) or `last_working_day` (the last Monday-to-Friday of the month,
UTC calendar, no public holidays), paid at that day's batch, for the
month. Payroll is a line with `due: last_working_day`; its ledger kind
stays `recurring_expense`, its label saying what it is.

**Hosting stays on the 1st** for every scenario; the time model's
"day 3 of the next month" waits for the providers' rate cards (v0.11).

### 5.5 New ledger entry kinds

| Kind | Sign | Booked |
|---|---|---|
| `invoice_payment` | + | the day an account's invoice is paid |
| `refund` | − | when a refund request arrives ([customer-model.md](customer-model.md) §12): one month's price |
| `offer_payment` | ± | at the accepting tick, an accepted offer's `cash` effect ([opportunities-and-events.md](opportunities-and-events.md) §2) |

`subscription_revenue` keeps its kind for anniversary billing (the
description names the billing day).

### 5.6 What the player sees of cash timing

- **Receivables:** each open invoice: account, amount, issued, due.
- **Upcoming:** the cash movements due in the next 30 days that the
  company knows of, dated and labelled: subscription revenue by
  billing day (the customers now in each group × the price: an
  estimate), invoice payments, recurring expenses and payroll, the next
  1st's hosting (the unbilled hosting so far: an estimate). Computed
  by the view from the state, never stored.
- The ledger, as before, with the new kinds.

### 5.7 What still waits

| Rule | Comes with |
|---|---|
| Cloud usage charged on day 3 of the next month | v0.11 (rate cards) |
| Late payers, bad debt | later, if a lesson needs it |
| SLA credits | v0.13 |
| Hardware paid at order, depreciation | v0.4, v0.11 |

## 6. v0.4: hardware money (D279)

New ledger kinds: `hardware_purchase` (an order, at once, in full),
`travel`, `remote_hands_fee`, `contractor_fee` (when taken),
`service_fee` (internet lines and support contracts, monthly on the 1st
with the recurring expenses; in the upcoming 30 days; a `shared` site's
line is the landlord's, covered by the rent, never billed: D349). Site boxes are
not billed hosting. No depreciation: the game is lost on cash, and a
P&L view is not in the game yet. The player's own time costs nothing
(owner's ruling D263; an extension point).
