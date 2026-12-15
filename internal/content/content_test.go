package content

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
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
		{"components", s.Components.Names(), "database object_storage server"},
		{"segment kinds", s.SegmentKinds.Names(), "contract self_serve"},
		{"trait models", s.TraitModels.Names(), "anniversary asymmetric_stock bass contract_invoice delayed_signals journey_mix linear_hazard logistic_renewal monthly_calendar none peak_end remembered_hazard request_response steady_rate weekly_table"},
		{"sensors", s.Sensors.Names(), "hardware_health host_metrics_basic"},
		{"actions", s.Actions.Names(), "accept_offer backup decline_offer go_on_site install_part open_ticket order_part rebuild_array resize restart restore set_policy swap_part"},
		{"event kinds", s.EventKinds.Names(), "backup_broken catalogue_change crash data_deleted marketing_push network_outage opportunity part_failure power_cut ransomware region_outage"},
		{"event timings", s.EventTimings.Names(), "at background when window"},
		{"objectives", s.Objectives.Names(), "account_renews customer_count customers_lost_at_most keep_cash_above mrr_at_least push_prospects_lost_at_most rpo_met rto_met survive"},
		{"part kinds", s.PartKinds.Names(), "disk enclosure isp_line psu removable_disk support_contract switch ups"},
		{"array levels", s.ArrayLevels.Names(), "raid1 raid5 single"},
		{"site kinds", s.SiteKinds.Names(), "office shared"},
		{"supplier kinds", s.SupplierKinds.Names(), "isp landlord vendor"},
		{"workload drivers", s.WorkloadDrivers.Names(), "per_active_customer scheduled steady"},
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
// @test-link [[rule_new_ledger_entry_kinds]]
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[rule_cloud_storage_billing]]
// @test-link [[rule_egress_charged]]
func TestLedgerEntryKindsAreTheLedgersConstants(t *testing.T) {
	constants := []ledger.EntryKind{ledger.KindSubscriptionRevenue, ledger.KindHostingCharge, ledger.KindRecurringExpense,
		ledger.KindInvoicePayment, ledger.KindRefund, ledger.KindOfferPayment,
		ledger.KindHardwarePurchase, ledger.KindTravel, ledger.KindRemoteHandsFee, ledger.KindContractorFee, ledger.KindServiceFee,
		ledger.KindStorage, ledger.KindEgress, ledger.KindCourier}
	names := make([]string, len(constants))
	for i, c := range constants {
		names[i] = string(c)
	}
	slices.Sort(names)
	if got := set(t).LedgerEntryKinds.Names(); !slices.Equal(got, names) {
		t.Fatalf("ledger entry kinds %v, the ledger's constants %v", got, names)
	}
}

