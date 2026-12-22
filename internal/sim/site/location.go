package site

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/notice"
)

// NoticeArrivedOnSite is the notice of the player's arrival on a site.
const NoticeArrivedOnSite notice.Kind = "arrived_on_site"

// trip is the player's trip in progress: its destination, its start and
// arrival ticks, and the actions by the player that apply on arrival, in
// acceptance order.
type trip struct {
	dest          int
	start, arrive int64
	then          []ThenAction
}

// ThenAction is an action needing hands, accepted by the player from afar,
// that applies on their arrival: its kind, its target and its parameters
// as checked.
type ThenAction struct {
	Kind       string
	TargetKind registry.TargetKind
	Target     int
	Params     registry.Block
}

// Doer is one who may do a repair needing hands on a site now, as the
// listing offers it: self, remote_hands or contractor; Delay is the whole
// seconds until the action applies (0 at once, the travel time, or what is
// left of it, for the player from afar) and Cost what it books (the
// travel cost for a trip it starts, 0.00 for the player on site or on
// their way there).
// @spec-link [[rule_who_acts_on_a_repair]]
// @spec-link [[api_hardware_listing_options]]
type Doer struct {
	ID    string
	Delay int64
	Cost  money.Amount
}

// Waiting is an action waiting for the player's arrival: its kind, its
// target's kind and index, and the target's id.
type Waiting struct {
	Kind       string
	TargetKind registry.TargetKind
	Target     int
	TargetID   string
}

// Location is the player's place: the site they are on, −1 when elsewhere
// or travelling; their trip's destination and arrival tick, Dest −1 when
// they are not travelling; and the actions waiting for the arrival, in the
// order they will apply.
type Location struct {
	Site   int
	Dest   int
	Arrive int64
	Then   []Waiting
}

// Player is the player's place and trip (specification_player_location_state):
// the site they are on, the trip under way with the actions waiting for its
// arrival, and the tick of their last arrival. It reads the parts and the
// power.
// @spec-link [[specification_player_location_state]]
// @spec-link [[specification_sim_site_front]]
type Player struct {
	parts *Parts
	power *Power
	log   *factLog
	// Handed when the game is built, read only.
	block   *scenario.Hardware
	boxes   *boxes.Fleet
	actions *registry.Registry[registry.Action]

	// playerAt is the player's site, outside for elsewhere or travelling;
	// trip is the player's trip under way, nil for none; lastArrival is the
	// tick of their last arrival, −1 for none.
	playerAt    int
	trip        *trip
	lastArrival int64
}

// newPlayer makes the player's place, reading the parts and the power and
// recording facts in log; the player starts elsewhere, with no arrival.
func newPlayer(parts *Parts, power *Power, log *factLog) *Player {
	return &Player{parts: parts, power: power, log: log, playerAt: Outside, lastArrival: -1}
}

// hand takes what the player's place reads of the scenario, the registries
// and the boxes.
func (p *Player) hand(sc *scenario.Scenario, set *registry.Set, bx *boxes.Fleet) {
	p.block, p.boxes, p.actions = sc.Hardware, bx, set.Actions
}

// start puts the player on the scenario's site.
// @spec-link [[rule_player_location]]
func (p *Player) start() {
	p.playerAt = Outside
	if k, ok := p.power.SiteIndex(p.block.PlayerAt); ok {
		p.playerAt = k
	}
}

// At is the player's site, outside for elsewhere or travelling, or without
// hardware: the trip under way not counted.
func (p *Player) At() int { return p.playerAt }

// Trip is the trip under way, if there is one: its destination and arrival
// tick.
func (p *Player) Trip() (dest int, arrive int64, ok bool) {
	if p.trip == nil {
		return 0, 0, false
	}
	return p.trip.dest, p.trip.arrive, true
}

// Waiting are the actions waiting for the player's arrival, in acceptance
// order; none without a trip.
func (p *Player) Waiting() []ThenAction {
	if p.trip == nil {
		return nil
	}
	return p.trip.then
}

// LastArrival is the tick of the player's last arrival on a site, −1 for
// none: what the wait's reason arrived reads.
// @spec-link [[rule_wait_returns_on_arrival]]
func (p *Player) LastArrival() int64 { return p.lastArrival }

// Attended tells whether someone is on site k: the player, or its remote
// hands.
func (p *Player) Attended(k int) bool {
	return p.playerAt == k || p.block.Sites[k].RemoteHands != nil
}

// TravelTicks is site k's travel time in ticks.
func (p *Player) TravelTicks(k int) int64 {
	return int64(p.block.Sites[k].Travel.Time.Seconds())
}

