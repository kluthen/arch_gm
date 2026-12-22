package sim

// @spec-link [[rule_payroll_last_working_day]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/site"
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
// @spec-link [[rule_step_is_the_only_way_time_moves]]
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
// @spec-link [[module_simulation]]
// @spec-link [[rule_stepping_runs_past_alerts]]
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
		if g.marketView.Offers().OpenedThisTick() && !fired && on.Offer && g.status == running {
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
// alert fired in it. After its flow, a tick that applied an entry, changed
// a box's life in its run phase or killed a box follows the known-state
// projection (FollowKnown).
// Tick 0's queue entries but the player's actions ran at the game's
// creation (opening), and what they left for the tick's checks is kept.
// @spec-link [[module_simulation]]
// @spec-link [[rule_tick_processing_order]]
// @spec-link [[rule_daily_state_checkpoints]]
func (g *Game) step() (fired bool, err error) {
	t := g.tick

	if t > 0 {
		g.books.ResetCash()
		g.market.BeginTick()
	}
	g.objectives.sinceStep(t)
	g.disk.CloseStorageDay(t, g.clock.Start())
	g.begin(LayerQueue)
	g.queuePhase(t)
	g.runPhase(t)
	g.end(LayerQueue)

	g.begin(LayerFlow)
	if err := g.flowPhase(t); err != nil {
		return false, err
	}
	g.end(LayerFlow)
	g.hardware.Known().FollowKnown()

	if endsMinute(t) {
		g.begin(LayerMinute)
		if err := g.minutePhase(t); err != nil {
			return false, err
		}
		g.end(LayerMinute)
	}

	// The day layer only marks the tick: its checkpoint is taken once the
	// whole tick has run.
	dayEnd := g.clock.EndsDay(t)

	g.begin(LayerChecks)
	g.checks(t, g.books.Cash())
	g.end(LayerChecks)

	if g.status == running {
		fired = g.alertStep(t, g.books.Cash().Checked)
	}
	g.monitoring.ClearFresh()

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

// runPhase is the tick's run phase (MS v0.5.2 §11.1 step 3): durability's
// phase, then the pushes no visitor is left of ended, then the tick's one
// layout, so the flow is laid out when the phase ends. A phase that changes
// a box's life (a recovery ended, a region's outage over) marks the
// known-state projection, as a queue entry does.
//
// @spec-link [[specification_known_hardware_projection]]
func (g *Game) runPhase(t int64) {
	rev := g.boxlife.Rev()
	g.front.Phase(t)
	if g.boxlife.Rev() != rev {
		g.hardware.Known().TouchKnown()
	}
	g.endPushes(t)
	g.layoutStep()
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
	g.market.LapseOffers(t)
}

// applyDue applies the entries due at t, in the queue's order:
// with actionsOnly, only the player's actions; otherwise every entry.
// @spec-link [[rule_tick_processing_order]]
func (g *Game) applyDue(t int64, actionsOnly bool) {
	for _, e := range g.due(t) {
		if actionsOnly && e.class() != classAction {
			continue
		}
		g.hardware.Known().TouchKnown()
		switch e.class() {
		case classBilling:
			if e.kind == entryContract {
				g.market.ContractStep(t)
			} else if g.books.DayCash() {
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
				g.market.Announce(int(e.seq), int(e.gen), g.tick)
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
// @spec-link [[rule_billing_on_the_first]]
func (g *Game) bill(t int64) {
	r := g.books.Bill(t, g.month())
	g.outbox.billed(g.tick, r.Revenue, nil, r.Charges, r.Expenses, r.Balance)
	g.books.AddCash(r.Failures)
}

// month is what the 1st's billing is computed from, the inputs the books are
// handed.
func (g *Game) month() books.Month {
	return books.Month{Segments: g.marketView.Segments().MonthlyBills(), Fees: g.ServiceFees(), Storage: g.disk.StorageBills()}
}

// batch books the daily batch (MS v0.3 §9.1), then runs its cash checks
// once when it booked anything, and queues the next day's: on a 1st, the
// month's billing first, as bill books it, then each anniversary segment's
// customers due that day and its sign-ups, then the open invoices due at or
// before it, in the open list's order, then the last_working_day lines on
// their day. A batch that booked anything gives one billing notice.
// @spec-link [[specification_daily_batch_queue_entry]]
// @spec-link [[rule_daily_batch]]
// @spec-link [[rule_anniversary_billing]]
func (g *Game) batch(t int64) {
	var m *books.Month
	if g.books.BillingDue(t) {
		in := g.month()
		m = &in
	}
	r, booked := g.books.Batch(t, m, g.market.SettleAnniversary(g.clock.Instant(t)), g.marketView.Accounts().Paid)
	if !booked {
		return
	}
	g.outbox.billed(g.tick, r.Revenue, &r.Payments, r.Charges, r.Expenses, r.Balance)
	g.books.AddCash(r.Failures)
}

// comingFees are the service fees, each from the tick after which its 1sts
// pay it, in booking order: each line in use in the part list's order (a
// line installed during play included, a failed one too), but none on a
// site whose network is the landlord's, the rent covering it; then each site
// box's support contract, in the boxes' order; from 0, and, with subscribed,
// the lines subscribed and not yet installed, from their installation tick,
// after the lines in use. Nil without hardware. It is the one join of the
// 1st's batch, ServiceFees and Upcoming. Each pays the price fixed when subscribed
// (specification_spares_and_orders_state): the scenario's model's for a
// line or a contract there at the start, the shop's on its day for a line
// subscribed in play. A line's fee is labelled with its model's label and
// its site's, a contract's with its model's and its box's.
// @spec-link [[rule_hardware_ledger_entry_kinds]]
func comingFees(sc *scenario.Scenario, r *site.Hardware, subscribed bool) []ledger.ComingFee {
	if !r.HasHardware() {
		return nil
	}
	var fees []ledger.ComingFee
	for i := range r.Parts().Count() {
		fee, ok := r.View().PartFee(i)
		if !ok {
			continue
		}
		fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: r.Parts().ID(i),
			Label: r.Inventory().ModelLabel(i) + ", " + sc.Hardware.Sites[r.Parts().At(i)].Label, Amount: fee}})
	}
	if subscribed {
		for _, l := range r.Orders().ComingLines() {
			// Its part has no id until the provider installs it: the row's
			// subject is its site.
			fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: sc.Hardware.Sites[l.Site].ID,
				Label: l.Label + ", " + sc.Hardware.Sites[l.Site].Label, Amount: l.Fee}, From: l.At})
		}
	}
	for _, b := range sc.Architecture.Boxes {
		if b.Hardware == nil || b.Hardware.Support == "" {
			continue
		}
		m, _ := r.Shop().ModelIndex(b.Hardware.Support)
		label, price := r.Shop().ModelLabelPrice(m)
		fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: b.ID, Label: label + ", " + b.Label, Amount: price}})
	}
	return fees
}

