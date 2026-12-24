package sim

import (
	"errors"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// lookup is observable name's index, which must exist.
func lookup(t *testing.T, g *Game, name string) int {
	t.Helper()
	i, ok := g.Lookup(name)
	if !ok {
		t.Fatalf("no observable %s", name)
	}
	return i
}

func valueOf(t *testing.T, g *Game, name string) Value {
	t.Helper()
	return g.Value(lookup(t, g, name))
}

// @test-link [[specification_observable_names]]
// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[api_game_reads]]
func TestPlayerObservables(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	var player, all []string
	for _, o := range g.Observables() {
		all = append(all, o.Name)
		if o.Grant != "" {
			player = append(player, o.Name)
		}
	}
	want := []string{"customers", "bakeries.customers", "mrr", "cash", "unbilled", "app.cpu", "app.mem", "db.cpu", "db.mem"}
	// v0.3's added names come after every existing one: here the
	// segment's MRR, then its remembered satisfaction
	// and memories, then the company's reputation, then the signals.
	added := []string{"bakeries.mrr", "bakeries.remembered", "bakeries.worst", "bakeries.grievances", "reputation",
		"bakeries.tickets", "social"}
	addedPlayer := []string{"bakeries.mrr", "bakeries.tickets", "social"}
	if !slices.Equal(player, append(slices.Clone(want), addedPlayer...)) {
		t.Errorf("player observables = %v, want %v then %v", player, want, addedPlayer)
	}
	for _, o := range g.Observables() {
		if o.Name == "bakeries.mrr" && (o.Grant != GrantGame || o.Unit != UnitMoney) {
			t.Errorf("%s: grant %q, unit %v; want game, money", o.Name, o.Grant, o.Unit)
		}
	}
	all, tail := all[:len(all)-len(added)], all[len(all)-len(added):]
	if !slices.Equal(tail, added) {
		t.Errorf("the table ends with %v, want %v", tail, added)
	}
	if !slices.Equal(all[:len(want)], want) {
		t.Errorf("the player observables do not come first: %v", all[:len(want)])
	}
	for _, o := range g.Observables() {
		switch {
		case o.Name == "app.cpu" || o.Name == "db.mem":
			if o.Grant != "host_metrics_basic" || o.Unit != UnitPercent {
				t.Errorf("%s: grant %q, unit %v; want host_metrics_basic, percent", o.Name, o.Grant, o.Unit)
			}
		case o.Name == "cash" || o.Name == "mrr" || o.Name == "unbilled":
			if o.Grant != GrantGame || o.Unit != UnitMoney {
				t.Errorf("%s: grant %q, unit %v; want game, money", o.Name, o.Grant, o.Unit)
			}
		case o.Name == "customers" || o.Name == "bakeries.customers":
			if o.Grant != GrantGame || o.Unit != UnitCount {
				t.Errorf("%s: grant %q, unit %v; want game, count", o.Name, o.Grant, o.Unit)
			}
		}
	}
	omniscient := all[len(want):]
	wantOmniscient := []string{
		"app.backlog", "app.calls", "app.admitted_calls", "app.utilisation", "app.busy", "app.response", "app.in_flight", "app.mem_mb",
		"db.backlog", "db.calls", "db.admitted_calls", "db.utilisation", "db.busy", "db.response", "db.in_flight", "db.mem_mb",
		"journey.arrivals", "journey.admitted_share", "journey.response_time", "journey.tick_apdex", "journey.tick_error_rate",
		"journey.activity", "journey.apdex", "journey.error_rate",
		"bakeries.satisfaction", "bakeries.base_churn_accumulator", "bakeries.dissatisfaction_churn_accumulator",
		"bakeries.acquisition_accumulator", "bakeries.not_won", "bakeries.bad_service_customer_minutes",
		"bakeries.won", "bakeries.lost_unhappy", "bakeries.lost_other",
	}
	if !slices.Equal(omniscient, wantOmniscient) {
		t.Errorf("omniscient-only observables = %v, want %v", omniscient, wantOmniscient)
	}

	// Lookup finds every name Observables lists, and nothing else.
	all = append(all, tail...)
	for i, name := range all {
		if j, ok := g.Lookup(name); !ok || j != i {
			t.Errorf("Lookup(%s) = %d, %v; want %d", name, j, ok, i)
		}
	}
	for _, name := range []string{"", "journey", "app", "web.cpu", "app.nope", "time", "bakeries.cpu", "Cash"} {
		if _, ok := g.Lookup(name); ok {
			t.Errorf("Lookup(%q) found an observable", name)
		}
	}
}

// @test-link [[specification_observable_names]]
// @test-link [[api_game_reads]]
func TestObservableValues(t *testing.T) {
	g := newGame(t, defaults(), Options{})

	// Before any tick: business values, no sensor data, no flow outputs.
	if v := valueOf(t, g, "customers"); v != (Value{Data: true, Int: 10}) {
		t.Errorf("customers at tick 0 = %+v", v)
	}
	if v := valueOf(t, g, "mrr"); v != (Value{Data: true, Int: 10 * 49 * money.MicrosPerUnit}) {
		t.Errorf("mrr at tick 0 = %+v", v)
	}
	if v := valueOf(t, g, "cash"); v != (Value{Data: true, Int: int64(g.Balance())}) {
		t.Errorf("cash at tick 0 = %+v, balance %v", v, g.Balance())
	}
	if v := valueOf(t, g, "unbilled"); v != (Value{Data: true}) {
		t.Errorf("unbilled at tick 0 = %+v", v)
	}
	for _, name := range []string{"app.cpu", "db.mem", "app.calls", "journey.arrivals", "journey.tick_apdex", "journey.apdex"} {
		if v := omniscient(t, g, name); v.Data {
			t.Errorf("%s at tick 0 = %+v, want no data", name, v)
		}
	}
	if v := omniscient(t, g, "app.backlog"); !v.Data {
		t.Errorf("app.backlog is state, yet has no data at tick 0")
	}
	if v := omniscient(t, g, "bakeries.base_churn_accumulator"); v != (Value{Data: true, Float: 0.5}) {
		t.Errorf("bakeries.base_churn_accumulator at tick 0 = %+v", v)
	}

	// After a tick: the last tick's flow, but no minute yet.
	step(t, g, 1)
	for _, name := range []string{"app.calls", "db.calls", "journey.arrivals", "journey.tick_apdex", "journey.activity"} {
		if v := omniscient(t, g, name); !v.Data || v.Float <= 0 {
			t.Errorf("%s after a tick = %+v, want a positive value", name, v)
		}
	}
	for _, name := range []string{"app.cpu", "journey.apdex", "journey.error_rate"} {
		if v := omniscient(t, g, name); v.Data {
			t.Errorf("%s before the first minute's end = %+v, want no data", name, v)
		}
	}
	if v := valueOf(t, g, "unbilled"); v != (Value{Data: true, Int: int64(g.books.Ledger().Unbilled(1))}) || v.Int <= 0 {
		t.Errorf("unbilled after a tick = %+v", v)
	}

	// After a minute: the sensors and the minute's journey values.
	step(t, g, 59)
	if v := valueOf(t, g, "app.cpu"); !v.Data || v.Int != g.fleet.Readings(app)[0].Value {
		t.Errorf("app.cpu after the first minute = %+v, reading %+v", v, g.fleet.Readings(app)[0])
	}
	if v := omniscient(t, g, "journey.apdex"); !v.Data || v.Float <= 0 || v.Float > 1 {
		t.Errorf("journey.apdex after the first minute = %+v", v)
	}
	if v := omniscient(t, g, "journey.error_rate"); !v.Data {
		t.Errorf("journey.error_rate after the first minute = %+v", v)
	}
}

// @test-link [[api_game_reads]]
// @test-link [[specification_observable_names]]
func TestReadingLeavesTheStateUnchanged(t *testing.T) {
	read := func(g *Game) []Value {
		var vs []Value
		for i := range g.Observables() {
			vs = append(vs, g.Value(i))
			g.OmniscientValue(i)
		}
		for i := range g.Boxes() {
			g.OwnAction(i)
			g.BoxStatus(i)
		}
		g.Segments()
		return vs
	}
	g1 := newGame(t, defaults(), Options{})
	g2 := newGame(t, defaults(), Options{})
	step(t, g1, 3725)
	step(t, g2, 3725)
	before := g1.Hash()
	v1 := read(g1)
	if g1.Hash() != before {
		t.Error("reading every observable and accessor changed the state hash")
	}
	// Two games in the same encoded state read the same value for every
	// player observable.
	v2 := read(g2)
	for i, o := range g1.Observables() {
		if o.Grant != "" && v1[i] != v2[i] {
			t.Errorf("%s: %+v vs %+v in the same state", o.Name, v1[i], v2[i])
		}
	}
}

// @test-link [[rule_absent_data_is_data]]
// @test-link [[specification_observable_names]]
func TestCrashedBoxReadsNoData(t *testing.T) {
	g := crashGame(t, "")
	stepTo(t, g, crashTick)
	if v := valueOf(t, g, "app.cpu"); !v.Data {
		t.Fatalf("app.cpu before the crash = %+v", v)
	}
	stepTo(t, g, crashTick+60) // the first full minute down has ended
	for _, name := range []string{"app.cpu", "app.mem"} {
		if v := valueOf(t, g, name); v.Data {
			t.Errorf("%s after a full minute down = %+v, want no data", name, v)
		}
	}
	if v := valueOf(t, g, "db.cpu"); !v.Data {
		t.Errorf("db.cpu, its box up, = %+v", v)
	}
}

// @test-link [[api_game_reads]]
func TestOwnActionAndBoxStatus(t *testing.T) {
	g := crashGame(t, "25m")
	stepTo(t, g, crashTick+1)
	if a, ok := g.OwnAction(app); ok {
		t.Errorf("OwnAction after a crash = %+v, true", a)
	}
	st := g.BoxStatus(app)
	if st.State != registry.BoxDown || st.Own || st.Pending != crashTick+25*60 || st.Size != "vm-1" || st.BilledSize != "vm-1" {
		t.Errorf("BoxStatus after a crash = %+v", st)
	}

	g = newGame(t, defaults(), Options{})
	g.Queue(restart("app"))
	step(t, g, 1)
	a, ok := g.OwnAction(app)
	if !ok || a.Kind != "restart" || a.Size != "" || a.UpAt != g.fleet.Pending(app) || a.UpAt <= 0 {
		t.Errorf("OwnAction during a restart = %+v, %v", a, ok)
	}
	stepTo(t, g, a.UpAt+1)
	if a, ok := g.OwnAction(app); ok {
		t.Errorf("OwnAction once the restart is done = %+v, true", a)
	}
	g.Queue(resize("app", "vm-2"))
	step(t, g, 1)
	a, ok = g.OwnAction(app)
	if !ok || a.Kind != "resize" || a.Size != "vm-2" || a.UpAt != g.fleet.Pending(app) {
		t.Errorf("OwnAction during a resize = %+v, %v", a, ok)
	}
	if st := g.BoxStatus(app); st.State != registry.BoxResizing || !st.Own || st.Size != "vm-1" || st.BilledSize != "vm-2" || st.Pending != a.UpAt {
		t.Errorf("BoxStatus during a resize = %+v", st)
	}

	segs := g.Segments()
	if len(segs) != 1 || segs[0].ID != "bakeries" || segs[0].Customers != g.Customers() || segs[0].PricePerMonth != 49*money.MicrosPerUnit {
		t.Errorf("Segments = %+v", segs)
	}
}

// @test-link [[specification_alert_conditions]]
// @test-link [[rule_alert_condition_forms]]
func TestCheckCondition(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	for _, text := range []string{
		"app.cpu>80", "db.mem>=90", "app.cpu=nodata", "customers<9", "bakeries.customers<=5", "cash<100.00",
		"cash<-50", "unbilled>=12.5", "mrr>0", "app.cpu<0", "app.mem<=100", "db.cpu=nodata", "cash<0.5",
	} {
		if _, err := g.CheckCondition(text); err != nil {
			t.Errorf("CheckCondition(%q) = %v, want accepted", text, err)
		}
	}
	for text, code := range map[string]string{
		"app.backlog>3": CodeUnknownObservable, "web.cpu>80": CodeUnknownObservable,
		"journey.apdex<1": CodeUnknownObservable, "bakeries.satisfaction<1": CodeUnknownObservable,
		"time>3": CodeUnknownObservable, "web.cpu>80.5": CodeUnknownObservable,
		"app.cpu>80.5": CodeInvalidCondition, "app.cpu>101": CodeInvalidCondition, "cash=nodata": CodeInvalidCondition,
		"cash<1.001": CodeInvalidCondition, "app.cpu >80": CodeInvalidCondition, "customers=nodata": CodeInvalidCondition,
		"customers<-1": CodeInvalidCondition, "app.cpu>080": CodeInvalidCondition, "cash<01.00": CodeInvalidCondition,
		"customers<99999999999999999999": CodeInvalidCondition,
		"":                               CodeInvalidCondition, "app.cpu": CodeInvalidCondition, "app.cpu>": CodeInvalidCondition,
		"app.cpu=80": CodeInvalidCondition, "app.cpu>8a": CodeInvalidCondition, "App.cpu>80": CodeInvalidCondition,
		"app.cpu>1.": CodeInvalidCondition, "app.cpu>>1": CodeInvalidCondition, "app.cpu=nodata ": CodeInvalidCondition,
		"app.cpu>+80": CodeInvalidCondition, "cash<1e3": CodeInvalidCondition,
	} {
		_, err := g.CheckCondition(text)
		var ce *ConditionError
		if !errors.As(err, &ce) || ce.Code != code {
			t.Errorf("CheckCondition(%q) = %v, want %s", text, err, code)
		}
	}

	// ParseCondition checks the syntax alone.
	c, err := ParseCondition("web.cpu>80.5")
	if err != nil || c.Name != "web.cpu" || c.Op != OpGreater || c.Limit != "80.5" || c.Observable != -1 {
		t.Errorf("ParseCondition(web.cpu>80.5) = %+v, %v", c, err)
	}
	if _, err := ParseCondition("app.cpu >80"); err == nil {
		t.Error("ParseCondition accepted a space")
	}
}

// @test-link [[specification_alert_conditions]]
func TestConditionJudgment(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	check := func(text string) Condition {
		c, err := g.CheckCondition(text)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	noData := Value{}
	pct := func(v int64) Value { return Value{Data: true, Int: v} }
	for _, tc := range []struct {
		cond string
		v    Value
		want bool
	}{
		{"app.cpu>80", pct(81), true}, {"app.cpu>80", pct(80), false}, {"app.cpu>=80", pct(80), true},
		{"app.cpu<80", pct(79), true}, {"app.cpu<=80", pct(81), false},
		{"app.cpu>80", noData, false}, {"app.cpu<80", noData, false},
		{"app.cpu=nodata", noData, true}, {"app.cpu=nodata", pct(0), false},
		{"cash<100.00", Value{Data: true, Int: 99_999_999}, true}, {"cash<100", Value{Data: true, Int: 100_000_000}, false},
		{"cash<-50", Value{Data: true, Int: -50_000_001}, true}, {"cash<-50", Value{Data: true, Int: -50_000_000}, false},
		{"unbilled>=12.5", Value{Data: true, Int: 12_500_000}, true},
		{"customers<9", Value{Data: true, Int: 8}, true},
	} {
		if got := check(tc.cond).Holds(tc.v); got != tc.want {
			t.Errorf("%s on %+v = %v, want %v", tc.cond, tc.v, got, tc.want)
		}
	}
}

func setRule(g *Game, rule, condition string) {
	g.QueueAlert(AlertAction{Kind: AlertSet, Rule: rule, Condition: condition})
}

func stepAlerts(t *testing.T, g *Game, n int64, stopOnAlert bool) Stop {
	t.Helper()
	stop, err := g.Step(n, stopOnAlert)
	if err != nil {
		t.Fatalf("Step(%d, %v) at tick %d: %v", n, stopOnAlert, g.Tick(), err)
	}
	return stop
}

func wantAlerts(t *testing.T, g *Game, want ...AlertStatus) {
	t.Helper()
	if got := g.Alerts(); !slices.Equal(got, want) {
		t.Fatalf("tick %d: Alerts = %+v, want %+v", g.Tick(), got, want)
	}
}

// changeSummary is an alert change without its condition and unit.
type changeSummary struct {
	tick   int64
	rule   string
	change ChangeKind
	value  Value
}

func takeChanges(g *Game) []changeSummary {
	var out []changeSummary
	for _, c := range g.TakeAlertChanges() {
		out = append(out, changeSummary{c.Tick, c.Rule, c.Change, c.Value})
	}
	return out
}

func wantChanges(t *testing.T, g *Game, want ...changeSummary) {
	t.Helper()
	if got := takeChanges(g); !slices.Equal(got, want) {
		t.Fatalf("tick %d: alert changes = %+v, want %+v", g.Tick(), got, want)
	}
}

// setCustomers forces the segment's customers, so a test controls what a
// customers rule reads at the next evaluation.
func setCustomers(g *Game, n int64) { market.SeamOf(&g.market).Seg(0).ForceCustomers(n) }

// @test-link [[module_alert_engine]]
// @test-link [[rule_alert_lifecycle]]
// @test-link [[rule_alert_evaluation_points]]
// @test-link [[entity_alert_change]]
func TestAlertLifecycle(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	setRule(g, "few", "customers<5")
	stepAlerts(t, g, 1, false)
	wantAlerts(t, g, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertResolved})
	wantChanges(t, g) // setting records no change

	// True between two minute ends: nothing until the minute's end.
	stepTo(t, g, 100)
	setCustomers(g, 2)
	stepAlerts(t, g, 1, false)
	wantAlerts(t, g, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertResolved})
	stepTo(t, g, 120)
	wantAlerts(t, g, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertFiring})
	wantChanges(t, g, changeSummary{119, "few", ChangeFired, Value{Data: true, Int: 2}})

	// Still true: still firing, no new change.
	stepTo(t, g, 180)
	wantChanges(t, g)

	// False: resolved; true again: fires again.
	setCustomers(g, 20)
	stepTo(t, g, 240)
	wantAlerts(t, g, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertResolved})
	wantChanges(t, g, changeSummary{239, "few", ChangeResolved, Value{Data: true, Int: 20}})
	setCustomers(g, 3)
	stepTo(t, g, 300)
	wantChanges(t, g, changeSummary{299, "few", ChangeFired, Value{Data: true, Int: 3}})

	// Acknowledged: it cannot fire again until it has resolved.
	g.QueueAlert(AlertAction{Kind: AlertAck, Rule: "few"})
	stepAlerts(t, g, 1, false)
	wantAlerts(t, g, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertAcknowledged})
	wantChanges(t, g, changeSummary{300, "few", ChangeAcknowledged, Value{Data: true, Int: 3}})
	stepTo(t, g, 420)
	wantAlerts(t, g, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertAcknowledged})
	wantChanges(t, g)
	setCustomers(g, 20)
	stepTo(t, g, 480)
	wantChanges(t, g, changeSummary{479, "few", ChangeResolved, Value{Data: true, Int: 20}})
	setCustomers(g, 4)
	stepTo(t, g, 540)
	wantChanges(t, g, changeSummary{539, "few", ChangeFired, Value{Data: true, Int: 4}})

	// Deleting the rule removes it and resolves its alert.
	g.QueueAlert(AlertAction{Kind: AlertDelete, Rule: "few"})
	stepAlerts(t, g, 1, false)
	wantAlerts(t, g)
	wantChanges(t, g, changeSummary{540, "few", ChangeDeleted, Value{Data: true, Int: 4}})
	stepTo(t, g, 600)
	wantChanges(t, g)

	// Set again, it joins the end, resolved, and fires on its own
	// evaluation.
	setRule(g, "many", "customers>100")
	setRule(g, "few", "customers<5")
	stepAlerts(t, g, 1, false)
	wantAlerts(t, g, AlertStatus{Rule: "many", Condition: "customers>100", State: AlertResolved}, AlertStatus{Rule: "few", Condition: "customers<5", State: AlertFiring})
	wantChanges(t, g, changeSummary{600, "few", ChangeFired, Value{Data: true, Int: 4}})
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_alert_evaluation_points]]
func TestRuleFiresAtItsCreationTick(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	stepTo(t, g, 10)
	setRule(g, "some", "customers>5")
	setRule(g, "rich", "cash>=800")
	if stop := stepAlerts(t, g, 100, true); stop != (Stop{Reason: StopAlert, Ticks: 1}) {
		t.Fatalf("Step = %+v, want alert after 1", stop)
	}
	wantChanges(t, g,
		changeSummary{10, "some", ChangeFired, Value{Data: true, Int: 10}},
		changeSummary{10, "rich", ChangeFired, Value{Data: true, Int: 800 * money.MicrosPerUnit}})
	// Only the rules set in the tick are evaluated off a minute's end.
	setRule(g, "none", "customers<1")
	setCustomers(g, 0)
	stepAlerts(t, g, 1, false)
	wantChanges(t, g, changeSummary{11, "none", ChangeFired, Value{Data: true, Int: 0}})
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_alert_evaluation_points]]
func TestRulesEvaluatedAtACashBatch(t *testing.T) {
	s := defaults()
	s.start, s.end = "2027-01-31T23:00:00Z", "2027-02-02T00:00:00Z" // the first billing at tick 3600
	g := newGame(t, s, Options{})
	if g.books.NextBilling() != 3600 {
		t.Fatalf("the first billing is at tick %d, want 3600", g.books.NextBilling())
	}
	setRule(g, "flush", "cash>1000.00")
	stop := stepAlerts(t, g, 7200, true)
	if stop != (Stop{Reason: StopAlert, Ticks: 3601}) {
		t.Fatalf("Step = %+v, want alert after 3601 ticks", stop)
	}
	changes := g.TakeAlertChanges()
	if len(changes) != 1 || changes[0].Tick != 3600 || changes[0].Change != ChangeFired ||
		changes[0].Value != (Value{Data: true, Int: int64(g.Balance())}) || changes[0].Unit != UnitMoney {
		t.Fatalf("changes = %+v, want fired at tick 3600 on the balance %v", changes, g.Balance())
	}
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_alert_condition_forms]]
// @test-link [[rule_absent_data_is_data]]
func TestCrashFiresNoDataAndResolvesThreshold(t *testing.T) {
	s := defaults()
	s.cpuMS = "180" // the app at about 90% busy
	s.events = crashAt("c", "app", "2027-01-04T00:10:00Z", "")
	g := newGame(t, s, Options{})
	setRule(g, "hot", "app.cpu>80")
	setRule(g, "dark", "app.cpu=nodata")
	stepTo(t, g, crashTick)
	wantAlerts(t, g, AlertStatus{Rule: "hot", Condition: "app.cpu>80", State: AlertFiring}, AlertStatus{Rule: "dark", Condition: "app.cpu=nodata", State: AlertResolved})
	changes := takeChanges(g)
	// At tick 0 the sensor has no data yet, but no data waits for the
	// first minute: the nodata rule stays resolved throughout.
	if len(changes) != 1 || changes[0].tick != 59 || changes[0].rule != "hot" || changes[0].change != ChangeFired {
		t.Fatalf("changes before the crash = %+v", changes)
	}
	stepTo(t, g, crashTick+59) // the minute of the crash, down throughout, not yet ended
	wantChanges(t, g)
	stepTo(t, g, crashTick+60)
	wantAlerts(t, g, AlertStatus{Rule: "hot", Condition: "app.cpu>80", State: AlertResolved}, AlertStatus{Rule: "dark", Condition: "app.cpu=nodata", State: AlertFiring})
	wantChanges(t, g,
		changeSummary{crashTick + 59, "hot", ChangeResolved, Value{}},
		changeSummary{crashTick + 59, "dark", ChangeFired, Value{}})
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_alert_condition_forms]]
// @test-link [[rule_alert_evaluation_points]]
// @test-link [[rule_absent_data_is_data]]
func TestNoDataWaitsForTheFirstMinute(t *testing.T) {
	// On an up box, set at tick 0: no data until the first sample, yet
	// the rule stays resolved and never fires.
	g := newGame(t, defaults(), Options{})
	setRule(g, "dark", "app.cpu=nodata")
	for g.Tick() < 59 {
		stepAlerts(t, g, 1, false)
		wantAlerts(t, g, AlertStatus{Rule: "dark", Condition: "app.cpu=nodata", State: AlertResolved})
	}
	if v := valueOf(t, g, "app.cpu"); v.Data {
		t.Fatalf("app.cpu at tick 59 = %+v, want no data yet", v)
	}
	if stop := stepAlerts(t, g, 600, true); stop != (Stop{Reason: StopDone, Ticks: 600}) {
		t.Fatalf("Step = %+v, want done after 600", stop)
	}
	wantAlerts(t, g, AlertStatus{Rule: "dark", Condition: "app.cpu=nodata", State: AlertResolved})
	wantChanges(t, g)

	// On a box down throughout the first minute: it fires on the first
	// sample, at the first minute's end.
	s := defaults()
	s.events = crashAt("c", "app", "2027-01-04T00:00:00Z", "")
	g = newGame(t, s, Options{})
	setRule(g, "dark", "app.cpu=nodata")
	if stop := stepAlerts(t, g, 600, true); stop != (Stop{Reason: StopAlert, Ticks: 60}) {
		t.Fatalf("Step = %+v, want alert after 60", stop)
	}
	wantChanges(t, g, changeSummary{59, "dark", ChangeFired, Value{}})

	// Set after the first minute on a down box: it fires at its creation.
	g = crashGame(t, "")
	stepTo(t, g, crashTick+90)
	setRule(g, "dark", "app.cpu=nodata")
	if stop := stepAlerts(t, g, 100, true); stop != (Stop{Reason: StopAlert, Ticks: 1}) {
		t.Fatalf("Step = %+v, want alert after 1", stop)
	}
	wantChanges(t, g, changeSummary{crashTick + 90, "dark", ChangeFired, Value{}})
}

