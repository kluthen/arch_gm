---
id: specification_daily_batch_queue_entry
status: DRAFT
version: 0.3
priority: 2
human_name: The daily batch as a billing queue entry
tags: [v0.3, economy, cash-timing, state-encoding]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
parents:
  - [[rule_cash_checks_on_any_day]]
  - [[rule_daily_batch]]
  - [[rule_state_encoded_only_when_present]]
---

# The daily batch as a billing queue entry

## INTENT
Cash moves on any day through one queue entry whose order and cash checks are fixed, while a scenario without day-level cash keeps its billing, its state and its checkpoints exactly as before.

## THE RULE / LOGIC
- A scenario has day-level cash when it has an anniversary or contract_invoice segment, or a last_working_day expense line, in the file or in an offer's add_expense effect. Only such a scenario has a daily batch. Refunds are not day-level cash: they are booked outside any batch, at their minute, and need no daily batch.
- The daily batch is a queue entry of the billing class, due at every 00:00 UTC strictly after the start; its next due tick is state, written in its own optional section of the state encoding, present only for a scenario with day-level cash. Being in the billing class, it applies before the tick's completions, events and player actions, as the 1st's billing does.
- A scenario without day-level cash has no daily batch: the 1st's billing stays its own queue entry, and the encoded next billing tick keeps its meaning, the next 1st.
- With a daily batch, the 1st's billing is booked inside that day's batch rather than as a separate entry; the next billing tick still names the next 1st and still tells the batch when the month's billing is due.
- The renewals due at that instant are decided and the invoices starting then are issued first, by the contract step, a billing-class entry applied just before the batch (specification_contract_renewal_step). Inside the batch, in this order: the billing of the 1st, on a 1st only, in its own order (monthly_calendar subscription revenue, hosting charges, first_of_month expense lines); then the anniversary segments' subscription revenue; then the invoice payments received; then the last_working_day expense lines due that day.
- The cash checks run once after every batch that booked anything (a batch that books nothing leaves the balance as the last checks saw it), the 1st's billing alone included, and at once after every entry booked outside a batch (a refund, an offer's payment), at that entry's tick. A failure they find (bankruptcy, a cash objective) is taken to the tick's game checks and ends the game there, as on a 1st.
- A billing notice sums each batch that booked anything.

## TECHNICAL INTERFACE
internal/sim/queue.go: the billing class's entries (the 1st's billing, or the daily batch); internal/sim/tick.go: bill and tickCash; internal/sim/result.go: the checks after any batch; internal/ledger: the batch's bookings and the cash checks; the daily batch's optional state section (specification_state_optional_sections).

## EXPECTATION
- A game starting at 00:00 UTC has no batch at tick 0.
- A scenario without day-level cash books the same entries at the same ticks as before, and its encoding has no daily batch section.
- With day-level cash, on a 1st the month's billing is booked before that day's anniversary revenue, invoice payments and last_working_day expenses, and the cash checks run once after all of them.
- A refund booked between two batches runs the cash checks at its own tick, and a bankruptcy found there ends the game at that tick.
