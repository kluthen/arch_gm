package market

// The market's read-only value views (spec D636): one per inner type, which
// the front returns by value. A view hides its pointer, has no pointer result
// and no writing method; the coordinator reads the market through them and
// through the one-line reads of market_reads.go. A view is its type's owner's,
// so it reads the type's state apart from the coordinator's reach.
//
// @spec-link [[specification_sim_market_api]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// Signals is the signals' view.
func (m *Market) Signals() SignalsView { return SignalsView{&m.sig} }

// Segments is the segments' view.
func (m *Market) Segments() SegmentsView { return SegmentsView{&m.segs} }

// Accounts is the accounts' view.
func (m *Market) Accounts() AccountsView { return AccountsView{&m.acc} }

// Pushes is the pushes' view.
func (m *Market) Pushes() PushesView { return PushesView{&m.psh, &m.segs} }

// Offers is the offers' view.
func (m *Market) Offers() OffersView { return OffersView{&m.ofr} }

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

// ReputationLevel is the company's reputation.
func (v SegmentsView) ReputationLevel() float64 { return v.ss.reputationLevel() }

// Customers is the customers of every segment.
func (v SegmentsView) Customers() int64 { return v.ss.customers() }

// MeterOrder is the boxes in the order the segments' journeys first reach
// them, then the others in scenario order.
func (v SegmentsView) MeterOrder(boxes int) []int { return v.ss.meterOrder(boxes) }

// MonthlyBills is what each segment billed on the 1st pays.
func (v SegmentsView) MonthlyBills() []ledger.SegmentBill { return v.ss.monthlyBills() }

// AnniversaryBills is what each anniversary segment's groups pay at the
// instant at.
func (v SegmentsView) AnniversaryBills(at time.Time) []ledger.AnniversaryBill {
	return v.ss.anniversaryBills(at)
}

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

// Groups is an anniversary segment's customers by billing day, nil for a
// segment billed on the 1st.
func (v SegView) Groups() *ledger.Groups { return v.s.groups }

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

// Path is the journey's path, one step per call.
func (v JourneyView) Path() []traffic.PathStep { return v.j.path }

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

// Outcomes lists every contract account's outcome.
func (v AccountsView) Outcomes() []AccountOutcome { return v.acs.outcomes() }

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

// Count is the number of pushes running.
func (v PushesView) Count() int { return len(v.ps.list) }

// Push is running push k's view.
func (v PushesView) Push(k int) PushView { return PushView{&v.ps.list[k], v.segs} }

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

// Count is the number of offers that have opened.
func (v OffersView) Count() int { return v.of.count() }

// OpenedSince reports whether an offer opened at or after tick since.
func (v OffersView) OpenedSince(since int64) bool { return v.of.openedSince(since) }

// OpenedThisTick says whether an offer opened in the tick being processed.
func (v OffersView) OpenedThisTick() bool { return v.of.openedThisTick() }

// Infos lists every offer that has opened, in opening order.
func (v OffersView) Infos() []OfferInfo { return v.of.infos() }

// Terms are offer k's terms.
func (v OffersView) Terms(k int) registry.Offer { return *v.of.termsOf(k) }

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

// Push is the push effect i of offer k: its segment, its terms, its delay.
func (v OffersView) Push(k, i int) (seg int, p registry.Push, delay time.Duration, ok bool) {
	return v.of.offerPush(k, i)
}

// DueOfferPushes tells add, for each delayed push accepted offers start at
// tick t, the offer's index and the effect's.
func (v OffersView) DueOfferPushes(t int64, add func(offer, effect int64)) {
	v.of.dueOfferPushes(t, add)
}
