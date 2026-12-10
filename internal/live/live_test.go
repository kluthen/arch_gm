package live

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

const fewDays = "../../testdata/scenarios/valid/few-days/scenario.yaml"

// noEvents, as an edit, empties the scenario's events.
const noEvents = "<no events>"

func registries(t testing.TB) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// fakeClock is a clock tests move by hand.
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

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) NewTimer(d time.Duration) Timer {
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

// Advance waits until a running game sleeps on the clock, then moves the
// clock by d. A game sleeps on a timer once it has run its batch and
// served the requests that arrived meanwhile; moved before that, the
// clock would let the test's next request be served before the batch the
// move owes, on the tick the game was at. For a game that is not running
// (it sleeps on no timer), and from an observer, use move.
func (c *fakeClock) Advance(d time.Duration) {
	c.asleep()
	c.move(d)
}

// asleep waits until a timer is pending on the clock.
func (c *fakeClock) asleep() {
	deadline := time.Now().Add(10 * time.Second)
	for {
		c.mu.Lock()
		n := len(c.timers)
		c.mu.Unlock()
		if n > 0 {
			return
		}
		if time.Now().After(deadline) {
			panic("fakeClock: no game sleeps on the clock: a game not running is moved with move")
		}
		time.Sleep(50 * time.Microsecond)
	}
}

// move moves the clock by d and fires the timers then due.
func (c *fakeClock) move(d time.Duration) {
	c.mu.Lock()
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

// scenarioText is the few-days scenario's text, each pair of edits
// replacing one text that must be there exactly once, noEvents as the
// last emptying its events.
func scenarioText(t testing.TB, edits ...string) string {
	t.Helper()
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if len(edits)%2 == 1 && edits[len(edits)-1] == noEvents {
		text = text[:strings.Index(text, "\nevents:\n")] + "\nevents: []\n"
		edits = edits[:len(edits)-1]
	}
	for i := 0; i < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	return text
}

// setup is a driver on a fake clock whose scenarios root holds few-days
// with edits, and whose data directory is data ("" for none).
type setup struct {
	clk  *fakeClock
	set  *registry.Set
	root string
	data string
	d    *Driver
}

func newSetup(t *testing.T, data string, edits ...string) *setup {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "few-days"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "few-days", "scenario.yaml"), []byte(scenarioText(t, edits...)), 0o644); err != nil {
		t.Fatal(err)
	}
	st := &setup{clk: newFakeClock(), set: registries(t), root: root, data: data}
	st.open(t)
	return st
}

// open starts a driver on the setup's clock, scenarios and data.
func (st *setup) open(t *testing.T) {
	t.Helper()
	d, err := Open(Options{Set: st.set, Scenarios: st.root, Data: st.data, Clock: st.clk,
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	if err != nil {
		t.Fatal(err)
	}
	st.d = d
	t.Cleanup(d.Shutdown)
}

func (st *setup) create(t *testing.T) *Game {
	t.Helper()
	g, err := st.d.Create("few-days")
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func info(t *testing.T, g *Game) Info {
	t.Helper()
	in, err := g.Info()
	if err != nil {
		t.Fatal(err)
	}
	return in
}

// settled polls the game until its info meets cond. A request is served
// after the batch its arrival woke the game for, so a run at max starts in
// the batch that follows it: a call made right after the request can be
// served before that run.
func settled(t *testing.T, g *Game, cond func(Info) bool) Info {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		in := info(t, g)
		if cond(in) {
			return in
		}
		if time.Now().After(deadline) {
			t.Fatalf("the game never settled: %+v", in)
		}
		time.Sleep(50 * time.Microsecond)
	}
}

// backToX1 is a run at max over: its bound reached, the speed back to x1.
func backToX1(in Info) bool { return in.Target == "1" }

// over is a game ended.
func over(in Info) bool { return in.Status == Ended }

func code(err error) string {
	var e *session.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func refused(t *testing.T, err error, want string) {
	t.Helper()
	if code(err) != want {
		t.Fatalf("got %v, want %s", err, want)
	}
}

func speed(t *testing.T, s string) Speed {
	t.Helper()
	sp, err := ParseSpeed(s, "")
	ok(t, err)
	return sp
}

// recorder is an observer that records what it is told and, as a slow
// machine, moves the clock by cost after every tick.
type recorder struct {
	clk     *fakeClock
	cost    time.Duration
	mu      sync.Mutex
	ticks   []int64
	changes []Change
	batches []Batch
	done    bool
}

func (r *recorder) Attach(s *session.Session, st State) {}
func (r *recorder) Tick(s *session.Session) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ticks = append(r.ticks, s.Tick())
	if r.cost > 0 {
		r.clk.move(r.cost)
	}
}
func (r *recorder) Change(s *session.Session, c Change) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.changes = append(r.changes, c)
}
func (r *recorder) Batch(s *session.Session, b Batch) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.batches = append(r.batches, b)
}
func (r *recorder) Done() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.done
}

func (r *recorder) reasons() []Reason {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Reason
	for _, c := range r.changes {
		out = append(out, c.Reason)
	}
	return out
}

