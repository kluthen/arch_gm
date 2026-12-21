package sim

// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[specification_flow_call_classes_from_journeys]]
// @spec-link [[specification_segment_minute_integrals]]
// @spec-link [[rule_segment_minute_order]]
// @spec-link [[rule_segment_feels_weighted_journeys]]
// @spec-link [[rule_inactive_segment]]
// @spec-link [[req_segments_and_journeys]]
// @spec-link [[rule_reputation]]
// @spec-link [[module_customer_segment]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// journey is one of a segment's journeys: what it asks of the boxes, its
// minute integrals, and what the last tick and the last minute left of it.
type journey struct {
	id      string // empty for a request_response segment's one journey
	weight  float64
	rate    float64 // requests per customer per second
	apdexT  float64 // seconds
	timeout float64 // seconds
	path    []pathStep

	// The minute integrals, unweighted, over the ticks it had arrivals:
	// Σ λ_j, Σ λ_j · X_j, Σ λ_j · err_j. State.
	e, xe, errE float64

	// tree is its call tree's handle in the flow's plan (traffic.go),
	// which holds its place in the input, its gate's success and its back
	// edges' values.
	tree handle
	// last is what the last minute's end left of its integrals.
	last journeyMinute

	// The gates (gates.go): requires is the index of the journey it
	// requires, −1 for none; blocked is its requests blocked in the
	// current minute, Σ β_j, state; beta is the tick's β_j, an output.
	requires      int
	blocked, beta float64
}

// journeyMinute is a journey's last minute: whether it had traffic, and
// then its Apdex and error rate. An output, not state, and a plain record
// the reads hand out.
//
// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]
type journeyMinute struct {
	Traffic   bool
	Apdex     float64
	ErrorRate float64
	// E and Xe are the minute's integrals, which the validator's
	// per-segment figures weigh (SegmentMinuteApdex).
	E, Xe float64
	// Blocked is the minute's blocked requests, Σ β_j, behind .blocked.
	Blocked float64
}

// segment is one customer segment.
type segment struct {
	*customers.Segment
	spec registry.SegmentSpec
	// active is false for a segment declared active: false until it is
	// activated: it has no customers, no call class and no minute.
	active bool
	// activeAtStart is the scenario's active flag.
	activeAtStart bool
	// mix is a journey_mix segment's: its journeys have their own
	// observables.
	mix      bool
	journeys []journey // in file order
	adequacy float64
	// asum is Σ A_s(t) over the minute's ticks, the minute integral of
	// its own activity; activity is the last tick's A_s(t), an output.
	asum     float64
	activity float64
	// badMinutes is the customer-minutes of bad service: per minute whose
	// Apdex was below adequacy, the customers active in it.
	badMinutes float64
	// groups hold an anniversary segment's customers by billing day, paying
	// per plan; nil for a segment billed on the 1st.
	groups *ledger.Groups
	plan   registry.AnniversaryPlan
	// isContract is set for a contract segment, whose customers are
	// accounts (the accounts' type holds them); users and contractMRR are
	// the active accounts' figures, handed by the accounts whenever an
	// account's status changes or one joins.
	isContract  bool
	users       int64
	contractMRR money.Amount
	// wonPush is the customers won from marketing pushes, a part of Won.
	wonPush int64
	// wonOffer is the customers offers brought, a part of Won: an activated
	// segment's initial customers, an account an offer brought once its
	// term has started. Derived from the offers and the accounts, never
	// encoded.
	wonOffer int64
}

// segments is the market's segments: each one's state, its activity, its
// journeys and its minute's satisfaction, churn and acquisition, and the
// company's reputation. It holds no game: what it reads is handed to it
// when the game is built.
type segments struct {
	list []segment
	// reputation is the company's reputation (MS v0.3 §7.4), kept in every
	// game; only bass segments read it.
	reputation *customers.Reputation

	// Its ports, handed once and never encoded: the scenario and the
	// registries, read only; the clock, a copy; the notice outbox.
	sc          *scenario.Scenario
	set         *registry.Set
	clock       clock
	out         *noticeOutbox
	pushNotices bool
}

// open hands the segments their ports, pushNotices saying the scenario can
// start a push, so customers_won gives its source.
func (ss *segments) open(sc *scenario.Scenario, set *registry.Set, c clock, out *noticeOutbox, pushNotices bool) {
	ss.sc, ss.set, ss.clock, ss.out, ss.pushNotices = sc, set, c, out, pushNotices
}

