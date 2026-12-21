package ledger

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
)

// upcomingFixture is a company at 2027-01-20 12:00 UTC, from a start on
// 2027-01-04: a monthly_calendar segment Plans of 3 customers at 10.00; an
// anniversary segment Bakeries at 49.00 a month with one customer on each
// of the 14th (two), the 21st, the 25th and the 31st and two sign-ups
// pending; a yearly one, Studios, at 490.00, one customer on 3 February;
// two open invoices and two of current terms not yet issued; Tools,
// 40.00 on each 1st, and Salaries, 5,000.00 on the last working day; the
// app server, 31.00 a month, used 16.5 days of January, the database not
// at all.
func upcomingFixture(t *testing.T) (*Ledger, Coming) {
	start := at(t, "2027-01-04T00:00:00Z")
	tick := func(s string) int64 { return at(t, s).Unix() - start.Unix() }
	l := New(Config{Start: start, Boxes: []string{"app", "db"}, SizePrices: map[string]money.Amount{"vm-1": units(31), "db-1": units(25)}})
	l.Meters().Restore(0, []SizeSeconds{{Size: "vm-1", Seconds: 16*day + day/2}})
	bakeries := &Groups{Days: make([]int64, monthDays), Pending: 2}
	bakeries.Days[13], bakeries.Days[20], bakeries.Days[24], bakeries.Days[30] = 2, 1, 1, 1
	studios := &Groups{Yearly: true, Days: make([]int64, yearDays)}
	studios.Days[leapYearDay(2, 3)] = 1
	return l, Coming{
		At:          tick("2027-01-20T12:00:00Z"),
		DayCash:     true,
		Monthly:     []ComingSegment{{ID: "plans", Label: "Plans", Customers: 3, PricePerMonth: units(10)}},
		Anniversary: []ComingGroups{{ID: "bakeries", Label: "Bakeries", Groups: *bakeries, Price: units(49)}, {ID: "studios", Label: "Studios", Groups: *studios, Price: units(490)}},
		Invoices: []ComingInvoice{
			{Account: "acme", Label: "Acme & Co", Amount: units(3000), Due: tick("2027-01-22T10:00:00Z")},
			{Account: "brill", Label: "Brill LLP", Amount: 416_670_833, Due: tick("2027-01-25T00:00:00Z")},
			{Account: "brill", Label: "Brill LLP", Amount: 416_670_833, Due: tick("2027-02-19T00:00:00Z")},
			{Account: "acme", Label: "Acme & Co", Amount: units(3000), Due: tick("2027-03-10T00:00:00Z")},
		},
		Expenses:  []ExpenseLine{{ID: "tools", Label: "Tools", Amount: units(40)}},
		Payroll:   []ExpenseLine{{ID: "salaries", Label: "Salaries", Amount: units(5000)}},
		BoxLabels: []string{"App server", "Database"},
	}
}

// The upcoming rows of the fixture, worked by hand: the batches from 21
// January to 19 February (30 days after 20 January 12:00), in date order,
// and on one date in the batch's order. The sign-ups pay at the first
// batch, with the 21st's group; the 31st's group pays on 31 January; the
// hosting is 31.00 × 16.5 / 31 days; the database's 0 and the 14th's next
// month (21 February, past the window) have no row; Brill's next invoice,
// not yet issued, is paid on 19 February, Acme's next on 10 March, past
// the window.
//
// @test-link [[rule_cash_timing_in_view]]
// @test-link [[specification_contract_invoices_state]]
func TestUpcomingHandWorked(t *testing.T) {
	l, c := upcomingFixture(t)
	type row struct {
		date           string
		kind           EntryKind
		subject, label string
		amount         money.Amount
		estimate       bool
	}
	var got []row
	for _, u := range l.Upcoming(c) {
		got = append(got, row{l.instant(u.Tick).Format("2006-01-02T15:04"), u.Kind, u.Subject, u.Label, u.Amount, u.Estimate})
	}
	want := []row{
		{"2027-01-21T00:00", KindSubscriptionRevenue, "bakeries", "Bakeries, billing day 21", units(147), true},
		{"2027-01-23T00:00", KindInvoicePayment, "acme", "Acme & Co", units(3000), false},
		{"2027-01-25T00:00", KindSubscriptionRevenue, "bakeries", "Bakeries, billing day 25", units(49), true},
		{"2027-01-25T00:00", KindInvoicePayment, "brill", "Brill LLP", 416_670_833, false},
		{"2027-01-29T00:00", KindRecurringExpense, "salaries", "Salaries", -units(5000), false},
		{"2027-01-31T00:00", KindSubscriptionRevenue, "bakeries", "Bakeries, billing day 31", units(49), true},
		{"2027-02-01T00:00", KindSubscriptionRevenue, "plans", "Plans, billing day 1", units(30), true},
		{"2027-02-01T00:00", KindHostingCharge, "app", "App server", -16_500_000, true},
		{"2027-02-01T00:00", KindRecurringExpense, "tools", "Tools", -units(40), false},
		{"2027-02-03T00:00", KindSubscriptionRevenue, "studios", "Studios, billing date 3 February", units(490), true},
		{"2027-02-14T00:00", KindSubscriptionRevenue, "bakeries", "Bakeries, billing day 14", units(98), true},
		{"2027-02-19T00:00", KindInvoicePayment, "brill", "Brill LLP", 416_670_833, false},
	}
	if !slices.Equal(got, want) {
		t.Errorf("upcoming rows:\n%+v\nwant\n%+v", got, want)
	}

	// The rows read the state and change none of it.
	if c.Anniversary[0].Groups.Pending != 2 || l.Unbilled(c.At) != 16_500_000 {
		t.Error("computing the rows changed the groups or the meters")
	}
}

