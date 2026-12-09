package sim

// @spec-link [[module_simulation]]
// @spec-link [[rule_tick_processing_order]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]
// @spec-link [[rule_box_billed_in_every_state]]
// @spec-link [[rule_billing_on_the_first]]
// @spec-link [[rule_step_is_the_only_way_time_moves]]
// @spec-link [[rule_stepping_runs_past_alerts]]
// @spec-link [[rule_daily_state_checkpoints]]
// @spec-link [[specification_flow_call_single_class]]
// @spec-link [[specification_daily_batch_queue_entry]]
// @spec-link [[rule_daily_batch]]
// @spec-link [[rule_payroll_last_working_day]]
// @spec-link [[rule_cash_checks_on_any_day]]
// @spec-link [[rule_anniversary_billing]]

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// StopReason is why Step stopped.
type StopReason int

// The reasons Step stops.
const (
	StopDone  StopReason = iota + 1 // the ticks asked for have run
	StopEnded                       // the game has ended
	StopAlert                       // an alert fired, and the caller asked to stop on it
)

func (r StopReason) String() string {
	switch r {
	case StopDone:
		return "done"
	case StopEnded:
		return "ended"
	case StopAlert:
		return "alert"
	}
	return fmt.Sprintf("StopReason(%d)", int(r))
}

// Stop is what Step ran and why it stopped.
type Stop struct {
	Reason StopReason
	Ticks  int64 // the ticks run
}

// tickCash is what the cash checks found in the tick being processed: after
// its batch, and after each entry booked outside a batch.
type tickCash struct {
	checked  bool             // a batch booked entries, or an entry was booked outside one, and the cash checks ran
	failures []ledger.Failure // in the ledger's order: bankruptcy, then the cash objectives in file order
}

// add takes in one run of the cash checks: a failure any run found counts,
// once, in the ledger's order.
func (c *tickCash) add(failures []ledger.Failure) {
	c.checked = true
	for _, f := range failures {
		i, found := slices.BinarySearchFunc(c.failures, f, compareCashFailures)
		if !found {
			c.failures = slices.Insert(c.failures, i, f)
		}
	}
}

// compareCashFailures orders cash failures as the ledger lists them:
// bankruptcy, then the objectives by index.
func compareCashFailures(a, b ledger.Failure) int {
	if a.Bankrupt != b.Bankrupt {
		if a.Bankrupt {
			return -1
		}
		return 1
	}
	if a.Bankrupt {
		return 0
	}
	return cmp.Compare(a.Objective, b.Objective)
}

// Step runs up to n ticks and stops early, after the tick, when the game
// ends, or, with stopOnAlert, when an alert fired in it (StopAlert, also
// when that tick is the n-th); without stopOnAlert it runs on whatever
// fires. The game cannot end on a tick an alert fires. An error is a NaN
// or an infinity in game state, a *detmath.NonFiniteError naming the tick,
// the layer and the quantity, or an invalid flow input, which is a bug:
// the game is then unusable, and every later call returns the same error.
func (g *Game) Step(n int64, stopOnAlert bool) (Stop, error) {
	if g.err != nil {
		return Stop{}, g.err
	}
	var ran int64
	for ran < n && g.status == running {
		fired, err := g.step()
		if err != nil {
			g.err = err
			return Stop{Ticks: ran}, err
		}
		ran++
		if fired && stopOnAlert {
			return Stop{Reason: StopAlert, Ticks: ran}, nil
		}
	}
	if g.status == ended {
		return Stop{Reason: StopEnded, Ticks: ran}, nil
	}
	return Stop{Reason: StopDone, Ticks: ran}, nil
}

// step runs one tick, t, in the order of MS §6.3, and reports whether an
// alert fired in it.
func (g *Game) step() (fired bool, err error) {
	t := g.tick

	g.cash = tickCash{}
	g.begin(LayerQueue)
	g.queuePhase(t)
	g.end(LayerQueue)

	g.begin(LayerFlow)
	if err := g.flowPhase(t); err != nil {
		return false, err
	}
	g.end(LayerFlow)

	if endsMinute(t) {
		g.begin(LayerMinute)
		if err := g.minutePhase(t); err != nil {
			return false, err
		}
		g.end(LayerMinute)
	}

	// The day layer only marks the tick: its checkpoint is taken once the
	// whole tick has run.
	dayEnd := g.clock.endsDay(t)

	g.begin(LayerChecks)
	g.checks(t, g.cash)
	g.end(LayerChecks)

	if g.status == running {
		fired = g.alertStep(t, g.cash.checked)
	}
	g.clearFresh()

	g.tick = t + 1
	if dayEnd {
		g.begin(LayerDay)
		g.checkpoints = append(g.checkpoints, Checkpoint{Tick: g.tick, Hash: g.Hash()})
		g.end(LayerDay)
	}
	return fired, nil
}

