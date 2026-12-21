package sim

// @spec-link [[specification_offer_effects_registry]]
// @spec-link [[specification_availability_state]]
// @spec-link [[req_offer_effects]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[rule_objectives_added_by_offers]]
// @spec-link [[specification_segment_activation]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// originOffer is a push's origin kind for a push an accepted offer's
// start_push started: its index is the offer's in the list, its sub the
// effect's in the offer.
const originOffer = originEvent + 1

// effectGame is the game as an accepted offer's effects act on it
// (registry.EffectGame): offer k of the list, the effect being applied, and
// derive set when decoding rebuilds what the accepted offers bring (the
// expense lines, the availability, the added objectives) instead of
// applying it: what other sections hold (cash, accounts, segments, pushes)
// is then left to them and to the consistency pass.
type effectGame struct {
	g      *Game
	k      int
	effect int
	derive bool
	// peek, when set, only reads the account an add_account effect adds,
	// as decoding resolves an added account's fields from its origin.
	peek func(segment string, a registry.Account)
}

// DeleteData is an operator's deletion of data k (MS v0.5 §17), the
// losses'.
func (e *entryGame) DeleteData(k int, share float64, noticed bool) bool {
	e.g.front.DeleteData(k, share, noticed)
	return true
}

// BreakBackup makes the backups of the target unusable from now, on behalf of
// the event being fired (the losses').
func (e *entryGame) BreakBackup(int) bool { return e.g.front.BreakBackup(int(e.origin.index)) }

// Ransomware is the attacker with credentials (MS v0.5 §17), durability's
// routine.
func (e *entryGame) Ransomware() bool { return e.g.front.Ransomware() }

// RegionOutage starts a cloud region's outage for a duration drawn from d
// (MS v0.5 §17), durability's routine.
func (e *entryGame) RegionOutage(d registry.DurationRange, dataLost bool) bool {
	return e.g.front.RegionOutage(e.g.tick+e.g.drawDuration(e.origin, d), dataLost)
}

// applyEffects applies accepted offer k's effects in order; derive, it
// rebuilds only what no section holds.
func (g *Game) applyEffects(k int, derive bool) {
	for i, ev := range g.market.Offers().Terms(k).Effects {
		e, err := g.set.Effects.Lookup(ev.Kind)
		if err != nil {
			panic(fmt.Sprintf("sim: offer %s: %v", g.market.Offers().ID(k), err))
		}
		e.Impl.Apply(&effectGame{g: g, k: k, effect: i, derive: derive}, ev.Params)
	}
}

// deriveOffers rebuilds, after decoding the offer list, what the accepted
// offers brought, in acceptance order then effect order.
func (g *Game) deriveOffers() {
	for _, k := range g.market.Offers().ByRank() {
		g.applyEffects(k, true)
	}
}

func (e *effectGame) BookOfferPayment(amount money.Amount) {
	if e.derive {
		return
	}
	g := e.g
	g.bookOutside(ledger.KindOfferPayment, g.market.Offers().ID(e.k), g.market.Offers().Terms(e.k).Title, amount)
}

func (e *effectGame) AddExpense(l registry.ExpenseLine) {
	g := e.g
	g.books.AddExpense(scenario.Expense{ID: l.ID, Label: l.Label, Amount: l.Amount, Due: l.Due})
}

func (e *effectGame) ActivateSegment(segment string) {
	if e.derive {
		return
	}
	e.g.activateSegment(e.g.market.Offers().SegmentByID(segment), e.k)
}

func (e *effectGame) AddAccount(segment string, a registry.Account) {
	if e.peek != nil {
		e.peek(segment, a)
		return
	}
	if e.derive {
		return
	}
	e.g.market.AddAccount(e.g.market.Offers().SegmentByID(segment), a, int64(e.g.market.Offers().EventOf(e.k)), int64(e.effect), e.g.tick)
}

// NoticeSegmentActivated is the notice of a segment an offer activated
// (MS v0.3 §11.1 item 6).
const NoticeSegmentActivated NoticeKind = "segment_activated"

// effectAddAccount is the effect kind that adds an account.
const effectAddAccount = "add_account"

// activateSegment activates segment i, inactive at the start, at the tick
// being processed (specification_segment_activation): a contract
// segment's accounts wait for their first term, starting at the next
// 00:00 UTC; any other segment's initial customers join at once, counted
// in won and won_offer, billing as customers present at the start do, an
// anniversary segment's billing days spread from the activation's date.
// The segment switches its trees on, laid out from the tick's layout step,
// and segment_activated announces it; no customers_won notice.
func (g *Game) activateSegment(i, k int) {
	g.market.activateSegment(i, k, g.tick, &g.traffic)
	g.notify(NoticeSegmentActivated, Info, fmt.Sprintf("The segment %s is open: its customers join.", g.market.Segments().Seg(i).ID()),
		Field{Name: "segment", Value: g.market.Segments().Seg(i).ID()})
}

