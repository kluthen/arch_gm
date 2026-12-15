package ledger

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
)

// The daily batch is due at every 00:00 UTC strictly after the start: the
// start instant belongs to before the game.
//
// @test-link [[rule_daily_batch]]
// @test-link [[specification_daily_batch_queue_entry]]
func TestNextDay(t *testing.T) {
	for _, c := range []struct {
		start      string
		after      int64
		next       int64
		whatItSays string
	}{
		{"2027-01-04T00:00:00Z", 0, day, "a start at 00:00 has no batch at tick 0"},
		{"2027-01-04T09:30:00Z", 0, 14*3600 + 30*60, "a start in the day: its next midnight"},
		{"2027-01-04T00:00:00Z", day, 2 * day, "from one batch to the next"},
		{"2027-01-31T00:00:00Z", 0, day, "across a month's end"},
		{"2027-12-31T12:00:00Z", 0, 12 * 3600, "across a year's end"},
	} {
		l := New(Config{Start: at(t, c.start)})
		if got := l.NextDay(c.after); got != c.next {
			t.Errorf("%s: NextDay(%d) from %s = %d, want %d", c.whatItSays, c.after, c.start, got, c.next)
		}
	}
}

// The last working day is the month's last Monday to Friday, UTC, without
// public holidays.
//
// @test-link [[rule_payroll_last_working_day]]
func TestLastWorkingDay(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-01T00:00:00Z")})
	tick := func(s string) int64 { return at(t, s).Unix() - at(t, "2027-01-01T00:00:00Z").Unix() }
	for _, c := range []struct {
		day  string
		want bool
	}{
		{"2027-01-29T00:00:00Z", true},  // January 2027 ends on a Sunday: the Friday before
		{"2027-01-31T00:00:00Z", false}, // the Sunday itself
		{"2027-01-30T00:00:00Z", false}, // the Saturday
		{"2027-01-28T00:00:00Z", false},
		{"2027-02-26T00:00:00Z", true},  // February 2027 ends on a Sunday too
		{"2027-03-31T00:00:00Z", true},  // a Wednesday, the month's last day
		{"2027-07-30T00:00:00Z", true},  // July 2027 ends on a Saturday
		{"2027-07-31T00:00:00Z", false}, //
		{"2027-04-30T12:00:00Z", true},  // any instant of the day
	} {
		if got := l.LastWorkingDay(tick(c.day)); got != c.want {
			t.Errorf("LastWorkingDay(%s) = %v, want %v", c.day, got, c.want)
		}
	}
}

// On a 1st the month's billing comes first, in its own order, then the
// anniversary revenue, then the payroll; the cash checks run once, on the
// batch's final balance.
//
// @test-link [[rule_daily_batch]]
// @test-link [[rule_payroll_last_working_day]]
// @test-link [[specification_daily_batch_queue_entry]]
func TestBatchOrder(t *testing.T) {
	l := New(Config{
		Start: at(t, "2027-01-04T00:00:00Z"), StartingCash: units(100), Boxes: []string{"app"},
		SizePrices: map[string]money.Amount{"vm-1": units(31)}, CashObjectives: []CashObjective{{Index: 0, Amount: 0}},
	})
	meter(l, 0, "vm-1", day)
	first := l.NextBilling(0) // 2027-02-01, which is not a last working day
	entries, failures := l.Batch(first, Batch{
		First:       true,
		Segments:    []SegmentBill{{ID: "cafes", Customers: 2, PricePerMonth: units(10)}},
		Expenses:    []ExpenseLine{{ID: "tools", Label: "Tools", Amount: units(5)}},
		Anniversary: []AnniversaryBill{{ID: "bakeries", Customers: 3, Price: units(120), Yearly: true}},
		Payroll:     []ExpenseLine{{ID: "salaries", Label: "Salaries", Amount: units(500)}},
	})
	var got []string
	for _, e := range entries {
		if e.Tick != first {
			t.Errorf("entry %+v not booked at the batch's tick %d", e, first)
		}
		got = append(got, string(e.Kind)+":"+e.Subject)
	}
	want := []string{
		string(KindSubscriptionRevenue) + ":cafes", string(KindHostingCharge) + ":app", string(KindRecurringExpense) + ":tools",
		string(KindSubscriptionRevenue) + ":bakeries", string(KindRecurringExpense) + ":salaries",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the batch booked %v, want %v", got, want)
	}
	if d := entries[3].Description; d != "3 customers × 120.00 a year" {
		t.Errorf("the anniversary entry reads %q", d)
	}
	if entries[3].Amount != units(360) {
		t.Errorf("the anniversary revenue is %d, want 3 × 120.00", entries[3].Amount)
	}
	// 100 + 20 − 1 − 5 + 360 − 500 = −26: the checks see the final balance
	// once, below both the overdraft and the objective.
	if !slices.Equal(failures, []Failure{{Bankrupt: true}, {Objective: 0}}) {
		t.Errorf("failures %+v, want bankruptcy then objective 0", failures)
	}
	if u := l.Meters().Usage(0); len(u) != 0 {
		t.Errorf("the meters after a 1st: %+v, want them restarted", u)
	}
	checkConserved(t, l.Journal())
}

