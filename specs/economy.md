# Economy: money, ledger, billing, bankruptcy (v0.1)

Status: draft v2 (2026-12-08, boundary cases settled). Feeds the master
spec §9; the master spec is authoritative.

Cash decides the game: it is lost when the money runs out. v0.1 keeps the
booking rules minimal (everything settles on the 1st of the month) but
gives the ledger the shape the realistic rules of v0.3 and v0.9 need:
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
| Cloud usage charged on day 3 of the next month | charged on the 1st | v0.3 or v0.9 (rate cards per provider) |
| Payroll on the last working day | recurring expenses on the 1st | v0.3 |
| Hardware paid at order, depreciated in a P&L view | — | v0.4 / v0.9 |
| Refunds, SLA credits | — | v0.3, v0.11 |
| Egress, storage, per-request pricing | — | with the components that need them |
