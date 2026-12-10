package ledger

import (
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/rng"
)

const day = 86400

func at(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func units(n int64) money.Amount { return money.Amount(n * money.MicrosPerUnit) }

// prorateBig is price × used / month rounded down, in arbitrary precision.
func prorateBig(price money.Amount, used, month int64) money.Amount {
	p := new(big.Int).Mul(big.NewInt(int64(price)), big.NewInt(used))
	return money.Amount(p.Quo(p, big.NewInt(month)).Int64())
}

// meter counts n seconds for box at size.
func meter(l *Ledger, box int, size string, n int64) {
	for range n {
		l.Meters().Add(box, size)
	}
}

// checkConserved fails unless every entry's balance after is the starting
// cash plus the amounts so far, and the balance is the last of them.
func checkConserved(t *testing.T, j *Journal) {
	t.Helper()
	sum := j.StartingCash()
	for i, e := range j.Entries(0) {
		sum += e.Amount
		if e.BalanceAfter != sum {
			t.Fatalf("entry %d: balance after %d, want start + amounts so far = %d", i, e.BalanceAfter, sum)
		}
	}
	if j.Balance() != sum {
		t.Fatalf("balance %d, want start + every amount = %d", j.Balance(), sum)
	}
}

// @test-link [[entity_ledger_entry]]
// @test-link [[rule_ledger_append_only]]
func TestJournalAppendOnly(t *testing.T) {
	j := NewJournal(units(800))
	j.Append(31, KindSubscriptionRevenue, "bakeries", "", units(490))
	j.Append(31, KindHostingCharge, "app", "", -units(15))
	zero := j.Append(31, KindSubscriptionRevenue, "cafes", "", 0)
	j.Append(31, KindRecurringExpense, "tools", "", -units(40))

	if zero.BalanceAfter != units(1275) {
		t.Errorf("a zero entry's balance after = %d, want 1275.00", zero.BalanceAfter)
	}
	if j.Len() != 4 || j.Balance() != units(1235) {
		t.Fatalf("%d entries, balance %d; want 4 and 1235.00", j.Len(), j.Balance())
	}
	checkConserved(t, j)

	// The entries handed out are a copy: changing them changes no entry.
	got := j.Entries(0)
	got[0].Amount = 0
	if j.Entries(0)[0].Amount != units(490) {
		t.Error("changing a returned entry changed the journal")
	}
	if tail := j.Entries(2); len(tail) != 2 || tail[0].Subject != "cafes" {
		t.Errorf("Entries(2) = %+v", tail)
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_billing_on_the_first]]
func TestNextBilling(t *testing.T) {
	cases := []struct {
		name  string
		start string
		after int64
		want  string
	}{
		{"start mid-month", "2027-01-04T00:00:00Z", 0, "2027-02-01T00:00:00Z"},
		{"no billing at tick 0 of a game starting on a 1st", "2027-01-01T00:00:00Z", 0, "2027-02-01T00:00:00Z"},
		{"a minute before the 1st", "2026-12-31T23:59:00Z", 0, "2027-01-01T00:00:00Z"},
		{"after a billing tick", "2027-01-04T00:00:00Z", 28 * day, "2027-03-01T00:00:00Z"},
		{"the tick before a 1st", "2027-01-04T00:00:00Z", 28*day - 1, "2027-02-01T00:00:00Z"},
		{"across a leap February", "2028-02-01T00:00:00Z", 0, "2028-03-01T00:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, want := at(t, c.start), at(t, c.want)
			l := New(Config{Start: start})
			if got := l.NextBilling(c.after); got != want.Unix()-start.Unix() {
				t.Errorf("NextBilling(%d) = tick %d (%s), want %s", c.after, got, l.instant(got).Format(time.RFC3339), c.want)
			}
		})
	}

	// From one 1st to the next, the calendar months' lengths.
	start := at(t, "2027-01-01T00:00:00Z")
	l := New(Config{Start: start})
	var lengths []int64
	for prev := int64(0); len(lengths) < 26; {
		next := l.NextBilling(prev)
		lengths = append(lengths, (next-prev)/day)
		prev = next
	}
	want := []int64{
		31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31, // 2027
		31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31, // 2028, a leap year
		31, 28,
	}
	if !slices.Equal(lengths, want) {
		t.Errorf("months between billings = %v, want %v", lengths, want)
	}
}

