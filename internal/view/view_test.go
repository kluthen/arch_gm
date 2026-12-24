package view

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

const firstScenario = "../../testdata/scenarios/valid/first-server/scenario.yaml"

func registries(t *testing.T) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// noEvents, as load's last edit, empties the scenario's events.
const noEvents = "<no events>"

// load reads the first scenario, each pair of edits replacing one text that
// must be there exactly once.
func load(t *testing.T, set *registry.Set, edits ...string) *scenario.Scenario {
	t.Helper()
	data, err := os.ReadFile(firstScenario)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if len(edits)%2 == 1 && edits[len(edits)-1] == noEvents {
		at := strings.Index(text, "\nevents:\n")
		if at < 0 {
			t.Fatal("no events block")
		}
		text = text[:at] + "\nevents: []\n"
		edits = edits[:len(edits)-1]
	}
	for i := 0; i < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

func newGame(t *testing.T, sc *scenario.Scenario, set *registry.Set, opt sim.Options) *sim.Game {
	t.Helper()
	g, err := sim.New(sc, set, opt)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func step(t *testing.T, g *sim.Game, n int64) {
	t.Helper()
	if _, err := g.Step(n, false); err != nil {
		t.Fatal(err)
	}
}

func document(t *testing.T, g *sim.Game, sc *scenario.Scenario, v View) []byte {
	t.Helper()
	b, err := json.Marshal(State(g, sc, v))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// withoutAdded is JSON document doc with the members at the paths of
// added removed, each required there with its value; arrays' elements are
// named by their index.
func withoutAdded(t *testing.T, doc []byte, added map[string]string) string {
	t.Helper()
	var v any
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	for path, want := range added {
		steps := strings.Split(path, ".")
		at := v
		for _, s := range steps[:len(steps)-1] {
			switch n := at.(type) {
			case map[string]any:
				at = n[s]
			case []any:
				i, _ := strconv.Atoi(s)
				at = n[i]
			}
		}
		obj, ok := at.(map[string]any)
		last := steps[len(steps)-1]
		if !ok {
			t.Fatalf("%s: no object holds it", path)
		}
		got, err := json.Marshal(obj[last])
		if _, has := obj[last]; !has || err != nil || string(got) != withoutAdded(t, []byte(want), nil) {
			t.Errorf("%s = %s, want %s", path, got, want)
		}
		delete(obj, last)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func compact(t *testing.T, s string) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(s)); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// @test-link [[module_view]]
// @test-link [[rule_two_views]]
func TestParse(t *testing.T) {
	for name, want := range map[string]View{"": Player, "player": Player, "omniscient": Omniscient} {
		if v, err := Parse(name); err != nil || v != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", name, v, err, want)
		}
	}
	if _, err := Parse("god"); err == nil {
		t.Error(`Parse("god") accepted`)
	}
}

// @test-link [[entity_state_document]]
// @test-link [[module_view]]
// @test-link [[rule_segment_utc_offset_visible]]
func TestFirstScenarioPlayerDocumentAtTickZero(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	g := newGame(t, sc, set, sim.Options{})
	want := `{
	  "api": 1, "view": "player", "tick": 0,
	  "time": "2027-01-04T00:00:00Z", "start": "2027-01-04T00:00:00Z", "end": "2027-02-15T00:00:00Z", "status": "running",
	  "until": null, "held_by": [],
	  "scenario": {"id": "first-server", "title": "Ten customers, one server",
	    "briefing": "You run Ledgerly, invoicing for small bakeries...\n", "currency": "USD"},
	  "objectives": [
	    {"index": 0, "kind": "survive", "params": {}, "status": "pending"},
	    {"index": 1, "kind": "customer_count", "params": {"at_least": 8}, "status": "pending"}],
	  "boxes": [
	    {"id": "app", "kind": "server", "label": "App server",
	     "size": {"id": "vm-1", "vcpu": 1, "ram_mb": 2048, "disk_gb": 40, "price_per_month": "15.00"},
	     "action": null, "metrics": {"cpu": null, "mem": null}},
	    {"id": "db", "kind": "database", "label": "Database",
	     "size": {"id": "db-1", "vcpu": 1, "ram_mb": 2048, "disk_gb": 20, "price_per_month": "25.00"},
	     "action": null, "metrics": {"cpu": null, "mem": null}}],
	  "lines": [{"from": "bakeries", "to": "app"}, {"from": "app", "to": "db"}],
	  "segments": [{"id": "bakeries", "label": "Bakeries", "price_per_month": "49.00", "utc_offset": "+01:00", "customers": 10}],
	  "catalogue": {"sizes": [
	    {"id": "vm-1", "vcpu": 1, "ram_mb": 2048, "disk_gb": 40, "price_per_month": "15.00"},
	    {"id": "vm-2", "vcpu": 2, "ram_mb": 4096, "disk_gb": 80, "price_per_month": "30.00"},
	    {"id": "db-1", "vcpu": 1, "ram_mb": 2048, "disk_gb": 20, "price_per_month": "25.00"}]},
	  "customers": 10, "mrr": "490.00", "cash": "800.00", "unbilled": "0.00",
	  "costs": {"recurring_expenses": [{"id": "tools", "label": "Domain, e-mail, accounting", "amount": "40.00"}],
	    "overdraft": "0.00",
	    "boxes": [{"id": "app", "price_per_month": "15.00"}, {"id": "db", "price_per_month": "25.00"}],
	    "hosting_per_month": "40.00", "expenses_per_month": "40.00", "total_per_month": "80.00", "unbilled": "0.00"},
	  "alerts": [],
	  "result": null
	}`
	// v0.3's additions (MS v0.3 §11.1), v0.4's (MS §12.3 item 19) and
	// v0.5's (its lane, MS v0.5 §21.1), which a v0.1-shaped game's document
	// gains and nothing else: removed, the document is v0.1's.
	added := map[string]string{
		"objectives.1.of":                `10`,
		"objectives.1.floor":             `true`,
		"segments.0.customers_start":     `10`,
		"objectives.0.judged":            `"whole_game"`,
		"objectives.1.on":                `"2027-02-15T00:00:00Z"`,
		"segments.0.kind":                `"self_serve"`,
		"segments.0.active":              `true`,
		"segments.0.mrr":                 `"490.00"`,
		"segments.0.won":                 `0`,
		"segments.0.won_acquisition":     `0`,
		"segments.0.won_push":            `0`,
		"segments.0.won_offer":           `0`,
		"segments.0.lost_unhappy":        `0`,
		"segments.0.lost_other":          `0`,
		"costs.recurring_expenses.0.due": `"first_of_month"`,
		"offers":                         `[]`,
		"receivables":                    `{"total":"0.00","invoices":[]}`,
		"upcoming":                       `[{"date":"2027-02-01T00:00:00Z","kind":"subscription_revenue","subject":"bakeries","label":"Bakeries, billing day 1","amount":"490.00","estimate":true},{"date":"2027-02-01T00:00:00Z","kind":"recurring_expense","subject":"tools","label":"Domain, e-mail, accounting","amount":"-40.00","estimate":false}]`,
		"lanes": `[{"source":{"kind":"segment","id":"bakeries","label":"Bakeries"},` +
			`"route":[{"step":"app","box":"app","from":"bakeries","depth":0},{"step":"db","box":"db","from":"app","depth":1}],"monitored":false}]`,
	}
	if got := withoutAdded(t, document(t, g, sc, Player), added); got != withoutAdded(t, []byte(want), nil) {
		t.Errorf("player document at tick 0, v0.3's additions removed:\n got %s\nwant %s", got, compact(t, want))
	}

	// The omniscient document adds exactly the omniscient object.
	var player, omni map[string]json.RawMessage
	if err := json.Unmarshal(document(t, g, sc, Player), &player); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(document(t, g, sc, Omniscient), &omni); err != nil {
		t.Fatal(err)
	}
	if _, ok := omni["omniscient"]; !ok {
		t.Fatal("the omniscient document has no omniscient object")
	}
	delete(omni, "omniscient")
	if string(omni["view"]) != `"omniscient"` {
		t.Errorf("omniscient view = %s", omni["view"])
	}
	delete(omni, "view")
	delete(player, "view")
	if !reflect.DeepEqual(player, omni) {
		t.Error("the omniscient document differs from the player's beyond its omniscient object")
	}
}

// @test-link [[module_view]]
// @test-link [[entity_state_document]]
func TestOmniscientPart(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	g := newGame(t, sc, set, sim.Options{Without: []int{1}})
	step(t, g, 120)
	o := State(g, sc, Omniscient).Omniscient
	if o.Seed != 4242 || o.GMNotes != sc.GMNotes {
		t.Errorf("seed %d, gm_notes %q", o.Seed, o.GMNotes)
	}
	if len(o.Boxes) != 2 || o.Boxes[0] != (BoxStatus{ID: "app", State: "up", Size: "vm-1", BilledSize: "vm-1"}) {
		t.Errorf("boxes %+v", o.Boxes)
	}
	night := Event{ID: "night-crash", Kind: "crash", Target: "app", Expect: "unnoticed",
		Tick: 8*86400 + 2*3600, Time: "2027-01-12T02:00:00Z", Outcome: "not_fired"}
	if len(o.Events) != 2 || o.Events[0] != night || o.Events[1].Outcome != "left_out" || o.Events[1].Expect != "felt" {
		t.Errorf("events %+v", o.Events)
	}
	if o.Result != nil {
		t.Error("an omniscient result while the game runs")
	}
	// Every omniscient-only observable is there, and none of the player's.
	for _, info := range g.Observables() {
		_, ok := o.Observables[info.Name]
		if ok != (info.Grant == "") {
			t.Errorf("observable %s (grant %q) in the omniscient object: %v", info.Name, info.Grant, ok)
		}
	}
	if v := o.Observables["app.backlog"]; v == nil {
		t.Error("app.backlog has no data after two minutes")
	}
	if v := o.Observables["bakeries.satisfaction"]; v == nil {
		t.Error("bakeries.satisfaction has no data")
	}
}

// @test-link [[module_view]]
// @test-link [[entity_state_document]]
func TestParamsAsCanonicalJSON(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	canon, err := scenario.Canonical(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Objectives []struct{ Params any }
		Events     []struct{ Params any }
	}
	if err := json.Unmarshal(canon, &c); err != nil {
		t.Fatal(err)
	}
	same := func(what string, block registry.Block, want any) {
		b, err := json.Marshal(params(block))
		if err != nil {
			t.Fatal(err)
		}
		var got any
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: params %s, canonical %v", what, b, want)
		}
	}
	for i, o := range sc.Objectives {
		same("objective "+o.Kind, o.Params, c.Objectives[i].Params)
	}
	for i, e := range sc.Events {
		same("event "+e.ID, e.Params, c.Events[i].Params)
	}
	// The scalar types the first scenario's objectives and events lack.
	for _, tc := range []struct {
		v    registry.Value
		want any
	}{
		{registry.Value{Type: registry.Money, Money: 12_500}, "0.0125"},
		{registry.Value{Type: registry.Money, Money: -3_500_000}, "-3.50"},
		{registry.Value{Type: registry.Decimal, Decimal: 0.5}, "0.5"},
		{registry.Value{Type: registry.UTCOffset, UTCOffset: 60}, "+01:00"},
		{registry.Value{Type: registry.Duration, Duration: 90_000_000_000}, "1m30s"},
	} {
		if got := paramValue(tc.v); got != tc.want {
			t.Errorf("%v: %v, want %v", tc.v.Type, got, tc.want)
		}
	}
}

// A figure the documents need and the player's read does not give stops the
// document: it never reads 0.
//
// @test-link [[specification_sim_figure_access]]
func TestAFigureTheDocumentNeedsMustArrive(t *testing.T) {
	set := registries(t)
	g := newGame(t, load(t, set), set, sim.Options{})
	if n := readInt(g, "customers"); n != 10 {
		t.Errorf("customers %d, want 10", n)
	}
	for name, why := range map[string]string{"app.cpu": "no reading yet", "journey.apdex": "not monitored", "app.heat": "no observable"} {
		func() {
			defer func() {
				if text, _ := recover().(string); !strings.Contains(text, why) || !strings.Contains(text, name) {
					t.Errorf("%s: %q, want a panic saying %q", name, text, why)
				}
			}()
			readInt(g, name)
		}()
	}
}

// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[rule_alert_condition_forms]]
// @test-link [[module_view]]
func TestPlayerObservables(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	g := newGame(t, sc, set, sim.Options{})
	var names []string
	for _, o := range Observables(g, Player) {
		names = append(names, o.Name)
		if o.Grant == "" {
			t.Errorf("%s has no grant", o.Name)
		}
	}
	want := []string{"customers", "bakeries.customers", "mrr", "cash", "unbilled", "app.cpu", "app.mem", "db.cpu", "db.mem", "bakeries.mrr",
		"bakeries.tickets", "social"}
	if !slices.Equal(names, want) {
		t.Errorf("player observables %v, want %v", names, want)
	}
	if got := Observables(g, Omniscient); len(got) != len(g.Observables()) {
		t.Errorf("the omniscient view holds %d observables of %d", len(got), len(g.Observables()))
	}
	// An alert condition may name an observable iff the player view has it.
	for _, o := range g.Observables() {
		_, err := g.CheckCondition(o.Name + ">=0")
		var ce *sim.ConditionError
		unknown := errors.As(err, &ce) && ce.Code == sim.CodeUnknownObservable
		if inView := slices.Contains(names, o.Name); unknown == inView {
			t.Errorf("condition on %s: %v (in the player view: %v)", o.Name, err, inView)
		}
	}
}

// hiddenPair is two games whose states differ only in what the player view
// hides.
type hiddenPair struct {
	name   string
	a, b   *sim.Game
	sa, sb *scenario.Scenario
}

// checkSameForPlayer checks that a pair gives the same player document,
// the same observables, the same actions listing and the same alert
// evaluations, and that the omniscient documents tell them apart.
func checkSameForPlayer(t *testing.T, set *registry.Set, p hiddenPair, conditions []string) {
	t.Helper()
	if da, db := document(t, p.a, p.sa, Player), document(t, p.b, p.sb, Player); !bytes.Equal(da, db) {
		t.Errorf("%s: player documents differ:\n%s\n%s", p.name, da, db)
	}
	if bytes.Equal(document(t, p.a, p.sa, Omniscient), document(t, p.b, p.sb, Omniscient)) {
		t.Errorf("%s: the omniscient documents are the same: the pair differs in nothing", p.name)
	}
	if !reflect.DeepEqual(Observables(p.a, Player), Observables(p.b, Player)) {
		t.Errorf("%s: player observables differ", p.name)
	}
	la, lb := avail.List(p.a, p.sa, set), avail.List(p.b, p.sb, set)
	if !reflect.DeepEqual(la, lb) || len(la.Actions) != 3 {
		t.Errorf("%s: listings %+v and %+v", p.name, la, lb)
	}
	for _, text := range conditions {
		ca, err := p.a.CheckCondition(text)
		if err != nil {
			t.Fatal(err)
		}
		cb, err := p.b.CheckCondition(text)
		if err != nil {
			t.Fatal(err)
		}
		if ha, hb := ca.Holds(p.a.Value(ca.Observable)), cb.Holds(p.b.Value(cb.Observable)); ha != hb {
			t.Errorf("%s: %s holds %v and %v", p.name, text, ha, hb)
		}
	}
	if !reflect.DeepEqual(p.a.Alerts(), p.b.Alerts()) {
		t.Errorf("%s: alert states differ: %v, %v", p.name, p.a.Alerts(), p.b.Alerts())
	}
}

// hiddenPairs builds pairs of games that differ only in hidden fields.
func hiddenPairs(t *testing.T, set *registry.Set) []hiddenPair {
	t.Helper()
	var pairs []hiddenPair
	rules := func(gs ...*sim.Game) {
		for _, g := range gs {
			g.QueueAlert(sim.AlertAction{Kind: sim.AlertSet, Rule: "down", Condition: "app.cpu=nodata"})
			g.QueueAlert(sim.AlertAction{Kind: sim.AlertSet, Rule: "hot", Condition: "app.cpu>80"})
		}
	}

	// The events, their ticks and outcomes: every event against none.
	sc := load(t, set)
	a, b := newGame(t, sc, set, sim.Options{}), newGame(t, sc, set, sim.Options{Without: []int{0, 1}})
	rules(a, b)
	step(t, a, 180)
	step(t, b, 180)
	pairs = append(pairs, hiddenPair{"events left out", a, b, sc, sc})

	// A box's state with the same readings: the night crash an hour apart,
	// compared the tick after the first fired, before a minute ends.
	start := `start: "2027-01-12T01:00:00Z"`
	sa := load(t, set, `start: "2027-01-04T00:00:00Z"`, start)
	sb := load(t, set, `start: "2027-01-04T00:00:00Z"`, start, `{at: "2027-01-12T02:00:00Z"}`, `{at: "2027-01-12T03:00:00Z"}`)
	a, b = newGame(t, sa, set, sim.Options{}), newGame(t, sb, set, sim.Options{})
	rules(a, b)
	step(t, a, 3601)
	step(t, b, 3601)
	if a.BoxState(0) != registry.BoxDown || b.BoxState(0) != registry.BoxUp {
		t.Fatalf("crash pair: app %v and %v", a.BoxState(0), b.BoxState(0))
	}
	pairs = append(pairs, hiddenPair{"a crash an hour apart", a, b, sa, sb})

	// The seed and the game master's notes.
	sa = load(t, set)
	sb = load(t, set, "seed: 4242", "seed: 77", "The night crash teaches", "Other notes on")
	a, b = newGame(t, sa, set, sim.Options{}), newGame(t, sb, set, sim.Options{})
	rules(a, b)
	step(t, a, 120)
	step(t, b, 120)
	pairs = append(pairs, hiddenPair{"another seed and notes", a, b, sa, sb})
	return pairs
}

// @test-link [[module_view]]
// @test-link [[rule_absent_data_is_data]]
func TestHiddenFieldsGiveTheSamePlayerView(t *testing.T) {
	set := registries(t)
	conditions := []string{"app.cpu=nodata", "app.cpu>80", "app.mem>=90", "db.cpu=nodata", "customers<9", "cash<100.00", "unbilled>0"}
	for _, p := range hiddenPairs(t, set) {
		checkSameForPlayer(t, set, p, conditions)
	}
}

// @test-link [[module_view]]
// @test-link [[entity_state_document]]
func TestOwnActionShown(t *testing.T) {
	set := registries(t)
	sc := load(t, set)
	g := newGame(t, sc, set, sim.Options{})
	step(t, g, 10)
	g.Queue(sim.Action{Kind: "resize", Target: "app", Params: registry.Block{"size": {Type: registry.Identifier, Text: "vm-2"}}})
	step(t, g, 1)
	d := State(g, sc, Player)
	a := d.Boxes[0].Action
	if a == nil || a.Kind != "resize" || a.Size == nil || a.Size.ID != "vm-2" {
		t.Fatalf("app's action %+v", a)
	}
	want := State(g, sc, Omniscient).Omniscient.Boxes[0]
	if !want.OwnAction || want.PendingTick == nil || tickInstant(sc, *want.PendingTick) != a.UpAt {
		t.Errorf("up_at %s, omniscient box %+v", a.UpAt, want)
	}
	if d.Boxes[0].Size.ID != "vm-1" || d.Boxes[1].Action != nil {
		t.Errorf("boxes %+v", d.Boxes)
	}
}

// @test-link [[rule_end_of_game_result]]
// @test-link [[entity_state_document]]
func TestResultOnceEnded(t *testing.T) {
	set := registries(t)
	sc := load(t, set, `end:   "2027-02-15T00:00:00Z"`, `end:   "2027-01-04T00:10:00Z"`, noEvents)
	g := newGame(t, sc, set, sim.Options{})
	step(t, g, 599)
	if d := State(g, sc, Omniscient); d.Result != nil || d.Omniscient.Result != nil || d.Status != "running" {
		t.Fatal("a result before the end")
	}
	step(t, g, 1)
	d := State(g, sc, Omniscient)
	if d.Status != "ended" || d.Result == nil || d.Omniscient.Result == nil {
		t.Fatalf("status %s, result %v", d.Status, d.Result)
	}
	r := d.Result
	if r.Outcome != "won" || r.Reason != "end" || len(r.Failures) != 0 || r.End != "2027-01-04T00:10:00Z" ||
		r.Cash != "800.00" || r.LowestBalance != "800.00" {
		t.Errorf("result %+v", r)
	}
	if len(r.Objectives) != 2 || r.Objectives[1] != (ObjectiveResult{Index: 1, Kind: "customer_count", Status: "met"}) {
		t.Errorf("objectives %+v", r.Objectives)
	}
	s := r.Segments[0]
	if s.ID != "bakeries" || s.CustomersStart != 10 || s.MRRStart != "490.00" || s.MRREnd != "490.00" {
		t.Errorf("segment %+v", s)
	}
	if o := d.Omniscient.Result.Segments; len(o) != 1 || o[0].ID != "bakeries" {
		t.Errorf("omniscient result %+v", o)
	}
	b, err := json.Marshal(State(g, sc, Player))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"failures":[]`)) || bytes.Contains(b, []byte("satisfaction")) {
		t.Errorf("player document %s", b)
	}
}

// The costs block: each box's monthly price at its size, the new one from
// a resize's start, the totals the sums of their lines, the unbilled
// hosting the state's; and at the next billing, the ledger charges the
// unbilled hosting and the expenses total the block gave just before it.
// A game a day before the month's end, its app server resized to vm-2 at
// noon.
//
// @test-link [[rule_player_view_costs_block]]
// @test-link [[entity_state_document]]
func TestCostsBlockMatchesTheLedger(t *testing.T) {
	set := registries(t)
	sc := load(t, set, `start: "2027-01-04T00:00:00Z"`, `start: "2027-01-31T00:00:00Z"`, noEvents)
	g := newGame(t, sc, set, sim.Options{})
	resizeAt := int64(12 * 3600)
	billing := int64(24 * 3600) // 2027-02-01T00:00:00Z
	for _, tc := range []struct {
		name           string
		to             int64 // the tick the game is stepped to
		app            string
		hosting, total string
	}{
		{"before the resize", resizeAt, "15.00", "40.00", "80.00"},
		{"resizing", resizeAt + 1, "30.00", "55.00", "95.00"},
		{"resized", resizeAt + 3600, "30.00", "55.00", "95.00"},
		{"just before the billing", billing, "30.00", "55.00", "95.00"},
	} {
		if tc.to == resizeAt+1 {
			g.Queue(sim.Action{Kind: "resize", Target: "app", Params: registry.Block{"size": {Type: registry.Identifier, Text: "vm-2"}}})
		}
		step(t, g, tc.to-g.Tick())
		c := State(g, sc, Player).Costs
		if len(c.Boxes) != 2 || c.Boxes[0] != (BoxCost{ID: "app", PricePerMonth: tc.app}) || c.Boxes[1] != (BoxCost{ID: "db", PricePerMonth: "25.00"}) {
			t.Errorf("%s: boxes %+v", tc.name, c.Boxes)
		}
		if c.HostingPerMonth != tc.hosting || c.ExpensesPerMonth != "40.00" || c.TotalPerMonth != tc.total {
			t.Errorf("%s: hosting %s, expenses %s, total %s", tc.name, c.HostingPerMonth, c.ExpensesPerMonth, c.TotalPerMonth)
		}
		if c.Unbilled != State(g, sc, Player).Unbilled {
			t.Errorf("%s: unbilled %s, the state's %s", tc.name, c.Unbilled, State(g, sc, Player).Unbilled)
		}
	}
	before := State(g, sc, Player).Costs
	step(t, g, 1)
	var hosting, expenses money.Amount
	for _, e := range g.LedgerEntries(billing) {
		switch e.Kind {
		case ledger.KindHostingCharge:
			hosting -= e.Amount
		case ledger.KindRecurringExpense:
			expenses -= e.Amount
		}
	}
	if hosting.Display() != before.Unbilled || expenses.Display() != before.ExpensesPerMonth {
		t.Errorf("billed hosting %s and expenses %s; the block before: unbilled %s, expenses %s",
			hosting.Display(), expenses.Display(), before.Unbilled, before.ExpensesPerMonth)
	}
	if hosting == 0 {
		t.Error("no hosting billed")
	}
}

// The result gives the MRR in total, the sum of the segments' MRR at the
// end.
//
// @test-link [[rule_end_of_game_result]]
func TestResultTotalMRR(t *testing.T) {
	sc := &scenario.Scenario{Customers: scenario.Customers{Segments: []scenario.Segment{{ID: "a"}, {ID: "b"}}}}
	r := playerResult(sim.Result{Segments: []sim.SegmentResult{{ID: "a", MRREnd: 49_000_000}, {ID: "b", MRREnd: 12_500_000}}},
		[]sim.SegmentStatus{{ID: "a", Active: true}, {ID: "b", Active: true}}, sc, nil)
	if r.MRR != "61.50" {
		t.Errorf("mrr %s", r.MRR)
	}
}

// The result's hardware money totals are given with a hardware block and
// absent from the JSON without one.
//
// @test-link [[rule_end_of_game_result]]
// @test-link [[rule_hardware_ledger_entry_kinds]]
func TestResultHardwareCosts(t *testing.T) {
	sc := &scenario.Scenario{}
	without, err := json.Marshal(playerResult(sim.Result{}, nil, sc, nil))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(without, []byte("hardware_costs")) {
		t.Errorf("without a hardware block: %s", without)
	}
	r := playerResult(sim.Result{Hardware: &ledger.HardwareTotals{Purchases: 360_000_000, Travel: 6_000_000, Interventions: 90_000_000, ServiceFees: 95_000_000}}, nil, sc, nil)
	want := HardwareCosts{Purchases: "360.00", Travel: "6.00", Interventions: "90.00", ServiceFees: "95.00"}
	if r.HardwareCosts == nil || *r.HardwareCosts != want {
		t.Errorf("hardware costs %+v, want %+v", r.HardwareCosts, want)
	}
}

// The closed list of notice kinds is the engine's, in its order.
//
// @test-link [[entity_notice]]
// @test-link [[rule_notice_kinds]]
func TestNoticeKindsAreTheEngines(t *testing.T) {
	var kinds []sim.NoticeKind
	for _, k := range NoticeKindsOf(registries(t)) {
		kinds = append(kinds, sim.NoticeKind(k.Kind))
	}
	if !slices.Equal(kinds, sim.NoticeKinds) {
		t.Errorf("notice kinds %v, the engine's %v", kinds, sim.NoticeKinds)
	}
}

// A customer-count objective carries of, its segment's customers at the
// start, and floor, whether it asks at most that; every segment carries its
// customers at the start, in the listing and the state. An objective judged
// over a push states its mode as push, with the push's start and the
// instant its last prospects arrive once the push is announced (in the
// omniscient view from the start), never in the listing.
//
// @test-link [[rule_customer_count_objective_is_a_floor]]
// @test-link [[rule_objective_push_prospects_lost_at_most]]
// @test-link [[rule_segment_customers_at_start_shown]]
func TestCountsAndPushMode(t *testing.T) {
	set := registries(t)
	sc := load(t, set,
		"  - {kind: customer_count, params: {at_least: 8}}\n",
		"  - {kind: customer_count, params: {at_least: 8}}\n  - {kind: customer_count, params: {at_least: 12, segment: bakeries}}\n"+
			"  - {kind: push_prospects_lost_at_most, params: {push: launch, at_most: 30}}\n",
		"\nevents:\n",
		"\nevents:\n  - {id: launch, kind: marketing_push, target: bakeries, timing: {at: \"2027-01-05T10:00:00Z\"}, "+
			"params: {prospects: 600, duration: \"2h\", announce: ahead, ahead: \"12h\"}, expect: felt}\n")
	ten, yes, no := int64(10), true, false
	wantCounts := []Count{{}, {Of: &ten, Floor: &yes}, {Of: &ten, Floor: &no}, {}}
	listed := ScenarioObjectives(sc)
	for i, o := range listed {
		if !reflect.DeepEqual(o.Count, wantCounts[i]) {
			t.Errorf("listed objective %d: count %+v, want %+v", i, o.Count, wantCounts[i])
		}
	}
	if m := listed[3].Mode; m.Judged != "push" || m.Over != nil {
		t.Errorf("listed push objective: mode %+v, want judged push without its period", m)
	}
	if segs, _ := ScenarioSegments(sc); segs[0].CustomersStart != 10 {
		t.Errorf("listed segment: %d customers at the start, want 10", segs[0].CustomersStart)
	}

	g := newGame(t, sc, set, sim.Options{})
	over := &Period{From: "2027-01-05T10:00:00Z", To: "2027-01-05T12:00:00Z"}
	check := func(when string, v View, want *Period) {
		t.Helper()
		d := State(g, sc, v)
		for i, o := range d.Objectives {
			if !reflect.DeepEqual(o.Count, wantCounts[i]) {
				t.Errorf("%s: objective %d: count %+v, want %+v", when, i, o.Count, wantCounts[i])
			}
		}
		if m := d.Objectives[3].Mode; m.Judged != "push" || !reflect.DeepEqual(m.Over, want) {
			t.Errorf("%s, %s: push objective's mode %+v over %+v, want over %+v", when, v, m, m.Over, want)
		}
		if d.Segments[0].CustomersStart != 10 {
			t.Errorf("%s: segment's customers at the start %d, want 10", when, d.Segments[0].CustomersStart)
		}
	}
	check("at the start", Player, nil)
	check("at the start", Omniscient, over)
	step(t, g, 22*3600+1) // past the announcement, 12 hours ahead
	check("once announced", Player, over)
}

// paramSamples is a value of each parameter type: paramValue writes every
// one, a Boolean as a Boolean, and a type added to registry.Types without a
// sample here, or a case in paramValue, fails (ISS-008).
//
// @test-link [[module_view]]
// @test-link [[entity_parameter_specification]]
func TestParamValueWritesEveryParameterType(t *testing.T) {
	at := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	samples := map[registry.Type]registry.Value{
		registry.Integer:         {Type: registry.Integer, Int: 3},
		registry.Decimal:         {Type: registry.Decimal, Decimal: 1.5},
		registry.Money:           {Type: registry.Money, Money: 1_500_000},
		registry.Duration:        {Type: registry.Duration, Duration: 90 * time.Second},
		registry.Instant:         {Type: registry.Instant, Instant: at},
		registry.Identifier:      {Type: registry.Identifier, Text: "abc"},
		registry.Enum:            {Type: registry.Enum, Text: "a"},
		registry.List:            {Type: registry.List, Items: []registry.Value{{Type: registry.Integer, Int: 1}}},
		registry.UTCOffset:       {Type: registry.UTCOffset, UTCOffset: 60},
		registry.Text:            {Type: registry.Text, Text: "some text"},
		registry.Period:          {Type: registry.Period, Period: registry.PeriodValue{From: at, To: at.Add(time.Hour)}},
		registry.Record:          {Type: registry.Record, Record: registry.Block{}},
		registry.ObjectiveDef:    {Type: registry.ObjectiveDef, Objective: &registry.ObjectiveValue{Kind: "k", Params: registry.Block{}}},
		registry.EffectList:      {Type: registry.EffectList},
		registry.DurationOrRange: {Type: registry.DurationOrRange, Range: registry.DurationRange{From: time.Second, To: time.Minute}},
		registry.Boolean:         {Type: registry.Boolean, Bool: true},
	}
	for _, typ := range registry.Types() {
		v, ok := samples[typ]
		if !ok {
			t.Fatalf("parameter type %v has no sample: add it, and a case to paramValue", typ)
		}
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("paramValue of a %v: %v", typ, p)
				}
			}()
			got := paramValue(v)
			if typ == registry.Boolean && got != true {
				t.Errorf("a Boolean parameter is written as %#v, not true", got)
			}
		}()
	}
	if got := paramValue(registry.Value{Type: registry.Boolean}); got != false {
		t.Errorf("false is written as %#v", got)
	}
}