// How each kind of figure reaches the player in a game: the game's own
// always arrives; a sensor's reads "no reading yet" until the first minute
// ends and "stopped" after, on a box down since the start too; a hidden one
// and a segment's not yet active are not monitored, whatever they hold.
//
// @test-link [[specification_sim_figure_access]]
// @test-link [[rule_figure_states]]
// @test-link [[rule_absent_data_is_data]]
func TestHowFiguresReachThePlayer(t *testing.T) {
	how := func(g *Game, name string, want Answer) {
		t.Helper()
		v, got := g.Reading(lookup(t, g, name))
		if got != want || v.Data != (want == Arriving) || v != valueOf(t, g, name) {
			t.Errorf("tick %d: %s %+v, %v; want %v", g.Tick(), name, v, got, want)
		}
	}
	s := defaults()
	s.events = crashAt("c", "app", "2027-01-04T00:00:00Z", "")
	g := newGame(t, s, Options{})
	how(g, "app.cpu", NoReadingYet)
	how(g, "cash", Arriving)
	step(t, g, 59)
	how(g, "app.cpu", NoReadingYet)
	how(g, "db.mem", NoReadingYet)
	step(t, g, 1)
	how(g, "app.cpu", Stopped)
	how(g, "db.mem", Arriving)
	how(g, "journey.apdex", NotMonitored)
	how(g, "app.backlog", NotMonitored)

	two := twoSegmentsGame(t, `label: "Cafes"`, "label: \"Cafes\"\n      active: false")
	how(two, "cafes.customers", NotMonitored)
	how(two, "bakeries.customers", Arriving)
	if v := omniscient(t, two, "cafes.customers"); !v.Data {
		t.Errorf("the omniscient cafes.customers %+v, want a value", v)
	}

	hw := powerGame(t, sensorOnOffice()...)
	how(hw, "app.array", Arriving) // read in place, from the start
	step(t, hw, 60)
	fail(t, hw, "line1")
	step(t, hw, 60)
	how(hw, "app.array", Stopped)
	how(hw, "app.cpu", Stopped)
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_step_is_the_only_way_time_moves]]
// @test-link [[rule_stepping_runs_past_alerts]]
func TestStepStopsOnAlertWhenAsked(t *testing.T) {
	run := func(stopOnAlert bool, n int64) (*Game, Stop) {
		g := newGame(t, defaults(), Options{})
		setRule(g, "few", "customers<5")
		stepTo(t, g, 100)
		setCustomers(g, 2)
		return g, stepAlerts(t, g, n, stopOnAlert)
	}
	g, stop := run(true, 1000)
	if stop != (Stop{Reason: StopAlert, Ticks: 20}) || g.Tick() != 120 {
		t.Errorf("Step(1000, true) = %+v at tick %d, want alert after 20, at 120", stop, g.Tick())
	}
	g, stop = run(true, 20) // the 20th tick is the firing tick
	if stop != (Stop{Reason: StopAlert, Ticks: 20}) {
		t.Errorf("Step(20, true) = %+v, want alert after 20", stop)
	}
	g, stop = run(false, 1000)
	if stop != (Stop{Reason: StopDone, Ticks: 1000}) || g.Tick() != 1100 {
		t.Errorf("Step(1000, false) = %+v at tick %d, want done after 1000", stop, g.Tick())
	}
	if a := g.Alerts(); a[0].State != AlertFiring {
		t.Errorf("an alert fired while running on is %v", a[0].State)
	}
	// Stepping on over a firing alert fires nothing new.
	if stop := stepAlerts(t, g, 120, true); stop != (Stop{Reason: StopDone, Ticks: 120}) {
		t.Errorf("Step over a firing alert = %+v, want done", stop)
	}
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_tick_processing_order]]
func TestNoAlertStepOnceTheGameEnds(t *testing.T) {
	s := defaults()
	s.end = "2027-01-04T00:10:00Z" // 600 ticks
	g := newGame(t, s, Options{})
	stepTo(t, g, 599)
	setRule(g, "some", "customers>5")
	if stop := stepAlerts(t, g, 10, true); stop != (Stop{Reason: StopEnded, Ticks: 1}) {
		t.Fatalf("Step on the last tick = %+v, want ended after 1", stop)
	}
	wantAlerts(t, g, AlertStatus{Rule: "some", Condition: "customers>5", State: AlertResolved})
	wantChanges(t, g)
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_daily_state_checkpoints]]
// @test-link [[specification_state_encoding]]
func TestCheckpointAfterTheAlertStep(t *testing.T) {
	var layers []string
	hook := func(l Layer, begin bool) {
		if begin {
			layers = append(layers, l.String())
		}
	}
	g := newGame(t, defaults(), Options{LayerHook: hook})
	stepTo(t, g, 86399)
	setRule(g, "some", "customers>5")
	layers = nil
	stepAlerts(t, g, 1, false)
	if want := []string{"queue", "flow", "minute", "checks", "alerts", "day"}; !slices.Equal(layers, want) {
		t.Errorf("tick 86399 ran %v, want %v", layers, want)
	}
	cps := g.Checkpoints()
	if len(cps) != 1 || cps[0].Tick != 86400 || cps[0].Hash != g.Hash() {
		t.Fatalf("checkpoints = %v, want one at 86400 hashing the state with the alert firing (%s)", cps, g.Hash())
	}
	wantAlerts(t, g, AlertStatus{Rule: "some", Condition: "customers>5", State: AlertFiring})

	// A tick that ends a minute with no rule, or a tick off a minute's end
	// with no rule set in it, has no alert layer.
	layers = nil
	stepAlerts(t, g, 1, false)
	if want := []string{"queue", "flow", "checks"}; !slices.Equal(layers, want) {
		t.Errorf("tick 86400 ran %v, want %v", layers, want)
	}
}

