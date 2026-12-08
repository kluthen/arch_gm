package live

// @spec-link [[module_live_driver]]
// @spec-link [[rule_speed_ladder]]
// @spec-link [[rule_run_until_bound]]
// @spec-link [[rule_slow_machine_never_catches_up]]
// @spec-link [[rule_firing_alert_drops_speed_to_x1]]

import (
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/session"
)

// Clock is the driver's only access to real time: the real clock in the
// server, a fake one in tests. Nothing else in the engine reads it.
type Clock interface {
	Now() time.Time
	// NewTimer is a timer that sends on its channel once d has passed.
	NewTimer(d time.Duration) Timer
}

// Timer is a Clock's timer.
type Timer interface {
	C() <-chan time.Time
	// Stop stops the timer; it reports false when it had already fired.
	Stop() bool
}

// RealClock is the wall clock.
func RealClock() Clock { return realClock{} }

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

func (realClock) NewTimer(d time.Duration) Timer { return realTimer{time.NewTimer(d)} }

type realTimer struct{ t *time.Timer }

func (t realTimer) C() <-chan time.Time { return t.t.C }
func (t realTimer) Stop() bool          { return t.t.Stop() }

// BatchBudget is the real time a batch of ticks may take, at any speed.
const BatchBudget = 10 * time.Millisecond

// minSleep is the shortest sleep between two batches at a ladder speed:
// at x10,000 a batch then runs about ten ticks.
const minSleep = time.Millisecond

// achievedWindow is the real time the achieved speed is measured over.
const achievedWindow = time.Second

// The ladder (MS §6.7): game seconds per real second.
var ladder = []int64{1, 10, 100, 1000, 10000}

// Max is the run-until speed's name.
const Max = "max"

// MonthEnd is the run-until bound by default: 00:00 UTC on the next 1st.
const MonthEnd = "month-end"

// Speed is a speed a player asks for: a rung of the ladder, or run until
// (Max) with its bound, an instant or, when Until is zero, the month's
// end.
type Speed struct {
	Ladder int64 // 1, 10, 100, 1000 or 10000; 0 for Max
	Max    bool
	Until  time.Time // Max only; zero for the month's end
}

// String is the speed's name: its rung, or max.
func (sp Speed) String() string {
	if sp.Max {
		return Max
	}
	return strconv.FormatInt(sp.Ladder, 10)
}

// The error codes this package raises, with the names of
// rule_api_errors_have_stable_codes; the session's game_ended is raised too.
const (
	CodeNotJoined     = "not_joined"
	CodeAlreadyJoined = "already_joined"
	CodeInvalidSpeed  = "invalid_speed"
	CodeSpeedHeld     = "speed_held"
)

// ParseSpeed reads a speed as a request gives it: speed one of 1, 10,
// 100, 1000, 10000 or max, and until, for max only, an RFC 3339 instant
// or month-end, the default. Anything off the ladder, 0 included, is
// refused with invalid_speed; a bad until with invalid_params.
func ParseSpeed(speed, until string) (Speed, error) {
	if speed == Max {
		sp := Speed{Max: true}
		if until == "" || until == MonthEnd {
			return sp, nil
		}
		t, err := time.Parse(time.RFC3339, until)
		if err != nil {
			return Speed{}, &session.Error{Code: session.CodeInvalidParams, Path: "until",
				Message: fmt.Sprintf("until %q is neither an RFC 3339 instant nor %s", until, MonthEnd)}
		}
		sp.Until = t.UTC()
		return sp, nil
	}
	for _, r := range ladder {
		if speed == strconv.FormatInt(r, 10) {
			if until != "" {
				return Speed{}, &session.Error{Code: session.CodeInvalidParams, Path: "until",
					Message: "until goes with the speed max only"}
			}
			return Speed{Ladder: r}, nil
		}
	}
	return Speed{}, &session.Error{Code: CodeInvalidSpeed, Path: "speed",
		Message: fmt.Sprintf("speed %q is not one of 1, 10, 100, 1000, 10000 or max: there is no pause and no speed 0", speed)}
}