// The notice kinds are those of MS §11.7, v0.3's, v0.4's and v0.5's.
//
// @test-link [[module_content]]
// @test-link [[rule_backup_notices]]
// @test-link [[rule_notice_kinds]]
// @test-link [[rule_hardware_notice_kinds]]
func TestNoticeKinds(t *testing.T) {
	want := []string{"account_lost", "account_renewed", "action_completed", "action_started", "arrived_on_site", "billing", "customers_lost", "customers_won",
		"game_ended", "game_started", "marketing_push_announced", "marketing_push_started", "objective_failed", "objective_met",
		"offer_accepted", "offer_declined", "offer_lapsed", "offer_received",
		"refund_requested", "renewal_upcoming", "segment_activated", "social_spike", "support_tickets",
		"action_failed", "rebuild_failed", "rebuild_finished", "rebuild_started", "reinstall_finished",
		"ticket_opened", "ticket_resolved", "ticket_updated",
		"parts_delivered", "part_swapped", "part_installed", "line_installed", "backup_failed",
		"shipping_stopped", "shipping_caught_up", "test_finished", "restore_started", "restore_paused", "restore_resumed",
		"restore_finished", "restore_failed", "box_encrypted", "data_lost", "region_outage"}
	slices.Sort(want)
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

// self_serve takes the signals trait, none by default or delayed_signals,
// and no renewal;
// its journey is request_response or journey_mix.
//
// @test-link [[rule_traits_renewal_and_signals]]
// @test-link [[rule_segment_traits_are_models]]
func TestSelfServeTraits(t *testing.T) {
	k, err := set(t).SegmentKinds.Lookup("self_serve")
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string]registry.TraitRule{}
	for _, r := range k.Impl.Traits() {
		rules[r.Trait] = r
	}
	if r, ok := rules[registry.TraitSignals]; !ok || r.Required || r.Default != "none" || !slices.Equal(r.Models, []string{"none", "delayed_signals"}) {
		t.Errorf("signals: %+v, want optional, none by default", r)
	}
	if _, ok := rules[registry.TraitRenewal]; ok {
		t.Error("self_serve takes a renewal trait")
	}
	if r := rules[registry.TraitJourney]; !slices.Equal(r.Models, []string{"request_response", "journey_mix"}) {
		t.Errorf("journey models %v", r.Models)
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

// v0.3's customer models: peak_end's defaults are customers' own and its
// stock asymmetric_stock's; remembered_hazard takes linear_hazard's
// parameters and defaults; bass requires market_size.
//
// @test-link [[module_content]]
// @test-link [[rule_remembered_satisfaction]]
// @test-link [[rule_remembered_hazard_churn]]
// @test-link [[rule_bass_acquisition]]
func TestPeakEndAndRememberedHazardEntries(t *testing.T) {
	s := set(t)
	defaults := func(name string) registry.Block {
		return check(t, traitModel(t, s, name).Params, block(nil))
	}
	if got, want := peakEndParams(defaults("peak_end")), customers.DefaultPeakEndParams(); got != want {
		t.Errorf("peak_end: %+v, want %+v", got, want)
	}
	e := traitModel(t, s, "peak_end")
	sat, adequacy := e.Impl.(registry.SatisfactionModel).Satisfaction(check(t, e.Params, block(map[string]registry.Raw{
		"initial": num("0.6"), "adequacy": num("0.9"), "patience": num("5"), "worst_half_life": str("2h"),
	})))
	if sat.Initial() != 0.6 || adequacy != 0.9 {
		t.Errorf("peak_end: initial %v, adequacy %v; want 0.6, 0.9", sat.Initial(), adequacy)
	}
	if got, want := linearHazardParams(defaults("remembered_hazard")), customers.DefaultLinearHazardParams(); got != want {
		t.Errorf("remembered_hazard: %+v, want %+v", got, want)
	}
	if m := traitModel(t, s, "remembered_hazard").Impl.(registry.ChurnModel).Churn(defaults("remembered_hazard")); m == nil {
		t.Error("remembered_hazard built no model")
	}
	e = traitModel(t, s, "bass")
	b := bassParams(check(t, e.Params, block(map[string]registry.Raw{"market_size": num("500")})))
	if want := (customers.BassParams{MarketSize: 500, Innovation: customers.DefaultInnovation, Imitation: customers.DefaultImitation}); b != want {
		t.Errorf("bass: %+v, want %+v", b, want)
	}
	if m := e.Impl.(registry.AcquisitionModel).Acquisition(check(t, e.Params, block(map[string]registry.Raw{"market_size": num("500")}))); m == nil {
		t.Error("bass built no model")
	}
	if _, errs := e.Params.Check(block(nil)); len(errs) == 0 {
		t.Error("bass without market_size checked")
	}
	lin, rem := traitModel(t, s, "linear_hazard").Params, traitModel(t, s, "remembered_hazard").Params
	if len(lin) != len(rem) || lin[0].Doc == rem[0].Doc {
		t.Errorf("remembered_hazard's parameters %+v; want linear_hazard's, its threshold on R", rem)
	}
	for i := range lin {
		if lin[i].Name != rem[i].Name || lin[i].Default != rem[i].Default || lin[i].Min != rem[i].Min || lin[i].Max != rem[i].Max {
			t.Errorf("parameter %d: %+v; want %+v", i, rem[i], lin[i])
		}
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

// request_response reads its one journey, of weight 1, a step's calls
// defaulting to 1.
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
	all := e.Impl.(registry.JourneyModel).Journeys(check(t, e.Params, block(map[string]registry.Raw{
		"requests_per_customer_per_second": num("0.5"), "apdex_t": str("500ms"), "timeout": str("30s"),
		"steps": {Kind: registry.RawList, Items: []registry.Raw{step("app", "40"), step("db", "4", "3")}},
	})))
	if len(all) != 1 {
		t.Fatalf("%d journeys, want 1", len(all))
	}
	want := registry.Journey{
		Weight: 1, RequestsPerCustomerPerSecond: 0.5, ApdexT: 500 * time.Millisecond, Timeout: 30 * time.Second,
		Steps: []registry.JourneyStep{
			{ID: "app", Caller: -1, Box: "app", CPUms: 40, Calls: 1, IOKB: 16},
			{ID: "db", Caller: 0, Box: "db", CPUms: 4, Calls: 3, IOKB: 16},
		},
		Requires: -1,
	}
	if !journeyEqual(all[0], want) {
		t.Fatalf("%+v, want %+v", all[0], want)
	}
}

func journeyEqual(a, b registry.Journey) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Weight == b.Weight &&
		a.RequestsPerCustomerPerSecond == b.RequestsPerCustomerPerSecond && a.ApdexT == b.ApdexT &&
		a.Timeout == b.Timeout && slices.Equal(a.Steps, b.Steps) && a.Requires == b.Requires
}

// journey_mix reads its journeys in file order, each with its id, label
// and weight, the weight defaulting to 1, and the journey it requires
// resolved to its index; the cap on journeys is the scenario's.
//
// @test-link [[rule_journey_mix_model]]
// @test-link [[api_registry_entry_interfaces]]
// @test-link [[specification_scenario_journey_requires]]
func TestJourneyMixJourneys(t *testing.T) {
	e := traitModel(t, set(t), "journey_mix")
	journey := func(id, weight string, requires ...string) registry.Raw {
		f := map[string]registry.Raw{
			"id": str(id), "label": str("The " + id), "requests_per_customer_per_second": num("0.4"),
			"apdex_t": str("300ms"), "timeout": str("10s"),
			"steps": {Kind: registry.RawList, Items: []registry.Raw{block(map[string]registry.Raw{"box": str("app"), "cpu_ms": num("20")})}},
		}
		if weight != "" {
			f["weight"] = num(weight)
		}
		for _, r := range requires {
			f["requires"] = str(r)
		}
		return block(f)
	}
	list := func(items ...registry.Raw) registry.Raw {
		return block(map[string]registry.Raw{"journeys": {Kind: registry.RawList, Items: items}})
	}
	got := e.Impl.(registry.JourneyModel).Journeys(check(t, e.Params, list(journey("browse", "", "login"), journey("export", "3"), journey("login", ""))))
	steps := []registry.JourneyStep{{ID: "app", Caller: -1, Box: "app", CPUms: 20, Calls: 1, IOKB: 16}}
	want := []registry.Journey{
		{ID: "browse", Label: "The browse", Weight: 1, RequestsPerCustomerPerSecond: 0.4, ApdexT: 300 * time.Millisecond, Timeout: 10 * time.Second, Steps: steps, Requires: 2},
		{ID: "export", Label: "The export", Weight: 3, RequestsPerCustomerPerSecond: 0.4, ApdexT: 300 * time.Millisecond, Timeout: 10 * time.Second, Steps: steps, Requires: -1},
		{ID: "login", Label: "The login", Weight: 1, RequestsPerCustomerPerSecond: 0.4, ApdexT: 300 * time.Millisecond, Timeout: 10 * time.Second, Steps: steps, Requires: -1},
	}
	if len(got) != len(want) || !journeyEqual(got[0], want[0]) || !journeyEqual(got[1], want[1]) || !journeyEqual(got[2], want[2]) {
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

// fakeGame is a game of boxes in given states, recording the changes made.
type fakeGame struct {
	// hw are the orders, swaps, installs and subscriptions made, in words.
	hw      []string
	states  []registry.BoxState
	changes []registry.BoxChange
	pushes  []fakePush
	offers  int
	// failed are the parts' failed flags; fails the parts FailPart was
	// called on.
	failed []bool
	fails  []int
	// models are the shop changes ChangeModel was called with.
	models []fakeModelChange
	// cuts are the power cuts CutPower was given; cutEffect what it says.
	cuts      []fakeCut
	cutEffect bool
	// losses are the data-loss events fired, in words.
	losses []string
	// outages are the outages StartOutage was given, as cuts.
	outages []fakeCut
	// unanswered are the boxes that do not answer the player; failures the
	// action_failed reasons given; rebuilds the boxes RebuildArray was
	// called on.
	unanswered map[int]bool
	failures   []string
	rebuilds   []int
	restores   []int
	// trips are the sites GoOnSite was given.
	trips []int
	// tickets are the parts and abouts OpenTicket was given.
	tickets []fakeTicket
}

type fakeTicket struct {
	part  int
	about string
}

func (g *fakeGame) OpenTicket(part int, about string) {
	g.tickets = append(g.tickets, fakeTicket{part, about})
}

func (g *fakeGame) Answers(box int) bool                { return !g.unanswered[box] }
func (g *fakeGame) ActionFailed(box int, reason string) { g.failures = append(g.failures, reason) }
func (g *fakeGame) RebuildArray(box int)                { g.rebuilds = append(g.rebuilds, box) }
func (g *fakeGame) Restore(box int, _ registry.Block)   { g.restores = append(g.restores, box) }

type fakeCut struct {
	site int
	d    registry.DurationRange
}

type fakeModelChange struct {
	model string
	c     registry.ModelChange
}

func (g *fakeGame) ChangeModel(model string, c registry.ModelChange) {
	g.models = append(g.models, fakeModelChange{model, c})
}

type fakePush struct {
	segment int
	p       registry.Push
}

func (g *fakeGame) StartPush(segment int, p registry.Push) {
	g.pushes = append(g.pushes, fakePush{segment, p})
}

func (g *fakeGame) Tick() int64                          { return 100 }
func (g *fakeGame) BoxState(box int) registry.BoxState   { return g.states[box] }
func (g *fakeGame) BoxSize(int) string                   { return "vm-1" }
func (g *fakeGame) BootTime(int) time.Duration           { return 90 * time.Second }
func (g *fakeGame) Change(box int, c registry.BoxChange) { g.changes = append(g.changes, c) }
func (g *fakeGame) OpenOffer()                           { g.offers++ }
func (g *fakeGame) FailPart(part int) bool {
	g.fails = append(g.fails, part)
	was := g.failed[part]
	g.failed[part] = true
	return !was
}
func (g *fakeGame) ReplacePart(int, string)                                 { panic("not used") }
func (g *fakeGame) RestorePart(int)                                         { panic("not used") }
func (g *fakeGame) InstallPart(string, registry.PartPlace, int, string) int { panic("not used") }
func (g *fakeGame) CutPower(site int, d registry.DurationRange) bool {
	g.cuts = append(g.cuts, fakeCut{site, d})
	return g.cutEffect
}
func (g *fakeGame) StartOutage(site int, d registry.DurationRange) bool {
	g.outages = append(g.outages, fakeCut{site, d})
	return g.cutEffect
}
func (g *fakeGame) DeleteData(data int, share float64, noticed bool) bool {
	g.losses = append(g.losses, fmt.Sprintf("delete %d %v %v", data, share, noticed))
	return true
}
func (g *fakeGame) Ransomware() bool {
	g.losses = append(g.losses, "ransomware")
	return true
}
func (g *fakeGame) RegionOutage(d registry.DurationRange, dataLost bool) bool {
	g.losses = append(g.losses, fmt.Sprintf("region %v %v", d.From, dataLost))
	return true
}
func (g *fakeGame) BreakBackup(target int) bool {
	g.losses = append(g.losses, fmt.Sprintf("break %d", target))
	return true
}
func (g *fakeGame) GoOnSite(site int) { g.trips = append(g.trips, site) }
func (g *fakeGame) OrderPart(site int, model string, count int64) {
	g.hw = append(g.hw, fmt.Sprintf("order %d %s %d", site, model, count))
}
func (g *fakeGame) SwapPart(part int, model, by string) {
	g.hw = append(g.hw, fmt.Sprintf("swap %d %s %s", part, model, by))
}
func (g *fakeGame) InstallSpare(place registry.PartPlace, at int, model, by string) {
	g.hw = append(g.hw, fmt.Sprintf("install %v %d %s %s", place, at, model, by))
}
func (g *fakeGame) SubscribeLine(site int, model string) {
	g.hw = append(g.hw, fmt.Sprintf("subscribe %d %s", site, model))
}

// fakeView is a hardware view: the player on site at, −1 for none, and
// travelling to dest when travelling; the models, the site's shelf and
// stock per model, the free places per part kind, the part's model, and
// whether network gear is held (an office) and an action awaits; part 0
// supplied when supplied, with a ticket open when open.
type fakeView struct {
	at, dest       int
	travelling     bool
	models         []registry.ModelFacts
	spares         map[string]int64
	stock          map[string]int64
	free           map[string]int
	partModel      string
	shared         bool
	awaiting       bool
	supplied, open bool
}

func (v fakeView) PlayerSite() int                                 { return v.at }
func (v fakeView) Trip() (int, bool)                               { return v.dest, v.travelling }
func (v fakeView) SiteOf(registry.TargetKind, int) int             { return 0 }
func (v fakeView) Models() []registry.ModelFacts                   { return v.models }
func (v fakeView) PartModel(int) string                            { return v.partModel }
func (v fakeView) Spares(_ int, model string) int64                { return v.spares[model] }
func (v fakeView) Stock(_ int, model string) int64                 { return v.stock[model] }
func (v fakeView) Free(_ registry.TargetKind, _ int, k string) int { return v.free[k] }
func (v fakeView) Awaiting(registry.TargetKind, int) bool          { return v.awaiting }
func (v fakeView) Holds(_ int, model string) bool {
	for _, m := range v.models {
		if m.ID == model {
			return !v.shared || (m.Kind != "switch" && m.Kind != "isp_line")
		}
	}
	return false
}

func (v fakeView) Supplied(part int) bool   { return part == 0 && v.supplied }
func (v fakeView) TicketOpen(part int) bool { return part == 0 && v.open }

// open_ticket targets a part, offered on a part with a supplier and no
// ticket open on it; its effect opens a ticket, about recorded when given.
//
// @test-link [[rule_open_ticket_action]]
// @test-link [[api_hardware_action_entries]]
// @test-link [[rule_listing_target_kind]]
func TestOpenTicket(t *testing.T) {
	s := set(t)
	e, err := s.Actions.Lookup("open_ticket")
	if err != nil {
		t.Fatal(err)
	}
	h, ok := e.Impl.(registry.HardwareAction)
	if !ok || !slices.Equal(h.Targets(), []registry.TargetKind{registry.TargetPart}) || h.Available(false) {
		t.Fatalf("open_ticket: a hardware action %v, targets %v", ok, h.Targets())
	}
	for _, c := range []struct {
		v    fakeView
		part int
		want bool
	}{
		{fakeView{at: -1, supplied: true}, 0, true},
		{fakeView{at: 0, supplied: true, travelling: true}, 0, true},
		{fakeView{at: -1, supplied: true, open: true}, 0, false},
		{fakeView{at: -1}, 0, false},
		{fakeView{at: -1, supplied: true}, 1, false},
	} {
		if got := h.AvailableOn(c.v, registry.TargetPart, c.part); got != c.want {
			t.Errorf("%+v on part %d: available %v, want %v", c.v, c.part, got, c.want)
		}
	}
	g := &fakeGame{}
	h.ApplyOn(g, registry.TargetPart, 2, check(t, e.Params, block(nil)))
	h.ApplyOn(g, registry.TargetPart, 3, check(t, e.Params, block(map[string]registry.Raw{"about": str("slow")})))
	if want := []fakeTicket{{2, ""}, {3, "slow"}}; !slices.Equal(g.tickets, want) {
		t.Errorf("tickets %v, want %v", g.tickets, want)
	}
	if _, errs := e.Params.Check(block(map[string]registry.Raw{"about": str("broken")})); len(errs) == 0 {
		t.Error("about broken accepted")
	}
}

// go_on_site targets a site, offered when the player is neither travelling
// nor on it, and its effect is the trip there.
//
// @test-link [[rule_go_on_site_action]]
// @test-link [[rule_listing_target_kind]]
// @test-link [[api_hardware_action_entries]]
func TestGoOnSite(t *testing.T) {
	s := set(t)
	e, err := s.Actions.Lookup("go_on_site")
	if err != nil {
		t.Fatal(err)
	}
	h, ok := e.Impl.(registry.TripAction)
	if !ok || !slices.Equal(h.Targets(), []registry.TargetKind{registry.TargetSite}) || h.Available(false) {
		t.Fatalf("go_on_site: a trip %v, targets %v", ok, h.Targets())
	}
	for _, c := range []struct {
		v    fakeView
		want bool
	}{
		{fakeView{at: -1}, true},
		{fakeView{at: 1}, true},
		{fakeView{at: 0}, false},
		{fakeView{at: -1, dest: 1, travelling: true}, false},
		{fakeView{at: -1, dest: 0, travelling: true}, false},
	} {
		if got := h.AvailableOn(c.v, registry.TargetSite, 0); got != c.want {
			t.Errorf("%+v: available %v, want %v", c.v, got, c.want)
		}
	}
	g := &fakeGame{}
	h.ApplyOn(g, registry.TargetSite, 1, check(t, e.Params, block(nil)))
	if !slices.Equal(g.trips, []int{1}) {
		t.Errorf("trips %v", g.trips)
	}
}

var allStates = []registry.BoxState{registry.BoxUp, registry.BoxDown, registry.BoxRestarting, registry.BoxResizing}

// Each action's precondition depends only on the player's own action in
// progress (an array action's: their rebuild or reinstall): by its
// signature it reads nothing else, so a box up, down or restarting after
// running out of memory gets the same answer. Its effect changes the box
// for its boot time, a resize to the new size; a restart of a box that
// does not answer changes nothing and fails as unreachable; rebuild_array
// hands the box to the game's rebuild.
//
// @test-link [[rule_restart_action]]
// @test-link [[rule_restart_on_a_site_box]]
// @test-link [[rule_rebuild_array_action]]
// @test-link [[rule_resize_action]]
// @test-link [[api_registry_entry_interfaces]]
// @test-link [[api_entry_state_access]]
func TestActions(t *testing.T) {
	s := set(t)
	if got := strings.Join(s.Actions.Names(), " "); got != "accept_offer backup decline_offer go_on_site install_part open_ticket order_part rebuild_array resize restart restore set_policy swap_part" {
		t.Fatalf("actions %q", got)
	}
	r, _ := s.Actions.Lookup("restart")
	g := &fakeGame{states: []registry.BoxState{registry.BoxDown}, unanswered: map[int]bool{0: true}}
	r.Impl.Apply(g, 0, check(t, r.Params, block(nil)))
	if len(g.changes) != 0 || !slices.Equal(g.failures, []string{registry.ReasonUnreachable}) {
		t.Errorf("restart of a box that does not answer: changes %+v, failures %v; want none, unreachable", g.changes, g.failures)
	}
	rb, _ := s.Actions.Lookup("rebuild_array")
	if _, ok := rb.Impl.(registry.ArrayAction); !ok {
		t.Error("rebuild_array is not an array action")
	}
	g = &fakeGame{states: []registry.BoxState{registry.BoxUp, registry.BoxUp}}
	rb.Impl.Apply(g, 1, check(t, rb.Params, block(nil)))
	if len(g.changes) != 0 || !slices.Equal(g.rebuilds, []int{1}) {
		t.Errorf("rebuild_array: changes %+v, rebuilds %v; want none, box 1", g.changes, g.rebuilds)
	}
	for _, name := range s.Actions.Names() {
		a, _ := s.Actions.Lookup(name)
		if _, ok := a.Impl.(registry.HardwareAction); ok {
			continue // TestGoOnSite
		}
		if answer, ok := a.Impl.(registry.OfferAction); ok {
			// An answer's precondition is its offer's being open, read by
			// the listing; it answers whatever the boxes do.
			if !answer.Available(false) || !answer.Available(true) || answer.Accepts() != (name == "accept_offer") {
				t.Errorf("%s: available %v, %v, accepts %v", name, answer.Available(false), answer.Available(true), answer.Accepts())
			}
			continue
		}
		if _, ok := a.Impl.(registry.PolicyAction); ok {
			// A policy's settings are the player's own: no box action bears
			// on them.
			if !a.Impl.Available(false) || !a.Impl.Available(true) {
				t.Errorf("%s: available %v, %v", name, a.Impl.Available(false), a.Impl.Available(true))
			}
			continue
		}
		if _, ok := a.Impl.(registry.RestoreAction); ok {
			// The state refuses what a restore cannot take (TestRestoreAction).
			if !a.Impl.Available(false) || !a.Impl.Available(true) {
				t.Errorf("%s: available %v, %v", name, a.Impl.Available(false), a.Impl.Available(true))
			}
			continue
		}
		if !a.Impl.Available(false) || a.Impl.Available(true) {
			t.Errorf("%s: available %v without and %v with the player's own action in progress; want true, false",
				name, a.Impl.Available(false), a.Impl.Available(true))
		}
	}
	for _, st := range allStates {
		r, _ := s.Actions.Lookup("restart")
		g := &fakeGame{states: []registry.BoxState{st}}
		r.Impl.Apply(g, 0, check(t, r.Params, block(nil)))
		if want := []registry.BoxChange{{To: registry.BoxRestarting, For: 90 * time.Second}}; !slices.Equal(g.changes, want) {
			t.Errorf("restart on a box %v: %+v, want %+v", st, g.changes, want)
		}
		z, _ := s.Actions.Lookup("resize")
		g = &fakeGame{states: []registry.BoxState{st}}
		z.Impl.Apply(g, 0, check(t, z.Params, block(map[string]registry.Raw{"size": str("vm-2")})))
		if want := []registry.BoxChange{{To: registry.BoxResizing, For: 90 * time.Second, Size: "vm-2"}}; !slices.Equal(g.changes, want) {
			t.Errorf("resize on a box %v: %+v, want %+v", st, g.changes, want)
		}
	}
	z, _ := s.Actions.Lookup("resize")
	if _, errs := z.Params.Check(block(nil)); len(errs) != 1 {
		t.Errorf("resize without a size: %v, want it required", errs)
	}
}

// A crash on an up box puts it down, back up recover_after later with auto
// recovery and with no return with manual; on a box that is not up it
// changes nothing and fires without effect.
//
// @test-link [[rule_crash_event]]
// @test-link [[api_registry_entry_interfaces]]
func TestCrash(t *testing.T) {
	e, err := set(t).EventKinds.Lookup("crash")
	if err != nil {
		t.Fatal(err)
	}
	auto := check(t, e.Params, block(map[string]registry.Raw{"recovery": str("auto"), "recover_after": str("25m")}))
	manual := check(t, e.Params, block(map[string]registry.Raw{"recovery": str("manual")}))
	for _, c := range []struct {
		what string
		p    registry.Block
		want registry.BoxChange
	}{
		{"auto", auto, registry.BoxChange{To: registry.BoxDown, For: 25 * time.Minute}},
		{"manual", manual, registry.BoxChange{To: registry.BoxDown}},
	} {
		g := &fakeGame{states: []registry.BoxState{registry.BoxDown, registry.BoxUp}}
		if !e.Impl.Fire(g, 1, c.p) || !slices.Equal(g.changes, []registry.BoxChange{c.want}) {
			t.Errorf("%s crash on an up box: changes %+v, want %+v with effect", c.what, g.changes, c.want)
		}
	}
	for _, st := range allStates[1:] {
		g := &fakeGame{states: []registry.BoxState{st}}
		if e.Impl.Fire(g, 0, auto) || g.changes != nil {
			t.Errorf("crash on a box %v: effect, or changes %+v", st, g.changes)
		}
	}
}

// A part_failure targets a part, declares felt or unnoticed, and fails its
// part through the game; on a part already failed it fires without effect.
//
// @test-link [[rule_part_failure_event]]
// @test-link [[rule_event_target_and_expect_by_kind]]
// @test-link [[api_hardware_game_surface]]
func TestPartFailure(t *testing.T) {
	e, err := set(t).EventKinds.Lookup("part_failure")
	if err != nil {
		t.Fatal(err)
	}
	if e.Impl.Target() != registry.TargetPart || !slices.Equal(e.Impl.Expects(), []string{"felt", "unnoticed"}) {
		t.Fatalf("target %v, expects %v", e.Impl.Target(), e.Impl.Expects())
	}
	g := &fakeGame{failed: []bool{false, true}}
	if !e.Impl.Fire(g, 0, nil) || !g.failed[0] {
		t.Errorf("on a working part: no effect, or not failed")
	}
	if e.Impl.Fire(g, 1, nil) {
		t.Errorf("on a failed part: fired with effect")
	}
	if !slices.Equal(g.fails, []int{0, 1}) || g.changes != nil {
		t.Errorf("FailPart called on %v, changes %+v; want 0 then 1, no change", g.fails, g.changes)
	}
}

// A catalogue_change acts on nothing, is expected unnoticed, and sets on
// its model each of price, lead_time, shop and reason it gives, the others
// left as they are; it fires with effect whatever it sets. Its model is
// required; its fields are each optional, stage 3 requiring one.
//
// @test-link [[rule_catalogue_change_event]]
// @test-link [[rule_event_declares_felt_or_unnoticed]]
// @test-link [[specification_shop_state]]
func TestCatalogueChange(t *testing.T) {
	e, err := set(t).EventKinds.Lookup("catalogue_change")
	if err != nil {
		t.Fatal(err)
	}
	if e.Impl.Target() != registry.TargetNone || !slices.Equal(e.Impl.Expects(), []string{"unnoticed"}) {
		t.Fatalf("target %v, expects %v", e.Impl.Target(), e.Impl.Expects())
	}
	g := &fakeGame{}
	all := check(t, e.Params, block(map[string]registry.Raw{"model": str("hdd-4tb-nas"), "price": str("180.00"),
		"lead_time": str("21d"), "shop": str("more"), "reason": str("None in stock")}))
	if !e.Impl.Fire(g, -1, all) {
		t.Fatal("a catalogue_change fired without effect")
	}
	price := check(t, e.Params, block(map[string]registry.Raw{"model": str("psu-550w"), "price": str("0.00")}))
	if !e.Impl.Fire(g, -1, price) {
		t.Fatal("a catalogue_change setting only a price fired without effect")
	}
	if len(g.models) != 2 || g.changes != nil {
		t.Fatalf("changes %+v, box changes %+v; want two shop changes", g.models, g.changes)
	}
	c := g.models[0].c
	if g.models[0].model != "hdd-4tb-nas" || c.Price == nil || *c.Price != 180*money.MicrosPerUnit ||
		c.LeadTime == nil || *c.LeadTime != 21*24*time.Hour || c.Shop != "more" || c.Reason == nil || *c.Reason != "None in stock" {
		t.Errorf("every field: %s %+v", g.models[0].model, c)
	}
	c = g.models[1].c
	if g.models[1].model != "psu-550w" || c.Price == nil || *c.Price != 0 || c.LeadTime != nil || c.Shop != "" || c.Reason != nil {
		t.Errorf("a price only: %s %+v", g.models[1].model, c)
	}
	for _, raw := range []map[string]registry.Raw{
		{"price": str("1.00")},
		{"model": str("x"), "price": str("-1.00")},
		{"model": str("x"), "lead_time": str("366d")},
		{"model": str("x"), "shop": str("gone")},
	} {
		if _, errs := e.Params.Check(block(raw)); errs == nil {
			t.Errorf("%v accepted", raw)
		}
	}
}

// A power_cut targets a site, declares felt or unnoticed, and cuts its
// site's power for its duration, fixed or drawn, through the game, which
// says whether it had an effect.
//
// @test-link [[rule_power_cut_event]]
// @test-link [[rule_event_target_and_expect_by_kind]]
// @test-link [[api_hardware_game_surface]]
func TestPowerCut(t *testing.T) {
	e, err := set(t).EventKinds.Lookup("power_cut")
	if err != nil {
		t.Fatal(err)
	}
	if e.Impl.Target() != registry.TargetSite || !slices.Equal(e.Impl.Expects(), []string{"felt", "unnoticed"}) {
		t.Fatalf("target %v, expects %v", e.Impl.Target(), e.Impl.Expects())
	}
	b, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{
		"duration": {Kind: registry.RawBlock, Fields: map[string]registry.Raw{
			"from": {Kind: registry.RawString, Text: "10m"}, "to": {Kind: registry.RawString, Text: "2h"}}},
	}})
	if errs != nil {
		t.Fatal(errs)
	}
	d := registry.DurationRange{From: 10 * time.Minute, To: 2 * time.Hour}
	g := &fakeGame{cutEffect: true}
	if !e.Impl.Fire(g, 1, b) || !slices.Equal(g.cuts, []fakeCut{{1, d}}) {
		t.Errorf("Fire: cuts %+v, want site 1 for %+v, with effect", g.cuts, d)
	}
	g.cutEffect = false
	if e.Impl.Fire(g, 0, b) {
		t.Errorf("a cut the game says has no effect: fired with effect")
	}
	for _, bad := range []string{"30s", "8d"} {
		if _, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{
			"duration": {Kind: registry.RawString, Text: bad}}}); errs == nil {
			t.Errorf("duration %s: no error", bad)
		}
	}
	if _, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}); errs == nil {
		t.Errorf("no duration: no error")
	}
}

