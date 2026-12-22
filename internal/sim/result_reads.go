package sim

// The result's and the validator's joins (spec D644): the end-of-game result
// and what the validator reads of a run; never made per tick.
//
// @spec-link [[specification_sim_package_views]]
// @spec-link [[rule_validator_customer_warnings]]
// @spec-link [[module_simulation]]

import (
	"crypto/sha256"
	"math"
	"slices"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// resultReads are the joins of validate and of the end's result. It writes no
// state and hands none out (the view rule, owners.txt). Its pointers reach
// into the game's subsystems and own fields, never the game itself.
// @spec-link [[specification_sim_join_reads]]
type resultReads struct {
	sc       *scenario.Scenario
	clock    *clock
	tick     *int64 // the game's
	status   *status
	failures *[]Failure // the final tick's
	optional *[]*optionalSection
	reads    *validatorReads

	fleet      *boxes.Fleet
	hardware   *site.Hardware
	books      *books.Books
	save       *market.Market // its save parts
	monitoring *monitoring.Monitoring
	traffic    *traffic.Traffic
	workloads  *workloads.Workloads

	market     market.View
	site       site.View
	durability durability.View
	objectives objectiveReads
}

// newResultReads are a game's result's and validator's joins, handed the
// game's own fields and subsystems; the views are of them.
func newResultReads(sc *scenario.Scenario, c *clock, tick *int64, st *status, failures *[]Failure,
	optional *[]*optionalSection, reads *validatorReads, fleet *boxes.Fleet, hardware *site.Hardware, money *books.Books,
	save *market.Market, mon *monitoring.Monitoring, tr *traffic.Traffic, wl *workloads.Workloads, mk market.View,
	siteView site.View, durable durability.View, objectives objectiveReads) resultReads {
	return resultReads{sc: sc, clock: c, tick: tick, status: st, failures: failures, optional: optional, reads: reads,
		fleet: fleet, hardware: hardware, books: money, save: save, monitoring: mon, traffic: tr, workloads: wl,
		market: mk, site: siteView, durability: durable, objectives: objectives}
}

// Result gives the end-of-game result once the game has ended; ok is false
// while it runs.
// @spec-link [[rule_end_of_game_result]]
func (v resultReads) Result() (r Result, ok bool) {
	if *v.status != ended {
		return Result{}, false
	}
	r = Result{
		Outcome:  OutcomeWon,
		Reason:   ReasonEnd,
		Failures: append([]Failure(nil), (*v.failures)...),
		End:      v.clock.Instant(*v.tick),
		Cash:     v.books.Ledger().Balance(),
		Unbilled: v.books.Ledger().Unbilled(*v.tick),
	}
	if len((*v.failures)) > 0 {
		r.Outcome, r.Reason = OutcomeLost, (*v.failures)[0].String()
	}
	journal := v.books.Ledger().Journal()
	if v.hardware.HasHardware() {
		totals := journal.HardwareTotals()
		r.Hardware = &totals
	}
	r.RestoreOutcomes = v.durability.RestoreOutcomes()
	if len(r.RestoreOutcomes) == 0 {
		r.RestoreOutcomes = nil
	}
	r.LowestBalance = journal.StartingCash()
	for _, e := range journal.Entries(0) {
		r.LowestBalance = min(r.LowestBalance, e.BalanceAfter)
	}
	r.Objectives = append(r.Objectives, v.objectives.Objectives()...)
	for i := range v.market.Segments().Len() {
		s := v.market.Segments().Seg(i)
		startCustomers, startMRR := s.Spec().InitialCustomers, money.Amount(s.Spec().InitialCustomers)*s.MonthlyValue()
		switch {
		case !s.AtStart():
			// a segment an offer activated had no customers at the start
			startCustomers, startMRR = 0, 0
		case s.IsContract():
			startCustomers, startMRR = v.market.Accounts().Start(i)
		}
		r.Segments = append(r.Segments, SegmentResult{
			ID: s.ID(), CustomersStart: startCustomers, CustomersEnd: s.State().Customers,
			Won: s.State().Won, WonPush: s.WonPush(), WonOffer: s.WonOffer(), LostUnhappy: s.State().LostUnhappy, LostOther: s.State().LostOther,
			NotWon:   math.Round(s.State().NotWon*10) / 10,
			MRRStart: startMRR,
			MRREnd:   s.MRR(),
		})
		r.Omniscient.Segments = append(r.Omniscient.Segments, OmniscientSegment{
			ID: s.ID(), Satisfaction: s.State().Satisfaction, BadServiceCustomerMinutes: s.BadMinutes(),
		})
	}
	return r, true
}

// ServiceFees are the service fees the company pays now, in booking
// order: each line in use but those on shared sites, then each support
// contract. Nil without hardware.
// @spec-link [[rule_hardware_ledger_entry_kinds]]
func (v resultReads) ServiceFees() []ledger.ServiceFee {
	var fees []ledger.ServiceFee
	for _, f := range comingFees(v.sc, v.hardware, false) {
		fees = append(fees, f.ServiceFee)
	}
	return fees
}

// CustomerStateHash is the SHA-256 of the customers' whole state: every
// segment's figures (satisfaction stock, accumulators, customers, won, lost
// and not won), then the customer sections the game has, as the state
// encoding writes them (rule_felt_on_whole_customer_state). Two runs of a
// scenario whose customers' states are bit for bit the same have the same
// hash.
// @spec-link [[rule_felt_on_whole_customer_state]]
func (v resultReads) CustomerStateHash() [sha256.Size]byte {
	var e encoder // the call's own: the hash is read between steps
	v.save.Save().EncodeSegments(&e)
	for _, sec := range *v.optional {
		if i := slices.IndexFunc(customerSections, func(c customerSection) bool { return c.section == sec }); i >= 0 {
			customerSections[i].write(v.save.Save(), &e)
		}
	}
	return sha256.Sum256(e.Bytes())
}

// SegmentMinuteApdex is segment i's last minute's Apdex as it felt it,
// XE_s / E_s (MS v0.3 §6.4); false before a minute has ended, for a minute
// without traffic and for a segment not active.
// @spec-link [[rule_validator_report_per_segment]]
func (v resultReads) SegmentMinuteApdex(i int) (float64, bool) {
	if !v.monitoring.MinuteRan() {
		return 0, false
	}
	return v.market.Segments().MinuteApdex(i)
}

// SegmentTickResponse is segment i's last tick's requests and their
// response time summed over its journeys, each weighted by its arrivals:
// Σ arrivals · response time and Σ arrivals; zeros before a tick has run.
// @spec-link [[rule_validator_report_per_segment]]
func (v resultReads) SegmentTickResponse(i int) (weighted, arrivals float64) {
	if !v.monitoring.FlowRan() {
		return 0, 0
	}
	return v.market.Segments().TickResponse(i, v.traffic)
}

// ClassLoads appends to dst the last tick's flow's call classes' loads, in
// the flow's order; none before a tick has run.
func (v resultReads) ClassLoads(dst []ClassLoad) []ClassLoad {
	if !v.monitoring.FlowRan() {
		return dst
	}
	scen := make([]int, v.fleet.Count()) // each flow box's scenario index
	for b := range v.fleet.Count() {
		if k := v.traffic.BoxIndex(b); k >= 0 {
			scen[k] = b
		}
	}
	add := func(tree int, h handle) {
		cls, out := v.traffic.Classes(h), v.traffic.Result(h)
		if out == nil {
			return
		}
		for k := range cls {
			cl, o := &cls[k], &out.Boxes[k]
			box, _ := v.traffic.BoxInput(scen[cl.Box])
			l := ClassLoad{Tree: tree, Box: scen[cl.Box], Calls: o.Arrivals, IO: o.Arrivals * flow.IODemand(&box, cl)}
			if !box.ObjectStorage {
				m := cl.MemMB
				if m == 0 {
					m = box.MemPerInFlight
				}
				l.CPU, l.Mem = o.Arrivals*cl.CPU, o.Admitted*o.Hold*m
			}
			dst = append(dst, l)
		}
	}
	segs := v.market.Segments()
	first := make([]int, segs.Len()) // each segment's first journey's tree
	tree := 0
	for i := range segs.Len() {
		first[i] = tree
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			add(tree, sv.Journey(k).Tree())
			tree++
		}
	}
	pushes := v.market.Pushes()
	for n := range pushes.PushCount() {
		p := pushes.PushAt(n)
		for k := range p.JourneyCount() {
			add(first[p.Segment()]+k, p.Tree(k))
		}
	}
	for i := range v.workloads.Len() {
		add(tree+i, v.workloads.Workload(i).Tree())
	}
	return dst
}

