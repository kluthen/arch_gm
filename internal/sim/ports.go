package sim

// @spec-link [[api_registry_entry_interfaces]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The two adapters the registry's entries are handed: entryGame
// (registry.Game, five ports) and effectGame (registry.EffectGame). Each
// method is one command of one subsystem, then the facts it recorded handed
// on; an adapter decides nothing.

// eventOrigin is the event being fired: its index and its occurrence n
// (0 for an event that is not background).
type eventOrigin struct {
	index int64
	sub   int64
}

// entryGame is the registry.Game an entry is handed, and who is making the
// change. A change made through the player's is the player's own; one made
// through an event's is no one's.
// @spec-link [[specification_sim_registry_ports]]
// @spec-link [[api_entry_state_access]]
type entryGame struct {
	g      *Game
	player bool
	// last is the last change made through it, for action_started.
	last    registry.BoxChange
	changed bool
	// origin is the event being fired, for a push it starts; canPush says
	// there is one.
	origin  eventOrigin
	canPush bool
	// kind is the player's action being applied; noticed says the action
	// gave its own notice, in place of action_started.
	kind    string
	noticed bool
}

// The five ports entryGame is, each one an entry may ask for alone.
// @spec-link [[specification_sim_registry_ports]]
var (
	_ registry.BoxesPort     = (*entryGame)(nil)
	_ registry.HardwarePort  = (*entryGame)(nil)
	_ registry.DataPort      = (*entryGame)(nil)
	_ registry.CustomersPort = (*entryGame)(nil)
	_ registry.PlayerPort    = (*entryGame)(nil)
	_ registry.Game          = (*entryGame)(nil)
)

// The boxes' port.

func (e *entryGame) Tick() int64                        { return e.g.tick }
func (e *entryGame) BoxState(box int) registry.BoxState { return e.g.fleet.State(box) }
func (e *entryGame) BoxSize(box int) string             { return e.g.fleet.Size(box) }
func (e *entryGame) BootTime(box int) time.Duration     { return e.g.fleet.BootTime(box) }

// @spec-link [[api_entry_state_access]]
func (e *entryGame) Change(box int, c registry.BoxChange) {
	e.g.changeBox(box, c, e.g.tick, e.player)
	e.last, e.changed = c, true
}

// The hardware's port (api_hardware_game_surface): no one's change, and no
// notice. Each runs a command of the site hardware, then hands on its facts
// (afterSite).

// @spec-link [[api_hardware_game_surface]]
func (e *entryGame) FailPart(part int) bool {
	n := len(e.g.hardware.Facts())
	effect := e.g.hardware.FailPart(part)
	e.g.afterSite(n)
	return effect
}

func (e *entryGame) ReplacePart(part int, model string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Arrays().ReplacePart(part, model, e.g.tick, false)
	e.g.afterSite(n)
}

func (e *entryGame) RestorePart(part int) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Parts().RestorePart(part, e.g.tick)
	e.g.afterSite(n)
}

func (e *entryGame) InstallPart(id string, place registry.PartPlace, at int, model string) int {
	n := len(e.g.hardware.Facts())
	i := e.g.hardware.Orders().InstallPart(id, place, at, model, e.g.tick)
	e.g.afterSite(n)
	return i
}

// CutPower cuts the site's power, a drawn duration drawn on the stream of
// the event being fired and its occurrence.
// @spec-link [[api_hardware_game_surface]]
func (e *entryGame) CutPower(site int, d registry.DurationRange) bool {
	n := len(e.g.hardware.Facts())
	effect := e.g.hardware.Power().CutPower(site, e.g.schedule.drawDuration(e.origin, d), e.g.tick)
	if effect {
		e.g.afterSite(n)
	}
	return effect
}

// StartOutage starts a network outage at the site, a drawn duration drawn
// on the stream of the event being fired and its occurrence.
// @spec-link [[api_hardware_game_surface]]
func (e *entryGame) StartOutage(site int, d registry.DurationRange) bool {
	n := len(e.g.hardware.Facts())
	effect := e.g.hardware.Power().StartOutage(site, e.g.schedule.drawDuration(e.origin, d), e.g.tick)
	if effect {
		e.g.afterSite(n)
	}
	return effect
}

