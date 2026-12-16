package site

// @spec-link [[specification_player_location_state]]
// @spec-link [[rule_player_location]]
// @spec-link [[rule_go_on_site_action]]
// @spec-link [[rule_who_acts_on_a_repair]]
// @spec-link [[rule_wait_returns_on_arrival]]
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[api_hardware_listing_options]]

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/books"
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
type Doer struct {
	ID    string
	Delay int64
	Cost  money.Amount
}

// LastArrival is the tick of the player's last arrival on a site, −1 for
// none: what the wait's reason arrived reads.
func (s *Hardware) LastArrival() int64 {
	if s.hw == nil {
		return -1
	}
	return s.hw.lastArrival
}

// TravelTicks is site k's travel time in ticks.
func (s *Hardware) TravelTicks(k int) int64 {
	return int64(s.block.Sites[k].Travel.Time.Seconds())
}

// TargetSite is the site of a hardware action's target: the site itself,
// a part's site or its box's, a box's, outside for a box with no site.
func (s *Hardware) TargetSite(kind registry.TargetKind, target int) int {
	switch kind {
	case registry.TargetSite:
		return target
	case registry.TargetBox:
		return s.Place(target)
	case registry.TargetPart:
		p := &s.hw.parts[target]
		if p.place == registry.PlaceSite {
			return p.at
		}
		return s.Place(p.at)
	}
	panic(fmt.Sprintf("sim: a hardware target of kind %v", kind))
}

// HardwareTarget finds a hardware action's target by its id, among the
// kinds the action takes: a box, a site or a part.
func (s *Hardware) HardwareTarget(id string, kinds []registry.TargetKind) (registry.TargetKind, int, bool) {
	if s.hw == nil {
		return 0, 0, false
	}
	if i, ok := s.boxes.Index(id); ok && slices.Contains(kinds, registry.TargetBox) {
		return registry.TargetBox, i, true
	}
	if k, ok := s.SiteIndex(id); ok && slices.Contains(kinds, registry.TargetSite) {
		return registry.TargetSite, k, true
	}
	if i, ok := s.hw.partByID[id]; ok && slices.Contains(kinds, registry.TargetPart) {
		return registry.TargetPart, i, true
	}
	return 0, 0, false
}

// AwaitArrival puts action a, by the player on site k, on the trip there
// at tick t, starting the trip when none is under way (started), and
// reports waits; not, the trip left as it is, when the player is on site k
// already and the action applies at once.
func (s *Hardware) AwaitArrival(k int, a ThenAction, t int64, b *books.Books) (waits, started bool) {
	hw := s.hw
	if hw.trip == nil && hw.playerAt == k {
		return false, false
	}
	if hw.trip == nil {
		s.StartTrip(k, t, b)
		started = true
	}
	if hw.trip.dest != k {
		panic(fmt.Sprintf("sim: %s by self on site %d while travelling to %d", a.Kind, k, hw.trip.dest))
	}
	hw.trip.then = append(hw.trip.then, a)
	return true, started
}

// StartTrip starts the player's trip to site k at tick t: its travel cost
// booked in the books, the player elsewhere, the arrival the travel time
// later. A trip under way is a bug: the listing offers none.
func (s *Hardware) StartTrip(k int, t int64, b *books.Books) {
	hw := s.hw
	if hw.trip != nil {
		panic(fmt.Sprintf("sim: a trip to site %d while travelling to %d", k, hw.trip.dest))
	}
	st := &s.block.Sites[k]
	_, failures := b.Ledger().Travel(t, st.ID, st.Label, st.Travel.Cost)
	b.AddCash(failures)
	hw.trip = &trip{dest: k, start: t, arrive: t + s.TravelTicks(k)}
	hw.playerAt = Outside
}

func dueArrival(s *Hardware, t int64, q []Instant) []Instant {
	if tr := s.hw.trip; tr != nil && tr.arrive == t {
		q = append(q, Instant{Kind: InstantArrival})
	}
	return q
}

// applyArrival puts the player on the trip's destination. Its facts: the
// notice, then the player arrived with the actions waiting for it, which the
// coordinator applies in acceptance order, by the player on site.
func applyArrival(s *Hardware, t, _ int64) {
	hw := s.hw
	tr := hw.trip
	if tr == nil || tr.arrive != t {
		return
	}
	hw.trip, hw.playerAt, hw.lastArrival = nil, tr.dest, t
	st := &s.block.Sites[tr.dest]
	s.facts = append(s.facts, noticeFactOf(NoticeArrivedOnSite, notice.Info, "You are on site at "+st.Label+".", notice.Field{Name: "site", Value: st.ID}),
		Fact{Kind: FactArrived, At: tr.dest, Then: tr.then})
}

func nextArrival(s *Hardware) int64 {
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
func (s *Hardware) encodeLocation(e *codec.Encoder) {
	hw := s.hw
	e.Int(int64(hw.playerAt))
	e.Bool(hw.trip != nil)
	if tr := hw.trip; tr != nil {
		e.Int(int64(tr.dest))
		e.Int(tr.start)
		e.Int(tr.arrive)
		e.Int(int64(len(tr.then)))
		for _, a := range tr.then {
			e.String(a.Kind)
			e.Byte(uint8(a.TargetKind))
			e.Int(int64(a.Target))
			s.EncodeActionParams(e, a.Kind, a.Params)
		}
	}
	e.Int(hw.lastArrival)
}

// EncodeActionParams writes an action's parameters in its specification's
// order: per parameter whether it is given and, when it is, its canonical
// text, an integer in decimal and any other value as it is written.
func (s *Hardware) EncodeActionParams(e *codec.Encoder, kind string, p registry.Block) {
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
func (s *Hardware) actionSpec(kind string) registry.Spec {
	e, err := s.actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Params
}

// decodeLocation reads the location's part of the hardware section at tick
// now, refusing a site, a tick, an action or a parameter out of range.
func (s *Hardware) decodeLocation(d *codec.Decoder, now int64) {
	hw := s.hw
	sites := int64(len(s.block.Sites))
	at := d.Int()
	if d.Err() == nil && (at < Outside || at >= sites) {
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
func (s *Hardware) decodeTrip(d *codec.Decoder, at, sites, now int64) (*trip, bool) {
	tr := &trip{dest: int(d.Int()), start: d.Int(), arrive: d.Int()}
	if d.Err() == nil && (tr.dest < 0 || int64(tr.dest) >= sites || at != Outside ||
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
func (s *Hardware) decodeThen(d *codec.Decoder, dest int) (ThenAction, bool) {
	a := ThenAction{Kind: d.String(), TargetKind: registry.TargetKind(d.Byte()), Target: int(d.Int())}
	if d.Err() != nil {
		return a, false
	}
	e, err := s.actions.Lookup(a.Kind)
	if err != nil || registry.RouteOf(e.Impl) != registry.RouteHardware ||
		!slices.Contains(e.Impl.(registry.HardwareAction).Targets(), a.TargetKind) || !s.inRange(a.TargetKind, a.Target) ||
		s.TargetSite(a.TargetKind, a.Target) != dest {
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
	p, errs := e.Params.Check(raw)
	if len(errs) > 0 || p[registry.ParamBy].Text != registry.DoerSelf {
		d.Fail("an action %q on arrival: its parameters", a.Kind)
		return a, false
	}
	a.Params = p
	return a, true
}

// inRange tells whether target is an index of its kind's list.
func (s *Hardware) inRange(kind registry.TargetKind, target int) bool {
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
