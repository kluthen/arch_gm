package sim

// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
// @spec-link [[rule_conditional_timing]]
// @spec-link [[specification_conditional_event_state]]

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The codes a refused condition carries (MS §14.3).
const (
	CodeInvalidCondition  = "invalid_condition"
	CodeUnknownObservable = "unknown_observable"
)

// ConditionError is a refused alert condition: its code, the condition's
// text and why.
type ConditionError struct {
	Code      string // CodeInvalidCondition or CodeUnknownObservable
	Condition string
	Reason    string
}

func (e *ConditionError) Error() string {
	return fmt.Sprintf("%s: %q: %s", e.Code, e.Condition, e.Reason)
}

// Op is a condition's comparison.
type Op uint8

// The comparisons, and no data.
const (
	OpLess Op = iota + 1
	OpLessEqual
	OpGreater
	OpGreaterEqual
	OpNoData
)

var opTexts = map[Op]string{OpLess: "<", OpLessEqual: "<=", OpGreater: ">", OpGreaterEqual: ">=", OpNoData: "=nodata"}

func (o Op) String() string {
	if n, ok := opTexts[o]; ok {
		return n
	}
	return fmt.Sprintf("Op(%d)", int(o))
}

// noDataSuffix is the no data form's ending.
const noDataSuffix = "=nodata"

// Condition is an alert condition: the text the player set, the
// observable it names, its comparison and its limit as written.
// ParseCondition fills those; Game.CheckCondition also resolves the
// observable and reads the limit in its unit.
type Condition struct {
	Text  string
	Name  string
	Op    Op
	Limit string // as written; empty for no data

	Observable int  // its index in the game's Observables, −1 until checked
	Unit       Unit // its unit, once checked
	limit      int64
	limitFloat float64 // the limit of an observable in the number unit
}

func invalid(text, reason string) *ConditionError {
	return &ConditionError{Code: CodeInvalidCondition, Condition: text, Reason: reason}
}

// ParseCondition checks a condition's syntax alone: an observable's name,
// then an operator (<, <=, > or >=) and a limit, or =nodata; no spaces. A
// name is [a-z][a-z0-9-]*, then optionally a dot and [a-z][a-z0-9_]*; a
// limit is an optional minus sign, digits, and optionally a point and
// digits. Text outside this syntax is refused with invalid_condition.
func ParseCondition(text string) (Condition, error) {
	c := Condition{Text: text, Observable: -1}
	n := nameLength(text)
	if n == 0 {
		return c, invalid(text, "it does not start with an observable's name")
	}
	c.Name, text = text[:n], text[n:]
	if text == noDataSuffix {
		c.Op = OpNoData
		return c, nil
	}
	switch {
	case strings.HasPrefix(text, "<="):
		c.Op, text = OpLessEqual, text[2:]
	case strings.HasPrefix(text, ">="):
		c.Op, text = OpGreaterEqual, text[2:]
	case strings.HasPrefix(text, "<"):
		c.Op, text = OpLess, text[1:]
	case strings.HasPrefix(text, ">"):
		c.Op, text = OpGreater, text[1:]
	default:
		return c, invalid(c.Text, "the name is not followed by <, <=, >, >= or =nodata")
	}
	if !limitSyntax(text) {
		return c, invalid(c.Text, "the limit is not a number")
	}
	c.Limit = text
	return c, nil
}

// nameLength is the length of the observable's name text opens with, 0
// when it opens with none.
func nameLength(text string) int {
	lower := func(b byte) bool { return b >= 'a' && b <= 'z' }
	digit := func(b byte) bool { return b >= '0' && b <= '9' }
	if text == "" || !lower(text[0]) {
		return 0
	}
	i := 1
	for i < len(text) && (lower(text[i]) || digit(text[i]) || text[i] == '-') {
		i++
	}
	if i+1 < len(text) && text[i] == '.' && lower(text[i+1]) {
		i += 2
		for i < len(text) && (lower(text[i]) || digit(text[i]) || text[i] == '_') {
			i++
		}
	}
	return i
}

