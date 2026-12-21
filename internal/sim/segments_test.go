package sim

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// twoSegments is the fixture of two segments in different time zones with
// three journeys: the bakeries (+01:00) browse and export through the
// server and the database, the cafes (−05:00) browse through the server
// alone. A crash takes the server down from 10:00 to 12:00 UTC on Wed 6.
const twoSegments = "../../testdata/scenarios/valid/two-segments/scenario.yaml"

// twoSegmentsGame builds the fixture's game, its text first changed by
// the old → new pairs.
func twoSegmentsGame(t *testing.T, edits ...string) *Game {
	t.Helper()
	data, err := os.ReadFile(twoSegments)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for i := 0; i+1 < len(edits); i += 2 {
		if !strings.Contains(text, edits[i]) {
			t.Fatalf("the fixture has no %q", edits[i])
		}
		text = strings.ReplaceAll(text, edits[i], edits[i+1])
	}
	set := registries(t)
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatalf("loading: %v", err)
	}
	g, err := New(sc, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// tickAt is the fixture's tick of a UTC instant on its first days.
func tickAt(day, hour, minute int64) int64 {
	return (day-4)*secondsPerDay + hour*3600 + minute*60
}

// A game of two segments and three journeys runs: one flow input with
// every journey, each step a class of its box, the server before the
// database; journey.* absent, each journey_mix journey's own observables
// and each segment's MRR there, not yet streamed; and it restores to the
// same state and values.
//
// @test-link [[specification_flow_call_classes_from_journeys]]
// @test-link [[specification_added_observable_names]]
// @test-link [[rule_topology_several_segments]]
// @test-link [[req_segments_and_journeys]]
func TestTwoSegmentsThreeJourneys(t *testing.T) {
	g := twoSegmentsGame(t)
	if n := len(g.traffic.Input().Journeys); n != 3 {
		t.Fatalf("%d journeys in the flow input, want 3", n)
	}
	if n := len(g.traffic.Input().Boxes); n != 2 {
		t.Fatalf("%d boxes in the flow input, want 2", n)
	}
	for k, want := range [][]int{{0, 1}, {0, 1}, {0}} {
		var got []int
		for _, c := range g.traffic.Input().Journeys[k].Path {
			got = append(got, c.Box)
		}
		if !slices.Equal(got, want) {
			t.Errorf("journey %d's classes at boxes %v, want %v", k, got, want)
		}
	}
	if _, ok := g.Lookup("journey.apdex"); ok {
		t.Error("journey.apdex exists with two segments")
	}
	for _, name := range []string{"bakeries.mrr", "cafes.mrr", "bakeries.browse.apdex", "bakeries.browse.rate",
		"bakeries.browse.error_rate", "bakeries.export.apdex", "bakeries.export.rate", "bakeries.export.error_rate"} {
		lookup(t, g, name)
	}
	if _, ok := g.Lookup("cafes.browse.apdex"); ok {
		t.Error("a request_response segment has journey observables")
	}

	// Wed 6, 09:30 UTC: the bakeries' 10:30, the cafes' 04:30.
	step(t, g, tickAt(6, 9, 30))
	if v := valueOf(t, g, "bakeries.browse.rate"); !v.Data || v.Float <= 0 {
		t.Errorf("bakeries.browse.rate %+v, want traffic", v)
	}
	if v := valueOf(t, g, "bakeries.export.apdex"); !v.Data {
		t.Errorf("bakeries.export.apdex %+v, want the last minute's", v)
	}
	if g.traffic.Outputs()[g.place(market.SeamOf(&g.market).Seg(1).Journey(0).Tree())].Arrivals != 0 {
		t.Error("the cafes send requests at 04:30 local")
	}
	if v := valueOf(t, g, "bakeries.mrr"); v.Int != int64(market.SeamOf(&g.market).Seg(0).State().Customers)*49_000_000 {
		t.Errorf("bakeries.mrr %d", v.Int)
	}

	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if r.Hash() != g.Hash() {
		t.Error("the restored game's hash differs")
	}
	for i, o := range g.Observables() {
		if r.Value(i) != g.Value(i) {
			t.Errorf("%s: restored %+v, want %+v", o.Name, r.Value(i), g.Value(i))
		}
	}
	step(t, g, 3600)
	step(t, r, 3600)
	if r.Hash() != g.Hash() {
		t.Error("the restored game runs apart")
	}
}

// Segments in different UTC offsets feel a crash at different local
// hours: the 10:00 UTC crash is the bakeries' morning and the cafes'
// night; at 20:00 UTC, the other way round.
//
// @test-link [[req_segments_and_journeys]]
// @test-link [[specification_segment_minute_integrals]]
func TestSegmentsFeelACrashAtTheirLocalHours(t *testing.T) {
	for _, c := range []struct {
		at        string
		felt, not int // segment indexes
	}{
		{"2027-01-06T10:00:00Z", 0, 1},
		{"2027-01-06T19:00:00Z", 1, 0},
	} {
		g := twoSegmentsGame(t, "2027-01-06T10:00:00Z", c.at)
		step(t, g, tickAt(6, 23, 0))
		felt, not := market.SeamOf(&g.market).Seg(c.felt), market.SeamOf(&g.market).Seg(c.not)
		if felt.BadMinutes() <= 0 || not.BadMinutes() != 0 {
			t.Errorf("crash at %s: %s %v and %s %v bad-service customer-minutes; want the first only",
				c.at, felt.ID(), felt.BadMinutes(), not.ID(), not.BadMinutes())
		}
	}
}

// A segment feels its journeys weighted by how much each matters:
// E_s = Σ w_j · E_j and XE_s = Σ w_j · XE_j over the minute.
//
// @test-link [[rule_segment_feels_weighted_journeys]]
// @test-link [[specification_segment_minute_integrals]]
func TestSegmentFeelsWeightedJourneys(t *testing.T) {
	g := twoSegmentsGame(t)
	step(t, g, tickAt(4, 9, 0)+30) // half a minute of the bakeries' 10:00
	s := market.SeamOf(&g.market).Seg(0)
	browse, export := s.Journey(0), s.Journey(1)
	if browse.Weight() != 1 || export.Weight() != 3 {
		t.Fatalf("weights %v and %v, want 1 and 3", browse.Weight(), export.Weight())
	}
	in := s.MinuteInputs()
	if browse.E() <= 0 || export.E() <= 0 {
		t.Fatalf("no traffic: %v, %v", browse.E(), export.E())
	}
	if in.E != browse.E()+3*export.E() || in.XE != browse.XE()+3*export.XE() || in.Asum != 30 {
		t.Errorf("minute inputs %+v; want E %v, XE %v, Asum 30", in, browse.E()+3*export.E(), browse.XE()+3*export.XE())
	}
}

// Every active segment lives its minute through the pipeline's stages in
// order, segment by segment in scenario order.
//
// @test-link [[specification_segment_minute_pipeline]]
// @test-link [[rule_segment_minute_order]]
// @test-link [[specification_sim_market_front]]
func TestSegmentPipelineOrder(t *testing.T) {
	g := twoSegmentsGame(t)
	var calls []string
	t.Cleanup(market.SeamOf(&g.market).ForcePipelineTrace(func(id, stage string) { calls = append(calls, id+" "+stage) }))
	step(t, g, 60)
	var want []string
	for _, id := range []string{"bakeries", "cafes"} {
		for _, stage := range []string{"satisfaction", "signals", "churn", "acquisition", "conversion"} {
			want = append(want, id+" "+stage)
		}
	}
	if !slices.Equal(calls, want) {
		t.Errorf("stages %v, want %v", calls, want)
	}
}

// A segment declared active: false has no customer, no call class, no
// minute and no place in the player view; its observables are in the
// table from the start; its flag is state.
//
// @test-link [[rule_inactive_segment]]
// @test-link [[specification_added_observable_names]]
func TestInactiveSegment(t *testing.T) {
	g := twoSegmentsGame(t, `label: "Cafes"`, "label: \"Cafes\"\n      active: false")
	if n := len(g.traffic.Input().Journeys); n != 2 {
		t.Fatalf("%d journeys in the flow input, want the bakeries' 2", n)
	}
	cafes := market.SeamOf(&g.market).Seg(1)
	if cafes.Active() || cafes.State().Customers != 0 {
		t.Fatalf("the cafes: active %v, %d customers", cafes.Active(), cafes.State().Customers)
	}
	for _, name := range []string{"cafes.customers", "cafes.mrr"} {
		if g.InPlayerView(lookup(t, g, name)) {
			t.Errorf("%s is in the player view", name)
		}
	}
	if !g.InPlayerView(lookup(t, g, "bakeries.mrr")) {
		t.Error("bakeries.mrr is out of the player view")
	}
	if _, err := g.CheckCondition("cafes.customers>0"); err == nil {
		t.Error("an alert on an inactive segment's customers is accepted")
	}
	before := cafes.State()
	step(t, g, tickAt(6, 23, 0))
	if cafes.State() != before || cafes.BadMinutes() != 0 {
		t.Errorf("the inactive cafes moved: %+v", cafes.State())
	}
	if segs := g.Segments(); segs[1].Active {
		t.Error("Segments says the cafes are active")
	}
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if r.Hash() != g.Hash() || market.SeamOf(&r.market).Seg(1).Active() {
		t.Error("the restored game differs")
	}
}

// A database no active journey reaches is still metered: idle readings,
// cpu 0 and memory at its base.
//
// @test-link [[rule_topology_several_segments]]
func TestUnreachedDatabaseIsMeteredIdle(t *testing.T) {
	g := twoSegmentsGame(t, ", {box: db, cpu_ms: 4, calls: 3}", "", ", {box: db, cpu_ms: 150, calls: 4}", "")
	if n := len(g.traffic.Input().Boxes); n != 1 {
		t.Fatalf("%d boxes in the flow input, want the server alone", n)
	}
	step(t, g, tickAt(4, 9, 0))
	db, _ := g.fleet.Index("db")
	want := (g.fleet.BoxSpec(db).BaseMemMB*100 + 1024) / 2048
	if cpu, mem := valueOf(t, g, "db.cpu"), valueOf(t, g, "db.mem"); !cpu.Data || cpu.Int != 0 || !mem.Data || mem.Int != want {
		t.Errorf("db.cpu %+v, db.mem %+v; want 0 and %d", cpu, mem, want)
	}
	if v := valueOf(t, g, "db.calls"); v.Data {
		t.Errorf("db.calls %+v, want no data", v)
	}
}