// A new game is stopped at tick 0 and takes no action; joining starts it
// at x1, a second join is refused; no speed off the ladder, 0 included, is
// accepted.
//
// @test-link [[rule_new_game_waits_for_its_player]]
// @test-link [[rule_one_player_per_game]]
// @test-link [[rule_unjoined_game_takes_no_action]]
// @test-link [[rule_speed_ladder]]
// @test-link [[module_live_driver]]
// @test-link [[req_live_play]]
func TestNewGameWaitsForItsPlayer(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	if g.ID() != "few-days-1" {
		t.Fatalf("id %s", g.ID())
	}
	if g2 := st.create(t); g2.ID() != "few-days-2" {
		t.Fatalf("second id %s", g2.ID())
	}
	st.clk.move(time.Hour)
	if in := info(t, g); in.Status != Stopped || in.Tick != 0 || in.Target != "1" {
		t.Fatalf("a new game an hour later: %+v", in)
	}
	_, err := g.Act("restart", "app", map[string]json.RawMessage{})
	refused(t, err, CodeNotJoined)
	_, err = g.AlertSet("few", "customers<100")
	refused(t, err, CodeNotJoined)
	refused(t, g.SetSpeed(speed(t, "10")), CodeNotJoined)
	refused(t, g.Leave(), CodeNotJoined)
	var tick int64 = -1
	ok(t, g.Read(func(s *session.Session) { tick = s.State(view.Player).Tick }))
	if tick != 0 {
		t.Fatalf("a state read on a stopped game: tick %d", tick)
	}

	ok(t, g.Join())
	refused(t, g.Join(), CodeAlreadyJoined)
	if in := info(t, g); in.Status != Running || in.Target != "1" {
		t.Fatalf("joined: %+v", in)
	}
	st.clk.Advance(time.Second)
	if in := info(t, g); in.Tick != 1 {
		t.Fatalf("a second at x1: tick %d", in.Tick)
	}
	st.clk.Advance(5 * time.Second)
	if in := info(t, g); in.Tick != 6 {
		t.Fatalf("six seconds at x1: tick %d", in.Tick)
	}

	for _, s := range []string{"0", "50", "2", "-1", "", "1.0", "100000", "MAX"} {
		_, err := ParseSpeed(s, "")
		refused(t, err, CodeInvalidSpeed)
	}
	refused(t, g.SetSpeed(Speed{}), CodeInvalidSpeed)
	refused(t, g.SetSpeed(Speed{Ladder: 50}), CodeInvalidSpeed)
	_, err = ParseSpeed("10", MonthEnd)
	refused(t, err, session.CodeInvalidParams)
	_, err = ParseSpeed(Max, "tomorrow")
	refused(t, err, session.CodeInvalidParams)
	if in := info(t, g); in.Target != "1" {
		t.Fatalf("after the refusals: %+v", in)
	}
}

// Each rung of the ladder runs that many ticks per real second.
//
// @test-link [[rule_speed_ladder]]
// @test-link [[module_live_driver]]
func TestSpeedLadder(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	ok(t, g.Join())
	for _, rung := range []string{"1", "10", "100", "1000", "10000"} {
		ok(t, g.SetSpeed(speed(t, rung)))
		before := info(t, g).Tick
		st.clk.Advance(time.Second)
		in := info(t, g)
		if got := in.Tick - before; got != speed(t, rung).Ladder || in.Target != rung {
			t.Errorf("x%s: %d ticks in a second, target %s", rung, got, in.Target)
		}
	}
}

// Leaving stops the clock and forgets the speed; the game resumes exactly
// where it was left, at x1.
//
// @test-link [[rule_leave_is_the_only_stop]]
// @test-link [[rule_one_player_per_game]]
// @test-link [[rule_no_inactivity_timeout]]
// @test-link [[module_live_driver]]
func TestLeaveStopsTheClock(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "100")))
	st.clk.Advance(time.Second)
	if in := info(t, g); in.Tick != 100 {
		t.Fatalf("a second at x100: tick %d", in.Tick)
	}
	ok(t, g.Leave())
	st.clk.move(24 * time.Hour)
	if in := info(t, g); in.Status != Stopped || in.Tick != 100 || in.Target != "1" {
		t.Fatalf("a day after the leave: %+v", in)
	}
	ok(t, g.Join())
	if in := info(t, g); in.Target != "1" {
		t.Fatalf("rejoined at %s", in.Target)
	}
	st.clk.Advance(time.Second)
	if in := info(t, g); in.Tick != 101 {
		t.Fatalf("a second after the rejoin: tick %d", in.Tick)
	}
}