// @test-link [[module_ledger]]
// @test-link [[req_economy]]
// @test-link [[rule_hosting_prorated_to_the_second]]
// @test-link [[rule_box_billed_in_every_state]]
func TestFullMonthCostsThePrice(t *testing.T) {
	months := []struct {
		first string
		days  int64
	}{
		{"2027-02-01T00:00:00Z", 28},
		{"2028-02-01T00:00:00Z", 29}, // leap year
		{"2027-04-01T00:00:00Z", 30},
		{"2027-01-01T00:00:00Z", 31},
	}
	prices := []money.Amount{units(15), 12_345_678, 1, money.MaxSizePricePerMonth}
	for _, m := range months {
		for _, price := range prices {
			l := New(Config{Start: at(t, m.first), Boxes: []string{"app"}, SizePrices: map[string]money.Amount{"vm-1": price}})
			next := l.NextBilling(0)
			if next != m.days*day {
				t.Fatalf("%s: first billing at tick %d, want %d", m.first, next, m.days*day)
			}
			// A box is metered whatever its state: a month down costs the
			// same as a month up.
			meter(l, 0, "vm-1", next)
			entries, failures := l.Bill(next, nil, nil, nil)
			if len(entries) != 1 || entries[0].Kind != KindHostingCharge || entries[0].Amount != -price {
				t.Errorf("%s (%d days), price %d: billed %+v, want one hosting charge of -%d", m.first, m.days, price, entries, price)
			}
			if len(failures) != 1 || !failures[0].Bankrupt {
				t.Errorf("%s: failures %+v, want bankruptcy from a zero start", m.first, failures)
			}
		}
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_hosting_prorated_to_the_second]]
func TestBillingAcrossMonths(t *testing.T) {
	// From the 15th of November 2027 to the 1st of April 2028, one box at
	// 30.00: the first charge covers only the seconds since the start, every
	// later one a whole month, 31, 31, 29 and 31 days long.
	start := at(t, "2027-11-15T00:00:00Z")
	l := New(Config{Start: start, StartingCash: units(1000), Boxes: []string{"app"}, SizePrices: map[string]money.Amount{"vm-2": units(30)}})
	end := at(t, "2028-04-01T00:00:00Z").Unix() - start.Unix()
	var got []money.Amount
	var on []string
	next := l.NextBilling(0)
	for tick := int64(0); tick <= end; tick++ {
		if tick == next {
			entries, _ := l.Bill(tick, nil, nil, nil)
			got = append(got, -entries[0].Amount)
			on = append(on, l.instant(tick).Format("2006-01-02"))
			next = l.NextBilling(tick)
		}
		l.Meters().Add(0, "vm-2")
	}
	want := []money.Amount{units(16), units(30), units(30), units(30), units(30)}
	if !slices.Equal(got, want) || !slices.Equal(on, []string{"2027-12-01", "2028-01-01", "2028-02-01", "2028-03-01", "2028-04-01"}) {
		t.Errorf("hosting charges %v on %v, want %v on each 1st from December to April", got, on, want)
	}
	checkConserved(t, l.Journal())
}