// A network_outage targets a site, declares felt or unnoticed, and starts
// its site's outage for its duration, fixed or drawn, through the game,
// which says whether it had an effect.
//
// @test-link [[rule_network_outage_event]]
// @test-link [[rule_event_target_and_expect_by_kind]]
// @test-link [[api_hardware_game_surface]]
func TestNetworkOutage(t *testing.T) {
	e, err := set(t).EventKinds.Lookup("network_outage")
	if err != nil {
		t.Fatal(err)
	}
	if e.Impl.Target() != registry.TargetSite || !slices.Equal(e.Impl.Expects(), []string{"felt", "unnoticed"}) {
		t.Fatalf("target %v, expects %v", e.Impl.Target(), e.Impl.Expects())
	}
	b, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{
		"duration": {Kind: registry.RawString, Text: "45m"},
	}})
	if errs != nil {
		t.Fatal(errs)
	}
	d := registry.DurationRange{From: 45 * time.Minute, To: 45 * time.Minute}
	g := &fakeGame{cutEffect: true}
	if !e.Impl.Fire(g, 1, b) || !slices.Equal(g.outages, []fakeCut{{1, d}}) || g.cuts != nil {
		t.Errorf("Fire: outages %+v, cuts %+v; want site 1 for %+v, with effect, no cut", g.outages, g.cuts, d)
	}
	g.cutEffect = false
	if e.Impl.Fire(g, 0, b) {
		t.Errorf("an outage the game says has no effect: fired with effect")
	}
	for _, bad := range []string{"30s", "8d"} {
		if _, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{
			"duration": {Kind: registry.RawString, Text: bad}}}); errs == nil {
			t.Errorf("duration %s: no error", bad)
		}
	}
}