// @test-link [[specification_state_encoding]]
// @test-link [[rule_daily_state_checkpoints]]
func TestAlertStateIsHashed(t *testing.T) {
	build := func(rules ...[2]string) *Game {
		g := newGame(t, defaults(), Options{})
		for _, r := range rules {
			setRule(g, r[0], r[1])
		}
		stepAlerts(t, g, 30, false)
		return g
	}
	none := build()
	one := build([2]string{"few", "customers<5"})
	if none.Hash() == one.Hash() {
		t.Error("a game with a rule hashes as one without")
	}
	if other := build([2]string{"lots", "customers<5"}); other.Hash() == one.Hash() {
		t.Error("two rule ids hash alike")
	}
	if build([2]string{"poor", "cash<100"}).Hash() == build([2]string{"poor", "cash<100.00"}).Hash() {
		t.Error("two condition texts of the same meaning hash alike")
	}
	if two := build([2]string{"a", "customers<5"}, [2]string{"b", "cash<0"}); two.Hash() == build([2]string{"b", "cash<0"}, [2]string{"a", "customers<5"}).Hash() {
		t.Error("the rules' order is not hashed")
	}
	base := one.Hash()
	one.monitoring.ForceRuleState(0, AlertFiring)
	firing := one.Hash()
	one.monitoring.ForceRuleState(0, AlertAcknowledged)
	if firing == base || one.Hash() == base || one.Hash() == firing {
		t.Error("two games differing only in their alert's state hash alike")
	}
	one.monitoring.ForceRuleState(0, AlertResolved)

	// The changes and the rules set in the tick change no hash.
	g := newGame(t, defaults(), Options{})
	setRule(g, "some", "customers>5")
	stepAlerts(t, g, 1, false)
	h := g.Hash()
	if len(g.TakeAlertChanges()) != 1 || g.Hash() != h {
		t.Error("taking the alert changes changed the hash")
	}
	g.monitoring.ForceRuleFresh(0)
	if g.Hash() != h {
		t.Error("a rule's being set in the tick is hashed")
	}
}

