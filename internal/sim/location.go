package sim

// @spec-link [[specification_player_location_state]]
// @spec-link [[rule_player_location]]
// @spec-link [[rule_go_on_site_action]]
// @spec-link [[rule_who_acts_on_a_repair]]
// @spec-link [[rule_wait_returns_on_arrival]]
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[api_hardware_listing_options]]

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// NoticeArrivedOnSite is the notice of the player's arrival on a site.
const NoticeArrivedOnSite NoticeKind = "arrived_on_site"

// trip is the player's trip in progress: its destination, its start and
// arrival ticks, and the actions by the player that apply on arrival, in
// acceptance order.
type trip struct {
	dest          int
	start, arrive int64
	then          []thenAction
}

// thenAction is an action needing hands, accepted by the player from afar,
// that applies on their arrival: its kind, its target and its parameters
// as checked.
type thenAction struct {
	kind       string
	targetKind registry.TargetKind
	target     int
	params     registry.Block
}

// Doer is one who may do a repair needing hands on a site now, as the
// listing offers it: self, remote_hands or contractor; Delay is the whole
// seconds until the action applies (0 at once, the travel time, or what is
// left of it, for the player from afar) and Cost what it books (the
// travel cost for a trip it starts, 0.00 for the player on site or on
// their way there).
type Doer struct {
	ID    string
	Delay int64
	Cost  money.Amount
}

// PlayerSite is the site the player is on, −1 when elsewhere or travelling,
// a trip accepted for this tick included: what a precondition reads.
func (g *Game) PlayerSite() int {
	if g.hw == nil {
		return outside
	}
	if _, _, ok := g.plannedTrip(); ok {
		return outside
	}
	return g.hw.playerAt
}

// Trip is the site the player is travelling to, and whether they are, a
// trip accepted for this tick included.
func (g *Game) Trip() (site int, travelling bool) {
	dest, _, ok := g.plannedTrip()
	return dest, ok
}

// LastArrival is the tick of the player's last arrival on a site, −1 for
// none: what the wait's reason arrived reads.
func (g *Game) LastArrival() int64 {
	if g.hw == nil {
		return -1
	}
	return g.hw.lastArrival
}

// ArrivedSince reports whether the player reached a site at or after tick
// since.
func (g *Game) ArrivedSince(since int64) bool {
	a := g.LastArrival()
	return a >= 0 && a >= since
}

// Doers are who may do a repair needing hands on site k now, in the
// owner's order, the default first: the player on the site; the site's
// remote hands; the player from afar, travelling there (not while on
// their way to another site, a trip never being redirected); the site's
// contractor (MS v0.4 §9.2).
func (g *Game) Doers(k int) []Doer {
	st := &g.sc.Hardware.Sites[k]
	dest, arrive, travelling := g.plannedTrip()
	onSite := !travelling && g.hw.playerAt == k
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
		out = append(out, Doer{ID: registry.DoerSelf, Delay: arrive - g.tick})
	}
	if st.Contractor != nil {
		out = append(out, Doer{ID: registry.DoerContractor, Cost: *st.Contractor})
	}
	return out
}

// plannedTrip is the player's trip: the one in progress or, failing one,
// the first accepted for this tick and not yet applied (a go_on_site, or
// an action by the player from afar), with its destination and arrival.
func (g *Game) plannedTrip() (dest int, arrive int64, ok bool) {
	if g.hw == nil {
		return 0, 0, false
	}
	if tr := g.hw.trip; tr != nil {
		return tr.dest, tr.arrive, true
	}
	for i := range g.actions {
		a := &g.actions[i]
		if a.route != routeHardware {
			continue
		}
		if k, starts := g.startsTrip(a); starts {
			return k, g.tick + g.travelTicks(k), true
		}
	}
	return 0, 0, false
}

