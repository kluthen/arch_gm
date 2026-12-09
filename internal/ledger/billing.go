package ledger

// @spec-link [[module_ledger]]
// @spec-link [[rule_billing_on_the_first]]
// @spec-link [[rule_hosting_prorated_to_the_second]]
// @spec-link [[rule_customers_pay_in_advance]]
// @spec-link [[rule_unbilled_hosting_reported]]

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// SegmentBill is what a segment pays on a 1st: its customers present at
// the billing tick times its monthly price, for the month starting.
type SegmentBill struct {
	ID            string
	Customers     int64
	PricePerMonth money.Amount
}

// ExpenseLine is one of the scenario's recurring expenses, paid on each 1st
// for the month starting.
type ExpenseLine struct {
	ID     string
	Label  string
	Amount money.Amount
}

// instant is the start of tick t, start + t seconds, in UTC.
func (l *Ledger) instant(t int64) time.Time {
	return time.Unix(l.start+t, 0).UTC()
}

// NextBilling returns the first tick after tick after whose instant is
// 00:00 UTC on a 1st: the next tick the simulation queues a billing batch
// at. NextBilling(0) is the game's first billing, the first 1st strictly
// after the start, so a game starting at 00:00 on a 1st has none at tick 0.
func (l *Ledger) NextBilling(after int64) int64 {
	y, m, _ := l.instant(after).Date()
	return time.Date(y, m+1, 1, 0, 0, 0, 0, time.UTC).Unix() - l.start
}

// monthSeconds is the length, in seconds, of the calendar month holding
// tick t's instant.
func (l *Ledger) monthSeconds(t int64) int64 {
	y, m, _ := l.instant(t).Date()
	first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 1, 0).Unix() - first.Unix()
}

// hosting is box's charge for the meters so far, over a month of
// monthSeconds: per size used, its price times the seconds used divided by
// the month's seconds, each share rounded down to the micro-unit, summed.
func (l *Ledger) hosting(box int, monthSeconds int64) money.Amount {
	var sum money.Amount
	for _, u := range l.meters.boxes[box].sizes {
		price, ok := l.sizePrices[u.Size]
		if !ok {
			panic(fmt.Sprintf("ledger: box %s used size %q, which has no price", l.meters.boxes[box].id, u.Size))
		}
		sum += money.Prorate(price, u.Seconds, monthSeconds)
	}
	return sum
}

// Bill books the batch of the month starting at tick, a tick NextBilling
// gave, then runs the cash checks once on the resulting balance. In order:
// one subscription_revenue entry per segment, one hosting_charge entry per
// box for the month just ended, one recurring_expense entry per expense
// line, each kind in the order given (the scenario's); zero amounts are
// booked. The meters then restart for the new month. It returns the
// batch's entries and the checks' failures, in order; none means the
// balance passed. It panics on a tick that does not start a month after
// the start.
func (l *Ledger) Bill(tick int64, segments []SegmentBill, expenses []ExpenseLine) ([]Entry, []Failure) {
	at := l.instant(tick)
	if tick <= 0 || at.Day() != 1 || at.Hour() != 0 || at.Minute() != 0 || at.Second() != 0 {
		panic(fmt.Sprintf("ledger: tick %d (%s) does not start a month after the start", tick, at.Format(time.RFC3339)))
	}
	from := l.journal.Len()

	for _, s := range segments {
		l.journal.Append(tick, KindSubscriptionRevenue, s.ID, subscriptionDescription(s), subscription(s))
	}

	ended := l.monthSeconds(tick - 1)
	for i, b := range l.meters.boxes {
		l.journal.Append(tick, KindHostingCharge, b.id, hostingDescription(b.sizes, ended), -l.hosting(i, ended))
	}

	for _, e := range expenses {
		label := e.Label
		if label == "" {
			label = e.ID
		}
		l.journal.Append(tick, KindRecurringExpense, e.ID, label, -e.Amount)
	}

	l.meters.reset()
	return l.journal.Entries(from), CheckCash(l.journal.Balance(), l.overdraft, l.objectives)
}

// subscription is a segment's customers times its monthly price. It panics
// past the int64 range, far beyond the ranges of MS §9.1.
func subscription(s SegmentBill) money.Amount {
	if s.Customers < 0 || s.PricePerMonth < 0 {
		panic(fmt.Sprintf("ledger: segment %s bills %d customers at %d", s.ID, s.Customers, s.PricePerMonth))
	}
	if s.Customers != 0 && int64(s.PricePerMonth) > math.MaxInt64/s.Customers {
		panic(fmt.Sprintf("ledger: segment %s's revenue, %d × %d, overflows", s.ID, s.Customers, s.PricePerMonth))
	}
	return money.Amount(s.Customers) * s.PricePerMonth
}

func subscriptionDescription(s SegmentBill) string {
	noun := "customers"
	if s.Customers == 1 {
		noun = "customer"
	}
	return fmt.Sprintf("%d %s × %s", s.Customers, noun, s.PricePerMonth.Display())
}

func hostingDescription(sizes []SizeSeconds, monthSeconds int64) string {
	if len(sizes) == 0 {
		return "no usage"
	}
	parts := make([]string, len(sizes))
	for i, u := range sizes {
		parts[i] = fmt.Sprintf("%s for %d of %d seconds", u.Size, u.Seconds, monthSeconds)
	}
	return strings.Join(parts, "; ")
}

// Unbilled is the hosting accrued so far this month, at the billing formula
// over the current month's length, for a game at tick at (ticks 0 … at−1
// processed): the meters hold the month of tick at−1. It is never booked;
// at the end of the game it is the result's unbilled.
func (l *Ledger) Unbilled(at int64) money.Amount {
	if at <= 0 {
		return 0
	}
	month := l.monthSeconds(at - 1)
	var sum money.Amount
	for i := range l.meters.boxes {
		sum += l.hosting(i, month)
	}
	return sum
}