// A marketing push targets a segment and is expected felt; it fires with
// effect by starting a push on its segment, with its parameters, defaults
// filled in; ahead is read with announce ahead only, and required then by
// stage 3, not by the block.
//
// @test-link [[req_marketing_pushes]]
// @test-link [[rule_push_announcement]]
// @test-link [[api_registry_entry_interfaces]]
func TestMarketingPush(t *testing.T) {
	e, err := set(t).EventKinds.Lookup("marketing_push")
	if err != nil {
		t.Fatal(err)
	}
	if e.Impl.Target() != registry.TargetSegment || !slices.Equal(e.Impl.Expects(), []string{"felt"}) {
		t.Fatalf("target %v, expects %v", e.Impl.Target(), e.Impl.Expects())
	}
	defaults := check(t, e.Params, block(map[string]registry.Raw{"prospects": num("6000"), "duration": str("1d")}))
	g := &fakeGame{}
	if !e.Impl.Fire(g, 2, defaults) {
		t.Fatal("a push fired without effect")
	}
	want := registry.Push{Prospects: 6000, Duration: 24 * time.Hour, VisitLength: 10 * time.Minute,
		Conversion: 0.1, MinApdex: 0.5, Announce: registry.AnnounceNone}
	if len(g.pushes) != 1 || g.pushes[0] != (fakePush{2, want}) || g.changes != nil {
		t.Fatalf("pushes %+v, changes %+v; want one %+v on segment 2", g.pushes, g.changes, want)
	}
	ahead := check(t, e.Params, block(map[string]registry.Raw{"prospects": num("10"), "duration": str("10m"),
		"announce": str("ahead"), "ahead": str("2d")}))
	if p := e.Impl.(registry.PushKind).Push(ahead); p.Announce != registry.AnnounceAhead || p.Ahead != 48*time.Hour {
		t.Errorf("announce ahead 2d read as %+v", p)
	}
	for _, raw := range []map[string]registry.Raw{
		{"duration": str("1d")},
		{"prospects": num("6000")},
		{"prospects": num("0"), "duration": str("1d")},
		{"prospects": num("100001"), "duration": str("1d")},
		{"prospects": num("10"), "duration": str("9m")},
		{"prospects": num("10"), "duration": str("31d")},
		{"prospects": num("10"), "duration": str("1d"), "visit_length": str("5h")},
		{"prospects": num("10"), "duration": str("1d"), "min_apdex": num("0.96")},
		{"prospects": num("10"), "duration": str("1d"), "announce": str("later")},
		{"prospects": num("10"), "duration": str("1d"), "announce": str("ahead"), "ahead": str("30m")},
	} {
		if _, errs := e.Params.Check(block(raw)); len(errs) == 0 {
			t.Errorf("%v: accepted", raw)
		}
	}
}