// Len is the number of segments.
func (ss *segments) Len() int { return len(ss.list) }

// seg is segment i.
func (ss *segments) seg(i int) *segment { return &ss.list[i] }

// indexOf is the index of the segment with the id.
func (ss *segments) indexOf(id string) (int, bool) {
	for i := range ss.list {
		if ss.list[i].ID == id {
			return i, true
		}
	}
	return 0, false
}

// The segment's reads: the private fields, for whoever reads them.

// Active reports a segment's flag.
func (s *segment) Active() bool { return s.active }

// AtStart is the scenario's active flag.
func (s *segment) AtStart() bool { return s.activeAtStart }

// Mix reports a journey_mix segment.
func (s *segment) Mix() bool { return s.mix }

// Journeys are the segment's journeys, in file order.
func (s *segment) Journeys() []journey { return s.journeys }

// Spec is the kind's figures of the segment.
func (s *segment) Spec() registry.SegmentSpec { return s.spec }

// Activity is the last tick's A_s(t).
func (s *segment) Activity() float64 { return s.activity }

// BadMinutes are the customer-minutes of bad service.
func (s *segment) BadMinutes() float64 { return s.badMinutes }

// Groups are an anniversary segment's billing-day groups, nil for any
// other.
func (s *segment) Groups() *ledger.Groups { return s.groups }

// Plan is an anniversary segment's plan.
func (s *segment) Plan() registry.AnniversaryPlan { return s.plan }

// IsContract reports a contract segment.
func (s *segment) IsContract() bool { return s.isContract }

// WonPush are the customers won from marketing pushes.
func (s *segment) WonPush() int64 { return s.wonPush }

// WonOffer are the customers offers brought.
func (s *segment) WonOffer() int64 { return s.wonOffer }

// The journey's reads.

// ID is the journey's id, empty for a request_response segment's.
func (j *journey) ID() string { return j.id }

// Weight is w_j.
func (j *journey) Weight() float64 { return j.weight }

// Path is the journey's call steps.
func (j *journey) Path() []pathStep { return j.path }

// Tree is the journey's call tree's handle.
func (j *journey) Tree() handle { return j.tree }

// Requires is the index of the journey it requires, −1 for none.
func (j *journey) Requires() int { return j.requires }

// Last is what the last minute's end left of the journey.
func (j *journey) Last() journeyMinute { return j.last }

// ApdexT is the journey's Apdex threshold, in seconds.
func (j *journey) ApdexT() float64 { return j.apdexT }

// Timeout is the journey's timeout, in seconds.
func (j *journey) Timeout() float64 { return j.timeout }

// monthlyValue is what one of the segment's customers counts in the MRR:
// its monthly price, or an annual plan's price / 12, rounded down.
func (s *segment) monthlyValue() money.Amount {
	if s.groups != nil {
		return s.plan.MonthlyValue
	}
	return s.spec.PricePerMonth
}

// people is who makes a segment's traffic: a contract segment's users, the
// customers of any other.
func (s *segment) people() int64 {
	if s.isContract {
		return s.users
	}
	return s.Customers
}

// mrr is the segment's monthly recurring revenue: a contract segment's
// accounts', each other customer's monthly value.
func (s *segment) mrr() money.Amount {
	if s.isContract {
		return s.contractMRR
	}
	return money.Amount(s.Customers) * s.monthlyValue()
}

// callsBox tells whether a step of one of segment s's journeys calls box.
func (s *segment) callsBox(box int) bool {
	return slices.ContainsFunc(s.journeys, func(j journey) bool {
		return slices.ContainsFunc(j.path, func(st pathStep) bool { return st.Box == box })
	})
}

// treesOn tells traffic whether segment s's trees are laid out: while it is
// active.
func (s *segment) treesOn(tr *traffic.Traffic) {
	for k := range s.journeys {
		tr.SetOn(s.journeys[k].tree, s.active)
	}
}

// minuteInputs is the segment's minute as it felt it: E_s = Σ_j w_j · E_j,
// XE_s = Σ_j w_j · XE_j, and its own Asum_s. With one journey of weight 1
// these are the single journey's sums, bit for bit.
func (s *segment) minuteInputs() customers.MinuteInputs {
	in := customers.MinuteInputs{Asum: s.asum}
	for k := range s.journeys {
		j := &s.journeys[k]
		in.E += j.weight * j.e
		in.XE += j.weight * j.xe
	}
	return in
}

