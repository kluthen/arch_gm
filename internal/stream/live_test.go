package stream

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// fakeClock is the live driver's clock, moved by hand.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	clk   *fakeClock
	at    time.Time
	c     chan time.Time
	fired bool
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) NewTimer(d time.Duration) live.Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{clk: c, at: c.now.Add(d), c: make(chan time.Time, 1)}
	if d <= 0 {
		t.fired = true
		t.c <- c.now
		return t
	}
	c.timers = append(c.timers, t)
	return t
}

// Advance waits until the running game sleeps on the clock, then moves
// the clock by d and fires the timers then due. A game sleeps on a timer
// once it has run its batch and served the requests that arrived
// meanwhile; moved before that, the clock would let the test's next
// request be served before the batch the move owes, on the tick the game
// was at.
func (c *fakeClock) Advance(d time.Duration) {
	deadline := time.Now().Add(10 * time.Second)
	for {
		c.mu.Lock()
		if len(c.timers) > 0 {
			break
		}
		c.mu.Unlock()
		if time.Now().After(deadline) {
			panic("fakeClock: no game sleeps on the clock")
		}
		time.Sleep(50 * time.Microsecond)
	}
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	kept := c.timers[:0]
	for _, t := range c.timers {
		if !t.at.After(c.now) {
			t.fired = true
			t.c <- c.now
		} else {
			kept = append(kept, t)
		}
	}
	c.timers = kept
}

func (t *fakeTimer) C() <-chan time.Time { return t.c }

func (t *fakeTimer) Stop() bool {
	t.clk.mu.Lock()
	defer t.clk.mu.Unlock()
	if t.fired {
		return false
	}
	t.clk.timers = slices.DeleteFunc(t.clk.timers, func(x *fakeTimer) bool { return x == t })
	return true
}

// liveDriver is a live driver whose scenarios root holds few-days without
// events, ended at end, with the clock given (a fake one when nil).
func liveDriver(t *testing.T, clk live.Clock, end string) *live.Driver {
	t.Helper()
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	text = text[:strings.Index(text, "\nevents:\n")] + "\nevents: []\n"
	text = strings.Replace(text, `end:   "2027-01-07T00:00:00Z"`, `end:   "`+end+`"`, 1)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "few-days"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "few-days", "scenario.yaml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := live.Open(live.Options{Set: registries(t), Scenarios: root, Clock: clk,
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Shutdown)
	return d
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func ladder(t *testing.T, speed, until string) live.Speed {
	t.Helper()
	sp, err := live.ParseSpeed(speed, until)
	must(t, err)
	return sp
}

// drain reads what the subscriber holds now.
func drain(sub *Subscriber) []Message {
	var out []Message
	for {
		select {
		case m, open := <-sub.Messages():
			if !open {
				return out
			}
			out = append(out, m)
		default:
			return out
		}
	}
}

// comparable is a message as both streams carry it: no seq, no game id in
// the hello, no speed in a frame.
func comparable(t *testing.T, m Message) string {
	t.Helper()
	switch m := m.(type) {
	case *Hello:
		c := *m
		c.Game = nil
		return marshal(t, &c)
	case *Frame:
		c := *m
		c.Speed = nil
		return marshal(t, &c)
	}
	return marshal(t, m)
}

func marshal(t *testing.T, m Message) string {
	t.Helper()
	h := *m.header()
	m.header().Seq = 0
	b, err := Marshal(m)
	*m.header() = h
	must(t, err)
	return string(b)
}

// settled polls the game until its info meets cond. A request is served
// after the batch its arrival woke the game for, so a run at max starts in
// the batch that follows it: a call made right after the request can be
// served before that run.
func settled(t *testing.T, g *live.Game, cond func(live.Info) bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		in, err := g.Info()
		must(t, err)
		if cond(in) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the game never settled: %+v", in)
		}
		time.Sleep(50 * time.Microsecond)
	}
}

