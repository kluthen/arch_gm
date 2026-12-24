package sim

// The player-facing joins (spec D644): the reads that join several owners, or
// need the coordinator's own state, for view, session, avail and content;
// never made per tick, each sorted by its callers. What a package's view
// answers stays there.
//
// @spec-link [[specification_sim_package_views]]
// @spec-link [[specification_sim_site_api]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]
// @spec-link [[module_simulation]]

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
	"github.com/kluthen/arch_gm/internal/sim/workloads"
)

// playerReads are the joins of the player-facing callers. It writes no state
// and hands none out (the view rule, owners.txt). Its pointers reach into the
// game's subsystems and own fields, never the game itself; the views are in
// named fields, their names not promoted.
// @spec-link [[specification_sim_join_reads]]
type playerReads struct {
	sc       *scenario.Scenario
	set      *registry.Set
	clock    *clock
	tick     *int64          // the game's
	actions  *[]queuedAction // queued for the tick the game is at
	optional *[]*optionalSection

	fleet      *boxes.Fleet
	hardware   *site.Hardware
	disk       *disks.Disks
	boxlife    *boxlife.Boxlife
	books      *books.Books
	monitoring *monitoring.Monitoring
	traffic    *traffic.Traffic
	workloads  *workloads.Workloads

	market market.View
	site   site.View
}

// newPlayerReads are a game's player-facing joins, handed the game's own
// fields and subsystems; the views are of them.
func newPlayerReads(sc *scenario.Scenario, set *registry.Set, c *clock, tick *int64, actions *[]queuedAction,
	optional *[]*optionalSection, fleet *boxes.Fleet, hardware *site.Hardware, disk *disks.Disks, life *boxlife.Boxlife,
	money *books.Books, mon *monitoring.Monitoring, tr *traffic.Traffic, wl *workloads.Workloads, mk market.View,
	siteView site.View) playerReads {
	return playerReads{sc: sc, set: set, clock: c, tick: tick, actions: actions, optional: optional, fleet: fleet,
		hardware: hardware, disk: disk, boxlife: life, books: money, monitoring: mon, traffic: tr, workloads: wl,
		market: mk, site: siteView}
}

// handsView is what a hardware action's model reads to tell whether it needs
// hands (registry.HardwareView): the site's view, and the reads that join the
// actions accepted for this tick.
type handsView struct {
	site.View
	playerReads
}

var _ registry.HardwareView = handsView{}

// NextCashCheck is the tick the cash checks next run at, as far as the
// state and the queued answers tell: the earlier of the next cash batch and
// the tick the queued answers apply at, when one of them accepts an offer
// with a cash effect, whose payment runs them then (spec D245).
func (v playerReads) NextCashCheck() int64 {
	next := v.books.NextCashBatch()
	for _, a := range *v.actions {
		if a.route == routeOffer && a.impl.(registry.OfferAction).Accepts() && v.hasCashEffect(a.target) {
			return min(next, *v.tick)
		}
	}
	return next
}

// hasCashEffect reports whether offer k has a cash effect.
func (v playerReads) hasCashEffect(k int) bool {
	return slices.ContainsFunc(v.market.Offers().Terms(k).Effects, func(ev registry.EffectValue) bool { return ev.Kind == effectCash })
}

