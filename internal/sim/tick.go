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
	"fmt"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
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
		if g.market.offerOpened && !fired && on.Offer && g.status == running {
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
		g.books.ResetCash()
		g.market.beginTick()
	}
	g.sinceStep(t)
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
	g.hardware.FollowKnown()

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
	g.monitoring.clearFresh()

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
// layout, so the flow is laid out when the phase ends.
func (g *Game) runPhase(t int64) {
	g.durabilityPhase(t)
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
	g.market.lapseOffers(t)
}

// applyDue applies the entries due at t, in the queue's order:
// with actionsOnly, only the player's actions; otherwise every entry.
func (g *Game) applyDue(t int64, actionsOnly bool) {
	for _, e := range g.due(t) {
		if actionsOnly && e.class() != classAction {
			continue
		}
		g.hardware.TouchKnown()
		switch e.class() {
		case classBilling:
			if e.kind == entryContract {
				g.market.contractStep(t)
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
				g.market.announce(int(e.seq), int(e.gen), g.tick)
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
	r := g.books.Bill(t, g.month())
	g.billed(r.Revenue, nil, r.Charges, r.Expenses, r.Balance)
	g.books.AddCash(r.Failures)
}

// month is what the 1st's billing is computed from, the inputs the books are
// handed.
func (g *Game) month() books.Month {
	return books.Month{Segments: g.market.monthlyBills(), Fees: g.serviceFees(), Storage: g.disk.StorageBills()}
}

// batch books the daily batch (MS v0.3 §9.1), then runs its cash checks
// once when it booked anything, and queues the next day's: on a 1st, the
// month's billing first, as bill books it, then each anniversary segment's
// customers due that day and its sign-ups, then the open invoices due at or
// before it, in the open list's order, then the last_working_day lines on
// their day. A batch that booked anything gives one billing notice.
func (g *Game) batch(t int64) {
	var m *books.Month
	if g.books.BillingDue(t) {
		in := g.month()
		m = &in
	}
	r, booked := g.books.Batch(t, m, g.market.anniversaryBills(g.clock.Instant(t)), g.market.paid)
	if !booked {
		return
	}
	g.billed(r.Revenue, &r.Payments, r.Charges, r.Expenses, r.Balance)
	g.books.AddCash(r.Failures)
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
	r := g.hardware.Reads()
	if !r.HasHardware() {
		return nil
	}
	var fees []ledger.ComingFee
	for i := range r.PartCount() {
		fee, ok := g.PartFee(i)
		if !ok {
			continue
		}
		fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: r.PartID(i),
			Label: r.PartModelLabel(i) + ", " + g.sc.Hardware.Sites[r.PartAt(i)].Label, Amount: fee}})
	}
	if subscribed {
		for _, l := range r.ComingLines() {
			// Its part has no id until the provider installs it: the row's
			// subject is its site.
			fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: g.sc.Hardware.Sites[l.Site].ID,
				Label: l.Label + ", " + g.sc.Hardware.Sites[l.Site].Label, Amount: l.Fee}, From: l.At})
		}
	}
	for _, b := range g.sc.Architecture.Boxes {
		if b.Hardware == nil || b.Hardware.Support == "" {
			continue
		}
		m, _ := r.ModelIndex(b.Hardware.Support)
		label, price := r.Views().ModelLabelPrice(m)
		fees = append(fees, ledger.ComingFee{ServiceFee: ledger.ServiceFee{Subject: b.ID, Label: label + ", " + b.Label, Amount: price}})
	}
	return fees
}

// bookOutside books one entry outside a batch at the tick being processed
// (a refund, an offer's payment) and runs the cash checks at once.
func (g *Game) bookOutside(kind ledger.EntryKind, subject, description string, amount money.Amount) ledger.Entry {
	return g.books.BookOutside(g.tick, kind, subject, description, amount)
}