// limitSyntax reports whether s is an optional minus sign, digits, and
// optionally a point and digits.
func limitSyntax(s string) bool {
	s = strings.TrimPrefix(s, "-")
	whole, frac, point := strings.Cut(s, ".")
	return allDigits(whole) && (!point || allDigits(frac))
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// CheckCondition checks a condition in the player scope,
// CheckConditionIn(text, false). The session's check of alert_set and the
// alert engine both call it, so a condition accepted at submission always
// applies and an alert rule never watches an omniscient-only observable.
func (g *Game) CheckCondition(text string) (Condition, error) {
	return g.monitoring.checkCondition(text, false)
}

// CheckConditionIn checks a condition in a scope, in this order: its
// syntax (invalid_condition); its name, an observable of the scope
// (unknown_observable); its limit, which fits the observable's unit, or
// =nodata, on an observable that can lack data (invalid_condition). The
// player scope (omniscient false) holds the game's player observables,
// the player view's; the omniscient scope holds every observable.
func (g *Game) CheckConditionIn(text string, omniscient bool) (Condition, error) {
	return g.monitoring.checkCondition(text, omniscient)
}

func (m *monitoring) checkCondition(text string, omniscient bool) (Condition, error) {
	c, err := ParseCondition(text)
	if err != nil {
		return c, err
	}
	i, ok := m.obsByName[c.Name]
	if !ok || (!omniscient && !m.inPlayerView(i)) {
		scope := "the player's view"
		if omniscient {
			scope = "this game"
		}
		return c, &ConditionError{Code: CodeUnknownObservable, Condition: text, Reason: c.Name + " is not an observable of " + scope}
	}
	info := m.observables[i].info
	switch {
	case c.Op == OpNoData:
		if info.Grant == GrantGame {
			return c, invalid(text, c.Name+" always has data: =nodata applies only to an observable that can lack data")
		}
	case info.Unit == UnitNumber:
		limit, err := readNumberLimit(c.Limit)
		if err != nil {
			return c, invalid(text, err.Error())
		}
		c.limitFloat = limit
	default:
		limit, err := readLimit(c.Limit, info.Unit)
		if err != nil {
			return c, invalid(text, err.Error())
		}
		c.limit = limit
	}
	c.Observable, c.Unit = i, info.Unit
	return c, nil
}

// readNumberLimit reads the limit of an observable in the number unit: a
// decimal, an optional minus sign, digits and optionally a point and
// digits, its integer part without leading zeros, as the binary64 nearest
// it.
func readNumberLimit(s string) (float64, error) {
	whole, _, _ := strings.Cut(strings.TrimPrefix(s, "-"), ".")
	if len(whole) > 1 && whole[0] == '0' {
		return 0, fmt.Errorf("the limit %s has a leading zero", s)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(v, 0) {
		return 0, fmt.Errorf("the limit %s is out of range", s)
	}
	return v, nil
}

// readLimit reads a limit in an integer unit: for a percent, an integer
// from 0 to 100; for a count, an integer of at least 0; for money, an
// optional minus sign, an integer and at most two decimals, in micro-units.
// Integers carry no sign of their own (money aside) and no leading zeros.
func readLimit(s string, u Unit) (int64, error) {
	digits, negative := strings.CutPrefix(s, "-")
	whole, frac, point := strings.Cut(digits, ".")
	if len(whole) > 1 && whole[0] == '0' {
		return 0, fmt.Errorf("the limit %s has a leading zero", s)
	}
	switch u {
	case UnitPercent, UnitCount:
		if negative || point {
			return 0, fmt.Errorf("the limit %s is not an integer of at least 0", s)
		}
		v, err := strconv.ParseInt(whole, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("the limit %s is out of range", s)
		}
		if u == UnitPercent && v > 100 {
			return 0, fmt.Errorf("the limit %s is above 100 percent", s)
		}
		return v, nil
	case UnitMoney:
		if point && len(frac) > 2 {
			return 0, fmt.Errorf("the limit %s has more than two decimals", s)
		}
		a, err := money.Parse(s, -math.MaxInt64, math.MaxInt64)
		if err != nil {
			return 0, fmt.Errorf("the limit %s: %v", s, err)
		}
		return int64(a), nil
	}
	return 0, fmt.Errorf("no condition watches an observable in %v", u)
}

// Holds judges the checked condition on its observable's value: on a value
// with data, the comparison of the value with the limit in the unit,
// exactly (a number as its binary64 against the limit's); a threshold
// against no data is false; =nodata is true exactly when the value is no
// data.
func (c Condition) Holds(v Value) bool {
	if c.Observable < 0 {
		panic(fmt.Sprintf("sim: condition %q judged unchecked", c.Text))
	}
	if c.Op == OpNoData {
		return !v.Data
	}
	if !v.Data {
		return false
	}
	if c.Unit == UnitNumber {
		switch c.Op {
		case OpLess:
			return v.Float < c.limitFloat
		case OpLessEqual:
			return v.Float <= c.limitFloat
		case OpGreater:
			return v.Float > c.limitFloat
		case OpGreaterEqual:
			return v.Float >= c.limitFloat
		}
	}
	switch c.Op {
	case OpLess:
		return v.Int < c.limit
	case OpLessEqual:
		return v.Int <= c.limit
	case OpGreater:
		return v.Int > c.limit
	case OpGreaterEqual:
		return v.Int >= c.limit
	}
	panic(fmt.Sprintf("sim: condition %q has no comparison", c.Text))
}

// conditional is a conditional event's condition, on an omniscient
// observable, and its progress (specification_conditional_event_state).
type conditional struct {
	cond    Condition
	minutes int64 // for, in whole minutes
	delay   int64 // delay, in seconds
	count   int64 // the consecutive minute ends at which the condition held
}

// ConditionalError is a conditional event whose condition the game cannot
// judge: an observable it does not have, or a value that does not fit the
// observable's unit. Event is the event's index in the scenario.
type ConditionalError struct {
	Event int
	Err   *ConditionError
}

func (e *ConditionalError) Error() string {
	return fmt.Sprintf("sim: event %d: %v", e.Event, e.Err)
}

func newConditional(ev scenario.Event) *conditional {
	return &conditional{
		minutes: int64(ev.Timing.Params[timingFor].Duration / time.Minute),
		delay:   int64(ev.Timing.Delay / time.Second),
	}
}

// The when timing's parameters the simulation reads.
const (
	timingObservable = "observable"
	timingOp         = "op"
	timingValue      = "value"
	timingFor        = "for"
)

// buildConditionals checks each conditional event's condition in the
// omniscient scope, as an alert condition is: the observable's name, and
// the value in its unit (money exactly, a count or a percent a whole
// number, a number as its float64).
func (g *Game) buildConditionals() error {
	for i := range g.events {
		w := g.events[i].when
		if w == nil {
			continue
		}
		p := g.sc.Events[i].Timing.Params
		text := p[timingObservable].Text + p[timingOp].Text + strconv.FormatFloat(p[timingValue].Decimal, 'f', -1, 64)
		c, err := g.CheckConditionIn(text, true)
		if err != nil {
			var ce *ConditionError
			if errors.As(err, &ce) {
				return &ConditionalError{Event: i, Err: ce}
			}
			return err
		}
		w.cond = c
	}
	return nil
}

// evaluateConditionals judges, at the minute's end t, each conditional
// event neither triggered nor left out, in file order, on its observable as
// the minute leaves it: held, its count grows, else restarts from 0; once
// the count reaches for, the event is due at t + 1 + delay and never judged
// again. It draws nothing and announces nothing.
func (g *Game) evaluateConditionals(t int64) {
	for i := range g.events {
		e := &g.events[i]
		w := e.when
		if w == nil || e.tick >= 0 || e.outcome == EventLeftOut {
			continue
		}
		if !w.cond.Holds(g.monitoring.value(w.cond.Observable, t+1, g)) {
			w.count = 0
			continue
		}
		w.count++
		if w.count >= w.minutes {
			e.tick, w.count = t+1+w.delay, 0
		}
	}
}

// conditionalSection is the conditional events' optional state section:
// for each event with a when timing, in file order, without a length, its
// count of consecutive minute ends held and its due tick, -1 until
// triggered.
var conditionalSection = &optionalSection{
	name: "conditional_events",
	present: func(s *scenario.Scenario) bool {
		return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Timing.Kind == scenario.TimingWhen })
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.events {
			if w := g.events[i].when; w != nil {
				e.Int(w.count)
				e.Int(g.events[i].tick)
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.events {
			ev := &g.events[i]
			w := ev.when
			if w == nil {
				continue
			}
			w.count, ev.tick = d.Int(), d.Int()
			if d.Err() == nil && (w.count < 0 || ev.tick < -1 || (w.count != 0 && ev.tick != -1)) {
				d.Fail("conditional event %s: count %d and due tick %d", ev.id, w.count, ev.tick)
			}
		}
	},
}