// Upcoming is the cash movements due in the next 30 days that the company
// knows of (MS v0.3 §9.6), computed from the state as the game is at, never
// stored nor hashed: the active segments' subscription revenue (an
// estimate), the open invoices' payments and those of the current terms'
// invoices not yet issued (never a next term's, whose renewal is not
// known), the recurring expenses and payroll, the service fees of the
// lines in use and the support contracts, and the next 1st's hosting (an
// estimate).
// @spec-link [[rule_cash_timing_in_view]]
// @spec-link [[specification_contract_invoices_state]]
func (v playerReads) Upcoming() []ledger.Upcoming {
	c := ledger.Coming{At: *v.tick, DayCash: v.books.DayCash(), Expenses: v.books.Expenses(), Payroll: v.books.Payroll(), Fees: comingFees(v.sc, v.hardware, true)}
	for _, b := range v.sc.Architecture.Boxes {
		c.BoxLabels = append(c.BoxLabels, b.Label)
	}
	var unissued ledger.Open
	for i := range v.market.Segments().Len() {
		s := v.market.Segments().Seg(i)
		if !s.Active() {
			continue
		}
		label := v.sc.Customers.Segments[i].Label
		switch {
		case s.HasGroups():
			c.Anniversary = append(c.Anniversary, ledger.ComingGroups{ID: s.ID(), Label: label, Groups: s.Groups(), Price: s.Plan().Price})
		case s.IsContract():
			v.market.Accounts().Unissued(i, &unissued)
		default:
			c.Monthly = append(c.Monthly, ledger.ComingSegment{ID: s.ID(), Label: label, Customers: s.State().Customers, PricePerMonth: s.Spec().PricePerMonth})
		}
	}
	for _, list := range [][]ledger.Invoice{v.books.Invoices().List(), unissued.List()} {
		for _, inv := range list {
			p := v.market.Accounts().Paid(inv)
			c.Invoices = append(c.Invoices, ledger.ComingInvoice{Account: p.Account, Label: p.Label, Amount: inv.Amount, Due: inv.Due})
		}
	}
	return v.books.Ledger().Upcoming(c)
}

// ExpenseLines are the recurring expense lines: the scenario's in file
// order, then those offers added in acceptance order.
func (v playerReads) ExpenseLines() []scenario.Expense {
	return append(slices.Clone(v.sc.Economy.RecurringExpenses), v.books.AddedExpenses()...)
}

// Segments lists the segments, in scenario order.
func (v playerReads) Segments() []SegmentStatus {
	out := make([]SegmentStatus, v.market.Segments().Len())
	for i := range v.market.Segments().Len() {
		s := v.market.Segments().Seg(i)
		out[i] = SegmentStatus{
			ID: s.ID(), Customers: s.State().Customers, PricePerMonth: s.Spec().PricePerMonth, Active: s.Active(), MRR: s.MRR(),
			Won: s.State().Won, WonPush: s.WonPush(), WonOffer: s.WonOffer(), LostUnhappy: s.State().LostUnhappy, LostOther: s.State().LostOther,
			Remembered: s.State().Remembered, Worst: s.State().Worst, Grievances: s.State().Grievances, NotWon: s.State().NotWon,
		}
		if s.HasGroups() {
			out[i].Anniversary, out[i].Yearly = true, s.Plan().Yearly
			if s.Plan().Yearly {
				out[i].AnnualPrice = s.Plan().Price
			}
		}
		if s.IsContract() {
			out[i].Accounts = v.market.Accounts().Statuses(i)
		}
	}
	return out
}

// CallCount is the number of calls the scenario's call trees make, one per
// step of each tree in scenario.CallTrees' order: each segment's journeys,
// in scenario then file order, then the workloads in file order.
// @spec-link [[specification_omniscient_lanes_block]]
func (v playerReads) CallCount() int {
	n := 0
	segs := v.market.Segments()
	for i := range segs.Len() {
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			n += sv.Journey(k).PathLen()
		}
	}
	for i := range v.workloads.Len() {
		n += len(v.workloads.Workload(i).Path())
	}
	return n
}

