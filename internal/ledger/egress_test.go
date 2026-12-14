package ledger

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
)

// Egress leaves the month's first 100 GB free and charges the rest at
// $0.09 a GB, rounded down to the micro-unit: the 101st GB is the first
// charged.
//
// @test-link [[rule_egress_charged]]
func TestEgressCountsTheFreeHundredGB(t *testing.T) {
	for _, c := range []struct {
		name           string
		gb, used       float64
		charge         money.Amount
		charged, after float64
	}{
		{"within the free GB", 60, 30, 0, 0, 90},
		{"the 101st GB", 1, 100, 90_000, 1, 100},
		{"across the free GB's end", 30, 90, 1_800_000, 20, 100},
		{"a fraction", 0.5, 100, 45_000, 0.5, 100},
		{"nothing moved", 0, 40, 0, 0, 40},
	} {
		t.Run(c.name, func(t *testing.T) {
			charge, charged, after := EgressCharge(c.gb, c.used)
			if charge != c.charge || charged != c.charged || after != c.after {
				t.Errorf("EgressCharge(%v, %v) = %d, %v, %v; want %d, %v, %v", c.gb, c.used, charge, charged, after,
					c.charge, c.charged, c.after)
			}
		})
	}
}

// An egress entry is negative, of kind egress, its text the GB charged.
//
// @test-link [[rule_egress_charged]]
func TestEgressBooked(t *testing.T) {
	l := ownedFixture(t)
	e, used, _ := l.Egress(10, "backups-1", 130, 0)
	if e.Kind != KindEgress || e.Amount != -2_700_000 || e.Subject != "backups-1" || used != 100 ||
		e.Description != "130 GB out of the cloud, 30 GB charged at 0.09" {
		t.Errorf("entry %+v, free used %v", e, used)
	}
}