// valid reports whether sp is on the ladder.
func (sp Speed) valid() bool {
	if sp.Max {
		return sp.Ladder == 0
	}
	for _, r := range ladder {
		if sp.Ladder == r {
			return true
		}
	}
	return false
}

// nextMonthStart is 00:00 UTC on the 1st after t.
func nextMonthStart(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, time.UTC)
}

// nextMidnight is 00:00 UTC on the day after t.
func nextMidnight(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, time.UTC)
}

// pacer holds a running game's speed and what it owes.
type pacer struct {
	speed Speed
	until int64 // run until: the bound's tick

	last  time.Time // when the last batch started
	carry int64     // game nanoseconds owed and not yet a whole tick

	perTick time.Duration // the real time a tick took, as last measured

	runningSince time.Time
	samples      []sample // the batches of the last achievedWindow
}

// sample is a batch, for the achieved speed.
type sample struct {
	end   time.Time
	ticks int64
}

// reset starts pacing at speed sp now: nothing owed.
func (p *pacer) reset(sp Speed, now time.Time) {
	p.speed, p.last, p.carry = sp, now, 0
}

// owed is the ticks a ladder speed owes at now since the last batch, the
// fraction of a tick carried to the next. A pause longer than an hour
// owes an hour: what is owed and not run is dropped anyway.
func (p *pacer) owed(now time.Time) int64 {
	elapsed := min(max(now.Sub(p.last), 0), time.Hour)
	p.last = now
	acc := p.carry + int64(elapsed)*p.speed.Ladder
	p.carry = acc % int64(time.Second)
	return acc / int64(time.Second)
}

// untilNextTick is the real time until a ladder speed owes its next tick.
func (p *pacer) untilNextTick() time.Duration {
	need := int64(time.Second) - p.carry
	return time.Duration((need + p.speed.Ladder - 1) / p.speed.Ladder)
}

// drop forgets what is owed and not run: a slow machine never catches up.
func (p *pacer) drop() { p.carry = 0 }

// record adds a batch to the achieved speed's window.
func (p *pacer) record(end time.Time, ticks int64) {
	p.samples = append(p.samples, sample{end, ticks})
	cut := 0
	for cut < len(p.samples) && end.Sub(p.samples[cut].end) >= achievedWindow {
		cut++
	}
	p.samples = p.samples[cut:]
}

// achieved is the ticks run per real second over the last second, or
// since the game started running when that is shorter.
func (p *pacer) achieved(now time.Time) float64 {
	window := min(now.Sub(p.runningSince), achievedWindow)
	if window <= 0 {
		return 0
	}
	var ticks int64
	for _, s := range p.samples {
		if now.Sub(s.end) < achievedWindow {
			ticks += s.ticks
		}
	}
	return float64(ticks) / window.Seconds()
}

// chunk is the ticks to run next in a batch that has run ran ticks in
// elapsed, with left owed: as many as the measured cost per tick fits in
// what is left of the budget, at least one tick for the first, none when
// the next would pass the budget.
func (p *pacer) chunk(elapsed time.Duration, ran, left int64, oneByOne bool) int64 {
	if ran > 0 {
		p.perTick = elapsed / time.Duration(ran)
	}
	room := BatchBudget - elapsed
	if room <= 0 {
		return 0
	}
	n := left
	if p.perTick > 0 {
		n = min(n, int64(room/p.perTick))
	} else if ran > 0 {
		n = min(n, maxChunk)
	} else {
		n = min(n, 1)
	}
	if ran == 0 {
		n = max(n, 1)
	}
	if oneByOne {
		n = min(n, 1)
	}
	return min(n, maxChunk)
}

// maxChunk bounds a Step call, so the budget is checked at least that
// often whatever the measured cost.
const maxChunk = 600
