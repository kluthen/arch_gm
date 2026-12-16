package sim

// @spec-link [[specification_offer_state]]
// @spec-link [[specification_offer_answer_actions]]
// @spec-link [[specification_availability_state]]
// @spec-link [[specification_accept_run_entry_point]]
// @spec-link [[req_offers]]
// @spec-link [[rule_offer_accept_decline_lapse]]
// @spec-link [[rule_offer_answer_actions]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[specification_segment_activation]]

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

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

// availability is the scenario layer of availability as game state
// (specification_availability_state): the action kinds, in
// availability.actions' order, and per box in scenario order its resize
// sizes, in availability.sizes' order. It starts as the scenario's block
// and only grows.
type availability struct {
	actions []string
	sizes   [][]string
}

// buildAvailability sets the availability from the scenario's block, a size
// marked more or hidden left out of every box's list (MS v0.4 §11).
func (g *Game) buildAvailability() {
	g.avail.actions = slices.Clone(g.sc.Availability.Actions)
	g.avail.sizes = make([][]string, g.fleet.Count())
	for i := range g.fleet.Count() {
		for _, bs := range g.sc.Availability.Sizes {
			if bs.Box == g.fleet.ID(i) {
				g.avail.sizes[i] = slices.DeleteFunc(slices.Clone(bs.Sizes), func(z string) bool { return !g.startsListed(z) })
			}
		}
	}
}

// AvailableActions are the action kinds the business can use now, in
// availability.actions' order then the order they were unlocked in. The
// caller must not change the slice.
func (g *Game) AvailableActions() []string { return g.avail.actions }

// AvailableSizes are the sizes box i may be resized to now, in
// availability.sizes' order then the order they were unlocked in. The
// caller must not change the slice.
func (g *Game) AvailableSizes(i int) []string { return g.avail.sizes[i] }

// terms is the offer's terms, read from its event.
func (m *market) terms(o *offer) *registry.Offer { return m.events[o.event].offer }

// deadline is the offer's last tick to be answered: its opening tick plus
// answer_within.
func (m *market) deadline(o *offer) int64 { return o.opened + clk.Seconds(m.terms(o).AnswerWithin) }

// offerID is the offer's id: its event's, or <event-id>:<n> for occurrence
// n of a background event.
func (m *market) offerID(o *offer) string {
	if o.occ > 0 {
		return OccurrenceID(m.events[o.event].id, int(o.occ))
	}
	return m.events[o.event].id
}

// OpenOffer opens the offer of the event being fired.
func (e *entryGame) OpenOffer() {
	if !e.canPush {
		panic("sim: OpenOffer outside an event")
	}
	e.g.openOffer(int(e.origin.index), e.origin.sub)
}

// openOffer opens the offer of event i, or of its background occurrence n
// counted from 0, at the tick being processed, with offer_received. In an
// accept run (Options.Accept) the offer is accepted at once.
func (g *Game) openOffer(i int, n int64) {
	if k, accept := g.market.openOffer(i, n, g.tick); accept {
		g.answerOffer(k, true)
	}
}

// openOffer opens the offer of event i, or of its background occurrence n
// counted from 0, at tick tick, with offer_received: its index, and
// whether the game accepts it at once (an accept run).
func (m *market) openOffer(i int, n, tick int64) (int, bool) {
	ev := &m.events[i]
	o := offer{event: i, opened: tick, answered: -1, rank: -1}
	if ev.background {
		o.occ = n + 1
	}
	m.offers = append(m.offers, o)
	m.offerOpened = true
	k := len(m.offers) - 1
	op := &m.offers[k]
	id, t := m.offerID(op), ev.offer.Title
	deadline := registry.InstantText(m.clock.Instant(m.deadline(op)))
	m.out.Notify(tick, NoticeOfferReceived, Info, fmt.Sprintf("Offer received: %s. Answer by %s.", t, deadline),
		Field{Name: "offer", Value: id}, Field{Name: "title", Value: t}, Field{Name: "deadline", Value: deadline})
	return k, ev.accept
}

// answerOffer answers open offer k at the tick being processed: accepted,
// it takes the next acceptance rank, its effects apply, and it gives
// offer_accepted; declined, it closes with offer_declined.
func (g *Game) answerOffer(k int, accept bool) {
	if !g.market.answerOffer(k, accept, g.tick) {
		return
	}
	g.applyEffects(k, false)
	g.market.offerAccepted(k, g.tick)
}

