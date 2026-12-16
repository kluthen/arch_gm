package books

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
)

// @test-link [[specification_sim_books_api]]
func TestTickCashKeepsEachFailureOnceInTheLedgersOrder(t *testing.T) {
	var c TickCash
	c.Add([]ledger.Failure{{Objective: 3}})
	c.Add([]ledger.Failure{{Bankrupt: true}, {Objective: 1}, {Objective: 3}})
	want := []ledger.Failure{{Bankrupt: true}, {Objective: 1}, {Objective: 3}}
	if !c.Checked || !slices.Equal(c.Failures, want) {
		t.Errorf("two runs gave %+v, want %+v once each", c, want)
	}
}

func TestForceNextBillingSetsTheTick(t *testing.T) {
	var b Books
	b.ForceNextBilling(42)
	if b.NextBilling() != 42 {
		t.Errorf("next billing %d, want 42", b.NextBilling())
	}
}
