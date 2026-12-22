// Package books is the game's books: the ledger, the billing and daily batch
// instants, the expense lines, the cash checks and the receivables
// (module_ledger). It holds no pointer to the game, and imports the boxes for
// their count and ids, the ledger, the scenario and the codec.
package books

import (
	"cmp"
	"slices"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// Books is the ledger, the billing and daily batch instants, the expense
// lines, the cash checks and the receivables. It holds no pointer to the
// game: what a bill needs of the other subsystems (the monthly bills, the
// service fees and the storage bills, the anniversary segments' bills, the
// open invoices as they are paid) is handed to it by the coordinator.
// @spec-link [[specification_sim_books_api]]
type Books struct {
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
	cash TickCash
	// invoices are the contract invoices issued and not yet paid, the
	// receivables (specification_contract_invoices_state).
	invoices ledger.Open
}

// TickCash is what the cash checks found in the tick being processed: after
// its batch, and after each entry booked outside a batch.
type TickCash struct {
	Checked  bool             // a batch booked entries, or an entry was booked outside one, and the cash checks ran
	Failures []ledger.Failure // in the ledger's order: bankruptcy, then the cash objectives in file order
}

// Add takes in one run of the cash checks: a failure any run found counts,
// once, in the ledger's order.
func (c *TickCash) Add(failures []ledger.Failure) {
	c.Checked = true
	for _, f := range failures {
		i, found := slices.BinarySearchFunc(c.Failures, f, compareCashFailures)
		if !found {
			c.Failures = slices.Insert(c.Failures, i, f)
		}
	}
}

// Open sets the books up from the scenario: the ledger, the first billing,
// the scenario's expense and payroll lines, and the daily batch when the
// scenario has day-level cash.
// @spec-link [[rule_daily_batch]]
func (b *Books) Open(sc *scenario.Scenario, cfg ledger.Config) {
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

// AddExpense adds a line an offer brought, to the first_of_month lines or
// to the payroll.
func (b *Books) AddExpense(l scenario.Expense) {
	line := ledger.ExpenseLine{ID: l.ID, Label: l.Label, Amount: l.Amount}
	b.addedExpenses = append(b.addedExpenses, l)
	if l.Due == scenario.DueLastWorkingDay {
		b.payroll = append(b.payroll, line)
	} else {
		b.expenses = append(b.expenses, line)
	}
}

// compareCashFailures orders cash failures as the ledger lists them:
// bankruptcy, then the objectives by index.
func compareCashFailures(a, b ledger.Failure) int {
	if a.Bankrupt != b.Bankrupt {
		if a.Bankrupt {
			return -1
		}
		return 1
	}
	if a.Bankrupt {
		return 0
	}
	return cmp.Compare(a.Objective, b.Objective)
}

// Ledger is the ledger the books keep.
func (b *Books) Ledger() *ledger.Ledger { return b.ledger }

// NextBilling is the tick of the next billing.
func (b *Books) NextBilling() int64 { return b.nextBilling }

// DayCash tells whether the game has day-level cash, so a daily batch.
func (b *Books) DayCash() bool { return b.dayCash }

// NextBatch is the tick of the next daily batch, −1 without day-level cash.
func (b *Books) NextBatch() int64 { return b.nextBatch }

// Expenses are the first_of_month expense lines, in file order, those
// offers added last.
func (b *Books) Expenses() []ledger.ExpenseLine { return b.expenses }

// Payroll are the last_working_day expense lines, in file order, those offers
// added last.
func (b *Books) Payroll() []ledger.ExpenseLine { return b.payroll }

// AddedExpenses are the lines offers added, in acceptance order.
func (b *Books) AddedExpenses() []scenario.Expense { return b.addedExpenses }

// SetNextBatch sets the tick of the next daily batch: what loading its
// section does.
func (b *Books) SetNextBatch(t int64) { b.nextBatch = t }

// Cash is what the cash checks found in the tick being processed.
func (b *Books) Cash() TickCash { return b.cash }

// ResetCash starts a tick with no cash check run.
func (b *Books) ResetCash() { b.cash = TickCash{} }

// AddCash takes in one run of the cash checks, booked outside the books.
func (b *Books) AddCash(failures []ledger.Failure) { b.cash.Add(failures) }

// Invoices are the contract invoices issued and not yet paid.
func (b *Books) Invoices() *ledger.Open { return &b.invoices }

// NextCashBatch is the tick the next cash batch is due at: the daily batch
// with day-level cash, else the month's billing.
func (b *Books) NextCashBatch() int64 {
	if b.dayCash {
		return b.nextBatch
	}
	return b.nextBilling
}

// Month is what the 1st's billing is computed from in the other subsystems:
// the monthly bills, the service fees and the storage bills, inputs the
// coordinator computes.
type Month struct {
	Segments []ledger.SegmentBill
	Fees     []ledger.ServiceFee
	Storage  []ledger.StorageBill
}

// BillTally is what a billing's entries came to, by the kinds the notice
// reports, and the cash checks it ran.
type BillTally struct {
	Revenue, Payments, Charges, Expenses money.Amount
	Balance                              money.Amount
	Failures                             []ledger.Failure
}

// classify sums a billing's entries by kind: the one classification of the
// month's billing and of the daily batch.
func classify(entries []ledger.Entry) (t BillTally) {
	for _, e := range entries {
		switch e.Kind {
		case ledger.KindSubscriptionRevenue:
			t.Revenue += e.Amount
		case ledger.KindInvoicePayment:
			t.Payments += e.Amount
		case ledger.KindHostingCharge, ledger.KindStorage:
			t.Charges -= e.Amount
		case ledger.KindRecurringExpense, ledger.KindServiceFee:
			t.Expenses -= e.Amount
		}
	}
	return t
}

// Bill books the month's batch at tick t and queues the next month's: a
// scenario without day-level cash. The cash checks' failures are taken in
// by the caller, after its notice.
func (b *Books) Bill(t int64, m Month) BillTally {
	entries, failures := b.ledger.Bill(t, m.Segments, b.expenses, m.Fees, m.Storage...)
	b.nextBilling = b.ledger.NextBilling(t)
	out := classify(entries)
	out.Balance, out.Failures = b.ledger.Balance(), failures
	return out
}

// BillingDue reports whether tick t is the month's billing.
func (b *Books) BillingDue(t int64) bool { return b.nextBilling == t }

// Batch books the daily batch (MS v0.3 §9.1) at tick t and queues the next
// day's. month is given on a 1st (billingDue) and nil otherwise: the
// month's billing first, then the anniversary segments' bills, then the
// open invoices due at or before t, in the open list's order, as paid gives
// them, then the last_working_day lines on their day. It reports whether
// the batch booked anything.
// @spec-link [[rule_daily_batch]]
func (b *Books) Batch(t int64, m *Month, anniversary []ledger.AnniversaryBill, paid func(ledger.Invoice) ledger.InvoicePaid) (BillTally, bool) {
	batch := ledger.Batch{First: m != nil}
	if m != nil {
		batch.Segments = m.Segments
		batch.Expenses = b.expenses
		batch.Fees = m.Fees
		batch.Storage = m.Storage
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
		return BillTally{}, false
	}
	out := classify(entries)
	out.Balance, out.Failures = b.ledger.Balance(), failures
	return out, true
}

// BookOutside books one entry outside a batch at tick t (a refund, an
// offer's payment) and runs the cash checks at once; what they find is
// taken to the tick's game checks.
// @spec-link [[module_ledger]]
func (b *Books) BookOutside(t int64, kind ledger.EntryKind, subject, description string, amount money.Amount) ledger.Entry {
	e, failures := b.ledger.Book(t, kind, subject, description, amount)
	b.cash.Add(failures)
	return e
}

// encode writes section 6 of the state encoding: the next billing, each
// box's meters in scenario order (the fleet handed for the box count), then
// the journal.
// @spec-link [[specification_sim_books_api]]
func (b *Books) Encode(e *codec.Encoder, f *boxes.Fleet) {
	e.Int(b.nextBilling)
	meters := b.ledger.Meters()
	for i := range f.Count() {
		usage := meters.Usage(i)
		e.Int(int64(len(usage)))
		for _, u := range usage {
			e.String(u.Size)
			e.Int(u.Seconds)
		}
	}
	journal := b.ledger.Journal()
	e.Int(int64(journal.Len()))
	for _, j := range journal.Entries(0) {
		e.Int(j.Tick)
		e.String(string(j.Kind))
		e.String(j.Subject)
		e.String(j.Description)
		e.Int(int64(j.Amount))
		e.Int(int64(j.BalanceAfter))
	}
}

// decode reads section 6, the fleet handed for the box count, the boxes'
// ids and the sizes the meters name.
// @spec-link [[specification_sim_books_api]]
func (b *Books) Decode(d *codec.Decoder, f *boxes.Fleet) {
	b.nextBilling = d.Int()
	b.decodeMeters(d, f)
	b.decodeJournal(d)
}

// decodeMeters reads section 6's meters: per box, the seconds at each size
// it was billed at, none for a box on a site.
func (b *Books) decodeMeters(d *codec.Decoder, f *boxes.Fleet) {
	meters := b.ledger.Meters()
	for i := range f.Count() {
		usage := make([]ledger.SizeSeconds, d.Count(16))
		for k := range usage {
			usage[k] = ledger.SizeSeconds{Size: f.SizeID(d, d.String()), Seconds: d.Int()}
			if d.Err() == nil && usage[k].Seconds < 1 {
				d.Fail("box %s: %d seconds at %s", f.ID(i), usage[k].Seconds, usage[k].Size)
			}
			for _, u := range usage[:k] {
				if d.Err() == nil && u.Size == usage[k].Size {
					d.Fail("box %s: size %s metered twice", f.ID(i), u.Size)
				}
			}
		}
		if d.Err() == nil && len(usage) > 0 && meters.Owned(i) {
			d.Fail("box %s stands on a site and is metered", f.ID(i))
		}
		if d.Err() == nil {
			meters.Restore(i, usage)
		}
	}
}

// decodeJournal reads section 6's journal, each entry's balance after its
// balance plus its amount.
func (b *Books) decodeJournal(d *codec.Decoder) {
	journal := b.ledger.Journal()
	for range d.Count(48) {
		tick, kind, subject, description := d.Int(), ledger.EntryKind(d.String()), d.String(), d.String()
		amount, after := money.Amount(d.Int()), money.Amount(d.Int())
		if d.Err() != nil {
			break
		}
		if sum := journal.Balance() + amount; (amount > 0 && sum < journal.Balance()) || (amount < 0 && sum > journal.Balance()) || sum != after {
			d.Fail("a journal entry's balance after is not the balance plus its amount")
			break
		}
		journal.Append(tick, kind, subject, description, amount)
	}
}