// A batch on another day books only what falls due that day, leaves the
// meters running, and a batch that books nothing runs no check.
//
// @test-link [[rule_daily_batch]]
// @test-link [[rule_cash_checks_on_any_day]]
func TestBatchOffTheFirst(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-04T00:00:00Z"), StartingCash: units(-1), Boxes: []string{"app"},
		SizePrices: map[string]money.Amount{"vm-1": units(31)}})
	meter(l, 0, "vm-1", 10)
	entries, failures := l.Batch(day, Batch{})
	if entries != nil || failures != nil {
		t.Errorf("an empty batch gave entries %+v, failures %+v; want neither, though the balance is below zero", entries, failures)
	}
	payday := int64(25 * day) // 2027-01-29
	entries, failures = l.Batch(payday, Batch{Payroll: []ExpenseLine{{ID: "salaries", Amount: units(4)}}})
	if len(entries) != 1 || entries[0].Kind != KindRecurringExpense || entries[0].Description != "salaries" || entries[0].Amount != -units(4) {
		t.Fatalf("the payroll batch booked %+v", entries)
	}
	if !slices.Equal(failures, []Failure{{Bankrupt: true}}) {
		t.Errorf("failures %+v, want bankruptcy, between two 1sts", failures)
	}
	if u := l.Meters().Usage(0); len(u) != 1 || u[0].Seconds != 10 {
		t.Errorf("the meters after a batch off the 1st: %+v, want them still counting", u)
	}
}

// @test-link [[rule_daily_batch]]
func TestBatchPanicsOffMidnight(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-04T00:00:00Z")})
	for _, c := range []struct {
		tick int64
		b    Batch
	}{{0, Batch{}}, {1, Batch{}}, {day + 60, Batch{}}, {day, Batch{First: true}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Batch at tick %d (first %v) did not panic", c.tick, c.b.First)
				}
			}()
			l.Batch(c.tick, c.b)
		}()
	}
}

// An entry booked outside a batch is checked at once, at its own tick, and
// the new kinds keep money conserved.
//
// @test-link [[rule_cash_checks_on_any_day]]
// @test-link [[rule_new_ledger_entry_kinds]]
func TestBookChecksAtOnce(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-04T00:00:00Z"), StartingCash: units(10), Overdraft: units(5),
		CashObjectives: []CashObjective{{Index: 2, Amount: units(1)}}})
	e, failures := l.Book(3601, KindOfferPayment, "deal", "Signing bonus", units(7))
	if e.Tick != 3601 || e.BalanceAfter != units(17) || failures != nil {
		t.Errorf("an offer payment in: %+v, failures %+v", e, failures)
	}
	_, failures = l.Book(7200, KindRefund, "bakeries", "1 refund", -units(17))
	if !slices.Equal(failures, []Failure{{Objective: 2}}) {
		t.Errorf("a refund to zero: failures %+v, want objective 2 only (the overdraft holds)", failures)
	}
	_, failures = l.Book(7300, KindRefund, "bakeries", "1 refund", -units(6))
	if !slices.Equal(failures, []Failure{{Bankrupt: true}, {Objective: 2}}) {
		t.Errorf("below the overdraft: failures %+v", failures)
	}
	checkConserved(t, l.Journal())
}