// A firing alert stops the batch at its tick and drops the speed to x1;
// any faster speed is refused with speed_held, listing the alerts, until
// the alert is acknowledged or its rule deleted. The state lists the rules
// holding the speed, none from the release on, and the release is a
// change for the reason alert_released, no rule holding.
//
// @test-link [[rule_firing_alert_drops_speed_to_x1]]
// @test-link [[specification_state_stream]]
// @test-link [[entity_state_document]]
// @test-link [[rule_requests_applied_between_batches]]
// @test-link [[module_live_driver]]
func TestFiringAlertDropsTheSpeed(t *testing.T) {
	for _, release := range []string{"ack", "delete"} {
		t.Run(release, func(t *testing.T) {
			st := newSetup(t, "", noEvents)
			g := st.create(t)
			// With an observer the game steps tick by tick, without in
			// strides: both stop at the firing tick.
			rec := &recorder{clk: st.clk}
			if release == "delete" {
				ok(t, g.Observe(rec))
			}
			ok(t, g.Join())
			ok(t, g.SetSpeed(speed(t, "10000")))
			st.clk.Advance(time.Second)
			at, err := g.AlertSet("few", "customers<100")
			ok(t, err)
			_, err = g.AlertSet("cash", "cash<1.00")
			ok(t, err)
			st.clk.Advance(time.Second)
			in := info(t, g)
			if in.Tick != at+1 || in.Target != "1" {
				t.Fatalf("the alert set at tick %d: then %+v", at, in)
			}
			var log []sim.AlertChange
			ok(t, g.Read(func(s *session.Session) { log = s.AlertLog(0) }))
			if len(log) != 1 || log[0].Tick != at || log[0].Change != sim.ChangeFired {
				t.Fatalf("the alert log: %+v", log)
			}
			if got := rec.reasons(); release == "delete" && !slices.Equal(got, []Reason{ReasonJoin, ReasonPlayer, ReasonAlert}) {
				t.Fatalf("the changes: %v", got)
			}
			for _, s := range []string{"10", Max} {
				err := g.SetSpeed(speed(t, s))
				refused(t, err, CodeSpeedHeld)
				if !strings.Contains(err.Error(), "few") || strings.Contains(err.Error(), "cash") {
					t.Fatalf("speed_held does not list the firing alert alone: %v", err)
				}
			}
			ok(t, g.SetSpeed(speed(t, "1")))
			st.clk.Advance(3 * time.Second)
			if in := info(t, g); in.Tick != at+4 {
				t.Fatalf("held at x1: tick %d", in.Tick)
			}
			if d, err := g.State(view.Player); err != nil || !slices.Equal(d.HeldBy, []string{"few"}) || d.Until != nil {
				t.Fatalf("held: the state's held_by %v, until %v (%v)", d.HeldBy, d.Until, err)
			}
			if release == "ack" {
				_, err = g.AlertAck("few")
			} else {
				_, err = g.AlertDelete("few")
			}
			ok(t, err)
			if d, err := g.State(view.Player); err != nil || d.HeldBy == nil || len(d.HeldBy) != 0 {
				t.Fatalf("released: the state's held_by %v (%v)", d.HeldBy, err)
			}
			if release == "delete" {
				rec.mu.Lock()
				last := rec.changes[len(rec.changes)-1]
				rec.mu.Unlock()
				if last.Reason != ReasonAlertReleased || len(last.HeldBy) != 0 || last.Target != "1" || last.Until != nil {
					t.Fatalf("the release's change: %+v", last)
				}
			}
			ok(t, g.SetSpeed(speed(t, "1000")))
			st.clk.Advance(time.Second)
			if in := info(t, g); in.Tick != at+1004 || in.Target != "1000" {
				t.Fatalf("released: %+v", in)
			}
		})
	}
}

// A customers_lost notice, the game's own message, never changes the speed:
// with no alert rule the game runs on at x10,000 through the minutes
// customers leave in.
//
// @test-link [[rule_notices_are_not_alerts]]
// @test-link [[module_live_driver]]
func TestNoticeNeverChangesTheSpeed(t *testing.T) {
	st := newSetup(t, "", "initial_customers: 10", "initial_customers: 10000",
		"churn:         {model: linear_hazard}", "churn:         {model: linear_hazard, base_per_month: 0.5}", noEvents)
	g := st.create(t)
	rec := &recorder{clk: st.clk}
	ok(t, g.Observe(rec))
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(time.Second)
	st.clk.Advance(time.Second)
	var lost int
	ok(t, g.Read(func(s *session.Session) {
		for _, n := range s.Notices(0) {
			if n.Kind == sim.NoticeCustomersLost {
				lost++
			}
		}
	}))
	if lost == 0 {
		t.Fatal("no customers_lost notice raised")
	}
	if in := info(t, g); in.Target != "10000" || in.Tick != 20000 {
		t.Fatalf("after %d customers_lost notices: %+v", lost, in)
	}
	if got := rec.reasons(); !slices.Equal(got, []Reason{ReasonJoin, ReasonPlayer}) {
		t.Fatalf("the changes: %v", got)
	}
}

// A batch never passes 10 ms of real time: on a machine too slow for its
// speed the game runs slower, its achieved speed shows it, and the ticks
// it could not run are dropped, never caught up.
//
// @test-link [[rule_slow_machine_never_catches_up]]
// @test-link [[module_live_driver]]
func TestSlowMachineNeverCatchesUp(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	rec := &recorder{clk: st.clk, cost: time.Millisecond}
	ok(t, g.Observe(rec))
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "10000")))
	start := info(t, g).Tick
	// Each move wakes the game asleep on its timer, for one batch: a
	// request between two moves could run a second one before it.
	for range 100 {
		st.clk.Advance(time.Millisecond)
	}
	in := info(t, g)
	rec.mu.Lock()
	var ran int64
	for _, b := range rec.batches {
		if d := b.End.Sub(b.Start); d > BatchBudget {
			t.Errorf("a batch of %d ticks took %v", b.Ticks, d)
		}
		ran += b.Ticks
	}
	rec.cost = 0
	rec.mu.Unlock()
	if in.Tick-start != ran || ran > 101*10 {
		t.Fatalf("%d ticks run in 100 batches of at most 10 ms (%d by the game)", ran, in.Tick-start)
	}
	if in.Achieved <= 0 || in.Achieved > 1000 {
		t.Fatalf("achieved %v at x10,000 on a machine that runs 1000 ticks a second", in.Achieved)
	}
	if in.Target != "10000" {
		t.Fatalf("the target became %s", in.Target)
	}
	// Fast again: the next batch runs what is owed since the last one
	// started (its 10 ms and 1 ms more), nothing of what was dropped.
	before := in.Tick
	st.clk.Advance(time.Millisecond)
	if got := info(t, g).Tick - before; got != 110 {
		t.Fatalf("the first fast batch ran %d ticks, want 110", got)
	}
}

