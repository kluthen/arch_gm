package ledger

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/money"
)

// upcomingDays is how far the upcoming rows look: the next 30 days (MS
// v0.3 §9.6).
const upcomingDays = 30

// Coming is what the upcoming rows are computed from: the state as the
// game is at, read by the simulation. Nothing in it is stored for them.
type Coming struct {
	At      int64 // the tick the game is at: ticks 0 … At−1 processed
	DayCash bool  // the scenario has day-level cash, so a batch every day
	// Monthly is the monthly_calendar segments billed on the 1st, active
	// ones only, in scenario order.
	Monthly []ComingSegment
	// Anniversary is the anniversary segments, active ones only, in
	// scenario order.
	Anniversary []ComingGroups
	// Invoices is the contract invoices to be paid, in the order a batch
	// pays them: the open list, then the current terms' invoices not yet
	// issued.
	Invoices []ComingInvoice
	// Expenses are the first_of_month lines, Payroll the last_working_day
	// ones, in file order.
	Expenses []ExpenseLine
	Payroll  []ExpenseLine
	// Fees are the service fees billed on each 1st, in their booking
	// order: the lines in use, then those subscribed and not yet
	// installed, then the support contracts.
	Fees []ComingFee
	// BoxLabels are the boxes' labels, in the ledger's box order.
	BoxLabels []string
}

// ComingSegment is a monthly_calendar segment: its customers now, at its
// price.
type ComingSegment struct {
	ID, Label     string
	Customers     int64
	PricePerMonth money.Amount
}

// ComingGroups is an anniversary segment: its customers now in each group,
// at its period's price.
type ComingGroups struct {
	ID, Label string
	Groups    Groups
	Price     money.Amount
}

// ComingFee is a service fee billed on each 1st after From: a line
// subscribed in play pays from the first 1st after its installation tick;
// any other fee has From 0, every 1st of the game being after it.
// @spec-link [[rule_hardware_ledger_entry_kinds]]
type ComingFee struct {
	ServiceFee
	From int64
}

// ComingInvoice is a contract invoice to be paid: open, or of a current
// term and not yet issued.
// @spec-link [[specification_contract_invoices_state]]
type ComingInvoice struct {
	Account, Label string
	Amount         money.Amount
	Due            int64 // its due instant, in seconds from the start
}

// Upcoming is one cash movement due in the next 30 days that the company
// knows of (MS v0.3 §9.6).
// @spec-link [[rule_cash_timing_in_view]]
type Upcoming struct {
	Tick     int64     // the batch's tick, a 00:00 UTC; its date is the row's
	Kind     EntryKind // subscription_revenue, invoice_payment, recurring_expense, service_fee or hosting_charge
	Subject  string    // the segment, account, expense line, part or box id
	Label    string    // the server's words: "Bakeries, billing day 14", "Salaries"
	Amount   money.Amount
	Estimate bool // subscription revenue and hosting
}

// Upcoming is the cash movements due at the batches from the tick the game
// is at to 30 days after it, both included, in date order, and on one
// date in the batch's own order (MS v0.3 §9.1): on a 1st, the
// monthly_calendar segments' revenue, the next 1st's hosting (the
// unbilled hosting so far, per box with no site), the first_of_month
// lines and the service fees, the same every 1st; then
// the anniversary segments' revenue (the customers now in the day's
// groups, and at the first batch the sign-ups pending, times the price);
// then the invoice payments; then the last_working_day lines on their
// day. A movement of zero is no movement and has no row, nor is one that
// rounds to 0.00 (a box's hosting of under half a cent). Without day-level
// cash only the 1sts have a batch. The rows are computed, never stored.
// @spec-link [[rule_cash_timing_in_view]]
func (l *Ledger) Upcoming(c Coming) []Upcoming {
	var rows []Upcoming
	add := func(b int64, kind EntryKind, subject, label string, amount money.Amount, estimate bool) {
		if !amount.RoundsToZero() {
			rows = append(rows, Upcoming{Tick: b, Kind: kind, Subject: subject, Label: label, Amount: amount, Estimate: estimate})
		}
	}
	paying := make([]int64, len(c.Invoices))
	for i, inv := range c.Invoices {
		paying[i] = l.PayingBatch(inv.Due)
	}
	hosted := false
	first := l.PayingBatch(max(c.At, 1))
	for b := first; b <= c.At+upcomingDays*secondsPerDay; b += secondsPerDay {
		at := l.instant(b)
		_, m, d := at.Date()
		if d == 1 {
			for _, s := range c.Monthly {
				add(b, KindSubscriptionRevenue, s.ID, s.Label+", billing day 1",
					subscription(SegmentBill{ID: s.ID, Customers: s.Customers, PricePerMonth: s.PricePerMonth}), true)
			}
			if !hosted && c.At > 0 {
				hosted = true
				month := l.monthSeconds(c.At - 1)
				for i, bx := range l.meters.boxes {
					if !bx.owned {
						add(b, KindHostingCharge, bx.id, c.BoxLabels[i], -l.hosting(i, month), true)
					}
				}
			}
			for _, e := range c.Expenses {
				add(b, KindRecurringExpense, e.ID, expenseLabel(e), -e.Amount, false)
			}
			for _, f := range c.Fees {
				if b > f.From {
					add(b, KindServiceFee, f.Subject, f.Label, -f.Amount, false)
				}
			}
		}
		if !c.DayCash {
			continue
		}
		for _, s := range c.Anniversary {
			n := s.Groups.due(at)
			if b == first {
				n += s.Groups.Pending
			}
			label := fmt.Sprintf("%s, billing day %d", s.Label, d)
			if s.Groups.Yearly {
				label = fmt.Sprintf("%s, billing date %d %s", s.Label, d, m)
			}
			add(b, KindSubscriptionRevenue, s.ID, label,
				subscription(SegmentBill{ID: s.ID, Customers: n, PricePerMonth: s.Price}), true)
		}
		for i, inv := range c.Invoices {
			if paying[i] == b {
				add(b, KindInvoicePayment, inv.Account, inv.Label, inv.Amount, false)
			}
		}
		if l.LastWorkingDay(b) {
			for _, e := range c.Payroll {
				add(b, KindRecurringExpense, e.ID, expenseLabel(e), -e.Amount, false)
			}
		}
	}
	return rows
}

// expenseLabel is an expense line's label, its id when it has none.
func expenseLabel(e ExpenseLine) string {
	if e.Label == "" {
		return e.ID
	}
	return e.Label
}
