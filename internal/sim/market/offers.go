package market

// @spec-link [[specification_availability_state]]
// @spec-link [[req_offers]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[specification_segment_activation]]

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/notice"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The notice kinds of the offers (MS v0.3 §8.1, §11.1 item 6).
const (
	NoticeOfferReceived NoticeKind = "offer_received"
	NoticeOfferAccepted NoticeKind = "offer_accepted"
	NoticeOfferDeclined NoticeKind = "offer_declined"
	NoticeOfferLapsed   NoticeKind = "offer_lapsed"
)

// eventOpportunity is the event kind that opens an offer, as the scenario
// names it.
const eventOpportunity = "opportunity"

// OfferStatus is an offer's status (MS v0.3 §11.1 item 3).
type OfferStatus uint8

// The offer statuses, numbered as the encoding writes them.
const (
	OfferOpen OfferStatus = iota
	OfferAccepted
	OfferDeclined
	OfferLapsed
)

var offerStatusNames = map[OfferStatus]string{
	OfferOpen: "open", OfferAccepted: "accepted", OfferDeclined: "declined", OfferLapsed: "lapsed",
}

func (s OfferStatus) String() string {
	if n, ok := offerStatusNames[s]; ok {
		return n
	}
	return fmt.Sprintf("OfferStatus(%d)", int(s))
}

// offer is one offer that has opened (specification_offer_state): its
// origin, the event's index and its occurrence n, counted from 1 for a
// background event and 0 for any other; its status; the tick it opened at
// and the tick it was answered at, −1 while open; and its acceptance rank,
// −1 unless accepted. Its terms and its deadline are the event's.
type offer struct {
	event    int
	occ      int64
	status   OfferStatus
	opened   int64
	answered int64
	rank     int64
}

// offers are the offers that have opened, in opening order
// (specification_offer_state), and what opening, answering and lapsing
// them takes. opened says one opened in the tick being processed, which is
// not state. It reads the segments, to name the segment an effect's id
// stands for, through a pointer handed once; the effects themselves run in
// the coordinator, which answers an offer.
// @spec-link [[specification_sim_market_front]]
type offers struct {
	list   []offer
	opened bool

	// Its ports, handed once when the game is built, never encoded.
	sc     *scenario.Scenario
	set    *registry.Set
	clock  clock
	out    *noticeOutbox
	segs   *segments
	events EventBook
}

// Open hands the offers their ports (the events excepted, built later).
// @spec-link [[specification_sim_market_front]]
func (of *offers) open(sc *scenario.Scenario, set *registry.Set, c clock, out *noticeOutbox, segs *segments) {
	of.sc, of.set, of.clock, of.out, of.segs = sc, set, c, out, segs
}

// HandEvents hands the offers the scenario's events, once built.
func (of *offers) handEvents(events EventBook) { of.events = events }

// BeginTick forgets that an offer opened in the previous tick.
func (of *offers) beginTick() { of.opened = false }

// count is how many offers have opened.
func (of *offers) count() int { return len(of.list) }

// openedSince reports whether an offer opened at or after tick since.
func (of *offers) openedSince(since int64) bool {
	k := len(of.list)
	return k > 0 && of.list[k-1].opened >= since
}

// terms is the offer's terms, read from its event.
func (of *offers) terms(o *offer) *registry.Offer { return of.events.Event(o.event).Offer }

// termsOf is the terms of offer k.
func (of *offers) termsOf(k int) *registry.Offer { return of.terms(&of.list[k]) }

// deadline is the offer's last tick to be answered: its opening tick plus
// answer_within.
func (of *offers) deadline(o *offer) int64 { return o.opened + clk.Seconds(of.terms(o).AnswerWithin) }

// offerID is the offer's id: its event's, or <event-id>:<n> for occurrence
// n of a background event.
func (of *offers) offerID(o *offer) string {
	if o.occ > 0 {
		return of.events.OccurrenceID(o.event, int(o.occ))
	}
	return of.events.Event(o.event).ID
}

// idOf is the id of offer k.
func (of *offers) idOf(k int) string { return of.offerID(&of.list[k]) }

// answeredAt is the tick offer k was answered at, -1 while open.
func (of *offers) answeredAt(k int) int64 { return of.list[k].answered }

