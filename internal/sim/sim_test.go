package sim

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// spec is a test scenario's variable parts; the rest is MS §10.4's example.
type spec struct {
	start, end   string // instants
	activity     string // the 24 hourly values, weekdays and weekend alike
	customers    int
	rate         string // requests per customer per second
	cpuMS        string // the server's CPU per request
	serverParams string // the server box's params block, or empty
	cash         string
	overdraft    string
	expense      string
	perMonth     string // acquisition
	objectives   string // the objectives list's items
	events       string // the events list's items, or empty
}

func defaults() spec {
	return spec{
		start: "2027-01-04T00:00:00Z", end: "2027-02-15T00:00:00Z",
		activity:  strings.TrimSuffix(strings.Repeat("1,", 24), ","),
		customers: 10, rate: "0.5", cpuMS: "40",
		cash: "800.00", overdraft: "0.00", expense: "40.00", perMonth: "4",
		objectives: "  - {kind: survive}\n",
	}
}

func (s spec) yaml() string {
	events := "events: []\n"
	if s.events != "" {
		events = "events:\n" + s.events
	}
	params := ""
	if s.serverParams != "" {
		params = ", params: " + s.serverParams
	}
	return fmt.Sprintf(`format: archgm/scenario
version: 1
id: test
title: "A test"
seed: 4242
start: %q
end: %q
currency: USD
briefing: "You run Ledgerly."
gm_notes: "Tests."
catalogue:
  sizes:
    - {id: vm-1, for: server,   vcpu: 1, ram_mb: 2048, disk_gb: 40, price_per_month: "15.00"}
    - {id: vm-2, for: server,   vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: "30.00"}
    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}
architecture:
  boxes:
    - {id: app, kind: server,   label: "App server", size: vm-1%s}
    - {id: db,  kind: database, label: "Database",   size: db-1}
  lines:
    - {from: bakeries, to: app}
    - {from: app, to: db}
customers:
  segments:
    - id: bakeries
      kind: self_serve
      label: "Bakeries"
      initial_customers: %d
      price_per_month: "49.00"
      utc_offset: "+00:00"
      activity: {model: weekly_table, weekdays: [%s], weekend: [%s]}
      journey: {model: request_response, requests_per_customer_per_second: %s, apdex_t: "500ms", timeout: "30s",
                steps: [{box: app, cpu_ms: %s}, {box: db, cpu_ms: 4, calls: 3}]}
      satisfaction: {model: asymmetric_stock}
      churn: {model: linear_hazard}
      acquisition: {model: steady_rate, per_month: %s}
economy:
  starting_cash: %q
  overdraft: %q
  recurring_expenses:
    - {id: tools, label: "Tools", amount: %q}
availability:
  actions: [restart, resize]
  sizes: {app: [vm-1, vm-2], db: [db-1]}
objectives:
%s%s`, s.start, s.end, params, s.customers, s.activity, s.activity, s.rate, s.cpuMS, s.perMonth,
		s.cash, s.overdraft, s.expense, s.objectives, events)
}

func registries(t testing.TB) *registry.Set {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	return set
}

func load(t testing.TB, s spec) (*scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registries(t)
	sc, err := scenario.Load(set, []byte(s.yaml()), scenario.Input{})
	if err != nil {
		t.Fatalf("loading the test scenario: %v\n%s", err, s.yaml())
	}
	return sc, set
}