// AddObjective adds the objective after the others, its offsets resolved
// against the acceptance and its mode resolved as at load. A keep cash
// objective held during a period joins the cash checks; a counting one whose
// period started by the acceptance takes its count then.
func (e *effectGame) AddObjective(ov registry.ObjectiveValue) {
	g := e.g
	at := g.clock.Instant(g.market.Offers().AnsweredAt(e.k))
	params := registry.Block{}
	for name, v := range ov.Params {
		params[name] = v.Resolved(at)
	}
	ent, err := g.set.Objectives.Lookup(ov.Kind)
	if err != nil {
		panic(fmt.Sprintf("sim: added objective: %v", err))
	}
	so := scenario.Objective{Kind: ov.Kind, Params: params, Mode: scenario.ResolveMode(ent.Impl.Modes(), params, g.sc.Start, g.sc.End)}
	ob, err := g.newObjective(so)
	if err != nil {
		panic(fmt.Sprintf("sim: added objective: %v", err))
	}
	if !e.derive && counting(&ob) && ob.first <= g.tick {
		ob.since = ob.counter.Count(*g.objectiveInputs(false), ob.params)
	}
	g.objectives = append(g.objectives, ob)
	if amount, ok := ob.impl.CashFloor(ob.params); ok && ob.cash {
		g.books.Ledger().AddCashObjective(ledger.CashObjective{Index: len(g.objectives) - 1, Amount: amount})
	}
}

func (e *effectGame) UnlockActions(kinds []string) {
	for _, k := range kinds {
		if !slices.Contains(e.g.avail.actions, k) {
			e.g.avail.actions = append(e.g.avail.actions, k)
		}
	}
}

// UnlockSizes adds each size not already listed, but never one marked more;
// decoding rebuilds the same lists, which the availability section is
// checked against.
func (e *effectGame) UnlockSizes(boxID string, sizes []string) {
	g := e.g
	i := slices.Index(g.fleet.IDs(), boxID)
	if i < 0 {
		panic(fmt.Sprintf("sim: unlock_sizes on no box %q", boxID))
	}
	for _, z := range sizes {
		if g.unlockable(z) && !slices.Contains(g.avail.sizes[i], z) {
			g.avail.sizes[i] = append(g.avail.sizes[i], z)
		}
	}
}

// StartPush starts the push at once with no delay; a delayed one starts
// from an event-class queue entry derived from the accepted offer.
func (e *effectGame) StartPush(segment string, p registry.Push, delay time.Duration) {
	if e.derive || delay > 0 {
		return
	}
	g := e.g
	g.startPush(pushOrigin{kind: originOffer, index: int64(e.k), sub: int64(e.effect)}, g.market.Offers().SegmentByID(segment), p)
}

// startOfferPush starts the delayed push effect i of offer k.
func (g *Game) startOfferPush(k, i int) {
	seg, p, _, ok := g.market.Offers().Push(k, i)
	if !ok {
		panic(fmt.Sprintf("sim: no push effect %d in offer %d", i, k))
	}
	g.startPush(pushOrigin{kind: originOffer, index: int64(k), sub: int64(i)}, seg, p)
}

// gameNames are the scenario's labels, as an effect's sentence names
// things.
type gameNames struct{ g *Game }

func (n gameNames) Segment(id string) string {
	for _, s := range n.g.sc.Customers.Segments {
		if s.ID == id {
			return s.Label
		}
	}
	return id
}

func (n gameNames) SegmentKind(id string) string {
	for _, s := range n.g.sc.Customers.Segments {
		if s.ID == id {
			return s.Kind
		}
	}
	return ""
}

func (n gameNames) Box(id string) string {
	for _, b := range n.g.sc.Architecture.Boxes {
		if b.ID == id {
			return b.Label
		}
	}
	return id
}

func (n gameNames) Model(id string) string {
	if h := n.g.sc.Hardware; h != nil {
		for _, m := range h.Models {
			if m.ID == id {
				return m.Label
			}
		}
	}
	return id
}

func (n gameNames) StartingCustomers(segment string) int64 {
	return n.g.sc.StartingCustomers(segment)
}