// answerOffer answers open offer k at tick tick: accepted, it takes the
// next acceptance rank, and answerOffer reports it, its effects to apply;
// declined, it closes with offer_declined.
func (m *market) answerOffer(k int, accept bool, tick int64) bool {
	o := &m.offers[k]
	if o.status != OfferOpen {
		panic(fmt.Sprintf("sim: answering offer %s, %s", m.offerID(o), o.status))
	}
	o.answered = tick
	id, t := m.offerID(o), m.terms(o).Title
	if !accept {
		o.status = OfferDeclined
		m.out.Notify(tick, NoticeOfferDeclined, Info, fmt.Sprintf("Offer declined: %s.", t), Field{Name: "offer", Value: id}, Field{Name: "title", Value: t})
		return false
	}
	o.rank = int64(m.acceptedOffers())
	o.status = OfferAccepted
	return true
}

// offerAccepted gives accepted offer k's offer_accepted at tick tick, once
// its effects have applied.
func (m *market) offerAccepted(k int, tick int64) {
	o := &m.offers[k]
	id, t := m.offerID(o), m.terms(o).Title
	m.out.Notify(tick, NoticeOfferAccepted, Info, fmt.Sprintf("Offer accepted: %s.", t), Field{Name: "offer", Value: id}, Field{Name: "title", Value: t})
}

// acceptedOffers is how many offers have been accepted.
func (m *market) acceptedOffers() int {
	n := 0
	for i := range m.offers {
		if m.offers[i].status == OfferAccepted {
			n++
		}
	}
	return n
}

// lapseOffers runs at the end of tick t's queue phase, after its player
// actions: every offer still open whose deadline is t lapses, with
// offer_lapsed, in opening order.
func (m *market) lapseOffers(t int64) {
	for k := range m.offers {
		o := &m.offers[k]
		if o.status != OfferOpen || m.deadline(o) != t {
			continue
		}
		o.status, o.answered = OfferLapsed, t
		id, title := m.offerID(o), m.terms(o).Title
		m.out.Notify(t, NoticeOfferLapsed, Warning, fmt.Sprintf("Offer lapsed unanswered: %s.", title),
			Field{Name: "offer", Value: id}, Field{Name: "title", Value: title})
	}
}

// openOffer is the index of the open offer of that id, or false.
func (m *market) openOfferIndex(id string) (int, bool) {
	for k := range m.offers {
		if o := &m.offers[k]; o.status == OfferOpen && m.offerID(o) == id {
			return k, true
		}
	}
	return 0, false
}

// OfferInfo is one offer that has opened, as the views read it.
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
	Effects      []EffectInfo // in order, each with its sentence
}

// Offers lists every offer that has opened, in opening order.
func (g *Game) Offers() []OfferInfo {
	out := make([]OfferInfo, len(g.market.offers))
	for k := range g.market.offers {
		o := &g.market.offers[k]
		t := g.market.terms(o)
		out[k] = OfferInfo{
			ID: g.market.offerID(o), Category: t.Category, Title: t.Title, Offer: t.Text, Requirements: t.Requirements,
			Opened: g.clock.Instant(o.opened), Deadline: g.clock.Instant(g.market.deadline(o)), Status: o.status,
			OpenedTick: o.opened, Effects: g.effectInfos(o),
		}
		if o.answered >= 0 {
			out[k].Answered = g.clock.Instant(o.answered)
		}
	}
	return out
}

// OfferOpenedSince reports whether an offer opened at or after tick since.
func (g *Game) OfferOpenedSince(since int64) bool {
	k := len(g.market.offers)
	return k > 0 && g.market.offers[k-1].opened >= since
}

// hasOffers reports whether a scenario can open an offer: it has an
// opportunity event.
func hasOffers(s *scenario.Scenario) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Kind == eventOpportunity })
}

