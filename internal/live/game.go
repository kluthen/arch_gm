package live

// @spec-link [[req_live_play]]
// @spec-link [[rule_no_inactivity_timeout]]
// @spec-link [[rule_requests_applied_between_batches]]

import (
	"encoding/json"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// Game is one game the driver holds. Its methods are safe for concurrent
// use: each is a request served on the game's goroutine between two
// batches of ticks, and waits for it. None may be called from an
// Observer.
type Game struct {
	id    string
	d     *Driver
	clock Clock
	// created is the real time the driver took the game in: its creation,
	// or for a game reloaded from its save, which does not keep it, the
	// reload.
	created time.Time
	reqs    chan func()
	done    chan struct{} // closed once the goroutine has ended
	gone    error         // why it ended, ErrShutdown, ErrNoGame or ErrFailed; read once done is closed

	// Owned by the goroutine.
	s        *session.Session
	start    time.Time // tick 0's instant
	scenario string    // the scenario's id
	title    string
	status   Status
	pace     pacer
	quit     bool

	observers []Observer
	waiters   []*waiter
	since     int64 // wait's since by default
	waited    bool  // a wait has returned since the server started
	untilAt   int64 // the tick a run-until bound was last reached, -1 for none

	// released are the rules with an acknowledgement or a deletion
	// accepted for the tick releasedAt: they no longer hold the speed.
	released   map[string]bool
	releasedAt int64

	nextCheckpoint int64 // the tick of the next daily checkpoint

	lease *lease // the current lease, nil for none
}

// newGame holds session s as game id, stopped.
func newGame(d *Driver, id string, s *session.Session) *Game {
	doc := s.State(view.Player)
	now, err := time.Parse(time.RFC3339, doc.Time)
	if err != nil {
		panic(fmt.Sprintf("live: the state document's time %q: %v", doc.Time, err))
	}
	g := &Game{
		id: id, d: d, clock: d.opt.Clock, created: d.opt.Clock.Now(), reqs: make(chan func()), done: make(chan struct{}), gone: ErrShutdown,
		s: s, start: calendar.Instant(now, -s.Tick()), scenario: doc.Scenario.ID, title: doc.Scenario.Title,
		status: Stopped, untilAt: -1, released: map[string]bool{},
	}
	if s.Ended() {
		g.status = Ended
	}
	g.since = s.Tick()
	g.pace.speed = Speed{Ladder: 1}
	g.nextCheckpoint = calendar.NextMidnight(g.start, s.Tick())
	return g
}

// ID is the game's id, <scenario-id>-<n>.
func (g *Game) ID() string { return g.id }

// timeAt is tick's instant.
func (g *Game) timeAt(tick int64) time.Time { return calendar.Instant(g.start, tick) }

// tickAt is the first tick at or after instant t.
func (g *Game) tickAt(t time.Time) int64 {
	d := t.Sub(g.start)
	return int64((d + time.Second - 1) / time.Second)
}

// do runs f on the game's goroutine, between two batches, and waits for
// it.
// @spec-link [[module_live_driver]]
func (g *Game) do(f func()) error {
	ran := make(chan struct{})
	select {
	case g.reqs <- func() { f(); close(ran) }:
	case <-g.done:
		return g.gone
	}
	select {
	case <-ran:
		return nil
	case <-g.done:
		return g.gone
	}
}

// Closer is an Observer the driver closes when the game goes away without
// an end (the server's shutdown, the game's deletion): the live stream,
// whose subscriber is then closed.
type Closer interface {
	Close()
}

// loop is the game's goroutine: a batch of the ticks owed, then the
// requests that arrived meanwhile, then a sleep to hold the speed, cut
// short by a request. Once it quits (a shutdown, a deletion) it serves no
// further request and closes its observers.
// @spec-link [[module_live_driver]]
func (g *Game) loop() {
	defer close(g.done)
	defer func() {
		// A panic on this goroutine holds the game as failed (ISS-009):
		// logged with its stack, its id and its tick, its observers closed
		// without an end, out of the driver's listing, and every request on
		// it, the one that was running included, refused with ErrFailed.
		// Nothing is written: its save, snapshot and live log stay as last
		// written.
		if p := recover(); p != nil {
			g.gone = fmt.Errorf("%w: game %s", ErrFailed, g.id)
			g.d.opt.Logf("live: game %s failed at tick %d: panic: %v\n%s", g.id, g.s.Tick(), p, debug.Stack())
			g.d.unlist(g)
			for _, o := range g.observers {
				if c, ok := o.(Closer); ok {
					c.Close()
				}
			}
			g.observers = nil
		}
	}()
	var woke func()
	for {
		g.batch()
		if woke != nil {
			woke()
			woke = nil
		}
	drain:
		for !g.quit {
			select {
			case f := <-g.reqs:
				f()
			default:
				break drain
			}
		}
		if g.quit {
			for _, o := range g.observers {
				if c, ok := o.(Closer); ok {
					c.Close()
				}
			}
			g.observers = nil
			return
		}
		g.expireLease()
		d, timed := g.sleep()
		if timed && d <= 0 {
			continue
		}
		var t Timer
		var tc <-chan time.Time
		if timed {
			t = g.clock.NewTimer(d)
			tc = t.C()
		}
		select {
		case woke = <-g.reqs:
		case <-tc:
		}
		if t != nil {
			t.Stop()
		}
	}
}

// sleep is how long the goroutine may sleep before the next batch, a
// wait's timeout or the lease's expiry, and false to sleep until a
// request.
func (g *Game) sleep() (time.Duration, bool) {
	due, leased := g.leaseDue()
	if g.status != Running {
		return due, leased
	}
	now := g.clock.Now()
	var d time.Duration
	if !g.pace.speed.Max {
		d = max(g.pace.untilNextTick(), minSleep)
	}
	for _, w := range g.waiters {
		d = min(d, w.deadline.Sub(now))
	}
	if leased {
		d = min(d, due)
	}
	return d, true
}

// batch runs the ticks owed since the last batch, at most BatchBudget of
// real time: those it could not run are dropped, never caught up. It stops
// early after the tick at which an alert fires (the speed drops to x1),
// the game ends, or a run-until bound is reached (back to x1). It stops at
// every daily checkpoint to write the save and its snapshot.
// @spec-link [[rule_run_until_bound]]
// @spec-link [[rule_slow_machine_never_catches_up]]
// @spec-link [[rule_firing_alert_drops_speed_to_x1]]
// @spec-link [[specification_offer_speed_wait_and_strides]]
// @spec-link [[rule_offer_drops_speed_to_x1]]
func (g *Game) batch() {
	if g.status != Running {
		return
	}
	start := g.clock.Now()
	var owed int64
	if g.pace.speed.Max {
		owed = g.pace.until - g.s.Tick()
		g.pace.last = start
	} else {
		owed = g.pace.owed(start)
	}
	var ran int64
	var stop session.StopReason
	cut := false
	for ran < owed && stop == 0 {
		left := min(owed-ran, g.nextCheckpoint-g.s.Tick())
		n := g.pace.chunk(g.clock.Now().Sub(start), ran, left, len(g.observers) > 0)
		if n == 0 {
			cut = true
			break
		}
		st, err := g.s.StepOn(n, session.StopOn{Alert: true, Offer: true, Arrival: true})
		ran += st.Ticks
		if len(g.observers) > 0 && st.Ticks > 0 {
			g.notify(func(o Observer) { o.Tick(g.s) })
		}
		if err != nil {
			g.d.opt.Logf("live: game %s: step at tick %d: %v", g.id, g.s.Tick(), err)
			cut = true
			break
		}
		if st.Reason != session.StopDone {
			stop = st.Reason
		}
		if g.s.Tick() == g.nextCheckpoint && !g.s.Ended() {
			g.persist(true)
			g.nextCheckpoint = calendar.NextMidnight(g.start, g.s.Tick())
		}
	}
	end := g.clock.Now()
	if cut {
		g.pace.drop()
	}
	g.pace.record(start, ran)
	switch {
	case g.s.Ended():
		g.status = Ended
		g.persist(false)
		g.changed(ReasonEnded, end)
	case stop == session.StopAlert:
		g.pace.drop()
		if g.pace.speed != (Speed{Ladder: 1}) {
			g.pace.reset(Speed{Ladder: 1}, end)
			g.changed(ReasonAlert, end)
		}
	case stop == session.StopOffer:
		// The offer's own drop (MS v0.3 §8.1): once, holding nothing.
		g.pace.drop()
		if g.pace.speed != (Speed{Ladder: 1}) {
			g.pace.reset(Speed{Ladder: 1}, end)
			g.changed(ReasonOffer, end)
		}
	case g.pace.speed.Max && g.s.Tick() >= g.pace.until:
		g.untilAt = g.s.Tick()
		g.pace.reset(Speed{Ladder: 1}, end)
		g.changed(ReasonUntil, end)
	}
	if len(g.observers) > 0 {
		b := Batch{Start: start, End: end, Ticks: ran, Target: g.target(), Achieved: g.achieved()}
		g.notify(func(o Observer) { o.Batch(g.s, b) })
	}
	g.answerWaiters(end)
}

// achieved is the achieved speed: 0 while the game is not running.
func (g *Game) achieved() float64 {
	if g.status != Running {
		return 0
	}
	return g.pace.achieved()
}

// target is the target speed's name: 1 while the game is not running.
func (g *Game) target() string {
	if g.status != Running {
		return "1"
	}
	return g.pace.speed.String()
}

// changed tells the observers, the live log and the waiters that the
// status or the speed changed, or the speed's hold was released, for
// reason.
func (g *Game) changed(reason Reason, now time.Time) {
	c := Change{Status: g.status, Target: g.target(), Until: g.until(), HeldBy: g.heldBy(), Reason: reason, Real: now}
	g.logChange(c)
	if len(g.observers) > 0 {
		g.notify(func(o Observer) { o.Change(g.s, c) })
	}
	g.answerWaiters(now)
}

// notify calls f on every observer, and removes those that are done.
func (g *Game) notify(f func(Observer)) {
	kept := g.observers[:0]
	for _, o := range g.observers {
		f(o)
		if !o.Done() {
			kept = append(kept, o)
		}
	}
	clear(g.observers[len(kept):])
	g.observers = kept
}

// until is the run-until bound in force, in RFC 3339 UTC: nil but while
// the game runs at max.
func (g *Game) until() *string {
	if g.status != Running || !g.pace.speed.Max {
		return nil
	}
	s := g.timeAt(g.pace.until).UTC().Format(time.RFC3339)
	return &s
}

// heldBy is holding's list, [] when no alert holds the speed.
func (g *Game) heldBy() []string {
	if held := g.holding(); held != nil {
		return held
	}
	return []string{}
}

// State is the state document in view v, with what the driver holds:
// the run-until bound in force and the rules holding the speed.
func (g *Game) State(v view.View) (view.Document, error) {
	var d view.Document
	err := g.do(func() {
		d = g.s.State(v)
		d.Until, d.HeldBy = g.until(), g.heldBy()
	})
	return d, err
}

// gameEnded is the game_ended error, with the result in the player view.
func (g *Game) gameEnded() error {
	r, _ := g.s.Result(view.Player)
	return &session.Error{Code: session.CodeGameEnded, Message: "the game has ended", Result: &r}
}

// notJoined is the not_joined error.
// @spec-link [[rule_unjoined_game_takes_no_action]]
func notJoined(what string) error {
	return &session.Error{Code: CodeNotJoined, Message: what + ": nobody has joined the game"}
}

// Info is where a game stands, for the games listing.
type Info struct {
	ID       string
	Scenario string // the scenario's id
	Title    string // the scenario's title
	Status   Status
	Tick     int64
	Time     time.Time // the tick's instant
	Target   string
	Achieved float64
	Leased   bool // the game has a current lease
	// Created is the real time the game was created, on the driver's
	// clock; a game reloaded from its save was created at the reload.
	Created time.Time
}

// Info is where the game stands.
func (g *Game) Info() (Info, error) {
	var in Info
	err := g.do(func() {
		in = Info{ID: g.id, Scenario: g.scenario, Title: g.title, Status: g.status, Tick: g.s.Tick(),
			Time: g.timeAt(g.s.Tick()), Target: g.target(), Achieved: g.achieved(), Leased: g.lease != nil,
			Created: g.created}
	})
	return in, err
}

// Read runs f on the game's goroutine between two batches, so it sees the
// state between two ticks: the reads (state, history, journals, the
// result, the save). f must only read the session, never act on it nor
// step it, and must not keep it.
func (g *Game) Read(f func(s *session.Session)) error {
	return g.do(func() { f(g.s) })
}

// Join takes the game as its one player and starts its clock: running at
// x1, whatever speed it had when it was left. It starts no lease.
func (g *Game) Join() error {
	var err error
	if e := g.do(func() { err = g.join() }); e != nil {
		return e
	}
	return err
}

// join is Join on the game's goroutine.
// @spec-link [[rule_one_player_per_game]]
func (g *Game) join() error {
	switch g.status {
	case Ended:
		return g.gameEnded()
	case Running:
		return &session.Error{Code: CodeAlreadyJoined, Message: "the game already has its player"}
	}
	now := g.clock.Now()
	g.status = Running
	g.pace.reset(Speed{Ladder: 1}, now)
	g.pace.runningSince, g.pace.samples = now, nil
	if !g.waited {
		g.since = g.s.Tick()
	}
	g.changed(ReasonJoin, now)
	return nil
}

// Leave stops the game's clock: stopped, the speed forgotten, the save
// written, the lease ended. The game resumes where it was left at the
// next join.
func (g *Game) Leave() error {
	var err error
	if e := g.do(func() {
		switch g.status {
		case Ended:
			err = g.gameEnded()
		case Stopped:
			err = notJoined("leave")
		default:
			g.leave(ReasonLeave)
		}
	}); e != nil {
		return e
	}
	return err
}

// leave stops a running game for reason, and ends its lease.
// @spec-link [[rule_leave_is_the_only_stop]]
func (g *Game) leave(reason Reason) {
	g.status = Stopped
	g.lease = nil
	g.pace.reset(Speed{Ladder: 1}, g.clock.Now())
	g.persist(false)
	g.changed(reason, g.clock.Now())
}

// shutdown leaves the game if it runs, for the reason shutdown, and ends
// its goroutine.
func (g *Game) shutdown() {
	_ = g.do(func() {
		if g.status == Running {
			g.leave(ReasonShutdown)
		}
		g.quit = true
	})
	<-g.done
}

// remove ends the game's goroutine for its deletion, writing nothing: a
// running game stops at the end of its batch; any later request is
// refused with ErrNoGame.
func (g *Game) remove() {
	_ = g.do(func() {
		g.quit, g.gone = true, ErrNoGame
	})
	<-g.done
}

// SetSpeed sets a running game's speed. While an alert is firing and
// unacknowledged, any speed but x1 is refused with speed_held, listing the
// alerts that hold it.
// @spec-link [[rule_speed_ladder]]
// @spec-link [[rule_run_until_bound]]
func (g *Game) SetSpeed(sp Speed) error {
	if !sp.valid() {
		return &session.Error{Code: CodeInvalidSpeed, Path: "speed",
			Message: "the speed is not one of 1, 10, 100, 1000, 10000 or max"}
	}
	var err error
	if e := g.do(func() {
		switch g.status {
		case Ended:
			err = g.gameEnded()
			return
		case Stopped:
			err = notJoined("speed")
			return
		}
		if held := g.holding(); len(held) > 0 && sp != (Speed{Ladder: 1}) {
			err = &session.Error{Code: CodeSpeedHeld, Path: "speed",
				Message: "the speed is held at x1 by the firing alerts " + strings.Join(held, ", ") + ": acknowledge them or delete their rules"}
			return
		}
		now := g.clock.Now()
		var until int64
		if sp.Max {
			bound := sp.Until
			if bound.IsZero() {
				bound = nextMonthStart(g.timeAt(g.s.Tick()))
			}
			until = g.tickAt(bound)
			if until <= g.s.Tick() {
				err = &session.Error{Code: session.CodeInvalidParams, Path: "until",
					Message: fmt.Sprintf("the bound %s is not after the game's time %s",
						bound.UTC().Format(time.RFC3339), g.timeAt(g.s.Tick()).UTC().Format(time.RFC3339))}
				return
			}
		}
		g.pace.reset(sp, now)
		g.pace.until = until
		g.changed(ReasonPlayer, now)
	}); e != nil {
		return e
	}
	return err
}

// holding lists the rules whose alert is firing and unacknowledged, but
// for those with an acknowledgement or a deletion accepted for the tick
// the game is at: those hold the speed.
// @spec-link [[rule_firing_alert_drops_speed_to_x1]]
func (g *Game) holding() []string {
	if g.releasedAt != g.s.Tick() {
		clear(g.released)
	}
	var out []string
	for _, a := range g.s.Alerts(view.Player) {
		if a.State == session.AlertFiring.String() && !g.released[a.Rule] {
			out = append(out, a.Rule)
		}
	}
	return out
}

// release records that rule no longer holds the speed.
func (g *Game) release(rule string) {
	if g.releasedAt != g.s.Tick() {
		clear(g.released)
		g.releasedAt = g.s.Tick()
	}
	g.released[rule] = true
}

// submit runs a player submission on a running game, and writes the save
// once it is accepted.
// @spec-link [[rule_unjoined_game_takes_no_action]]
func (g *Game) submit(what string, f func() (int64, error)) (int64, error) {
	var tick int64
	var err error
	if e := g.do(func() {
		if g.status == Stopped {
			err = notJoined(what)
			return
		}
		// An ended game: the session refuses it with game_ended.
		if tick, err = f(); err == nil {
			g.persist(false)
		}
	}); e != nil {
		return 0, e
	}
	return tick, err
}

// Act submits a box action, stamped with the tick the game is at and
// applied at the start of the next batch.
func (g *Game) Act(kind, target string, params map[string]json.RawMessage) (int64, error) {
	return g.submit("act", func() (int64, error) { return g.s.Act(kind, target, params) })
}

// AlertSet submits alert_set.
func (g *Game) AlertSet(rule, condition string) (int64, error) {
	return g.submit("alert_set", func() (int64, error) { return g.s.AlertSet(rule, condition) })
}

// AlertDelete submits alert_delete: once accepted, its alert no longer
// holds the speed.
func (g *Game) AlertDelete(rule string) (int64, error) {
	return g.submit("alert_delete", func() (int64, error) {
		return g.releasing(rule, func() (int64, error) { return g.s.AlertDelete(rule) })
	})
}

// AlertAck submits alert_ack: once accepted, its alert no longer holds
// the speed.
func (g *Game) AlertAck(rule string) (int64, error) {
	return g.submit("alert_ack", func() (int64, error) {
		return g.releasing(rule, func() (int64, error) { return g.s.AlertAck(rule) })
	})
}

// releasing runs submission f, which releases rule's alert once accepted:
// when that alert was the last one holding the speed, the change
// alert_released follows.
func (g *Game) releasing(rule string, f func() (int64, error)) (int64, error) {
	held := len(g.holding()) > 0
	t, err := f()
	if err != nil {
		return t, err
	}
	g.release(rule)
	if held && len(g.holding()) == 0 {
		g.changed(ReasonAlertReleased, g.clock.Now())
	}
	return t, err
}

// Observe adds an observer to the game: attached now, then called on the
// game's goroutine until it is done.
func (g *Game) Observe(o Observer) error {
	return g.do(func() {
		now := g.clock.Now()
		o.Attach(g.s, State{Status: g.status, Target: g.target(), Achieved: g.achieved(), Real: now})
		if !o.Done() {
			g.observers = append(g.observers, o)
		}
	})
}

// Unobserve removes an observer, if the game still has it.
func (g *Game) Unobserve(o Observer) error {
	return g.do(func() {
		for i, x := range g.observers {
			if x == o {
				g.observers = append(g.observers[:i], g.observers[i+1:]...)
				return
			}
		}
	})
}
