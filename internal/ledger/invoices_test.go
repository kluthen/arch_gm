package ledger

import (
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// A term is cut into ceil(term_months / period) invoices; a full period's
// is contract_value · period / 12 rounded down, the last takes the rest of
// the term's total, so they always add up to it.
//
// @test-link [[rule_contract_invoicing]]
// @test-link [[specification_contract_invoices_state]]
func TestTermInvoices(t *testing.T) {
	start := at(t, "2026-06-01T00:00:00Z")
	for _, c := range []struct {
		what      string
		months    int64
		invoicing string
		value     money.Amount
		want      []money.Amount
	}{
		{"a 14-month term invoiced annually: 12 months, then 2", 14, InvoicingAnnual, units(12000), []money.Amount{units(12000), units(2000)}},
		{"12 months quarterly", 12, InvoicingQuarterly, units(12000), []money.Amount{units(3000), units(3000), units(3000), units(3000)}},
		{"7 months quarterly: the last period a month", 7, InvoicingQuarterly, units(10000), []money.Amount{units(2500), units(2500), 833_333_333}},
		{"a month monthly, rounded down to the micro-unit", 1, InvoicingMonthly, 5_000_050_000, []money.Amount{416_670_833}},
		{"13 months annually", 13, InvoicingAnnual, units(1000), []money.Amount{units(1000), 83_333_333}},
		{"3 months monthly of 100.00: 8.333333 twice, the rest last", 3, InvoicingMonthly, units(100), []money.Amount{8_333_333, 8_333_333, 8_333_334}},
		{"a contract of 0", 12, InvoicingMonthly, 0, slices.Repeat([]money.Amount{0}, 12)},
	} {
		term := Term{Start: start, Months: c.months, Invoicing: c.invoicing, Value: c.value, PaymentDays: 30}
		var got []money.Amount
		var sum money.Amount
		for k := range term.Invoices() {
			got = append(got, term.Amount(k))
			sum += term.Amount(k)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: invoices %v, want %v", c.what, got, c.want)
		}
		if total := c.value * money.Amount(c.months) / 12; sum != total || term.Total() != total {
			t.Errorf("%s: invoices sum to %d, the term's total is %d", c.what, sum, term.Total())
		}
	}
}

// Invoice k is issued at the term's start plus k periods in calendar
// months, the day clamped to the month's last day, at the start's time of
// day; it is due payment_terms_days days later.
//
// @test-link [[rule_contract_invoicing]]
// @test-link [[specification_contract_invoices_state]]
func TestTermIssueAndDue(t *testing.T) {
	q := Term{Start: at(t, "2026-06-01T00:00:00Z"), Months: 12, Invoicing: InvoicingQuarterly, Value: units(12000), PaymentDays: 60}
	for k, want := range []string{"2026-06-01T00:00:00Z", "2026-09-01T00:00:00Z", "2026-12-01T00:00:00Z", "2027-03-01T00:00:00Z"} {
		if got := q.Issued(int64(k)); !got.Equal(at(t, want)) {
			t.Errorf("quarterly invoice %d issued %s, want %s", k, got, want)
		}
		if got := q.Due(int64(k)); !got.Equal(at(t, want).Add(60 * 24 * time.Hour)) {
			t.Errorf("quarterly invoice %d due %s, want 60 days after its issue", k, got)
		}
	}
	m := Term{Start: at(t, "2027-01-31T09:30:00Z"), Months: 4, Invoicing: InvoicingMonthly, Value: units(1200)}
	for k, want := range []string{"2027-01-31T09:30:00Z", "2027-02-28T09:30:00Z", "2027-03-31T09:30:00Z", "2027-04-30T09:30:00Z"} {
		if got := m.Issued(int64(k)); !got.Equal(at(t, want)) {
			t.Errorf("monthly invoice %d issued %s, want %s: each clamped from the start", k, got, want)
		}
	}
	if got := m.Due(0); !got.Equal(m.Issued(0)) {
		t.Errorf("net 0: due %s, issued %s", got, m.Issued(0))
	}
}

// An invoice is paid at the first daily batch at or after its due
// instant: the same 00:00 when it falls due then, else the next.
//
// @test-link [[rule_contract_invoicing]]
func TestPayingBatch(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-04T00:00:00Z")})
	for _, c := range []struct{ due, want int64 }{
		{0, 0},
		{1, day},
		{day, day},
		{day + 36000, 2 * day},
		{-3600, 0},
		{-day - 1, -day},
	} {
		if got := l.PayingBatch(c.due); got != c.want {
			t.Errorf("PayingBatch(%d) = %d, want %d", c.due, got, c.want)
		}
	}
	mid := New(Config{Start: at(t, "2027-01-04T10:00:00Z")})
	if got := mid.PayingBatch(-5 * 3600); got != 14*3600 {
		t.Errorf("due at 05:00 on a start at 10:00: paid at %d, want the next midnight, 50400", got)
	}
}

// The open list keeps issue order, ties by segment then account, however
// the invoices are added; a batch takes those due at or before it, in that
// order, and leaves the others.
//
// @test-link [[specification_contract_invoices_state]]
func TestOpenInvoices(t *testing.T) {
	var o Open
	add := []Invoice{
		{Segment: 1, Account: 0, Amount: 4, Issued: 10, Due: 100},
		{Segment: 0, Account: 2, Amount: 3, Issued: 10, Due: 50},
		{Segment: 0, Account: 1, Amount: 1, Issued: -5, Due: 200},
		{Segment: 0, Account: 0, Amount: 2, Issued: 10, Due: 100},
	}
	for _, inv := range add {
		o.Add(inv)
	}
	want := []Invoice{add[2], add[3], add[1], add[0]}
	if !slices.Equal(o.List(), want) || !Sorted(o.List()) {
		t.Fatalf("open list %+v, want %+v", o.List(), want)
	}
	if paid := o.Take(100); !slices.Equal(paid, []Invoice{add[3], add[1], add[0]}) {
		t.Errorf("paid at 100: %+v", paid)
	}
	if !slices.Equal(o.List(), []Invoice{add[2]}) {
		t.Errorf("left open: %+v", o.List())
	}
	if paid := o.Take(150); paid != nil {
		t.Errorf("paid at 150: %+v", paid)
	}
	if Sorted([]Invoice{add[3], add[3]}) {
		t.Error("two invoices alike are in order")
	}
}

// Inside a batch the invoice payments received come after the anniversary
// revenue and before the payroll, one invoice_payment entry each in the
// order given, subject the account.
//
// @test-link [[specification_daily_batch_queue_entry]]
// @test-link [[rule_contract_invoicing]]
func TestBatchBooksInvoicePayments(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-04T00:00:00Z"), StartingCash: units(2000)})
	tick := at(t, "2027-01-29T00:00:00Z").Unix() - at(t, "2027-01-04T00:00:00Z").Unix()
	entries, failures := l.Batch(tick, Batch{
		Anniversary: []AnniversaryBill{{ID: "bakeries", Customers: 1, Price: units(49)}},
		Invoices: []InvoicePaid{
			{Account: "acme", Label: "Acme & Co", Amount: units(3000), Issued: at(t, "2026-12-01T00:00:00Z")},
			{Account: "brill", Label: "Brill LLP", Amount: 416_670_833, Issued: at(t, "2026-12-20T00:00:00Z")},
		},
		Payroll: []ExpenseLine{{ID: "salaries", Label: "Salaries", Amount: units(5000)}},
	})
	if failures != nil {
		t.Fatalf("failures %v", failures)
	}
	type row struct {
		kind                 EntryKind
		subject, description string
		amount               money.Amount
	}
	var got []row
	for _, e := range entries {
		got = append(got, row{e.Kind, e.Subject, e.Description, e.Amount})
	}
	want := []row{
		{KindSubscriptionRevenue, "bakeries", "1 customer × 49.00", units(49)},
		{KindInvoicePayment, "acme", "Acme & Co, invoice of 2026-12-01", units(3000)},
		{KindInvoicePayment, "brill", "Brill LLP, invoice of 2026-12-20", 416_670_833},
		{KindRecurringExpense, "salaries", "Salaries", -units(5000)},
	}
	if !slices.Equal(got, want) {
		t.Errorf("entries %+v, want %+v", got, want)
	}
}