func (n gameNames) Account(segment, id string) string {
	if s, a, ok := n.g.market.Accounts().AccountIndex(segment, id); ok {
		return n.g.market.Accounts().AccountLabel(s, a)
	}
	label := id
	n.g.sc.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if acc, ok := ev.Params["account"]; ok && ev.Params["segment"].Text == segment && acc.Type == registry.Record &&
			acc.Record["id"].Text == id {
			label = acc.Record["label"].Text
		}
	})
	return label
}

// EffectInfo is one of an offer's effects, as the views read it: its kind,
// its fields and the server's sentence describing it.
type EffectInfo struct {
	Kind   string
	Params registry.Block
	Text   string
}

// effectInfos are offer k's effects in words.
func (g *Game) effectInfos(k int) []EffectInfo {
	var out []EffectInfo
	for _, ev := range g.market.Offers().Terms(k).Effects {
		e, err := g.set.Effects.Lookup(ev.Kind)
		if err != nil {
			continue
		}
		out = append(out, EffectInfo{Kind: ev.Kind, Params: ev.Params, Text: e.Impl.Text(ev.Params, gameNames{g})})
	}
	return out
}

// hasEffect reports whether one of the scenario's offers has an effect of
// one of these kinds.
func hasEffect(s *scenario.Scenario, kinds ...string) bool {
	found := false
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		found = found || slices.Contains(kinds, ev.Kind)
	})
	return found
}

// The effect kinds whose presence in a scenario adds state.
const (
	effectUnlockActions = "unlock_actions"
	effectUnlockSizes   = "unlock_sizes"
	effectStartPush     = "start_push"
	effectCash          = "cash"
)

// availabilitySection is the availability as game state
// (specification_availability_state), present when an offer may widen it:
// the actions' count and each one's name, so a registry gaining an action
// encodes a game as before, then per box its sizes' count and each size's
// index in the scenario's catalogue. Decoding refuses a name the action
// registry lacks, and checks the whole equals the scenario's block widened
// by the accepted offers, which the offers section, read before it,
// derived.
var availabilitySection = &optionalSection{
	name:    "availability",
	present: func(s *scenario.Scenario) bool { return hasEffect(s, effectUnlockActions, effectUnlockSizes) },
	encode: func(g *Game, e *encoder) {
		e.Int(int64(len(g.avail.actions)))
		for _, a := range g.avail.actions {
			e.String(a)
		}
		for i := range g.fleet.Count() {
			e.Int(int64(len(g.avail.sizes[i])))
			for _, z := range g.avail.sizes[i] {
				e.Int(int64(slices.IndexFunc(g.sc.Catalogue.Sizes, func(c scenario.Size) bool { return c.ID == z })))
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		n := d.Count(0)
		var actions []string
		for range n {
			a := d.String()
			if d.Err() != nil {
				return
			}
			if _, err := g.set.Actions.Lookup(a); err != nil {
				d.Fail("action %q: %v", a, err)
				return
			}
			actions = append(actions, a)
		}
		if !slices.Equal(actions, g.avail.actions) {
			d.Fail("the actions available %v are not the scenario's widened by the accepted offers, %v", actions, g.avail.actions)
			return
		}
		for i := range g.fleet.Count() {
			m := d.Count(0)
			var sizes []string
			for range m {
				x := d.Int()
				if d.Err() != nil {
					return
				}
				if x < 0 || x >= int64(len(g.sc.Catalogue.Sizes)) {
					d.Fail("size %d of %d", x, len(g.sc.Catalogue.Sizes))
					return
				}
				sizes = append(sizes, g.sc.Catalogue.Sizes[x].ID)
			}
			if !slices.Equal(sizes, g.avail.sizes[i]) {
				d.Fail("box %s: the sizes available %v are not the scenario's widened by the accepted offers, %v", g.fleet.ID(i), sizes, g.avail.sizes[i])
				return
			}
		}
	},
}

// addedAccount is the account the add_account effect idx of event ev adds
// to the segment with the id, or false when that effect is none: a peek
// reads the effect's account and acts on no game.
func (g *Game) addedAccount(id string, ev, idx int64) (registry.Account, bool) {
	if ev < 0 || ev >= int64(len(g.events)) || g.events[ev].offer == nil {
		return registry.Account{}, false
	}
	effects := g.events[ev].offer.Effects
	if idx < 0 || idx >= int64(len(effects)) || effects[idx].Kind != effectAddAccount {
		return registry.Account{}, false
	}
	e, err := g.set.Effects.Lookup(effects[idx].Kind)
	if err != nil {
		return registry.Account{}, false
	}
	var found registry.Account
	ok := false
	e.Impl.Apply(&effectGame{peek: func(segment string, a registry.Account) {
		found, ok = a, segment == id
	}}, effects[idx].Params)
	return found, ok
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
