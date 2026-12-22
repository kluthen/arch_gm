package stream

// @spec-link [[rule_business_observables_history]]
// @spec-link [[specification_session_replay]]

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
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

	sensors  []series             // the boxes' readings, sampled each minute
	flows    []series             // the omniscient-only observables, sampled each tick
	business []session.Observable // v0.3's business figures, each frame carrying its value at its end
	lanes    *laneMinutes         // the omniscient lanes block, nil without one
}

// frameFigures are the business observables a frame carries in fields of
// its own: v0.1's.
var frameFigures = map[string]bool{"customers": true, "mrr": true, "cash": true, "unbilled": true}

// series is one observable and its aggregate over the current span.
type series struct {
	obs session.Observable
	agg aggregator
}

// NewCutter is a cutter for view v that cuts a frame every cadence of game
// time, a whole number of seconds, or none by game time when cadence is 0;
// it hands each message to emit, in order. Any other cadence panics: the
// callers check it first.
// @spec-link [[rule_stream_cadence]]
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

// @spec-link [[specification_added_observable_names]]
// @spec-link [[specification_v03_stream_additions]]
func (c *Cutter) start(s *session.Session, tick int64) {
	c.started, c.from, c.at = true, tick, tick
	d := s.State(c.v)
	hello := &Hello{
		Header: Header{Tick: tick}, API: API,
		Scenario: HelloScenario{ID: d.Scenario.ID, Title: d.Scenario.Title},
		Start:    startOf(d), End: d.End, View: c.v.String(), Observables: []ObservableEntry{},
	}
	for _, o := range s.Streamed(c.v) {
		hello.Observables = append(hello.Observables, ObservableEntry{Name: o.Name, Unit: o.Unit})
		var into *[]series
		switch o.Grant {
		case session.GrantGame:
			// The business figures: their values in each frame, v0.1's in
			// fields of their own (each segment's customers in segments),
			// the others under their names.
			if !frameFigures[o.Name] && !strings.HasSuffix(o.Name, ".customers") {
				c.business = append(c.business, o)
			}
			continue
		case "":
			into = &c.flows
		default:
			into = &c.sensors
		}
		sr := series{obs: o}
		sr.agg.latest, sr.agg.latestData = s.Read(o)
		*into = append(*into, sr)
	}
	if c.v == view.Omniscient {
		c.lanes = newLaneMinutes(s.LaneCalls())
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
	return registry.InstantText(calendar.Instant(now, -d.Tick))
}

// Feed reads session s after a tick: it sends what the session journaled
// in it, takes the tick's samples, closes the frame when the tick ends a
// cadence interval, and once the game has ended closes the last span and
// sends the end. Fed without Start, it starts the stream at the tick
// before, the one s was at before the tick ran. It must be fed after every
// tick, or minute samples are missed; after the end it does nothing.
// @spec-link [[specification_state_stream]]
// @spec-link [[rule_stream_cadence]]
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
	c.lanes.add(s, c.at%minute == 0)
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
// @spec-link [[specification_state_stream]]
// @spec-link [[specification_v03_stream_additions]]
func (c *Cutter) frame(s *session.Session) {
	d := s.State(c.v)
	f := &Frame{
		Header: Header{Tick: s.Tick()}, FromTick: c.from, ToTick: s.Tick(), Time: d.Time, Status: d.Status,
		Observables: closeReadings(c.sensors),
		Customers:   d.Customers, MRR: d.MRR, Cash: d.Cash, Unbilled: d.Unbilled,
		Segments: make(map[string]int64, len(d.Segments)), Objectives: make([]ObjectiveStatus, 0, len(d.Objectives)),
	}
	for _, sg := range d.Segments {
		f.Segments[sg.ID] = sg.Customers
	}
	for _, o := range c.business {
		if !s.Active(o) {
			continue // a segment's not yet active: no data, left out
		}
		v, _ := s.Read(o)
		f.Business = append(f.Business, Figure{Name: o.Name, Value: figureValue(o.Unit, v)})
	}
	for _, o := range d.Objectives {
		f.Objectives = append(f.Objectives, ObjectiveStatus{Index: o.Index, Status: o.Status})
	}
	if rev, ok := s.HardwareRev(); ok {
		f.HardwareRev = &rev
	}
	f.Durability = frameDurability(d.Durability)
	if d.Omniscient != nil {
		f.Omniscient = &FrameOmniscient{Observables: closeAll(c.flows), Boxes: d.Omniscient.Boxes, Lanes: c.lanes.block(),
			Durability: d.Omniscient.Durability}
	}
	c.from = s.Tick()
	c.Send(f)
}

// figureValue is a business figure's value as a frame carries it: money
// as a decimal string, like mrr; a count as an integer.
// @spec-link [[specification_v03_stream_additions]]
func figureValue(unit string, v float64) any {
	if unit == "money" {
		return money.Amount(int64(v)).Display()
	}
	return int64(v)
}

func closeAll(ss []series) map[string]Aggregate {
	out := make(map[string]Aggregate, len(ss))
	for i := range ss {
		out[ss[i].obs.Name] = ss[i].agg.close()
	}
	return out
}

// closeReadings closes the boxes' readings, each with its samples without
// data: its minutes without data.
// @spec-link [[rule_frames_carry_span_aggregates]]
func closeReadings(ss []series) map[string]Reading {
	out := make(map[string]Reading, len(ss))
	for i := range ss {
		nodata := ss[i].agg.n - ss[i].agg.data
		out[ss[i].obs.Name] = Reading{Aggregate: ss[i].agg.close(), NodataMinutes: nodata}
	}
	return out
}

// journal sends what the session journaled since the tick last read, up
// to the tick it is at, in this order: the actions applied, the cash
// entries, the notices, the alert changes, each in journal order. An
// action accepted for the tick the game is at has not applied yet: it
// goes with the next tick.
// @spec-link [[specification_state_stream]]
func (c *Cutter) journal(s *session.Session) {
	now := s.Tick()
	var d *view.Document // read once, for the first box action
	for _, a := range s.ActionLog(c.at) {
		if a.Tick >= now {
			continue
		}
		m := &Action{Header: Header{Tick: a.Tick}, Kind: a.Kind, Target: a.Target, Params: a.Params}
		if a.Target != "" {
			if d == nil {
				st := s.State(c.v)
				d = &st
			}
			inProgress(m, d)
		}
		c.Send(m)
	}
	for _, m := range LedgerMessages(s, c.at) {
		c.Send(m)
	}
	for _, m := range NoticeMessages(s, c.at) {
		c.Send(m)
	}
	for _, m := range AlertMessages(s, c.at) {
		c.Send(m)
	}
}

// inProgress adds to box action message m the action in progress it
// started, as state document d has it: the one on its box of its kind, or
// of a kind it starts, that started at its tick.
func inProgress(m *Action, d *view.Document) {
	for _, b := range d.Boxes {
		if b.ID != m.Target || b.Action == nil || b.Action.StartedTick != m.Tick ||
			b.Action.Kind != m.Kind && !slices.Contains(starts[m.Kind], b.Action.Kind) {
			continue
		}
		started, done := b.Action.StartedTick, b.Action.DoneTick
		m.Size, m.UpAt, m.StartedTick, m.DoneTick = b.Action.Size, b.Action.UpAt, &started, &done
		return
	}
}

// starts are the box actions in progress an action of another name starts:
// rebuild_array's rebuild or reinstall.
var starts = map[string][]string{"rebuild_array": {"rebuild", "reinstall"}}

// aggregator is an observable's samples over the current span, and the
// latest sample of all.
type aggregator struct {
	n, data       int64 // samples taken in the span, and those with data
	min, max, sum float64
	latest        float64
	latestData    bool
}

// @spec-link [[rule_frames_carry_span_aggregates]]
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
// @spec-link [[rule_frames_carry_span_aggregates]]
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

// frameDurability is what a frame carries of the state document's backups,
// nil without them.
//
// @spec-link [[specification_v05_durability_view]]
func frameDurability(d *view.Durability) *FrameDurability {
	if d == nil {
		return nil
	}
	out := &FrameDurability{Runs: []FrameRun{}, Restores: []FrameRestore{}, Windows: []FrameWindow{}}
	for _, p := range d.Policies {
		if r := p.Running; r != nil {
			out.Runs = append(out.Runs, FrameRun{Policy: p.ID, Target: r.Target, Progress: r.Progress})
		}
		if w := p.Window; w != nil {
			out.Windows = append(out.Windows, FrameWindow{Policy: p.ID, From: w.From, To: w.To})
		}
	}
	for _, r := range d.Restores {
		out.Restores = append(out.Restores, FrameRestore{Box: r.Box, What: r.What, Phase: r.Phase, Test: r.Test, Progress: r.Progress, Paused: r.Paused,
			ExpectedEnd: r.ExpectedEnd})
	}
	return out
}