// contractBuild is what building the segments leaves for the accounts: a
// contract segment's index, kind and parameters.
type contractBuild struct {
	seg     int
	id      string
	kind    registry.AccountKind
	params  registry.Block
	renewal customers.Renewal
}

// build builds the segments in scenario order, each with its trait models
// and its journeys, on the boxes boxIndex finds. A segment declared
// active: false starts with no customers: it has them once activated. It
// returns each segment's delay lines (nil under signals none), for the
// signals, and each contract segment's accounts to build, for the
// accounts.
func (ss *segments) build(boxIndex func(id string) (int, bool)) (lines []*customers.Signals, contracts []contractBuild, err error) {
	if n := len(ss.sc.Customers.Segments); n < 1 || n > scenario.MaxSegments {
		return nil, nil, fmt.Errorf("sim: %d segments: this engine plays 1 to %d", n, scenario.MaxSegments)
	}
	for _, sg := range ss.sc.Customers.Segments {
		seg, line, cb, err := ss.buildSegment(sg, boxIndex)
		if err != nil {
			return nil, nil, err
		}
		if cb != nil {
			cb.seg = len(ss.list)
			contracts = append(contracts, *cb)
		}
		lines = append(lines, line)
		ss.list = append(ss.list, seg)
	}
	return lines, contracts, nil
}

// buildSegment builds one segment of the scenario.
func (ss *segments) buildSegment(sg scenario.Segment, boxIndex func(id string) (int, bool)) (seg segment, line *customers.Signals, cb *contractBuild, err error) {
	kind, err := ss.set.SegmentKinds.Lookup(sg.Kind)
	if err != nil {
		return segment{}, nil, nil, fmt.Errorf("sim: segment %s: %w", sg.ID, err)
	}
	seg = segment{spec: kind.Impl.Segment(sg.Params), active: sg.Active}
	var models customers.Models
	var journeys []registry.Journey
	var anniversary bool
	var renewal customers.Renewal
	accounts, isContract := kind.Impl.(registry.AccountKind)
	if isContract {
		// Accounts leave only at renewal and join only through offers.
		models.Churn, models.Acquisition = customers.NoChurn{}, customers.NoAcquisition{}
	}
	for _, tr := range sg.Traits {
		e, err := ss.set.TraitModel(sg.Kind, tr.Trait, tr.Model)
		if err != nil {
			return segment{}, nil, nil, fmt.Errorf("sim: segment %s: %w", sg.ID, err)
		}
		switch impl := e.Impl.(type) {
		case registry.ActivityModel:
			models.Activity = impl.Activity(tr.Params)
		case registry.JourneyModel:
			journeys = impl.Journeys(tr.Params)
			seg.mix = tr.Model == modelJourneyMix
		case registry.SatisfactionModel:
			models.Satisfaction, seg.adequacy = impl.Satisfaction(tr.Params)
		case registry.ChurnModel:
			models.Churn = impl.Churn(tr.Params)
		case registry.AcquisitionModel:
			models.Acquisition = impl.Acquisition(tr.Params)
		case registry.AnniversaryModel:
			seg.plan, anniversary = impl.Anniversary(tr.Params, seg.spec.PricePerMonth), true
		case registry.BillingModel:
			// the monthly calendar is the ledger's
		case registry.DelayedSignalsModel:
			line = customers.NewSignals(impl.DelayedSignals(tr.Params))
		case registry.RenewalModel:
			renewal = impl.Renewal(tr.Params)
		case registry.SignalsModel:
			// none raises nothing
		default:
			return segment{}, nil, nil, fmt.Errorf("sim: segment %s: trait model %q implements no trait interface", sg.ID, tr.Model)
		}
	}
	if models.Activity == nil || models.Satisfaction == nil || models.Churn == nil || models.Acquisition == nil || journeys == nil ||
		isContract != (renewal != nil) {
		return segment{}, nil, nil, fmt.Errorf("sim: segment %s: a trait without a model", sg.ID)
	}
	if err := buildJourneys(&seg, sg.ID, journeys, boxIndex); err != nil {
		return segment{}, nil, nil, err
	}
	initial := seg.spec.InitialCustomers
	if !seg.active {
		initial = 0
	}
	seg.Segment = customers.New(sg.ID, initial, seg.spec.UTCOffset, models)
	seg.activeAtStart = seg.active
	if anniversary {
		seg.groups = ledger.NewGroups(seg.plan.Yearly, ss.sc.Start, initial)
	}
	if isContract {
		seg.isContract = true
		cb = &contractBuild{id: sg.ID, kind: accounts, params: sg.Params, renewal: renewal}
	}
	return seg, line, cb, nil
}