func (e *entryGame) OpenTicket(part int, about string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Tickets().OpenTicket(part, about, e.g.tick)
	e.g.afterSite(n)
}

func (e *entryGame) OrderPart(k int, model string, count int64) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().OrderPart(k, model, count, e.g.tick, &e.g.books)
	e.g.afterSite(n)
}

func (e *entryGame) SwapPart(i int, model, by string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().SwapPart(i, model, by, e.g.tick)
	e.g.afterSite(n)
}

func (e *entryGame) InstallSpare(place registry.PartPlace, at int, model, by string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().InstallSpare(place, at, model, by, e.g.tick)
	e.g.afterSite(n)
}

func (e *entryGame) SubscribeLine(k int, model string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Orders().SubscribeLine(k, model, e.g.tick)
	e.g.afterSite(n)
}

func (e *entryGame) ChangeModel(model string, c registry.ModelChange) {
	e.g.hardware.Shop().ChangeModel(model, c)
}

// The data's port: the losses' (specification_sim_durability_front).

// DeleteData is an operator's deletion of data k (MS v0.5 §17).
func (e *entryGame) DeleteData(k int, share float64, noticed bool) bool {
	e.g.front.DeleteData(k, share, noticed)
	return true
}

// BreakBackup makes the backups of the target unusable from now, on behalf of
// the event being fired.
func (e *entryGame) BreakBackup(int) bool { return e.g.front.BreakBackup(int(e.origin.index)) }

// Ransomware is the attacker with credentials (MS v0.5 §17).
func (e *entryGame) Ransomware() bool { return e.g.front.Ransomware() }

// RegionOutage starts a cloud region's outage for a duration drawn from d
// (MS v0.5 §17).
func (e *entryGame) RegionOutage(d registry.DurationRange, dataLost bool) bool {
	return e.g.front.RegionOutage(e.g.tick+e.g.schedule.drawDuration(e.origin, d), dataLost)
}

// The customers' port.

// StartPush starts a push from the event being fired.
func (e *entryGame) StartPush(segment int, p registry.Push) {
	if !e.canPush {
		panic("sim: StartPush outside an event")
	}
	e.g.startPush(market.NewPushOrigin(market.OriginEvent, e.origin.index, e.origin.sub), segment, p)
}

// OpenOffer opens the offer of the event being fired, or of its background
// occurrence, at the tick being processed, with offer_received. In an
// accept run (Options.Accept) the offer is accepted at once.
func (e *entryGame) OpenOffer() {
	if !e.canPush {
		panic("sim: OpenOffer outside an event")
	}
	g := e.g
	if k, accept := g.market.ReceiveOffer(int(e.origin.index), e.origin.sub, g.tick); accept {
		g.answerOffer(k, true)
	}
}

// The player's port: the player's own actions, on a site box or on the
// data a box holds.

func (e *entryGame) GoOnSite(site int) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Player().StartTrip(site, e.g.tick, &e.g.books)
	e.g.afterSite(n)
}

func (e *entryGame) Answers(box int) bool { return e.g.hardware.Answers(box, &e.g.boxlife) }

func (e *entryGame) ActionFailed(box int, reason string) {
	e.g.actionFailed(e.mustAct(box), box, reason)
	e.noticed = true
}

// RebuildArray applies the player's rebuild_array on the box: the site
// hardware checks the console from afar and starts the work; a reason it
// returns fails the action.
func (e *entryGame) RebuildArray(box int) {
	kind := e.mustAct(box)
	e.noticed = true
	n := len(e.g.hardware.Facts())
	if reason := e.g.hardware.RebuildArray(box, e.g.tick, &e.g.boxlife); reason != "" {
		e.g.actionFailed(kind, box, reason)
	}
	e.g.afterSite(n)
}