// startsTrip tells whether a queued hardware action, applied with the
// player where they are, starts a trip, and to which site.
func (g *Game) startsTrip(a *queuedAction) (int, bool) {
	if _, ok := a.impl.(registry.TripAction); ok {
		return a.target, true
	}
	by, ok := g.handsBy(a.impl, a.Params)
	if !ok || by != registry.DoerSelf {
		return 0, false
	}
	k := g.targetSite(a.targetKind, a.target)
	return k, k != g.hw.playerAt
}

// SiteOf is the site of a hardware action's target, its index among the
// sites: the site itself, a part's site or its box's, a box's; −1 for a
// box with no site.
func (g *Game) SiteOf(kind registry.TargetKind, target int) int { return g.targetSite(kind, target) }

// travelTicks is site k's travel time in ticks.
func (g *Game) travelTicks(k int) int64 {
	return int64(g.sc.Hardware.Sites[k].Travel.Time.Seconds())
}

// targetSite is the site of a hardware action's target: the site itself,
// a part's site or its box's, a box's, outside for a box with no site.
func (g *Game) targetSite(kind registry.TargetKind, target int) int {
	switch kind {
	case registry.TargetSite:
		return target
	case registry.TargetBox:
		return g.hw.siteOf[target]
	case registry.TargetPart:
		p := &g.hw.parts[target]
		if p.place == registry.PlaceSite {
			return p.at
		}
		return g.hw.siteOf[p.at]
	}
	panic(fmt.Sprintf("sim: a hardware target of kind %v", kind))
}

// hardwareTarget finds a hardware action's target by its id, among the
// kinds the action takes: a box, a site or a part.
func (g *Game) hardwareTarget(id string, kinds []registry.TargetKind) (registry.TargetKind, int, bool) {
	if g.hw == nil {
		return 0, 0, false
	}
	if i, ok := g.boxByID[id]; ok && slices.Contains(kinds, registry.TargetBox) {
		return registry.TargetBox, i, true
	}
	if k, ok := g.siteIndex(id); ok && slices.Contains(kinds, registry.TargetSite) {
		return registry.TargetSite, k, true
	}
	if i, ok := g.hw.partByID[id]; ok && slices.Contains(kinds, registry.TargetPart) {
		return registry.TargetPart, i, true
	}
	return 0, 0, false
}

// applyHardwareAction applies a hardware action accepted for this tick.
// One needing hands goes by its doer: the player on the target's site, the
// remote hands or the contractor apply it at once, the last two booking
// their cost; the player from afar joins the trip under way there, or
// starts one, and it applies on arrival.
func (g *Game) applyHardwareAction(kind string, h registry.HardwareAction, tk registry.TargetKind, target int, p registry.Block) {
	by, needsHands := g.handsBy(h, p)
	if !needsHands {
		if _, given := p[registry.ParamBy]; given {
			p = maps.Clone(p)
			delete(p, registry.ParamBy)
		}
		h.ApplyOn(&entryGame{g: g, player: true, kind: kind}, tk, target, p)
		return
	}
	k := g.targetSite(tk, target)
	st := &g.sc.Hardware.Sites[k]
	switch by {
	case registry.DoerRemoteHands:
		g.intervention(ledger.KindRemoteHandsFee, k, st.RemoteHands)
	case registry.DoerContractor:
		g.intervention(ledger.KindContractorFee, k, st.Contractor)
	case registry.DoerSelf:
		if g.hw.trip == nil && g.hw.playerAt == k {
			break
		}
		if g.hw.trip == nil {
			g.startTrip(k)
		}
		if g.hw.trip.dest != k {
			panic(fmt.Sprintf("sim: %s by self on site %d while travelling to %d", kind, k, g.hw.trip.dest))
		}
		g.hw.trip.then = append(g.hw.trip.then, thenAction{kind: kind, targetKind: tk, target: target, params: p})
		return
	default:
		panic(fmt.Sprintf("sim: %s by %q", kind, by))
	}
	h.ApplyOn(&entryGame{g: g, player: true, kind: kind}, tk, target, p)
}

