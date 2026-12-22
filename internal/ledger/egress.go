package ledger

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/money"
)

// KindEgress is the charge for data leaving the cloud for a site
// (MS v0.5 §20): −, booked as it moves.
const KindEgress EntryKind = "egress"

// The egress price: a GB leaving the cloud for a site, after the calendar
// month's free GB. One price for the ledger and the policy's estimate.
// @spec-link [[rule_egress_charged]]
const (
	EgressPerGB  money.Amount = 90_000
	EgressFreeGB float64      = 100
)

// EgressCharge is what gb leaving the cloud costs when the month has used
// used GB of its free ones: the charge, rounded down to the micro-unit, the
// GB charged, and the free GB used after. It panics on a figure negative
// or not finite, which the simulation's checks keep away.
// @spec-link [[rule_egress_charged]]
func EgressCharge(gb, used float64) (charge money.Amount, charged, after float64) {
	if !(gb >= 0) || !(used >= 0) || math.IsInf(gb, 0) || math.IsInf(used, 0) {
		panic(fmt.Sprintf("ledger: egress of %v GB, %v free used", gb, used))
	}
	free := max(EgressFreeGB-used, 0)
	taken := min(gb, free)
	charged = gb - taken
	return money.Amount(math.Floor(charged * float64(EgressPerGB))), charged, used + taken
}

// Egress books gb leaving the cloud from the subject, given the month's
// free GB used so far: one egress entry, a zero amount within the free GB,
// its cash checks, and the free GB used after.
// @spec-link [[rule_egress_charged]]
func (l *Ledger) Egress(tick int64, subject string, gb, used float64) (Entry, float64, []Failure) {
	charge, charged, after := EgressCharge(gb, used)
	e, failures := l.Book(tick, KindEgress, subject,
		fmt.Sprintf("%s GB out of the cloud, %s GB charged at %s", decimalText(gb, 3), decimalText(charged, 3),
			decimalText(float64(EgressPerGB)/1e6, 6)), -charge)
	return e, after, failures
}

// KindCourier is a courier's trip carrying a removable disk (MS v0.5
// §14.3, §20): negative, booked when the trip starts.
const KindCourier EntryKind = "courier"

// Courier books a courier's trip started at tick carrying the disk to the
// site, labelled label, at the site's travel cost, then runs the cash
// checks. Its subject is the site.
//
// @spec-link [[rule_removable_media_and_courier]]
func (l *Ledger) Courier(tick int64, site, label, disk string, cost money.Amount) (Entry, []Failure) {
	return l.Book(tick, KindCourier, site, fmt.Sprintf("Courier carrying %s to %s", disk, label), -nonNegative(cost))
}