// AddCallRates adds the last tick's calls per second offered to and
// admitted by each call's box to offered and admitted, both CallCount
// long, in CallCount's order. A running push's copy of a journey adds to
// its journey's calls; a segment not active adds nothing.
// @spec-link [[specification_omniscient_lanes_block]]
func (v playerReads) AddCallRates(offered, admitted []float64) {
	add := func(at int, h handle) {
		o := v.traffic.Result(h)
		if o == nil {
			return
		}
		for k := range o.Boxes {
			b := &o.Boxes[k]
			offered[at+k] += b.Arrivals
			admitted[at+k] += b.Admitted
		}
	}
	at := 0
	segs := v.market.Segments()
	segAt := make([]int, segs.Len())
	for i := range segs.Len() {
		segAt[i] = at
		sv := segs.Seg(i)
		for k := range sv.JourneyCount() {
			j := sv.Journey(k)
			add(at, j.Tree())
			at += j.PathLen()
		}
	}
	pushes := v.market.Pushes()
	for n := range pushes.PushCount() {
		p := pushes.PushAt(n)
		jat := segAt[p.Segment()]
		for k := range p.JourneyCount() {
			add(jat, p.Tree(k))
			jat += p.Journey(k).PathLen()
		}
	}
	for i := range v.workloads.Len() {
		w := v.workloads.Workload(i)
		add(at, w.Tree())
		at += len(w.Path())
	}
}

// StorageSoFar is cloud object storage box i's charge so far this month,
// the month-to-date estimate of its bill on the 1st (MS v0.5 §21.1): its
// stored GB-days counted this month over the month's days, times its
// size's price per GB-month, rounded down to the micro-unit as the bill
// is. False for any other box, and while no day of the month has been
// counted yet.
// @spec-link [[specification_v05_view_documents]]
func (v playerReads) StorageSoFar(i int) (money.Amount, bool) {
	if gbDays, ok := v.disk.GBDaysOf(i); ok {
		now := v.clock.Instant(*v.tick).UTC()
		month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		from := max(month.Unix(), v.clock.Start())
		if now.Unix()/secondsPerDay <= from/secondsPerDay {
			return 0, false // no 00:00 counted this month since the start
		}
		days := float64(month.AddDate(0, 1, 0).Sub(month) / (24 * time.Hour))
		price := v.fleet.SizeOf(v.fleet.BilledSize(i)).PriceGBMonth
		return money.Amount(math.Floor(gbDays / days * float64(price))), true
	}
	return 0, false
}

// BoxCause is why box i is down or does not serve, read by the omniscient
// view: array_lost when its array is lost, else part when every one of its
// power supplies has failed, else power when its site is off, else crash;
// unreachable for an up site box a caller cannot reach; empty otherwise.
func (v playerReads) BoxCause(i int) string {
	if v.fleet.State(i) == registry.BoxUp && v.hardware.Power().Place(i) != outside && !v.boxlife.Serves(i) {
		return site.CauseUnreachable
	}
	if v.fleet.State(i) != registry.BoxDown {
		return ""
	}
	if v.boxlife.Encrypted(i) {
		return site.CauseEncrypted
	}
	return v.hardware.Power().HardwareCause(i)
}

// TicketTerms are what a ticket on part i opened at the tick the game is at
// would be: its supplier and the instant it is expected by; false for a
// part with no supplier.
func (v playerReads) TicketTerms(i int) (SupplierRef, time.Time, bool) {
	return v.hardware.Tickets().TicketTerms(i, *v.tick)
}

// PlayerSite is the site the player is on, −1 when elsewhere or travelling,
// a trip accepted for this tick included: what a precondition reads.
func (v playerReads) PlayerSite() int {
	if _, _, ok := v.plannedTrip(); ok {
		return outside
	}
	return v.site.PlayerAt()
}

// Trip is the site the player is travelling to, and whether they are, a
// trip accepted for this tick included.
func (v playerReads) Trip() (site int, travelling bool) {
	dest, _, ok := v.plannedTrip()
	return dest, ok
}

