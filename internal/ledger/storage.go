package ledger

// @spec-link [[specification_state_data_section]]

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/money"
)

// KindStorage is cloud object storage's charge (MS v0.5 §20): −, one per
// cloud object storage box on each 1st, with the hosting.
const KindStorage EntryKind = "storage"

// StorageBill is a cloud object storage box's month: the GB it stored,
// summed over the month's days (one per daily batch), and its price per
// GB-month.
type StorageBill struct {
	Subject      string // the box's id
	GBDays       float64
	PriceGBMonth money.Amount
}

// storage books one storage entry per bill, in the order given: the
// month's mean stored size, its GB-days over the days of the month just
// ended, times the price, rounded down to the micro-unit.
// @spec-link [[rule_cloud_storage_billing]]
func (l *Ledger) storage(tick int64, bills []StorageBill) {
	days := float64(l.monthSeconds(tick-1) / secondsPerDay)
	for _, b := range bills {
		mean := b.GBDays / days
		l.journal.Append(tick, KindStorage, b.Subject,
			fmt.Sprintf("%s GB-month at %s", decimalText(mean, 3), decimalText(float64(b.PriceGBMonth)/1e6, 6)),
			-storageCharge(mean, b.PriceGBMonth))
	}
}

// storageCharge is mean GB at the price per GB-month, rounded down to the
// micro-unit. It panics on a figure negative or not finite, or past the
// int64 range, which the scenario's ranges keep far away.
// @spec-link [[rule_cloud_storage_billing]]
func storageCharge(meanGB float64, price money.Amount) money.Amount {
	c := math.Floor(meanGB * float64(price))
	if math.IsNaN(c) || c < 0 || c >= math.MaxInt64 {
		panic(fmt.Sprintf("ledger: storage of %v GB at %d", meanGB, price))
	}
	return money.Amount(c)
}

// decimalText is x with up to places decimals, trailing zeros cut.
func decimalText(x float64, places int) string {
	s := fmt.Sprintf("%.*f", places, x)
	for s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}

// secondsPerDay is the length of a UTC day.
const secondsPerDay = calendar.SecondsPerDay
