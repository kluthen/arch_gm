package ledger

// @spec-link [[rule_hardware_ledger_entry_kinds]]

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/money"
)

// SegmentBill is what a segment pays on a 1st: its customers present at
// the billing tick times its monthly price, for the month starting.
type SegmentBill struct {
	ID            string
	Customers     int64
	PricePerMonth money.Amount
}

// ExpenseLine is one of the scenario's recurring expenses: paid on each 1st
// for the month starting, or, due on the last working day, at that day's
// batch for the month.
type ExpenseLine struct {
	ID     string
	Label  string
	Amount money.Amount
}

// instant is the start of tick t, start + t seconds, in UTC.
func (l *Ledger) instant(t int64) time.Time {
	return calendar.Instant(time.Unix(l.start, 0).UTC(), t)
}

// NextBilling returns the first tick after tick after whose instant is
// 00:00 UTC on a 1st: the next tick the simulation queues a billing batch
// at. NextBilling(0) is the game's first billing, the first 1st strictly
// after the start, so a game starting at 00:00 on a 1st has none at tick 0.
func (l *Ledger) NextBilling(after int64) int64 {
	y, m, _ := l.instant(after).Date()
	return time.Date(y, m+1, 1, 0, 0, 0, 0, time.UTC).Unix() - l.start
}

// monthSeconds is the length, in seconds, of the calendar month holding
// tick t's instant.
// @spec-link [[rule_hosting_prorated_to_the_second]]
func (l *Ledger) monthSeconds(t int64) int64 {
	y, m, _ := l.instant(t).Date()
	first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 1, 0).Unix() - first.Unix()
}

// hosting is box's charge for the meters so far, over a month of
// monthSeconds: per size used, its price times the seconds used divided by
// the month's seconds, each share rounded down to the micro-unit, summed.
// @spec-link [[rule_hosting_prorated_to_the_second]]
func (l *Ledger) hosting(box int, monthSeconds int64) money.Amount {
	var sum money.Amount
	for _, u := range l.meters.boxes[box].sizes {
		price, ok := l.sizePrices[u.Size]
		if !ok {
			panic(fmt.Sprintf("ledger: box %s used size %q, which has no price", l.meters.boxes[box].id, u.Size))
		}
		sum += money.Prorate(price, u.Seconds, monthSeconds)
	}
	return sum
}

// NextDay returns the first tick after tick after whose instant is 00:00
// UTC: the next tick the simulation queues a daily batch at. NextDay(0) is
// the game's first batch, the first 00:00 UTC strictly after the start, so
// a game starting at 00:00 has none at tick 0.
// @spec-link [[rule_daily_batch]]
// @spec-link [[specification_daily_batch_queue_entry]]
func (l *Ledger) NextDay(after int64) int64 {
	y, m, d := l.instant(after).Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, time.UTC).Unix() - l.start
}

// LastWorkingDay reports whether tick's instant falls on its month's last
// working day: its last Monday to Friday, on the UTC calendar, with no
// public holidays.
// @spec-link [[rule_payroll_last_working_day]]
func (l *Ledger) LastWorkingDay(tick int64) bool {
	at := l.instant(tick)
	y, m, d := at.Date()
	last := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC)
	for last.Weekday() == time.Saturday || last.Weekday() == time.Sunday {
		last = last.AddDate(0, 0, -1)
	}
	return d == last.Day()
}

// Bill books the batch of the month starting at tick, a tick NextBilling
// gave, then runs the cash checks once on the resulting balance. In order:
// one subscription_revenue entry per segment, one hosting_charge entry per
// box with no site for the month just ended (an owned box books none), one
// storage entry per cloud object storage bill (MS v0.5 §20), one
// recurring_expense entry per expense line, then one service_fee entry per
// fee, each kind in the order given; zero amounts are booked. The meters
// then restart for the new month. It returns the batch's entries and the
// checks' failures, in order; none means the balance passed. It panics on
// a tick that does not start a month after the start.
// @spec-link [[module_ledger]]
func (l *Ledger) Bill(tick int64, segments []SegmentBill, expenses []ExpenseLine, fees []ServiceFee, storage ...StorageBill) ([]Entry, []Failure) {
	from := l.journal.Len()
	l.billFirst(tick, segments, expenses, fees, storage)
	return l.journal.Entries(from), CheckCash(l.journal.Balance(), l.overdraft, l.objectives)
}

// Batch is what a daily batch books besides the hosting, which the ledger
// meters itself (MS v0.3 §9.1).
type Batch struct {
	// First says the batch's day is a 1st: the month's billing is booked
	// first, as Bill books it, for Segments (the monthly_calendar ones),
	// Expenses (the first_of_month lines) and Fees (the service fees).
	First    bool
	Segments []SegmentBill
	Expenses []ExpenseLine
	Fees     []ServiceFee
	// Storage is the cloud object storage boxes' months, on a 1st.
	Storage []StorageBill
	// Anniversary is the anniversary segments' revenue due that day, one
	// per segment with customers paying, in scenario order.
	Anniversary []AnniversaryBill
	// Invoices is the contract invoices paid that day, in the open list's
	// order (MS v0.3 §9.3).
	Invoices []InvoicePaid
	// Payroll is the last_working_day expense lines, given only on their
	// month's last working day.
	Payroll []ExpenseLine
}

// AnniversaryBill is what an anniversary segment's customers due at a
// batch pay: each its period's price, a month's or a year's.
type AnniversaryBill struct {
	ID        string
	Customers int64
	Price     money.Amount // what a customer pays for its period
	Yearly    bool         // the period is a year
}

