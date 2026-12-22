package customers

import "testing"

// @test-link [[entity_customer_minute_inputs]]

// A settled loss takes the stock to S · (1 − b/2), in a minute with traffic
// after the move and in a minute without any; several losses apply in order.
// @test-link [[rule_loss_shock_on_customers]]
func TestLossShocksTheStock(t *testing.T) {
	m := NewAsymmetricStock(DefaultAsymmetricStockParams())
	st := &State{Satisfaction: 0.8}
	m.Minute(st, MinuteInputs{Losses: []float64{0.5}})
	if want := 0.8 * 0.75; !near(st.Satisfaction, want, 1e-15) {
		t.Errorf("no traffic, b 0.5: S = %v; want %v", st.Satisfaction, want)
	}
	st = &State{Satisfaction: 0.8}
	m.Minute(st, MinuteInputs{Losses: []float64{1, 0.5}})
	if want := 0.8 * 0.5 * 0.75; !near(st.Satisfaction, want, 1e-15) {
		t.Errorf("two losses: S = %v; want %v", st.Satisfaction, want)
	}
	// With traffic the shock comes after the move.
	in := MinuteInputs{E: 100, XE: 100, Asum: 60}
	a := &State{Satisfaction: 0.5}
	m.Minute(a, in)
	moved := a.Satisfaction
	b := &State{Satisfaction: 0.5}
	in.Losses = []float64{0.4}
	m.Minute(b, in)
	if want := moved * 0.8; !near(b.Satisfaction, want, 1e-15) {
		t.Errorf("with traffic: S = %v; want the moved %v · 0.8", b.Satisfaction, moved)
	}
}

// b = 0 changes nothing in either model, with traffic or without.
// @test-link [[rule_zero_loss_changes_nothing]]
func TestZeroLossChangesNothing(t *testing.T) {
	for _, in := range []MinuteInputs{{}, {E: 10, XE: 4, Asum: 30}} {
		with := in
		with.Losses = []float64{0, 0}
		for _, name := range []string{"asymmetric_stock", "peak_end"} {
			var m Satisfaction = NewAsymmetricStock(DefaultAsymmetricStockParams())
			if name == "peak_end" {
				m = NewPeakEnd(DefaultPeakEndParams())
			}
			a := &State{Satisfaction: 0.7, Worst: 0.2, Grievances: 1}
			b := *a
			m.Minute(a, in)
			m.Minute(&b, with)
			if *a != b {
				t.Errorf("%s with b 0: %+v; want %+v", name, b, *a)
			}
		}
	}
}

// peak_end's shock also raises the worst episode to max(P, b), unscaled, and
// adds one grievance per loss.
// @test-link [[rule_loss_shock_on_customers]]
func TestLossShocksPeakEnd(t *testing.T) {
	m := NewPeakEnd(DefaultPeakEndParams())
	st := &State{Satisfaction: 1}
	m.Minute(st, MinuteInputs{Losses: []float64{0.6, 0.2}})
	if st.Worst != 0.6 || st.Grievances != 2 || !near(st.Satisfaction, 0.7*0.9, 1e-15) {
		t.Errorf("state %+v; want worst 0.6, 2 grievances, S 0.63", *st)
	}
}

// The loss's tickets are in proportion to b, arriving one ticket delay later.
// @test-link [[rule_loss_shock_on_customers]]
func TestLossTickets(t *testing.T) {
	p := DefaultSignalsParams()
	s := NewSignals(p)
	s.Minute(0, 1000, 0, 0)
	s.Shock(0, 1000, 0.2)
	var got int64
	for m := int64(1); m <= int64(p.TicketDelay.Minutes())+1; m++ {
		a := s.Minute(m, 1000, 0, 0)
		if a.Tickets > 0 && m < int64(p.TicketDelay.Minutes()) {
			t.Fatalf("tickets arrived at minute %d, before the delay", m)
		}
		got += a.Tickets
	}
	if want := int64(1000 * 0.2 * p.TicketsPerHour); got < want-1 || got > want {
		t.Errorf("%d tickets; want about %d", got, want)
	}
}
