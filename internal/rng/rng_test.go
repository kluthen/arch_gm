package rng

import (
	"math"
	"testing"
)

// The fixed vectors below come from the reference C code (Vigna's
// splitmix64.c and xoshiro256starstar.c, Lemire's nearly divisionless
// bounded draw), compiled and run apart from this package. SplitMix64's
// seed-1234567 and xoshiro256**'s {1, 2, 3, 4} vectors are also the ones
// other implementations publish.

// @test-link [[module_rng]]
func TestSplitMix64Vectors(t *testing.T) {
	cases := []struct {
		seed uint64
		want []uint64
	}{
		{1234567, []uint64{6457827717110365317, 3203168211198807973, 9817491932198370423, 4593380528125082431, 16408922859458223821}},
		{0, []uint64{0xe220a8397b1dcdaf, 0x6e789e6aa1b965f4, 0x06c45d188009454f}},
	}
	for _, c := range cases {
		state := c.seed
		for i, w := range c.want {
			if got := splitMix64(&state); got != w {
				t.Errorf("seed %d, output %d = %d, want %d", c.seed, i, got, w)
			}
		}
	}
}

// @test-link [[module_rng]]
func TestXoshiro256StarStarVectors(t *testing.T) {
	st := Stream{s: [4]uint64{1, 2, 3, 4}}
	want := []uint64{11520, 0, 1509978240, 1215971899390074240, 1216172134540287360, 607988272756665600}
	for i, w := range want {
		if got := st.Uint64(); got != w {
			t.Errorf("output %d = %d, want %d", i, got, w)
		}
	}
}

// @test-link [[module_rng]]
func TestFNV1a64Vectors(t *testing.T) {
	for key, want := range map[string]uint64{
		"":              0xcbf29ce484222325,
		"a":             0xaf63dc4c8601ec8c,
		"foobar":        0x85944171f73967e8,
		"event:crash-1": 0xae42a702183e10f4,
	} {
		if got := fnv1a64(key); got != want {
			t.Errorf("fnv1a64(%q) = %#016x, want %#016x", key, got, want)
		}
	}
}

// @test-link [[module_rng]]
// @test-link [[rule_seeded_random_streams]]
func TestStreamDerivationVectors(t *testing.T) {
	st := New(42, "event:crash-1")
	if want := [4]uint64{0x3bce61dcfb24a81a, 0x643a570a23f0b288, 0xaf9dfc880fd6ccb6, 0x8422a469a8740f96}; st.s != want {
		t.Fatalf("state of (42, event:crash-1) = %#x, want %#x", st.s, want)
	}
	for i, w := range []uint64{0x20a66428a7b0f84a, 0x4c4955e5bfd22d21, 0x577466c4aeb9cf8c, 0xa7c05398a2d43305} {
		if got := st.Uint64(); got != w {
			t.Errorf("(42, event:crash-1) output %d = %#016x, want %#016x", i, got, w)
		}
	}
	// The largest seed, 2^53 - 1.
	st = New(1<<53-1, "event:a")
	for i, w := range []uint64{0x05fdac01c3113879, 0x77315168946947c1, 0x3d9c1e25db292c85} {
		if got := st.Uint64(); got != w {
			t.Errorf("(2^53-1, event:a) output %d = %#016x, want %#016x", i, got, w)
		}
	}
}

// @test-link [[rule_seeded_random_streams]]
func TestStreamsAreIndependent(t *testing.T) {
	// A stream's draws depend on its seed and key only: drawing from
	// other streams, before or in between, changes nothing.
	alone := New(7, "event:b")
	first := alone.Uint64()

	other := New(7, "event:a")
	other.Uint64()
	again := New(7, "event:b")
	other.Uint64()
	if got := again.Uint64(); got != first {
		t.Errorf("event:b's first draw = %#x beside another stream, %#x alone", got, first)
	}
	if New(7, "event:a").Uint64() == first {
		t.Errorf("event:a and event:b start on the same draw")
	}
	if New(8, "event:b").Uint64() == first {
		t.Errorf("seeds 7 and 8 start event:b on the same draw")
	}
}

