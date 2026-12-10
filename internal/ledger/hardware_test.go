package ledger

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
)

// A company starting on 2027-03-01 with a cloud box, app, and a box on a
// site, office-1, both at vm-1.
func ownedFixture(t *testing.T) *Ledger {
	return New(Config{
		Start: at(t, "2027-03-01T00:00:00Z"), StartingCash: units(1000),
		Boxes: []string{"app", "office-1"}, Owned: []bool{false, true},
		SizePrices: map[string]money.Amount{"vm-1": units(15)},
	})
}

// A box on a site is never metered and books no hosting_charge at all; the
// cloud box beside it is billed exactly as before.
//
// @test-link [[rule_site_box_not_billed_hosting]]
// @test-link [[rule_hosting_prorated_to_the_second]]
func TestSiteBoxNotBilledHosting(t *testing.T) {
	l := ownedFixture(t)
	next := l.NextBilling(0)
	meter(l, 0, "vm-1", next)
	meter(l, 1, "vm-1", next)
	if !l.Meters().Owned(1) || l.Meters().Owned(0) {
		t.Fatalf("owned = %v, %v; want false, true", l.Meters().Owned(0), l.Meters().Owned(1))
	}
	if u := l.Meters().Usage(1); len(u) != 0 {
		t.Errorf("the site box's meters = %v, want none", u)
	}
	if got := l.Unbilled(next); got != units(15) {
		t.Errorf("unbilled = %s, want 15.00, the cloud box's only", got.Display())
	}
	rows := l.Upcoming(Coming{At: next - day, BoxLabels: []string{"App", "Office server"}})
	want := []Upcoming{{Tick: next, Kind: KindHostingCharge, Subject: "app", Label: "App", Amount: -units(15), Estimate: true}}
	if !slices.Equal(rows, want) {
		t.Errorf("upcoming:\n got %+v\nwant %+v", rows, want)
	}

	entries, _ := l.Bill(next, nil, nil, nil)
	wantEntries := []Entry{{next, KindHostingCharge, "app", "vm-1 for 2678400 of 2678400 seconds", -units(15), units(985)}}
	if !slices.Equal(entries, wantEntries) {
		t.Errorf("bill:\n got %+v\nwant %+v", entries, wantEntries)
	}
}

// A restored game's owned box with usage is refused.
//
// @test-link [[rule_site_box_not_billed_hosting]]
func TestOwnedBoxRestoreRefused(t *testing.T) {
	l := ownedFixture(t)
	defer func() {
		if recover() == nil {
			t.Error("restoring usage on an owned box did not panic")
		}
	}()
	l.Meters().Restore(1, []SizeSeconds{{Size: "vm-1", Seconds: 1}})
}

// The service fees are booked on the 1st after the recurring expenses, in
// the order given, a zero fee included, before the one cash check; the
// daily batch books them in the same place.
//
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[rule_billing_on_the_first]]
// @test-link [[rule_ledger_append_only]]
func TestServiceFeesAfterExpenses(t *testing.T) {
	fees := []ServiceFee{
		{Subject: "line-1", Label: "Fibre 1 Gb/s", Amount: units(60)},
		{Subject: "line-2", Label: "Backup line", Amount: 0},
		{Subject: "office-1", Label: "Next business day support, Office server", Amount: units(25)},
	}
	expenses := []ExpenseLine{{ID: "rent", Label: "Rent", Amount: units(500)}}
	for _, daily := range []bool{false, true} {
		l := ownedFixture(t)
		next := l.NextBilling(0)
		var entries []Entry
		var failures []Failure
		if daily {
			entries, failures = l.Batch(next, Batch{First: true, Expenses: expenses, Fees: fees})
		} else {
			entries, failures = l.Bill(next, nil, expenses, fees)
		}
		want := []Entry{
			{next, KindHostingCharge, "app", "no usage", 0, units(1000)},
			{next, KindRecurringExpense, "rent", "Rent", -units(500), units(500)},
			{next, KindServiceFee, "line-1", "Fibre 1 Gb/s", -units(60), units(440)},
			{next, KindServiceFee, "line-2", "Backup line", 0, units(440)},
			{next, KindServiceFee, "office-1", "Next business day support, Office server", -units(25), units(415)},
		}
		if !slices.Equal(entries, want) {
			t.Errorf("daily %v:\n got %+v\nwant %+v", daily, entries, want)
		}
		if failures != nil {
			t.Errorf("daily %v: failures %+v", daily, failures)
		}
		checkConserved(t, l.Journal())
	}
}

// The service fees bring the balance below the overdraft: the one cash
// check after the batch finds it.
//
// @test-link [[rule_billing_on_the_first]]
func TestServiceFeesCashChecked(t *testing.T) {
	l := New(Config{Start: at(t, "2027-03-01T00:00:00Z"), StartingCash: units(10)})
	_, failures := l.Bill(l.NextBilling(0), nil, nil, []ServiceFee{{Subject: "line-1", Label: "Fibre", Amount: units(11)}})
	if len(failures) != 1 || !failures[0].Bankrupt {
		t.Errorf("failures %+v, want bankruptcy", failures)
	}
}

