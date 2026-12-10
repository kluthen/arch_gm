package money

import (
	"errors"
	"math"
	"math/big"
	"slices"
	"testing"
)

// @test-link [[module_money]]
// @test-link [[rule_money_exact_micro_units]]
func TestParse(t *testing.T) {
	cases := []struct {
		text string
		want Amount
	}{
		{"49.00", 49_000_000},
		{"0.0125", 12_500},
		{"0.000001", 1},
		{"-0.000001", -1},
		{"12", 12_000_000},
		{"-12.5", -12_500_000},
		{"0", 0},
		{"-0", 0},
		{"007.10", 7_100_000},
		{"0.1", 100_000},
		// The range limits, exactly.
		{"1000000000.00", MaxAbsAmount},
		{"-1000000000", -MaxAbsAmount},
		{"999999999.999999", MaxAbsAmount - 1},
	}
	for _, c := range cases {
		got, err := Parse(c.text, -MaxAbsAmount, MaxAbsAmount)
		if err != nil || got != c.want {
			t.Errorf("Parse(%q) = %d, %v; want %d", c.text, got, err, c.want)
		}
	}
	// A size's and a segment's price at their limits.
	if got, err := Parse("1000000.00", 0, MaxSizePricePerMonth); err != nil || got != 1_000_000_000_000 {
		t.Errorf("a size's largest price = %d, %v", got, err)
	}
	if got, err := Parse("100000.000000", 0, MaxSegmentPricePerMonth); err != nil || got != 100_000_000_000 {
		t.Errorf("a segment's largest price = %d, %v", got, err)
	}
}