// Restore starts the player's restore on the box, or fails the action.
func (e *entryGame) Restore(box int, p registry.Block) {
	e.g.front.StartRestore(e.kind, box, p)
	e.noticed = true
}

// mustAct is the kind of the player's action being applied on a site box;
// any other caller is a bug.
func (e *entryGame) mustAct(box int) string {
	if !e.player || e.kind == "" || !e.g.SiteBox(box) {
		panic(fmt.Sprintf("sim: a player's site box action on box %d, outside one", box))
	}
	return e.kind
}

// effectGame is the game as an accepted offer's effects act on it
// (registry.EffectGame): offer k of the list, the effect being applied, and
// derive set when decoding rebuilds what the accepted offers bring (the
// expense lines, the availability, the added objectives) instead of
// applying it: what other sections hold (cash, accounts, segments, pushes)
// is then left to them and to the consistency pass.
// @spec-link [[specification_sim_registry_ports]]
// @spec-link [[specification_offer_effects_registry]]
type effectGame struct {
	g      *Game
	k      int
	effect int
	derive bool
}

var _ registry.EffectGame = (*effectGame)(nil)

func (e *effectGame) BookOfferPayment(amount money.Amount) {
	if e.derive {
		return
	}
	g := e.g
	g.bookOutside(ledger.KindOfferPayment, g.marketView.Offers().ID(e.k), g.marketView.Offers().Terms(e.k).Title, amount)
}

func (e *effectGame) AddExpense(l registry.ExpenseLine) {
	e.g.books.AddExpense(scenario.Expense{ID: l.ID, Label: l.Label, Amount: l.Amount, Due: l.Due})
}

// ActivateSegment activates a segment inactive at the start, at the tick
// being processed (specification_segment_activation): a contract segment's
// accounts wait for their first term, starting at the next 00:00 UTC; any
// other segment's initial customers join at once, counted in won and
// won_offer, billing as customers present at the start do, an anniversary
// segment's billing days spread from the activation's date. The segment
// switches its trees on, laid out from the tick's layout step, and
// segment_activated announces it; no customers_won notice.
func (e *effectGame) ActivateSegment(segment string) {
	if e.derive {
		return
	}
	g := e.g
	i := g.marketView.Offers().SegmentByID(segment)
	g.market.ActivateSegment(i, e.k, g.tick, &g.traffic)
	id := g.marketView.Segments().Seg(i).ID()
	g.outbox.Notify(g.tick, NoticeSegmentActivated, Info, fmt.Sprintf("The segment %s is open: its customers join.", id), Field{Name: "segment", Value: id})
}

func (e *effectGame) AddAccount(segment string, a registry.Account) {
	if e.derive {
		return
	}
	e.g.market.AddAccount(e.g.marketView.Offers().SegmentByID(segment), a, int64(e.g.marketView.Offers().EventOf(e.k)), int64(e.effect), e.g.tick)
}

func (e *effectGame) AddObjective(ov registry.ObjectiveValue) {
	e.g.objectives.add(ov, e.g.marketView.Offers().AnsweredAt(e.k), e.derive)
}

func (e *effectGame) UnlockActions(kinds []string) { e.g.availability.unlockActions(kinds) }

func (e *effectGame) UnlockSizes(boxID string, sizes []string) {
	e.g.availability.unlockSizes(boxID, sizes)
}

// UnlockModels marks the models shown; decoding leaves the shop to the
// hardware section, which holds it.
func (e *effectGame) UnlockModels(models []string) {
	if e.derive {
		return
	}
	e.g.hardware.Shop().UnlockModels(models)
}

// StartPush starts the push at once with no delay; a delayed one starts
// from an event-class queue entry derived from the accepted offer.
// @spec-link [[specification_offer_effects_registry]]
func (e *effectGame) StartPush(segment string, p registry.Push, delay time.Duration) {
	if e.derive || delay > 0 {
		return
	}
	g := e.g
	g.startPush(market.NewPushOrigin(market.OriginOffer, int64(e.k), int64(e.effect)), g.marketView.Offers().SegmentByID(segment), p)
}
