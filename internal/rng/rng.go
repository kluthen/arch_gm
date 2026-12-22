// Package rng is the engine's one random generator (MS §6.4):
// xoshiro256** in streams keyed by a stable string, so that adding or
// removing a random source never shifts another's draws. The engine never
// uses math/rand or any system random source.
package rng

import (
	"hash/fnv"
	"math/bits"
)

// Stream is one random source's xoshiro256** generator. Its zero value is
// not usable: build it with New.
type Stream struct {
	s [4]uint64
}

// New returns the stream of key (event:<event-id> for an event's timing
// draw) under the scenario's seed: its state is the first four outputs of
// SplitMix64 seeded with seed XOR FNV-1a-64(key). SplitMix64's output is a
// bijection of its counter, so the four words are never all zero.
// @spec-link [[module_rng]]
// @spec-link [[rule_seeded_random_streams]]
func New(seed uint64, key string) *Stream {
	sm := seed ^ fnv1a64(key)
	var st Stream
	for i := range st.s {
		st.s[i] = splitMix64(&sm)
	}
	return &st
}

// fnv1a64 is the 64-bit FNV-1a hash of key.
func fnv1a64(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))
	return h.Sum64()
}

// splitMix64 advances the SplitMix64 counter at state and returns its next
// output (Steele, Lea and Flood; Vigna's splitmix64.c).
func splitMix64(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	z := *state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// Uint64 returns the stream's next 64-bit output (Blackman and Vigna's
// xoshiro256starstar.c).
// @spec-link [[module_rng]]
func (st *Stream) Uint64() uint64 {
	s := &st.s
	result := bits.RotateLeft64(s[1]*5, 7) * 9
	t := s[1] << 17
	s[2] ^= s[0]
	s[3] ^= s[1]
	s[1] ^= s[2]
	s[0] ^= s[3]
	s[2] ^= t
	s[3] = bits.RotateLeft64(s[3], 45)
	return result
}

// Uint64n returns a uniform integer in [0, n), by Lemire's multiply-and-
// reject method ("Fast Random Integer Generation in an Interval", 2019):
// the high word of a 64-bit output times n, an output being drawn again
// when the low word falls below 2^64 mod n, the part of the range that
// would favour some results. It panics when n is 0.
func (st *Stream) Uint64n(n uint64) uint64 {
	return bounded(st.Uint64, n)
}

// @spec-link [[module_rng]]
func bounded(next func() uint64, n uint64) uint64 {
	if n == 0 {
		panic("rng: Uint64n(0)")
	}
	hi, lo := bits.Mul64(next(), n)
	if lo < n {
		threshold := -n % n // 2^64 mod n
		for lo < threshold {
			hi, lo = bits.Mul64(next(), n)
		}
	}
	return hi
}

// Between returns a uniform integer in [lo, hi], both ends included (an
// event's tick over its window's whole seconds). It panics when hi < lo.
func (st *Stream) Between(lo, hi int64) int64 {
	if hi < lo {
		panic("rng: Between with hi < lo")
	}
	n := uint64(hi) - uint64(lo) + 1
	if n == 0 { // the whole int64 range
		return int64(st.Uint64())
	}
	return lo + int64(st.Uint64n(n))
}

// Float64 returns a uniform float64 in [0, 1): the top 53 bits of the next
// output times 2^-53, so every result is a multiple of 2^-53 and exact (a
// background event's gap draw).
func (st *Stream) Float64() float64 {
	return float64(st.Uint64()>>11) * 0x1p-53
}