// @test-link [[module_money]]
// @test-link [[rule_money_exact_micro_units]]
func TestParseRefuses(t *testing.T) {
	cases := []struct {
		text   string
		lo, hi Amount
		want   error
	}{
		// A seventh decimal.
		{"0.0000001", -MaxAbsAmount, MaxAbsAmount, ErrPrecision},
		{"49.0000000", -MaxAbsAmount, MaxAbsAmount, ErrPrecision},
		// An exponent.
		{"1e3", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"4.9E1", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		// Out of range: one micro-unit past each limit, and past an int64.
		{"1000000000.000001", -MaxAbsAmount, MaxAbsAmount, ErrRange},
		{"-1000000000.000001", -MaxAbsAmount, MaxAbsAmount, ErrRange},
		{"1000000.000001", 0, MaxSizePricePerMonth, ErrRange},
		{"100000.01", 0, MaxSegmentPricePerMonth, ErrRange},
		{"-0.01", 0, MaxSizePricePerMonth, ErrRange},
		{"9223372036854.775807", math.MinInt64, math.MaxInt64, nil},
		{"9223372036855", math.MinInt64, math.MaxInt64, ErrRange},
		{"99999999999999999999999", math.MinInt64, math.MaxInt64, ErrRange},
		// Not a decimal.
		{"", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"-", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"+1", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{".5", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"5.", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{" 5", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"1,000", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"1_000", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"--1", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"inf", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"NaN", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"0x10", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
		{"١٢", -MaxAbsAmount, MaxAbsAmount, ErrSyntax},
	}
	for _, c := range cases {
		got, err := Parse(c.text, c.lo, c.hi)
		if c.want == nil {
			if err != nil {
				t.Errorf("Parse(%q) = %v, want no error", c.text, err)
			}
			continue
		}
		if !errors.Is(err, c.want) {
			t.Errorf("Parse(%q) = %d, %v; want %v", c.text, got, err, c.want)
		}
	}
}

// @test-link [[module_money]]
// @test-link [[rule_money_exact_micro_units]]
func TestDisplay(t *testing.T) {
	cases := []struct {
		a    Amount
		want string
	}{
		{0, "0.00"},
		{49_000_000, "49.00"},
		{12_500, "0.01"}, // 0.0125
		{4_999, "0.00"},
		{5_000, "0.01"}, // half: away from zero
		{-5_000, "-0.01"},
		{-4_999, "0.00"}, // rounds to zero: no sign
		{1_234_565_000, "1234.57"},
		{-1_234_565_000, "-1234.57"},
		{1_234_564_999, "1234.56"},
		{995_000, "1.00"},
		{MaxAbsAmount, "1000000000.00"},
		{-MaxAbsAmount, "-1000000000.00"},
		{math.MaxInt64, "9223372036854.78"},
		{math.MinInt64, "-9223372036854.78"},
	}
	for _, c := range cases {
		if got := c.a.Display(); got != c.want {
			t.Errorf("Amount(%d).Display() = %q, want %q", c.a, got, c.want)
		}
		if got := c.a.RoundsToZero(); got != (c.want == "0.00") {
			t.Errorf("Amount(%d).RoundsToZero() = %v", c.a, got)
		}
	}
}

// prorateBig is price × used / month rounded down, in arbitrary precision.
func prorateBig(price Amount, used, month int64) Amount {
	p := new(big.Int).Mul(big.NewInt(int64(price)), big.NewInt(used))
	return Amount(p.Quo(p, big.NewInt(month)).Int64())
}

// @test-link [[module_money]]
// @test-link [[rule_hosting_prorated_to_the_second]]
func TestProrate(t *testing.T) {
	prices := []Amount{0, 1, 3, 49_000_000, 12_345_678_901, MaxSegmentPricePerMonth, MaxSizePricePerMonth - 1, MaxSizePricePerMonth}
	for _, days := range []int64{28, 29, 30, 31} {
		month := days * 86400
		for _, price := range prices {
			// A whole month costs exactly the price.
			if got := Prorate(price, month, month); got != price {
				t.Errorf("%d days, price %d: a whole month costs %d", days, price, got)
			}
			if got := Prorate(price, 0, month); got != 0 {
				t.Errorf("%d days, price %d: no second costs %d", days, price, got)
			}
			for _, used := range []int64{1, 59, 3600, 86400, month / 2, month/3 + 7, month - 1} {
				want := prorateBig(price, used, month)
				if got := Prorate(price, used, month); got != want {
					t.Errorf("%d days, price %d, %d s: %d, want %d", days, price, used, got, want)
				}
			}
		}
	}
	// A box resized mid-month pays each size per second: here 49.00 for
	// the first ten days of a 30-day month, then 98.00.
	month := int64(30 * 86400)
	first, rest := int64(10*86400), int64(20*86400)
	if got := Prorate(49_000_000, first, month) + Prorate(98_000_000, rest, month); got != 81_666_666 {
		t.Errorf("mid-month resize = %d, want 81666666 (16.333333 + 65.333333)", got)
	}
	// Rounded down to the micro-unit: 1.00 for one second of a 31-day month.
	if got := Prorate(MicrosPerUnit, 1, 31*86400); got != 0 {
		t.Errorf("one second of 1.00 = %d, want 0", got)
	}
	if got := Prorate(MaxSizePricePerMonth, 1, 31*86400); got != 373_357 {
		t.Errorf("one second of the largest price = %d, want 373357", got)
	}
}

// @test-link [[module_money]]
func TestProratePanicsOnBadArguments(t *testing.T) {
	for _, args := range [][3]int64{{-1, 1, 10}, {1, -1, 10}, {1, 11, 10}, {1, 0, 0}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Prorate%v did not panic", args)
				}
			}()
			Prorate(Amount(args[0]), args[1], args[2])
		}()
	}
}

// @test-link [[module_money]]
// @test-link [[rule_single_currency_label]]
func TestTwoDecimalCurrency(t *testing.T) {
	if !slices.IsSorted(twoDecimalCurrencies) || len(slices.Compact(slices.Clone(twoDecimalCurrencies))) != len(twoDecimalCurrencies) {
		t.Fatal("the currency list is not sorted and unique")
	}
	for _, c := range twoDecimalCurrencies {
		if len(c) != 3 || c[0] < 'A' || c[0] > 'Z' || c[1] < 'A' || c[1] > 'Z' || c[2] < 'A' || c[2] > 'Z' {
			t.Errorf("%q is not an ISO 4217 alphabetic code", c)
		}
	}
	// Currencies, then fund codes whose minor unit is 2.
	for _, c := range []string{DefaultCurrency, "USD", "EUR", "GBP", "CHF", "CAD", "INR", "BOV", "CHE", "CHW", "COU", "MXV", "USN", "XAD"} {
		if !TwoDecimalCurrency(c) {
			t.Errorf("%s refused", c)
		}
	}
	// No decimals, three, four, funds with no decimals or four, none
	// applicable, not codes.
	for _, c := range []string{"JPY", "KRW", "KWD", "BHD", "CLF", "UYI", "UYW", "XAU", "XDR", "XXX", "ZZZ", "usd", "US", "USDX", ""} {
		if TwoDecimalCurrency(c) {
			t.Errorf("%q accepted", c)
		}
	}
}
