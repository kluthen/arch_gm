// Package money holds amounts as exact integers (MS §9.1): micro-units in an
// int64, parsed from decimal text without a float, displayed rounded half
// away from zero to two decimals, and pro-rated in integers.
package money

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strings"
)

// Amount is a sum of money in micro-units, one millionth of the currency
// unit.
// @spec-link [[module_money]]
type Amount int64

// MicrosPerUnit is the number of micro-units in one unit of the currency.
const MicrosPerUnit = 1_000_000

// The ranges of MS §9.1. Within them every product the engine forms fits in
// an int64: a size's price times the seconds of a 31-day month, for one.
// @spec-link [[rule_money_exact_micro_units]]
const (
	// A size's price_per_month is at most 1,000,000.00.
	MaxSizePricePerMonth Amount = 1_000_000 * MicrosPerUnit
	// A segment's price_per_month is at most 100,000.00.
	MaxSegmentPricePerMonth Amount = 100_000 * MicrosPerUnit
	// starting_cash, overdraft, an expense's amount and an objective's
	// amount are at most 1,000,000,000.00 in absolute value.
	MaxAbsAmount Amount = 1_000_000_000 * MicrosPerUnit
)

// maxDecimals is the most decimals an amount's text may carry.
const maxDecimals = 6

// The errors Parse wraps.
var (
	ErrSyntax    = errors.New("not a decimal amount")
	ErrPrecision = errors.New("more than six decimals")
	ErrRange     = errors.New("out of range")
)

// Parse reads text, a decimal amount such as "49.00", "-12.5" or
// "0.0125", exactly into micro-units, and refuses it unless lo <= amount <=
// hi. The text is an optional minus sign, digits, and optionally a point
// and at most six digits: no plus sign, exponent, spaces or separators.
// @spec-link [[module_money]]
// @spec-link [[rule_money_exact_micro_units]]
func Parse(text string, lo, hi Amount) (Amount, error) {
	digits, negative := strings.CutPrefix(text, "-")
	whole, frac, hasPoint := strings.Cut(digits, ".")
	switch {
	case strings.ContainsAny(text, "eE"):
		return 0, fmt.Errorf("%w: %q has an exponent", ErrSyntax, text)
	case !allDigits(whole) || hasPoint && !allDigits(frac):
		return 0, fmt.Errorf("%w: %q", ErrSyntax, text)
	case len(frac) > maxDecimals:
		return 0, fmt.Errorf("%w: %q", ErrPrecision, text)
	}

	var micros uint64
	for _, c := range whole {
		micros = micros*10 + uint64(c-'0')
		if micros > math.MaxInt64/MicrosPerUnit {
			return 0, fmt.Errorf("%w: %q", ErrRange, text)
		}
	}
	micros *= MicrosPerUnit
	scale := uint64(MicrosPerUnit)
	for _, c := range frac {
		scale /= 10
		micros += uint64(c-'0') * scale
	}
	// micros <= (MaxInt64/10^6)*10^6 + 999999 <= MaxInt64.
	a := Amount(micros)
	if negative {
		a = -a
	}
	if a < lo || a > hi {
		return 0, fmt.Errorf("%w: %q is outside [%s, %s]", ErrRange, text, lo.exact(), hi.exact())
	}
	return a, nil
}

// allDigits reports whether s is one or more ASCII digits.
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

// magnitude returns |a| without overflow.
func (a Amount) magnitude() uint64 {
	if a < 0 {
		return -uint64(a)
	}
	return uint64(a)
}

// Display returns a rounded half away from zero to the currency's two
// decimals: "49.00", "-0.13". A sum that rounds to zero shows no sign.
func (a Amount) Display() string {
	const microsPerCent = MicrosPerUnit / 100
	cents := (a.magnitude() + microsPerCent/2) / microsPerCent
	sign := ""
	if a < 0 && cents != 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// RoundsToZero reports whether a shows as 0.00 (Display): under half a
// cent either way.
func (a Amount) RoundsToZero() bool {
	return a.magnitude() < MicrosPerUnit/200
}

// exact returns a with all six decimals, for messages.
func (a Amount) exact() string {
	m := a.magnitude()
	sign := ""
	if a < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%06d", sign, m/MicrosPerUnit, m%MicrosPerUnit)
}

// Prorate returns the share of pricePerMonth for secondsUsed of a calendar
// month of secondsInMonth seconds: price × seconds used / seconds in the
// month, in integers, divided once and rounded down to the micro-unit. A
// whole month costs exactly the price, whatever its length. It panics on a
// negative price, on seconds outside [0, secondsInMonth], or on a month
// without seconds.
// @spec-link [[module_money]]
// @spec-link [[rule_hosting_prorated_to_the_second]]
func Prorate(pricePerMonth Amount, secondsUsed, secondsInMonth int64) Amount {
	if pricePerMonth < 0 || secondsInMonth <= 0 || secondsUsed < 0 || secondsUsed > secondsInMonth {
		panic(fmt.Sprintf("money: Prorate(%d, %d, %d)", pricePerMonth, secondsUsed, secondsInMonth))
	}
	// The product in 128 bits: it fits in an int64 within the ranges, and
	// the quotient, at most the price, always does.
	hi, lo := bits.Mul64(uint64(pricePerMonth), uint64(secondsUsed))
	q, _ := bits.Div64(hi, lo, uint64(secondsInMonth))
	return Amount(q)
}
