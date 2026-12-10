package content

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// contract requires activity and journey, takes satisfaction (peak_end by
// default), renewal (logistic_renewal by default) and signals, and no churn
// and no acquisition.
//
// @test-link [[rule_traits_renewal_and_signals]]
// @test-link [[req_contract_segments]]
func TestContractTraits(t *testing.T) {
	k, err := set(t).SegmentKinds.Lookup("contract")
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string]registry.TraitRule{}
	for _, r := range k.Impl.Traits() {
		rules[r.Trait] = r
	}
	for _, tr := range []string{registry.TraitActivity, registry.TraitJourney} {
		if !rules[tr].Required {
			t.Errorf("%s is not required", tr)
		}
	}
	if r := rules[registry.TraitSatisfaction]; r.Required || r.Default != "peak_end" {
		t.Errorf("satisfaction: %+v, want optional, peak_end by default", r)
	}
	if r := rules[registry.TraitRenewal]; r.Required || r.Default != "logistic_renewal" || !slices.Equal(r.Models, []string{"logistic_renewal"}) {
		t.Errorf("renewal: %+v, want optional, logistic_renewal by default", r)
	}
	if r := rules[registry.TraitSignals]; r.Required || r.Default != "delayed_signals" || !slices.Equal(r.Models, []string{"none", "delayed_signals"}) {
		t.Errorf("signals: %+v, want optional, none or delayed_signals, delayed_signals by default", r)
	}
	for _, tr := range []string{registry.TraitChurn, registry.TraitAcquisition} {
		if _, ok := rules[tr]; ok {
			t.Errorf("contract takes a %s trait", tr)
		}
	}
}

// A contract segment's delayed_signals takes the kind's own defaults, MS
// v0.3 §7.5's second column, where they differ from the model's: tickets
// sooner and per user, no mentions, no refunds; the delays of mentions and
// refunds are the model's.
//
// @test-link [[req_signals_without_monitoring]]
// @test-link [[rule_refund_requests]]
func TestContractSignalsDefaults(t *testing.T) {
	s := set(t)
	m, err := s.TraitModel("contract", registry.TraitSignals, "delayed_signals")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range m.Params {
		got[p.Name] = p.Default
	}
	want := map[string]string{
		"ticket_delay": "10m", "tickets_per_hour": "0.05", "social_delay": "5m", "mentions_per_hour": "0",
		"baseline_mentions_per_hour": "0", "refund_share": "0", "refund_delay": "3d",
	}
	if !maps.Equal(got, want) {
		t.Errorf("contract's delayed_signals defaults %v, want %v", got, want)
	}
	b, errs := m.Params.Check(block(nil))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	p := delayedSignals{}.DelayedSignals(b)
	if p.TicketDelay != 10*time.Minute || p.TicketsPerHour != 0.05 || p.SocialDelay != 5*time.Minute || p.MentionsPerHour != 0 ||
		p.BaselineMentionsPerHour != 0 || p.RefundShare != 0 || p.RefundDelay != 72*time.Hour {
		t.Errorf("contract's delayed_signals parameters %+v", p)
	}
	// self_serve keeps the model's own.
	ss, err := s.TraitModel("self_serve", registry.TraitSignals, "delayed_signals")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := ss.Params.Check(block(nil)); (delayedSignals{}).DelayedSignals(b) != customers.DefaultSignalsParams() {
		t.Errorf("self_serve's delayed_signals parameters differ from the model's defaults")
	}
}

// The contract kind reads its accounts, in file order, payment terms 30
// days by default.
//
// @test-link [[req_contract_segments]]
// @test-link [[api_registry_entry_interfaces]]
func TestContractAccounts(t *testing.T) {
	k, err := set(t).SegmentKinds.Lookup("contract")
	if err != nil {
		t.Fatal(err)
	}
	acc := func(id, started string) registry.Raw {
		return block(map[string]registry.Raw{
			"id": str(id), "label": str("Acme & Co"), "users": num("120"), "contract_value": str("12000.00"),
			"term_months": num("12"), "started": str(started), "invoicing": str("quarterly"),
		})
	}
	p := check(t, k.Params, block(map[string]registry.Raw{
		"utc_offset": str("+01:00"),
		"accounts":   {Kind: registry.RawList, Items: []registry.Raw{acc("acme", "2026-06-01T00:00:00Z"), acc("brill", "2026-07-31T00:00:00Z")}},
	}))
	if got := k.Impl.Segment(p); got != (registry.SegmentSpec{UTCOffset: 60}) {
		t.Errorf("segment %+v", got)
	}
	accounts := k.Impl.(registry.AccountKind).Accounts(p)
	want := registry.Account{
		ID: "acme", Label: "Acme & Co", Users: 120, ContractValue: 12000 * money.MicrosPerUnit, TermMonths: 12,
		Started: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Invoicing: "quarterly", PaymentTermsDays: 30,
	}
	if len(accounts) != 2 || accounts[0] != want || accounts[1].ID != "brill" {
		t.Errorf("accounts %+v, want %+v first", accounts, want)
	}
}

// logistic_renewal's defaults are customers' own, and its entry builds the
// model they give.
//
// @test-link [[rule_renewal_by_draw]]
// @test-link [[module_content]]
func TestLogisticRenewalEntry(t *testing.T) {
	e := traitModel(t, set(t), "logistic_renewal")
	p := check(t, e.Params, block(nil))
	if got, want := logisticRenewalParams(p), customers.DefaultLogisticRenewalParams(); got != want {
		t.Errorf("defaults %+v, want %+v", got, want)
	}
	m := e.Impl.(registry.RenewalModel).Renewal(p)
	if m.Threshold() != 0.70 || m.NoticeAhead() != 30*24*time.Hour || m.P(0.70) != 0.95/2 {
		t.Errorf("the model: threshold %v, notice_ahead %v, p at threshold %v", m.Threshold(), m.NoticeAhead(), m.P(0.70))
	}
}
