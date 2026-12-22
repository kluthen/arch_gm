package cli

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

var authorRunCommand = command{
	group:   "author",
	name:    "run",
	usage:   "<game.json> --until <condition> [--until ...] [--view player|omniscient] [--json]",
	summary: "run the game at full speed until a stop condition holds",
	run:     runAuthorRun,
}

// untils is the repeated --until flag.
type untils []string

func (u *untils) String() string { return strings.Join(*u, ", ") }

func (u *untils) Set(text string) error {
	*u = append(*u, text)
	return nil
}

// stopKind is a stop condition's form.
type stopKind uint8

const (
	stopAt         stopKind = iota + 1 // time=, for=, day-end, month-end: a tick fixed when the run starts
	stopNotice                         // notice>=<severity>
	stopAlert                          // alert
	stopObservable                     // a threshold or a gap on an observable of the run's view
)

// stopCondition is one checked --until condition.
type stopCondition struct {
	text     string
	kind     stopKind
	at       int64             // stopAt: the tick it holds at
	severity session.Severity  // stopNotice: the least severity
	cond     session.Condition // stopObservable: the condition the session checked
}

// ticksPerMinute is a minute's ticks: a condition on an observable is
// judged at each minute's end, a tick that is a multiple of it (a game
// starts on a whole minute).
const ticksPerMinute = calendar.SecondsPerMinute

// judgesMoney reports whether the condition watches money (cash, mrr,
// unbilled), which is also judged after every tick that ran the cash
// checks, as the objectives are (MS v0.3 §9.1, spec D243, D245): a cash
// batch, in the tick that starts at 00:00 UTC, after the minute's end
// before it, and each entry booked outside a batch.
func (sc stopCondition) judgesMoney() bool {
	return sc.kind == stopObservable && sc.cond.Unit == session.UnitMoney
}

// The instant form's layout: RFC 3339, UTC, whole seconds.

var severities = map[string]session.Severity{"info": session.SeverityInfo, "warning": session.SeverityWarning, "critical": session.SeverityCritical}

// conditionError is a refused condition, as an alert condition is refused.
func conditionError(code, text, reason string) *session.Error {
	return &session.Error{Code: code, Path: "until", Message: fmt.Sprintf("%q: %s", text, reason)}
}

// parseStop checks one condition against the game as it stands when the
// run starts, in view v. A condition outside the forms of MS §14.8 is
// refused with invalid_condition, one naming an observable outside the
// view with unknown_observable.
// @spec-link [[specification_author_stop_conditions]]
func (a *authorGame) parseStop(text string, v view.View) (stopCondition, error) {
	c := stopCondition{text: text, kind: stopAt}
	now := a.s.Tick()
	switch {
	case text == "alert":
		c.kind = stopAlert
	case text == "day-end":
		c.at = a.nextMidnight()
	case text == "month-end":
		t := a.instant(now)
		next := time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		c.at = a.tickOf(next)
	case strings.HasPrefix(text, "time="):
		at, err := registry.ParseInstant(strings.TrimPrefix(text, "time="))
		if err != nil {
			return c, conditionError(session.CodeInvalidCondition, text, "not an RFC 3339 UTC instant in whole seconds, such as 2027-01-20T12:00:00Z")
		}
		c.at = a.tickOf(at)
		if c.at <= now {
			return c, conditionError(session.CodeInvalidCondition, text, "the instant is not after the game's time, "+registry.InstantText(a.instant(now)))
		}
	case strings.HasPrefix(text, "for="):
		d, err := registry.ParseDuration(strings.TrimPrefix(text, "for="))
		if err != nil {
			return c, conditionError(session.CodeInvalidCondition, text, err.Error())
		}
		if d < time.Second {
			return c, conditionError(session.CodeInvalidCondition, text, "the duration must be at least 1s")
		}
		c.at = now + int64(d/time.Second)
	case strings.HasPrefix(text, "notice>="):
		sev, ok := severities[strings.TrimPrefix(text, "notice>=")]
		if !ok {
			return c, conditionError(session.CodeInvalidCondition, text, "the severity is not info, warning or critical")
		}
		c.kind, c.severity = stopNotice, sev
	default:
		if _, err := session.ParseCondition(text); err != nil {
			return c, conditionError(session.CodeInvalidCondition, text, "not a stop condition: time=, for=, day-end, month-end, notice>=, alert, or an observable's threshold or gap")
		}
		// The threshold, gap, customers and cash forms, and any observable
		// of the omniscient view: checked and judged as alert conditions
		// are, in the run's view.
		cond, err := a.s.CheckCondition(v, text)
		if err != nil {
			var se *session.Error
			if errors.As(err, &se) {
				return c, &session.Error{Code: se.Code, Path: "until", Message: se.Message}
			}
			return c, err
		}
		c.kind, c.cond = stopObservable, cond
	}
	return c, nil
}