func (g *Game) begin(l Layer) {
	if g.hook != nil {
		g.hook(l, true)
	}
}

func (g *Game) end(l Layer) {
	if g.hook != nil {
		g.hook(l, false)
	}
}

// queuePhase applies every entry due at t, in class then sequence order.
func (g *Game) queuePhase(t int64) {
	for _, e := range g.due(t) {
		switch e.class {
		case classBilling:
			if g.dayCash {
				g.batch(t)
			} else {
				g.bill(t)
			}
		case classCompletion:
			g.complete(int(e.seq), e.gen)
		case classEvent:
			g.fire(int(e.seq))
		case classAction:
			g.apply(int(e.seq))
		}
	}
	g.actions = g.actions[:0]
}

// bill books the month's batch, then runs its cash checks once, and queues
// the next month's: a scenario without day-level cash.
func (g *Game) bill(t int64) {
	entries, failures := g.ledger.Bill(t, g.monthlyBills(), g.expenses)
	g.nextBilling = g.ledger.NextBilling(t)
	var revenue, charges, expenses money.Amount
	for _, e := range entries {
		switch e.Kind {
		case ledger.KindSubscriptionRevenue:
			revenue += e.Amount
		case ledger.KindHostingCharge:
			charges -= e.Amount
		case ledger.KindRecurringExpense:
			expenses -= e.Amount
		}
	}
	g.billed(revenue, nil, charges, expenses, g.ledger.Balance())
	g.cash.add(failures)
}

// batch books the daily batch (MS v0.3 §9.1), then runs its cash checks
// once when it booked anything, and queues the next day's: on a 1st, the
// month's billing first, as bill books it, then each anniversary segment's
// customers due that day and its sign-ups, then the last_working_day lines
// on their day. A batch that booked anything gives one billing notice.
func (g *Game) batch(t int64) {
	b := ledger.Batch{First: g.nextBilling == t}
	if b.First {
		b.Segments = g.monthlyBills()
		b.Expenses = g.expenses
		g.nextBilling = g.ledger.NextBilling(t)
	}
	at := g.clock.instant(t)
	for i := range g.segments {
		s := &g.segments[i]
		if s.groups == nil {
			continue
		}
		if n := s.groups.Settle(at); n > 0 {
			b.Anniversary = append(b.Anniversary, ledger.AnniversaryBill{ID: s.ID, Customers: n, Price: s.plan.Price, Yearly: s.plan.Yearly})
		}
	}
	if g.ledger.LastWorkingDay(t) {
		b.Payroll = g.payroll
	}
	entries, failures := g.ledger.Batch(t, b)
	g.nextBatch = g.ledger.NextDay(t)
	if len(entries) == 0 {
		return
	}
	var revenue, payments, charges, expenses money.Amount
	for _, e := range entries {
		switch e.Kind {
		case ledger.KindSubscriptionRevenue:
			revenue += e.Amount
		case ledger.KindInvoicePayment:
			payments += e.Amount
		case ledger.KindHostingCharge:
			charges -= e.Amount
		case ledger.KindRecurringExpense:
			expenses -= e.Amount
		}
	}
	g.billed(revenue, &payments, charges, expenses, g.ledger.Balance())
	g.cash.add(failures)
}

// monthlyBills is what each segment billed on the 1st pays: every segment
// but the anniversary ones.
func (g *Game) monthlyBills() []ledger.SegmentBill {
	bills := make([]ledger.SegmentBill, 0, len(g.segments))
	for i := range g.segments {
		s := &g.segments[i]
		if s.groups == nil {
			bills = append(bills, ledger.SegmentBill{ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth})
		}
	}
	return bills
}

// bookOutside books one entry outside a batch at the tick being processed
// (a refund, an offer's payment) and runs the cash checks at once; what
// they find is taken to the tick's game checks.
func (g *Game) bookOutside(kind, subject, description string, amount money.Amount) ledger.Entry {
	e, failures := g.ledger.Book(g.tick, kind, subject, description, amount)
	g.cash.add(failures)
	return e
}