// Run until stops at its bound, an instant or the month's end, and returns
// the speed to x1; a bound not after the game's time is refused.
//
// @test-link [[rule_run_until_bound]]
// @test-link [[module_live_driver]]
func TestRunUntil(t *testing.T) {
	st := newSetup(t, "", `start: "2027-01-04T00:00:00Z"`, `start: "2027-01-31T23:00:00Z"`,
		`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-02-03T00:00:00Z"`, noEvents)
	g := st.create(t)
	rec := &recorder{clk: st.clk}
	ok(t, g.Observe(rec))
	ok(t, g.Join())
	sp, err := ParseSpeed(Max, "2027-01-31T23:30:00Z")
	ok(t, err)
	ok(t, g.SetSpeed(sp))
	if in := settled(t, g, backToX1); in.Tick != 1800 {
		t.Fatalf("run until 23:30: %+v", in)
	}
	ok(t, g.SetSpeed(speed(t, Max)))
	if in := settled(t, g, backToX1); in.Tick != 3600 || !in.Time.Equal(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("run until month-end: %+v", in)
	}
	if got := rec.reasons(); !slices.Equal(got, []Reason{ReasonJoin, ReasonPlayer, ReasonUntil, ReasonPlayer, ReasonUntil}) {
		t.Fatalf("the changes: %v", got)
	}
	sp, err = ParseSpeed(Max, "2027-02-01T00:00:00Z")
	ok(t, err)
	refused(t, g.SetSpeed(sp), session.CodeInvalidParams)
}

// waitFor runs a wait in the background, once the game holds it.
func waitFor(t *testing.T, g *Game, timeout time.Duration, since *int64) <-chan WaitResult {
	t.Helper()
	out := make(chan WaitResult, 1)
	var before int
	ok(t, g.do(func() { before = len(g.waiters) }))
	go func() {
		r, err := g.Wait(context.Background(), timeout, since)
		if err != nil {
			t.Error(err)
		}
		out <- r
	}()
	for {
		var n int
		ok(t, g.do(func() { n = len(g.waiters) }))
		if n > before {
			return out
		}
		select {
		case r := <-out:
			out <- r
			return out
		case <-time.After(time.Millisecond):
		}
	}
}

func waited(t *testing.T, g *Game, ch <-chan WaitResult) WaitResult {
	t.Helper()
	info(t, g) // a request wakes the game: its batch answers the wait
	select {
	case r := <-ch:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("the wait did not return")
		return WaitResult{}
	}
}

func wait(t *testing.T, g *Game, timeout time.Duration, since *int64) WaitResult {
	t.Helper()
	r, err := g.Wait(context.Background(), timeout, since)
	ok(t, err)
	return r
}

// The wait returns for each of its reasons, the timeout included, and at
// once for an alert that fired and resolved since the previous wait.
//
// @test-link [[req_blocking_wait]]
// @test-link [[module_live_driver]]
func TestWaitReasons(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	if r := wait(t, g, 0, nil); r.Reason != WaitStopped || r.Tick != 0 {
		t.Fatalf("a wait on a new game: %+v", r)
	}
	ok(t, g.Join())

	ch := waitFor(t, g, 5*time.Second, nil)
	st.clk.Advance(4 * time.Second)
	info(t, g)
	select {
	case r := <-ch:
		t.Fatalf("returned before its timeout: %+v", r)
	default:
	}
	st.clk.Advance(time.Second)
	if r := waited(t, g, ch); r.Reason != WaitTimeout || r.Tick != 5 {
		t.Fatalf("the timeout: %+v", r)
	}

	// An alert that fires and resolves between two waits.
	at, err := g.AlertSet("few", "customers<100")
	ok(t, err)
	st.clk.Advance(time.Second)
	_, err = g.AlertDelete("few")
	ok(t, err)
	st.clk.Advance(time.Second)
	var alerts []view.Alert
	ok(t, g.Read(func(s *session.Session) { alerts = s.Alerts(view.Player) }))
	if len(alerts) != 0 {
		t.Fatalf("the rule is still there: %+v", alerts)
	}
	r := wait(t, g, time.Second, nil)
	if r.Reason != WaitAlert || r.Since != 5 || len(r.AlertChanges) != 2 || r.AlertChanges[0].Tick != at {
		t.Fatalf("the wait after an alert fired and resolved: %+v", r)
	}
	// The next one has seen it.
	ch = waitFor(t, g, time.Second, nil)
	st.clk.Advance(time.Second)
	if r := waited(t, g, ch); r.Reason != WaitTimeout || r.Since != at+2 {
		t.Fatalf("the following wait: %+v", r)
	}

	// An alert firing while waiting.
	ch = waitFor(t, g, time.Minute, nil)
	_, err = g.AlertSet("again", "customers<100")
	ok(t, err)
	st.clk.Advance(time.Second)
	if r := waited(t, g, ch); r.Reason != WaitAlert || len(r.Alerts) != 1 || r.Alerts[0].Rule != "again" {
		t.Fatalf("an alert while waiting: %+v", r)
	}
	if r := wait(t, g, time.Second, nil); r.Reason != WaitAlert {
		t.Fatalf("an alert firing and unacknowledged: %+v", r)
	}
	_, err = g.AlertAck("again")
	ok(t, err)
	st.clk.Advance(time.Second)

	// A run-until bound.
	ch = waitFor(t, g, time.Minute, nil)
	in := info(t, g)
	sp, err := ParseSpeed(Max, in.Time.Add(time.Hour).Format(time.RFC3339))
	ok(t, err)
	ok(t, g.SetSpeed(sp))
	if r := waited(t, g, ch); r.Reason != WaitUntilReached || r.Tick != in.Tick+3600 {
		t.Fatalf("run until: %+v", r)
	}

	// The player leaves.
	ch = waitFor(t, g, time.Minute, nil)
	ok(t, g.Leave())
	if r := waited(t, g, ch); r.Reason != WaitStopped {
		t.Fatalf("the leave: %+v", r)
	}

	// The game ends.
	ok(t, g.Join())
	ch = waitFor(t, g, MaxWaitTimeout, nil)
	ok(t, g.SetSpeed(speed(t, Max)))
	if r := waited(t, g, ch); r.Reason != WaitEnded || r.Status != Ended {
		t.Fatalf("the end: %+v", r)
	}
	if r := wait(t, g, 0, nil); r.Reason != WaitEnded {
		t.Fatalf("a wait on an ended game: %+v", r)
	}
	if _, err := g.Wait(context.Background(), MaxWaitTimeout+time.Second, nil); code(err) != session.CodeInvalidParams {
		t.Fatalf("a timeout over 300 s: %v", err)
	}
	refused(t, g.Join(), session.CodeGameEnded)
}

