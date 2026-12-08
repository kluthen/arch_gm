package stream

// @spec-link [[specification_state_stream]]
// @spec-link [[rule_frames_carry_span_aggregates]]
// @spec-link [[rule_stream_cadence]]
// @spec-link [[specification_session_replay]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// DefaultCadence is a headless stream's cadence when none is asked.
const DefaultCadence = time.Minute

// minute is the ticks of a game minute: a minute ends, and the sensors'
// samples are published, when the game reaches a multiple of it.
const minute = 60

// Cutter is the frame cutter, the only code that cuts frames: built for a
// view and a cadence of game time, started on a session and fed that
// session after every tick it runs. It sends each journaled event as its
// message, closes a frame at every cadence boundary of game time (every
// tick that is a multiple of the cadence, counted from tick 0) and, once
// the game has ended, the last span and the end message. Close closes the
// current span at the tick the game is at, for frames cut by real time.
// It numbers the messages it sends, and Send numbers any other (a live
// stream's speed messages) in the same sequence.
//
// A Cutter is not safe for concurrent use; it reads the session only
// while it is called, on the game's goroutine.
type Cutter struct {
	v       view.View
	cadence int64 // in ticks; 0 cuts no frame by game time
	emit    func(Message)

	seq     int64
	started bool
	done    bool  // the end has been sent
	from    int64 // the current span's first tick
	at      int64 // the tick the game was at when last read

	sensors []series // the boxes' readings, sampled each minute
	flows   []series // the omniscient-only observables, sampled each tick
}

// series is one observable and its aggregate over the current span.
type series struct {
	obs session.Observable
	agg aggregator
}

// NewCutter is a cutter for view v that cuts a frame every cadence of game
// time, a whole number of seconds, or none by game time when cadence is 0;
// it hands each message to emit, in order. Any other cadence panics: the
// callers check it first.
func NewCutter(v view.View, cadence time.Duration, emit func(Message)) *Cutter {
	if cadence < 0 || cadence%time.Second != 0 {
		panic(fmt.Sprintf("stream: cadence %v is not a whole number of seconds", cadence))
	}
	return &Cutter{v: v, cadence: int64(cadence / time.Second), emit: emit}
}

// Send numbers message m in the stream's sequence, stamps its type, and
// hands it on. Its tick is the caller's.
func (c *Cutter) Send(m Message) {
	c.seq++
	h := m.header()
	h.Type, h.Seq = typeOf(m), c.seq
	c.emit(m)
}

// Start opens the stream on session s at the tick it is at: the hello
// message, and the first span from that tick. The latest samples are the
// readings s holds then.
func (c *Cutter) Start(s *session.Session) { c.start(s, s.Tick()) }

func (c *Cutter) start(s *session.Session, tick int64) {
	c.started, c.from, c.at = true, tick, tick
	d := s.State(c.v)
	hello := &Hello{
		Header: Header{Tick: tick}, API: API,
		Scenario: HelloScenario{ID: d.Scenario.ID, Title: d.Scenario.Title},
		Start:    startOf(d), End: d.End, View: c.v.String(), Observables: []ObservableEntry{},
	}
	for _, o := range s.Observables(c.v) {
		hello.Observables = append(hello.Observables, ObservableEntry{Name: o.Name, Unit: o.Unit})
		var into *[]series
		switch o.Grant {
		case session.GrantGame:
			continue // the business figures: their values in each frame
		case "":
			into = &c.flows
		default:
			into = &c.sensors
		}
		sr := series{obs: o}
		sr.agg.latest, sr.agg.latestData = s.Read(o)
		*into = append(*into, sr)
	}
	c.Send(hello)
}

// startOf is the scenario's start, tick 0's instant, read back from the
// state document's time at its tick.
func startOf(d view.Document) string {
	now, err := time.Parse(time.RFC3339, d.Time)
	if err != nil {
		panic(fmt.Sprintf("stream: the state document's time %q: %v", d.Time, err))
	}
	return now.Add(-time.Duration(d.Tick) * time.Second).UTC().Format(time.RFC3339)
}

// Feed reads session s after a tick: it sends what the session journaled
// in it, takes the tick's samples, closes the frame when the tick ends a
// cadence interval, and once the game has ended closes the last span and
// sends the end. Fed without Start, it starts the stream at the tick
// before, the one s was at before the tick ran. It must be fed after every
// tick, or minute samples are missed; after the end it does nothing.
func (c *Cutter) Feed(s *session.Session) {
	if !c.started {
		c.start(s, s.Tick()-1)
	}
	if c.done || s.Tick() == c.at {
		return
	}
	c.journal(s)
	c.at = s.Tick()
	for i := range c.flows {
		c.flows[i].agg.add(s.Read(c.flows[i].obs))
	}
	if c.at%minute == 0 {
		for i := range c.sensors {
			c.sensors[i].agg.add(s.Read(c.sensors[i].obs))
		}
	}
	if c.cadence > 0 && c.at%c.cadence == 0 {
		c.frame(s)
	}
	if s.Ended() {
		if c.at > c.from {
			c.frame(s)
		}
		r, _ := s.Result(c.v)
		c.Send(&End{Header: Header{Tick: c.at}, Result: r})
		c.done = true
	}
}

