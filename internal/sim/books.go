// @spec-link [[module_ledger]]
// @spec-link [[rule_daily_batch]]
package sim

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// books is the ledger, the billing and daily batch instants, the expense
// lines, the cash checks and the receivables. It holds no pointer to the
// game: what a bill needs of the other subsystems (the monthly bills, the
// service fees and the storage bills, the anniversary segments' bills, the
// open invoices as they are paid) is handed to it by the coordinator.
type books struct {
	ledger      *ledger.Ledger
	nextBilling int64
	expenses    []ledger.ExpenseLine // the first_of_month lines, in file order
	payroll     []ledger.ExpenseLine // the last_working_day lines, in file order
	// addedExpenses are the lines offers added, in acceptance order: the
	// view lists them after the scenario's. Derived from the offers, never
	// encoded.
	addedExpenses []scenario.Expense
	// dayCash says the scenario has day-level cash, so the game has a daily
	// batch, due at nextBatch (specification_daily_batch_queue_entry).
	dayCash   bool
	nextBatch int64
	// cash is what the cash checks found in the tick being processed.
	cash tickCash
	// invoices are the contract invoices issued and not yet paid, the
	// receivables (specification_contract_invoices_state).
	invoices ledger.Open
}

// tickCash is what the cash checks found in the tick being processed: after
// its batch, and after each entry booked outside a batch.
type tickCash struct {
	checked  bool             // a batch booked entries, or an entry was booked outside one, and the cash checks ran
	failures []ledger.Failure // in the ledger's order: bankruptcy, then the cash objectives in file order
}

// add takes in one run of the cash checks: a failure any run found counts,
// once, in the ledger's order.
func (c *tickCash) add(failures []ledger.Failure) {
	c.checked = true
	for _, f := range failures {
		i, found := slices.BinarySearchFunc(c.failures, f, compareCashFailures)
		if !found {
			c.failures = slices.Insert(c.failures, i, f)
		}
	}
}

// open sets the books up from the scenario: the ledger, the first billing,
// the scenario's expense and payroll lines, and the daily batch when the
// scenario has day-level cash.
func (b *books) open(sc *scenario.Scenario, cfg ledger.Config) {
	b.ledger = ledger.New(cfg)
	b.nextBilling = b.ledger.NextBilling(0)
	for _, e := range sc.Economy.RecurringExpenses {
		line := ledger.ExpenseLine{ID: e.ID, Label: e.Label, Amount: e.Amount}
		if e.Due == scenario.DueLastWorkingDay {
			b.payroll = append(b.payroll, line)
		} else {
			b.expenses = append(b.expenses, line)
		}
	}
	b.dayCash = sc.DayLevelCash()
	b.nextBatch = -1
	if b.dayCash {
		b.nextBatch = b.ledger.NextDay(0)
	}
}

// addExpense adds a line an offer brought, to the first_of_month lines or
// to the payroll.
func (b *books) addExpense(l scenario.Expense) {
	line := ledger.ExpenseLine{ID: l.ID, Label: l.Label, Amount: l.Amount}
	b.addedExpenses = append(b.addedExpenses, l)
	if l.Due == scenario.DueLastWorkingDay {
		b.payroll = append(b.payroll, line)
	} else {
		b.expenses = append(b.expenses, line)
	}
}

// nextCashBatch is the tick the next cash batch is due at: the daily batch
// with day-level cash, else the month's billing.
func (b *books) nextCashBatch() int64 {
	if b.dayCash {
		return b.nextBatch
	}
	return b.nextBilling
}

// month is what the 1st's billing is computed from in the other subsystems:
// the monthly bills, the service fees and the storage bills, inputs the
// coordinator computes.
type month struct {
	segments []ledger.SegmentBill
	fees     []ledger.ServiceFee
	storage  []ledger.StorageBill
}

// billTally is what a billing's entries came to, by the kinds the notice
// reports, and the cash checks it ran.
type billTally struct {
	revenue, payments, charges, expenses money.Amount
	balance                              money.Amount
	failures                             []ledger.Failure
}

// classify sums a billing's entries by kind: the one classification of the
// month's billing and of the daily batch.
func classify(entries []ledger.Entry) (t billTally) {
	for _, e := range entries {
		switch e.Kind {
		case ledger.KindSubscriptionRevenue:
			t.revenue += e.Amount
		case ledger.KindInvoicePayment:
			t.payments += e.Amount
		case ledger.KindHostingCharge, ledger.KindStorage:
			t.charges -= e.Amount
		case ledger.KindRecurringExpense, ledger.KindServiceFee:
			t.expenses -= e.Amount
		}
	}
	return t
}

// bill books the month's batch at tick t and queues the next month's: a
// scenario without day-level cash. The cash checks' failures are taken in
// by the caller, after its notice.
func (b *books) bill(t int64, m month) billTally {
	entries, failures := b.ledger.Bill(t, m.segments, b.expenses, m.fees, m.storage...)
	b.nextBilling = b.ledger.NextBilling(t)
	out := classify(entries)
	out.balance, out.failures = b.ledger.Balance(), failures
	return out
}

// billingDue reports whether tick t is the month's billing.
func (b *books) billingDue(t int64) bool { return b.nextBilling == t }

// batch books the daily batch (MS v0.3 §9.1) at tick t and queues the next
// day's. month is given on a 1st (billingDue) and nil otherwise: the
// month's billing first, then the anniversary segments' bills, then the
// open invoices due at or before t, in the open list's order, as paid gives
// them, then the last_working_day lines on their day. It reports whether
// the batch booked anything.
func (b *books) batch(t int64, m *month, anniversary []ledger.AnniversaryBill, paid func(ledger.Invoice) ledger.InvoicePaid) (billTally, bool) {
	batch := ledger.Batch{First: m != nil}
	if m != nil {
		batch.Segments = m.segments
		batch.Expenses = b.expenses
		batch.Fees = m.fees
		batch.Storage = m.storage
		b.nextBilling = b.ledger.NextBilling(t)
	}
	batch.Anniversary = anniversary
	for _, inv := range b.invoices.Take(t) {
		batch.Invoices = append(batch.Invoices, paid(inv))
	}
	if b.ledger.LastWorkingDay(t) {
		batch.Payroll = b.payroll
	}
	entries, failures := b.ledger.Batch(t, batch)
	b.nextBatch = b.ledger.NextDay(t)
	if len(entries) == 0 {
		return billTally{}, false
	}
	out := classify(entries)
	out.balance, out.failures = b.ledger.Balance(), failures
	return out, true
}

// bookOutside books one entry outside a batch at tick t (a refund, an
// offer's payment) and runs the cash checks at once; what they find is
// taken to the tick's game checks.
func (b *books) bookOutside(t int64, kind ledger.EntryKind, subject, description string, amount money.Amount) ledger.Entry {
	e, failures := b.ledger.Book(t, kind, subject, description, amount)
	b.cash.add(failures)
	return e
}
