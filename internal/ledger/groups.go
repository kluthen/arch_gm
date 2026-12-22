package ledger

import (
	"fmt"
	"time"
)

// The billing-day groups' sizes: a day of the month, or a day of a leap
// year.
const (
	monthDays = 31
	yearDays  = 366
)

// Groups are an anniversary segment's customers held by billing day (MS v0.3
// §9.2): a count per day in a fixed array, 31 entries for a month's period
// (day of the month 1 to 31), 366 for a year's (the day of a leap year),
// always walked in index order, so that billing costs the same whatever
// the customers. Pending are the sign-ups since the last batch, who pay
// their first period at the next one, whose day becomes their billing day.
type Groups struct {
	Yearly  bool
	Pending int64
	Days    []int64
}

// NewGroups holds the customers present at start (MS v0.3 §9.2, spec
// D234): customer k of n, from 0, with a month bills on day
// d = 1 + floor(k · 28 / n) of each month; with a year on start's UTC date
// plus 1 + floor(k · 365 / n) days, all in the year after start, and on
// that date each year after. They have paid their current period.
// @spec-link [[rule_anniversary_billing]]
func NewGroups(yearly bool, start time.Time, n int64) *Groups {
	g := &Groups{Yearly: yearly, Days: make([]int64, monthDays)}
	if yearly {
		g.Days = make([]int64, yearDays)
	}
	y, m, d := start.UTC().Date()
	for k := range n {
		if !yearly {
			g.Days[k*28/n]++
			continue
		}
		_, bm, bd := time.Date(y, m, d+1+int(k*365/n), 0, 0, 0, 0, time.UTC).Date()
		g.Days[leapYearDay(bm, bd)]++
	}
	return g
}

// leapYearDay is the index, from 0, of a month and day in a leap year.
func leapYearDay(m time.Month, d int) int {
	return time.Date(2028, m, d, 0, 0, 0, 0, time.UTC).YearDay() - 1
}

// Customers is the customers the groups hold, sign-ups pending included.
func (g *Groups) Customers() int64 {
	n := g.Pending
	for _, c := range g.Days {
		n += c
	}
	return n
}

// due is the customers whose billing day falls on at's date: its group,
// and on a month's last day the groups of the days that month lacks (the
// 31st, the 29th of February).
// @spec-link [[rule_anniversary_billing]]
func (g *Groups) due(at time.Time) int64 {
	y, m, d := at.UTC().Date()
	if g.Yearly {
		n := g.Days[leapYearDay(m, d)]
		if m == time.February && d == 28 && time.Date(y, time.February, 29, 0, 0, 0, 0, time.UTC).Day() != 29 {
			n += g.Days[leapYearDay(time.February, 29)]
		}
		return n
	}
	n := g.Days[d-1]
	if last := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day(); d == last {
		for _, c := range g.Days[last:] {
			n += c
		}
	}
	return n
}

// Settle is the customers paying at the batch of at's date: those whose
// billing day it is, then the pending sign-ups, whose billing day it
// becomes.
// @spec-link [[rule_anniversary_billing]]
func (g *Groups) Settle(at time.Time) int64 {
	paying := g.due(at) + g.Pending
	_, m, d := at.UTC().Date()
	if g.Yearly {
		g.Days[leapYearDay(m, d)] += g.Pending
	} else {
		g.Days[d-1] += g.Pending
	}
	g.Pending = 0
	return paying
}

// Join adds n sign-ups, who pay at the next batch.
func (g *Groups) Join(n int64) { g.Pending += n }

// Leave takes n customers who left, each from the largest group (ties: the
// earliest billing day), and once the groups are empty from the sign-ups
// pending. It panics past the customers held.
func (g *Groups) Leave(n int64) {
	for range n {
		largest := 0
		for i, c := range g.Days {
			if c > g.Days[largest] {
				largest = i
			}
		}
		switch {
		case g.Days[largest] > 0:
			g.Days[largest]--
		case g.Pending > 0:
			g.Pending--
		default:
			panic(fmt.Sprintf("ledger: %d customers leave groups holding fewer", n))
		}
	}
}
