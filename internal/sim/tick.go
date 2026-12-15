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
// @spec-link [[rule_hardware_ledger_entry_kinds]]

import (
	"cmp"
	"fmt"
	"slices"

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
	StopDone    StopReason = iota + 1 // the ticks asked for have run
	StopEnded                         // the game has ended
	StopAlert                         // an alert fired, and the caller asked to stop on it
	StopOffer                         // an offer opened, no alert fired, and the caller asked to stop on offers
	StopArrived                       // the player arrived on a site, nothing else stopped, and the caller asked to stop on arrivals
)

func (r StopReason) String() string {
	switch r {
	case StopDone:
		return "done"
	case StopEnded:
		return "ended"
	case StopAlert:
		return "alert"
	case StopOffer:
		return "offer"
	case StopArrived:
		return "arrived"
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

// StopOn says what stops a run of ticks early, beyond the game's end.
type StopOn struct {
	Alert bool // an alert fired
	Offer bool // an offer opened: the live driver's drop to x1 (MS v0.3 §8.1)
	// Arrival: the player arrived on a site, so the live driver's wait
	// returns at the arrival tick (rule_wait_returns_on_arrival).
	Arrival bool
}

// Step runs up to n ticks as StepOn does, stopping on alerts with
// stopOnAlert and never on offers.
func (g *Game) Step(n int64, stopOnAlert bool) (Stop, error) {
	return g.StepOn(n, StopOn{Alert: stopOnAlert})
}

// StepOn runs up to n ticks and stops early, after the tick, when the game
// ends; with on.Alert, when an alert fired in it (StopAlert, also when that
// tick is the n-th); with on.Offer, when an offer opened in it and no
// alert fired (StopOffer): an alert firing on the tick an offer opens
// subsumes the offer's stop; with on.Arrival, when the player arrived on a
// site in it and nothing else stopped it (StopArrived). Otherwise it runs
// on whatever fires, opens or arrives.
// The game cannot end on a tick an alert fires. An error is a NaN or an
// infinity in game state, a *detmath.NonFiniteError naming the tick, the
// layer and the quantity, or an invalid flow input, which is a bug: the
// game is then unusable, and every later call returns the same error.
//
// @spec-link [[specification_offer_speed_wait_and_strides]]
// @spec-link [[rule_offer_drops_speed_to_x1]]
func (g *Game) StepOn(n int64, on StopOn) (Stop, error) {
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
		if fired && on.Alert {
			return Stop{Reason: StopAlert, Ticks: ran}, nil
		}
		if g.offerOpened && !fired && on.Offer && g.status == running {
			return Stop{Reason: StopOffer, Ticks: ran}, nil
		}
		if on.Arrival && g.status == running && g.LastArrival() == g.tick-1 {
			return Stop{Reason: StopArrived, Ticks: ran}, nil
		}
	}
	if g.status == ended {
		return Stop{Reason: StopEnded, Ticks: ran}, nil
	}
	return Stop{Reason: StopDone, Ticks: ran}, nil
}

// step runs one tick, t, in the order of MS §6.3, and reports whether an
// alert fired in it. After its flow, a tick that applied an entry or
// killed a box follows the known-state projection (followKnown).
// Tick 0's queue entries but the player's actions ran at the game's
// creation (opening), and what they left for the tick's checks is kept.
func (g *Game) step() (fired bool, err error) {
	t := g.tick

	if t > 0 {
		g.cash = tickCash{}
		g.offerOpened = false
		g.renewals = g.renewals[:0]
	}
	g.sinceStep(t)
	g.storageDay(t)
	g.begin(LayerQueue)
	g.queuePhase(t)
	g.runPhase(t)
	g.end(LayerQueue)

	g.begin(LayerFlow)
	if err := g.flowPhase(t); err != nil {
		return false, err
	}
	g.end(LayerFlow)
	g.followKnown()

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

// opening is tick 0's start-time work, run at the game's creation: every
// entry due at tick 0, in the queue's order, the player's actions
// left to tick 0's step, which come after them in the queue's order. Its
// notices are journaled with game_started, before any player joins
// (MS v0.3 §11).
func (g *Game) opening() {
	g.applyDue(0, false)
}

// queuePhase applies every entry due at t, in the queue's order;
// at tick 0, only the player's actions, opening having run the rest.
func (g *Game) queuePhase(t int64) {
	g.applyDue(t, t == 0)
	g.actions = g.actions[:0]
	g.lapseOffers(t)
}

// applyDue applies the entries due at t, in the queue's order:
// with actionsOnly, only the player's actions; otherwise every entry.
func (g *Game) applyDue(t int64, actionsOnly bool) {
	for _, e := range g.due(t) {
		if actionsOnly && e.class() != classAction {
			continue
		}
		g.touchKnown()
		switch e.class() {
		case classBilling:
			if e.kind == entryContract {
				g.contractStep(t)
			} else if g.dayCash {
				g.batch(t)
			} else {
				g.bill(t)
			}
		case classCompletion:
			if e.kind != entryCompletion {
				g.applyHardware(e)
			} else {
				g.complete(int(e.seq), e.gen)
			}
		case classEvent:
			switch e.kind {
			case entryOfferPush:
				g.startOfferPush(int(e.seq), int(e.gen))
			case entryAnnouncement:
				g.announce(int(e.seq), int(e.gen))
			default:
				g.fire(int(e.seq), int(e.gen))
			}
		case classAction:
			g.apply(int(e.seq))
		}
	}
}

// bill books the month's batch, then runs its cash checks once, and queues
// the next month's: a scenario without day-level cash.
func (g *Game) bill(t int64) {
	entries, failures := g.ledger.Bill(t, g.monthlyBills(), g.expenses, g.serviceFees(), g.storageBills()...)
	g.nextBilling = g.ledger.NextBilling(t)
	var revenue, charges, expenses money.Amount
	for _, e := range entries {
		switch e.Kind {
		case ledger.KindSubscriptionRevenue:
			revenue += e.Amount
		case ledger.KindHostingCharge, ledger.KindStorage:
			charges -= e.Amount
		case ledger.KindRecurringExpense, ledger.KindServiceFee:
			expenses -= e.Amount
		}
	}
	g.billed(revenue, nil, charges, expenses, g.ledger.Balance())
	g.cash.add(failures)
}

// batch books the daily batch (MS v0.3 §9.1), then runs its cash checks
// once when it booked anything, and queues the next day's: on a 1st, the
// month's billing first, as bill books it, then each anniversary segment's
// customers due that day and its sign-ups, then the open invoices due at or
// before it, in the open list's order, then the last_working_day lines on
// their day. A batch that booked anything gives one billing notice.
func (g *Game) batch(t int64) {
	b := ledger.Batch{First: g.nextBilling == t}
	if b.First {
		b.Segments = g.monthlyBills()
		b.Expenses = g.expenses
		b.Fees = g.serviceFees()
		b.Storage = g.storageBills()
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
	for _, inv := range g.invoices.Take(t) {
		b.Invoices = append(b.Invoices, g.paid(inv))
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
		case ledger.KindHostingCharge, ledger.KindStorage:
			charges -= e.Amount
		case ledger.KindRecurringExpense, ledger.KindServiceFee:
			expenses -= e.Amount
		}
	}
	g.billed(revenue, &payments, charges, expenses, g.ledger.Balance())
	g.cash.add(failures)
}

// monthlyBills is what each segment billed on the 1st pays: every active
// segment but the anniversary ones.
func (g *Game) monthlyBills() []ledger.SegmentBill {
	bills := make([]ledger.SegmentBill, 0, len(g.segments))
	for i := range g.segments {
		s := &g.segments[i]
		if s.groups == nil && s.contract == nil && s.active {
			bills = append(bills, ledger.SegmentBill{ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth})
		}
	}
	return bills
}

// serviceFees is what the 1st's service fees are for, in booking order:
// each line in use in the part list's order (a line installed during play
// included, a failed one too), but none on a site whose network is the
// landlord's, the rent covering it; then each site box's support contract,
// in the boxes' order. Nil without hardware.
func (g *Game) serviceFees() []ledger.ServiceFee {
	var fees []ledger.ServiceFee
	for _, f := range g.comingFees(false) {
		fees = append(fees, f.ServiceFee)
	}
	return fees
}

// comingFees are the service fees, each from the tick after which its 1sts
// pay it: those serviceFees gives, from 0, and, with subscribed, the lines
// subscribed and not yet installed, from their installation tick, in that
// order, after the lines in use. Each pays the price fixed when subscribed
// (specification_spares_and_orders_state): the scenario's model's for a
// line or a contract there at the start, the shop's on its day for a line
// subscribed in play. A line's fee is labelled with its model's label and
// its site's, a contract's with its model's and its box's.
func (g *Game) comingFees(subscribed bool) []ledger.ComingFee {
	hw := g.hw
	if hw == nil {
		return nil
	}
	var fees []ledger.ComingFee
	for i, p := range hw.parts {
		fee, ok := g.PartFee(i)
		if !ok {
			continue
		}
		m := &hw.models[p.model]
		fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: p.id,
			Label: m.Label + ", " + g.sc.Hardware.Sites[p.at].Label, Amount: fee}})
	}
	if subscribed {
		lines := slices.Clone(hw.lines)
		slices.SortStableFunc(lines, func(a, b subscription) int { return cmp.Compare(a.at, b.at) })
		for _, l := range lines {
			// Its part has no id until the provider installs it: the row's
			// subject is its site.
			fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: g.sc.Hardware.Sites[l.site].ID,
				Label: hw.models[l.model].Label + ", " + g.sc.Hardware.Sites[l.site].Label, Amount: l.fee}, From: l.at})
		}
	}
	for _, b := range g.sc.Architecture.Boxes {
		if b.Hardware == nil || b.Hardware.Support == "" {
			continue
		}
		m := &hw.models[hw.modelAt[b.Hardware.Support]]
		fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: b.ID, Label: m.Label + ", " + b.Label, Amount: m.Price}})
	}
	return fees
}

