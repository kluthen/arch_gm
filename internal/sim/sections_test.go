package sim

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
)

// tally is a test section's state: a count and a list of names.
type tally struct {
	n     int64
	names []string
}

// tallies holds each game's tally, for the test sections that keep one.
type tallies map[*Game]*tally

func (ts tallies) of(g *Game) *tally {
	if ts[g] == nil {
		ts[g] = &tally{}
	}
	return ts[g]
}

// section is a test section keeping its state in ts, present when present
// says so: a count, then a length-prefixed list of names.
func (ts tallies) section(name string, present func(*scenario.Scenario) bool) *optionalSection {
	return &optionalSection{
		name:    name,
		present: present,
		encode: func(g *Game, e *encoder) {
			t := ts.of(g)
			e.Int(t.n)
			e.Int(int64(len(t.names)))
			for _, s := range t.names {
				e.String(s)
			}
		},
		decode: func(g *Game, d *decoder) {
			t := ts.of(g)
			t.n = d.Int()
			if d.Err() == nil && t.n < 0 {
				d.Fail("%s: a count of %d", name, t.n)
			}
			t.names = make([]string, d.Count(8))
			for i := range t.names {
				t.names[i] = d.String()
			}
		},
	}
}

// withSections registers secs as the encoding's optional sections for the
// test's duration.
func withSections(t *testing.T, secs ...*optionalSection) {
	t.Helper()
	saved := optionalSections
	optionalSections = secs
	t.Cleanup(func() { optionalSections = saved })
}

func always(*scenario.Scenario) bool { return true }
func never(*scenario.Scenario) bool  { return false }

// @test-link [[specification_state_optional_sections]]
// @test-link [[rule_state_encoded_only_when_present]]
// @test-link [[rule_golden_replays]]
func TestNoOptionalSectionByDefault(t *testing.T) {
	// The registration list starts empty; each later change appends its own.
	// A v0.1-shaped game has none, so its golden replays keep their hashes.
	g := restoreFixture(t)
	if len(g.optional) != 0 {
		t.Fatalf("a v0.1-shaped game has %d optional sections", len(g.optional))
	}
}

// @test-link [[specification_state_optional_sections]]
// @test-link [[rule_state_encoded_only_when_present]]
// @test-link [[req_deterministic_simulation]]
func TestAbsentSectionsEncodeAsBefore(t *testing.T) {
	before := restoreFixture(t)
	ts := tallies{}
	withSections(t, ts.section("absent", never), ts.section("also-absent", never))
	after := restoreFixture(t)
	if len(after.optional) != 0 {
		t.Fatalf("%d sections present, want none", len(after.optional))
	}
	if !bytes.Equal(after.Encode(), before.Encode()) || after.Hash() != before.Hash() {
		t.Fatal("a game whose sections are all absent does not encode as before")
	}
	if !slices.Equal(after.Checkpoints(), before.Checkpoints()) {
		t.Error("the checkpoints differ")
	}
	r, err := Restore(after.sc, after.set, after.Encode(), after.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, before)
}

// @test-link [[specification_state_optional_sections]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestPresentSectionsFollowSectionTenInOrder(t *testing.T) {
	plain := restoreFixture(t).Encode()
	ts := tallies{}
	first, gone, last := ts.section("first", always), ts.section("gone", never), ts.section("last", always)
	withSections(t, first, gone, last)
	g := restoreFixture(t)
	if !slices.Equal(g.optional, []*optionalSection{first, last}) {
		t.Fatal("the present sections are not first then last")
	}
	ts.of(g).n, ts.of(g).names = 7, []string{"a", "bc"}
	got := g.Encode()
	if !bytes.HasPrefix(got, plain) {
		t.Fatal("the ten sections moved")
	}
	// Each present section writes the tally: first, then last; gone nothing.
	var e encoder
	for range 2 {
		e.Int(7)
		e.Int(2)
		e.String("a")
		e.String("bc")
	}
	if !bytes.Equal(got[len(plain):], e.Bytes()) {
		t.Errorf("after section 10: % x, want % x", got[len(plain):], e.Bytes())
	}
}

// @test-link [[specification_state_optional_sections]]
// @test-link [[specification_state_encoding]]
func TestPresentSectionRoundTrips(t *testing.T) {
	ts := tallies{}
	withSections(t, ts.section("tally", always))
	g := restoreFixture(t)
	ts.of(g).n, ts.of(g).names = 3, []string{"x", "", "yz"}
	state, outputs := g.Encode(), g.EncodeOutputs()
	r, err := Restore(g.sc, g.set, state, outputs)
	if err != nil {
		t.Fatal(err)
	}
	if got := ts.of(r); got.n != 3 || !slices.Equal(got.names, []string{"x", "", "yz"}) {
		t.Fatalf("restored the tally %+v", got)
	}
	sameGame(t, r, g)

	refused := func(name string, st []byte) {
		t.Helper()
		if _, err := Restore(g.sc, g.set, st, outputs); !errors.Is(err, errDecode) {
			t.Errorf("%s: err = %v, want a decoding error", name, err)
		}
	}
	plain := len(state) - (8 + 8 + 3*8 + 3)
	for n := plain; n < len(state); n++ {
		refused("the section cut", state[:n])
	}
	refused("the section followed by a byte", append(bytes.Clone(state), 0))
	bad := bytes.Clone(state)
	bad[plain+7] = 0x80 // the count's top byte: a negative count
	refused("a count out of its range", bad)

	// Without the section, the same scenario's state is refused: nothing in
	// the bytes says whether a section is there; the scenario does.
	withSections(t)
	if _, err := Restore(g.sc, g.set, state, outputs); !errors.Is(err, errDecode) {
		t.Errorf("a section the scenario does not have: err = %v, want a decoding error", err)
	}
}