// at gives the instant's tick; window draws the same tick for the same seed
// and event, anywhere in its window, both ends included.
//
// @test-link [[rule_event_timing_fixed_or_windowed]]
// @test-link [[rule_seeded_random_streams]]
// @test-link [[api_registry_entry_interfaces]]
func TestTimings(t *testing.T) {
	s := set(t)
	at, _ := s.EventTimings.Lookup("at")
	window, _ := s.EventTimings.Lookup("window")
	start := time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	instant := time.Date(2027, 1, 12, 2, 0, 0, 0, time.UTC)
	if got := at.Impl.Ticks(registry.TimingInput{Seed: 4242, ID: "night-crash", Start: start, At: instant}); !slices.Equal(got, []int64{8*86400 + 2*3600}) {
		t.Errorf("at: ticks %v", got)
	}

	from, to := time.Date(2027, 1, 20, 9, 0, 0, 0, time.UTC), time.Date(2027, 1, 20, 14, 0, 0, 0, time.UTC)
	lo, hi := int64(16*86400+9*3600), int64(16*86400+14*3600)
	draw := func(seed uint64, id string, from, to time.Time) int64 {
		ticks := window.Impl.Ticks(registry.TimingInput{Seed: seed, ID: id, Start: start, From: from, To: to})
		if len(ticks) != 1 {
			t.Fatalf("window: ticks %v", ticks)
		}
		if want := rng.New(seed, "event:"+id).Between(seconds(start, from), seconds(start, to)); ticks[0] != want {
			t.Fatalf("window: tick %d, not the draw from event:%s, %d", ticks[0], id, want)
		}
		return ticks[0]
	}
	first := draw(4242, "day-crash", from, to)
	if first < lo || first > hi {
		t.Fatalf("window: tick %d outside [%d, %d]", first, lo, hi)
	}
	for range 3 {
		if got := draw(4242, "day-crash", from, to); got != first {
			t.Fatalf("window: tick %d, then %d for the same seed", first, got)
		}
	}
	if draw(4242, "other", from, to) == first && draw(4243, "day-crash", from, to) == first {
		t.Error("window: another seed and another event both draw the same tick")
	}
	// A window of two seconds: over seeds, both ends are drawn and nothing else.
	two := from.Add(time.Second)
	seen := map[int64]bool{}
	for seed := range uint64(64) {
		tick := draw(seed, "day-crash", from, two)
		if tick != lo && tick != lo+1 {
			t.Fatalf("seed %d: tick %d outside the two-second window", seed, tick)
		}
		seen[tick] = true
	}
	if !seen[lo] || !seen[lo+1] {
		t.Errorf("over 64 seeds, the ticks drawn were %v; want both ends", seen)
	}
	if got := draw(1, "day-crash", from, from); got != lo {
		t.Errorf("a window of one instant: tick %d, want %d", got, lo)
	}
}

