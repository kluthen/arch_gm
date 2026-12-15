package ledger

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
)

// Cloud object storage's month is booked on the 1st with the hosting, after
// it and before the expenses: its mean stored GB over the month's days
// times its price per GB-month, rounded down; an empty month books 0.
//
// @test-link [[rule_cloud_storage_billing]]
func TestStorageBilledOnTheFirst(t *testing.T) {
	l := ownedFixture(t)
	next := l.NextBilling(0)
	days := l.monthSeconds(next-1) / secondsPerDay
	price := money.Amount(23_000) // 0.023
	expenses := []ExpenseLine{{ID: "tools", Amount: units(40)}}
	entries, _ := l.Bill(next, nil, expenses, nil,
		StorageBill{Subject: "assets-1", GBDays: float64(days) * 100, PriceGBMonth: price},
		StorageBill{Subject: "backups-1", GBDays: 1400, PriceGBMonth: price},
		StorageBill{Subject: "empty-1", PriceGBMonth: price})
	var kinds []EntryKind
	for _, e := range entries {
		kinds = append(kinds, e.Kind)
	}
	want := []EntryKind{KindHostingCharge, KindStorage, KindStorage, KindStorage, KindRecurringExpense}
	if len(kinds) != len(want) {
		t.Fatalf("kinds %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("kinds %v, want %v", kinds, want)
		}
	}
	// 100 GB all month: 2.30; 1400 GB-days over the month's days: their
	// mean times 0.023, rounded down to the micro-unit.
	mean := 1400 / float64(days)
	for i, c := range []struct {
		subject string
		amount  money.Amount
		text    string
	}{
		{"assets-1", -units(2) - money.Amount(300_000), "100 GB-month at 0.023"},
		{"backups-1", -money.Amount(int64(mean * 23_000)), decimalText(mean, 3) + " GB-month at 0.023"},
		{"empty-1", 0, "0 GB-month at 0.023"},
	} {
		e := entries[1+i]
		if e.Subject != c.subject || e.Amount != c.amount || e.Description != c.text {
			t.Errorf("storage entry %d: %+v; want %s, %s, %q", i, e, c.subject, c.amount.Display(), c.text)
		}
	}
}

// A daily batch on a 1st books the storage lines with the month's billing.
//
// @test-link [[rule_cloud_storage_billing]]
func TestStorageInTheDailyBatch(t *testing.T) {
	l := ownedFixture(t)
	next := l.NextBilling(0)
	entries, _ := l.Batch(next, Batch{First: true, Storage: []StorageBill{{Subject: "assets-1", GBDays: 31, PriceGBMonth: units(1)}}})
	found := false
	for _, e := range entries {
		if e.Kind == KindStorage {
			found = e.Subject == "assets-1" && e.Amount < 0
		}
	}
	if !found {
		t.Errorf("the batch on a 1st booked no storage line: %+v", entries)
	}
}