// A movement that rounds to 0.00 has no row, as one of 0 has none: the
// database used 500 s of January costs 25.00 × 500 / 31 days, 0.004667,
// shown 0.00; used 600 s, 0.005600, shown 0.01, it has its row.
//
// @test-link [[rule_cash_timing_in_view]]
func TestUpcomingDropsRowsRoundingToZero(t *testing.T) {
	for _, w := range []struct {
		seconds int64
		want    []money.Amount
	}{
		{500, nil},
		{600, []money.Amount{-5_600}},
	} {
		l, c := upcomingFixture(t)
		l.Meters().Restore(1, []SizeSeconds{{Size: "db-1", Seconds: w.seconds}})
		var got []money.Amount
		for _, u := range l.Upcoming(c) {
			if u.Kind == KindHostingCharge && u.Subject == "db" {
				got = append(got, u.Amount)
			}
		}
		if !slices.Equal(got, w.want) {
			t.Errorf("the database used %d s: hosting rows %v, want %v", w.seconds, got, w.want)
		}
	}
}

// Without day-level cash only the 1sts have a batch: the month's
// subscription revenue, the hosting so far and the first_of_month lines.
// At a 00:00 the batch due then and not yet applied is the first row's;
// the window ends 30 days later, that day's batch included.
//
// @test-link [[rule_cash_timing_in_view]]
func TestUpcomingWindow(t *testing.T) {
	l, c := upcomingFixture(t)
	c.DayCash, c.Anniversary, c.Invoices, c.Payroll = false, nil, nil, nil
	var dates []string
	for _, u := range l.Upcoming(c) {
		dates = append(dates, l.instant(u.Tick).Format("2006-01-02")+" "+u.Subject)
	}
	if want := []string{"2027-02-01 plans", "2027-02-01 app", "2027-02-01 tools"}; !slices.Equal(dates, want) {
		t.Errorf("without day-level cash: %v, want %v", dates, want)
	}

	_, c = upcomingFixture(t)
	first := at(t, "2027-02-01T00:00:00Z").Unix() - at(t, "2027-01-04T00:00:00Z").Unix()
	for _, w := range []struct {
		at   int64
		want []string
	}{
		{first, []string{"2027-02-01", "2027-02-02", "2027-03-03"}},
		{first + 1, []string{"2027-02-02", "2027-03-03"}},
	} {
		c.At = w.at
		c.Invoices = []ComingInvoice{
			{Account: "a", Label: "A", Amount: units(1), Due: first},
			{Account: "b", Label: "B", Amount: units(1), Due: first + 86400},
			{Account: "c", Label: "C", Amount: units(1), Due: first + 30*86400},
			{Account: "d", Label: "D", Amount: units(1), Due: first + 30*86400 + 1},
		}
		var got []string
		for _, u := range l.Upcoming(c) {
			if u.Kind == KindInvoicePayment {
				got = append(got, l.instant(u.Tick).Format("2006-01-02"))
			}
		}
		if !slices.Equal(got, w.want) {
			t.Errorf("at %d: invoice payments on %v, want %v", w.at, got, w.want)
		}
	}
}
