package customers

// @spec-link [[req_contract_segments]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/money"
)

// KindContract is the segment kind of business customers under contract
// (MS v0.3 §7.3), named as the registry names it.
const KindContract = "contract"

// ModelLogisticRenewal is the renewal model's name (MS v0.3 §7.3).
const ModelLogisticRenewal = "logistic_renewal"

// Renewal is a contract segment's renewal model: the probability that an
// account renews, from how its term went and how it ends.
type Renewal interface {
	// P is the probability of renewing at R̄.
	P(rBar float64) float64
	// Threshold is the R̄ under which a lost account left unhappy with the
	// service.
	Threshold() float64
	// NoticeAhead is how long before a renewal the account manager's read
	// comes.
	NoticeAhead() time.Duration
}

// LogisticRenewalParams are logistic_renewal's parameters (MS v0.3 §7.3).
type LogisticRenewalParams struct {
	RenewBase   float64
	Steepness   float64
	Threshold   float64
	NoticeAhead time.Duration
}

// DefaultLogisticRenewalParams are logistic_renewal's defaults.
func DefaultLogisticRenewalParams() LogisticRenewalParams {
	return LogisticRenewalParams{RenewBase: 0.95, Steepness: 15, Threshold: 0.70, NoticeAhead: 30 * 24 * time.Hour}
}

// LogisticRenewal is the renewal model logistic_renewal:
// p = renew_base / (1 + exp(−steepness · (R̄ − threshold))).
type LogisticRenewal struct{ p LogisticRenewalParams }

// NewLogisticRenewal builds the model from checked parameters.
func NewLogisticRenewal(p LogisticRenewalParams) *LogisticRenewal { return &LogisticRenewal{p: p} }

// P is the probability of renewing at R̄.
// @spec-link [[rule_renewal_by_draw]]
func (m *LogisticRenewal) P(rBar float64) float64 {
	return m.p.RenewBase / (1 + detmath.Exp(-m.p.Steepness*(rBar-m.p.Threshold)))
}

// Threshold is the model's threshold.
func (m *LogisticRenewal) Threshold() float64 { return m.p.Threshold }

// NoticeAhead is the model's notice_ahead.
func (m *LogisticRenewal) NoticeAhead() time.Duration { return m.p.NoticeAhead }

// RenewalInstant is a term's renewal: its start plus months calendar
// months, the day of the month clamped to that month's last day, at the
// start's time of day, in UTC.
func RenewalInstant(started time.Time, months int64) time.Time {
	t := started.UTC()
	y, m, d := t.Date()
	first := time.Date(y, m+time.Month(months), 1, t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d, last)-1)
}

// RBar is what a renewal reads, R̄ = ½ · R_term + ½ · R: how the whole term
// went, and how it ends.
// @spec-link [[rule_renewal_by_draw]]
func RBar(rTerm, r float64) float64 { return 0.5*rTerm + 0.5*r }

// Term is an account's R_term accumulator over its current term: the sum
// of R at the end of each minute with traffic, and the count of those
// minutes.
type Term struct {
	Sum   float64
	Count int64
}

// Add takes in one minute's R when the segment had traffic in it.
// @spec-link [[specification_contract_account_state]]
func (t *Term) Add(in MinuteInputs, r float64) {
	if in.HasTraffic() {
		t.Sum += r
		t.Count++
	}
}

// Mean is R_term: the mean over the term's minutes with traffic, or r
// itself when the term has had none.
func (t Term) Mean(r float64) float64 {
	if t.Count == 0 {
		return r
	}
	return t.Sum / float64(t.Count)
}

// ContractMRR is a contract segment's MRR: the sum of its active accounts'
// yearly values over 12, rounded down to the micro-unit.
func ContractMRR(values []money.Amount) money.Amount {
	var sum money.Amount
	for _, v := range values {
		sum += v
	}
	return sum / 12
}

// The renewal_upcoming notice's outlooks (MS v0.3 §7.3).
const (
	OutlookOnTrack = "on_track"
	OutlookAtRisk  = "at_risk"
)

// Outlook is the account manager's read at p: at_risk below one half.
// @spec-link [[rule_renewal_outlook]]
func Outlook(p float64) string {
	if p < 0.5 {
		return OutlookAtRisk
	}
	return OutlookOnTrack
}

// The causes of a lost account (MS v0.3 §7.3), named as account_lost's
// field writes them.
const (
	CauseUnhappy = "unhappy"
	CauseOther   = "other"
)

// LostCause is why an account that did not renew at R̄ left: unhappy with
// the service below the model's threshold, for other reasons otherwise.
// @spec-link [[rule_renewal_outcome]]
func LostCause(m Renewal, rBar float64) string {
	if rBar < m.Threshold() {
		return CauseUnhappy
	}
	return CauseOther
}

// NoChurn is the churn of a segment whose customers leave only at renewal:
// none.
type NoChurn struct{}

// Minute loses nobody.
func (NoChurn) Minute(*State, MinuteInputs) Lost { return Lost{} }

// NoAcquisition is the acquisition of a segment whose customers join only
// through offers: none.
type NoAcquisition struct{}

// Minute wins nobody.
func (NoAcquisition) Minute(*State, MinuteInputs) int64 { return 0 }