// @test-link [[module_ledger]]
// @test-link [[rule_hosting_prorated_to_the_second]]
func TestResizeProratedToTheSecond(t *testing.T) {
	prices := map[string]money.Amount{"vm-1": units(49), "vm-2": units(98)}
	const month = 30 * day // April 2027

	// Ten days at vm-1, then twenty at vm-2: 16.333333 + 65.333333.
	l := New(Config{Start: at(t, "2027-04-01T00:00:00Z"), Boxes: []string{"app"}, SizePrices: prices})
	meter(l, 0, "vm-1", 10*day)
	meter(l, 0, "vm-2", 20*day)
	entries, _ := l.Bill(month, nil, nil, nil)
	if entries[0].Amount != -81_666_666 {
		t.Errorf("mid-month resize charged %d, want -81666666", entries[0].Amount)
	}
	if want := "vm-1 for 864000 of 2592000 seconds; vm-2 for 1728000 of 2592000 seconds"; entries[0].Description != want {
		t.Errorf("description %q, want %q", entries[0].Description, want)
	}

	// A resize applied at any second n bills the new size from n: each
	// size's share is rounded down on its own, then summed.
	for _, n := range []int64{1, 59, 1_234_567, month - 1} {
		l := New(Config{Start: at(t, "2027-04-01T00:00:00Z"), Boxes: []string{"app"}, SizePrices: prices})
		meter(l, 0, "vm-1", n)
		meter(l, 0, "vm-2", month-n)
		entries, _ := l.Bill(month, nil, nil, nil)
		want := prorateBig(units(49), n, month) + prorateBig(units(98), month-n, month)
		if entries[0].Amount != -want {
			t.Errorf("resize at second %d: charged %d, want -%d", n, entries[0].Amount, want)
		}
	}

	// Back and forth: the meters add up per size, whatever the order.
	l = New(Config{Start: at(t, "2027-04-01T00:00:00Z"), Boxes: []string{"app"}, SizePrices: prices})
	meter(l, 0, "vm-1", 100)
	meter(l, 0, "vm-2", 50)
	meter(l, 0, "vm-1", 7)
	if got := l.Meters().Usage(0); !slices.Equal(got, []SizeSeconds{{"vm-1", 107}, {"vm-2", 50}}) {
		t.Errorf("usage %v, want vm-1 107 s then vm-2 50 s", got)
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_hosting_prorated_to_the_second]]
// @test-link [[rule_billing_on_the_first]]
func TestFirstHostingCoversSecondsSinceStart(t *testing.T) {
	// Started on Monday the 4th of January: 28 of January's 31 days.
	l := New(Config{Start: at(t, "2027-01-04T00:00:00Z"), Boxes: []string{"app"}, SizePrices: map[string]money.Amount{"vm-1": units(15)}})
	next := l.NextBilling(0)
	meter(l, 0, "vm-1", next)
	entries, _ := l.Bill(next, nil, nil, nil)
	if entries[0].Amount != -13_548_387 {
		t.Errorf("first charge %d, want -13548387 (15.00 × 28/31, rounded down)", entries[0].Amount)
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_billing_on_the_first]]
// @test-link [[rule_ledger_append_only]]
// @test-link [[rule_customers_pay_in_advance]]
// @test-link [[rule_unbilled_hosting_reported]]
func TestBillingBatch(t *testing.T) {
	start := at(t, "2027-03-01T00:00:00Z")
	l := New(Config{
		Start:        start,
		StartingCash: units(800),
		Boxes:        []string{"app", "db"},
		SizePrices:   map[string]money.Amount{"vm-1": units(15), "db-1": units(25)},
	})
	next := l.NextBilling(0)
	for range next {
		l.Meters().Add(0, "vm-1")
		l.Meters().Add(1, "db-1")
	}
	if got := l.Unbilled(next); got != units(40) {
		t.Errorf("unbilled before the bill = %d, want 40.00", got)
	}

	// Customers present at the billing tick pay for the month starting; a
	// segment without customers still gets its line.
	segments := []SegmentBill{
		{ID: "bakeries", Customers: 10, PricePerMonth: units(49)},
		{ID: "cafes", Customers: 0, PricePerMonth: units(29)},
		{ID: "florists", Customers: 1, PricePerMonth: 12_500_000},
	}
	expenses := []ExpenseLine{
		{ID: "tools", Label: "Domain, e-mail, accounting", Amount: units(40)},
		{ID: "office", Amount: units(100)},
	}
	entries, failures := l.Bill(next, segments, expenses, nil)

	want := []Entry{
		{next, KindSubscriptionRevenue, "bakeries", "10 customers × 49.00", units(490), units(1290)},
		{next, KindSubscriptionRevenue, "cafes", "0 customers × 29.00", 0, units(1290)},
		{next, KindSubscriptionRevenue, "florists", "1 customer × 12.50", 12_500_000, 1_302_500_000},
		{next, KindHostingCharge, "app", "vm-1 for 2678400 of 2678400 seconds", -units(15), 1_287_500_000},
		{next, KindHostingCharge, "db", "db-1 for 2678400 of 2678400 seconds", -units(25), 1_262_500_000},
		{next, KindRecurringExpense, "tools", "Domain, e-mail, accounting", -units(40), 1_222_500_000},
		{next, KindRecurringExpense, "office", "office", -units(100), 1_122_500_000},
	}
	if !slices.Equal(entries, want) {
		t.Errorf("batch:\n got %+v\nwant %+v", entries, want)
	}
	if failures != nil {
		t.Errorf("failures %+v, want none", failures)
	}
	checkConserved(t, l.Journal())

	// The meters restart: nothing is unbilled until the new month's first
	// second, then a box with no second this month is still a zero line.
	if got := l.Unbilled(next); got != 0 {
		t.Errorf("unbilled after the bill = %d, want 0", got)
	}
	l.Meters().Add(0, "vm-1")
	if got := l.Unbilled(next + 1); got != money.Prorate(units(15), 1, 30*day) {
		t.Errorf("unbilled one second into April = %d", got)
	}
	if got := l.Meters().Usage(1); len(got) != 0 {
		t.Errorf("db's meters after the bill = %v, want empty", got)
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_unbilled_hosting_reported]]
func TestUnbilled(t *testing.T) {
	const january = 31 * day
	price := units(31)
	l := New(Config{Start: at(t, "2027-01-01T00:00:00Z"), Boxes: []string{"app"}, SizePrices: map[string]money.Amount{"vm-1": price}})
	if got := l.Unbilled(0); got != 0 {
		t.Errorf("unbilled at tick 0 = %d, want 0", got)
	}
	prev := money.Amount(0)
	for tick := int64(0); tick < january; tick++ {
		l.Meters().Add(0, "vm-1")
		got := l.Unbilled(tick + 1)
		if got <= prev || got != money.Prorate(price, tick+1, january) {
			t.Fatalf("unbilled after tick %d = %d (previous %d), want %d", tick, got, prev, money.Prorate(price, tick+1, january))
		}
		prev = got
	}
	// At the end of January, before the 1st's bill: January's whole price,
	// over January's length, not February's.
	if prev != price {
		t.Errorf("unbilled for the whole of January = %d, want %d", prev, price)
	}
	l.Bill(january, nil, nil, nil)
	l.Meters().Add(0, "vm-1")
	if got := l.Unbilled(january + 1); got != 12 {
		t.Errorf("unbilled one second into February = %d, want 12 (31.00 / 2419200 s, rounded down)", got)
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_bankruptcy_below_overdraft]]
// @test-link [[rule_objective_keep_cash_above]]
// @test-link [[rule_failures_on_one_tick_ordered]]
func TestCheckCash(t *testing.T) {
	bankrupt := Failure{Bankrupt: true}
	cases := []struct {
		name       string
		balance    money.Amount
		overdraft  money.Amount
		objectives []CashObjective
		want       []Failure
	}{
		{"zero survives", 0, 0, nil, nil},
		{"one micro-unit below zero", -1, 0, nil, []Failure{bankrupt}},
		{"exactly minus the overdraft survives", -units(500), units(500), nil, nil},
		{"one micro-unit below minus the overdraft", -units(500) - 1, units(500), nil, []Failure{bankrupt}},
		{"at the objective's amount", units(100), 0, []CashObjective{{2, units(100)}}, nil},
		{"one micro-unit below the objective's amount", units(100) - 1, 0, []CashObjective{{2, units(100)}}, []Failure{{Objective: 2}}},
		{
			"bankruptcy first, then the objectives in file order",
			-1, 0,
			[]CashObjective{{1, units(50)}, {2, -units(10)}, {4, 0}},
			[]Failure{bankrupt, {Objective: 1}, {Objective: 4}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := CheckCash(c.balance, c.overdraft, c.objectives); !slices.Equal(got, c.want) {
				t.Errorf("CheckCash(%d, %d, %v) = %+v, want %+v", c.balance, c.overdraft, c.objectives, got, c.want)
			}
		})
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_billing_on_the_first]]
// @test-link [[rule_bankruptcy_below_overdraft]]
// @test-link [[rule_failures_on_one_tick_ordered]]
func TestBillRunsCashChecksOnce(t *testing.T) {
	bill := func(expense money.Amount) []Failure {
		l := New(Config{
			Start:          at(t, "2027-01-01T00:00:00Z"),
			StartingCash:   units(10),
			CashObjectives: []CashObjective{{1, 1}, {3, units(5)}},
		})
		// The revenue comes first, so the balance dips below zero only
		// after the expense; the checks see the batch's final balance.
		_, failures := l.Bill(l.NextBilling(0), []SegmentBill{{ID: "s", Customers: 1, PricePerMonth: units(5)}}, []ExpenseLine{{ID: "e", Amount: expense}}, nil)
		return failures
	}
	if got := bill(units(15)); !slices.Equal(got, []Failure{{Objective: 1}, {Objective: 3}}) {
		t.Errorf("a balance of exactly zero: failures %+v, want the two objectives only", got)
	}
	if got := bill(units(15) + 1); !slices.Equal(got, []Failure{{Bankrupt: true}, {Objective: 1}, {Objective: 3}}) {
		t.Errorf("one micro-unit below zero: failures %+v, want bankruptcy, then objectives 1 and 3", got)
	}
	if got := bill(units(5)); got != nil {
		t.Errorf("a balance of 10.00: failures %+v, want none", got)
	}
}