// The objectives' dates, cash floors and judgments (MS §11.6).
//
// @test-link [[rule_objective_survive]]
// @test-link [[rule_objective_customer_count]]
// @test-link [[rule_objective_customer_count_per_segment]]
// @test-link [[rule_objective_keep_cash_above]]
// @test-link [[api_registry_entry_interfaces]]
func TestObjectives(t *testing.T) {
	s := set(t)
	lookup := func(name string, raw map[string]registry.Raw) (registry.Objective, registry.Block) {
		e, err := s.Objectives.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		return e.Impl, check(t, e.Params, block(raw))
	}
	survive, sp := lookup("survive", nil)
	count, cp := lookup("customer_count", map[string]registry.Raw{"at_least": num("8")})
	firms, fp := lookup("customer_count", map[string]registry.Raw{"at_least": num("2"), "segment": str("firms")})
	cash, kp := lookup("keep_cash_above", map[string]registry.Raw{"amount": str("100.00")})

	for _, c := range []struct {
		what string
		o    registry.Objective
		want registry.ObjectiveModes
	}{
		{"survive", survive, registry.ObjectiveModes{Default: registry.ModeWholeGame}},
		{"customer_count", count, registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeOn}},
		{"keep_cash_above", cash, registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeDuring}},
	} {
		if got := c.o.Modes(); got != c.want {
			t.Errorf("%s: modes %+v, want %+v", c.what, got, c.want)
		}
	}

	for _, c := range []struct {
		what  string
		o     registry.Objective
		p     registry.Block
		floor money.Amount
		ok    bool
	}{
		{"survive", survive, sp, 0, false},
		{"customer_count", count, cp, 0, false},
		{"keep_cash_above", cash, kp, 100 * money.MicrosPerUnit, true},
	} {
		if floor, ok := c.o.CashFloor(c.p); floor != c.floor || ok != c.ok {
			t.Errorf("%s: cash floor %v, %v; want %v, %v", c.what, floor, ok, c.floor, c.ok)
		}
	}

	type in = registry.ObjectiveInputs
	two := []registry.ObjectiveSegment{{ID: "shops", Customers: 9}, {ID: "firms", Customers: 1}}
	for _, c := range []struct {
		what string
		o    registry.Objective
		p    registry.Block
		in   in
		want bool
	}{
		{"survive", survive, sp, in{}, true},
		{"survive, bankrupt", survive, sp, in{Bankrupt: true}, false},
		{"customer_count with at_least", count, cp, in{Customers: 8}, true},
		{"customer_count with one fewer", count, cp, in{Customers: 7}, false},
		{"customer_count on a segment, its own too few", firms, fp, in{Customers: 10, Segments: two}, false},
		{"customer_count on a segment, its own enough", firms, fp, in{Customers: 3, Segments: []registry.ObjectiveSegment{{ID: "shops"}, {ID: "firms", Customers: 2}}}, true},
		{"keep_cash_above at the floor", cash, kp, in{Balance: 100 * money.MicrosPerUnit}, true},
		{"keep_cash_above below it", cash, kp, in{Balance: 100*money.MicrosPerUnit - 1}, false},
	} {
		if got := c.o.Holds(c.in, c.p); got != c.want {
			t.Errorf("%s: holds %v, want %v", c.what, got, c.want)
		}
	}
}

