package sim

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/market"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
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
	payroll      string // a last_working_day expense line's amount, or empty for none
	billing      string // the billing trait's block, or empty to leave it out
	perMonth     string // acquisition
	satisfaction string // the satisfaction trait's block, or empty for asymmetric_stock
	acquisition  string // the acquisition trait's block, or empty for steady_rate at perMonth
	reputation   string // the customers.reputation block, or empty to leave it out
	signals      string // the signals trait's block, or empty to leave it out
	churn        string // the churn trait's block
	objectives   string // the objectives list's items
	events       string // the events list's items, or empty
	actions      string // availability.actions' items, or empty for restart, resize
	sizes        string // availability.sizes, or empty for {app: [vm-1, vm-2], db: [db-1]}
}

func defaults() spec {
	return spec{
		start: "2027-01-04T00:00:00Z", end: "2027-02-15T00:00:00Z",
		activity:  strings.TrimSuffix(strings.Repeat("1,", 24), ","),
		customers: 10, rate: "0.5", cpuMS: "40",
		cash: "800.00", overdraft: "0.00", expense: "40.00", perMonth: "4", churn: "{model: linear_hazard}",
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
	payroll := ""
	if s.payroll != "" {
		payroll = fmt.Sprintf("    - {id: salaries, label: \"Salaries\", amount: %q, due: last_working_day}\n", s.payroll)
	}
	billing := ""
	if s.billing != "" {
		billing = "      billing: " + s.billing + "\n"
	}
	if s.signals != "" {
		billing += "      signals: " + s.signals + "\n"
	}
	if s.reputation != "" {
		billing += "  reputation: " + s.reputation + "\n"
	}
	satisfaction := "{model: asymmetric_stock}"
	if s.satisfaction != "" {
		satisfaction = s.satisfaction
	}
	acquisition := "{model: steady_rate, per_month: " + s.perMonth + "}"
	if s.acquisition != "" {
		acquisition = s.acquisition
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
      satisfaction: %s
      churn: %s
      acquisition: %s
%seconomy:
  starting_cash: %q
  overdraft: %q
  recurring_expenses:
    - {id: tools, label: "Tools", amount: %q}
%savailability:
  actions: [%s]
  sizes: %s
objectives:
%s%s`, s.start, s.end, params, s.customers, s.activity, s.activity, s.rate, s.cpuMS, satisfaction, s.churn, acquisition,
		billing, s.cash, s.overdraft, s.expense, payroll, cmp.Or(s.actions, "restart, resize"),
		cmp.Or(s.sizes, "{app: [vm-1, vm-2], db: [db-1]}"), s.objectives, events)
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
	stop, err := g.Step(n, false)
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
		{kind: entryAction, seq: 1},
		{kind: entryEvent, seq: 2},
		{kind: entryCompletion, seq: 1, gen: 3},
		{kind: entryAction, seq: 0},
		{kind: entryBilling},
		{kind: entryEvent, seq: 0},
		{kind: entryCompletion, seq: 0, gen: 7},
		{kind: entryCompletion, seq: 1, gen: 2},
	}
	want := []entry{
		{kind: entryBilling},
		{kind: entryCompletion, seq: 0, gen: 7},
		{kind: entryCompletion, seq: 1, gen: 2},
		{kind: entryCompletion, seq: 1, gen: 3},
		{kind: entryEvent, seq: 0},
		{kind: entryEvent, seq: 2},
		{kind: entryAction, seq: 0},
		{kind: entryAction, seq: 1},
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
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_tick_is_one_game_second]]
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
		"tick": func(g *Game) func() { g.tick++; return func() { g.tick-- } },
		"backlog": func(g *Game) func() {
			g.forceBoxBacklog(0, g.fleet.Backlog(0)+0.5)
			return func() { g.forceBoxBacklog(0, g.fleet.Backlog(0)-0.5) }
		},
		"billed size": func(g *Game) func() {
			g.forceBoxBilled(0, "vm-2")
			return func() { g.forceBoxBilled(0, "vm-1") }
		},
		"customers": func(g *Game) func() {
			seg := market.SeamOf(&g.market).Seg(0)
			seg.ForceCustomers(seg.State().Customers + 1)
			return func() { seg.ForceCustomers(seg.State().Customers - 1) }
		},
		"bad minutes": func(g *Game) func() {
			market.SeamOf(&g.market).Seg(0).ForceBadMinutes(1)
			return func() { market.SeamOf(&g.market).Seg(0).ForceBadMinutes(0) }
		},
		"minute E": func(g *Game) func() {
			j := market.SeamOf(&g.market).Seg(0).Journey(0)
			e := j.E()
			j.ForceE(e + 1)
			return func() { j.ForceE(e) }
		},
		"next billing": func(g *Game) func() {
			g.forceNextBilling(g.books.NextBilling() + 1)
			return func() { g.forceNextBilling(g.books.NextBilling() - 1) }
		},
		"reading": func(g *Game) func() {
			old := g.fleet.Readings(1)[1]
			g.forceBoxReading(1, 1, registry.Reading{Value: old.Value + 3, Data: true})
			return func() { g.forceBoxReading(1, 1, old) }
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
	market.SeamOf(&g.market).Seg(0).ForceSatisfaction(nan())
	_, err := g.Step(100, false)
	var nf *detmath.NonFiniteError
	if !errors.As(err, &nf) {
		t.Fatalf("Step = %v, want a *detmath.NonFiniteError", err)
	}
	if nf.Tick != 59 || nf.Layer != "minute" {
		t.Errorf("the error names tick %d, layer %s; want 59, minute", nf.Tick, nf.Layer)
	}
	if _, again := g.Step(1, false); again != err {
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
	if g.books.NextBilling() != 86400 {
		t.Fatalf("the first billing is at tick %d, want 86400", g.books.NextBilling())
	}
	step(t, g, 86400)
	if n := g.books.Ledger().Journal().Len(); n != 0 {
		t.Fatalf("%d entries before the 1st", n)
	}
	step(t, g, 1)
	entries := g.books.Ledger().Journal().Entries(0)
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
	if g.books.NextBilling() != g.books.Ledger().NextBilling(86400) {
		t.Errorf("the next billing is at %d", g.books.NextBilling())
	}
	if u := g.books.Ledger().Meters().Usage(0); len(u) != 1 || u[0].Seconds != 1 {
		t.Errorf("the meters after the billing tick: %+v, want 1 second", u)
	}
}

// LedgerEntries reads the journal from a tick on: the entries booked at or
// after it, a copy.
//
// @test-link [[api_game_reads]]
func TestLedgerEntriesSince(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-31T00:00:00Z", "2027-02-02T00:00:00Z"
	g := newGame(t, s, Options{})
	if got := g.LedgerEntries(0); len(got) != 0 {
		t.Fatalf("entries before any booking: %+v", got)
	}
	step(t, g, 86401)
	all := g.books.Ledger().Journal().Entries(0)
	for _, c := range []struct {
		since int64
		want  int
	}{{0, len(all)}, {86400, len(all)}, {86401, 0}, {-5, len(all)}} {
		got := g.LedgerEntries(c.since)
		if len(got) != c.want {
			t.Errorf("LedgerEntries(%d) gives %d entries, want %d", c.since, len(got), c.want)
		}
	}
	got := g.LedgerEntries(0)
	got[0].Amount = 1
	if g.books.Ledger().Journal().Entries(0)[0].Amount == 1 {
		t.Error("LedgerEntries shares the journal's entries")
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
		for j := range g.schedule.events {
			if g.schedule.events[j].tick != all.schedule.events[j].tick {
				t.Errorf("case %d: event %d drawn at %d, %d with every event", i, j, g.schedule.events[j].tick, all.schedule.events[j].tick)
			}
			if left := slices.Contains(without, j); left != (g.schedule.events[j].outcome == EventLeftOut) {
				t.Errorf("case %d: event %d outcome %v", i, j, g.schedule.events[j].outcome)
			}
		}
	}
	if want := int64(8*86400 + 2*3600); all.schedule.events[0].tick != want {
		t.Errorf("the fixed event's tick = %d, want %d", all.schedule.events[0].tick, want)
	}
	lo, hi := int64(16*86400+9*3600), int64(16*86400+14*3600)
	if tk := all.schedule.events[1].tick; tk < lo || tk > hi {
		t.Errorf("the windowed event's tick %d is outside [%d, %d]", tk, lo, hi)
	}
	sc, set := load(t, s)
	if _, err := New(sc, set, Options{Without: []int{3}}); err == nil {
		t.Error("Without an event index past the last was accepted")
	}
}

// --- 11b: box states, actions and events, sensors, checks, result, notices.

func ledgerUsage(size string, seconds int64) ledger.SizeSeconds {
	return ledger.SizeSeconds{Size: size, Seconds: seconds}
}

const (
	app = 0 // the server box's index
	db  = 1 // the database's
)

func restart(box string) Action {
	return Action{Kind: "restart", Target: box, Params: registry.Block{}}
}

func resize(box, size string) Action {
	return Action{Kind: "resize", Target: box, Params: registry.Block{"size": {Type: registry.Identifier, Text: size}}}
}

// crashAt is an events item crashing box at instant, with recovery auto
// after recoverAfter, or manual when it is empty.
func crashAt(id, box, instant, recoverAfter string) string {
	params := "{recovery: manual}"
	if recoverAfter != "" {
		params = fmt.Sprintf("{recovery: auto, recover_after: %q}", recoverAfter)
	}
	return fmt.Sprintf("  - {id: %s, kind: crash, target: %s, timing: {at: %q}, params: %s, expect: felt}\n", id, box, instant, params)
}

// boxNotices are the notices taken that are about boxes or actions:
// everything but the customers' and game_started.
func boxNotices(g *Game) []Notice {
	var out []Notice
	for _, n := range g.TakeNotices() {
		switch n.Kind {
		case NoticeCustomersLost, NoticeCustomersWon, NoticeGameStarted:
		default:
			out = append(out, n)
		}
	}
	return out
}

func wantBox(t *testing.T, g *Game, i int, state registry.BoxState, size string) {
	t.Helper()
	fl := &g.fleet
	if fl.State(i) != state || fl.Size(i) != size {
		t.Fatalf("tick %d: box %s is %v at %s, want %v at %s", g.Tick(), fl.ID(i), fl.State(i), fl.Size(i), state, size)
	}
	if state != registry.BoxUp && fl.Backlog(i) != 0 {
		t.Fatalf("tick %d: box %s is %v with a backlog of %v", g.Tick(), fl.ID(i), state, fl.Backlog(i))
	}
}

// stepTo steps the game to tick n.
func stepTo(t *testing.T, g *Game, n int64) {
	t.Helper()
	if n < g.Tick() {
		t.Fatalf("stepTo(%d) from tick %d", n, g.Tick())
	}
	step(t, g, n-g.Tick())
}

// The crash at 00:10 (tick 600) of a game starting at 00:00.
const crashTick = 600

func crashGame(t *testing.T, recoverAfter string) *Game {
	t.Helper()
	s := defaults()
	s.events = crashAt("c", "app", "2027-01-04T00:10:00Z", recoverAfter)
	return newGame(t, s, Options{})
}

// @test-link [[req_box_states]]
// @test-link [[rule_box_changes_unannounced]]
func TestCrashAndAutoRecovery(t *testing.T) {
	g := crashGame(t, "25m")
	stepTo(t, g, crashTick)
	wantBox(t, g, app, registry.BoxUp, "vm-1")
	step(t, g, 1) // the crash's tick
	wantBox(t, g, app, registry.BoxDown, "vm-1")
	if ev := g.Events()[0]; ev.Tick != crashTick || ev.Outcome != EventFiredWithEffect {
		t.Errorf("Events()[0] = %+v, want fired with effect at %d", ev, crashTick)
	}
	stepTo(t, g, crashTick+1500) // up exactly 25 minutes after the crash
	wantBox(t, g, app, registry.BoxDown, "vm-1")
	step(t, g, 1)
	wantBox(t, g, app, registry.BoxUp, "vm-1")
	if n := boxNotices(g); len(n) != 0 {
		t.Errorf("a crash and an auto-recovery emitted %v", n)
	}
}

// @test-link [[req_box_states]]
// @test-link [[rule_player_action_replaces_pending_recovery]]
// @test-link [[api_entry_state_access]]
func TestRestartDuringAutoRecoveryWait(t *testing.T) {
	g := crashGame(t, "25m")
	stepTo(t, g, crashTick+60)
	g.Queue(restart("app"))
	step(t, g, 1)
	wantBox(t, g, app, registry.BoxRestarting, "vm-1")
	boot := clk.Seconds(g.fleet.BootTime(app))
	stepTo(t, g, crashTick+60+boot)
	wantBox(t, g, app, registry.BoxRestarting, "vm-1")
	step(t, g, 1)
	wantBox(t, g, app, registry.BoxUp, "vm-1")
	gen := g.fleet.Gen(app)
	stepTo(t, g, crashTick+1500+10) // past the stale recovery
	if g.fleet.Gen(app) != gen || g.fleet.State(app) != registry.BoxUp {
		t.Errorf("the stale auto-recovery changed the box: generation %d → %d", gen, g.fleet.Gen(app))
	}
	n := boxNotices(g)
	if len(n) != 2 || n[0].Kind != NoticeActionStarted || n[1].Kind != NoticeActionCompleted ||
		n[0].Tick != crashTick+60 || n[1].Tick != crashTick+60+boot {
		t.Fatalf("notices = %+v, want action_started at %d and action_completed at %d", n, crashTick+60, crashTick+60+boot)
	}
	upAt := g.clock.Instant(crashTick + 60 + boot).Format("2006-01-02T15:04:05Z")
	if want := []Field{{Name: "kind", Value: "restart"}, {Name: "target", Value: "app"}, {Name: "up_at", Value: upAt}}; !slices.Equal(n[0].Fields, want) {
		t.Errorf("action_started fields = %v, want %v", n[0].Fields, want)
	}
	if want := []Field{{Name: "kind", Value: "restart"}, {Name: "target", Value: "app"}}; !slices.Equal(n[1].Fields, want) {
		t.Errorf("action_completed fields = %v, want %v", n[1].Fields, want)
	}
}

// @test-link [[req_box_states]]
func TestManualCrashThenResize(t *testing.T) {
	g := crashGame(t, "")
	stepTo(t, g, crashTick+3600)
	wantBox(t, g, app, registry.BoxDown, "vm-1")
	if g.fleet.Pending(app) != -1 {
		t.Fatalf("a manual crash scheduled a return at %d", g.fleet.Pending(app))
	}
	g.Queue(resize("app", "vm-2"))
	step(t, g, 1)
	wantBox(t, g, app, registry.BoxResizing, "vm-1")
	if g.fleet.BilledSize(app) != "vm-2" || !g.OwnActionInProgress(app) {
		t.Fatalf("a resizing box billed at %s, own action %v", g.fleet.BilledSize(app), g.OwnActionInProgress(app))
	}
	stepTo(t, g, crashTick+3600+clk.Seconds(g.fleet.BootTime(app))+1)
	wantBox(t, g, app, registry.BoxUp, "vm-2")
	if g.OwnActionInProgress(app) {
		t.Error("the resize is still in progress once the box is up")
	}
	n := boxNotices(g)
	if len(n) != 2 || n[0].Fields[2] != (Field{Name: "size", Value: "vm-2"}) || n[1].Fields[0] != (Field{Name: "kind", Value: "resize"}) {
		t.Fatalf("notices = %+v", n)
	}
}

// @test-link [[req_box_states]]
// @test-link [[rule_action_stamped_with_current_tick]]
// @test-link [[rule_tick_processing_order]]
func TestActionAppliesInItsTicksQueuePhase(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	stepTo(t, g, 100)
	g.Queue(restart("app"))
	if g.fleet.State(app) != registry.BoxUp {
		t.Fatal("Queue applied the action before its tick")
	}
	var flowSaw registry.BoxState
	g.hook = func(l Layer, begin bool) {
		if l == LayerFlow && begin {
			flowSaw = g.fleet.State(app)
		}
	}
	step(t, g, 1)
	g.hook = nil
	if flowSaw != registry.BoxRestarting {
		t.Errorf("tick 100's flow saw the box %v, want restarting", flowSaw)
	}
	boot := clk.Seconds(g.fleet.BootTime(app))
	if g.fleet.Pending(app) != 100+boot {
		t.Errorf("the restart completes at %d, want %d", g.fleet.Pending(app), 100+boot)
	}
	stepTo(t, g, 100+boot)
	wantBox(t, g, app, registry.BoxRestarting, "vm-1")
	step(t, g, 1)
	wantBox(t, g, app, registry.BoxUp, "vm-1")
	if n := boxNotices(g); len(n) != 2 || n[0].Tick != 100 {
		t.Fatalf("notices = %+v", n)
	}
}

// overloaded is a game whose server is driven past its capacity: 100
// requests a second against 25 it can serve.
func overloaded(memPerInflight string) spec {
	s := defaults()
	s.customers, s.rate = 200, "0.5"
	s.serverParams = fmt.Sprintf("{base_mem_mb: 1024, mem_per_inflight_mb: %s, max_queue: 100000}", memPerInflight)
	return s
}

// @test-link [[rule_saturation_builds_backlog_then_rejects]]
func TestSaturatedBacklogCarriedAcrossTicks(t *testing.T) {
	g := newGame(t, overloaded("0"), Options{})
	var prev float64
	for k := 1; k <= 10; k++ {
		step(t, g, 1)
		q := g.fleet.Backlog(app)
		if want := 75 * float64(k); q != want {
			t.Fatalf("after %d ticks the backlog is %v, want %v (carried, not reset)", k, q, want)
		}
		if q <= prev {
			t.Fatalf("the backlog did not grow: %v then %v", prev, q)
		}
		prev = q
	}
}

// oomGame steps an overloaded game with memory per request until the
// server runs out of memory, and returns the tick it did.
func oomGame(t *testing.T) (*Game, int64) {
	t.Helper()
	g := newGame(t, overloaded("1"), Options{})
	for g.Tick() < 600 {
		step(t, g, 1)
		if g.fleet.State(app) != registry.BoxUp {
			return g, g.Tick() - 1
		}
	}
	t.Fatal("the server never ran out of memory")
	return nil, 0
}

// @test-link [[rule_out_of_memory_kill]]
// @test-link [[req_box_states]]
// @test-link [[rule_box_changes_unannounced]]
func TestOutOfMemoryRestart(t *testing.T) {
	g, k := oomGame(t)
	o := g.traffic.Outputs()[0].Boxes[0]
	if !o.OOM || o.Mem <= o.RAM {
		t.Fatalf("tick %d: memory %v of %v, OOM %v", k, o.Mem, o.RAM, o.OOM)
	}
	// Killed at the end of tick k's flow: restarting from tick k + 1.
	wantBox(t, g, app, registry.BoxRestarting, "vm-1")
	boot := clk.Seconds(g.fleet.BootTime(app))
	if g.fleet.Pending(app) != k+1+boot || g.OwnActionInProgress(app) {
		t.Fatalf("pending %d, own %v; want %d, false", g.fleet.Pending(app), g.OwnActionInProgress(app), k+1+boot)
	}
	stepTo(t, g, k+1+boot)
	wantBox(t, g, app, registry.BoxRestarting, "vm-1")
	step(t, g, 1)
	if g.fleet.State(app) != registry.BoxUp || g.traffic.Outputs()[0].Boxes[0].Backlog > 75 {
		t.Fatalf("after the boot time: %v with a backlog of %v, want up and empty", g.fleet.State(app), g.traffic.Outputs()[0].Boxes[0].Backlog)
	}
	if n := boxNotices(g); len(n) != 0 {
		t.Errorf("an out-of-memory restart emitted %v", n)
	}
}

// @test-link [[rule_player_action_replaces_pending_recovery]]
// @test-link [[req_box_states]]
func TestPlayerActionDuringOutOfMemoryRestart(t *testing.T) {
	for _, a := range []Action{restart("app"), resize("app", "vm-2")} {
		t.Run(a.Kind, func(t *testing.T) {
			g, k := oomGame(t)
			oomDone := g.fleet.Pending(app)
			stepTo(t, g, k+10)
			g.Queue(a)
			step(t, g, 1)
			boot := clk.Seconds(g.fleet.BootTime(app))
			if g.fleet.Pending(app) != k+10+boot || !g.OwnActionInProgress(app) {
				t.Fatalf("pending %d, own %v; want %d, true", g.fleet.Pending(app), g.OwnActionInProgress(app), k+10+boot)
			}
			stepTo(t, g, oomDone+1)
			if g.fleet.State(app) == registry.BoxUp {
				t.Fatal("the replaced out-of-memory restart brought the box up")
			}
			stepTo(t, g, k+10+boot+1)
			size := "vm-1"
			if a.Kind == "resize" {
				size = "vm-2"
			}
			if g.fleet.Size(app) != size || g.OwnActionInProgress(app) {
				t.Fatalf("the box is at %s, own %v, after the player's %s", g.fleet.Size(app), g.OwnActionInProgress(app), a.Kind)
			}
		})
	}
}

// @test-link [[req_box_states]]
// @test-link [[module_simulation]]
func TestCrashOnABoxNotUpHasNoEffect(t *testing.T) {
	s := defaults()
	s.events = crashAt("a", "app", "2027-01-04T00:10:00Z", "") + crashAt("b", "app", "2027-01-04T00:20:00Z", "1h")
	g := newGame(t, s, Options{})
	stepTo(t, g, 1300)
	ev := g.Events()
	if ev[0].Outcome != EventFiredWithEffect || ev[1].Outcome != EventFiredWithoutEffect || ev[1].Tick != 1200 {
		t.Fatalf("Events() = %+v", ev)
	}
	if g.fleet.Pending(app) != -1 {
		t.Error("the crash without effect scheduled a recovery")
	}
}

// @test-link [[module_simulation]]
func TestLeftOutEventNeverFires(t *testing.T) {
	s := defaults()
	s.events = crashAt("a", "app", "2027-01-04T00:10:00Z", "") + crashAt("b", "db", "2027-01-04T00:10:00Z", "")
	g := newGame(t, s, Options{Without: []int{0}})
	stepTo(t, g, 700)
	ev := g.Events()
	if ev[0].Outcome != EventLeftOut || ev[1].Outcome != EventFiredWithEffect || ev[0].Tick != 600 || ev[1].Tick != 600 {
		t.Fatalf("Events() = %+v", ev)
	}
	wantBox(t, g, app, registry.BoxUp, "vm-1")
	wantBox(t, g, db, registry.BoxDown, "db-1")
	if ev[0].ID != "a" || ev[0].Kind != "crash" || ev[0].Target != "app" {
		t.Errorf("Events()[0] = %+v", ev[0])
	}
}

// @test-link [[rule_host_metrics_basic_sensor]]
// @test-link [[rule_slow_layers_read_minute_integrals]]
func TestSensorReadingsAtMinuteEnds(t *testing.T) {
	s := defaults()
	// app down for the whole minute 120 … 179, db for half of 240 … 299.
	s.events = crashAt("a", "app", "2027-01-04T00:02:00Z", "1m") + crashAt("b", "db", "2027-01-04T00:04:30Z", "")
	g := newGame(t, s, Options{})
	if r := g.Readings(app); len(r) != 2 || r[0].Data || r[1].Data {
		t.Fatalf("readings before the first minute: %v, want no data", r)
	}
	step(t, g, 60)
	first := g.Readings(app)
	if !first[0].Data || !first[1].Data {
		t.Fatalf("readings after the first minute: %v", first)
	}
	for g.Tick() < 119 {
		step(t, g, 1)
		if r := g.Readings(app); !slices.Equal(r, first) {
			t.Fatalf("tick %d: readings changed mid-minute: %v → %v", g.Tick()-1, first, r)
		}
	}
	stepTo(t, g, 180)
	if r := g.Readings(app); r[0].Data || r[1].Data {
		t.Errorf("app was never up in minute 120 … 179, yet reads %v", r)
	}
	stepTo(t, g, 240)
	if r := g.Readings(app); !r[0].Data {
		t.Errorf("app up again reads %v", r)
	}
	stepTo(t, g, 300)
	if r := g.Readings(db); !r[0].Data || !r[1].Data {
		t.Errorf("db up for half of minute 240 … 299 reads %v, want the mean over its up ticks", r)
	}
	stepTo(t, g, 360)
	if r := g.Readings(db); r[0].Data || r[1].Data {
		t.Errorf("db down for all of minute 300 … 359 reads %v, want no data", r)
	}
	if obs := g.SensorObservables(); len(obs) != 1 || obs[0].Sensor != "host_metrics_basic" || !slices.Equal(obs[0].Observables, []string{"cpu", "mem"}) {
		t.Errorf("SensorObservables() = %+v", obs)
	}
}

// @test-link [[rule_box_billed_in_every_state]]
// @test-link [[api_entry_state_access]]
func TestBilledWhileDownAndWhileResizing(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-02-01T00:00:00Z", "2027-03-02T00:00:00Z"
	s.cash = "100000.00"
	s.events = crashAt("dbdown", "db", "2027-02-01T00:00:00Z", "")
	g := newGame(t, s, Options{})
	const resizeAt = 1000
	stepTo(t, g, resizeAt)
	g.Queue(resize("app", "vm-2"))
	step(t, g, 1)
	if u := g.books.Ledger().Meters().Usage(app); len(u) != 2 || u[0] != (ledgerUsage("vm-1", resizeAt)) || u[1] != ledgerUsage("vm-2", 1) {
		t.Fatalf("app's meters on the resize's first tick: %+v", u)
	}
	const month = 28 * 86400
	if g.books.NextBilling() != month {
		t.Fatalf("the billing is at %d, want %d", g.books.NextBilling(), month)
	}
	stepTo(t, g, month)
	if u := g.books.Ledger().Meters().Usage(db); len(u) != 1 || u[0] != ledgerUsage("db-1", month) {
		t.Fatalf("db, down all month, metered %+v", u)
	}
	if u := g.books.Ledger().Meters().Usage(app); u[0].Seconds+u[1].Seconds != month {
		t.Fatalf("app metered %+v, not every tick of the month", u)
	}
	from := g.books.Ledger().Journal().Len()
	step(t, g, 1)
	var charges []int64
	for _, e := range g.books.Ledger().Journal().Entries(from) {
		if e.Kind == "hosting_charge" {
			charges = append(charges, -int64(e.Amount))
		}
	}
	wantApp := int64(money.Prorate(15_000_000, resizeAt, month) + money.Prorate(30_000_000, month-resizeAt, month))
	if len(charges) != 2 || charges[0] != wantApp || charges[1] != 25_000_000 {
		t.Fatalf("hosting charges = %v, want [%d 25000000]", charges, wantApp)
	}
}

// @test-link [[req_deterministic_simulation]]
// @test-link [[module_simulation]]
func TestSeededRunsAreRepeatableAndConserve(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-31T00:00:00Z", "2027-02-03T00:00:00Z"
	s.events = `  - {id: w1, kind: crash, target: app, timing: {window: {from: "2027-01-31T08:00:00Z", to: "2027-01-31T20:00:00Z"}}, params: {recovery: auto, recover_after: "40m"}, expect: felt}
  - {id: w2, kind: crash, target: db, timing: {window: {from: "2027-02-01T08:00:00Z", to: "2027-02-01T20:00:00Z"}}, params: {recovery: manual}, expect: felt}
`
	run := func(seed int64) (string, []Checkpoint, []Notice) {
		sc, set := load(t, s)
		sc.Seed = seed
		g, err := New(sc, set, Options{})
		if err != nil {
			t.Fatal(err)
		}
		var notices []Notice
		for !g.Ended() {
			if g.Tick() == 86400+30000 {
				g.Queue(restart("db"))
			}
			step(t, g, 1800)
			notices = append(notices, g.TakeNotices()...)
			var sum int64
			for _, e := range g.books.Ledger().Journal().Entries(0) {
				sum += int64(e.Amount)
			}
			if got := int64(g.Balance()); got != int64(g.books.Ledger().Journal().StartingCash())+sum {
				t.Fatalf("seed %d, tick %d: balance %d is not the starting cash plus the entries", seed, g.Tick(), got)
			}
			seg := market.SeamOf(&g.market).Seg(0)
			if seg.State().Customers < 0 || seg.State().Customers != 10+seg.State().Won-seg.State().LostUnhappy-seg.State().LostOther {
				t.Fatalf("seed %d, tick %d: %d customers, %+v", seed, g.Tick(), seg.State().Customers, seg.State())
			}
		}
		return g.Hash(), g.Checkpoints(), notices
	}
	for _, seed := range []int64{1, 4242, 1 << 40} {
		h1, c1, n1 := run(seed)
		h2, c2, n2 := run(seed)
		if h1 != h2 || !slices.Equal(c1, c2) || len(c1) != 3 {
			t.Fatalf("seed %d: two runs differ: %s %v / %s %v", seed, h1, c1, h2, c2)
		}
		if fmt.Sprint(n1) != fmt.Sprint(n2) {
			t.Fatalf("seed %d: two runs emit different notices", seed)
		}
	}
}

// @test-link [[rule_failures_on_one_tick_ordered]]
// @test-link [[rule_bankruptcy_below_overdraft]]
// @test-link [[rule_end_of_game_result]]
// @test-link [[rule_objective_status]]
func TestSeveralFailuresOnOneTick(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-31T00:00:00Z", "2027-02-05T00:00:00Z"
	s.cash, s.expense = "10.00", "600.00"
	s.objectives = "  - {kind: survive}\n  - {kind: customer_count, params: {at_least: 1}}\n  - {kind: keep_cash_above, params: {amount: \"5.00\"}}\n"
	g := newGame(t, s, Options{})
	if _, ok := g.Result(); ok {
		t.Fatal("a result before the end")
	}
	stop := step(t, g, 10*86400)
	if stop.Reason != StopEnded || g.Tick() != 86401 {
		t.Fatalf("Step = %+v, at tick %d; want ended at 86401", stop, g.Tick())
	}
	r, ok := g.Result()
	if !ok {
		t.Fatal("no result once ended")
	}
	if want := []Failure{{Bankrupt: true}, {Objective: 0}, {Objective: 2}}; !slices.Equal(r.Failures, want) {
		t.Errorf("failures = %v, want %v", r.Failures, want)
	}
	if r.Outcome != OutcomeLost || r.Reason != "bankrupt" {
		t.Errorf("outcome %s, reason %s", r.Outcome, r.Reason)
	}
	wantStatus := []ObjectiveStatus{ObjectiveFailed, ObjectiveUnresolved, ObjectiveFailed}
	for i, o := range r.Objectives {
		if o.Status != wantStatus[i] || o.Index != i {
			t.Errorf("objective %d: %+v, want %v", i, o, wantStatus[i])
		}
	}
	if !r.End.Equal(g.clock.Instant(86401)) || r.Cash != g.Balance() || r.Cash >= 0 || r.LowestBalance != r.Cash {
		t.Errorf("end %s, cash %d, lowest %d", r.End, r.Cash, r.LowestBalance)
	}
	if r.Unbilled <= 0 {
		t.Errorf("unbilled %d after a tick of February", r.Unbilled)
	}
	sg := r.Segments[0]
	if sg.ID != "bakeries" || sg.CustomersStart != 10 || sg.MRRStart != 490_000_000 ||
		sg.MRREnd != money.Amount(sg.CustomersEnd)*49_000_000 || sg.CustomersEnd != 10+sg.Won-sg.LostUnhappy-sg.LostOther {
		t.Errorf("segment result %+v", sg)
	}
	if o := r.Omniscient.Segments[0]; o.ID != "bakeries" || o.Satisfaction <= 0 {
		t.Errorf("omniscient %+v", o)
	}
	var kinds []string
	for _, n := range g.TakeNotices() {
		if n.Tick == 86400 {
			kinds = append(kinds, string(n.Kind)+":"+n.Severity.String())
		}
	}
	if want := []string{"billing:info", "objective_failed:critical", "objective_failed:critical", "game_ended:critical"}; !slices.Equal(kinds, want) {
		t.Errorf("tick 86400's notices = %v, want %v", kinds, want)
	}
	if h := g.Hash(); !strings.HasPrefix(h, "sha256:") {
		t.Error(h)
	}
}

// @test-link [[req_winning_and_losing]]
// @test-link [[rule_objective_status]]
func TestWonAtTheEnd(t *testing.T) {
	s := defaults()
	s.end = "2027-01-04T02:00:00Z"
	s.objectives = "  - {kind: survive}\n  - {kind: customer_count, params: {at_least: 1, on: \"2027-01-04T01:00:00Z\"}}\n" +
		"  - {kind: keep_cash_above, params: {amount: \"0.00\"}}\n  - {kind: customer_count, params: {at_least: 1, on: \"2027-01-04T00:00:00Z\"}}\n"
	g := newGame(t, s, Options{})
	step(t, g, 1)
	met := g.TakeNotices()[1:]
	if len(met) != 1 || met[0].Kind != NoticeObjectiveMet || met[0].Tick != 0 || met[0].Fields[0].Value != "3" {
		t.Fatalf("an objective dated at the start: notices %+v, want objective_met at tick 0", met)
	}
	stop := step(t, g, 10000)
	if stop.Reason != StopEnded || g.Tick() != 7200 {
		t.Fatalf("Step = %+v at %d", stop, g.Tick())
	}
	r, _ := g.Result()
	if r.Outcome != OutcomeWon || r.Reason != ReasonEnd || len(r.Failures) != 0 {
		t.Errorf("result %+v", r)
	}
	for _, o := range r.Objectives {
		if o.Status != ObjectiveMet {
			t.Errorf("objective %+v not met", o)
		}
	}
	var got []string
	for _, n := range g.TakeNotices() {
		if n.Kind != NoticeCustomersLost && n.Kind != NoticeCustomersWon {
			got = append(got, fmt.Sprintf("%s@%d:%s", n.Kind, n.Tick, n.Severity))
		}
	}
	if want := []string{"objective_met@3599:info", "game_ended@7199:info"}; !slices.Equal(got, want) {
		t.Errorf("notices = %v, want %v", got, want)
	}
}

// Each notice kind of MS §11.7 at its moment, with its severity.
//
// @test-link [[rule_notice_kinds]]
// @test-link [[entity_notice]]
// @test-link [[rule_churn_counted_by_cause]]
func TestEachNoticeKind(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-31T23:00:00Z", "2027-02-01T01:00:00Z"
	s.customers, s.rate, s.perMonth = 10000, "0.001", "10000"
	s.churn = "{model: linear_hazard, base_per_month: 0.5}"
	s.objectives = "  - {kind: survive}\n  - {kind: customer_count, params: {at_least: 1, on: \"2027-01-31T23:30:00Z\"}}\n" +
		"  - {kind: customer_count, params: {at_least: 100000000}}\n"
	g := newGame(t, s, Options{})
	stepTo(t, g, 100)
	g.Queue(restart("app"))
	step(t, g, 100000)
	severity := map[NoticeKind]Severity{}
	first := map[NoticeKind]Notice{}
	for _, n := range g.TakeNotices() {
		if s, ok := severity[n.Kind]; ok && s != n.Severity {
			t.Errorf("%s emitted as %v and %v", n.Kind, s, n.Severity)
		}
		severity[n.Kind] = n.Severity
		if _, ok := first[n.Kind]; !ok {
			first[n.Kind] = n
		}
		switch n.Kind {
		case NoticeCustomersLost:
			un, _ := strconv.Atoi(n.Fields[1].Value)
			ot, _ := strconv.Atoi(n.Fields[2].Value)
			if !strings.HasPrefix(n.Text, market.CustomersText(int64(un+ot))+" cancelled their subscription: ") || (n.Tick+1)%60 != 0 {
				t.Errorf("customers_lost %+v", n)
			}
		case NoticeCustomersWon:
			if (n.Tick+1)%60 != 0 {
				t.Errorf("customers_won mid-minute: %+v", n)
			}
		}
	}
	boot := clk.Seconds(g.fleet.BootTime(app))
	want := []struct {
		kind NoticeKind
		sev  Severity
		tick int64
	}{
		{NoticeGameStarted, Info, 0},
		{NoticeCustomersLost, Warning, -1},
		{NoticeCustomersWon, Info, -1},
		{NoticeBilling, Info, 3600},
		{NoticeActionStarted, Info, 100},
		{NoticeActionCompleted, Info, 100 + boot},
		{NoticeObjectiveMet, Info, 1799},
		{NoticeObjectiveFailed, Critical, 7199},
		{NoticeGameEnded, Critical, 7199},
	}
	for _, w := range want {
		n, ok := first[w.kind]
		switch {
		case !ok:
			t.Errorf("no %s notice", w.kind)
		case n.Severity != w.sev || (w.tick >= 0 && n.Tick != w.tick):
			t.Errorf("%s at tick %d, %v; want tick %d, %v", w.kind, n.Tick, n.Severity, w.tick, w.sev)
		}
	}
	if f := first[NoticeGameStarted].Fields; len(f) != 1 || f[0] != (Field{Name: "briefing", Value: "You run Ledgerly."}) {
		t.Errorf("game_started fields %v", f)
	}
	if f := first[NoticeBilling].Fields; len(f) != 4 || f[0].Name != "revenue" || f[3].Name != "balance" ||
		!regexp.MustCompile(`^-?\d+\.\d{2,6}$`).MatchString(f[3].Value) {
		t.Errorf("billing fields %v", f)
	}
	if f := first[NoticeGameEnded].Fields; !slices.Equal(f, []Field{{Name: "outcome", Value: "lost"}, {Name: "reason", Value: "objective_failed:2"}}) {
		t.Errorf("game_ended fields %v", f)
	}
	if g.TakeNotices() != nil {
		t.Error("TakeNotices did not empty the outbox")
	}
}

// Notices change no hash.
//
// @test-link [[entity_notice]]
func TestNoticesAreNotState(t *testing.T) {
	a, b := newGame(t, defaults(), Options{}), newGame(t, defaults(), Options{})
	step(t, a, 600)
	step(t, b, 600)
	a.TakeNotices()
	if a.Hash() != b.Hash() {
		t.Error("taking the notices changed the hash")
	}
}

// The simulation's notice kinds are exactly the registry's.
//
// @test-link [[rule_notice_kinds]]
func TestNoticeKindsMatchTheRegistry(t *testing.T) {
	var names []NoticeKind
	for _, n := range registries(t).NoticeKinds.Names() {
		names = append(names, NoticeKind(n))
	}
	for _, k := range NoticeKinds {
		if !slices.Contains(names, k) {
			t.Errorf("the simulation emits %q, which the registry lacks", k)
		}
	}
	for _, k := range names {
		if !slices.Contains(NoticeKinds, k) {
			t.Errorf("the registry has %q, which the simulation never emits", k)
		}
	}
}

// The simulation's minute sums over a minute with a 20-second outage and
// over a minute without arrivals: the crash at 00:02:40 takes the server
// down for the last 20 ticks of minute 120 … 179.
//
// @test-link [[entity_flow_minute_integrals]]
// @test-link [[rule_slow_layers_read_minute_integrals]]
func TestTwentySecondOutageInsideAMinute(t *testing.T) {
	clean := newGame(t, defaults(), Options{})
	s := defaults()
	s.events = crashAt("a", "app", "2027-01-04T00:02:40Z", "")
	hit := newGame(t, s, Options{})
	stepTo(t, clean, 179)
	stepTo(t, hit, 179)
	if up := hit.fleet.BoxMinute(app).Up; up != 40 {
		t.Errorf("the server's ticks up in the minute: %d, want 40", up)
	}
	if up := hit.fleet.BoxMinute(db).Up; up != 59 {
		t.Errorf("the database's ticks up before the minute's last tick: %d, want 59", up)
	}
	stepTo(t, clean, 180)
	stepTo(t, hit, 180)
	c, h := market.SeamOf(&clean.market).Seg(0).Journey(0).Last(), market.SeamOf(&hit.market).Seg(0).Journey(0).Last()
	if !c.Traffic || !h.Traffic || c.E != h.E {
		t.Fatalf("minute E %v and %v; want the same offered requests", c.E, h.E)
	}
	if !(h.Apdex < c.Apdex) || !(h.ErrorRate > c.ErrorRate) {
		t.Errorf("minute Apdex %v → %v, error rate %v → %v; the outage must lower the first and raise the second",
			c.Apdex, h.Apdex, c.ErrorRate, h.ErrorRate)
	}

	quiet := defaults()
	quiet.activity = "0," + strings.TrimSuffix(strings.Repeat("1,", 23), ",")
	g := newGame(t, quiet, Options{})
	stepTo(t, g, 60)
	if j := market.SeamOf(&g.market).Seg(0).Journey(0).Last(); j.E != 0 || j.Traffic {
		t.Errorf("a minute without arrivals: E = %v, traffic %v; want 0, false", j.E, j.Traffic)
	}
}

// obsAt is the index of the observable named name, 0 when the game has none.
func obsAt(g *Game, name string) int {
	i, _ := g.Lookup(name)
	return i
}
