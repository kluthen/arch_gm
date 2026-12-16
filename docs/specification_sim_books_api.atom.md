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
- A books package under internal/sim holds the books type (Books), exported: the ledger, the next billing tick, the expense lines (first of the month, last working day) with those offers added, the day-cash flag and the next batch tick, the cash checks of the tick, and the open contract invoices. It imports the ledger, scenario, codec, money, calendar and boxes, never sim; the coordinator hands it what a bill needs of the other subsystems.
- Commands, exported: Open, AddExpense, Bill, Batch, BookOutside, SetNextBatch, AddCash and ResetCash (the cash checks' add and clear). The month's and the bill's tallies are the types Month and BillTally; the tick's cash checks are TickCash.
- Reads: Ledger, NextBilling, BillingDue, NextBatch, NextCashBatch (the next batch tick with day-level cash, the next billing tick without), DayCash, Expenses (every first_of_month line, in file order, those offers added last), Payroll (every last_working_day line, in the same way), AddedExpenses (only the lines offers added, in acceptance order), Invoices (the open contract invoices, as the pointer to the ledger's open set), and Cash (the cash found in the tick).
- Its saved parts (the ledger's journal and meters, the daily batch, the contract invoices) are encoded and decoded by books through the codec, reading the boxes' ids through the boxes package's reads.
- The ledger's entry kinds and the order of entries booked in a tick do not change.

## TECHNICAL INTERFACE
internal/sim/books/books.go: Books, Month, BillTally and TickCash, Open, AddExpense, Bill, Batch, BookOutside, Encode, Decode, the commands and the reads above; internal/sim/books/force.go: the test seam (ForceNextBilling), called from test files only. Called by sim (the coordinator's tick, the views, offers' effects, accounts, hardware's fees, the validator's reads). Tests read the ledger and the invoices through the reads (batch_test, invoices_test, money_test).

## EXPECTATION
- The ledger's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- No package outside books touches its fields; the ownership check passes with books marked split and done.
- books imports nothing above it but boxes; deps_test.go passes.
