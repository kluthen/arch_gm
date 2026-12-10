package content

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
)

// backgroundTicks draws a background event's occurrences through the
// registered timing.
func backgroundTicks(t *testing.T, seed uint64, id string, fields map[string]registry.Raw) []int64 {
	t.Helper()
	e, err := set(t).EventTimings.Lookup("background")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	end := time.Date(2027, 4, 5, 0, 0, 0, 0, time.UTC)
	return e.Impl.Ticks(registry.TimingInput{Seed: seed, ID: id, Start: start, End: end, Params: check(t, e.Params, block(fields))})
}

// Fixed vectors pin a background event's occurrences for a seed: gaps
// floor(-mean_interval · ln(1 - u)) seconds, u from the stream
// background:<id>, each occurrence strictly after from and before to.
//
// @test-link [[rule_background_timing]]
// @test-link [[specification_background_occurrences]]
// @test-link [[rule_seeded_random_streams]]
func TestBackgroundTimingVectors(t *testing.T) {
	got := backgroundTicks(t, 4242, "night-crash", map[string]registry.Raw{"mean_interval": str("14d")})
	want := []int64{803060, 1391604, 5578641, 5996540, 6596181, 6798245, 7262260}
	if !slices.Equal(got, want) {
		t.Errorf("seed 4242, night-crash, mean 14d: %#v, want %#v", got, want)
	}
	bounded := backgroundTicks(t, 7, "offer", map[string]registry.Raw{
		"mean_interval": str("1h"), "from": str("2027-02-01T00:00:00Z"), "to": str("2027-02-01T06:00:00Z"), "max": num("4"),
	})
	wantBounded := []int64{2420056, 2420064, 2420234, 2425886}
	if !slices.Equal(bounded, wantBounded) {
		t.Errorf("seed 7, offer, mean 1h, from, to, max 4: %#v, want %#v", bounded, wantBounded)
	}

	// The same vectors from the rule itself, by hand.
	s := rng.New(4242, "background:night-crash")
	var byHand []int64
	for at, end := int64(0), int64(91*86400); len(byHand) < 100; {
		at += max(int64(math.Floor(-float64(14*86400)*math.Log(1-s.Float64()))), 1)
		if at >= end {
			break
		}
		byHand = append(byHand, at)
	}
	if !slices.Equal(got, byHand) {
		t.Errorf("the timing draws %v, the rule %v", got, byHand)
	}
}

// Adding another background event leaves an event's occurrences unchanged:
// each draws from its own stream, never event:<id>. Occurrences never fall
// less than a second apart, nor at or after to, and stop at max.
//
// @test-link [[rule_background_timing]]
// @test-link [[specification_background_occurrences]]
func TestBackgroundTimingBounds(t *testing.T) {
	first := backgroundTicks(t, 4242, "night-crash", map[string]registry.Raw{"mean_interval": str("14d")})
	other := backgroundTicks(t, 4242, "other", map[string]registry.Raw{"mean_interval": str("14d")})
	if slices.Equal(first, other) {
		t.Error("two events draw the same occurrences")
	}
	if again := backgroundTicks(t, 4242, "night-crash", map[string]registry.Raw{"mean_interval": str("14d")}); !slices.Equal(first, again) {
		t.Errorf("drawn again: %v, then %v", first, again)
	}

	dense := backgroundTicks(t, 1, "dense", map[string]registry.Raw{"mean_interval": str("1h"), "max": num("1000")})
	if len(dense) != 1000 {
		t.Errorf("max 1000 over three months at one an hour: %d occurrences", len(dense))
	}
	prev := int64(0)
	for _, at := range dense {
		if at-prev < 1 {
			t.Fatalf("occurrences %d and %d are less than a second apart", prev, at)
		}
		prev = at
	}

	sparse := backgroundTicks(t, 1, "sparse", map[string]registry.Raw{
		"mean_interval": str("365d"), "to": str("2027-01-05T00:00:00Z"),
	})
	for _, at := range sparse {
		if at >= 86400 {
			t.Errorf("an occurrence at %d, at or after to", at)
		}
	}
}
