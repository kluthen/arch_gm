package sim

import (
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// benchFixture is MS §10.4's example, the scenario archgm bench is
// measured on (MS §17.4).
const benchFixture = "../../testdata/scenarios/valid/first-server/scenario.yaml"

// v03BenchFixture is the v0.3 reference scenario (v0.3 MS §15.3), measured
// beside the first: three segments, ten accounts, seven journeys, two
// offers, a marketing push and a background event, over eight weeks.
const v03BenchFixture = "../../testdata/scenarios/valid/v03-reference/scenario.yaml"

// v04BenchFixture is the v0.4 reference scenario (MS v0.4 §17.3): the v0.3
// reference's customers on its richest models, an office and a coworking
// rack with their hardware, over eight weeks.
const v04BenchFixture = "../../testdata/scenarios/valid/v04-reference/scenario.yaml"

func loadBenchFixture(b testing.TB) (*scenario.Scenario, *registry.Set) {
	return loadFixture(b, benchFixture)
}

func loadFixture(b testing.TB, path string) (*scenario.Scenario, *registry.Set) {
	b.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		b.Fatal(err)
	}
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		b.Fatalf("the catalogue: %v %v", err, faults)
	}
	s, err := scenario.LoadFile(set, cat, path)
	if err != nil {
		b.Fatal(err)
	}
	return s, set
}

// benchTicks runs b.N ticks of the fixture's idle run, the loop archgm
// bench times, starting a new game, off the clock, whenever one ends.
func benchTicks(b *testing.B, fixture string, opt Options) {
	s, set := loadFixture(b, fixture)
	benchScenario(b, s, set, opt)
}

// withoutHardware is s with its hardware block left out: its boxes in the
// cloud, everything else the same.
func withoutHardware(s *scenario.Scenario) *scenario.Scenario {
	out := *s
	out.Hardware = nil
	out.Architecture.Boxes = slices.Clone(s.Architecture.Boxes)
	for i := range out.Architecture.Boxes {
		out.Architecture.Boxes[i].Site, out.Architecture.Boxes[i].Hardware = "", nil
	}
	return &out
}

// benchScenario runs b.N ticks of s's idle run, as benchTicks.
func benchScenario(b *testing.B, s *scenario.Scenario, set *registry.Set, opt Options) {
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

// TestTickAllocs pins the fixture's idle run at no allocation per tick:
// the flow layer and the minute integrals reuse what New laid out.
//
// @test-link [[req_performance_budget]]
func TestTickAllocs(t *testing.T) {
	s, set := loadBenchFixture(t)
	g, err := New(s, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var stepErr error
	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := g.Step(1, false); err != nil && stepErr == nil {
			stepErr = err
		}
	})
	if stepErr != nil {
		t.Fatal(stepErr)
	}
	if g.Ended() {
		t.Fatal("the run ended inside the measured ticks")
	}
	if allocs != 0 {
		t.Errorf("allocations per tick: got %v, want 0", allocs)
	}
}

// BenchmarkTick is the cost of one tick of the fixture's idle run: its
// ns/op is ns per tick.
//
// @test-link [[req_performance_budget]]
func BenchmarkTick(b *testing.B) {
	benchTicks(b, benchFixture, Options{})
}

// BenchmarkTickV03Reference is the cost of one tick of the v0.3 reference
// scenario's idle run: its ns/op is ns per tick.
//
// @test-link [[req_performance_budget_customers_in_depth]]
func BenchmarkTickV03Reference(b *testing.B) {
	benchTicks(b, v03BenchFixture, Options{})
}

// BenchmarkTickV04Reference is M2 (MS v0.4 §17.3): one tick of the v0.4
// reference scenario's idle run, at most 5 µs on average.
//
// @test-link [[req_performance_budget_sites_and_hardware]]
func BenchmarkTickV04Reference(b *testing.B) {
	benchTicks(b, v04BenchFixture, Options{})
}

// TestTickAllocsWithHardware pins first-server-hardware's idle run at no
// allocation per tick either: the hardware instants ride the reused queue.
//
// @test-link [[req_performance_budget_sites_and_hardware]]
func TestTickAllocsWithHardware(t *testing.T) {
	g := newHardwareGame(t, Options{})
	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := g.Step(1, false); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Errorf("allocations per tick: got %v, want 0", allocs)
	}
}

// BenchmarkTickHardware is M4 (MS v0.4 §17.3): one tick of
// first-server-hardware's idle run, against BenchmarkTickHardwareLeftOut,
// the same scenario without its hardware block; a quiet tick adds one
// comparison.
//
// @test-link [[req_performance_budget_sites_and_hardware]]
func BenchmarkTickHardware(b *testing.B) {
	s, set := loadHardware(b)
	benchScenario(b, s, set, Options{})
}

// BenchmarkTickHardwareLeftOut is BenchmarkTickHardware's scenario with its
// hardware block left out.
//
// @test-link [[req_performance_budget_sites_and_hardware]]
func BenchmarkTickHardwareLeftOut(b *testing.B) {
	s, set := loadHardware(b)
	benchScenario(b, withoutHardware(s), set, Options{})
}

// TestTickAllocsSixBoxes pins the six-box map's run, a gate and a call
// tree, at no allocation per tick: the class index, the gates and the back
// edges reuse what the layout laid out.
//
// @test-link [[specification_sim_class_index]]
func TestTickAllocsSixBoxes(t *testing.T) {
	g := fixtureGame(t, sixBoxes, cycleEdits...)
	step(t, g, tickAt(5, 14, 0))
	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := g.Step(1, false); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Errorf("allocations per tick: got %v, want 0", allocs)
	}
}

// BenchmarkTickSixBoxes is one tick of the six-box map's idle run (MS v0.5
// §6's worked example: a gateway, three services, two databases, a gate).
func BenchmarkTickSixBoxes(b *testing.B) {
	benchTicks(b, "../../testdata/scenarios/valid/gateway-six-boxes/scenario.yaml", Options{})
}

// BenchmarkTickLayers runs the same loop timed through the layer hook and
// reports each layer's ns per tick; the hook's clock readings are in every
// figure.
//
// @test-link [[req_performance_budget]]
func BenchmarkTickLayers(b *testing.B) {
	benchLayers(b, benchFixture)
}

// BenchmarkTickLayersV03Reference is BenchmarkTickLayers on the v0.3
// reference scenario.
//
// @test-link [[req_performance_budget_customers_in_depth]]
func BenchmarkTickLayersV03Reference(b *testing.B) {
	benchLayers(b, v03BenchFixture)
}

// BenchmarkTickLayersV04Reference is BenchmarkTickLayers on the v0.4
// reference scenario.
func BenchmarkTickLayersV04Reference(b *testing.B) {
	benchLayers(b, v04BenchFixture)
}

// benchLayers runs benchTicks on fixture through the layer hook and
// reports each layer's ns per tick.
func benchLayers(b *testing.B, fixture string) {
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
	benchTicks(b, fixture, Options{LayerHook: hook})
	for l, d := range spent {
		b.ReportMetric(float64(d.Nanoseconds())/float64(b.N), l.String()+"-ns/tick")
	}
}
