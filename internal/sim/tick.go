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

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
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

// tickCash is what the queue phase's cash checks found in the tick being
// processed.
type tickCash struct {
	checked  bool             // a billing batch ran, and its cash checks
	failures []ledger.Failure // in the ledger's order: bankruptcy, then the cash objectives in file order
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

	g.begin(LayerQueue)
	cash := g.queuePhase(t)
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
	g.checks(t, cash)
	g.end(LayerChecks)

	if g.status == running {
		fired = g.alertStep(t, cash.checked)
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
func (g *Game) queuePhase(t int64) tickCash {
	var cash tickCash
	for _, e := range g.due(t) {
		switch e.class {
		case classBilling:
			cash = g.bill(t)
		case classCompletion:
			g.complete(int(e.seq), e.gen)
		case classEvent:
			g.fire(int(e.seq))
		case classAction:
			g.apply(int(e.seq))
		}
	}
	g.actions = g.actions[:0]
	return cash
}

// bill books the month's batch, then runs its cash checks once, and queues
// the next month's.
func (g *Game) bill(t int64) tickCash {
	bills := make([]ledger.SegmentBill, len(g.segments))
	for i := range g.segments {
		s := &g.segments[i]
		bills[i] = ledger.SegmentBill{ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth}
	}
	entries, failures := g.ledger.Bill(t, bills, g.expenses)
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
	g.billed(revenue, charges, expenses, g.ledger.Balance())
	return tickCash{checked: true, failures: failures}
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
		if res.Won > 0 {
			g.customersWon(s.ID, res.Won)
		}
	}
	g.sample()
	g.recordMinute()
	g.minute.Reset()
	return nil
}