// setFigures hands segment i a contract segment's figures, from its
// accounts: its customers, its users and its MRR.
func (ss *segments) setFigures(i int, customers, users int64, mrr money.Amount) {
	s := &ss.list[i]
	s.Customers, s.users, s.contractMRR = customers, users, mrr
}

// addWonOffer counts n more customers an offer brought to segment i.
func (ss *segments) addWonOffer(i int, n int64) { ss.list[i].wonOffer += n }

// setWonOffer sets the customers offers brought to segment i, derived from
// the offers and the accounts when a state is read.
func (ss *segments) setWonOffer(i int, n int64) { ss.list[i].wonOffer = n }

// activate makes segment i active at tick, offer k's effect, the segment
// telling tr its trees are on: a contract segment's accounts start their
// first terms, the accounts' part; any other segment's initial customers
// join at once, counted in won and won_offer, billing as customers present
// at the start do, an anniversary segment's billing days spread from the
// activation's date.
func (ss *segments) activate(i int, tick int64, tr *traffic.Traffic) {
	s := &ss.list[i]
	s.active = true
	s.treesOn(tr)
	if s.isContract {
		return
	}
	n := s.spec.InitialCustomers
	s.Customers = n
	s.Won += n
	s.wonOffer += n
	if s.groups != nil {
		s.groups = ledger.NewGroups(s.plan.Yearly, ss.clock.Instant(tick), n)
	}
}

// Adequacy is the Apdex below which the segment's customers are unhappy.
func (s *segment) Adequacy() float64 { return s.adequacy }

// minuteApdex is segment i's last minute's Apdex as it felt it, XE_s / E_s
// (MS v0.3 §6.4); false for a minute without traffic and for a segment not
// active.
func (ss *segments) minuteApdex(i int) (float64, bool) {
	s := &ss.list[i]
	if !s.active {
		return 0, false
	}
	in := customers.MinuteInputs{}
	for k := range s.journeys {
		j := &s.journeys[k]
		in.E += j.weight * j.last.E
		in.XE += j.weight * j.last.Xe
	}
	if !in.HasTraffic() {
		return 0, false
	}
	return in.Apdex(), true
}

// tickResponse is segment i's last tick's requests and their response time
// summed over its journeys, each weighted by its arrivals: Σ arrivals ·
// response time and Σ arrivals, read from tr.
func (ss *segments) tickResponse(i int, tr *traffic.Traffic) (weighted, arrivals float64) {
	js := ss.list[i].journeys
	for k := range js {
		out := tr.Result(js[k].tree)
		if out == nil {
			continue
		}
		if out.Arrivals > 0 {
			weighted += out.RTot * out.Arrivals
			arrivals += out.Arrivals
		}
	}
	return weighted, arrivals
}

// eachJourney calls f for every journey of every segment, in scenario then
// file order, with its segment's index and its own.
func (ss *segments) eachJourney(f func(seg, k int, j *journey)) {
	for i := range ss.list {
		for k := range ss.list[i].journeys {
			f(i, k, &ss.list[i].journeys[k])
		}
	}
}

// addPushWon adds the customers a marketing push won to segment i: its
// customers and its won, the push's part, and an anniversary segment's
// sign-ups.
func (ss *segments) addPushWon(i int, won int64) {
	s := &ss.list[i]
	s.Customers += won
	s.Won += won
	s.wonPush += won
	if s.groups != nil {
		s.groups.Join(won)
	}
}

// setWonPush sets segment i's customers won from marketing pushes, in a
// state being read.
func (ss *segments) setWonPush(i int, n int64) { ss.list[i].wonPush = n }

// Rate is the journey's requests per customer per second.
func (j *journey) Rate() float64 { return j.rate }

// customers is the customers of every segment.
func (ss *segments) customers() int64 {
	var n int64
	for i := range ss.list {
		n += ss.list[i].Customers
	}
	return n
}