// @test-link [[module_rng]]
func TestUint64nVectors(t *testing.T) {
	cases := []struct {
		n    uint64
		want []uint64
	}{
		{1, []uint64{0, 0, 0, 0, 0, 0}},
		{2, []uint64{1, 1, 0, 1, 0, 0}},
		{6, []uint64{5, 5, 0, 5, 0, 2}},
		{3601, []uint64{3093, 3330, 461, 3181, 139, 1737}},
		{86401, []uint64{74225, 79900, 11072, 76344, 3337, 41678}},
		{1000000007, []uint64{859081709, 924759141, 128156405, 883608698, 38629321, 482384264}},
		{1<<63 + 1, []uint64{7923630158090304219, 8529397543553096492, 1182034201034618975, 8149851707664862658, 2578145335925614740, 5311287483593704832}},
	}
	for _, c := range cases {
		st := New(7, "event:bounded")
		for i, w := range c.want {
			if got := st.Uint64n(c.n); got != w {
				t.Errorf("n=%d, draw %d = %d, want %d", c.n, i, got, w)
			}
		}
	}
}

// @test-link [[module_rng]]
func TestUint64nRejects(t *testing.T) {
	// Outputs fed by hand: those whose low word falls below 2^64 mod n are
	// drawn again.
	cases := []struct {
		n        uint64
		outputs  []uint64
		want     uint64
		consumed int
	}{
		// 2^64 mod 6 = 4: low words 0 and 0 rejected, then 1*6 accepted.
		{6, []uint64{0, 1 << 63, 1}, 0, 3},
		// 2^64 mod (2^63+1) = 2^63-1: low words 4 and 6 rejected.
		{1<<63 + 1, []uint64{4, 6, 3}, 1, 3},
		{1<<63 + 1, []uint64{2, 1}, 0, 2},
		// No rejection when the low word is at least n.
		{6, []uint64{1 << 62}, 1, 1},
	}
	for _, c := range cases {
		i := 0
		next := func() uint64 { i++; return c.outputs[i-1] }
		if got := bounded(next, c.n); got != c.want || i != c.consumed {
			t.Errorf("n=%d on %v: %d after %d outputs, want %d after %d", c.n, c.outputs, got, i, c.want, c.consumed)
		}
	}
}

// @test-link [[module_rng]]
func TestBoundsHold(t *testing.T) {
	st := New(3, "event:bounds")
	for _, n := range []uint64{1, 2, 3, 7, 60, 3601, 1 << 32, 1<<63 + 1, math.MaxUint64} {
		for range 10_000 {
			if v := st.Uint64n(n); v >= n {
				t.Fatalf("Uint64n(%d) = %d", n, v)
			}
		}
	}
	windows := [][2]int64{{0, 0}, {100, 100}, {0, 1}, {3600, 7200}, {-5, 5}, {math.MinInt64, math.MaxInt64}, {math.MaxInt64 - 1, math.MaxInt64}}
	for _, w := range windows {
		seen := map[int64]bool{}
		for range 10_000 {
			v := st.Between(w[0], w[1])
			if v < w[0] || v > w[1] {
				t.Fatalf("Between(%d, %d) = %d", w[0], w[1], v)
			}
			seen[v] = true
		}
		// Both ends of a small window are drawn.
		if uint64(w[1])-uint64(w[0]) < 16 && (!seen[w[0]] || !seen[w[1]]) {
			t.Errorf("Between(%d, %d) never drew an end in 10000 draws", w[0], w[1])
		}
	}
}

// @test-link [[module_rng]]
func TestUint64nIsUniform(t *testing.T) {
	st := New(11, "event:uniform")
	const n, draws = 6, 600_000
	var counts [n]int
	for range draws {
		counts[st.Uint64n(n)]++
	}
	for v, c := range counts {
		if math.Abs(float64(c)-draws/n) > 0.01*draws/n {
			t.Errorf("value %d drawn %d times in %d, want %d ± 1%%", v, c, draws, draws/n)
		}
	}
}

// @test-link [[module_rng]]
func TestBetweenVectors(t *testing.T) {
	// A window of 3601 whole seconds from tick 1000: the Uint64n(3601)
	// vector above, shifted.
	st := New(7, "event:bounded")
	for i, w := range []int64{4093, 4330, 1461, 4181, 1139, 2737} {
		if got := st.Between(1000, 4600); got != w {
			t.Errorf("draw %d = %d, want %d", i, got, w)
		}
	}
}

// Float64 is the top 53 bits of the next output times 2^-53: pinned
// vectors, and every draw in [0, 1).
//
// @test-link [[rule_background_timing]]
func TestFloat64Vectors(t *testing.T) {
	s, ref := New(4242, "background:night-crash"), New(4242, "background:night-crash")
	for range 1000 {
		f, u := s.Float64(), ref.Uint64()
		if f != float64(u>>11)/(1<<53) || f < 0 || f >= 1 {
			t.Fatalf("Float64 %v from output %#x", f, u)
		}
	}
	got := New(1, "k").Float64()
	if want := 0.9493156452973943; got != want {
		t.Errorf("New(1, \"k\").Float64() = %v, want %v", got, want)
	}
}
