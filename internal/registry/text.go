package registry

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// The canonical texts of the value syntaxes (MS §10), written here once:
// the scenario's canonical JSON, its findings and the views use them, so a
// value reads the same wherever it is shown.

// instantLayout is an instant's text: RFC 3339, UTC, whole seconds.
const instantLayout = "2006-01-02T15:04:05Z"

// InstantText writes an instant in RFC 3339, UTC, whole seconds.
// @spec-link [[entity_scenario]]
func InstantText(t time.Time) string { return t.UTC().Format(instantLayout) }

// ParseInstant reads an instant in InstantText's layout; a text that
// reads but would not be written back as it is (an offset, a fraction)
// is the caller's to refuse by comparing with InstantText.
func ParseInstant(text string) (time.Time, error) { return time.Parse(instantLayout, text) }

// DecimalText writes a decimal as the shortest text without exponent that
// reads back to the same float64.
// @spec-link [[entity_scenario]]
func DecimalText(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// MoneyText writes an amount exactly, with at least two decimals and no
// trailing zero beyond them: 49.00, 0.0125, -3.50.
// @spec-link [[entity_scenario]]
func MoneyText(a money.Amount) string {
	m := uint64(a)
	sign := ""
	if a < 0 {
		sign, m = "-", -uint64(a)
	}
	frac := fmt.Sprintf("%06d", m%money.MicrosPerUnit)
	frac = strings.TrimRight(frac, "0")
	for len(frac) < 2 {
		frac += "0"
	}
	return fmt.Sprintf("%s%d.%s", sign, m/money.MicrosPerUnit, frac)
}

// DurationText writes a duration as its d, h, m, s and ms parts, largest
// first, zero parts left out: 1m30s, 1d2h, 250ms; 0s for zero.
// @spec-link [[entity_scenario]]
func DurationText(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	var b strings.Builder
	for _, u := range []struct {
		name string
		size time.Duration
	}{{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}, {"ms", time.Millisecond}} {
		if n := d / u.size; n > 0 {
			fmt.Fprintf(&b, "%d%s", n, u.name)
			d -= n * u.size
		}
	}
	return b.String()
}