// BoxLoads appends to dst each box's load in the last tick's flow, in the
// scenario's order of the boxes.
func (v resultReads) BoxLoads(dst []BoxLoad) []BoxLoad {
	for b := range v.fleet.Count() {
		box, in := v.traffic.BoxInput(b)
		o := v.traffic.BoxOut(b)
		if !v.monitoring.FlowRan() || !in || o == nil {
			dst = append(dst, BoxLoad{})
			continue
		}
		l := BoxLoad{Reached: true, IOBusy: min(o.IOUtilisation, 1), IOBacklog: o.IOBacklog}
		if !box.ObjectStorage {
			l.VCPUs, l.RAM = float64(box.VCPUs), box.RAM
		}
		dst = append(dst, l)
	}
	return dst
}

// DrawnFailures are the parts' drawn failures so far, in the order they
// happened; a scripted part_failure is an event, not among them.
func (v resultReads) DrawnFailures() []PartFailure { return slices.Clone(v.reads.failures) }

// failureEffect is the effect of failed part i on its array, its box or
// its site, read from the parts' state just after it failed.
func (v resultReads) failureEffect(i int) FailureEffect {
	r := v.site
	kind := r.PartKind(i)
	switch kind {
	case kindDisk:
		if r.ArrayLost(r.PartAt(i)) {
			return FailureArrayLost
		}
		return FailureArrayDegraded
	case kindUPS:
		return FailureUPSDown
	}
	if r.HasWorkingPeer(i) {
		return FailureNone
	}
	switch kind {
	case kindPSU:
		return FailureBoxDown
	case kindSwitch:
		return FailureSiteUnreachable
	case kindLine:
		return FailureSiteOffline
	}
	return FailureNone
}

// RenewalDraws are the renewals decided so far, in the order decided.
func (v resultReads) RenewalDraws() []RenewalDraw { return slices.Clone(v.reads.renewals) }

// PushWon is the customers the marketing push event at index i, every
// occurrence, has won so far.
func (v resultReads) PushWon(i int) int64 { return v.reads.pushWon[int64(i)] }
