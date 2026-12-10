---
id: module_ledger
status: STABLE
version: 0.1
tags: [v0.1, architecture, economy]
type: MODULE
layer: ARCHITECTURE
priority: 2
human_name: ledger: meters, monthly billing and cash checks
parents:
  - [[req_economy]]
  - [[rule_bankruptcy_below_overdraft]]
  - [[rule_billing_on_the_first]]
  - [[rule_hosting_prorated_to_the_second]]
dependents: []
---

# ledger: meters, monthly billing and cash checks

## INTENT
Money moves only through the ledger: at its batches (the 1st's billing, and with day-level cash the daily batch) or as one entry booked outside a batch, from usage counted to the second, and every movement is followed by the same cash checks.

## THE RULE / LOGIC
- The ledger is set up once from the checked scenario: its start instant, the starting cash and the overdraft, the boxes' ids in scenario order, each size's monthly price by size id (given once, not per box), and the keep_cash_above objectives held during a period, in file order (the simulation counts a failure only at a tick inside its period); a keep_cash_above objective an accepted offer adds joins them then (AddCashObjective), tested by every cash check from then on. A box is addressed by its index in that order.
- Usage meters: per box and per size, a count of seconds (an int64). Each tick, in the flow phase, the caller gives each box's billed size for that tick (its current size; during a resize, the new size), whatever the box's state, and that box's meter for that size gains one second. The meters start at tick 0. A restored game's meters are set back with Restore(box, usage), a box's usage this month as Usage gives it: each size used, in the order first used, with its seconds.
- Billing calendar: from the scenario's start instant, with Go's time in UTC, the ledger gives the next billing tick after a given tick: the first later tick whose instant is 00:00 UTC on a 1st. The first billing is therefore the first 1st strictly after the start. The simulation queues each batch at that tick.
- Day calendar: the ledger gives the next day's tick after a given tick, the first later tick whose instant is 00:00 UTC, so the first is the first 00:00 UTC strictly after the start; and whether a tick falls on its month's last working day, its last Monday to Friday on the UTC calendar, with no public holidays.
- Billing batch, at a month's first tick, in this order: one subscription_revenue entry per segment billed on the 1st, its customers present times its monthly price; one hosting_charge entry per box, the sum over the sizes it used of the size's monthly price times the seconds used divided by the seconds in the month just ended, each size's share rounded down to the micro-unit by money's pro-rating; one recurring_expense entry per expense line, its amount, for the month starting. Within a kind, entries follow the scenario's order. Zero amounts are booked. The meters then restart for the new month.
- Each batch is given, per segment billed on the 1st, its id, customer count and monthly price, and the expense lines due on the 1st in file order; the hosting comes from the meters and the sizes' prices.
- Daily batch, with day-level cash, at a day's first tick, in this order: on a 1st, the month's billing batch above, without its own cash checks; then one subscription_revenue entry per anniversary segment with customers paying that day, in scenario order, those customers times their period's price (a month's or a year's); then one invoice_payment entry per contract invoice paid that day, in the open list's order, its subject the account; then, on the month's last working day, one recurring_expense entry per expense line due that day, in file order. A daily batch that books nothing returns no entry and runs no cash check.
- Anniversary groups: an anniversary segment's customers held by billing day, a count per day in a fixed array (31 entries for a month's period, 366 for a year's, by the day of a leap year), walked in index order, and the sign-ups pending since the last batch. At a batch the customers due are the day's group, plus, on a month's last day, the groups of the days that month lacks (the 31st, the 29th of February), plus the pending sign-ups, whose billing day that day becomes. Customer k of N present at the start (from 0) is held on day 1 + floor(k · 28 / N) of the month, or, with a year, on the start's UTC date plus 1 + floor(k · 365 / N) days. A customer who leaves is taken from the largest group (ties: the earliest day), and once the groups are empty from the pending sign-ups.
- Contract invoices: a term's schedule (ceil(term_months / period) invoices, each issued a period after the one before in calendar months, the day clamped to the month's last day; a full period's amount contract_value x period / 12 rounded down, the last the remainder of the term's total) and the open list of invoices issued and not yet paid, in issue order, ties by segment then account (specification_contract_invoices_state). An invoice is paid at its paying batch, the first 00:00 UTC at or after its due instant; the batch is given the invoices it pays.
- Booking outside a batch: one entry of a given kind at the tick being processed, followed at once by the cash checks.
- Upcoming: the cash movements of the batches from a given tick to 30 days after it, both included, computed from what the caller gives (the segments' customers and prices, the anniversary groups, the invoices to be paid, the expense lines, the boxes' labels) and the meters; never stored.
- Unbilled hosting: the hosting accrued so far this month, at the same formula over the current month's length, computed from the meters whenever asked; never booked.
- Cash checks, after every batch that booked anything and after every entry booked outside a batch: a result listing, in order, bankruptcy when the balance is below minus the overdraft, then each cash objective's threshold (keep_cash_above, in scenario file order) that the balance is below. An empty result means no failure. The ledger judges cash only: ending the game and the objectives' statuses are the simulation's.

## TECHNICAL INTERFACE
internal/ledger: ledger.go (Config, with SizePrices by size id and Boxes in scenario order, and the Ledger), journal.go (entity_ledger_entry), meters.go (the usage meters; Meters().Add(box index, size) once per box per tick; Usage and Restore per box), billing.go (the billing calendar NextBilling, Bill for the 1st's batch, the day calendar NextDay and LastWorkingDay, Batch for the daily batch with its Batch and AnniversaryBill inputs, Book for an entry outside a batch, Unbilled), groups.go (Groups, the anniversary groups: NewGroups, Settle, Join, Leave, Customers), invoices.go (Term, a term's invoice schedule; Open, the open list; PayingBatch; InvoicePaid, an invoice as the batch books it), upcoming.go (Upcoming from a Coming), cash.go (the cash checks and their failures). The package imports money and the standard library only, nothing from sim, flow, customers, scenario or registry.

## EXPECTATION
- Billing is exact to the micro-unit over 28-, 29-, 30- and 31-day months and leap years, and a resize is pro-rated to the second.
- A game starting at 00:00 on a 1st has no billing at tick 0.
- A balance exactly at minus the overdraft survives; one micro-unit below is bankrupt; bankruptcy and a failed cash objective on one batch come in that order.
- With day-level cash, a 1st's daily batch books the month's billing before that day's anniversary revenue, invoice payments and last-working-day expenses, and runs the cash checks once after all of them; an entry booked outside a batch runs them at once.
- A payroll line in a month ending on a Sunday is booked on the Friday before; an anniversary customer billed on the 31st pays on the 30th of a 30-day month and on the last day of February.