// eventOf is the index of the event that opened offer k.
func (of *offers) eventOf(k int) int { return of.list[k].event }

// infos is every offer that has opened as the views read it, the effects'
// sentences left to the caller, in opening order.
func (of *offers) infos() []OfferInfo {
	out := make([]OfferInfo, len(of.list))
	for k := range of.list {
		o := &of.list[k]
		t := of.terms(o)
		out[k] = OfferInfo{
			ID: of.offerID(o), Category: t.Category, Title: t.Title, Offer: t.Text, Requirements: t.Requirements,
			Opened: of.clock.Instant(o.opened), Deadline: of.clock.Instant(of.deadline(o)), Status: o.status,
			OpenedTick: o.opened,
		}
		if o.answered >= 0 {
			out[k].Answered = of.clock.Instant(o.answered)
		}
	}
	return out
}

// receive opens the offer of event i, or of its background occurrence n
// counted from 0, at tick tick, with offer_received: its index, and
// whether the game accepts it at once (an accept run).
// @spec-link [[specification_offer_state]]
// @spec-link [[specification_accept_run_entry_point]]
func (of *offers) receive(i int, n, tick int64) (int, bool) {
	ev := of.events.Event(i)
	o := offer{event: i, opened: tick, answered: -1, rank: -1}
	if ev.Background {
		o.occ = n + 1
	}
	of.list = append(of.list, o)
	of.opened = true
	k := len(of.list) - 1
	op := &of.list[k]
	id, t := of.offerID(op), ev.Offer.Title
	deadline := registry.InstantText(of.clock.Instant(of.deadline(op)))
	of.out.Notify(tick, NoticeOfferReceived, notice.Info, fmt.Sprintf("Offer received: %s. Answer by %s.", t, deadline),
		Field{Name: "offer", Value: id}, Field{Name: "title", Value: t}, Field{Name: "deadline", Value: deadline})
	return k, ev.Accept
}

// answer answers open offer k at tick tick: accepted, it takes the next
// acceptance rank, and answer reports it, its effects to apply; declined,
// it closes with offer_declined.
// @spec-link [[specification_offer_state]]
// @spec-link [[rule_offer_accept_decline_lapse]]
func (of *offers) answer(k int, accept bool, tick int64) bool {
	o := &of.list[k]
	if o.status != OfferOpen {
		panic(fmt.Sprintf("sim: answering offer %s, %s", of.offerID(o), o.status))
	}
	o.answered = tick
	id, t := of.offerID(o), of.terms(o).Title
	if !accept {
		o.status = OfferDeclined
		of.out.Notify(tick, NoticeOfferDeclined, notice.Info, fmt.Sprintf("Offer declined: %s.", t), Field{Name: "offer", Value: id}, Field{Name: "title", Value: t})
		return false
	}
	o.rank = int64(of.acceptedCount())
	o.status = OfferAccepted
	return true
}

// accepted gives accepted offer k's offer_accepted at tick tick, once its
// effects have applied.
// @spec-link [[rule_offer_accept_decline_lapse]]
func (of *offers) accepted(k int, tick int64) {
	o := &of.list[k]
	id, t := of.offerID(o), of.terms(o).Title
	of.out.Notify(tick, NoticeOfferAccepted, notice.Info, fmt.Sprintf("Offer accepted: %s.", t), Field{Name: "offer", Value: id}, Field{Name: "title", Value: t})
}

// acceptedCount is how many offers have been accepted.
func (of *offers) acceptedCount() int {
	n := 0
	for i := range of.list {
		if of.list[i].status == OfferAccepted {
			n++
		}
	}
	return n
}

// byRank is the accepted offers' indexes in acceptance order.
func (of *offers) byRank() []int {
	var ks []int
	for k := range of.list {
		if of.list[k].status == OfferAccepted {
			ks = append(ks, k)
		}
	}
	slices.SortFunc(ks, func(a, b int) int { return int(of.list[a].rank - of.list[b].rank) })
	return ks
}