// runAuthorRun runs the game until the first tick after which a condition
// holds, or the game ends. Every condition is checked before any tick is
// stepped: a refused one leaves the save as it was.
// @spec-link [[api_author_commands]]
func runAuthorRun(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	var conds untils
	fs.Var(&conds, "until", "a stop condition; repeat for each")
	viewName := fs.String("view", "player", "the view the conditions are judged in: player or omniscient")
	asJSON := fs.Bool("json", false, "print the documents instead of short text")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	if len(conds) == 0 {
		fmt.Fprintf(e.stderr, "archgm %s: give at least one --until\n", c.fullName())
		fs.Usage()
		return exitUsage
	}
	v, err := view.Parse(*viewName)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: --view: %v\n", c.fullName(), err)
		return exitUsage
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		stops := make([]stopCondition, 0, len(conds))
		for _, text := range conds {
			sc, err := a.parseStop(text, v)
			if err != nil {
				return a.refusal(c, e, *asJSON, err)
			}
			stops = append(stops, sc)
		}
		r, err := a.run(stops)
		if err != nil {
			return a.refusal(c, e, *asJSON, err)
		}
		if *asJSON {
			return printJSON(c, e, r)
		}
		a.writeReport(e.stdout, r)
		return exitOK
	})
}

// run steps the game until a condition holds after a tick, or the game
// ends. It steps to the nearest point a condition is judged at: one tick
// at a time with a notice condition, else to the earliest fixed tick, the
// next minute's end with a condition on an observable, or the next daily
// checkpoint, stopping on an alert only with alert; with a money condition,
// also right after the tick the game's cash checks next run at: its next
// cash batch, or an accepted offer's payment (spec D245).
// @spec-link [[rule_run_stop_conditions]]
// @spec-link [[rule_stepping_runs_past_alerts]]
// @spec-link [[specification_offer_speed_wait_and_strides]]
func (a *authorGame) run(stops []stopCondition) (stepReport, error) {
	from := a.s.Tick()
	before := len(a.s.Notices(from))
	onAlert, perTick, perMinute, onMoney := false, false, false, false
	for _, sc := range stops {
		onAlert = onAlert || sc.kind == stopAlert
		perTick = perTick || sc.kind == stopNotice
		perMinute = perMinute || sc.kind == stopObservable
		onMoney = onMoney || sc.judgesMoney()
	}
	reason := ""
	for reason == "" {
		if a.s.Ended() {
			reason = session.StopEnded.String()
			break
		}
		now := a.s.Tick()
		target := int64(math.MaxInt64)
		if perTick {
			target = now + 1
		} else if perMinute {
			target = now - now%ticksPerMinute + ticksPerMinute
		}
		if next := a.s.NextCashCheck(); onMoney && next >= now {
			target = min(target, next+1)
		}
		for _, sc := range stops {
			if sc.kind == stopAt && sc.at > now {
				target = min(target, sc.at)
			}
		}
		emitted := len(a.s.Notices(now))
		stop, err := a.step(min(target, a.nextMidnight())-now, onAlert)
		if err != nil {
			return stepReport{}, err
		}
		for _, sc := range stops {
			if sc.holds(a, stop, now, emitted) {
				reason = sc.text
				break
			}
		}
		if reason == "" && stop.Reason == session.StopEnded {
			reason = stop.Reason.String()
		}
	}
	return a.report(reason, a.s.Tick()-from, a.noticesSince(from, before)), nil
}

// holds judges the condition after a stride that started at tick from,
// when the notices at or after from numbered emitted.
// @spec-link [[specification_author_stop_conditions]]
// @spec-link [[rule_run_stop_conditions]]
func (sc stopCondition) holds(a *authorGame, stop session.Stop, from int64, emitted int) bool {
	switch sc.kind {
	case stopAt:
		return a.s.Tick() == sc.at
	case stopAlert:
		return stop.Reason == session.StopAlert
	case stopObservable:
		// Level-triggered: on the values at this minute's end, or for
		// money after a tick that ran the cash checks, whatever they were
		// before.
		now := a.s.Tick()
		judged := now%ticksPerMinute == 0 || (sc.judgesMoney() && a.s.CashChecked())
		return judged && a.s.Holds(sc.cond)
	case stopNotice:
		for _, n := range a.s.Notices(from)[emitted:] {
			if n.Severity >= sc.severity {
				return true
			}
		}
	}
	return false
}
