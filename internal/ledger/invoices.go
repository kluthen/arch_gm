package ledger

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// The invoicing periods an account may have (MS v0.3 §7.3), named as the
// scenario writes them.
const (
	InvoicingAnnual    = "annual"
	InvoicingQuarterly = "quarterly"
	InvoicingMonthly   = "monthly"
)

// periodMonths are each invoicing's months per period.
var periodMonths = map[string]int64{InvoicingAnnual: 12, InvoicingQuarterly: 3, InvoicingMonthly: 1}

// Term is one contract term under the billing model contract_invoice (MS
// v0.3 §9.3): what its invoice schedule derives from.
type Term struct {
	Start       time.Time    // the term's start
	Months      int64        // term_months
	Invoicing   string       // annual, quarterly or monthly
	Value       money.Amount // contract_value, a year's
	PaymentDays int64        // payment_terms_days
}

// period is the term's invoicing period in months. It panics on an
// invoicing a checked scenario cannot have.
func (t Term) period() int64 {
	p, ok := periodMonths[t.Invoicing]
	if !ok {
		panic(fmt.Sprintf("ledger: invoicing %q", t.Invoicing))
	}
	return p
}

// Invoices is how many invoices the term has: ceil(term_months / period),
// the last period shorter when the term is not a whole number of periods.
// @spec-link [[rule_contract_invoicing]]
func (t Term) Invoices() int64 {
	p := t.period()
	return (t.Months + p - 1) / p
}

// Total is the term's total: contract_value · term_months / 12, rounded
// down to the micro-unit.
func (t Term) Total() money.Amount {
	return t.Value * money.Amount(t.Months) / 12
}

// Amount is invoice k's amount, from 0: a full period's, contract_value ·
// period / 12 rounded down; the last takes the remainder of the term's
// total, so the invoices always add up to it.
// @spec-link [[rule_contract_invoicing]]
func (t Term) Amount(k int64) money.Amount {
	full := t.Value * money.Amount(t.period()) / 12
	if n := t.Invoices(); k == n-1 {
		return t.Total() - money.Amount(n-1)*full
	}
	return full
}

// Issued is invoice k's issue instant: the term's start plus k periods in
// calendar months, the day of the month clamped to that month's last day,
// at the start's time of day, in UTC.
func (t Term) Issued(k int64) time.Time {
	return addMonths(t.Start, k*t.period())
}

// Due is invoice k's due instant: its issue plus payment_terms_days days.
func (t Term) Due(k int64) time.Time {
	return t.Issued(k).Add(time.Duration(t.PaymentDays) * 24 * time.Hour)
}

// addMonths is at plus months calendar months, the day of the month
// clamped to the month's last day, at at's time of day, in UTC: the same
// arithmetic as a term's renewal.
func addMonths(at time.Time, months int64) time.Time {
	u := at.UTC()
	y, m, d := u.Date()
	first := time.Date(y, m+time.Month(months), 1, u.Hour(), u.Minute(), u.Second(), 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d, last)-1)
}

// PayingBatch is the tick of the daily batch an invoice due at tick due is
// paid at: the first 00:00 UTC at or after its due instant. The tick may
// be at or before 0 for an invoice settled before the game.
// @spec-link [[rule_contract_invoicing]]
func (l *Ledger) PayingBatch(due int64) int64 {
	at := l.instant(due)
	if at.Hour() == 0 && at.Minute() == 0 && at.Second() == 0 {
		return due
	}
	return l.NextDay(due)
}

// Invoice is one issued invoice not yet paid: a receivable.
type Invoice struct {
	Segment int // its segment's index in scenario order
	Account int // its account's index in the segment's account list
	Amount  money.Amount
	Issued  int64 // its issue instant, in seconds from the start
	Due     int64 // its due instant, issue plus payment_terms_days days
}

// compareInvoices is the open list's order: issue order, ties by segment
// then account.
func compareInvoices(a, b Invoice) int {
	return cmp.Or(cmp.Compare(a.Issued, b.Issued), cmp.Compare(a.Segment, b.Segment), cmp.Compare(a.Account, b.Account))
}

// Open is the open invoices, the receivables, in issue order, ties by
// segment then account (specification_contract_invoices_state).
type Open struct {
	list []Invoice
}

// Add puts an issued invoice in the list at its place.
// @spec-link [[specification_contract_invoices_state]]
func (o *Open) Add(inv Invoice) {
	i, _ := slices.BinarySearchFunc(o.list, inv, compareInvoices)
	o.list = slices.Insert(o.list, i, inv)
}

// List is the open invoices, in order. The caller must not change it.
func (o *Open) List() []Invoice { return o.list }

// Sorted reports whether invoices are in the open list's order, no two
// alike.
func Sorted(invoices []Invoice) bool {
	for i := 1; i < len(invoices); i++ {
		if compareInvoices(invoices[i-1], invoices[i]) >= 0 {
			return false
		}
	}
	return true
}

// Set replaces the list, which must be in order (a decoded state).
func (o *Open) Set(invoices []Invoice) { o.list = invoices }

// Take removes and returns, in list order, the invoices paid at the batch
// of tick batch: those due at or before it.
// @spec-link [[specification_contract_invoices_state]]
func (o *Open) Take(batch int64) []Invoice {
	var paid []Invoice
	kept := o.list[:0]
	for _, inv := range o.list {
		if inv.Due <= batch {
			paid = append(paid, inv)
		} else {
			kept = append(kept, inv)
		}
	}
	o.list = kept
	return paid
}

// InvoicePaid is an invoice paid at a batch, as the ledger books it.
type InvoicePaid struct {
	Account string // the account's id, the entry's subject
	Label   string // the account's label
	Amount  money.Amount
	Issued  time.Time
}

// invoicePayments books one invoice_payment entry per invoice paid, in the
// order given.
func (l *Ledger) invoicePayments(tick int64, paid []InvoicePaid) {
	for _, p := range paid {
		l.journal.Append(tick, KindInvoicePayment, p.Account,
			fmt.Sprintf("%s, invoice of %s", p.Label, p.Issued.UTC().Format(time.DateOnly)), p.Amount)
	}
}