// bookOutside books one entry outside a batch at the tick being processed
// (a refund, an offer's payment) and runs the cash checks at once; what
// they find is taken to the tick's game checks.
func (g *Game) bookOutside(kind ledger.EntryKind, subject, description string, amount money.Amount) ledger.Entry {
	e, failures := g.ledger.Book(g.tick, kind, subject, description, amount)
	g.cash.add(failures)
	return e
}

// flowPhase runs the flow for tick t (specification_flow_call_classes_from_journeys):
// one call to the flow with every active segment's journeys, each box's
// backlog carried from the previous tick's output, the minute integrals
// advanced, and every box with no site metered at the size it is billed
// at, whatever its state (the ledger meters no box on a site). A box whose
// memory passed its RAM is killed: restarting from
// the next tick.
func (g *Game) flowPhase(t int64) error {
	now := g.clock.instant(t)
	g.in.Tick = t
	g.pushFlow(t)
	first := true
	for i := range g.segments {
		s := &g.segments[i]
		if !s.active {
			continue
		}
		s.activity = s.ActivityAt(now)
		if first {
			// The flow copies one activity into its outputs; each segment's
			// own is read from the segment.
			g.in.Activity, first = s.activity, false
		}
		for k := range s.journeys {
			g.demand(s, k, float64(s.people())*s.journeys[k].rate*s.activity)
		}
	}
	g.workloadArrivals(now)
	g.askTransfers()
	for b := range g.boxes {
		k := g.inBox[b]
		if k < 0 {
			continue
		}
		bx := &g.boxes[b]
		z := g.sizeOf(bx.size)
		g.in.Boxes[k] = flow.Box{
			Serves:         g.flowServes(b),
			VCPUs:          int(z.VCPU),
			RAM:            float64(z.RAMMB),
			BaseMem:        float64(bx.spec.BaseMemMB),
			MemPerInFlight: float64(bx.spec.MemPerInflightMB),
			MaxQueue:       float64(bx.spec.MaxQueue),
			Backlog:        bx.backlog,
		}
		g.diskInput(b, &g.in.Boxes[k])
	}
	if len(g.in.Journeys) > 0 {
		g.feedBackEdges()
		if err := flow.Run(&g.in, g.outs); err != nil {
			return err
		}
		g.keepBackEdges()
		g.keepGates()
	}
	for b := range g.boxes {
		if ref := g.boxAt[b]; ref.out >= 0 {
			o := &g.outs[ref.out].Boxes[ref.step]
			g.boxes[b].backlog = o.Backlog
			g.keepIO(b, o)
			if o.OOM {
				g.oom(b, t)
				g.touchKnown()
			}
		}
	}
	g.addWrites()
	if err := g.moveTransfers(t); err != nil {
		return err
	}
	g.flowRan = true
	if err := g.addMinutes(t); err != nil {
		return err
	}
	meters := g.ledger.Meters()
	for i := range g.boxes {
		meters.Add(i, g.boxes[i].billed)
	}
	return nil
}