// bookOutside books one entry outside a batch at the tick being processed
// (a refund, an offer's payment) and runs the cash checks at once.
// @spec-link [[rule_cash_checks_on_any_day]]
func (g *Game) bookOutside(kind ledger.EntryKind, subject, description string, amount money.Amount) ledger.Entry {
	return g.books.BookOutside(g.tick, kind, subject, description, amount)
}

// flowPhase runs the flow for tick t (specification_flow_call_classes_from_journeys):
// one call to the flow with every active segment's journeys and each
// running push's, the workloads' and the transfers', laid out by the run
// phase, each box's input filled by traffic with its backlog carried from
// the previous tick's output, the classes marked first when their inputs
// moved; then each box's queue and its disk's queue kept; then, after that
// loop over the boxes, each box whose memory passed its RAM killed,
// restarting from the next tick (a kill touches only its own box and
// announces nothing); then the writes handed to the disks, the transfers
// moved, the minute integrals advanced, and every box with no site metered
// at the size it is billed at, whatever its state (the ledger meters no box
// on a site).
// @spec-link [[rule_box_billed_in_every_state]]
// @spec-link [[specification_flow_call_single_class]]
func (g *Game) flowPhase(t int64) error {
	now := g.clock.Instant(t)
	g.traffic.SetTick(t)
	g.market.Ask(t, now, &g.traffic)
	g.workloads.Arrivals(now, &g.traffic, gameSegments{g})
	g.front.AskTransfers()
	if err := g.traffic.Run(); err != nil {
		return err
	}
	for b := range g.fleet.Count() {
		if o := g.traffic.BoxOut(b); o != nil {
			g.fleet.SetBacklog(b, o.Backlog)
			g.disk.KeepIO(b, o)
		}
	}
	for b := range g.fleet.Count() {
		if o := g.traffic.BoxOut(b); o != nil && o.OOM {
			g.oom(b, t)
			g.hardware.Known().TouchKnown()
		}
	}
	g.traffic.Written()
	if err := g.front.Move(t); err != nil {
		return err
	}
	g.monitoring.SetFlowRan(true)
	if err := g.addMinutes(t); err != nil {
		return err
	}
	meters := g.books.Ledger().Meters()
	for i := range g.fleet.Count() {
		meters.Add(i, g.fleet.BilledSize(i))
	}
	return nil
}