// intervention books a doer's cost on site k at the tick being processed.
func (g *Game) intervention(kind string, k int, cost *money.Amount) {
	st := &g.sc.Hardware.Sites[k]
	if cost == nil {
		panic(fmt.Sprintf("sim: %s on site %s, which has none", kind, st.ID))
	}
	_, failures := g.ledger.Intervention(g.tick, kind, st.ID, st.Label, *cost)
	g.cash.add(failures)
}

// GoOnSite starts the player's trip to the site.
func (e *entryGame) GoOnSite(site int) { e.g.startTrip(site) }

// startTrip starts the player's trip to site k at the tick being
// processed: its travel cost booked, the player elsewhere, the arrival the
// travel time later. A trip under way is a bug: the listing offers none.
func (g *Game) startTrip(k int) {
	hw := g.hw
	if hw.trip != nil {
		panic(fmt.Sprintf("sim: a trip to site %d while travelling to %d", k, hw.trip.dest))
	}
	st := &g.sc.Hardware.Sites[k]
	_, failures := g.ledger.Travel(g.tick, st.ID, st.Label, st.Travel.Cost)
	g.cash.add(failures)
	hw.trip = &trip{dest: k, start: g.tick, arrive: g.tick + g.travelTicks(k)}
	hw.playerAt = outside
	g.planHardware()
}

func dueArrival(g *Game, t int64, q []entry) []entry {
	if tr := g.hw.trip; tr != nil && tr.arrive == t {
		q = append(q, entry{class: classCompletion, seq: g.hardwareSeq(rankArrival), gen: 0})
	}
	return q
}

// applyArrival puts the player on the trip's destination, notices it, then
// applies each action waiting for the arrival, in acceptance order, by the
// player on site.
func applyArrival(g *Game, t, _ int64) {
	hw := g.hw
	tr := hw.trip
	if tr == nil || tr.arrive != t {
		return
	}
	hw.trip, hw.playerAt, hw.lastArrival = nil, tr.dest, t
	st := &g.sc.Hardware.Sites[tr.dest]
	g.notify(NoticeArrivedOnSite, Info, "You are on site at "+st.Label+".", Field{"site", st.ID})
	for _, a := range tr.then {
		e, err := g.set.Actions.Lookup(a.kind)
		if err != nil {
			panic(fmt.Sprintf("sim: an action on arrival: %v", err))
		}
		e.Impl.(registry.HardwareAction).ApplyOn(&entryGame{g: g, player: true, kind: a.kind}, a.targetKind, a.target, a.params)
	}
}

func nextArrival(g *Game) int64 {
	if tr := g.hw.trip; tr != nil {
		return tr.arrive
	}
	return -1
}

// encodeLocation writes the location's part of the hardware section: the
// player's site (−1 for elsewhere), then whether a trip is under way and,
// when one is, its destination, start and arrival ticks and its actions on
// arrival, length-prefixed, each its kind, its target's kind and index
// and its parameters; then the last arrival's tick (−1 for none).
func (g *Game) encodeLocation(e *encoder) {
	hw := g.hw
	e.int(int64(hw.playerAt))
	e.bool(hw.trip != nil)
	if tr := hw.trip; tr != nil {
		e.int(int64(tr.dest))
		e.int(tr.start)
		e.int(tr.arrive)
		e.int(int64(len(tr.then)))
		for _, a := range tr.then {
			e.string(a.kind)
			e.byte(uint8(a.targetKind))
			e.int(int64(a.target))
			g.encodeActionParams(e, a.kind, a.params)
		}
	}
	e.int(hw.lastArrival)
}

// encodeActionParams writes an action's parameters in its specification's
// order: per parameter whether it is given and, when it is, its canonical
// text, an integer in decimal and any other value as it is written.
func (g *Game) encodeActionParams(e *encoder, kind string, p registry.Block) {
	for _, s := range g.actionSpec(kind) {
		v, ok := p[s.Name]
		e.bool(ok)
		if !ok {
			continue
		}
		switch v.Type {
		case registry.Integer:
			e.string(strconv.FormatInt(v.Int, 10))
		case registry.Identifier, registry.Enum, registry.Text:
			e.string(v.Text)
		case registry.Boolean:
			e.string(strconv.FormatBool(v.Bool))
		default:
			panic(fmt.Sprintf("sim: an action parameter %s of type %v", s.Name, v.Type))
		}
	}
}

