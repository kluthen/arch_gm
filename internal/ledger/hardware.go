package ledger

// @spec-link [[rule_site_box_not_billed_hosting]]
// @spec-link [[req_economy]]

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/money"
)

// The ledger entry kinds of owned hardware (MS v0.4 §13), named as the
// registry names them.
const (
	KindHardwarePurchase EntryKind = "hardware_purchase" // −, an order placed: price × count, in full
	KindTravel           EntryKind = "travel"            // −, a trip started
	KindRemoteHandsFee   EntryKind = "remote_hands_fee"  // −, a remote hands intervention
	KindContractorFee    EntryKind = "contractor_fee"    // −, a contractor's intervention
	KindServiceFee       EntryKind = "service_fee"       // −, a line or a support contract, on each 1st
)

// ServiceFee is what a line in use or a support contract pays on a 1st,
// for the month starting: Subject is the line's part id, or the id of the
// box a contract covers.
type ServiceFee struct {
	Subject string
	Label   string // the server's words: the model's label, and the box's for a contract
	Amount  money.Amount
}

// Purchase books an order placed at tick (hardware_purchase): count parts
// of model, labelled label, at price each, paid in full at once, then runs
// the cash checks on the resulting balance. Its subject is the model. It
// panics on a count below 1 or a negative price, or past the int64 range.
// @spec-link [[module_ledger]]
func (l *Ledger) Purchase(tick int64, model, label string, price money.Amount, count int64) (Entry, []Failure) {
	if count < 1 || price < 0 || (price != 0 && count > math.MaxInt64/int64(price)) {
		panic(fmt.Sprintf("ledger: purchase of %d × %s at %d", count, model, price))
	}
	total := money.Amount(count) * price
	return l.Book(tick, KindHardwarePurchase, model, fmt.Sprintf("%d × %s at %s", count, label, price.Display()), -total)
}

// Travel books a trip started at tick to site, labelled label, at cost
// (travel), then runs the cash checks. Its subject is the site.
func (l *Ledger) Travel(tick int64, site, label string, cost money.Amount) (Entry, []Failure) {
	return l.Book(tick, KindTravel, site, "Trip to "+label, -nonNegative(cost))
}

// Intervention books an intervention at tick on site, labelled label, at
// cost: kind is KindRemoteHandsFee or KindContractorFee. It then runs the
// cash checks. Its subject is the site. It panics on another kind.
// @spec-link [[module_ledger]]
func (l *Ledger) Intervention(tick int64, kind EntryKind, site, label string, cost money.Amount) (Entry, []Failure) {
	var who string
	switch kind {
	case KindRemoteHandsFee:
		who = "Remote hands at "
	case KindContractorFee:
		who = "Contractor at "
	default:
		panic(fmt.Sprintf("ledger: %q is not an intervention's kind", kind))
	}
	return l.Book(tick, kind, site, who+label, -nonNegative(cost))
}

// serviceFees books one service_fee entry per fee, in the order given (the
// lines in use in the part list's order, then the support contracts in the
// boxes'); zero amounts are booked.
// @spec-link [[rule_hardware_ledger_entry_kinds]]
func (l *Ledger) serviceFees(tick int64, fees []ServiceFee) {
	for _, f := range fees {
		l.journal.Append(tick, KindServiceFee, f.Subject, f.Label, -nonNegative(f.Amount))
	}
}

func nonNegative(a money.Amount) money.Amount {
	if a < 0 {
		panic(fmt.Sprintf("ledger: a cost of %d", a))
	}
	return a
}

// HardwareTotals are what owned hardware cost over the game, each a
// positive amount: the parts bought, the trips, the interventions (remote
// hands and contractors together) and the service fees.
type HardwareTotals struct {
	Purchases, Travel, Interventions, ServiceFees money.Amount
}

// HardwareTotals sums the journal's hardware entries, as costs.
func (j *Journal) HardwareTotals() HardwareTotals {
	var h HardwareTotals
	for _, e := range j.entries {
		switch e.Kind {
		case KindHardwarePurchase:
			h.Purchases -= e.Amount
		case KindTravel:
			h.Travel -= e.Amount
		case KindRemoteHandsFee, KindContractorFee:
			h.Interventions -= e.Amount
		case KindServiceFee:
			h.ServiceFees -= e.Amount
		}
	}
	return h
}