// The three kinds v0.3 adds: their modes, and whether each figure holds.
//
// @test-link [[rule_objective_mrr_at_least]]
// @test-link [[rule_objective_customers_lost_at_most]]
// @test-link [[rule_objective_account_renews]]
func TestNewObjectiveKinds(t *testing.T) {
	s := set(t)
	lookup := func(name string, raw map[string]registry.Raw) (registry.Objective, registry.Block) {
		e, err := s.Objectives.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		return e.Impl, check(t, e.Params, block(raw))
	}
	mrr, mp := lookup("mrr_at_least", map[string]registry.Raw{"amount": str("1000.00")})
	firmsMRR, fp := lookup("mrr_at_least", map[string]registry.Raw{"amount": str("1000.00"), "segment": str("firms")})
	lost, lp := lookup("customers_lost_at_most", map[string]registry.Raw{"count": num("2")})
	other, op := lookup("customers_lost_at_most", map[string]registry.Raw{"count": num("2"), "cause": str("other"), "segment": str("firms")})
	anyLost, ap := lookup("customers_lost_at_most", map[string]registry.Raw{"count": num("2"), "cause": str("any")})
	renews, rp := lookup("account_renews", map[string]registry.Raw{"segment": str("firms"), "account": str("elm")})

	for _, c := range []struct {
		what string
		o    registry.Objective
		want registry.ObjectiveModes
	}{
		{"mrr_at_least", mrr, registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeOn}},
		{"customers_lost_at_most", lost, registry.ObjectiveModes{OnOrDuring: true, Default: registry.ModeDuring, OnFromStart: true}},
		{"account_renews", renews, registry.ObjectiveModes{Default: registry.ModeRenewal}},
	} {
		if got := c.o.Modes(); got != c.want {
			t.Errorf("%s: modes %+v, want %+v", c.what, got, c.want)
		}
	}

	const unit = money.MicrosPerUnit
	segs := []registry.ObjectiveSegment{
		{ID: "shops", MRR: 2000 * unit, LostUnhappy: 1, LostOther: 5},
		{ID: "firms", MRR: 999*unit + 990000, LostUnhappy: 2, LostOther: 1},
	}
	type in = registry.ObjectiveInputs
	for _, c := range []struct {
		what string
		o    registry.Objective
		p    registry.Block
		in   in
		want bool
	}{
		{"mrr 999.99", mrr, mp, in{MRR: 999*unit + 990000}, false},
		{"mrr 1000.00", mrr, mp, in{MRR: 1000 * unit}, true},
		{"mrr on a segment, its own below", firmsMRR, fp, in{MRR: 2999 * unit, Segments: segs}, false},
		{"lost unhappy, 3 over all segments", lost, lp, in{Segments: segs}, false},
		{"lost unhappy, 3 of which 1 before the period", lost, lp, in{Segments: segs, Since: 1}, true},
		{"lost for other reasons on firms, 1", other, op, in{Segments: segs}, true},
		{"lost for any cause, 9", anyLost, ap, in{Segments: segs}, false},
		{"lost for any cause, 9 of which 7 before", anyLost, ap, in{Segments: segs, Since: 7}, true},
		{"renewed", renews, rp, in{Renewals: []registry.ObjectiveRenewal{{Segment: "firms", Account: "oak"}, {Segment: "firms", Account: "elm", Renewed: true}}}, true},
		{"lost at renewal", renews, rp, in{Renewals: []registry.ObjectiveRenewal{{Segment: "firms", Account: "elm"}}}, false},
	} {
		if got := c.o.Holds(c.in, c.p); got != c.want {
			t.Errorf("%s: holds %v, want %v", c.what, got, c.want)
		}
	}
	if n := lost.(registry.ObjectiveCounter).Count(in{Segments: segs}, lp); n != 3 {
		t.Errorf("unhappy losses counted %d, want 3", n)
	}
}

// The anniversary model is the one scenario.DayLevelCash names, and it
// gives the plan MS v0.3 §9.2 sets: a month's price, or a year's,
// annual_price defaulting to 12 × the monthly price, its MRR a twelfth
// rounded down.
//
// @test-link [[rule_anniversary_billing]]
func TestAnniversaryPlan(t *testing.T) {
	if modelAnniversary != scenario.BillingAnniversary {
		t.Fatalf("the model is %q, the scenario's day-level cash names %q", modelAnniversary, scenario.BillingAnniversary)
	}
	month := registry.Value{Type: registry.Enum, Text: periodMonth}
	year := registry.Value{Type: registry.Enum, Text: periodYear}
	price := money.Amount(49 * money.MicrosPerUnit)
	for _, c := range []struct {
		p    registry.Block
		want registry.AnniversaryPlan
	}{
		{registry.Block{"period": month}, registry.AnniversaryPlan{Price: price, MonthlyValue: price}},
		{registry.Block{"period": month, "annual_price": {Type: registry.Money, Money: 1}}, registry.AnniversaryPlan{Price: price, MonthlyValue: price}},
		{registry.Block{"period": year}, registry.AnniversaryPlan{Yearly: true, Price: 12 * price, MonthlyValue: price}},
		{registry.Block{"period": year, "annual_price": {Type: registry.Money, Money: 490 * money.MicrosPerUnit}},
			registry.AnniversaryPlan{Yearly: true, Price: 490 * money.MicrosPerUnit, MonthlyValue: 40_833_333}},
	} {
		if got := (anniversary{}).Anniversary(c.p, price); got != c.want {
			t.Errorf("Anniversary(%v) = %+v, want %+v", c.p, got, c.want)
		}
	}
}

