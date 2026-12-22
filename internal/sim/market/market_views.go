package market

// The market's read-only views (spec D636, D643): one value view per inner
// type, and the View that embeds them. A view hides its pointer, has no pointer
// result and no writing method; the coordinator reads the market through them.
// A value view is its type's owner's, so it reads the type's state apart from
// the coordinator's reach.
//

import (
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// View is the market's read-only view (spec D643): the value views, embedded,
// so that their reads are its own, and the getters of each. The front has no
// getter of a view: ViewOf gives the one View.
// @spec-link [[specification_sim_market_api]]
// @spec-link [[specification_sim_package_views]]
type View struct {
	signalsView
	segmentsView
	accountsView
	pushesView
	offersView
}

// The value views' embedded names: unexported, an exported one would be an
// exported field.
// @spec-link [[specification_sim_package_views]]
type (
	signalsView  = SignalsView
	segmentsView = SegmentsView
	accountsView = AccountsView
	pushesView   = PushesView
	offersView   = OffersView
)

// ViewOf gives the market's view.
// @spec-link [[specification_sim_market_api]]
func ViewOf(m *Market) View {
	return View{
		SignalsView{&m.sig}, SegmentsView{&m.segs}, AccountsView{&m.acc}, PushesView{&m.psh, &m.segs},
		OffersView{&m.ofr},
	}
}

// Signals is the signals' view.
func (v View) Signals() SignalsView { return v.signalsView }

// Segments is the segments' view.
func (v View) Segments() SegmentsView { return v.segmentsView }

// Accounts is the accounts' view.
func (v View) Accounts() AccountsView { return v.accountsView }

// Pushes is the pushes' view.
func (v View) Pushes() PushesView { return v.pushesView }

// Offers is the offers' view.
func (v View) Offers() OffersView { return v.offersView }

// SignalsView reads the signals.
type SignalsView struct{ sg *signals }

// TicketsLastHour is segment i's support tickets of the last hour.
func (v SignalsView) TicketsLastHour(i int) int64 { return v.sg.ticketsLastHour(i) }

// SocialLastHour is the company's mentions of the last hour.
func (v SignalsView) SocialLastHour() int64 { return v.sg.socialLastHour() }

// SegmentsView reads the segments.
type SegmentsView struct{ ss *segments }

// Len is the number of segments.
func (v SegmentsView) Len() int { return v.ss.Len() }

// Seg is segment i's view.
func (v SegmentsView) Seg(i int) SegView { return SegView{&v.ss.list[i]} }

// Index is the index of the segment with the id.
func (v SegmentsView) Index(id string) (int, bool) { return v.ss.indexOf(id) }

// Reputation is the company's reputation.
func (v SegmentsView) Reputation() float64 { return v.ss.reputationLevel() }

// Customers is the customers of every segment.
func (v SegmentsView) Customers() int64 { return v.ss.customers() }

// MeterOrder is the boxes in the order the segments' journeys first reach
// them, then the others in scenario order.
func (v SegmentsView) MeterOrder(boxes int) []int { return v.ss.meterOrder(boxes) }

// MonthlyBills is what each segment billed on the 1st pays.
func (v SegmentsView) MonthlyBills() []ledger.SegmentBill { return v.ss.monthlyBills() }

// MinuteApdex is segment i's last minute's Apdex as it felt it.
func (v SegmentsView) MinuteApdex(i int) (float64, bool) { return v.ss.minuteApdex(i) }

// TickResponse is segment i's last tick's requests and their response time,
// read from tr.
func (v SegmentsView) TickResponse(i int, tr *traffic.Traffic) (weighted, arrivals float64) {
	return v.ss.tickResponse(i, tr)
}

// SegView reads one segment.
type SegView struct{ s *segment }

// ID is the segment's id.
func (v SegView) ID() string { return v.s.ID }

// State is the segment's customers' state, as a copy.
func (v SegView) State() customers.State { return v.s.State }

// Active reports whether the segment is active.
func (v SegView) Active() bool { return v.s.active }

// AtStart is the scenario's active flag.
func (v SegView) AtStart() bool { return v.s.activeAtStart }

// Mix reports a journey_mix segment.
func (v SegView) Mix() bool { return v.s.mix }

// Spec is the segment's kind's spec.
func (v SegView) Spec() registry.SegmentSpec { return v.s.spec }

// Activity is the last tick's activity.
func (v SegView) Activity() float64 { return v.s.activity }

// BadMinutes is the customer-minutes of bad service.
func (v SegView) BadMinutes() float64 { return v.s.badMinutes }

// HasGroups tells whether the segment is billed on each customer's
// anniversary, its customers held by billing day.
func (v SegView) HasGroups() bool { return v.s.groups != nil }

// Groups is an anniversary segment's customers by billing day, a copy; the
// zero value for a segment billed on the 1st.
func (v SegView) Groups() ledger.Groups {
	g := v.s.groups
	if g == nil {
		return ledger.Groups{}
	}
	return ledger.Groups{Yearly: g.Yearly, Pending: g.Pending, Days: slices.Clone(g.Days)}
}

// Plan is an anniversary segment's plan.
func (v SegView) Plan() registry.AnniversaryPlan { return v.s.plan }

// IsContract reports a contract segment.
func (v SegView) IsContract() bool { return v.s.isContract }

// WonPush is the customers marketing pushes won, a part of Won.
func (v SegView) WonPush() int64 { return v.s.wonPush }

// WonOffer is the customers offers brought, a part of Won.
func (v SegView) WonOffer() int64 { return v.s.wonOffer }

// MRR is the segment's monthly recurring revenue.
func (v SegView) MRR() money.Amount { return v.s.mrr() }

// MonthlyValue is the segment's monthly value of a customer.
func (v SegView) MonthlyValue() money.Amount { return v.s.monthlyValue() }

// People is who makes the segment's traffic.
func (v SegView) People() int64 { return v.s.people() }

// CallsBox tells whether a step of one of the segment's journeys calls box.
func (v SegView) CallsBox(box int) bool { return v.s.callsBox(box) }

// JourneyCount is the number of journeys.
func (v SegView) JourneyCount() int { return len(v.s.journeys) }

// Journey is journey k's view.
func (v SegView) Journey(k int) JourneyView { return JourneyView{&v.s.journeys[k]} }

// JourneyView reads one journey.
type JourneyView struct{ j *journey }

// ID is the journey's id, empty for a request_response segment's one.
func (v JourneyView) ID() string { return v.j.id }

// Weight is the journey's weight in its segment's feeling.
func (v JourneyView) Weight() float64 { return v.j.weight }

// PathLen is the number of steps of the journey's path.
func (v JourneyView) PathLen() int { return len(v.j.path) }

// Step is step i of the journey's path, one step per call, i below PathLen.
func (v JourneyView) Step(i int) traffic.PathStep { return v.j.path[i] }

// Tree is the journey's call tree's handle in the flow's plan.
func (v JourneyView) Tree() traffic.Handle { return v.j.tree }

// Requires is the index of the journey it requires, −1 for none.
func (v JourneyView) Requires() int { return v.j.requires }

// Last is what the last minute left of the journey's integrals.
func (v JourneyView) Last() JourneyMinute { return v.j.last }

// AccountsView reads the accounts.
type AccountsView struct{ acs *accounts }

// Receivables is the open invoices, in the open list's order.
func (v AccountsView) Receivables() []Receivable { return v.acs.receivables() }

// AccountOutcomes lists every contract account's outcome, segments in
// scenario order, accounts in list order.
func (v AccountsView) AccountOutcomes() []AccountOutcome { return v.acs.outcomes() }

// DecidedAt reports whether the account's renewal was decided this tick.
func (v AccountsView) DecidedAt(seg, acc int) bool { return v.acs.decidedAt(seg, acc) }

// AppendDecided appends the renewals decided this tick to dst.
func (v AccountsView) AppendDecided(dst []registry.ObjectiveRenewal) []registry.ObjectiveRenewal {
	return v.acs.appendDecided(dst)
}

// Start is contract segment i's customers and MRR at the start.
func (v AccountsView) Start(i int) (int64, money.Amount) { return v.acs.start(i) }

// AccountIndex is the indexes of the account with the id in the segment.
func (v AccountsView) AccountIndex(segment, account string) (seg, acc int, ok bool) {
	return v.acs.accountIndex(segment, account)
}

// AccountLabel is account k of segment i's label.
func (v AccountsView) AccountLabel(i, k int) string { return v.acs.accountLabel(i, k) }

// Unissued adds to open the invoices contract segment i has yet to issue.
func (v AccountsView) Unissued(i int, open *ledger.Open) { v.acs.unissued(i, open) }

// Paid is who an open invoice is paid by.
func (v AccountsView) Paid(inv ledger.Invoice) ledger.InvoicePaid { return v.acs.paid(inv) }

// Statuses are contract segment i's accounts, in list order.
func (v AccountsView) Statuses(i int) []AccountStatus { return v.acs.statuses(i) }

// ContractDueAt reports whether the contract step is due at tick t.
func (v AccountsView) ContractDueAt(t int64) bool { return v.acs.contractDueAt(t) }

// PushesView reads the pushes.
type PushesView struct {
	ps   *pushes
	segs *segments
}

// PushCount is the number of pushes running.
func (v PushesView) PushCount() int { return len(v.ps.list) }

// PushAt is running push k's view.
func (v PushesView) PushAt(k int) PushView { return PushView{&v.ps.list[k], v.segs} }

// ObjectivePushes are the counted pushes' prospects not won, by event id.
func (v PushesView) ObjectivePushes() []registry.ObjectivePush { return v.ps.objectivePushes() }

// DueAnnouncements tells add, for each announcement due at tick t, the
// event's index and the occurrence's.
func (v PushesView) DueAnnouncements(t int64, add func(event, occurrence int64)) {
	v.ps.dueAnnouncements(t, add)
}

// PushView reads one running push.
type PushView struct {
	p    *push
	segs *segments
}

// Segment is the index of the push's segment.
func (v PushView) Segment() int { return v.p.segment }

// Tree is the handle of the push's copy of its segment's journey k.
func (v PushView) Tree(k int) handle { return v.p.trees[k] }

// JourneyCount is the number of the push's segment's journeys.
func (v PushView) JourneyCount() int { return len(v.p.journeys(v.segs)) }

// Journey is the push's segment's journey k.
func (v PushView) Journey(k int) JourneyView { return JourneyView{&v.p.journeys(v.segs)[k]} }

// OfferInfo is one offer that has opened, as the views read it, the effects'
// sentences apart.
type OfferInfo struct {
	ID           string
	Category     string
	Title        string
	Offer        string // the terms, in words
	Requirements string // empty for none
	Opened       time.Time
	Deadline     time.Time
	Status       OfferStatus
	Answered     time.Time // zero while open
	OpenedTick   int64
}

// OffersView reads the offers.
type OffersView struct{ of *offers }

// OfferCount is the number of offers that have opened.
func (v OffersView) OfferCount() int { return v.of.count() }

// OfferOpenedSince reports whether an offer opened at or after tick since.
func (v OffersView) OfferOpenedSince(since int64) bool { return v.of.openedSince(since) }

// OpenedThisTick says whether an offer opened in the tick being processed.
func (v OffersView) OpenedThisTick() bool { return v.of.openedThisTick() }

// Infos lists every offer that has opened, in opening order.
func (v OffersView) Infos() []OfferInfo { return v.of.infos() }

// Terms are a copy of offer k's terms.
func (v OffersView) Terms(k int) registry.Offer { return v.of.termsOf(k).Clone() }

// ID is offer k's id.
func (v OffersView) ID(k int) string { return v.of.idOf(k) }

// AnsweredAt is the tick offer k was answered at.
func (v OffersView) AnsweredAt(k int) int64 { return v.of.answeredAt(k) }

// EventOf is the index of offer k's event.
func (v OffersView) EventOf(k int) int { return v.of.eventOf(k) }

// ByRank is the accepted offers' indexes, in acceptance order.
func (v OffersView) ByRank() []int { return v.of.byRank() }

// OpenIndex is the index of the open offer of the event with the id.
func (v OffersView) OpenIndex(id string) (int, bool) { return v.of.openIndex(id) }

// SegmentByID is the index of the segment with the id.
func (v OffersView) SegmentByID(id string) int { return v.of.segmentByID(id) }

// OfferPush is the push effect i of offer k: its segment, its terms, its
// delay.
func (v OffersView) OfferPush(k, i int) (seg int, p registry.Push, delay time.Duration, ok bool) {
	return v.of.offerPush(k, i)
}

// DueOfferPushes tells add, for each delayed push accepted offers start at
// tick t, the offer's index and the effect's.
func (v OffersView) DueOfferPushes(t int64, add func(offer, effect int64)) {
	v.of.dueOfferPushes(t, add)
}
