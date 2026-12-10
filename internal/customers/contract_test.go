package customers

import (
	"math"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// A renewal falls term_months calendar months after the term's start, the
// day clamped to the month's last, at the start's time of day.
//
// @test-link [[rule_renewal_by_draw]]
// @test-link [[specification_contract_account_state]]
func TestRenewalInstant(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct {
		started string
		months  int64
		want    string
	}{
		{"2026-06-01T00:00:00Z", 12, "2027-06-01T00:00:00Z"},
		{"2027-03-31T09:30:00Z", 1, "2027-04-30T09:30:00Z"}, // the 31st of a 30-day month
		{"2027-01-31T00:00:00Z", 1, "2027-02-28T00:00:00Z"},
		{"2027-01-31T00:00:00Z", 13, "2028-02-29T00:00:00Z"}, // a leap year
		{"2026-11-15T12:00:00Z", 3, "2027-02-15T12:00:00Z"},
		{"2025-12-31T00:00:00Z", 36, "2028-12-31T00:00:00Z"},
	} {
		if got := RenewalInstant(at(c.started), c.months); !got.Equal(at(c.want)) {
			t.Errorf("%s + %d months: %s, want %s", c.started, c.months, got.Format(time.RFC3339), c.want)
		}
	}
}

// logistic_renewal's p, at its defaults: about 0.86 at R̄ 0.85, 0.45 at
// 0.70, 0.05 at 0.50; the outlook at risk below one half; a lost account
// unhappy below the threshold.
//
// @test-link [[rule_renewal_by_draw]]
// @test-link [[rule_renewal_outlook]]
// @test-link [[rule_renewal_outcome]]
func TestLogisticRenewal(t *testing.T) {
	m := NewLogisticRenewal(DefaultLogisticRenewalParams())
	for _, c := range []struct{ rBar, p float64 }{{0.85, 0.86}, {0.70, 0.475}, {0.50, 0.047}} {
		if got := m.P(c.rBar); math.Abs(got-c.p) > 0.005 {
			t.Errorf("p at R̄ %v: %v, want about %v", c.rBar, got, c.p)
		}
	}
	if Outlook(m.P(0.70)) != OutlookAtRisk || Outlook(m.P(0.72)) != OutlookOnTrack {
		t.Errorf("outlooks at 0.70 and 0.72: %s, %s", Outlook(m.P(0.70)), Outlook(m.P(0.72)))
	}
	if LostCause(m, 0.6999) != CauseUnhappy || LostCause(m, 0.70) != CauseOther {
		t.Error("the lost cause at the threshold")
	}
	if RBar(0.6, 0.9) != 0.75 {
		t.Error("R̄ is the mean of R_term and R")
	}
}

// R_term counts the minutes with traffic; the MRR is a twelfth of the
// yearly values' sum, rounded down.
//
// @test-link [[specification_contract_account_state]]
// @test-link [[req_contract_segments]]
func TestTermAndMRR(t *testing.T) {
	var term Term
	term.Add(MinuteInputs{E: 0}, 0.9)
	term.Add(MinuteInputs{E: 1, XE: 1}, 0.8)
	term.Add(MinuteInputs{E: 1, XE: 1}, 0.6)
	if term.Count != 2 || term.Mean(0.1) != 0.7 {
		t.Errorf("%+v, mean %v", term, term.Mean(0.1))
	}
	if got := ContractMRR([]money.Amount{100, 13}); got != 9 {
		t.Errorf("MRR of 0.000113 a year: %d micro-units", got)
	}
}