// @test-link [[module_ledger]]
// @test-link [[rule_billing_on_the_first]]
func TestBillPanicsOffAMonthStart(t *testing.T) {
	l := New(Config{Start: at(t, "2027-01-01T00:00:00Z")})
	for _, tick := range []int64{0, 1, 14 * day, 31*day + 1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Bill at tick %d did not panic", tick)
				}
			}()
			l.Bill(tick, nil, nil, nil)
		}()
	}
}

// run plays a seeded economy tick by tick: boxes resized at random
// seconds, customer counts drawn before each bill. It checks each hosting
// charge against the seconds counted on the side, in arbitrary precision.
func run(t *testing.T, seed uint64) []Entry {
	t.Helper()
	r := rng.New(seed, "ledger-test")
	start := at(t, "2027-01-01T00:00:00Z").Add(time.Duration(r.Between(0, 700)) * 24 * time.Hour).Add(time.Duration(r.Between(0, 1439)) * time.Minute)
	sizes := []string{"s", "m", "l"}
	prices := map[string]money.Amount{}
	for _, s := range sizes {
		prices[s] = money.Amount(r.Between(0, int64(money.MaxSizePricePerMonth)))
	}
	boxes := []string{"app", "db", "cache"}[:r.Between(1, 3)]
	segments := make([]SegmentBill, r.Between(1, 3))
	for i := range segments {
		segments[i] = SegmentBill{ID: string(rune('a' + i)), PricePerMonth: money.Amount(r.Between(0, int64(money.MaxSegmentPricePerMonth)))}
	}
	expenses := make([]ExpenseLine, r.Between(0, 2))
	for i := range expenses {
		expenses[i] = ExpenseLine{ID: string(rune('x' + i)), Amount: money.Amount(r.Between(-int64(money.MaxAbsAmount), int64(money.MaxAbsAmount)))}
	}
	l := New(Config{
		Start:        start,
		StartingCash: money.Amount(r.Between(-int64(money.MaxAbsAmount), int64(money.MaxAbsAmount))),
		Overdraft:    money.Amount(r.Between(0, int64(money.MaxAbsAmount))),
		Boxes:        boxes,
		SizePrices:   prices,
	})

	current := make([]string, len(boxes))
	resizeAt := make([]int64, len(boxes))
	side := make([]map[string]int64, len(boxes))
	for b := range boxes {
		current[b] = sizes[r.Between(0, 2)]
		resizeAt[b] = r.Between(1, 20*day)
		side[b] = map[string]int64{}
	}
	end := 95 * int64(day)
	next := l.NextBilling(0)
	for tick := int64(0); tick < end; tick++ {
		if tick == next {
			month := l.monthSeconds(tick - 1)
			for i := range segments {
				segments[i].Customers = r.Between(0, 100_000)
			}
			entries, _ := l.Bill(tick, segments, expenses, nil)
			for b := range boxes {
				var want money.Amount
				for _, s := range sizes {
					want += prorateBig(prices[s], side[b][s], month)
				}
				if got := entries[len(segments)+b]; got.Kind != KindHostingCharge || got.Amount != -want {
					t.Fatalf("seed %d, tick %d, box %s: %+v, want a charge of -%d", seed, tick, boxes[b], got, want)
				}
				clear(side[b])
			}
			next = l.NextBilling(tick)
		}
		for b := range boxes {
			if tick == resizeAt[b] {
				current[b] = sizes[r.Between(0, 2)]
				resizeAt[b] = tick + r.Between(1, 20*day)
			}
			l.Meters().Add(b, current[b])
			side[b][current[b]]++
		}
	}
	checkConserved(t, l.Journal())
	if l.Journal().Len() < 3*(len(segments)+len(boxes)+len(expenses)) {
		t.Fatalf("seed %d: %d entries, want at least three bills", seed, l.Journal().Len())
	}
	return l.Journal().Entries(0)
}

// @test-link [[req_economy]]
// @test-link [[entity_ledger_entry]]
// @test-link [[rule_money_exact_micro_units]]
func TestSeededRunsConserveMoney(t *testing.T) {
	for _, seed := range []uint64{1, 4242, 20270104, 1 << 40} {
		first := run(t, seed)
		if again := run(t, seed); !slices.Equal(first, again) {
			t.Errorf("seed %d: two runs booked different journals", seed)
		}
	}
}
