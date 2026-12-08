package sim

import (
	"errors"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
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
	if !slices.Equal(player, want) {
		t.Errorf("player observables = %v, want %v", player, want)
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
		if v := valueOf(t, g, name); v.Data {
			t.Errorf("%s at tick 0 = %+v, want no data", name, v)
		}
	}
	if v := valueOf(t, g, "app.backlog"); !v.Data {
		t.Errorf("app.backlog is state, yet has no data at tick 0")
	}
	if v := valueOf(t, g, "bakeries.base_churn_accumulator"); v != (Value{Data: true, Float: 0.5}) {
		t.Errorf("bakeries.base_churn_accumulator at tick 0 = %+v", v)
	}

	// After a tick: the last tick's flow, but no minute yet.
	step(t, g, 1)
	for _, name := range []string{"app.calls", "db.calls", "journey.arrivals", "journey.tick_apdex", "journey.activity"} {
		if v := valueOf(t, g, name); !v.Data || v.Float <= 0 {
			t.Errorf("%s after a tick = %+v, want a positive value", name, v)
		}
	}
	for _, name := range []string{"app.cpu", "journey.apdex", "journey.error_rate"} {
		if v := valueOf(t, g, name); v.Data {
			t.Errorf("%s before the first minute's end = %+v, want no data", name, v)
		}
	}
	if v := valueOf(t, g, "unbilled"); v != (Value{Data: true, Int: int64(g.ledger.Unbilled(1))}) || v.Int <= 0 {
		t.Errorf("unbilled after a tick = %+v", v)
	}

	// After a minute: the sensors and the minute's journey values.
	step(t, g, 59)
	if v := valueOf(t, g, "app.cpu"); !v.Data || v.Int != g.boxes[app].readings[0].Value {
		t.Errorf("app.cpu after the first minute = %+v, reading %+v", v, g.boxes[app].readings[0])
	}
	if v := valueOf(t, g, "journey.apdex"); !v.Data || v.Float <= 0 || v.Float > 1 {
		t.Errorf("journey.apdex after the first minute = %+v", v)
	}
	if v := valueOf(t, g, "journey.error_rate"); !v.Data {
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
	if !ok || a.Kind != "restart" || a.Size != "" || a.UpAt != g.boxes[app].pending || a.UpAt <= 0 {
		t.Errorf("OwnAction during a restart = %+v, %v", a, ok)
	}
	stepTo(t, g, a.UpAt+1)
	if a, ok := g.OwnAction(app); ok {
		t.Errorf("OwnAction once the restart is done = %+v, true", a)
	}
	g.Queue(resize("app", "vm-2"))
	step(t, g, 1)
	a, ok = g.OwnAction(app)
	if !ok || a.Kind != "resize" || a.Size != "vm-2" || a.UpAt != g.boxes[app].pending {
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