// Doers are who may do a repair needing hands on site k now, in the
// owner's order, the default first: the player on the site; the site's
// remote hands; the player from afar, travelling there (not while on
// their way to another site, a trip never being redirected); the site's
// contractor (MS v0.4 §9.2).
func (v playerReads) Doers(k int) []Doer {
	st := &v.sc.Hardware.Sites[k]
	dest, arrive, travelling := v.plannedTrip()
	onSite := !travelling && v.site.PlayerAt() == k
	var out []Doer
	if onSite {
		out = append(out, Doer{ID: registry.DoerSelf})
	}
	if st.RemoteHands != nil {
		out = append(out, Doer{ID: registry.DoerRemoteHands, Cost: *st.RemoteHands})
	}
	switch {
	case onSite:
	case !travelling:
		out = append(out, Doer{ID: registry.DoerSelf, Delay: int64(st.Travel.Time.Seconds()), Cost: st.Travel.Cost})
	case dest == k:
		out = append(out, Doer{ID: registry.DoerSelf, Delay: arrive - *v.tick})
	}
	if st.Contractor != nil {
		out = append(out, Doer{ID: registry.DoerContractor, Cost: *st.Contractor})
	}
	return out
}

// plannedTrip is the player's trip: the one in progress or, failing one,
// the first accepted for this tick and not yet applied (a go_on_site, or
// an action by the player from afar), with its destination and arrival.
func (v playerReads) plannedTrip() (dest int, arrive int64, ok bool) {
	s := v.site
	if !s.HasHardware() {
		return 0, 0, false
	}
	if dest, arrive, ok := s.TripUnderWay(); ok {
		return dest, arrive, true
	}
	for i := range *v.actions {
		a := &(*v.actions)[i]
		if a.route != routeHardware {
			continue
		}
		if k, starts := v.startsTrip(a); starts {
			return k, *v.tick + s.TravelTicks(k), true
		}
	}
	return 0, 0, false
}

// startsTrip tells whether a queued hardware action, applied with the
// player where they are, starts a trip, and to which site.
func (v playerReads) startsTrip(a *queuedAction) (int, bool) {
	if _, ok := a.impl.(registry.TripAction); ok {
		return a.target, true
	}
	by, ok := v.handsBy(a.impl, a.Params)
	if !ok || by != registry.DoerSelf {
		return 0, false
	}
	k := v.site.SiteOf(a.targetKind, a.target)
	return k, k != v.site.PlayerAt()
}

// Spares is site k's spares of the model less those the actions accepted
// for this tick, or waiting for the player's arrival, will take.
func (v playerReads) Spares(k int, model string) int64 {
	s := v.hardware
	m, _ := s.Shop().ModelIndex(model)
	n := s.Orders().SpareCount(k, m)
	take := func(impl registry.Action, tk registry.TargetKind, target int, p registry.Block) {
		if id, ok := v.takesSpare(impl, p); ok && id == model && s.Power().TargetSite(tk, target) == k {
			n--
		}
	}
	for i := range *v.actions {
		if a := &(*v.actions)[i]; a.route == routeHardware {
			take(a.impl, a.targetKind, a.target, a.Params)
		}
	}
	for _, a := range s.Player().Waiting() {
		take(v.actionImpl(a.Kind), a.TargetKind, a.Target, a.Params)
	}
	return n
}

// handsBy is the doer of a hardware action with its parameters, and
// whether it needs one: it takes ParamBy, and its model does not make it
// hands-free (a line).
func (v playerReads) handsBy(impl registry.Action, p registry.Block) (string, bool) {
	by, ok := p[registry.ParamBy]
	if !ok {
		return "", false
	}
	if ma, model := impl.(registry.ModelAction); model && ma.HandsFree(handsView{v.site, v}, p) {
		return "", false
	}
	return by.Text, true
}

// takesSpare tells whether a hardware action with its parameters takes a
// spare from its target's site, and of which model: one needing hands
// with a model.
func (v playerReads) takesSpare(impl registry.Action, p registry.Block) (string, bool) {
	if _, hands := v.handsBy(impl, p); !hands {
		return "", false
	}
	m, ok := p[registry.ParamModel]
	return m.Text, ok
}