// Batch books the daily batch at tick, a tick NextDay gave, in the order of
// MS v0.3 §9.1: on a 1st, the month's billing as Bill books it; then one
// subscription_revenue entry per anniversary segment given; then one
// invoice_payment entry per invoice paid; then one recurring_expense entry
// per payroll line given. It then runs the
// cash checks once, when the batch booked anything; a batch that books
// nothing leaves the balance as the last checks saw it. It returns the
// batch's entries and the checks' failures, in order. It panics on a tick
// that is not 00:00 UTC after the start, or that is not a 1st with First.
// @spec-link [[module_ledger]]
// @spec-link [[rule_customers_pay_in_advance]]
// @spec-link [[rule_daily_batch]]
// @spec-link [[specification_daily_batch_queue_entry]]
func (l *Ledger) Batch(tick int64, b Batch) ([]Entry, []Failure) {
	at := l.instant(tick)
	if tick <= 0 || at.Hour() != 0 || at.Minute() != 0 || at.Second() != 0 {
		panic(fmt.Sprintf("ledger: tick %d (%s) does not start a day after the start", tick, at.Format(time.RFC3339)))
	}
	from := l.journal.Len()
	if b.First {
		l.billFirst(tick, b.Segments, b.Expenses, b.Fees, b.Storage)
	}
	for _, a := range b.Anniversary {
		s := SegmentBill{ID: a.ID, Customers: a.Customers, PricePerMonth: a.Price}
		description := subscriptionDescription(s)
		if a.Yearly {
			description += " a year"
		}
		l.journal.Append(tick, KindSubscriptionRevenue, a.ID, description, subscription(s))
	}
	l.invoicePayments(tick, b.Invoices)
	l.expenses(tick, b.Payroll)
	if l.journal.Len() == from {
		return nil, nil
	}
	return l.journal.Entries(from), CheckCash(l.journal.Balance(), l.overdraft, l.objectives)
}

// Book books one entry outside a batch (a refund, an offer's payment) at
// tick, then runs the cash checks at once on the resulting balance.
// @spec-link [[module_ledger]]
// @spec-link [[rule_cash_checks_on_any_day]]
func (l *Ledger) Book(tick int64, kind EntryKind, subject, description string, amount money.Amount) (Entry, []Failure) {
	e := l.journal.Append(tick, kind, subject, description, amount)
	return e, CheckCash(l.journal.Balance(), l.overdraft, l.objectives)
}

// billFirst books the month's billing of Bill, without its cash checks.
// @spec-link [[rule_billing_on_the_first]]
// @spec-link [[rule_customers_pay_in_advance]]
// @spec-link [[rule_site_box_not_billed_hosting]]
func (l *Ledger) billFirst(tick int64, segments []SegmentBill, expenses []ExpenseLine, fees []ServiceFee, storage []StorageBill) {
	at := l.instant(tick)
	if tick <= 0 || at.Day() != 1 || at.Hour() != 0 || at.Minute() != 0 || at.Second() != 0 {
		panic(fmt.Sprintf("ledger: tick %d (%s) does not start a month after the start", tick, at.Format(time.RFC3339)))
	}

	for _, s := range segments {
		l.journal.Append(tick, KindSubscriptionRevenue, s.ID, subscriptionDescription(s), subscription(s))
	}

	ended := l.monthSeconds(tick - 1)
	for i, b := range l.meters.boxes {
		if !b.owned {
			l.journal.Append(tick, KindHostingCharge, b.id, hostingDescription(b.sizes, ended), -l.hosting(i, ended))
		}
	}
	l.storage(tick, storage)

	l.expenses(tick, expenses)
	l.serviceFees(tick, fees)
	l.meters.reset()
}

// expenses books one recurring_expense entry per line, in the order given.
func (l *Ledger) expenses(tick int64, lines []ExpenseLine) {
	for _, e := range lines {
		label := e.Label
		if label == "" {
			label = e.ID
		}
		l.journal.Append(tick, KindRecurringExpense, e.ID, label, -e.Amount)
	}
}

// subscription is a segment's customers times its monthly price. It panics
// past the int64 range, far beyond the ranges of MS §9.1.
func subscription(s SegmentBill) money.Amount {
	if s.Customers < 0 || s.PricePerMonth < 0 {
		panic(fmt.Sprintf("ledger: segment %s bills %d customers at %d", s.ID, s.Customers, s.PricePerMonth))
	}
	if s.Customers != 0 && int64(s.PricePerMonth) > math.MaxInt64/s.Customers {
		panic(fmt.Sprintf("ledger: segment %s's revenue, %d × %d, overflows", s.ID, s.Customers, s.PricePerMonth))
	}
	return money.Amount(s.Customers) * s.PricePerMonth
}

func subscriptionDescription(s SegmentBill) string {
	noun := "customers"
	if s.Customers == 1 {
		noun = "customer"
	}
	return fmt.Sprintf("%d %s × %s", s.Customers, noun, s.PricePerMonth.Display())
}

func hostingDescription(sizes []SizeSeconds, monthSeconds int64) string {
	if len(sizes) == 0 {
		return "no usage"
	}
	parts := make([]string, len(sizes))
	for i, u := range sizes {
		parts[i] = fmt.Sprintf("%s for %d of %d seconds", u.Size, u.Seconds, monthSeconds)
	}
	return strings.Join(parts, "; ")
}

// Unbilled is the hosting accrued so far this month, at the billing formula
// over the current month's length, for a game at tick at (ticks 0 … at−1
// processed): the meters hold the month of tick at−1. It is never booked;
// at the end of the game it is the result's unbilled.
// @spec-link [[rule_unbilled_hosting_reported]]
func (l *Ledger) Unbilled(at int64) money.Amount {
	if at <= 0 {
		return 0
	}
	month := l.monthSeconds(at - 1)
	var sum money.Amount
	for i := range l.meters.boxes {
		sum += l.hosting(i, month)
	}
	return sum
}