// addMinutes adds the tick to the minute integrals: the segments' and the
// boxes', the running pushes', the workloads'.
func (g *Game) addMinutes(t int64) error {
	if err := g.addMinute(t); err != nil {
		return err
	}
	if err := g.addPushMinute(t); err != nil {
		return err
	}
	return g.addWorkloadMinute(t)
}

// addMinute adds the tick to the minute integrals: per journey its
// arrivals, Apdex and error sums over the ticks it had arrivals; per
// active segment its own activity; per box, in metering order, its busy
// and memory shares while it was up, serving or not: a box no journey
// reaches, and an up box that does not serve, giving idle readings (cpu 0,
// memory at its base). A NaN or an infinity is an error naming the tick.
//
// @spec-link [[entity_flow_minute_integrals]]
func (g *Game) addMinute(t int64) error {
	for i := range g.segments {
		s := &g.segments[i]
		if !s.active {
			continue
		}
		s.asum += s.activity
		for k := range s.journeys {
			j := &s.journeys[k]
			j.addJourneyMinute(&g.outs[j.out])
			for _, q := range [...]struct {
				name string
				v    float64
			}{{"E", j.e}, {"XE", j.xe}, {"ErrE", j.errE}} {
				if !detmath.IsFinite(q.v) {
					return detmath.CheckFinite(t, flow.Layer, "segment "+s.ID+" minute integral "+q.name, q.v)
				}
			}
		}
		if !detmath.IsFinite(s.asum) {
			return detmath.CheckFinite(t, flow.Layer, "segment "+s.ID+" minute integral Asum", s.asum)
		}
	}
	for _, b := range g.meterOrder {
		g.meterBox(b)
	}
	return g.checkBoxMinute(t)
}