// A live game whose actions landed on ticks set by real time replays
// identically, and equals the save produced by stepping the same action
// log on the author path.
//
// @test-link [[rule_requests_applied_between_batches]]
// @test-link [[module_live_driver]]
// @test-link [[req_live_play]]
// @test-link [[rule_speed_never_changes_the_game]]
func TestLiveSaveReplaysIdentically(t *testing.T) {
	st := newSetup(t, "", `end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-05T00:00:00Z"`, noEvents)
	g := st.create(t)
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "1000")))
	steps := []time.Duration{1300 * time.Millisecond, 7 * time.Millisecond, 2500 * time.Millisecond, 999 * time.Millisecond}
	for i, d := range steps {
		st.clk.Advance(d)
		switch i {
		case 0:
			_, err := g.Act("restart", "app", map[string]json.RawMessage{})
			ok(t, err)
		case 1:
			_, err := g.AlertSet("low", "customers<9")
			ok(t, err)
		case 2:
			_, err := g.Act("resize", "app", map[string]json.RawMessage{"size": json.RawMessage(`"vm-2"`)})
			ok(t, err)
		case 3:
			_, err := g.AlertDelete("low")
			ok(t, err)
		}
	}
	st.clk.Advance(time.Second)
	ok(t, g.Leave())
	var doc *save.Document
	ok(t, g.Read(func(s *session.Session) { doc = s.Save() }))
	if len(doc.Actions) != 4 {
		t.Fatalf("the save's actions: %+v", doc.Actions)
	}
	want := encode(t, doc)

	loaded, err := session.Load(st.set, doc, session.LoadOptions{})
	ok(t, err)
	if got := encode(t, loaded.Save()); !bytes.Equal(got, want) {
		t.Fatal("the loaded save differs from the live one")
	}

	sc, err := scenario.LoadFile(st.set, nil, filepath.Join(st.root, "few-days", "scenario.yaml"))
	ok(t, err)
	author, err := session.New(st.set, sc)
	ok(t, err)
	for _, a := range doc.Actions {
		if n := a.Tick - author.Tick(); n > 0 {
			_, err := author.Step(n, false)
			ok(t, err)
		}
		if a.Target != "" {
			_, err = author.Act(a.Kind, a.Target, a.Params)
		} else {
			var rule struct{ Rule, Condition string }
			ok(t, json.Unmarshal(mustJSON(t, a.Params), &rule))
			switch a.Kind {
			case "alert_set":
				_, err = author.AlertSet(rule.Rule, rule.Condition)
			case "alert_delete":
				_, err = author.AlertDelete(rule.Rule)
			}
		}
		ok(t, err)
	}
	_, err = author.Step(doc.Tick-author.Tick(), false)
	ok(t, err)
	if got := encode(t, author.Save()); !bytes.Equal(got, want) {
		t.Fatal("the author path's save differs from the live one")
	}
}

func encode(t *testing.T, d *save.Document) []byte {
	t.Helper()
	b, err := save.Encode(d)
	ok(t, err)
	return b
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	ok(t, err)
	return b
}

// An observer that is done is called no more, and the game keeps its pace.
//
// @test-link [[module_live_driver]]
// @test-link [[rule_slow_subscriber_dropped]]
func TestDoneObserverRemoved(t *testing.T) {
	st := newSetup(t, "", noEvents)
	g := st.create(t)
	rec := &recorder{clk: st.clk}
	ok(t, g.Observe(rec))
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "100")))
	st.clk.Advance(time.Second)
	rec.mu.Lock()
	rec.done = true
	seen := len(rec.ticks)
	rec.mu.Unlock()
	st.clk.Advance(time.Second)
	info(t, g)
	st.clk.Advance(time.Second)
	if in := info(t, g); in.Tick != 300 {
		t.Fatalf("tick %d after three seconds at x100", in.Tick)
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.ticks) > seen+100 {
		t.Fatalf("called for %d ticks once done", len(rec.ticks)-seen)
	}
	var n int
	ok(t, g.do(func() { n = len(g.observers) }))
	if n != 0 {
		t.Fatalf("%d observers left", n)
	}
}