// flowPhase runs the flow for tick t: each box's backlog carried from the
// previous tick's output, the minute integrals advanced, and every box
// metered at the size it is billed at, whatever its state. A box whose
// memory passed its RAM is killed: restarting from the next tick.
func (g *Game) flowPhase(t int64) error {
	seg := &g.segments[0]
	activity := seg.ActivityAt(g.clock.instant(t))
	g.in.Tick = t
	g.in.Activity = activity
	jn := &g.in.Journeys[0]
	jn.Arrivals = float64(seg.Customers) * seg.journey.RequestsPerCustomerPerSecond * activity
	for i, st := range g.path {
		b := &g.boxes[st.box]
		z := g.sizeOf(b.size)
		// One call class per step, its box at the step's index.
		jn.Path[i] = flow.Class{Box: i, CPU: st.cpu, Calls: st.calls}
		g.in.Boxes[i] = flow.Box{
			Serves:         b.state == registry.BoxUp,
			VCPUs:          int(z.VCPU),
			RAM:            float64(z.RAMMB),
			BaseMem:        float64(b.spec.BaseMemMB),
			MemPerInFlight: float64(b.spec.MemPerInflightMB),
			MaxQueue:       float64(b.spec.MaxQueue),
			Backlog:        b.backlog,
		}
	}
	if err := flow.Run(&g.in, g.outs); err != nil {
		return err
	}
	g.out = g.outs[0]
	for i, st := range g.path {
		g.boxes[st.box].backlog = g.out.Boxes[i].Backlog
		if g.out.Boxes[i].OOM {
			g.oom(st.box, t)
		}
	}
	g.flowRan = true
	if err := g.minute.Add(&g.out); err != nil {
		return err
	}
	meters := g.ledger.Meters()
	for i := range g.boxes {
		meters.Add(i, g.boxes[i].billed)
	}
	return nil
}

// minutePhase runs the minute layer at the end of the minute t ends: each
// segment's customer model on the minute's integrals and its notices, each
// box's sensor readings, then the integrals emptied for the next minute.
func (g *Game) minutePhase(t int64) error {
	in := customers.MinuteInputs{E: g.minute.E, XE: g.minute.XE, Asum: g.minute.Asum}
	for i := range g.segments {
		s := &g.segments[i]
		if in.HasTraffic() && in.Apdex() < s.adequacy {
			s.badMinutes += float64(s.Customers) * in.ActiveShare()
			if err := detmath.CheckFinite(t, "minute", "segment "+s.ID+" customer-minutes of bad service", s.badMinutes); err != nil {
				return err
			}
		}
		res, err := s.Minute(t, in)
		if err != nil {
			return err
		}
		if lost := res.Unhappy + res.Other; lost > 0 {
			g.customersLost(s.ID, res.Unhappy, res.Other)
		}
		if s.groups != nil {
			// The segment's customer model took the leavers, then the
			// sign-ups: the groups follow in the same order.
			s.groups.Leave(res.Unhappy + res.Other)
			s.groups.Join(res.Won)
		}
		if res.Won > 0 {
			g.customersWon(s.ID, res.Won)
		}
	}
	g.sample()
	g.recordMinute()
	g.minute.Reset()
	return nil
}

// dailyBatchSection is the daily batch's optional state section: the tick
// of the next batch, present only in a scenario with day-level cash
// (specification_daily_batch_queue_entry).
var dailyBatchSection = &optionalSection{
	name:    "daily_batch",
	present: (*scenario.Scenario).DayLevelCash,
	encode:  func(g *Game, e *encoder) { e.int(g.nextBatch) },
	decode: func(g *Game, d *decoder) {
		g.nextBatch = d.int()
		if d.err == nil && (g.nextBatch <= 0 || (g.clock.start+g.nextBatch)%secondsPerDay != 0) {
			d.fail("daily batch: tick %d is not 00:00 UTC after the start", g.nextBatch)
		}
	},
}

// anniversarySection is the anniversary segments' optional state section:
// per such segment, in scenario order, its pending sign-ups and then its
// billing-day groups, a fixed array, present only in a scenario with an
// anniversary segment.
var anniversarySection = &optionalSection{
	name:    "anniversary",
	present: (*scenario.Scenario).Anniversary,
	encode: func(g *Game, e *encoder) {
		for i := range g.segments {
			if gr := g.segments[i].groups; gr != nil {
				e.int(gr.Pending)
				for _, c := range gr.Days {
					e.int(c)
				}
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.segments {
			s := &g.segments[i]
			if s.groups == nil {
				continue
			}
			s.groups.Pending = d.int()
			for k := range s.groups.Days {
				s.groups.Days[k] = d.int()
			}
			if d.err != nil {
				return
			}
			negative := s.groups.Pending < 0
			for _, c := range s.groups.Days {
				negative = negative || c < 0
			}
			if negative || s.groups.Customers() != s.Customers {
				d.fail("segment %s: billing-day groups holding %d customers, not its %d", s.ID, s.groups.Customers(), s.Customers)
			}
		}
	},
}