// contract_invoice is the contract kind's one billing model, taken by
// default, and the one scenario.DayLevelCash names; the invoicing periods
// the kind accepts are the ones the ledger cuts a term into.
//
// @test-link [[rule_contract_invoicing]]
func TestContractInvoiceModel(t *testing.T) {
	if modelContractInvoice != scenario.BillingContractInvoice {
		t.Fatalf("the model is %q, the scenario's day-level cash names %q", modelContractInvoice, scenario.BillingContractInvoice)
	}
	i := slices.IndexFunc(contract{}.Traits(), func(r registry.TraitRule) bool { return r.Trait == registry.TraitBilling })
	if i < 0 {
		t.Fatal("the contract kind has no billing trait")
	}
	if r := (contract{}).Traits()[i]; r.Required || r.Default != modelContractInvoice || !slices.Equal(r.Models, []string{modelContractInvoice}) {
		t.Errorf("the contract kind's billing rule %+v", r)
	}
	if _, err := set(t).TraitModel("self_serve", registry.TraitBilling, modelContractInvoice); err == nil {
		t.Error("a self_serve segment may be billed by contract_invoice")
	}
	got := []string{invoicingAnnual, invoicingQuarterly, invoicingMonthly}
	if !slices.Equal(got, []string{ledger.InvoicingAnnual, ledger.InvoicingQuarterly, ledger.InvoicingMonthly}) {
		t.Errorf("invoicing %v, the ledger's differ", got)
	}
}

// A restore hands the box to the game's restore and asks the game for its
// refusals; a rebuild is refused while a restore runs on its box.
//
// @test-link [[rule_restore_button]]
// @test-link [[rule_restoring_box_state]]
func TestRestoreAction(t *testing.T) {
	s := set(t)
	r, err := s.Actions.Lookup("restore")
	if err != nil {
		t.Fatal(err)
	}
	g := &fakeGame{states: []registry.BoxState{registry.BoxUp}}
	r.Impl.Apply(g, 0, registry.Block{})
	if !slices.Equal(g.restores, []int{0}) {
		t.Errorf("restores %v", g.restores)
	}
	names := []string{}
	for _, p := range r.Params {
		names = append(names, p.Name)
	}
	if got := strings.Join(names, " "); got != "what mode policy at from into" {
		t.Errorf("restore's parameters %q", got)
	}
	rb, _ := s.Actions.Lookup("rebuild_array")
	ref := rb.Impl.(registry.RefusingAction).Refuse(runningView{}, 0, registry.Block{})
	if ref == nil || ref.Code != registry.RefusalRestoreRunning || ref.Path != "target" {
		t.Errorf("rebuild during a restore: %+v", ref)
	}
	if ref := rb.Impl.(registry.RefusingAction).Refuse(runningView{none: true}, 0, registry.Block{}); ref != nil {
		t.Errorf("rebuild with no restore: %+v", ref)
	}
}

// runningView is a StateView whose box has a restore running, unless none.
type runningView struct{ none bool }

func (runningView) BoxID(int) string                                   { return "db" }
func (runningView) DataGB(int) float64                                 { return 0 }
func (runningView) SizeDiskGB(string) int64                            { return 0 }
func (runningView) CheckRestore(int, registry.Block) *registry.Refusal { return nil }
func (v runningView) RestoreRunning(int) bool                          { return !v.none }

// The data-loss events call the game as MS v0.5 §17 says, with their
// defaults: a deletion noticed, a whole share.
//
// @test-link [[rule_data_deleted_event]]
// @test-link [[rule_ransomware_event]]
// @test-link [[rule_region_outage_event]]
// @test-link [[rule_broken_backup]]
func TestDataLossEventsFire(t *testing.T) {
	s := set(t)
	g := &fakeGame{}
	fire := func(name string, target int, p registry.Block) {
		e, err := s.EventKinds.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		e.Impl.Fire(g, target, p)
	}
	fire("data_deleted", 1, registry.Block{"share": {Type: registry.Decimal, Decimal: 0.5}})
	fire("data_deleted", 0, registry.Block{"share": {Type: registry.Decimal, Decimal: 1}, "noticed": {Type: registry.Boolean}})
	fire("ransomware", -1, nil)
	fire("region_outage", -1, registry.Block{"duration": {Type: registry.DurationOrRange, Range: registry.DurationRange{From: time.Hour}}, "data_lost": {Type: registry.Boolean, Bool: true}})
	fire("backup_broken", 2, nil)
	want := []string{"delete 1 0.5 true", "delete 0 1 false", "ransomware", "region 1h0m0s true", "break 2"}
	if !slices.Equal(g.losses, want) {
		t.Errorf("fired %v, want %v", g.losses, want)
	}
}

// A tier objective holds while no settled loss failed its target, and at
// the end only with no loss unsettled; a data without that target is not
// judged, and one named is judged alone.
//
// @test-link [[rule_service_tiers_and_objectives]]
func TestTierObjectivesHold(t *testing.T) {
	s := set(t)
	rpo, _ := s.Objectives.Lookup("rpo_met")
	rto, _ := s.Objectives.Lookup("rto_met")
	data := func(rpoFailed, unsettled bool) registry.ObjectiveInputs {
		return registry.ObjectiveInputs{Data: []registry.ObjectiveData{
			{ID: "a", RPO: time.Hour, RPOFailed: rpoFailed, Unsettled: unsettled},
			{ID: "b", RTO: time.Hour, RTOFailed: true}}}
	}
	named := registry.Block{"data": {Type: registry.Identifier, Text: "a"}}
	for _, c := range []struct {
		name string
		in   registry.ObjectiveInputs
		p    registry.Block
		want bool
	}{
		{"failed rpo", data(true, false), nil, false},
		{"unsettled before the end", data(false, true), nil, true},
		{"named, failed", data(true, false), named, false},
	} {
		if got := rpo.Impl.Holds(c.in, c.p); got != c.want {
			t.Errorf("rpo_met %s: %v, want %v", c.name, got, c.want)
		}
	}
	end := data(false, true)
	end.Final = true
	if rpo.Impl.Holds(end, nil) || rto.Impl.Holds(data(false, false), nil) || !rto.Impl.Holds(data(false, false), named) {
		t.Error("an unsettled loss at the end, or a failed rto on b, must fail; a named data judges alone")
	}
}
