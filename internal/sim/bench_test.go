package sim

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// benchFixture is MS §10.4's example, the scenario archgm bench is
// measured on (MS §17.4).
const benchFixture = "../../testdata/scenarios/valid/first-server/scenario.yaml"

func loadBenchFixture(b *testing.B) (*scenario.Scenario, *registry.Set) {
	b.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		b.Fatal(err)
	}
	s, err := scenario.LoadFile(set, benchFixture)
	if err != nil {
		b.Fatal(err)
	}
	return s, set
}

// benchTicks runs b.N ticks of the fixture's idle run, the loop archgm
// bench times, starting a new game, off the clock, whenever one ends.
func benchTicks(b *testing.B, opt Options) {
	s, set := loadBenchFixture(b)
	newGame := func() *Game {
		g, err := New(s, set, opt)
		if err != nil {
			b.Fatal(err)
		}
		return g
	}
	g := newGame()
	b.ReportAllocs()
	b.ResetTimer()
	for left := int64(b.N); left > 0; {
		if g.Ended() {
			b.StopTimer()
			g = newGame()
			b.StartTimer()
		}
		stop, err := g.Step(left, false)
		if err != nil {
			b.Fatal(err)
		}
		left -= stop.Ticks
	}
}

// BenchmarkTick is the cost of one tick of the fixture's idle run: its
// ns/op is ns per tick.
//
// @test-link [[req_performance_budget]]
func BenchmarkTick(b *testing.B) {
	benchTicks(b, Options{})
}

// BenchmarkTickLayers runs the same loop timed through the layer hook and
// reports each layer's ns per tick; the hook's clock readings are in every
// figure.
//
// @test-link [[req_performance_budget]]
func BenchmarkTickLayers(b *testing.B) {
	var (
		begun time.Time
		spent = map[Layer]time.Duration{}
	)
	hook := func(l Layer, begin bool) {
		if begin {
			begun = time.Now()
			return
		}
		spent[l] += time.Since(begun)
	}
	benchTicks(b, Options{LayerHook: hook})
	for l, d := range spent {
		b.ReportMetric(float64(d.Nanoseconds())/float64(b.N), l.String()+"-ns/tick")
	}
}
