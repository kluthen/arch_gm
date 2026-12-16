---
id: specification_sim_books_api
status: DRAFT
version: 0.5
tags: [v0.5.2]
dependents: []
type: SPECIFICATION
priority: 2
human_name: books package: exported API and read methods
parents:
  - [[req_economy]]
layer: ARCHITECTURE
---

# books package: exported API and read methods

## INTENT
The company's money (the ledger, the billing dates, the receivables) is kept by one package that holds no pointer to the game, so every entry is booked through its commands, once, by the subsystem that causes it.

## THE RULE / LOGIC
- A books package under internal/sim holds the books type, exported, with the state it holds today: the ledger, the next billing tick, the expense lines (first of the month, last working day) and those offers added, the day-cash flag and the next batch tick, the cash checks of the tick, and the open contract invoices. It imports the ledger, scenario, codec, money, calendar and boxes, never sim; the coordinator hands it what a bill needs of the other subsystems.
- Commands, exported with today's names capitalised: Open, AddExpense, Bill, Batch, BookOutside and the cash check's add; reads: the ledger, NextBilling, BillingDue, NextCashBatch, the day-cash flag, the added expenses, the open invoices and the cash found in the tick.
- Its saved parts (the ledger's journal and meters, the daily batch, the contract invoices) are encoded and decoded by books through the codec, byte for byte as today, reading the boxes' ids through the boxes package's reads.
- The ledger's entry kinds and the order of entries booked in a tick do not change.

## TECHNICAL INTERFACE
internal/sim/books/books.go: the books type, the month and bill tally types, Open, AddExpense, Bill, Batch, BookOutside, Encode, Decode and the reads above. Called by sim (the coordinator's tick, the views, offers' effects, accounts, hardware's fees, the validator's reads). Tests read the ledger and the invoices through the reads (batch_test, invoices_test, money_test).

## EXPECTATION
- The ledger replays to the bytes of the golden replays and a save resumes to the same bytes.
- No package outside books touches its fields; the ownership check passes with books marked split and done.
- books imports nothing above it but boxes; deps_test.go passes.