// live sits below the transports: it never imports stream or httpapi
// (specification_package_dependencies).
//
// @test-link [[specification_package_dependencies]]
// @test-link [[module_live_driver]]
func TestLiveNeverImportsTheTransports(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	ok(t, err)
	for _, dep := range strings.Fields(string(out)) {
		if strings.HasSuffix(dep, "/internal/stream") || strings.HasSuffix(dep, "/internal/httpapi") {
			t.Errorf("internal/live depends on %s", dep)
		}
	}
	if !strings.Contains(string(out), "/internal/session") {
		t.Fatalf("go list -deps: %s", out)
	}
}

func readSave(t *testing.T, st *setup, id string) *save.Document {
	t.Helper()
	doc, err := save.ReadFile(SavePath(st.data, id))
	ok(t, err)
	return doc
}

func liveSave(t *testing.T, g *Game) *save.Document {
	t.Helper()
	var doc *save.Document
	ok(t, g.Read(func(s *session.Session) { doc = s.Save() }))
	return doc
}

// sameSave fails unless the save on disk is the game's save now.
func sameSave(t *testing.T, st *setup, g *Game, when string) {
	t.Helper()
	if !bytes.Equal(encode(t, readSave(t, st, g.ID())), encode(t, liveSave(t, g))) {
		t.Fatalf("%s: the save on disk is not the game's", when)
	}
}

// noTemporaries fails if a write left a temporary file in the games
// directory.
func noTemporaries(t *testing.T, st *setup) {
	t.Helper()
	entries, err := os.ReadDir(GamesDir(st.data))
	ok(t, err)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), saveSuffix) && !strings.HasSuffix(e.Name(), saveSuffix+".snap") &&
			!strings.HasSuffix(e.Name(), logSuffix) {
			t.Errorf("a file left in the games directory: %s", e.Name())
		}
	}
}

// The server writes a game's save, atomically, when it is created, after
// every accepted action, on leave, at every daily checkpoint with its
// snapshot, when the game ends and on a normal shutdown.
//
// @test-link [[rule_server_writes_saves]]
// @test-link [[specification_server_data_directory]]
// @test-link [[module_live_driver]]
func TestSavesWrittenAtEachMoment(t *testing.T) {
	st := newSetup(t, t.TempDir(), noEvents)
	g := st.create(t)
	sameSave(t, st, g, "created")
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "100")))
	st.clk.Advance(time.Second)
	_, err := g.Act("restart", "app", map[string]json.RawMessage{})
	ok(t, err)
	sameSave(t, st, g, "after an action")
	st.clk.Advance(time.Second)
	_, err = g.AlertSet("low", "customers<9")
	ok(t, err)
	sameSave(t, st, g, "after an alert action")
	st.clk.Advance(time.Second)
	ok(t, g.Leave())
	sameSave(t, st, g, "on leave")
	if doc := readSave(t, st, g.ID()); doc.Tick != 300 || len(doc.Actions) != 2 {
		t.Fatalf("the save on leave: tick %d, %d actions", doc.Tick, len(doc.Actions))
	}

	// The first daily checkpoint, at tick 86,400: the batch stops there.
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(9 * time.Second)
	if in := info(t, g); in.Tick <= 86400 {
		t.Fatalf("tick %d", in.Tick)
	}
	doc := readSave(t, st, g.ID())
	if doc.Tick != 86400 || len(doc.Checkpoints) != 1 || doc.Checkpoints[0].Tick != 86400 {
		t.Fatalf("the save at the checkpoint: tick %d, checkpoints %+v", doc.Tick, doc.Checkpoints)
	}
	snap, err := save.ReadSnapshot(save.SnapshotPath(SavePath(st.data, g.ID())))
	ok(t, err)
	if snap.Tick != 86400 {
		t.Fatalf("the snapshot's tick %d", snap.Tick)
	}
	loaded, err := session.Load(st.set, doc, session.LoadOptions{Snapshot: snap})
	ok(t, err)
	if !loaded.FromSnapshot() {
		t.Fatal("the snapshot written at the checkpoint is not valid for its save")
	}

	// A normal shutdown leaves the running game and writes its save.
	other := st.create(t)
	ok(t, other.Join())
	st.clk.Advance(3 * time.Second)
	want := liveSave(t, g)
	wantOther := liveSave(t, other)
	st.d.Shutdown()
	for _, c := range []struct {
		id   string
		want *save.Document
	}{{g.ID(), want}, {other.ID(), wantOther}} {
		if got := readSave(t, st, c.id); !bytes.Equal(encode(t, got), encode(t, c.want)) {
			t.Fatalf("game %s: the save on shutdown is not the game's", c.id)
		}
	}
	if _, err := g.Info(); !errors.Is(err, ErrShutdown) {
		t.Fatalf("a request after the shutdown: %v", err)
	}
	if _, err := st.d.Create("few-days"); !errors.Is(err, ErrShutdown) {
		t.Fatalf("a creation after the shutdown: %v", err)
	}

	// The end.
	st.open(t)
	g = st.d.Game(g.ID())
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, Max)))
	settled(t, g, over)
	if doc := readSave(t, st, g.ID()); doc.Status != save.StatusEnded {
		t.Fatalf("the save at the end: %s", doc.Status)
	}
	sameSave(t, st, g, "at the end")
	noTemporaries(t, st)
}