// flowPhase runs the flow for tick t (specification_flow_call_classes_from_journeys):
// one call to the flow with every active segment's journeys and each
// running push's, laid out by the run phase, each box's
// backlog carried from the previous tick's output, the classes marked
// first when their inputs moved, the minute integrals advanced, and every
// box with no site metered at the size it is billed at, whatever its state
// (the ledger meters no box on a site). A box whose memory passed its RAM
// is killed: restarting from the next tick.
func (g *Game) flowPhase(t int64) error {
	now := g.clock.Instant(t)
	g.traffic.SetTick(t)
	g.market.pushArrivals(t, &g.traffic)
	first := true
	for i := range g.market.segments {
		s := &g.market.segments[i]
		if !s.active {
			continue
		}
		s.activity = s.ActivityAt(now)
		if first {
			// The flow copies one activity into its outputs; each segment's
			// own is read from the segment.
			g.traffic.SetActivity(s.activity)
			first = false
		}
		for k := range s.journeys {
			g.demand(s, k, float64(s.people())*s.journeys[k].rate*s.activity)
		}
	}
	g.workloadArrivals(now)
	g.askTransfers()
	for b := range g.fleet.Count() {
		fb := g.traffic.BoxIn(b)
		if fb == nil {
			continue
		}
		z, spec := g.fleet.CurrentSize(b), g.fleet.BoxSpec(b)
		*fb = flow.Box{
			Serves:         g.boxlife.FlowServes(b),
			VCPUs:          int(z.VCPU),
			RAM:            float64(z.RAMMB),
			BaseMem:        float64(spec.BaseMemMB),
			MemPerInFlight: float64(spec.MemPerInflightMB),
			MaxQueue:       float64(spec.MaxQueue),
			Backlog:        g.fleet.Backlog(b),
		}
		g.disk.Input(b, fb)
	}
	if err := g.traffic.Run(); err != nil {
		return err
	}
	for b := range g.fleet.Count() {
		if o := g.traffic.BoxOut(b); o != nil {
			g.fleet.SetBacklog(b, o.Backlog)
			g.disk.KeepIO(b, o)
			if o.OOM {
				g.oom(b, t)
				g.hardware.TouchKnown()
			}
		}
	}
	g.disk.AddWrites(g.traffic.Outputs())
	if err := g.moveTransfers(t); err != nil {
		return err
	}
	g.monitoring.flowRan = true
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
	if err := g.addMinute(t); err != nil {
		return err
	}
	if err := g.market.addPushMinute(t, &g.traffic); err != nil {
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
	for i := range g.market.segments {
		s := &g.market.segments[i]
		if !s.active {
			continue
		}
		s.asum += s.activity
		for k := range s.journeys {
			j := &s.journeys[k]
			j.addJourneyMinute(g.traffic.Result(j.tree))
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
func (g *Game) minutePhase(t int64) error {
	if err := g.segmentsMinute(t); err != nil {
		return err
	}
	g.expireCopies(t)
	if err := g.closeSegments(t); err != nil {
		return err
	}
	if err := g.disk.GrowData(t); err != nil {
		return err
	}
	g.fleet.Sample()
	g.hardware.MarkUnseen(&g.boxlife)
	g.monitoring.minuteRan = true
	g.market.recordMinute()
	g.workloadsMinute()
	g.evaluateConditionals(t)
	g.market.resetMinute()
	g.fleet.ClearMinutes()
	g.market.resetPushMinute()
	return nil
}

// dailyBatchSection is the daily batch's optional state section: the tick
// of the next batch, present only in a scenario with day-level cash
// (specification_daily_batch_queue_entry).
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

// anniversarySection is the anniversary segments' optional state section:
// per such segment, in scenario order, its pending sign-ups and then its
// billing-day groups, a fixed array, present only in a scenario with an
// anniversary segment.
var anniversarySection = &optionalSection{
	name:    "anniversary",
	present: (*scenario.Scenario).Anniversary,
	encode:  func(g *Game, e *encoder) { g.market.encodeAnniversary(e) },
	decode:  func(g *Game, d *decoder) { g.market.decodeAnniversary(d) },
}

func (m *market) encodeAnniversary(e *encoder) {
	for i := range m.segments {
		if gr := m.segments[i].groups; gr != nil {
			e.Int(gr.Pending)
			for _, c := range gr.Days {
				e.Int(c)
			}
		}
	}
}

func (m *market) decodeAnniversary(d *decoder) {
	for i := range m.segments {
		s := &m.segments[i]
		if s.groups == nil {
			continue
		}
		s.groups.Pending = d.Int()
		for k := range s.groups.Days {
			s.groups.Days[k] = d.Int()
		}
		if d.Err() != nil {
			return
		}
		negative := s.groups.Pending < 0
		for _, c := range s.groups.Days {
			negative = negative || c < 0
		}
		if negative || s.groups.Customers() != s.Customers {
			d.Fail("segment %s: billing-day groups holding %d customers, not its %d", s.ID, s.groups.Customers(), s.Customers)
		}
	}
}