// The upcoming 30 days give each 1st's service fees after its recurring
// expenses, as amounts known, not estimates; a zero fee has no row.
//
// @test-link [[rule_cash_timing_in_view]]
// @test-link [[rule_hardware_ledger_entry_kinds]]
func TestUpcomingServiceFees(t *testing.T) {
	l := ownedFixture(t)
	next := l.NextBilling(0)
	c := Coming{
		At:       next - 10*day,
		Expenses: []ExpenseLine{{ID: "rent", Label: "Rent", Amount: units(500)}},
		Fees: []ComingFee{{ServiceFee: ServiceFee{Subject: "line-1", Label: "Fibre 1 Gb/s", Amount: units(60)}},
			{ServiceFee: ServiceFee{Subject: "line-2", Label: "Backup line"}}},
		BoxLabels: []string{"App", "Office server"},
	}
	rows := l.Upcoming(c)
	want := []Upcoming{
		{Tick: next, Kind: KindRecurringExpense, Subject: "rent", Label: "Rent", Amount: -units(500)},
		{Tick: next, Kind: KindServiceFee, Subject: "line-1", Label: "Fibre 1 Gb/s", Amount: -units(60)},
	}
	if !slices.Equal(rows, want) {
		t.Errorf("upcoming:\n got %+v\nwant %+v", rows, want)
	}
}

// Each booking function books its kind at its tick, outside any batch, a
// cost as a negative amount, and runs the cash checks at once.
//
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[req_economy]]
func TestHardwareBookings(t *testing.T) {
	l := New(Config{Start: at(t, "2027-03-01T00:00:00Z"), StartingCash: units(1000), Overdraft: units(100)})
	type booked struct {
		e Entry
		f []Failure
	}
	var got []booked
	add := func(e Entry, f []Failure) { got = append(got, booked{e, f}) }
	add(l.Purchase(60, "hdd-4tb", "HDD 4 TB", units(120), 3))
	add(l.Travel(120, "office", "Office", units(40)))
	add(l.Intervention(180, KindRemoteHandsFee, "office", "Office", units(90)))
	add(l.Intervention(240, KindContractorFee, "office", "Office", units(800)))
	want := []Entry{
		{60, KindHardwarePurchase, "hdd-4tb", "3 × HDD 4 TB at 120.00", -units(360), units(640)},
		{120, KindTravel, "office", "Trip to Office", -units(40), units(600)},
		{180, KindRemoteHandsFee, "office", "Remote hands at Office", -units(90), units(510)},
		{240, KindContractorFee, "office", "Contractor at Office", -units(800), -units(290)},
	}
	for i, b := range got {
		if b.e != want[i] {
			t.Errorf("booking %d = %+v, want %+v", i, b.e, want[i])
		}
	}
	for i := range 3 {
		if got[i].f != nil {
			t.Errorf("booking %d: failures %+v, want none", i, got[i].f)
		}
	}
	if f := got[3].f; len(f) != 1 || !f[0].Bankrupt {
		t.Errorf("the contractor's fee: failures %+v, want bankruptcy", f)
	}
	checkConserved(t, l.Journal())

	l.Bill(l.NextBilling(0), nil, nil, []ServiceFee{{Subject: "line-1", Amount: units(60)}})
	totals := l.Journal().HardwareTotals()
	wantTotals := HardwareTotals{Purchases: units(360), Travel: units(40), Interventions: units(890), ServiceFees: units(60)}
	if totals != wantTotals {
		t.Errorf("totals = %+v, want %+v", totals, wantTotals)
	}
}

// An intervention of another kind is a programming error.
func TestInterventionKindChecked(t *testing.T) {
	l := New(Config{Start: at(t, "2027-03-01T00:00:00Z")})
	defer func() {
		if recover() == nil {
			t.Error("an intervention booked as travel did not panic")
		}
	}()
	l.Intervention(1, KindTravel, "office", "Office", units(1))
}

// A line subscribed in play has its upcoming row from the first 1st after
// its installation tick, none before: installed just before a 1st, it pays
// that 1st; installed at the 1st's tick, the next.
//
// @test-link [[rule_install_part_action]]
// @test-link [[specification_contract_invoices_state]]
func TestUpcomingServiceFeeFromItsInstallation(t *testing.T) {
	l := ownedFixture(t)
	next := l.NextBilling(0)
	c := Coming{
		At: next - 10*day,
		Fees: []ComingFee{
			{ServiceFee: ServiceFee{Subject: "part-1", Label: "Pro internet line, The office", Amount: units(70)}, From: next - 1},
			{ServiceFee: ServiceFee{Subject: "part-2", Label: "Pro internet line, The office", Amount: units(55)}, From: next},
		},
		BoxLabels: []string{"App", "Office server"},
	}
	want := []Upcoming{{Tick: next, Kind: KindServiceFee, Subject: "part-1", Label: "Pro internet line, The office", Amount: -units(70)}}
	if rows := l.Upcoming(c); !slices.Equal(rows, want) {
		t.Errorf("upcoming:\n got %+v\nwant %+v", rows, want)
	}
}