// A restarted server reloads every unfinished save, stopped, each game
// resuming exactly where it was saved; a game the server did not shut
// down resumes from its last save, at most a game day earlier. A missing
// or corrupted snapshot only costs a full replay.
//
// @test-link [[rule_server_reloads_unfinished_games]]
// @test-link [[rule_server_writes_saves]]
// @test-link [[specification_server_data_directory]]
// @test-link [[module_live_driver]]
func TestRestartResumesExactly(t *testing.T) {
	st := newSetup(t, t.TempDir(), noEvents)
	left := st.create(t)
	running := st.create(t)
	ended := st.create(t)
	ok(t, left.Join())
	ok(t, left.SetSpeed(speed(t, "1000")))
	ok(t, running.Join())
	ok(t, running.SetSpeed(speed(t, "1000")))
	ok(t, ended.Join())
	st.clk.Advance(2 * time.Second)
	_, err := left.Act("restart", "app", map[string]json.RawMessage{})
	ok(t, err)
	st.clk.Advance(time.Second)
	ok(t, left.Leave())
	ok(t, ended.SetSpeed(speed(t, Max)))
	settled(t, ended, over)
	wantLeft, wantRunning := liveSave(t, left), liveSave(t, running)
	st.d.Shutdown()

	st.open(t)
	games := st.d.Games()
	if len(games) != 2 || games[0].ID() != left.ID() || games[1].ID() != running.ID() || st.d.Game(ended.ID()) != nil {
		t.Fatalf("the games reloaded: %v", games)
	}
	for _, c := range []struct {
		g    *Game
		want *save.Document
	}{{games[0], wantLeft}, {games[1], wantRunning}} {
		in := info(t, c.g)
		if in.Status != Stopped || in.Tick != c.want.Tick {
			t.Fatalf("game %s reloaded: %+v", c.g.ID(), in)
		}
		if got := liveSave(t, c.g); !bytes.Equal(encode(t, got), encode(t, c.want)) {
			t.Fatalf("game %s does not resume where it was saved", c.g.ID())
		}
	}
	if g := st.create(t); g.ID() != "few-days-4" {
		t.Fatalf("a new game after the restart: %s", g.ID())
	}
	g := st.d.Game(running.ID())
	ok(t, g.Join())
	st.clk.Advance(time.Second)
	if in := info(t, g); in.Tick != wantRunning.Tick+1 || in.Target != "1" {
		t.Fatalf("rejoined after the restart: %+v", in)
	}

	// The server dies past a checkpoint: the next one resumes from the
	// save at the checkpoint, from its snapshot.
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(9 * time.Second)
	if in := info(t, g); in.Tick <= 86400 {
		t.Fatalf("tick %d", in.Tick)
	}
	crashed := &setup{clk: st.clk, set: st.set, root: st.root, data: t.TempDir()}
	copyDir(t, GamesDir(st.data), GamesDir(crashed.data))
	crashed.open(t)
	var tick int64
	var fromSnapshot bool
	ok(t, crashed.d.Game(g.ID()).Read(func(s *session.Session) { tick, fromSnapshot = s.Tick(), s.FromSnapshot() }))
	if tick != 86400 || !fromSnapshot {
		t.Fatalf("after the crash: tick %d, from its snapshot %v", tick, fromSnapshot)
	}

	// A corrupted snapshot: the save replays in full.
	corrupt := &setup{clk: st.clk, set: st.set, root: st.root, data: t.TempDir()}
	copyDir(t, GamesDir(st.data), GamesDir(corrupt.data))
	snap := save.SnapshotPath(SavePath(corrupt.data, g.ID()))
	data, err := os.ReadFile(snap)
	ok(t, err)
	data[len(data)/2] ^= 0xff
	ok(t, os.WriteFile(snap, data, 0o644))
	corrupt.open(t)
	ok(t, corrupt.d.Game(g.ID()).Read(func(s *session.Session) { tick, fromSnapshot = s.Tick(), s.FromSnapshot() }))
	if tick != 86400 || fromSnapshot {
		t.Fatalf("with a corrupted snapshot: tick %d, from it %v", tick, fromSnapshot)
	}
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	ok(t, os.MkdirAll(to, 0o755))
	entries, err := os.ReadDir(from)
	ok(t, err)
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(from, e.Name()))
		ok(t, err)
		ok(t, os.WriteFile(filepath.Join(to, e.Name()), data, 0o644))
	}
}

