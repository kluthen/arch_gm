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
	g.avail.sizes = make([][]string, len(g.fleet.boxes))
	for i := range g.fleet.boxes {
		for _, bs := range g.sc.Availability.Sizes {
			if bs.Box == g.fleet.boxes[i].id {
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
func (g *Game) terms(o *offer) *registry.Offer { return g.events[o.event].offer }

// deadline is the offer's last tick to be answered: its opening tick plus
// answer_within.
func (g *Game) deadline(o *offer) int64 { return o.opened + seconds(g.terms(o).AnswerWithin) }

// offerID is the offer's id: its event's, or <event-id>:<n> for occurrence
// n of a background event.
func (g *Game) offerID(o *offer) string {
	if o.occ > 0 {
		return OccurrenceID(g.events[o.event].id, int(o.occ))
	}
	return g.events[o.event].id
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
	ev := &g.events[i]
	o := offer{event: i, opened: g.tick, answered: -1, rank: -1}
	if ev.background {
		o.occ = n + 1
	}
	g.offers = append(g.offers, o)
	g.offerOpened = true
	k := len(g.offers) - 1
	op := &g.offers[k]
	id, t := g.offerID(op), ev.offer.Title
	deadline := registry.InstantText(g.clock.instant(g.deadline(op)))
	g.notify(NoticeOfferReceived, Info, fmt.Sprintf("Offer received: %s. Answer by %s.", t, deadline),
		Field{"offer", id}, Field{"title", t}, Field{"deadline", deadline})
	if ev.accept {
		g.answerOffer(k, true)
	}
}

// answerOffer answers open offer k at the tick being processed: accepted,
// it takes the next acceptance rank and gives offer_accepted; declined, it
// closes with offer_declined.
func (g *Game) answerOffer(k int, accept bool) {
	o := &g.offers[k]
	if o.status != OfferOpen {
		panic(fmt.Sprintf("sim: answering offer %s, %s", g.offerID(o), o.status))
	}
	o.answered = g.tick
	id, t := g.offerID(o), g.terms(o).Title
	if !accept {
		o.status = OfferDeclined
		g.notify(NoticeOfferDeclined, Info, fmt.Sprintf("Offer declined: %s.", t), Field{"offer", id}, Field{"title", t})
		return
	}
	o.rank = int64(g.acceptedOffers())
	o.status = OfferAccepted
	g.applyEffects(k, false)
	g.notify(NoticeOfferAccepted, Info, fmt.Sprintf("Offer accepted: %s.", t), Field{"offer", id}, Field{"title", t})
}

// acceptedOffers is how many offers have been accepted.
func (g *Game) acceptedOffers() int {
	n := 0
	for i := range g.offers {
		if g.offers[i].status == OfferAccepted {
			n++
		}
	}
	return n
}

// lapseOffers runs at the end of tick t's queue phase, after its player
// actions: every offer still open whose deadline is t lapses, with
// offer_lapsed, in opening order.
func (g *Game) lapseOffers(t int64) {
	for k := range g.offers {
		o := &g.offers[k]
		if o.status != OfferOpen || g.deadline(o) != t {
			continue
		}
		o.status, o.answered = OfferLapsed, t
		id, title := g.offerID(o), g.terms(o).Title
		g.notify(NoticeOfferLapsed, Warning, fmt.Sprintf("Offer lapsed unanswered: %s.", title),
			Field{"offer", id}, Field{"title", title})
	}
}

// openOffer is the index of the open offer of that id, or false.
func (g *Game) openOfferIndex(id string) (int, bool) {
	for k := range g.offers {
		if o := &g.offers[k]; o.status == OfferOpen && g.offerID(o) == id {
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
	out := make([]OfferInfo, len(g.offers))
	for k := range g.offers {
		o := &g.offers[k]
		t := g.terms(o)
		out[k] = OfferInfo{
			ID: g.offerID(o), Category: t.Category, Title: t.Title, Offer: t.Text, Requirements: t.Requirements,
			Opened: g.clock.instant(o.opened), Deadline: g.clock.instant(g.deadline(o)), Status: o.status,
			OpenedTick: o.opened, Effects: g.effectInfos(o),
		}
		if o.answered >= 0 {
			out[k].Answered = g.clock.instant(o.answered)
		}
	}
	return out
}

// OfferOpenedSince reports whether an offer opened at or after tick since.
func (g *Game) OfferOpenedSince(since int64) bool {
	k := len(g.offers)
	return k > 0 && g.offers[k-1].opened >= since
}

// hasOffers reports whether a scenario can open an offer: it has an
// opportunity event.
func hasOffers(s *scenario.Scenario) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Kind == eventOpportunity })
}

// firedOffers is how many offers the events have opened so far: one per
// opportunity event or background occurrence that has fired.
func (g *Game) firedOffers() int {
	n := 0
	for i := range g.events {
		e := &g.events[i]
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
		e.int(int64(len(g.offers)))
		for k := range g.offers {
			o := &g.offers[k]
			e.int(int64(o.event))
			e.int(o.occ)
			e.byte(uint8(o.status))
			e.int(o.opened)
			e.int(o.answered)
			e.int(o.rank)
		}
		// The objectives the accepted offers added: each status, and a
		// counting one's count at its period's start.
		for i := len(g.sc.Objectives); i < len(g.objectives); i++ {
			o := &g.objectives[i]
			e.byte(uint8(o.status))
			if counting(o) {
				e.int(o.since)
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		n := d.count(41)
		if d.err != nil {
			return
		}
		g.offers = g.offers[:0]
		var ranks []int64
		for range n {
			var o offer
			ev := d.int()
			o.occ = d.int()
			o.status = OfferStatus(d.enum(uint8(OfferLapsed)+1, "offer status"))
			o.opened, o.answered, o.rank = d.int(), d.int(), d.int()
			if d.err != nil {
				return
			}
			if ev < 0 || ev >= int64(len(g.events)) || g.events[ev].offer == nil {
				d.fail("an offer from event %d, which opens none", ev)
				return
			}
			o.event = int(ev)
			if !g.offerFired(&o) {
				d.fail("offer %d:%d opened at tick %d by no occurrence that fired then", ev, o.occ, o.opened)
				return
			}
			if k := len(g.offers); k > 0 && compareOffers(&g.offers[k-1], &o) >= 0 {
				d.fail("the offers are not in opening order")
				return
			}
			dl := g.deadline(&o)
			switch {
			case o.status == OfferOpen && (o.answered != -1 || dl < g.tick):
				d.fail("offer %s: open, answered at %d, its deadline %d, at tick %d", g.offerID(&o), o.answered, dl, g.tick)
			case o.status != OfferOpen && (o.answered < o.opened || o.answered > dl || o.answered >= g.tick):
				d.fail("offer %s: answered at tick %d, out of %d to %d", g.offerID(&o), o.answered, o.opened, dl)
			case o.status == OfferLapsed && o.answered != dl:
				d.fail("offer %s: lapsed at tick %d, not its deadline %d", g.offerID(&o), o.answered, dl)
			case (o.status == OfferAccepted) != (o.rank >= 0) || o.rank < -1:
				d.fail("offer %s: %s with acceptance rank %d", g.offerID(&o), o.status, o.rank)
			}
			if d.err != nil {
				return
			}
			if o.status == OfferAccepted {
				ranks = append(ranks, o.rank)
			}
			g.offers = append(g.offers, o)
		}
		if len(g.offers) != g.firedOffers() {
			d.fail("%d offers, and %d opportunities fired", len(g.offers), g.firedOffers())
			return
		}
		// The ranks number the accepted offers from 0 in the order they were
		// answered.
		byRank := make([]*offer, len(ranks))
		for k := range g.offers {
			o := &g.offers[k]
			if o.status != OfferAccepted {
				continue
			}
			if o.rank >= int64(len(ranks)) || byRank[o.rank] != nil {
				d.fail("offer %s: acceptance rank %d of %d accepted", g.offerID(o), o.rank, len(ranks))
				return
			}
			byRank[o.rank] = o
		}
		for r := 1; r < len(byRank); r++ {
			if byRank[r].answered < byRank[r-1].answered {
				d.fail("offer %s: accepted at tick %d, before offer %s of an earlier rank", g.offerID(byRank[r]),
					byRank[r].answered, g.offerID(byRank[r-1]))
				return
			}
		}
		if len(g.sc.Objectives)+g.addedObjectiveCount() > scenario.MaxObjectives {
			d.fail("the accepted offers add objectives past the %d a game holds", scenario.MaxObjectives)
			return
		}
		g.deriveOffers()
		for i := len(g.sc.Objectives); i < len(g.objectives); i++ {
			o := &g.objectives[i]
			o.status = ObjectiveStatus(d.enum(uint8(ObjectiveUnresolved)+1, "objective status"))
			if counting(o) {
				if o.since = d.int(); d.err == nil && o.since < 0 {
					d.fail("objective %d: a count of %d", i, o.since)
				}
			}
		}
	},
}

// addedObjectiveCount is how many objectives the accepted offers add.
func (g *Game) addedObjectiveCount() int {
	n := 0
	for k := range g.offers {
		if g.offers[k].status != OfferAccepted {
			continue
		}
		for _, ev := range g.terms(&g.offers[k]).Effects {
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
func (g *Game) offerFired(o *offer) bool {
	ev := &g.events[o.event]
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
	if err := g.checkBroughtSegments(); err != nil {
		d.fail("%v", err)
		return
	}
	for _, f := range g.failures {
		if !f.Bankrupt && f.Objective >= len(g.objectives) {
			d.fail("failure of objective %d, of %d", f.Objective, len(g.objectives))
			return
		}
	}
	relaid := false
	for i := range g.pushes {
		p := &g.pushes[i]
		if p.origin.kind != originOffer {
			continue
		}
		seg, params, delay, ok := g.offerPush(int(p.origin.index), int(p.origin.sub))
		if !ok || seg != p.segment {
			d.fail("a push from offer %d's effect %d on segment %d that it does not start", p.origin.index, p.origin.sub, p.segment)
			return
		}
		p.p = params
		if start := g.offers[p.origin.index].answered + seconds(delay); p.start != start || g.tick > p.end() {
			d.fail("a push from an offer started at tick %d, not %d, or not running at tick %d", p.start, start, g.tick)
			return
		}
		relaid = true
	}
	if relaid {
		g.layoutFlow()
	}
}

// checkBroughtSegments checks, once the offers are read, every segment's
// active flag against the activations the accepted offers made, and each
// contract segment's accounts an offer brought: the added ones in
// acceptance then effect order, each waiting for, or past, its first term's
// start at the next 00:00 UTC after its acceptance or its segment's
// activation. It derives each segment's won_offer and checks it against
// won.
func (g *Game) checkBroughtSegments() error {
	activated := make([]int64, len(g.segments))
	for i := range activated {
		activated[i] = -1
	}
	added := make([][][2]int64, len(g.segments))
	for _, k := range g.byRank() {
		o := &g.offers[k]
		for n, ev := range g.terms(o).Effects {
			switch ev.Kind {
			case effectActivateSegment:
				activated[g.segmentByID(ev.Params["segment"].Text)] = o.answered
			case effectAddAccount:
				i := g.segmentByID(ev.Params["segment"].Text)
				added[i] = append(added[i], [2]int64{int64(o.event), int64(n)})
			}
		}
	}
	for i := range g.segments {
		s := &g.segments[i]
		if want := s.activeAtStart || activated[i] >= 0; s.active != want {
			return fmt.Errorf("segment %s: active %t, and the offers accepted make it %t", s.ID, s.active, want)
		}
		s.wonOffer = 0
		if s.contract == nil {
			if activated[i] >= 0 {
				s.wonOffer = s.spec.InitialCustomers
			}
		} else if err := g.checkBroughtAccounts(s, activated[i], added[i]); err != nil {
			return fmt.Errorf("segment %s: %v", s.ID, err)
		}
		if s.wonOffer+s.wonPush > s.Won {
			return fmt.Errorf("segment %s: %d customers from offers and %d from pushes, of %d won", s.ID, s.wonOffer, s.wonPush, s.Won)
		}
	}
	g.planContract()
	return nil
}

// checkBroughtAccounts checks a contract segment's accounts an offer
// brought: its file accounts when activated at tick activated (−1 for
// never), then those offers added, origins as added lists them.
func (g *Game) checkBroughtAccounts(s *segment, activated int64, added [][2]int64) error {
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
				first = g.nextMidnight(activated)
			}
		} else {
			o := added[k-file]
			if a.originEvent != o[0] || a.originIndex != o[1] {
				return fmt.Errorf("account %s: origin (%d, %d), and the next account the offers add is (%d, %d)",
					a.spec.ID, a.originEvent, a.originIndex, o[0], o[1])
			}
			first = g.nextMidnight(g.offers[g.offerOf(int(o[0]))].answered)
		}
		if err := g.checkBrought(s, a, first); err != nil {
			return err
		}
		if first >= 0 && !a.waiting {
			s.wonOffer++
		}
	}
	if !has {
		return nil
	}
	return g.checkFigures(s)
}

// offerOf is the index of the offer event i opened; stage 3 refuses an
// add_account in a background offer, so it opened at most one.
func (g *Game) offerOf(i int) int {
	for k := range g.offers {
		if g.offers[k].event == i {
			return k
		}
	}
	panic(fmt.Sprintf("sim: event %d opened no offer", i))
}

// effectActivateSegment is the effect kind that activates a segment.
const effectActivateSegment = "activate_segment"