// Location is the player's place and trip as the game is at.
func (p *Player) Location() Location {
	l := Location{Site: p.playerAt, Dest: -1}
	if tr := p.trip; tr != nil {
		l.Dest, l.Arrive = tr.dest, tr.arrive
		for _, a := range tr.then {
			l.Then = append(l.Then, Waiting{Kind: a.Kind, TargetKind: a.TargetKind, Target: a.Target,
				TargetID: p.targetID(a.TargetKind, a.Target)})
		}
	}
	return l
}

// targetID is the id of a hardware target: a box's, a site's or a part's.
func (p *Player) targetID(kind registry.TargetKind, target int) string {
	switch kind {
	case registry.TargetBox:
		return p.boxes.ID(target)
	case registry.TargetSite:
		return p.block.Sites[target].ID
	}
	return p.parts.ID(target)
}

// HardwareTarget finds a hardware action's target by its id, among the
// kinds the action takes: a box, a site or a part.
// @spec-link [[api_hardware_action_entries]]
func (p *Player) HardwareTarget(id string, kinds []registry.TargetKind) (registry.TargetKind, int, bool) {
	if p.block == nil {
		return 0, 0, false
	}
	if i, ok := p.boxes.Index(id); ok && slices.Contains(kinds, registry.TargetBox) {
		return registry.TargetBox, i, true
	}
	if k, ok := p.power.SiteIndex(id); ok && slices.Contains(kinds, registry.TargetSite) {
		return registry.TargetSite, k, true
	}
	if i, ok := p.parts.Index(id); ok && slices.Contains(kinds, registry.TargetPart) {
		return registry.TargetPart, i, true
	}
	return 0, 0, false
}

// AwaitArrival puts action a, by the player on site k, on the trip there
// at tick t, starting the trip when none is under way (started), and
// reports waits; not, the trip left as it is, when the player is on site k
// already and the action applies at once.
// @spec-link [[api_hardware_action_entries]]
func (p *Player) AwaitArrival(k int, a ThenAction, t int64, b *books.Books) (waits, started bool) {
	if p.trip == nil && p.playerAt == k {
		return false, false
	}
	if p.trip == nil {
		p.StartTrip(k, t, b)
		started = true
	}
	if p.trip.dest != k {
		panic(fmt.Sprintf("sim: %s by self on site %d while travelling to %d", a.Kind, k, p.trip.dest))
	}
	p.trip.then = append(p.trip.then, a)
	return true, started
}

// StartTrip starts the player's trip to site k at tick t: its travel cost
// booked in the books, the player elsewhere, the arrival the travel time
// later. A trip under way is a bug: the listing offers none.
// @spec-link [[rule_go_on_site_action]]
func (p *Player) StartTrip(k int, t int64, b *books.Books) {
	if p.trip != nil {
		panic(fmt.Sprintf("sim: a trip to site %d while travelling to %d", k, p.trip.dest))
	}
	st := &p.block.Sites[k]
	_, failures := b.Ledger().Travel(t, st.ID, st.Label, st.Travel.Cost)
	b.AddCash(failures)
	p.trip = &trip{dest: k, start: t, arrive: t + p.TravelTicks(k)}
	p.playerAt = Outside
}

// due appends the arrival when the trip's falls at t.
func (p *Player) due(t int64, q []Instant) []Instant {
	if tr := p.trip; tr != nil && tr.arrive == t {
		q = append(q, Instant{Kind: InstantArrival})
	}
	return q
}

// apply puts the player on the trip's destination. Its facts: the
// notice, then the player arrived with the actions waiting for it, which the
// coordinator applies in acceptance order, by the player on site.
func (p *Player) apply(t int64) {
	tr := p.trip
	if tr == nil || tr.arrive != t {
		return
	}
	p.trip, p.playerAt, p.lastArrival = nil, tr.dest, t
	st := &p.block.Sites[tr.dest]
	p.log.record(noticeFactOf(NoticeArrivedOnSite, notice.Info, "You are on site at "+st.Label+".", notice.Field{Name: "site", Value: st.ID}),
		Fact{Kind: FactArrived, At: tr.dest, Then: tr.then})
}

// nextInstant is the trip's arrival, −1 for none.
func (p *Player) nextInstant() int64 {
	if tr := p.trip; tr != nil {
		return tr.arrive
	}
	return -1
}

// project appends the player's place and trip to the known-state projection
// p: the place, then whether a trip is under way and, when one is, its
// destination, arrival and the target of each action waiting.
func (p *Player) project(out []int64) []int64 {
	out = append(out, int64(p.playerAt))
	if tr := p.trip; tr != nil {
		out = append(out, 1, int64(tr.dest), tr.arrive, int64(len(tr.then)))
		for _, a := range tr.then {
			out = append(out, int64(a.TargetKind), int64(a.Target))
		}
	} else {
		out = append(out, 0)
	}
	return out
}