func newGame(t testing.TB, s spec, opt Options) *Game {
	t.Helper()
	sc, set := load(t, s)
	g, err := New(sc, set, opt)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func step(t testing.TB, g *Game, n int64) Stop {
	t.Helper()
	stop, err := g.Step(n)
	if err != nil {
		t.Fatalf("Step(%d) at tick %d: %v", n, g.Tick(), err)
	}
	return stop
}

// @test-link [[rule_tick_processing_order]]
// @test-link [[module_simulation]]
func TestLayersRunInOrder(t *testing.T) {
	var layers []string
	hook := func(l Layer, begin bool) {
		if begin {
			layers = append(layers, l.String())
		} else {
			layers = append(layers, "/"+l.String())
		}
	}
	g := newGame(t, defaults(), Options{LayerHook: hook})

	step(t, g, 1)
	if want := []string{"queue", "/queue", "flow", "/flow", "checks", "/checks"}; !slices.Equal(layers, want) {
		t.Errorf("tick 0 ran %v, want %v", layers, want)
	}
	layers = nil
	step(t, g, 58) // ticks 1 … 58
	layers = nil
	step(t, g, 1) // tick 59 ends a minute
	if want := []string{"queue", "/queue", "flow", "/flow", "minute", "/minute", "checks", "/checks"}; !slices.Equal(layers, want) {
		t.Errorf("tick 59 ran %v, want %v", layers, want)
	}
	step(t, g, 86400-61)
	layers = nil
	step(t, g, 1) // tick 86399 ends a minute and the day
	if want := []string{"queue", "/queue", "flow", "/flow", "minute", "/minute", "checks", "/checks", "day", "/day"}; !slices.Equal(layers, want) {
		t.Errorf("tick 86399 ran %v, want %v", layers, want)
	}
}

// @test-link [[module_simulation]]
func TestLayerHookOffByDefault(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	if g.hook != nil {
		t.Fatal("a game built without a hook has one")
	}
	step(t, g, 120)
}

// @test-link [[module_simulation]]
func TestQueueOrderIsClassThenSequence(t *testing.T) {
	q := []entry{
		{class: classAction, seq: 1},
		{class: classEvent, seq: 2},
		{class: classCompletion, seq: 1, gen: 3},
		{class: classAction, seq: 0},
		{class: classBilling},
		{class: classEvent, seq: 0},
		{class: classCompletion, seq: 0, gen: 7},
		{class: classCompletion, seq: 1, gen: 2},
	}
	want := []entry{
		{class: classBilling},
		{class: classCompletion, seq: 0, gen: 7},
		{class: classCompletion, seq: 1, gen: 2},
		{class: classCompletion, seq: 1, gen: 3},
		{class: classEvent, seq: 0},
		{class: classEvent, seq: 2},
		{class: classAction, seq: 0},
		{class: classAction, seq: 1},
	}
	// Every insertion order gives the same queue.
	for r := range q {
		in := append(slices.Clone(q[r:]), q[:r]...)
		slices.SortStableFunc(in, compareEntries)
		if !slices.Equal(in, want) {
			t.Fatalf("rotation %d sorted to %v, want %v", r, in, want)
		}
	}
}

// @test-link [[rule_daily_state_checkpoints]]
// @test-link [[specification_state_encoding]]
func TestFirstCheckpointAtTick86400(t *testing.T) {
	g := newGame(t, defaults(), Options{}) // starts at 00:00 UTC
	step(t, g, 86399)
	if cps := g.Checkpoints(); len(cps) != 0 {
		t.Fatalf("checkpoints before the day's last tick has run: %v", cps)
	}
	step(t, g, 1)
	cps := g.Checkpoints()
	if len(cps) != 1 || cps[0].Tick != 86400 {
		t.Fatalf("checkpoints = %v, want one at tick 86400", cps)
	}
	if cps[0].Hash != g.Hash() {
		t.Errorf("the checkpoint's hash %s is not the state's at tick 86400, %s", cps[0].Hash, g.Hash())
	}
	if !regexp.MustCompile(`^sha256:[0-9a-f]{64}$`).MatchString(cps[0].Hash) {
		t.Errorf("hash %q is not sha256: and 64 lowercase hexadecimal digits", cps[0].Hash)
	}

	// A game started at noon records its first at the next midnight.
	s := defaults()
	s.start = "2027-01-04T12:00:00Z"
	g = newGame(t, s, Options{})
	step(t, g, 43200)
	if cps := g.Checkpoints(); len(cps) != 1 || cps[0].Tick != 43200 {
		t.Fatalf("a game started at noon: checkpoints = %v, want one at tick 43200", cps)
	}
}

// A game that ends on a day's last tick still records its checkpoint.
//
// @test-link [[specification_state_encoding]]
func TestCheckpointOnTheLastTick(t *testing.T) {
	s := defaults()
	s.end = "2027-01-05T00:00:00Z"
	g := newGame(t, s, Options{})
	stop := step(t, g, 100000)
	if stop.Reason != StopEnded || stop.Ticks != 86400 {
		t.Fatalf("Step = %+v, want ended after 86400 ticks", stop)
	}
	if cps := g.Checkpoints(); len(cps) != 1 || cps[0].Tick != 86400 || cps[0].Hash != g.Hash() {
		t.Fatalf("checkpoints = %v, want one at tick 86400 hashing the ended state", cps)
	}
}

// @test-link [[module_simulation]]
// @test-link [[rule_real_utc_calendar]]
func TestStepSaysWhyItStopped(t *testing.T) {
	s := defaults()
	s.end = "2027-01-04T00:10:00Z" // 600 ticks
	g := newGame(t, s, Options{})
	if stop := step(t, g, 100); stop != (Stop{Reason: StopDone, Ticks: 100}) {
		t.Errorf("Step(100) = %+v, want done after 100", stop)
	}
	if g.Tick() != 100 {
		t.Errorf("the game is at tick %d, want 100", g.Tick())
	}
	if stop := step(t, g, 1000); stop != (Stop{Reason: StopEnded, Ticks: 500}) {
		t.Errorf("Step(1000) = %+v, want ended after 500", stop)
	}
	if !g.Ended() || g.Tick() != g.EndTick() || g.Tick() != 600 {
		t.Errorf("ended %v at tick %d, end tick %d", g.Ended(), g.Tick(), g.EndTick())
	}
	if stop := step(t, g, 5); stop != (Stop{Reason: StopEnded, Ticks: 0}) {
		t.Errorf("Step past the end = %+v, want ended after 0", stop)
	}
}

// @test-link [[rule_real_utc_calendar]]
func TestSpanLimit(t *testing.T) {
	sc, set := load(t, defaults())
	sc.End = sc.Start.AddDate(0, 0, 367)
	if _, err := New(sc, set, Options{}); err == nil {
		t.Error("a 367-day game was built")
	}
	sc.End = sc.Start.AddDate(0, 0, 366)
	if _, err := New(sc, set, Options{}); err != nil {
		t.Errorf("a 366-day game: %v", err)
	}
}

// @test-link [[req_deterministic_simulation]]
// @test-link [[specification_state_encoding]]
func TestSameRunSameHash(t *testing.T) {
	run := func() (string, []Checkpoint) {
		g := newGame(t, defaults(), Options{})
		step(t, g, 2*86400+777)
		return g.Hash(), g.Checkpoints()
	}
	h1, c1 := run()
	h2, c2 := run()
	if h1 != h2 || !slices.Equal(c1, c2) {
		t.Fatalf("two identical runs differ: %s %v vs %s %v", h1, c1, h2, c2)
	}
	if len(c1) != 2 {
		t.Fatalf("checkpoints = %v, want two", c1)
	}
}

// @test-link [[specification_state_encoding]]
func TestEncodingHeaderAndSensitivity(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	step(t, g, 90)
	enc := g.Encode()
	if !strings.HasPrefix(string(enc), "archgm-state\x01\x00\x00\x00\x00\x00\x00\x00") {
		t.Fatalf("the encoding opens with %q", enc[:min(len(enc), 20)])
	}
	base := g.Hash()
	// Each encoded field changes the hash; restored, the hash comes back.
	for name, poke := range map[string]func(g *Game) func(){
		"tick":         func(g *Game) func() { g.tick++; return func() { g.tick-- } },
		"backlog":      func(g *Game) func() { g.boxes[0].backlog += 0.5; return func() { g.boxes[0].backlog -= 0.5 } },
		"billed size":  func(g *Game) func() { g.boxes[0].billed = "vm-2"; return func() { g.boxes[0].billed = "vm-1" } },
		"customers":    func(g *Game) func() { g.segments[0].Customers++; return func() { g.segments[0].Customers-- } },
		"bad minutes":  func(g *Game) func() { g.segments[0].badMinutes = 1; return func() { g.segments[0].badMinutes = 0 } },
		"minute E":     func(g *Game) func() { e := g.minute.E; g.minute.E++; return func() { g.minute.E = e } },
		"next billing": func(g *Game) func() { g.nextBilling++; return func() { g.nextBilling-- } },
		"reading": func(g *Game) func() {
			g.boxes[1].readings[1] = registry.Reading{Value: 3, Data: true}
			return func() { g.boxes[1].readings[1] = registry.Reading{} }
		},
	} {
		undo := poke(g)
		if g.Hash() == base {
			t.Errorf("%s: changing it leaves the hash unchanged", name)
		}
		undo()
		if g.Hash() != base {
			t.Errorf("%s: restoring it does not restore the hash", name)
		}
	}
}

// @test-link [[req_deterministic_simulation]]
func TestNonFiniteAborts(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	step(t, g, 30)
	g.segments[0].Satisfaction = nan()
	_, err := g.Step(100)
	var nf *detmath.NonFiniteError
	if !errors.As(err, &nf) {
		t.Fatalf("Step = %v, want a *detmath.NonFiniteError", err)
	}
	if nf.Tick != 59 || nf.Layer != "minute" {
		t.Errorf("the error names tick %d, layer %s; want 59, minute", nf.Tick, nf.Layer)
	}
	if _, again := g.Step(1); again != err {
		t.Errorf("the unusable game's next Step = %v, want the same error", again)
	}
}

func nan() float64 {
	zero := 0.0
	return zero / zero
}

// @test-link [[module_simulation]]
// @test-link [[rule_box_billed_in_every_state]]
func TestBilledOnTheFirst(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-31T00:00:00Z", "2027-02-02T00:00:00Z"
	g := newGame(t, s, Options{})
	if g.nextBilling != 86400 {
		t.Fatalf("the first billing is at tick %d, want 86400", g.nextBilling)
	}
	step(t, g, 86400)
	if n := g.ledger.Journal().Len(); n != 0 {
		t.Fatalf("%d entries before the 1st", n)
	}
	step(t, g, 1)
	entries := g.ledger.Journal().Entries(0)
	if len(entries) != 4 {
		t.Fatalf("the batch has %d entries, want 4: %+v", len(entries), entries)
	}
	for _, e := range entries {
		if e.Tick != 86400 {
			t.Errorf("entry %+v not booked at tick 86400", e)
		}
	}
	// One day of a 31-day month at 15.00, in micro-units, rounded down.
	if want := -(15_000_000 * 86400 / (31 * 86400)); int64(entries[1].Amount) != int64(want) {
		t.Errorf("app's hosting charge = %d, want %d", entries[1].Amount, want)
	}
	if g.nextBilling != g.ledger.NextBilling(86400) {
		t.Errorf("the next billing is at %d", g.nextBilling)
	}
	if u := g.ledger.Meters().Usage(0); len(u) != 1 || u[0].Seconds != 1 {
		t.Errorf("the meters after the billing tick: %+v, want 1 second", u)
	}
}

// @test-link [[module_simulation]]
func TestWithoutKeepsTheOtherEventsTicks(t *testing.T) {
	s := defaults()
	s.events = `  - {id: night-crash, kind: crash, target: app, timing: {at: "2027-01-12T02:00:00Z"}, params: {recovery: auto, recover_after: "25m"}, expect: unnoticed}
  - {id: day-crash, kind: crash, target: app, timing: {window: {from: "2027-01-20T09:00:00Z", to: "2027-01-20T14:00:00Z"}}, params: {recovery: manual}, expect: felt}
  - {id: db-crash, kind: crash, target: db, timing: {window: {from: "2027-01-21T09:00:00Z", to: "2027-01-22T14:00:00Z"}}, params: {recovery: manual}, expect: felt}
`
	all := newGame(t, s, Options{})
	for i, without := range [][]int{{1}, {0, 2}, {0, 1, 2}} {
		g := newGame(t, s, Options{Without: without})
		for j := range g.events {
			if g.events[j].tick != all.events[j].tick {
				t.Errorf("case %d: event %d drawn at %d, %d with every event", i, j, g.events[j].tick, all.events[j].tick)
			}
			if left := slices.Contains(without, j); left != (g.events[j].outcome == EventLeftOut) {
				t.Errorf("case %d: event %d outcome %v", i, j, g.events[j].outcome)
			}
		}
	}
	if want := int64(8*86400 + 2*3600); all.events[0].tick != want {
		t.Errorf("the fixed event's tick = %d, want %d", all.events[0].tick, want)
	}
	lo, hi := int64(16*86400+9*3600), int64(16*86400+14*3600)
	if tk := all.events[1].tick; tk < lo || tk > hi {
		t.Errorf("the windowed event's tick %d is outside [%d, %d]", tk, lo, hi)
	}
	sc, set := load(t, s)
	if _, err := New(sc, set, Options{Without: []int{3}}); err == nil {
		t.Error("Without an event index past the last was accepted")
	}
}
