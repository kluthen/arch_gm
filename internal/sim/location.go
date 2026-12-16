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
	"github.com/kluthen/arch_gm/internal/sim/books"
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
	if g.hardware.hw == nil {
		return outside
	}
	if _, _, ok := g.plannedTrip(); ok {
		return outside
	}
	return g.hardware.hw.playerAt
}

// Trip is the site the player is travelling to, and whether they are, a
// trip accepted for this tick included.
func (g *Game) Trip() (site int, travelling bool) {
	dest, _, ok := g.plannedTrip()
	return dest, ok
}

// LastArrival is the tick of the player's last arrival on a site, −1 for
// none: what the wait's reason arrived reads.
func (g *Game) LastArrival() int64 { return g.hardware.lastArrival() }

func (s *siteHardware) lastArrival() int64 {
	if s.hw == nil {
		return -1
	}
	return s.hw.lastArrival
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
	onSite := !travelling && g.hardware.hw.playerAt == k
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
	s := &g.hardware
	if s.hw == nil {
		return 0, 0, false
	}
	if tr := s.hw.trip; tr != nil {
		return tr.dest, tr.arrive, true
	}
	for i := range g.actions {
		a := &g.actions[i]
		if a.route != routeHardware {
			continue
		}
		if k, starts := g.startsTrip(a); starts {
			return k, g.tick + s.travelTicks(k), true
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
	k := g.hardware.targetSite(a.targetKind, a.target)
	return k, k != g.hardware.hw.playerAt
}

// SiteOf is the site of a hardware action's target, its index among the
// sites: the site itself, a part's site or its box's, a box's; −1 for a
// box with no site.
func (g *Game) SiteOf(kind registry.TargetKind, target int) int {
	return g.hardware.targetSite(kind, target)
}

// travelTicks is site k's travel time in ticks.
func (s *siteHardware) travelTicks(k int) int64 {
	return int64(s.block.Sites[k].Travel.Time.Seconds())
}

// targetSite is the site of a hardware action's target: the site itself,
// a part's site or its box's, a box's, outside for a box with no site.
func (s *siteHardware) targetSite(kind registry.TargetKind, target int) int {
	switch kind {
	case registry.TargetSite:
		return target
	case registry.TargetBox:
		return s.place(target)
	case registry.TargetPart:
		p := &s.hw.parts[target]
		if p.place == registry.PlaceSite {
			return p.at
		}
		return s.place(p.at)
	}
	panic(fmt.Sprintf("sim: a hardware target of kind %v", kind))
}

// hardwareTarget finds a hardware action's target by its id, among the
// kinds the action takes: a box, a site or a part.
func (s *siteHardware) hardwareTarget(id string, kinds []registry.TargetKind) (registry.TargetKind, int, bool) {
	if s.hw == nil {
		return 0, 0, false
	}
	if i, ok := s.boxes.Index(id); ok && slices.Contains(kinds, registry.TargetBox) {
		return registry.TargetBox, i, true
	}
	if k, ok := s.siteIndex(id); ok && slices.Contains(kinds, registry.TargetSite) {
		return registry.TargetSite, k, true
	}
	if i, ok := s.hw.partByID[id]; ok && slices.Contains(kinds, registry.TargetPart) {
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
	k := g.hardware.targetSite(tk, target)
	st := &g.sc.Hardware.Sites[k]
	switch by {
	case registry.DoerRemoteHands:
		g.intervention(ledger.KindRemoteHandsFee, k, st.RemoteHands)
	case registry.DoerContractor:
		g.intervention(ledger.KindContractorFee, k, st.Contractor)
	case registry.DoerSelf:
		n := len(g.hardware.Facts())
		if waits, started := g.hardware.awaitArrival(k, thenAction{kind: kind, targetKind: tk, target: target, params: p}, g.tick, &g.books); waits {
			if started {
				g.afterSite(n)
			}
			return
		}
	default:
		panic(fmt.Sprintf("sim: %s by %q", kind, by))
	}
	h.ApplyOn(&entryGame{g: g, player: true, kind: kind}, tk, target, p)
}

// awaitArrival puts action a, by the player on site k, on the trip there
// at tick t, starting the trip when none is under way (started), and
// reports waits; not, the trip left as it is, when the player is on site k
// already and the action applies at once.
func (s *siteHardware) awaitArrival(k int, a thenAction, t int64, b *books.Books) (waits, started bool) {
	hw := s.hw
	if hw.trip == nil && hw.playerAt == k {
		return false, false
	}
	if hw.trip == nil {
		s.startTrip(k, t, b)
		started = true
	}
	if hw.trip.dest != k {
		panic(fmt.Sprintf("sim: %s by self on site %d while travelling to %d", a.kind, k, hw.trip.dest))
	}
	hw.trip.then = append(hw.trip.then, a)
	return true, started
}

// intervention books a doer's cost on site k at the tick being processed.
func (g *Game) intervention(kind ledger.EntryKind, k int, cost *money.Amount) {
	st := &g.sc.Hardware.Sites[k]
	if cost == nil {
		panic(fmt.Sprintf("sim: %s on site %s, which has none", kind, st.ID))
	}
	_, failures := g.books.Ledger().Intervention(g.tick, kind, st.ID, st.Label, *cost)
	g.books.AddCash(failures)
}

// GoOnSite starts the player's trip to the site.
func (e *entryGame) GoOnSite(site int) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.startTrip(site, e.g.tick, &e.g.books)
	e.g.afterSite(n)
}

// startTrip starts the player's trip to site k at tick t: its travel cost
// booked in the books, the player elsewhere, the arrival the travel time
// later. A trip under way is a bug: the listing offers none.
func (s *siteHardware) startTrip(k int, t int64, b *books.Books) {
	hw := s.hw
	if hw.trip != nil {
		panic(fmt.Sprintf("sim: a trip to site %d while travelling to %d", k, hw.trip.dest))
	}
	st := &s.block.Sites[k]
	_, failures := b.Ledger().Travel(t, st.ID, st.Label, st.Travel.Cost)
	b.AddCash(failures)
	hw.trip = &trip{dest: k, start: t, arrive: t + s.travelTicks(k)}
	hw.playerAt = outside
}

func dueArrival(s *siteHardware, t int64, q []entry) []entry {
	if tr := s.hw.trip; tr != nil && tr.arrive == t {
		q = append(q, entry{kind: entryArrival})
	}
	return q
}

// applyArrival puts the player on the trip's destination. Its facts: the
// notice, then the player arrived with the actions waiting for it, which the
// coordinator applies in acceptance order, by the player on site.
func applyArrival(s *siteHardware, t, _ int64) {
	hw := s.hw
	tr := hw.trip
	if tr == nil || tr.arrive != t {
		return
	}
	hw.trip, hw.playerAt, hw.lastArrival = nil, tr.dest, t
	st := &s.block.Sites[tr.dest]
	s.facts = append(s.facts, noticeFactOf(NoticeArrivedOnSite, Info, "You are on site at "+st.Label+".", Field{Name: "site", Value: st.ID}),
		fact{kind: factArrived, at: tr.dest, then: tr.then})
}

func nextArrival(s *siteHardware) int64 {
	if tr := s.hw.trip; tr != nil {
		return tr.arrive
	}
	return -1
}

// encodeLocation writes the location's part of the hardware section: the
// player's site (−1 for elsewhere), then whether a trip is under way and,
// when one is, its destination, start and arrival ticks and its actions on
// arrival, length-prefixed, each its kind, its target's kind and index
// and its parameters; then the last arrival's tick (−1 for none).
func (s *siteHardware) encodeLocation(e *encoder) {
	hw := s.hw
	e.Int(int64(hw.playerAt))
	e.Bool(hw.trip != nil)
	if tr := hw.trip; tr != nil {
		e.Int(int64(tr.dest))
		e.Int(tr.start)
		e.Int(tr.arrive)
		e.Int(int64(len(tr.then)))
		for _, a := range tr.then {
			e.String(a.kind)
			e.Byte(uint8(a.targetKind))
			e.Int(int64(a.target))
			s.encodeActionParams(e, a.kind, a.params)
		}
	}
	e.Int(hw.lastArrival)
}

// encodeActionParams writes an action's parameters in its specification's
// order: per parameter whether it is given and, when it is, its canonical
// text, an integer in decimal and any other value as it is written.
func (s *siteHardware) encodeActionParams(e *encoder, kind string, p registry.Block) {
	for _, sp := range s.actionSpec(kind) {
		v, ok := p[sp.Name]
		e.Bool(ok)
		if !ok {
			continue
		}
		switch v.Type {
		case registry.Integer:
			e.String(strconv.FormatInt(v.Int, 10))
		case registry.Identifier, registry.Enum, registry.Text:
			e.String(v.Text)
		case registry.Boolean:
			e.String(strconv.FormatBool(v.Bool))
		default:
			panic(fmt.Sprintf("sim: an action parameter %s of type %v", sp.Name, v.Type))
		}
	}
}

// actionSpec is the action kind's parameter specification.
func (s *siteHardware) actionSpec(kind string) registry.Spec {
	e, err := s.actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Params
}

// decodeLocation reads the location's part of the hardware section at tick
// now, refusing a site, a tick, an action or a parameter out of range.
func (s *siteHardware) decodeLocation(d *decoder, now int64) {
	hw := s.hw
	sites := int64(len(s.block.Sites))
	at := d.Int()
	if d.Err() == nil && (at < outside || at >= sites) {
		d.Fail("the player on site %d", at)
		return
	}
	hw.playerAt, hw.trip = int(at), nil
	if d.Bool() {
		tr, ok := s.decodeTrip(d, at, sites, now)
		if !ok {
			return
		}
		hw.trip = tr
	}
	hw.lastArrival = d.Int()
	if d.Err() == nil && (hw.lastArrival < -1 || hw.lastArrival > now) {
		d.Fail("the last arrival at %d", hw.lastArrival)
	}
}

// decodeTrip reads the player's trip, with the player at at (outside on a
// trip), and the actions waiting for its arrival. It reports false when
// decoding stopped before its end.
func (s *siteHardware) decodeTrip(d *decoder, at, sites, now int64) (*trip, bool) {
	tr := &trip{dest: int(d.Int()), start: d.Int(), arrive: d.Int()}
	if d.Err() == nil && (tr.dest < 0 || int64(tr.dest) >= sites || at != outside ||
		tr.start > now || tr.start < 0 || tr.arrive < now || tr.arrive <= tr.start) {
		d.Fail("a trip to site %d from %d to %d", tr.dest, tr.start, tr.arrive)
		return nil, false
	}
	n := d.Count(1)
	for range n {
		a, ok := s.decodeThen(d, tr.dest)
		if !ok {
			return nil, false
		}
		tr.then = append(tr.then, a)
	}
	return tr, true
}

// decodeThen reads an action waiting for the player's arrival on site
// dest: a hardware action needing hands, by the player, on a target there.
func (s *siteHardware) decodeThen(d *decoder, dest int) (thenAction, bool) {
	a := thenAction{kind: d.String(), targetKind: registry.TargetKind(d.Byte()), target: int(d.Int())}
	if d.Err() != nil {
		return a, false
	}
	e, err := s.actions.Lookup(a.kind)
	if err != nil || registry.RouteOf(e.Impl) != registry.RouteHardware ||
		!slices.Contains(e.Impl.(registry.HardwareAction).Targets(), a.targetKind) || !s.inRange(a.targetKind, a.target) ||
		s.targetSite(a.targetKind, a.target) != dest {
		d.Fail("an action %q on arrival, on %v %d", a.kind, a.targetKind, a.target)
		return a, false
	}
	raw := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}
	for _, sp := range e.Params {
		if !d.Bool() {
			continue
		}
		r := registry.Raw{Kind: registry.RawString, Text: d.String()}
		switch sp.Type {
		case registry.Integer:
			r.Kind = registry.RawNumber
		case registry.Boolean:
			r.Kind = registry.RawBool
		}
		raw.Fields[sp.Name] = r
	}
	if d.Err() != nil {
		return a, false
	}
	p, errs := e.Params.Check(raw)
	if len(errs) > 0 || p[registry.ParamBy].Text != registry.DoerSelf {
		d.Fail("an action %q on arrival: its parameters", a.kind)
		return a, false
	}
	a.params = p
	return a, true
}

// inRange tells whether target is an index of its kind's list.
func (s *siteHardware) inRange(kind registry.TargetKind, target int) bool {
	var n int
	switch kind {
	case registry.TargetBox:
		n = s.boxes.Count()
	case registry.TargetSite:
		n = len(s.block.Sites)
	case registry.TargetPart:
		n = len(s.hw.parts)
	}
	return target >= 0 && target < n
}