// meterBox adds this tick to box b's minute sums: up when it serves, or runs
// its restore of data; down under an image restore or a reinstall, which
// remake its system (MS v0.5 §21.1).
func (g *Game) meterBox(b int) {
	bm := &g.boxMinute[b]
	if g.dur.rec != nil && g.dur.rec[b].kind != recoveryNone {
		return
	}
	if ref := g.boxAt[b]; ref.out >= 0 {
		if o := &g.outs[ref.out].Boxes[ref.step]; o.Serves {
			bm.Up++
			bm.BusySum += o.Busy
			if o.RAM > 0 { // object storage has no memory model
				bm.MemShareSum += o.Mem / o.RAM
			}
			return
		}
	}
	bx := &g.boxes[b]
	if bx.state != registry.BoxUp && bx.state != registry.BoxRestoring { // a data restore's box counts up
		return
	}
	bm.Up++
	if bx.prof.Memory {
		bm.MemShareSum += float64(bx.spec.BaseMemMB) / float64(g.sizeOf(bx.size).RAMMB)
	}
}

// checkBoxMinute fails on a NaN or an infinity in a box's minute sums,
// naming the tick.
func (g *Game) checkBoxMinute(t int64) error {
	for _, b := range g.meterOrder {
		bm := &g.boxMinute[b]
		if !detmath.IsFinite(bm.BusySum) {
			return detmath.CheckFinite(t, flow.Layer, "box "+g.boxes[b].id+" minute busy sum", bm.BusySum)
		}
		if !detmath.IsFinite(bm.MemShareSum) {
			return detmath.CheckFinite(t, flow.Layer, "box "+g.boxes[b].id+" minute memory share sum", bm.MemShareSum)
		}
	}
	return nil
}

// minutePhase runs the minute layer at the end of the minute t ends: each
// active segment's minute (segmentsMinute), each box's sensor readings,
// the minute's last values, then the integrals emptied for the next
// minute.
func (g *Game) minutePhase(t int64) error {
	if err := g.segmentsMinute(t); err != nil {
		return err
	}
	g.expireCopies(t)
	if err := g.closeSegments(t); err != nil {
		return err
	}
	if err := g.growData(t); err != nil {
		return err
	}
	g.sample()
	g.markUnseen()
	g.recordMinute()
	g.workloadsMinute()
	g.evaluateConditionals(t)
	g.resetMinute()
	g.resetPushMinute()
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