// A live stream at a game-time cadence carries the same messages as the
// headless stream of the game's save at that cadence, but for the speed
// messages and the frames' speed field; its speed messages give every
// change of status or speed with its reason, the rules holding the speed
// and the run-until bound in force, acknowledging the last holding alert
// sends alert_released with no rule holding, and every message validates
// against the stream's schema.
//
// @test-link [[rule_stream_cadence]]
// @test-link [[req_state_stream]]
// @test-link [[specification_state_stream]]
func TestLiveStreamMatchesHeadless(t *testing.T) {
	for _, v := range []view.View{view.Player, view.Omniscient} {
		t.Run(v.String(), func(t *testing.T) {
			clk := &fakeClock{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
			d := liveDriver(t, clk, "2027-01-04T12:00:00Z")
			g, err := d.Create("few-days")
			must(t, err)
			sub := NewSubscriber(1 << 20)
			ls := NewLive(g.ID(), v, 5*time.Minute, sub)
			must(t, g.Observe(ls))
			must(t, g.Join())
			must(t, g.SetSpeed(ladder(t, "1000", "")))
			clk.Advance(1700 * time.Millisecond)
			_, err = g.Act("restart", "app", map[string]json.RawMessage{})
			must(t, err)
			clk.Advance(3 * time.Millisecond)
			_, err = g.AlertSet("few", "customers<100")
			must(t, err)
			clk.Advance(time.Second)
			_, err = g.AlertAck("few")
			must(t, err)
			clk.Advance(1234 * time.Millisecond)
			must(t, g.SetSpeed(ladder(t, live.Max, "2027-01-04T09:00:00Z")))
			settled(t, g, func(in live.Info) bool { return in.Target == "1" })
			must(t, g.SetSpeed(ladder(t, live.Max, "")))
			settled(t, g, func(in live.Info) bool { return in.Status == live.Ended })
			msgs := drain(sub)
			if _, open := <-sub.Messages(); open || sub.Err() != nil {
				t.Fatalf("the subscriber after the end: err %v", sub.Err())
			}

			raw, err := os.ReadFile("../../schema/stream-v1.schema.json")
			must(t, err)
			var sch map[string]any
			must(t, json.Unmarshal(raw, &sch))
			for _, m := range msgs {
				data, err := Marshal(m)
				must(t, err)
				if errs := check(sch, sch, decode(t, string(data)), ""); errs != nil {
					t.Fatalf("%.200s: %v", data, errs)
				}
			}

			var doc *save.Document
			must(t, g.Read(func(s *session.Session) { doc = s.Save() }))
			want, _, _ := cut(t, registries(t), doc, v, 5*time.Minute)

			var got []string
			var reasons []string
			var held []string
			for i, m := range msgs {
				if Head(m).Seq != int64(i+1) {
					t.Fatalf("message %d has seq %d", i, Head(m).Seq)
				}
				switch m := m.(type) {
				case *Speed:
					reasons = append(reasons, m.Status+"/"+m.Target+"/"+m.Reason)
					held = append(held, fmt.Sprintf("%v/%v", m.HeldBy, m.Until != nil))
					if m.Until != nil && *m.Until != "2027-01-04T09:00:00Z" && *m.Until != "2027-02-01T00:00:00Z" {
						t.Fatalf("a speed message's until: %s", *m.Until)
					}
					continue
				case *Hello:
					if m.Game == nil || *m.Game != g.ID() {
						t.Fatalf("the hello's game: %v", m.Game)
					}
				case *Frame:
					if m.Speed == nil {
						t.Fatalf("a live frame without its speed: %+v", m)
					}
				}
				got = append(got, comparable(t, m))
			}
			if len(got) != len(want) {
				t.Fatalf("%d messages live, %d headless", len(got), len(want))
			}
			for i := range want {
				if w := comparable(t, want[i]); got[i] != w {
					t.Fatalf("message %d:\nlive:     %s\nheadless: %s", i, got[i], w)
				}
			}
			wantReasons := []string{"running/1/join", "running/1000/player", "running/1/alert", "running/1/alert_released",
				"running/max/player", "running/1/until_reached", "running/max/player"}
			if !slices.Equal(reasons, wantReasons) {
				t.Fatalf("the speed messages: %v", reasons)
			}
			wantHeld := []string{"[]/false", "[]/false", "[few]/false", "[]/false", "[]/true", "[]/false", "[]/true"}
			if !slices.Equal(held, wantHeld) {
				t.Fatalf("the speed messages' holding rules and bounds: %v", held)
			}
		})
	}
}

// Without a cadence a live stream closes a frame about every 100 ms of
// the driver's real time while ticks run, each with the speed, and the
// span run before a leave.
//
// @test-link [[rule_stream_cadence]]
// @test-link [[req_state_stream]]
func TestLiveStreamFramesByRealTime(t *testing.T) {
	clk := &fakeClock{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	d := liveDriver(t, clk, "2027-01-05T00:00:00Z")
	g, err := d.Create("few-days")
	must(t, err)
	sub := NewSubscriber(1 << 16)
	must(t, g.Observe(NewLive(g.ID(), view.Player, 0, sub)))
	must(t, g.Join())
	must(t, g.SetSpeed(ladder(t, "100", "")))
	for range 10 {
		clk.Advance(50 * time.Millisecond)
		if _, err := g.Info(); err != nil {
			t.Fatal(err)
		}
	}
	clk.Advance(20 * time.Millisecond)
	must(t, g.Leave())
	var spans [][2]int64
	var last *Speed
	for _, m := range drain(sub) {
		switch m := m.(type) {
		case *Frame:
			if m.Speed == nil || m.Speed.Target != "100" {
				t.Fatalf("a frame's speed: %+v", m.Speed)
			}
			spans = append(spans, [2]int64{m.FromTick, m.ToTick})
		case *Speed:
			last = m
		}
	}
	want := [][2]int64{{0, 10}, {10, 20}, {20, 30}, {30, 40}, {40, 50}, {50, 52}}
	if !slices.Equal(spans, want) {
		t.Fatalf("the frames' spans: %v", spans)
	}
	if last == nil || last.Status != "stopped" || last.Reason != "leave" || last.Tick != 52 {
		t.Fatalf("the last speed message: %+v", last)
	}
}

// A subscriber that stops reading is dropped, and the game keeps its
// speed.
//
// @test-link [[rule_slow_subscriber_dropped]]
func TestLiveSubscriberThatStopsReadingIsDropped(t *testing.T) {
	clk := &fakeClock{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	d := liveDriver(t, clk, "2027-01-05T00:00:00Z")
	g, err := d.Create("few-days")
	must(t, err)
	sub := NewSubscriber(8)
	ls := NewLive(g.ID(), view.Omniscient, time.Minute, sub)
	must(t, g.Observe(ls))
	must(t, g.Join())
	must(t, g.SetSpeed(ladder(t, "1000", "")))
	for range 3 {
		clk.Advance(time.Second)
		in, err := g.Info()
		must(t, err)
		if in.Target != "1000" {
			t.Fatalf("the speed became %s", in.Target)
		}
	}
	in, err := g.Info()
	must(t, err)
	if in.Tick != 3000 || !ls.Done() || sub.Err() != ErrFellBehind {
		t.Fatalf("tick %d, done %v, err %v", in.Tick, ls.Done(), sub.Err())
	}
}

// M4a (MS §17.4, at wave 6's gate): a live game holds x1, x10, x100,
// x1000 and x10,000 on the real clock, x10,000 with no subscriber and with
// one omniscient subscriber at a game-time cadence. Run on the reference
// machine with ARCHGM_M4A=1 (seconds per speed in ARCHGM_M4A_SECONDS,
// default 3); it logs each achieved speed.
//
// @test-link [[rule_slow_machine_never_catches_up]]
// @test-link [[rule_speed_ladder]]
func TestM4aAchievedSpeeds(t *testing.T) {
	if os.Getenv("ARCHGM_M4A") == "" {
		t.Skip("M4a runs on the reference machine: ARCHGM_M4A=1")
	}
	secs := 3
	if s := os.Getenv("ARCHGM_M4A_SECONDS"); s != "" {
		if _, err := fmt.Sscan(s, &secs); err != nil {
			t.Fatal(err)
		}
	}
	window := time.Duration(secs) * time.Second
	cases := []struct {
		speed      string
		subscriber bool
	}{
		{"1", false}, {"10", false}, {"100", false}, {"1000", false}, {"10000", false}, {"10000", true},
	}
	for _, c := range cases {
		d := liveDriver(t, live.RealClock(), "2027-01-07T00:00:00Z")
		g, err := d.Create("few-days")
		must(t, err)
		var sub *Subscriber
		if c.subscriber {
			sub = NewSubscriber(1 << 12)
			must(t, g.Observe(NewLive(g.ID(), view.Omniscient, time.Minute, sub)))
			go func() {
				for range sub.Messages() {
				}
			}()
		}
		must(t, g.Join())
		must(t, g.SetSpeed(ladder(t, c.speed, "")))
		before, err := g.Info()
		must(t, err)
		start := time.Now()
		time.Sleep(window)
		after, err := g.Info()
		must(t, err)
		elapsed := time.Since(start)
		achieved := float64(after.Tick-before.Tick) / elapsed.Seconds()
		target := float64(ladder(t, c.speed, "").Ladder)
		t.Logf("M4a x%s subscriber=%v: achieved %.1f ticks/s over %v (%.1f%% of target; last second %.1f)",
			c.speed, c.subscriber, achieved, elapsed.Round(time.Millisecond), 100*achieved/target, after.Achieved)
		if sub != nil && sub.Err() != nil {
			t.Logf("M4a: the subscriber was dropped: %v", sub.Err())
		}
		d.Shutdown()
	}
}