// firedOffers is how many offers the events have opened so far: one per
// opportunity event or background occurrence that has fired.
func (m *market) firedOffers() int {
	n := 0
	for i := range m.events {
		e := &m.events[i]
		if e.offer == nil {
			continue
		}
		if !e.background {
			if e.outcome == EventFiredWithEffect {
				n++
			}
			continue
		}
		for _, o := range e.occOutcome {
			if o == EventFiredWithEffect {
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

// offersSection is the offers' optional state section, present only in a
// scenario with an opportunity event: the offer list's length, then each
// offer's event index, occurrence, status, opening tick, answering tick and
// acceptance rank.
var offersSection = &optionalSection{
	name:    "offers",
	present: hasOffers,
	encode: func(g *Game, e *encoder) {
		g.market.encodeOffers(e)
		g.encodeAddedObjectives(e)
	},
	decode: func(g *Game, d *decoder) {
		g.market.decodeOffers(d, g.tick)
		if d.Err() == nil {
			g.deriveOffers()
			g.decodeAddedObjectives(d)
		}
	},
}

func (m *market) encodeOffers(e *encoder) {
	e.Int(int64(len(m.offers)))
	for k := range m.offers {
		o := &m.offers[k]
		e.Int(int64(o.event))
		e.Int(o.occ)
		e.Byte(uint8(o.status))
		e.Int(o.opened)
		e.Int(o.answered)
		e.Int(o.rank)
	}
}

// encodeAddedObjectives writes the objectives the accepted offers added:
// each status, and a counting one's count at its period's start.
func (g *Game) encodeAddedObjectives(e *encoder) {
	for i := len(g.sc.Objectives); i < len(g.objectives); i++ {
		o := &g.objectives[i]
		e.Byte(uint8(o.status))
		if counting(o) {
			e.Int(o.since)
		}
	}
}

func (m *market) decodeOffers(d *decoder, tick int64) {
	n := d.Count(41)
	if d.Err() != nil {
		return
	}
	m.offers = m.offers[:0]
	var ranks []int64
	for range n {
		o, ok := m.decodeOffer(d, tick)
		if !ok {
			return
		}
		if o.status == OfferAccepted {
			ranks = append(ranks, o.rank)
		}
		m.offers = append(m.offers, o)
	}
	if len(m.offers) != m.firedOffers() {
		d.Fail("%d offers, and %d opportunities fired", len(m.offers), m.firedOffers())
		return
	}
	if !m.checkRanks(d, len(ranks)) {
		return
	}
	if len(m.sc.Objectives)+m.addedObjectiveCount() > scenario.MaxObjectives {
		d.Fail("the accepted offers add objectives past the %d a game holds", scenario.MaxObjectives)
		return
	}
}

// decodeOffer reads the next offer of the list, in a state at tick tick:
// from an opportunity that fired then, after the offers read before it,
// and answered within its deadline, its acceptance rank set when accepted.
func (m *market) decodeOffer(d *decoder, tick int64) (offer, bool) {
	var o offer
	ev := d.Int()
	o.occ = d.Int()
	o.status = OfferStatus(d.Enum(uint8(OfferLapsed)+1, "offer status"))
	o.opened, o.answered, o.rank = d.Int(), d.Int(), d.Int()
	if d.Err() != nil {
		return o, false
	}
	if ev < 0 || ev >= int64(len(m.events)) || m.events[ev].offer == nil {
		d.Fail("an offer from event %d, which opens none", ev)
		return o, false
	}
	o.event = int(ev)
	if !m.offerFired(&o) {
		d.Fail("offer %d:%d opened at tick %d by no occurrence that fired then", ev, o.occ, o.opened)
		return o, false
	}
	if k := len(m.offers); k > 0 && compareOffers(&m.offers[k-1], &o) >= 0 {
		d.Fail("the offers are not in opening order")
		return o, false
	}
	m.checkAnswer(d, &o, tick)
	return o, d.Err() == nil
}

// checkAnswer checks an offer's status against its answer and its
// deadline, in a state at tick tick.
func (m *market) checkAnswer(d *decoder, o *offer, tick int64) {
	dl := m.deadline(o)
	switch {
	case o.status == OfferOpen && (o.answered != -1 || dl < tick):
		d.Fail("offer %s: open, answered at %d, its deadline %d, at tick %d", m.offerID(o), o.answered, dl, tick)
	case o.status != OfferOpen && (o.answered < o.opened || o.answered > dl || o.answered >= tick):
		d.Fail("offer %s: answered at tick %d, out of %d to %d", m.offerID(o), o.answered, o.opened, dl)
	case o.status == OfferLapsed && o.answered != dl:
		d.Fail("offer %s: lapsed at tick %d, not its deadline %d", m.offerID(o), o.answered, dl)
	case (o.status == OfferAccepted) != (o.rank >= 0) || o.rank < -1:
		d.Fail("offer %s: %s with acceptance rank %d", m.offerID(o), o.status, o.rank)
	}
}

// checkRanks checks that the ranks number the n accepted offers from 0 in
// the order they were answered.
func (m *market) checkRanks(d *decoder, n int) bool {
	byRank := make([]*offer, n)
	for k := range m.offers {
		o := &m.offers[k]
		if o.status != OfferAccepted {
			continue
		}
		if o.rank >= int64(n) || byRank[o.rank] != nil {
			d.Fail("offer %s: acceptance rank %d of %d accepted", m.offerID(o), o.rank, n)
			return false
		}
		byRank[o.rank] = o
	}
	for r := 1; r < len(byRank); r++ {
		if byRank[r].answered < byRank[r-1].answered {
			d.Fail("offer %s: accepted at tick %d, before offer %s of an earlier rank", m.offerID(byRank[r]),
				byRank[r].answered, m.offerID(byRank[r-1]))
			return false
		}
	}
	return true
}

// decodeAddedObjectives reads the objectives the accepted offers added,
// once the offers' effects are derived.
func (g *Game) decodeAddedObjectives(d *decoder) {
	for i := len(g.sc.Objectives); i < len(g.objectives); i++ {
		o := &g.objectives[i]
		o.status = ObjectiveStatus(d.Enum(uint8(ObjectiveUnresolved)+1, "objective status"))
		if counting(o) {
			if o.since = d.Int(); d.Err() == nil && o.since < 0 {
				d.Fail("objective %d: a count of %d", i, o.since)
			}
		}
	}
}

// addedObjectiveCount is how many objectives the accepted offers add.
func (m *market) addedObjectiveCount() int {
	n := 0
	for k := range m.offers {
		if m.offers[k].status != OfferAccepted {
			continue
		}
		for _, ev := range m.terms(&m.offers[k]).Effects {
			if ev.Kind == effectAddObjective {
				n++
			}
		}
	}
	return n
}

// effectAddObjective is the effect kind that adds an objective.
const effectAddObjective = "add_objective"

// offerFired reports whether the offer's origin fired at its opening tick.
func (m *market) offerFired(o *offer) bool {
	ev := &m.events[o.event]
	if !ev.background {
		return o.occ == 0 && ev.outcome == EventFiredWithEffect && ev.tick == o.opened
	}
	return o.occ >= 1 && o.occ <= int64(len(ev.occTicks)) && ev.occOutcome[o.occ-1] == EventFiredWithEffect &&
		ev.occTicks[o.occ-1] == o.opened
}

// consistency is the final pass of decoding, after every optional section
// (specification_offer_state): what other sections hold that the offers
// derive is checked against the offer list. A failure names an objective
// the game has; a push an offer started is an accepted offer's start_push,
// on its segment, running at the game's tick. A segment is active exactly
// when it was at the start or an accepted offer activated it; the accounts
// offers brought are checked against their first term's start (spec D244).
func (g *Game) consistency(d *decoder) {
	if err := g.market.checkBroughtSegments(g.tick); err != nil {
		d.Fail("%v", err)
		return
	}
	for _, f := range g.failures {
		if !f.Bankrupt && f.Objective >= len(g.objectives) {
			d.Fail("failure of objective %d, of %d", f.Objective, len(g.objectives))
			return
		}
	}
	if g.market.checkOfferPushes(d, g.tick) {
		g.layoutFlow()
	}
}

// checkOfferPushes checks each push an offer started against its accepted
// offer's start_push, in a state at tick tick, and reads its parameters:
// it reports whether there was one, the flow to be laid out again.
func (m *market) checkOfferPushes(d *decoder, tick int64) bool {
	relaid := false
	for i := range m.pushes {
		p := &m.pushes[i]
		if p.origin.kind != originOffer {
			continue
		}
		seg, params, delay, ok := m.offerPush(int(p.origin.index), int(p.origin.sub))
		if !ok || seg != p.segment {
			d.Fail("a push from offer %d's effect %d on segment %d that it does not start", p.origin.index, p.origin.sub, p.segment)
			return false
		}
		p.p = params
		if start := m.offers[p.origin.index].answered + clk.Seconds(delay); p.start != start || tick > p.end() {
			d.Fail("a push from an offer started at tick %d, not %d, or not running at tick %d", p.start, start, tick)
			return false
		}
		relaid = true
	}
	return relaid
}

// checkBroughtSegments checks, once the offers are read, every segment's
// active flag against the activations the accepted offers made, and each
// contract segment's accounts an offer brought: the added ones in
// acceptance then effect order, each waiting for, or past, its first term's
// start at the next 00:00 UTC after its acceptance or its segment's
// activation. It derives each segment's won_offer and checks it against
// won.
func (m *market) checkBroughtSegments(tick int64) error {
	activated := make([]int64, len(m.segments))
	for i := range activated {
		activated[i] = -1
	}
	added := make([][][2]int64, len(m.segments))
	for _, k := range m.byRank() {
		o := &m.offers[k]
		for n, ev := range m.terms(o).Effects {
			switch ev.Kind {
			case effectActivateSegment:
				activated[m.segmentByID(ev.Params["segment"].Text)] = o.answered
			case effectAddAccount:
				i := m.segmentByID(ev.Params["segment"].Text)
				added[i] = append(added[i], [2]int64{int64(o.event), int64(n)})
			}
		}
	}
	for i := range m.segments {
		s := &m.segments[i]
		if want := s.activeAtStart || activated[i] >= 0; s.active != want {
			return fmt.Errorf("segment %s: active %t, and the offers accepted make it %t", s.ID, s.active, want)
		}
		s.wonOffer = 0
		if s.contract == nil {
			if activated[i] >= 0 {
				s.wonOffer = s.spec.InitialCustomers
			}
		} else if err := m.checkBroughtAccounts(s, activated[i], added[i], tick); err != nil {
			return fmt.Errorf("segment %s: %v", s.ID, err)
		}
		if s.wonOffer+s.wonPush > s.Won {
			return fmt.Errorf("segment %s: %d customers from offers and %d from pushes, of %d won", s.ID, s.wonOffer, s.wonPush, s.Won)
		}
	}
	m.planContract()
	return nil
}

// checkBroughtAccounts checks a contract segment's accounts an offer
// brought: its file accounts when activated at tick activated (−1 for
// never), then those offers added, origins as added lists them.
func (m *market) checkBroughtAccounts(s *segment, activated int64, added [][2]int64, tick int64) error {
	c := s.contract
	file := 0
	for file < len(c.accounts) && c.accounts[file].originEvent < 0 {
		file++
	}
	if len(c.accounts)-file != len(added) {
		return fmt.Errorf("%d accounts added, and the offers accepted add %d", len(c.accounts)-file, len(added))
	}
	has := false
	for k := range c.accounts {
		a := &c.accounts[k]
		if !a.brought {
			continue
		}
		has = true
		first := int64(-1)
		if k < file {
			if activated >= 0 {
				first = m.nextMidnight(activated)
			}
		} else {
			o := added[k-file]
			if a.originEvent != o[0] || a.originIndex != o[1] {
				return fmt.Errorf("account %s: origin (%d, %d), and the next account the offers add is (%d, %d)",
					a.spec.ID, a.originEvent, a.originIndex, o[0], o[1])
			}
			first = m.nextMidnight(m.offers[m.offerOf(int(o[0]))].answered)
		}
		if err := m.checkBrought(s, a, first, tick); err != nil {
			return err
		}
		if first >= 0 && !a.waiting {
			s.wonOffer++
		}
	}
	if !has {
		return nil
	}
	return m.checkFigures(s)
}

// offerOf is the index of the offer event i opened; stage 3 refuses an
// add_account in a background offer, so it opened at most one.
func (m *market) offerOf(i int) int {
	for k := range m.offers {
		if m.offers[k].event == i {
			return k
		}
	}
	panic(fmt.Sprintf("sim: event %d opened no offer", i))
}

// effectActivateSegment is the effect kind that activates a segment.
const effectActivateSegment = "activate_segment"