// addMinutes adds the tick to the minute integrals: the segments' and the
// boxes', the running pushes', the workloads'.
func (g *Game) addMinutes(t int64) error {
	if err := g.market.AddMinute(t, &g.traffic); err != nil {
		return err
	}
	if err := g.addMinute(t); err != nil {
		return err
	}
	return g.workloads.AddMinute(t, &g.traffic)
}

// addMinute adds the tick to the boxes' minute integrals: per box, in
// metering order, its busy and memory shares while it was up, serving or
// not: a box no journey reaches, and an up box that does not serve, giving
// idle readings (cpu 0, memory at its base). A NaN or an infinity is an
// error naming the tick. The segments' and the pushes' are the market's
// (market.AddMinute).
//
// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]
func (g *Game) addMinute(t int64) error {
	for _, b := range g.meterOrder {
		g.meterBox(b)
	}
	return g.fleet.CheckMinute(t, g.meterOrder)
}

// meterBox adds this tick to box b's minute sums: up when it serves, or runs
// its restore of data; down under an image restore or a reinstall, which
// remake its system (MS v0.5 §21.1).
func (g *Game) meterBox(b int) {
	bm := g.fleet.Minute(b)
	if g.boxlife.Recovery(b) != recoveryNone {
		return
	}
	if o := g.traffic.BoxOut(b); o != nil {
		if o.Serves {
			bm.Up++
			bm.BusySum += o.Busy
			if o.RAM > 0 { // object storage has no memory model
				bm.MemShareSum += o.Mem / o.RAM
			}
			return
		}
	}
	if st := g.fleet.State(b); st != registry.BoxUp && st != registry.BoxRestoring { // a data restore's box counts up
		return
	}
	bm.Up++
	if g.fleet.Profile(b).Memory {
		bm.MemShareSum += float64(g.fleet.BoxSpec(b).BaseMemMB) / float64(g.fleet.CurrentSize(b).RAMMB)
	}
}

// minutePhase runs the minute layer at the end of the minute t ends: each
// active segment's minute (segmentsMinute), each box's sensor readings,
// the minute's last values, then the integrals emptied for the next
// minute.
// @spec-link [[rule_slow_layers_read_minute_integrals]]
func (g *Game) minutePhase(t int64) error {
	if err := g.segmentsMinute(t); err != nil {
		return err
	}
	g.front.ExpireCopies(t)
	if err := g.front.CloseShippingSegments(t); err != nil {
		return err
	}
	if err := g.disk.GrowData(t); err != nil {
		return err
	}
	g.fleet.Sample()
	g.hardware.Known().MarkUnseen(&g.boxlife)
	g.monitoring.SetMinuteRan(true)
	g.market.RecordMinute()
	g.workloads.Minute()
	g.schedule.evaluate(t)
	g.market.ResetMinute()
	g.fleet.ClearMinutes()
	return nil
}

// dailyBatchSection is the daily batch's optional state section: the tick
// of the next batch, present only in a scenario with day-level cash
// (specification_daily_batch_queue_entry).
// @spec-link [[specification_daily_batch_queue_entry]]
var dailyBatchSection = &optionalSection{
	name:    "daily_batch",
	present: (*scenario.Scenario).DayLevelCash,
	encode:  func(g *Game, e *encoder) { e.Int(g.books.NextBatch()) },
	decode: func(g *Game, d *decoder) {
		g.books.SetNextBatch(d.Int())
		if d.Err() == nil && (g.books.NextBatch() <= 0 || (g.clock.Start()+g.books.NextBatch())%secondsPerDay != 0) {
			d.Fail("daily batch: tick %d is not 00:00 UTC after the start", g.books.NextBatch())
		}
	},
}

// SegmentsMinute runs the market's minute, each active segment handed the
// data losses' shocks on its call trees (durability's), then empties the
// shocks.
func (g *Game) segmentsMinute(t int64) error {
	var shocks [][]float64
	if g.front.Reads().AnyShock() {
		shocks = make([][]float64, g.marketView.Segments().Len())
		for i := range shocks {
			if s := g.marketView.Segments().Seg(i); s.Active() {
				shocks[i] = g.front.Reads().ShocksFor(s.CallsBox)
			}
		}
	}
	if err := g.market.SegmentsMinute(t, shocks); err != nil {
		return err
	}
	g.front.ClearShocks()
	return nil
}