// actionImpl is the registered action of that kind.
func (v playerReads) actionImpl(kind string) registry.Action {
	e, err := v.set.Actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Impl
}

// InPlayerView reports whether observable i is in the player view now:
// something monitors it, whether or not its value arrives.
// @spec-link [[specification_sim_figure_access]]
func (v playerReads) InPlayerView(i int) bool { return v.monitoring.InPlayerView(i, *v.tick) }

// Reading is the player's read of observable i now, between two ticks: its
// value, and how it arrives (monitoring's gate). A box's sensor readings do
// not arrive for a minute that ended while the player could not reach the
// box, a hardware sensor's while the player cannot reach its site.
// @spec-link [[specification_sim_figure_access]]
func (v playerReads) Reading(i int) (Value, Answer) { return v.monitoring.Read(i, *v.tick) }

// Value is Reading's value alone, no data whenever it does not arrive.
func (v playerReads) Value(i int) Value {
	val, _ := v.Reading(i)
	return val
}

// OmniscientValue is observable i's value now, between two ticks, as the
// omniscient view holds it: the readings whatever the player's reach.
func (v playerReads) OmniscientValue(i int) Value { return v.monitoring.OmniscientRead(i, *v.tick) }

// CheckCondition checks a condition in the player scope,
// CheckConditionIn(text, false). The session's check of alert_set and the
// alert engine both call it, so a condition accepted at submission always
// applies and an alert rule never watches an omniscient-only observable.
// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
func (v playerReads) CheckCondition(text string) (Condition, error) {
	return v.monitoring.CheckPlayer(text, *v.tick)
}

// CheckConditionIn checks a condition in a scope, in this order: its
// syntax (invalid_condition); its name, an observable of the scope
// (unknown_observable); its limit, which fits the observable's unit, or
// =nodata, on an observable that can lack data (invalid_condition). The
// player scope (omniscient false) holds the figures in the player view now;
// the omniscient scope holds every observable.
// @spec-link [[specification_alert_conditions]]
func (v playerReads) CheckConditionIn(text string, omniscient bool) (Condition, error) {
	if omniscient {
		return v.monitoring.CheckOmniscient(text)
	}
	return v.CheckCondition(text)
}

// HasDurability tells whether the game has the durability section: the
// scenario uses backups.
func (v playerReads) HasDurability() bool { return slices.Contains(*v.optional, durabilitySection) }

// EffectInfo is one of an offer's effects, as the views read it: its kind,
// its fields and the server's sentence describing it.
type EffectInfo struct {
	Kind   string
	Params registry.Block
	Text   string
}

// effectInfos are offer k's effects in words.
// @spec-link [[specification_offer_effects_registry]]
func (v playerReads) effectInfos(k int) []EffectInfo {
	var out []EffectInfo
	for _, ev := range v.market.Offers().Terms(k).Effects {
		e, err := v.set.Effects.Lookup(ev.Kind)
		if err != nil {
			continue
		}
		out = append(out, EffectInfo{Kind: ev.Kind, Params: ev.Params, Text: e.Impl.Text(ev.Params, gameNames{v.sc, v.market})})
	}
	return out
}

// OfferInfo is one offer that has opened, as the views read it: the market's
// figures, and its effects in words.
type OfferInfo struct {
	market.OfferInfo
	Effects []EffectInfo // in order, each with its sentence
}

// Offers lists every offer that has opened, in opening order, each with its
// effects in words: a join of the market's figures and the effects' texts.
//
// @spec-link [[specification_offer_state]]
func (v playerReads) Offers() []OfferInfo {
	infos := v.market.Offers().Infos()
	out := make([]OfferInfo, len(infos))
	for k := range infos {
		out[k] = OfferInfo{OfferInfo: infos[k], Effects: v.effectInfos(k)}
	}
	return out
}
