---
id: module_ledger
status: DRAFT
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
Money moves only through the ledger, on the calendar's 1sts, from usage counted to the second, and every batch is followed by the same cash checks.

## THE RULE / LOGIC
- Usage meters: per box and per size, a count of seconds (an int64). Each tick, in the flow phase, the caller gives each box's billed size for that tick (its current size; during a resize, the new size), whatever the box's state, and that box's meter for that size gains one second. The meters start at tick 0.
- Billing calendar: from the scenario's start instant, with Go's time in UTC, the ledger gives the next billing tick after a given tick: the first later tick whose instant is 00:00 UTC on a 1st. The first billing is therefore the first 1st strictly after the start. The simulation queues each batch at that tick.
- Billing batch, at a month's first tick, in this order: one subscription_revenue entry per segment, its customers present times its monthly price; one hosting_charge entry per box, the sum over the sizes it used of the size's monthly price times the seconds used divided by the seconds in the month just ended, each size's share rounded down to the micro-unit by money's pro-rating; one recurring_expense entry per expense line, its amount, for the month starting. Within a kind, entries follow the scenario's order. Zero amounts are booked. The meters then restart for the new month.
- The caller gives the batch its inputs: per segment its id, customer count and monthly price; per box its id and its sizes' monthly prices; the expense lines in file order.
- Unbilled hosting: the hosting accrued so far this month, at the same formula over the current month's length, computed from the meters whenever asked; never booked.
- Cash checks, after every batch: a result listing, in order, bankruptcy when the balance is below minus the overdraft, then each cash objective's threshold (keep_cash_above, in scenario file order) that the balance is below. An empty result means no failure. The ledger judges cash only: ending the game and the objectives' statuses are the simulation's.

## TECHNICAL INTERFACE
internal/ledger: meters.go (the usage meters), billing.go (the billing calendar, the batch and unbilled hosting), cash.go (the cash checks and their result). The package imports money and the standard library's time only, nothing from sim, flow, customers, scenario or registry.

## EXPECTATION
- Billing is exact to the micro-unit over 28-, 29-, 30- and 31-day months and leap years, and a resize is pro-rated to the second.
- A game starting at 00:00 on a 1st has no billing at tick 0.
- A balance exactly at minus the overdraft survives; one micro-unit below is bankrupt; bankruptcy and a failed cash objective on one batch come in that order.
