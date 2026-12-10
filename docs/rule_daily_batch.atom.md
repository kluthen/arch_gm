---
id: rule_daily_batch
status: DRAFT
version: 0.3
priority: 2
tags: [v0.3, economy, cash-timing]
parents:
  - [[req_cash_at_realistic_times]]
dependents:
  - [[specification_contract_invoices_state]]
  - [[specification_contract_renewal_step]]
  - [[specification_daily_batch_queue_entry]]
type: RULE
layer: BUSINESS
human_name: The daily batch
---

# The daily batch

## INTENT
One predictable moment each day for everything that falls due that day, in a fixed order.

## THE RULE / LOGIC
Every day at 00:00 UTC, in the queue phase's billing class, the engine first decides the renewals due at that instant and issues the invoices that start then, then books what falls due that day, in this order: the billing of the 1st, on the 1st only, unchanged and in its own order (subscription revenue of monthly_calendar segments, hosting charges, then every first_of_month expense line, those offers added included); the subscription revenue of anniversary segments; the invoice payments received; then the last_working_day expense lines due that day. A scenario of the simplest shape books exactly the entries it booked before, in the same order. The cash checks run once after every batch that booked anything (a batch that books nothing leaves the balance as the last checks saw it). A billing notice sums each batch that booked anything. The start instant belongs to before the game: the first daily batch is the first 00:00 UTC strictly after the start, and whatever falls due at the start itself was settled before the game and is reflected in the starting cash.

## TECHNICAL INTERFACE
The queue's daily batch; the billing notice.

## EXPECTATION
- A game starting at 00:00 UTC has no batch at tick 0.
- On a 1st, the month's billing is booked before that day's anniversary revenue, invoice payments and expenses, and the cash checks run once after all of them.
- A batch that books nothing gives no billing notice.