// Every join, leave and speed change, and the release of the speed's hold,
// has its line in the live log, with its tick, the real time and, for a
// leave on shutdown, the reason shutdown.
//
// @test-link [[rule_live_log_beside_save]]
// @test-link [[specification_server_data_directory]]
func TestLiveLog(t *testing.T) {
	st := newSetup(t, t.TempDir(), noEvents)
	g := st.create(t)
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "1000")))
	st.clk.Advance(time.Second)
	_, err := g.AlertSet("few", "customers<100")
	ok(t, err)
	st.clk.Advance(time.Second)
	_, err = g.AlertAck("few")
	ok(t, err)
	sp, err := ParseSpeed(Max, "2027-01-04T01:00:00Z")
	ok(t, err)
	ok(t, g.SetSpeed(sp))
	settled(t, g, backToX1)
	ok(t, g.Leave())
	ok(t, g.Join())
	st.clk.Advance(1500 * time.Millisecond)
	st.d.Shutdown()

	got := logLines(t, st, g.ID())
	want := []string{
		"join 0 2026-12-08T12:00:00.000Z running 1 join",
		"speed 0 2026-12-08T12:00:00.000Z running 1000 player",
		"speed 1001 2026-12-08T12:00:02.000Z running 1 alert",
		"speed 1001 2026-12-08T12:00:02.000Z running 1 alert_released",
		"speed 1001 2026-12-08T12:00:02.000Z running max player",
		"speed 3600 2026-12-08T12:00:02.000Z running 1 until_reached",
		"leave 3600 2026-12-08T12:00:02.000Z stopped 1 leave",
		"join 3600 2026-12-08T12:00:02.000Z running 1 join",
		"leave 3601 2026-12-08T12:00:03.500Z stopped 1 shutdown",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the live log:\n%s", strings.Join(got, "\n"))
	}
}

// A game played to its end has its end line last: event end, status and
// reason ended, with its tick and the real time; a shutdown after it
// appends nothing.
//
// @test-link [[rule_live_log_beside_save]]
// @test-link [[specification_server_data_directory]]
func TestLiveLogEnd(t *testing.T) {
	st := newSetup(t, t.TempDir(), noEvents)
	g := st.create(t)
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, Max)))
	end := settled(t, g, over)
	st.d.Shutdown()

	got := logLines(t, st, g.ID())
	want := []string{
		"join 0 2026-12-08T12:00:00.000Z running 1 join",
		"speed 0 2026-12-08T12:00:00.000Z running max player",
		"end " + strconv.FormatInt(end.Tick, 10) + " 2026-12-08T12:00:00.000Z ended 1 ended",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the live log:\n%s", strings.Join(got, "\n"))
	}
}

// logLines reads the game's live log, each line checked to be in
// LogLine's form, as "event tick real_time status target reason".
func logLines(t *testing.T, st *setup, id string) []string {
	t.Helper()
	data, err := os.ReadFile(LogPath(st.data, id))
	ok(t, err)
	var got []string
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		var line LogLine
		dec := json.NewDecoder(strings.NewReader(l))
		dec.DisallowUnknownFields()
		ok(t, dec.Decode(&line))
		if again := string(mustJSON(t, line)); again != l {
			t.Fatalf("a line not in LogLine's form:\n%s\n%s", l, again)
		}
		got = append(got, strings.Join([]string{line.Event, strconv.FormatInt(line.Tick, 10), line.RealTime,
			line.Status, line.Target, line.Reason}, " "))
	}
	return got
}

// closingRecorder is a recorder the driver closes.
type closingRecorder struct {
	recorder
	closed bool
}

func (r *closingRecorder) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
}

// Deleting a running game stops it, closes its observers without an end,
// removes it from the listing and removes its save, snapshot and live log;
// any later request on it is refused, and its id is not given again.
//
// @test-link [[module_live_driver]]
// @test-link [[specification_server_data_directory]]
func TestDeleteRemovesTheGameAndItsFiles(t *testing.T) {
	data := t.TempDir()
	st := newSetup(t, data, noEvents)
	g := st.create(t)
	ok(t, g.Join())
	r := &closingRecorder{recorder: recorder{clk: st.clk}}
	ok(t, g.Observe(r))
	st.clk.Advance(3 * time.Second)
	settled(t, g, func(in Info) bool { return in.Tick >= 3 })
	path := SavePath(data, g.ID())
	ok(t, os.WriteFile(save.SnapshotPath(path), []byte("a snapshot"), 0o644))
	for _, p := range []string{path, save.SnapshotPath(path), LogPath(data, g.ID())} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("before the deletion: %v", err)
		}
	}

	ok(t, st.d.Delete(g.ID()))
	for _, p := range []string{path, save.SnapshotPath(path), LogPath(data, g.ID())} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s after the deletion: %v", p, err)
		}
	}
	r.mu.Lock()
	closed, reasons := r.closed, slices.Clone(r.changes)
	r.mu.Unlock()
	if !closed {
		t.Fatal("the observer was not closed")
	}
	for _, c := range reasons {
		if c.Reason == ReasonEnded || c.Reason == ReasonLeave || c.Reason == ReasonShutdown {
			t.Fatalf("a deleted game told its observer %s", c.Reason)
		}
	}
	if st.d.Game(g.ID()) != nil || len(st.d.Games()) != 0 {
		t.Fatal("the deleted game is still listed")
	}
	if _, err := g.Info(); !errors.Is(err, ErrNoGame) {
		t.Fatalf("a request on the deleted game: %v", err)
	}
	if _, err := g.Wait(context.Background(), 0, nil); !errors.Is(err, ErrNoGame) {
		t.Fatalf("a wait on the deleted game: %v", err)
	}
	if err := st.d.Delete(g.ID()); !errors.Is(err, ErrNoGame) {
		t.Fatalf("deleting it again: %v", err)
	}
	if g2 := st.create(t); g2.ID() != "few-days-2" {
		t.Fatalf("the next game's id %s", g2.ID())
	}
}