// actionSpec is the action kind's parameter specification.
func (g *Game) actionSpec(kind string) registry.Spec {
	e, err := g.set.Actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Params
}

// decodeLocation reads the location's part of the hardware section,
// refusing a site, a tick, an action or a parameter out of range.
func (g *Game) decodeLocation(d *decoder) {
	hw := g.hw
	sites := int64(len(g.sc.Hardware.Sites))
	at := d.int()
	if d.err == nil && (at < outside || at >= sites) {
		d.fail("the player on site %d", at)
		return
	}
	hw.playerAt, hw.trip = int(at), nil
	if d.bool() {
		tr, ok := g.decodeTrip(d, at, sites)
		if !ok {
			return
		}
		hw.trip = tr
	}
	hw.lastArrival = d.int()
	if d.err == nil && (hw.lastArrival < -1 || hw.lastArrival > g.tick) {
		d.fail("the last arrival at %d", hw.lastArrival)
	}
}

// decodeTrip reads the player's trip, with the player at at (outside on a
// trip), and the actions waiting for its arrival. It reports false when
// decoding stopped before its end.
func (g *Game) decodeTrip(d *decoder, at, sites int64) (*trip, bool) {
	tr := &trip{dest: int(d.int()), start: d.int(), arrive: d.int()}
	if d.err == nil && (tr.dest < 0 || int64(tr.dest) >= sites || at != outside ||
		tr.start > g.tick || tr.start < 0 || tr.arrive < g.tick || tr.arrive <= tr.start) {
		d.fail("a trip to site %d from %d to %d", tr.dest, tr.start, tr.arrive)
		return nil, false
	}
	n := d.count(1)
	for range n {
		a, ok := g.decodeThen(d, tr.dest)
		if !ok {
			return nil, false
		}
		tr.then = append(tr.then, a)
	}
	return tr, true
}

// decodeThen reads an action waiting for the player's arrival on site
// dest: a hardware action needing hands, by the player, on a target there.
func (g *Game) decodeThen(d *decoder, dest int) (thenAction, bool) {
	a := thenAction{kind: d.string(), targetKind: registry.TargetKind(d.byte()), target: int(d.int())}
	if d.err != nil {
		return a, false
	}
	e, err := g.set.Actions.Lookup(a.kind)
	if err != nil || registry.RouteOf(e.Impl) != registry.RouteHardware ||
		!slices.Contains(e.Impl.(registry.HardwareAction).Targets(), a.targetKind) || !g.inRange(a.targetKind, a.target) ||
		g.targetSite(a.targetKind, a.target) != dest {
		d.fail("an action %q on arrival, on %v %d", a.kind, a.targetKind, a.target)
		return a, false
	}
	raw := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}
	for _, s := range e.Params {
		if !d.bool() {
			continue
		}
		r := registry.Raw{Kind: registry.RawString, Text: d.string()}
		switch s.Type {
		case registry.Integer:
			r.Kind = registry.RawNumber
		case registry.Boolean:
			r.Kind = registry.RawBool
		}
		raw.Fields[s.Name] = r
	}
	if d.err != nil {
		return a, false
	}
	p, errs := e.Params.Check(raw)
	if len(errs) > 0 || p[registry.ParamBy].Text != registry.DoerSelf {
		d.fail("an action %q on arrival: its parameters", a.kind)
		return a, false
	}
	a.params = p
	return a, true
}

// inRange tells whether target is an index of its kind's list.
func (g *Game) inRange(kind registry.TargetKind, target int) bool {
	var n int
	switch kind {
	case registry.TargetBox:
		n = len(g.boxes)
	case registry.TargetSite:
		n = len(g.sc.Hardware.Sites)
	case registry.TargetPart:
		n = len(g.hw.parts)
	}
	return target >= 0 && target < n
}
