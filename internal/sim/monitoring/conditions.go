package monitoring

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/kluthen/arch_gm/internal/money"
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
// ParseCondition fills those; CheckPlayer and CheckOmniscient also resolve
// the observable and read the limit in its unit.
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
// @spec-link [[specification_alert_conditions]]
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
	if text == "" || !isLower(text[0]) {
		return 0
	}
	i := 1 + run(text[1:], func(b byte) bool { return isLower(b) || isDigit(b) || b == '-' })
	if i+1 < len(text) && text[i] == '.' && isLower(text[i+1]) {
		i += 2 + run(text[i+2:], func(b byte) bool { return isLower(b) || isDigit(b) || b == '_' })
	}
	return i
}

func isLower(b byte) bool { return b >= 'a' && b <= 'z' }
func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// run is the length of the prefix of s whose bytes all satisfy ok.
func run(s string, ok func(byte) bool) int {
	n := 0
	for n < len(s) && ok(s[n]) {
		n++
	}
	return n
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

// playerScope is where a refused condition's figure was looked for, in the
// player's view.
const playerScope = "the player's view"

// CheckPlayer checks a condition the player sets once ticks 0 … at−1 have
// run: on a figure in the player view then.
// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
func (m *Monitoring) CheckPlayer(text string, at int64) (Condition, error) {
	return m.check(text, playerScope, func(i int) bool { return m.InPlayerView(i, at) })
}

// CheckOmniscient checks a condition on any figure of the game.
// @spec-link [[specification_alert_conditions]]
func (m *Monitoring) CheckOmniscient(text string) (Condition, error) {
	return m.check(text, "this game", func(int) bool { return true })
}

// check checks a condition on the observables holds accepts, scope naming
// them in the refusal of any other.
// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
func (m *Monitoring) check(text, scope string, holds func(i int) bool) (Condition, error) {
	c, err := ParseCondition(text)
	if err != nil {
		return c, err
	}
	i, ok := m.byName[c.Name]
	if !ok || !holds(i) {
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
// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_alert_condition_forms]]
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
