package content

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

func set(t testing.TB) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	if err := Register(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// block is a raw parameter block of scalars written as a scenario writes
// them: numbers unquoted, the rest as strings.
func block(fields map[string]registry.Raw) registry.Raw {
	if fields == nil {
		fields = map[string]registry.Raw{}
	}
	return registry.Raw{Kind: registry.RawBlock, Fields: fields}
}

func num(text string) registry.Raw { return registry.Raw{Kind: registry.RawNumber, Text: text} }
func str(text string) registry.Raw { return registry.Raw{Kind: registry.RawString, Text: text} }

// check checks a raw block against an entry's parameters, failing on any
// error.
func check(t testing.TB, spec registry.Spec, raw registry.Raw) registry.Block {
	t.Helper()
	b, errs := spec.Check(raw)
	if errs != nil {
		t.Fatalf("checking %v: %v", raw, errs)
	}
	return b
}

func traitModel(t testing.TB, s *registry.Set, name string) registry.Entry[registry.TraitModel] {
	t.Helper()
	e, err := s.TraitModels.Lookup(name)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Every entry of v0.1's catalogue is registered, and the set passes the
// completeness check: parameters, implementation and documentation, each
// trait model implementing its trait's interface.
//
// @test-link [[module_content]]
// @test-link [[req_simplest_catalogue]]
// @test-link [[rule_registry_entry_contract]]
// @test-link [[api_registry_entry_interfaces]]
func TestRegisterCompleteCatalogue(t *testing.T) {
	s := set(t)
	if err := s.CheckComplete(); err != nil {
		t.Fatalf("the catalogue is incomplete: %v", err)
	}
	for _, c := range []struct {
		what  string
		names []string
		want  string
	}{
		{"components", s.Components.Names(), "database server"},
		{"segment kinds", s.SegmentKinds.Names(), "self_serve"},
		{"trait models", s.TraitModels.Names(), "asymmetric_stock linear_hazard monthly_calendar request_response steady_rate weekly_table"},
		{"sensors", s.Sensors.Names(), "host_metrics_basic"},
	} {
		if got := strings.Join(c.names, " "); got != c.want {
			t.Errorf("%s: %s, want %s", c.what, got, c.want)
		}
	}
	if err := Register(s); err == nil {
		t.Error("registering into a set that holds the entries: no error")
	}
}

// The ledger names its entry kinds by constants equal to their registry
// names: every constant has an entry, and every entry is named by one.
//
// @test-link [[module_content]]
// @test-link [[rule_ledger_append_only]]
func TestLedgerEntryKindsAreTheLedgersConstants(t *testing.T) {
	constants := []string{ledger.KindSubscriptionRevenue, ledger.KindHostingCharge, ledger.KindRecurringExpense}
	slices.Sort(constants)
	if got := set(t).LedgerEntryKinds.Names(); !slices.Equal(got, constants) {
		t.Fatalf("ledger entry kinds %v, the ledger's constants %v", got, constants)
	}
}

// v0.1's notice kinds are those of MS §11.7.
//
// @test-link [[module_content]]
// @test-link [[rule_notice_kinds]]
func TestNoticeKinds(t *testing.T) {
	want := []string{"action_completed", "action_started", "billing", "customers_lost", "customers_won",
		"game_ended", "game_started", "objective_failed", "objective_met"}
	if got := set(t).NoticeKinds.Names(); !slices.Equal(got, want) {
		t.Fatalf("notice kinds %v, want %v", got, want)
	}
}

// Each component's defaults are MS §11.1's, read into its box spec.
//
// @test-link [[req_simplest_catalogue]]
// @test-link [[api_registry_entry_interfaces]]
func TestComponentDefaults(t *testing.T) {
	s := set(t)
	for name, want := range map[string]registry.BoxSpec{
		"server":   {BootTime: 60 * time.Second, BaseMemMB: 512, MemPerInflightMB: 2, MaxQueue: 500},
		"database": {BootTime: 120 * time.Second, BaseMemMB: 512, MemPerInflightMB: 8, MaxQueue: 100},
	} {
		e, err := s.Components.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := e.Impl.Box(check(t, e.Params, block(nil))); got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	e, _ := s.Components.Lookup("server")
	got := e.Impl.Box(check(t, e.Params, block(map[string]registry.Raw{
		"boot_time": str("90s"), "base_mem_mb": num("1024"), "mem_per_inflight_mb": num("4"), "max_queue": num("50"),
	})))
	if want := (registry.BoxSpec{BootTime: 90 * time.Second, BaseMemMB: 1024, MemPerInflightMB: 4, MaxQueue: 50}); got != want {
		t.Errorf("server with every parameter set: %+v, want %+v", got, want)
	}
}

// The segment kind reads its own parameters.
//
// @test-link [[api_registry_entry_interfaces]]
func TestSelfServeSegment(t *testing.T) {
	k, err := set(t).SegmentKinds.Lookup("self_serve")
	if err != nil {
		t.Fatal(err)
	}
	got := k.Impl.Segment(check(t, k.Params, block(map[string]registry.Raw{
		"initial_customers": num("10"), "price_per_month": str("49.00"), "utc_offset": str("-05:30"),
	})))
	if want := (registry.SegmentSpec{InitialCustomers: 10, PricePerMonth: 49 * money.MicrosPerUnit, UTCOffset: -330}); got != want {
		t.Fatalf("%+v, want %+v", got, want)
	}
}

// Each trait model entry builds the model's parameter struct from its
// registry values, its defaults equal to customers' own; a segment without
// market_size gets NoMarketSize.
//
// @test-link [[module_content]]
// @test-link [[rule_segment_traits_are_models]]
// @test-link [[module_customer_segment]]
func TestTraitModelDefaultsAreTheModels(t *testing.T) {
	s := set(t)
	defaults := func(name string) registry.Block {
		e := traitModel(t, s, name)
		return check(t, e.Params, block(nil))
	}
	if got, want := asymmetricStockParams(defaults("asymmetric_stock")), customers.DefaultAsymmetricStockParams(); got != want {
		t.Errorf("asymmetric_stock: %+v, want %+v", got, want)
	}
	if got, want := linearHazardParams(defaults("linear_hazard")), customers.DefaultLinearHazardParams(); got != want {
		t.Errorf("linear_hazard: %+v, want %+v", got, want)
	}
	got, want := steadyRateParams(defaults("steady_rate")), customers.DefaultSteadyRateParams()
	if got != want || got.MarketSize != customers.NoMarketSize {
		t.Errorf("steady_rate: %+v, want %+v with no market size", got, want)
	}

	e := traitModel(t, s, "steady_rate")
	set := steadyRateParams(check(t, e.Params, block(map[string]registry.Raw{
		"per_month": num("4"), "threshold": num("0.6"), "independent_share": num("0.1"), "market_size": num("200"),
	})))
	if want := (customers.SteadyRateParams{PerMonth: 4, Threshold: 0.6, IndependentShare: 0.1, MarketSize: 200}); set != want {
		t.Errorf("steady_rate with every parameter set: %+v, want %+v", set, want)
	}
	e = traitModel(t, s, "asymmetric_stock")
	sat, adequacy := e.Impl.(registry.SatisfactionModel).Satisfaction(check(t, e.Params, block(map[string]registry.Raw{
		"initial": num("0.5"), "adequacy": str("0.9"), "fall_time": str("30m"), "rise_time": str("2d"),
	})))
	if sat.Initial() != 0.5 || adequacy != 0.9 {
		t.Errorf("asymmetric_stock: initial %v, adequacy %v; want 0.5, 0.9", sat.Initial(), adequacy)
	}
	if p := asymmetricStockParams(check(t, e.Params, block(map[string]registry.Raw{"fall_time": str("30m"), "rise_time": str("2d")}))); p.FallTime != 30*time.Minute || p.RiseTime != 48*time.Hour {
		t.Errorf("asymmetric_stock durations: %+v", p)
	}

	// Every model with behaviour builds from its defaults.
	if m := traitModel(t, s, "linear_hazard").Impl.(registry.ChurnModel).Churn(defaults("linear_hazard")); m == nil {
		t.Error("linear_hazard built no model")
	}
	if m := traitModel(t, s, "steady_rate").Impl.(registry.AcquisitionModel).Acquisition(defaults("steady_rate")); m == nil {
		t.Error("steady_rate built no model")
	}
}

func hourList(values ...string) registry.Raw {
	r := registry.Raw{Kind: registry.RawList}
	for _, v := range values {
		r.Items = append(r.Items, num(v))
	}
	return r
}

// weekly_table reads its two 24-value lists into the model, the weekdays
// Monday to Friday and the weekend on Saturday and Sunday.
//
// @test-link [[rule_segment_traits_are_models]]
// @test-link [[api_registry_entry_interfaces]]
func TestWeeklyTableBuildsTheModel(t *testing.T) {
	e := traitModel(t, set(t), "weekly_table")
	weekdays, weekend := make([]string, 24), make([]string, 24)
	for h := range 24 {
		weekdays[h], weekend[h] = "0", "0"
	}
	weekdays[10], weekend[10] = "1", "0.25"
	a := e.Impl.(registry.ActivityModel).Activity(check(t, e.Params, block(map[string]registry.Raw{
		"weekdays": hourList(weekdays...), "weekend": hourList(weekend...),
	})))
	monday := time.Date(2027, 1, 4, 10, 30, 0, 0, time.UTC)
	if got := a.Level(monday); got != 1 {
		t.Errorf("Monday 10:30: %v, want 1", got)
	}
	if got := a.Level(monday.AddDate(0, 0, 5)); got != 0.25 {
		t.Errorf("Saturday 10:30: %v, want 0.25", got)
	}
	if got := a.Level(monday.Add(time.Hour)); got != 0 {
		t.Errorf("Monday 11:30: %v, want 0", got)
	}
	if _, errs := e.Params.Check(block(nil)); len(errs) != 2 {
		t.Errorf("no tables: %v, want both required", errs)
	}
}

// request_response reads the journey, a step's calls defaulting to 1.
//
// @test-link [[api_registry_entry_interfaces]]
func TestRequestResponseJourney(t *testing.T) {
	e := traitModel(t, set(t), "request_response")
	step := func(box, cpu string, calls ...string) registry.Raw {
		f := map[string]registry.Raw{"box": str(box), "cpu_ms": num(cpu)}
		if calls != nil {
			f["calls"] = num(calls[0])
		}
		return block(f)
	}
	got := e.Impl.(registry.JourneyModel).Journey(check(t, e.Params, block(map[string]registry.Raw{
		"requests_per_customer_per_second": num("0.5"), "apdex_t": str("500ms"), "timeout": str("30s"),
		"steps": {Kind: registry.RawList, Items: []registry.Raw{step("app", "40"), step("db", "4", "3")}},
	})))
	want := registry.Journey{
		RequestsPerCustomerPerSecond: 0.5, ApdexT: 500 * time.Millisecond, Timeout: 30 * time.Second,
		Steps: []registry.JourneyStep{{Box: "app", CPUms: 40, Calls: 1}, {Box: "db", CPUms: 4, Calls: 3}},
	}
	if got.RequestsPerCustomerPerSecond != want.RequestsPerCustomerPerSecond || got.ApdexT != want.ApdexT ||
		got.Timeout != want.Timeout || !slices.Equal(got.Steps, want.Steps) {
		t.Fatalf("%+v, want %+v", got, want)
	}
}

// host_metrics_basic gives cpu and mem as integer percents rounded half up
// over the minute's ticks the box was up, mem capped at 100, and no data
// for both when the box was never up in the minute.
//
// @test-link [[rule_host_metrics_basic_sensor]]
// @test-link [[rule_absent_data_is_data]]
// @test-link [[api_registry_entry_interfaces]]
func TestHostMetricsBasic(t *testing.T) {
	e, err := set(t).Sensors.Lookup("host_metrics_basic")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(e.Impl.Observables(), " "); got != "cpu mem" {
		t.Fatalf("observables %q, want cpu mem", got)
	}
	r := func(v int64) registry.Reading { return registry.Reading{Value: v, Data: true} }
	for _, c := range []struct {
		what string
		m    registry.BoxMinute
		want []registry.Reading
	}{
		{"down the whole minute", registry.BoxMinute{Up: 0, BusySum: 0, MemShareSum: 0}, []registry.Reading{{}, {}}},
		{"up the whole minute", registry.BoxMinute{Up: 60, BusySum: 30, MemShareSum: 15}, []registry.Reading{r(50), r(25)}},
		{"half up rounds up", registry.BoxMinute{Up: 8, BusySum: 1, MemShareSum: 0.04}, []registry.Reading{r(13), r(1)}},
		{"below half rounds down", registry.BoxMinute{Up: 1, BusySum: 0.124, MemShareSum: 0.004}, []registry.Reading{r(12), r(0)}},
		{"up part of the minute: the mean over its up ticks", registry.BoxMinute{Up: 20, BusySum: 20, MemShareSum: 10}, []registry.Reading{r(100), r(50)}},
		{"mem capped at 100", registry.BoxMinute{Up: 2, BusySum: 2, MemShareSum: 2.5}, []registry.Reading{r(100), r(100)}},
	} {
		if got := e.Impl.Sample(c.m); !slices.Equal(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.what, got, c.want)
		}
	}
}

// A model's default duration is written as a scenario writes it, and reads
// back as the same duration.
func TestDurationText(t *testing.T) {
	for d, want := range map[time.Duration]string{
		time.Hour: "1h", 72 * time.Hour: "3d", 90 * time.Minute: "1h30m", 25*time.Hour + time.Second: "1d1h1s",
	} {
		if got := durationText(d); got != want {
			t.Errorf("durationText(%s) = %q, want %q", d, got, want)
		}
	}
}