// Close closes the current span at the tick session s is at, even a span
// in which no tick ran: a live stream's frame by real time.
func (c *Cutter) Close(s *session.Session) {
	if !c.started || c.done {
		return
	}
	c.frame(s)
}

// frame sends the current span's frame, ending at the tick s is at, and
// starts the next span there.
func (c *Cutter) frame(s *session.Session) {
	d := s.State(c.v)
	f := &Frame{
		Header: Header{Tick: s.Tick()}, FromTick: c.from, ToTick: s.Tick(), Time: d.Time, Status: d.Status,
		Observables: closeAll(c.sensors),
		Customers:   d.Customers, MRR: d.MRR, Cash: d.Cash, Unbilled: d.Unbilled,
	}
	if d.Omniscient != nil {
		f.Omniscient = &FrameOmniscient{Observables: closeAll(c.flows), Boxes: d.Omniscient.Boxes}
	}
	c.from = s.Tick()
	c.Send(f)
}

func closeAll(ss []series) map[string]Aggregate {
	out := make(map[string]Aggregate, len(ss))
	for i := range ss {
		out[ss[i].obs.Name] = ss[i].agg.close()
	}
	return out
}

// journal sends what the session journaled since the tick last read, up
// to the tick it is at, in this order: the actions applied, the cash
// entries, the notices, the alert changes, each in journal order. An
// action accepted for the tick the game is at has not applied yet: it
// goes with the next tick.
func (c *Cutter) journal(s *session.Session) {
	now := s.Tick()
	for _, a := range s.ActionLog(c.at) {
		if a.Tick < now {
			c.Send(&Action{Header: Header{Tick: a.Tick}, Kind: a.Kind, Target: a.Target, Params: a.Params})
		}
	}
	for _, e := range s.Ledger(c.at) {
		c.Send(&Ledger{
			Header: Header{Tick: e.Tick}, Kind: e.Kind, Subject: e.Subject, Description: e.Description,
			Amount: e.Amount.Display(), BalanceAfter: e.BalanceAfter.Display(),
		})
	}
	for _, n := range s.Notices(c.at) {
		m := &Notice{Header: Header{Tick: n.Tick}, Kind: n.Kind, Severity: n.Severity.String(), Text: n.Text, Fields: []NoticeField{}}
		for _, f := range n.Fields {
			m.Fields = append(m.Fields, NoticeField{Name: f.Name, Value: f.Value})
		}
		c.Send(m)
	}
	for _, ch := range s.AlertLog(c.at) {
		unit := ch.Unit.String()
		var value any
		if ch.Value.Data {
			switch unit {
			case "number":
				value = ch.Value.Float
			case "money":
				value = money.Amount(ch.Value.Int).Display()
			default:
				value = ch.Value.Int
			}
		}
		c.Send(&Alert{
			Header: Header{Tick: ch.Tick}, Rule: ch.Rule, Condition: ch.Condition,
			State: alertStates[ch.Change.String()], Unit: unit, Value: value,
		})
	}
}

// alertStates is an alert's state after each change.
var alertStates = map[string]string{
	"fired": "firing", "resolved": "resolved", "acknowledged": "acknowledged", "deleted": "deleted",
}

// aggregator is an observable's samples over the current span, and the
// latest sample of all.
type aggregator struct {
	n, data       int64 // samples taken in the span, and those with data
	min, max, sum float64
	latest        float64
	latestData    bool
}

func (a *aggregator) add(v float64, data bool) {
	a.n++
	a.latest, a.latestData = v, data
	if !data {
		return
	}
	if a.data == 0 || v < a.min {
		a.min = v
	}
	if a.data == 0 || v > a.max {
		a.max = v
	}
	a.sum += v
	a.data++
}

// close is the span's aggregate, and starts the next span. A span without
// a sample repeats the latest one, with samples 0.
func (a *aggregator) close() Aggregate {
	out := Aggregate{Samples: a.n}
	switch {
	case a.n == 0:
		if a.latestData {
			out.Min, out.Max, out.Mean, out.Last = num(a.latest), num(a.latest), num(a.latest), num(a.latest)
		}
	default:
		if a.latestData {
			out.Last = num(a.latest)
		}
		if a.data > 0 {
			out.Min, out.Max, out.Mean = num(a.min), num(a.max), num(a.sum/float64(a.data))
		}
	}
	a.n, a.data, a.min, a.max, a.sum = 0, 0, 0, 0, 0
	return out
}

func num(v float64) *float64 { return &v }

// Headless replays the save doc once, through the session's one replay
// with opt (Verify or Rerecord as the caller asks), its Observer feeding a
// cutter: the headless stream of the save in view v at cadence, a pure
// function of the three, handed to emit message by message. A save the
// replay leaves still running ends its stream with a frame at its tick,
// and no end. The first error emit returns stops the emitting and is
// returned once the replay is done.
func Headless(set *registry.Set, doc *save.Document, opt session.ReplayOptions, v view.View,
	cadence time.Duration, emit func(Message) error) (*session.Session, error) {
	var werr error
	c := NewCutter(v, cadence, func(m Message) {
		if werr == nil {
			werr = emit(m)
		}
	})
	opt.Observer = c.Feed
	s, err := session.Replay(set, doc, opt)
	if err != nil {
		return nil, err
	}
	if !c.started {
		c.Start(s)
	}
	if !c.done && s.Tick() > c.from {
		c.Close(s)
	}
	return s, werr
}