// lapse runs at the end of tick t's queue phase, after its player actions:
// every offer still open whose deadline is t lapses, with offer_lapsed, in
// opening order.
// @spec-link [[rule_offer_accept_decline_lapse]]
func (of *offers) lapse(t int64) {
	for k := range of.list {
		o := &of.list[k]
		if o.status != OfferOpen || of.deadline(o) != t {
			continue
		}
		o.status, o.answered = OfferLapsed, t
		id, title := of.offerID(o), of.terms(o).Title
		of.out.Notify(t, NoticeOfferLapsed, notice.Warning, fmt.Sprintf("Offer lapsed unanswered: %s.", title),
			Field{Name: "offer", Value: id}, Field{Name: "title", Value: title})
	}
}

// openIndex is the index of the open offer of that id, or false.
// @spec-link [[specification_offer_answer_actions]]
// @spec-link [[rule_offer_answer_actions]]
func (of *offers) openIndex(id string) (int, bool) {
	for k := range of.list {
		if o := &of.list[k]; o.status == OfferOpen && of.offerID(o) == id {
			return k, true
		}
	}
	return 0, false
}

// segmentByID is the segment's index; stage 3 checked the id.
func (of *offers) segmentByID(id string) int {
	if i, ok := of.segs.indexOf(id); ok {
		return i
	}
	panic(fmt.Sprintf("sim: no segment %q", id))
}

// offerPush is the push effect i of offer k, ok false when it is none or
// the offer was not accepted.
func (of *offers) offerPush(k, i int) (seg int, p registry.Push, delay time.Duration, ok bool) {
	if k < 0 || k >= len(of.list) || of.list[k].status != OfferAccepted {
		return 0, registry.Push{}, 0, false
	}
	effects := of.terms(&of.list[k]).Effects
	if i < 0 || i >= len(effects) {
		return 0, registry.Push{}, 0, false
	}
	e, err := of.set.Effects.Lookup(effects[i].Kind)
	if err != nil {
		return 0, registry.Push{}, 0, false
	}
	pe, isPush := e.Impl.(registry.PushEffect)
	if !isPush {
		return 0, registry.Push{}, 0, false
	}
	id, push, d := pe.Push(effects[i].Params)
	return of.segmentByID(id), push, d, true
}

// dueOfferPushes adds the delayed pushes accepted offers start at tick t,
// after every event of the tick (their kind ranked after the events'), each
// told to add as the offer's index and the effect's.
func (of *offers) dueOfferPushes(t int64, add func(offer, effect int64)) {
	for k := range of.list {
		o := &of.list[k]
		if o.status != OfferAccepted {
			continue
		}
		for i := range of.terms(o).Effects {
			if _, _, d, ok := of.offerPush(k, i); ok && d > 0 && o.answered+clk.Seconds(d) == t {
				add(int64(k), int64(i))
			}
		}
	}
}

// HasOffers reports whether a scenario can open an offer: it has an
// opportunity event.
func HasOffers(s *scenario.Scenario) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Kind == eventOpportunity })
}

// firedOffers is how many offers the events have opened so far: one per
// opportunity event or background occurrence that has fired.
func (of *offers) firedOffers() int {
	n := 0
	for i := range of.events.Len() {
		e := of.events.Event(i)
		if e.Offer == nil {
			continue
		}
		if !e.Background {
			if e.FiredWithEffect {
				n++
			}
			continue
		}
		for j := range e.OccTicks {
			if of.events.OccurrenceFiredWithEffect(i, j) {
				n++
			}
		}
	}
	return n
}

// compareOffers orders offers as they open: by opening tick, then event
// index, then occurrence.
func compareOffers(a, b *offer) int {
	return cmp.Or(cmp.Compare(a.opened, b.opened), cmp.Compare(a.event, b.event), cmp.Compare(a.occ, b.occ))
}

// offerOf is the index of the offer event i opened; stage 3 refuses an
// add_account in a background offer, so it opened at most one.
func (of *offers) offerOf(i int) int {
	for k := range of.list {
		if of.list[k].event == i {
			return k
		}
	}
	panic(fmt.Sprintf("sim: event %d opened no offer", i))
}

// effectActivateSegment is the effect kind that activates a segment.
const effectActivateSegment = "activate_segment"

// openedThisTick says whether an offer opened in the tick being processed.
func (of *offers) openedThisTick() bool { return of.opened }
