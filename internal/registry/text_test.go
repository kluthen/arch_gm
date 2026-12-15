package registry

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// The canonical texts of the values (specification_scenario_canonical_json).
//
// @test-link [[specification_scenario_canonical_json]]
func TestValueTexts(t *testing.T) {
	for a, want := range map[money.Amount]string{
		49 * money.MicrosPerUnit: "49.00", 12_500: "0.0125", -3_500_000: "-3.50", 0: "0.00", 1: "0.000001",
		-money.MaxAbsAmount: "-1000000000.00", 1_234_560: "1.23456",
	} {
		if got := MoneyText(a); got != want {
			t.Errorf("MoneyText(%d) = %s, want %s", a, got, want)
		}
	}
	for d, want := range map[time.Duration]string{
		0: "0s", 90 * time.Second: "1m30s", 26 * time.Hour: "1d2h", 250 * time.Millisecond: "250ms",
		3*24*time.Hour + 1500*time.Millisecond: "3d1s500ms",
	} {
		if got := DurationText(d); got != want {
			t.Errorf("DurationText(%v) = %s, want %s", d, got, want)
		}
	}
	for f, want := range map[float64]string{0.5: "0.5", 0.03: "0.03", 1: "1", 1e-7: "0.0000001", 1e21: "1000000000000000000000", 0.30000000000000004: "0.30000000000000004"} {
		if got := DecimalText(f); got != want {
			t.Errorf("DecimalText(%v) = %s, want %s", f, got, want)
		}
	}
	at := time.Date(2027, 1, 20, 12, 30, 0, 0, time.FixedZone("x", 3600))
	if got := InstantText(at); got != "2027-01-20T11:30:00Z" {
		t.Errorf("InstantText = %s", got)
	}
}

func TestParseInstantReadsWhatInstantTextWrites(t *testing.T) {
	at, err := ParseInstant("2027-01-20T10:30:00Z")
	if err != nil || InstantText(at) != "2027-01-20T10:30:00Z" {
		t.Fatalf("ParseInstant = %v, %v", at, err)
	}
	if _, err := ParseInstant("2027-01-20T10:30:00+01:00"); err == nil {
		t.Error("an offset was read")
	}
}