// @test-link [[module_alert_engine]]
// @test-link [[rule_alert_actions_are_player_actions]]
func TestAlertActionsReplay(t *testing.T) {
	play := func() (string, []Checkpoint, []AlertChange) {
		g := crashGame(t, "25m")
		var changes []AlertChange
		at := func(n int64) {
			stepTo(t, g, n)
			changes = append(changes, g.TakeAlertChanges()...)
		}
		setRule(g, "dark", "app.cpu=nodata")
		g.Queue(restart("db")) // box and alert actions share one sequence
		setRule(g, "poor", "cash<0")
		at(700)
		g.QueueAlert(AlertAction{Kind: AlertAck, Rule: "dark"})
		g.Queue(restart("app"))
		at(5000)
		g.QueueAlert(AlertAction{Kind: AlertDelete, Rule: "poor"})
		at(86400 + 60)
		return g.Hash(), g.Checkpoints(), changes
	}
	h1, c1, a1 := play()
	h2, c2, a2 := play()
	if h1 != h2 || !slices.Equal(c1, c2) || !slices.Equal(a1, a2) {
		t.Fatalf("two plays of the same actions differ:\n%s %v %+v\n%s %v %+v", h1, c1, a1, h2, c2, a2)
	}
	var kinds []string
	for _, c := range a1 {
		kinds = append(kinds, c.Rule+":"+c.Change.String())
	}
	want := []string{"dark:fired", "dark:acknowledged", "dark:resolved", "poor:deleted"}
	if !slices.Equal(kinds, want) {
		t.Errorf("changes = %v, want %v", kinds, want)
	}
}
