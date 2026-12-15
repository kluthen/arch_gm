# Tuning notes: money

What the company earns and spends, and when the cash moves. One of the
tuning notes: `tuning.md` is their index, and says where the figures
and formulas come from.

## The reference P&L

Work it out before writing `economy`, one month at the start:

| Line | Template |
|---|---|
| Revenue: starting customers × price | 10 × 49.00 = 490.00 |
| Hosting: each box's starting size | 15.00 + 25.00 = 40.00 |
| Recurring expenses | 40.00 |
| Margin | 410.00 |
| Starting cash | 800.00 |
| Runway at zero customers: starting cash / (hosting + recurring expenses) | 800.00 / 80.00 = 10.0 months |

How the money moves (master spec section 9):

- Every 1st at 00:00 UTC: revenue for the customers present, hosting for
  the month just ended (pro-rated to the second for a resize), recurring
  expenses for the month starting, in that order; then the cash checks.
- Cash moves only then, so bankruptcy (cash below `-overdraft`) can only
  happen on a 1st.
- The customers present at the start have paid the current month, and
  the current month's expenses are paid: the first billing is the first
  1st strictly after `start`. A customer who joins pays from the next
  1st; one who leaves is not refunded.

The validator reports the runway at zero customers and warns when it is
longer than the game (`runway_longer_than_game`): bankruptcy cannot
happen. That is right for a scenario about customers, wrong for one
about cost. **A scenario meant to teach cost** adds a recurring expense
such as a founder's salary, so that losing customers can bankrupt the
company. For example, 40 customers at 49.00 bring 1,960.00 a month; a
1,800.00 salary, 40.00 of tools and 55.00 of hosting leave a margin of
65.00; with 2,000.00 of starting cash the runway at zero customers is
about one month, and a few customers lost to an outage turn every
billing day into a loss. Check the load such a segment puts on the
server (`tuning-capacity.md` "Capacity") and use `keep_cash_above` when the
lesson is keeping a cushion rather than surviving.

## Ending after a 1st

A customer lost costs cash only from the next time they would have paid;
when that falls after the end, the loss shows in MRR (which the result
still shows), not in cash. When that is depends on the segment's billing
model:

- **`monthly_calendar`** (v0.1's, the default): customers pay in
  advance, on the 1st. So either end the scenario after a 1st that
  follows its felt events, or place those events early enough that a
  billing day falls after them.
- **`anniversary`**: each customer pays on their own billing day, so a
  customer lost stops paying within a month of leaving. For the whole
  cost of an outage to show in cash, end the game a month after its felt
  events; a shorter tail shows part of it.
- **`contract_invoice`** (a contract segment): an account never leaves
  during its term; it decides at its renewal, and what a lost account
  costs is its next term's invoices, which are never issued. Cash in the
  game shows nothing of it: the account's status, the MRR and an
  `account_renews` or `mrr_at_least` objective do. Put the renewal well
  inside the game, after the events that should weigh on it.

The game runs from `start` up to, not including, `end`: a game that
ends at 00:00 on a 1st ends before that day's billing. The template
ends on 12 April, so its last billing day, 1 April, falls inside the
game and after its day crash. The validator warns when a felt event
fires after the game's last 1st, or when the game has none
(`felt_event_after_last_billing`), whatever the billing model: hosting
and `first_of_month` expenses are still billed on the 1st. In a scenario
whose segments all bill by `anniversary` or by contract, the warning may
be understood rather than fixed: say so in `brief.md`.

## Backups' money

A scenario with object storage, egress or a courier adds lines to the
month: storage on the 1st with the hosting, egress as data leaves the
cloud, a courier at each trip. `tuning-data.md`, "What a backup costs",
has the prices and the arithmetic; put them in the reference P&L as one
more recurring expense (the mean stored GB × `price_gb_month`) and check
the lowest balance as for any other.

## Cash timing

v0.3 moves cash every day, not only on the 1st (master spec v0.3
section 9). Work the month out day by day before writing `economy`:

- **The daily batch,** at 00:00 UTC, books in this order: the 1st's
  billing as in v0.1 (`monthly_calendar` revenue, hosting, the
  `first_of_month` expense lines); `anniversary` revenue due that day;
  invoice payments received; the `last_working_day` expense lines due
  that day. The cash checks run once after the batch, so **bankruptcy
  can happen on any day**. The first batch is the first 00:00 UTC
  strictly after `start`: what falls due at `start` is settled in
  `starting_cash`.
- **`anniversary` revenue** arrives through the month. The customers
  present at `start` are spread over billing days 1 to 28 (customer `k`
  of `N` on day `1 + floor(k × 28 / N)`); a sign-up pays at the next
  batch and keeps that day. With `period: year`, each pays a year up
  front (`annual_price`, 12 × the monthly price unless set): cash early,
  revenue counted in MRR at a twelfth.
- **Contract invoices** are owed, not cash: an invoice is issued at the
  start of each period of the term (annual, quarterly, monthly) and paid
  `payment_terms_days` later, at that day's batch. Until then it is a
  receivable: the player sees it, the bank does not. An account worth
  36,000.00 a year, invoiced quarterly at net 60, brings 9,000.00 two
  months after each quarter starts; an account added by an offer starts
  its term at the next 00:00 UTC, so its first payment comes 60 days
  after the acceptance, while its users load the server from the first
  day.
- **Payroll** is a recurring expense with `due: last_working_day`: paid
  on the month's last Monday to Friday, at that day's batch. Hosting
  stays on the 1st. A salary paid at the month's end while anniversary
  revenue trickles in and invoices wait on their terms is how a company
  with a profitable month runs out of cash in the middle of it.
- **The reference P&L** keeps its table; add a line per contract
  (`contract_value / 12`) and the payroll, and work the lowest balance
  of the first month: starting cash, plus each batch's revenue, minus
  each due expense, day by day. The example: 3,000.00 at the start,
  1,960.00 a month from the bakeries spread over the month, 2,500.00 of
  salary on 31 March, the firms' quarterly invoices on their dates; the
  runway at zero customers is 1.2 months.
- **A scenario about receivables versus cash** gives the player a deal
  whose revenue comes late (net 60, quarterly) and whose costs come
  first (more hosting for its users, payroll): set `starting_cash` so
  that the deal's first two months are tight, and check the accept run's
  lowest balance in the validation report.