// encode writes the location's part of the hardware section: the
// player's site (−1 for elsewhere), then whether a trip is under way and,
// when one is, its destination, start and arrival ticks and its actions on
// arrival, length-prefixed, each its kind, its target's kind and index
// and its parameters; then the last arrival's tick (−1 for none).
// @spec-link [[specification_player_location_state]]
func (p *Player) encode(e *codec.Encoder) {
	e.Int(int64(p.playerAt))
	e.Bool(p.trip != nil)
	if tr := p.trip; tr != nil {
		e.Int(int64(tr.dest))
		e.Int(tr.start)
		e.Int(tr.arrive)
		e.Int(int64(len(tr.then)))
		for _, a := range tr.then {
			e.String(a.Kind)
			e.Byte(uint8(a.TargetKind))
			e.Int(int64(a.Target))
			p.EncodeActionParams(e, a.Kind, a.Params)
		}
	}
	e.Int(p.lastArrival)
}

// EncodeActionParams writes an action's parameters in its specification's
// order: per parameter whether it is given and, when it is, its canonical
// text, an integer in decimal and any other value as it is written.
func (p *Player) EncodeActionParams(e *codec.Encoder, kind string, params registry.Block) {
	for _, sp := range p.actionSpec(kind) {
		v, ok := params[sp.Name]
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
func (p *Player) actionSpec(kind string) registry.Spec {
	e, err := p.actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Params
}

// decode reads the location's part of the hardware section at tick
// now, refusing a site, a tick, an action or a parameter out of range.
// @spec-link [[specification_player_location_state]]
func (p *Player) decode(d *codec.Decoder, now int64) {
	sites := int64(len(p.block.Sites))
	at := d.Int()
	if d.Err() == nil && (at < Outside || at >= sites) {
		d.Fail("the player on site %d", at)
		return
	}
	p.playerAt, p.trip = int(at), nil
	if d.Bool() {
		tr, ok := p.decodeTrip(d, at, sites, now)
		if !ok {
			return
		}
		p.trip = tr
	}
	p.lastArrival = d.Int()
	if d.Err() == nil && (p.lastArrival < -1 || p.lastArrival > now) {
		d.Fail("the last arrival at %d", p.lastArrival)
	}
}

// decodeTrip reads the player's trip, with the player at at (outside on a
// trip), and the actions waiting for its arrival. It reports false when
// decoding stopped before its end.
func (p *Player) decodeTrip(d *codec.Decoder, at, sites, now int64) (*trip, bool) {
	tr := &trip{dest: int(d.Int()), start: d.Int(), arrive: d.Int()}
	if d.Err() == nil && (tr.dest < 0 || int64(tr.dest) >= sites || at != Outside ||
		tr.start > now || tr.start < 0 || tr.arrive < now || tr.arrive <= tr.start) {
		d.Fail("a trip to site %d from %d to %d", tr.dest, tr.start, tr.arrive)
		return nil, false
	}
	n := d.Count(1)
	for range n {
		a, ok := p.decodeThen(d, tr.dest)
		if !ok {
			return nil, false
		}
		tr.then = append(tr.then, a)
	}
	return tr, true
}

// decodeThen reads an action waiting for the player's arrival on site
// dest: a hardware action needing hands, by the player, on a target there.
func (p *Player) decodeThen(d *codec.Decoder, dest int) (ThenAction, bool) {
	a := ThenAction{Kind: d.String(), TargetKind: registry.TargetKind(d.Byte()), Target: int(d.Int())}
	if d.Err() != nil {
		return a, false
	}
	e, err := p.actions.Lookup(a.Kind)
	if err != nil || registry.RouteOf(e.Impl) != registry.RouteHardware ||
		!slices.Contains(e.Impl.(registry.HardwareAction).Targets(), a.TargetKind) || !p.inRange(a.TargetKind, a.Target) ||
		p.power.TargetSite(a.TargetKind, a.Target) != dest {
		d.Fail("an action %q on arrival, on %v %d", a.Kind, a.TargetKind, a.Target)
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
	params, errs := e.Params.Check(raw)
	if len(errs) > 0 || params[registry.ParamBy].Text != registry.DoerSelf {
		d.Fail("an action %q on arrival: its parameters", a.Kind)
		return a, false
	}
	a.Params = params
	return a, true
}

// inRange tells whether target is an index of its kind's list.
func (p *Player) inRange(kind registry.TargetKind, target int) bool {
	var n int
	switch kind {
	case registry.TargetBox:
		n = p.boxes.Count()
	case registry.TargetSite:
		n = len(p.block.Sites)
	case registry.TargetPart:
		n = p.parts.Count()
	}
	return target >= 0 && target < n
}
