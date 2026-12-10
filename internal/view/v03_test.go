package view

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// v03Scenario has a contract segment of two accounts, a yearly
// anniversary segment, a segment never activated, an offer adding an
// account and an objective, and objectives of every mode.
const v03Scenario = `format: archgm/scenario
version: 1
id: v03
title: "A v0.3 test"
seed: 4242
start: "2027-01-04T00:00:00Z"
end: "2027-02-15T00:00:00Z"
currency: USD
briefing: "You run Ledgerly."
gm_notes: "Tests."
catalogue:
  sizes:
    - {id: vm-1, for: server,   vcpu: 1, ram_mb: 2048, disk_gb: 40, price_per_month: "15.00"}
    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}
architecture:
  boxes:
    - {id: app, kind: server,   label: "App server", size: vm-1}
    - {id: db,  kind: database, label: "Database",   size: db-1}
  lines:
    - {from: firms, to: app}
    - {from: bakeries, to: app}
    - {from: shops, to: app}
    - {from: app, to: db}
customers:
  segments:
    - id: firms
      kind: contract
      label: "Accounting firms"
      utc_offset: "+00:00"
      accounts:
        - {id: acme, label: "Acme & Co", users: 120, contract_value: "12000.00", term_months: 12,
           started: "2026-06-01T00:00:00Z", invoicing: quarterly, payment_terms_days: 60}
        - {id: brill, label: "Brill LLP", users: 30, contract_value: "5000.05", term_months: 1,
           started: "2026-12-20T00:00:00Z", invoicing: monthly}
      activity: {model: weekly_table, weekdays: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], weekend: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1]}
      journey: {model: request_response, requests_per_customer_per_second: 0.05, apdex_t: "500ms", timeout: "30s",
                steps: [{box: app, cpu_ms: 2}, {box: db, cpu_ms: 1, calls: 1}]}
    - id: bakeries
      kind: self_serve
      label: "Bakeries"
      initial_customers: 10
      price_per_month: "49.00"
      utc_offset: "+01:00"
      activity: {model: weekly_table, weekdays: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], weekend: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1]}
      journey: {model: request_response, requests_per_customer_per_second: 0.5, apdex_t: "500ms", timeout: "30s",
                steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]}
      billing: {model: anniversary, period: year, annual_price: "490.00"}
    - id: shops
      kind: self_serve
      label: "Shops"
      active: false
      initial_customers: 5
      price_per_month: "29.00"
      utc_offset: "+00:00"
      activity: {model: weekly_table, weekdays: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], weekend: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1]}
      journey: {model: request_response, requests_per_customer_per_second: 0.5, apdex_t: "500ms", timeout: "30s",
                steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]}
economy:
  starting_cash: "800.00"
  recurring_expenses:
    - {id: tools, label: "Tools", amount: "40.00"}
    - {id: salaries, label: "Salaries", amount: "100.00", due: last_working_day}
availability:
  actions: [restart, accept_offer, decline_offer]
  sizes: {app: [vm-1], db: [db-1]}
objectives:
  - {kind: survive}
  - {kind: customers_lost_at_most, params: {count: 3, on: "2027-02-01T00:00:00Z"}}
  - {kind: keep_cash_above, params: {amount: "0.00"}}
  - {kind: customer_count, params: {at_least: 1, during: {from: "2027-01-10T00:00:00Z", to: "2027-01-20T00:00:00Z"}}}
  - {kind: account_renews, params: {segment: firms, account: brill}}
events:
  - id: deal
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params:
      category: business
      title: "Hartley Group wants in"
      offer: "A contract."
      answer_within: "1d"
      effects:
        - {kind: add_account, segment: firms, account: {id: hartley, label: "Hartley Group", users: 400, contract_value: "36000.00", term_months: 12, invoicing: quarterly, payment_terms_days: 60}}
        - {kind: add_expense, expense: {id: support, label: "Support desk", amount: "10.00"}}
        - {kind: add_objective, objective: {kind: mrr_at_least, params: {amount: "1.00", on: "+30d"}}}
    expect: offered
`

func v03Game(t *testing.T) (*scenario.Scenario, *sim.Game) {
	t.Helper()
	set := registries(t)
	sc, err := scenario.Load(set, []byte(v03Scenario), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	return sc, newGame(t, sc, set, sim.Options{})
}

// The state carries v0.3's figures under MS v0.3 §11.1's names: segments
// with their kind, counts and billing period, a contract segment's
// accounts, a segment not yet active left out; offers with their effects
// in words; receivables and upcoming; each objective's mode, as written or
// its default.
//
// @test-link [[req_player_view]]
// @test-link [[specification_v03_view_documents]]
// @test-link [[rule_objective_on_or_during]]
func TestV03StateDocument(t *testing.T) {
	sc, g := v03Game(t)
	d := State(g, sc, Player)
	if len(d.Segments) != 2 || d.Segments[0].ID != "firms" || d.Segments[1].ID != "bakeries" {
		t.Fatalf("segments %+v: shops is not active", d.Segments)
	}
	firms, bakeries := d.Segments[0], d.Segments[1]
	if firms.Kind != "contract" || firms.BillingPeriod != "" || firms.Customers != 2 || firms.MRR != "1416.67" || firms.Accounts == nil {
		t.Fatalf("firms %+v", firms)
	}
	acme := (*firms.Accounts)[0]
	if acme != (Account{ID: "acme", Label: "Acme & Co", Users: 120, ContractValue: "12000.00", TermMonths: 12,
		TermStart: "2026-06-01T00:00:00Z", Renewal: "2027-06-01T00:00:00Z", Invoicing: "quarterly",
		PaymentTermsDays: 60, Status: "active"}) {
		t.Errorf("acme %+v", acme)
	}
	if bakeries.Kind != "self_serve" || bakeries.BillingPeriod != "year" || bakeries.AnnualPrice != "490.00" || bakeries.Accounts != nil {
		t.Errorf("bakeries %+v", bakeries)
	}
	modes := []Mode{
		{Judged: "whole_game"},
		{On: "2027-02-01T00:00:00Z"}, // as written, though held from the start
		{During: &Period{From: "2027-01-04T00:00:00Z", To: "2027-02-15T00:00:00Z"}},
		{During: &Period{From: "2027-01-10T00:00:00Z", To: "2027-01-20T00:00:00Z"}},
		{Judged: "renewal"},
	}
	for i, m := range modes {
		got := d.Objectives[i].Mode
		if got.On != m.On || got.Judged != m.Judged || (got.During == nil) != (m.During == nil) || (m.During != nil && *got.During != *m.During) {
			t.Errorf("objective %d mode %+v, want %+v", i, got, m)
		}
	}
	if len(d.Costs.RecurringExpenses) != 2 || d.Costs.RecurringExpenses[1].Due != "last_working_day" {
		t.Errorf("expenses %+v", d.Costs.RecurringExpenses)
	}
	if len(d.Offers) != 0 || d.Receivables.Total == "" || len(d.Upcoming) == 0 {
		t.Errorf("offers %+v, receivables %+v, upcoming %+v", d.Offers, d.Receivables, d.Upcoming)
	}
	for _, inv := range d.Receivables.Invoices {
		if inv.Segment != "firms" || inv.Account == "" {
			t.Errorf("invoice %+v", inv)
		}
	}

	step(t, g, 3601)
	d = State(g, sc, Player)
	if len(d.Offers) != 1 || d.Offers[0].Status != "open" || d.Offers[0].Answered != "" || d.Offers[0].Requirements != "" ||
		d.Offers[0].Opened != "2027-01-04T01:00:00Z" || d.Offers[0].Deadline != "2027-01-05T01:00:00Z" || len(d.Offers[0].Effects) != 3 {
		t.Fatalf("offers %+v", d.Offers)
	}
	b, err := json.Marshal(d.Offers[0].Effects[1])
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"kind":"add_expense","expense":{"amount":"10.00","due":"first_of_month","id":"support","label":"Support desk"},"text":"`+d.Offers[0].Effects[1].Text+`"}` ||
		d.Offers[0].Effects[1].Text == "" {
		t.Errorf("effect %s", b)
	}
	g.Queue(sim.Action{Kind: "accept_offer", Target: "deal"})
	step(t, g, 1)
	d = State(g, sc, Player)
	if d.Offers[0].Status != "accepted" || d.Offers[0].Answered == "" {
		t.Errorf("offer %+v", d.Offers[0])
	}
	accounts := *d.Segments[0].Accounts
	if len(accounts) != 3 || accounts[2].ID != "hartley" || accounts[2].Status != "active" ||
		accounts[2].TermStart != "2027-01-05T00:00:00Z" || accounts[2].Renewal != "2028-01-05T00:00:00Z" || d.Segments[0].Customers != 2 {
		t.Errorf("accounts %+v, customers %d", accounts, d.Segments[0].Customers)
	}
	if len(d.Costs.RecurringExpenses) != 3 || d.Costs.RecurringExpenses[2].ID != "support" || d.Costs.RecurringExpenses[2].Due != "first_of_month" {
		t.Errorf("expenses %+v", d.Costs.RecurringExpenses)
	}
	if len(d.Objectives) != 6 || d.Objectives[5].Kind != "mrr_at_least" || d.Objectives[5].On != "2027-02-03T01:00:01Z" {
		t.Errorf("added objective %+v", d.Objectives[len(d.Objectives)-1])
	}

	// The omniscient view adds the hidden figures, every segment's.
	o := State(g, sc, Omniscient).Omniscient
	if len(o.Segments) != 3 || o.Segments[2].ID != "shops" {
		t.Errorf("omniscient segments %+v", o.Segments)
	}
}

// The result lists every segment ever active with its kind and what
// brought its customers, a contract segment's accounts with their
// outcomes and counts; a segment never activated is not listed. The
// omniscient result adds the remembered satisfaction and the reputation.
//
// @test-link [[rule_end_of_game_result]]
// @test-link [[specification_v03_view_documents]]
func TestV03Result(t *testing.T) {
	sc, g := v03Game(t)
	for !g.Ended() {
		step(t, g, 86400)
	}
	d := State(g, sc, Omniscient)
	r := d.Result
	if r == nil || len(r.Segments) != 2 || r.Segments[0].ID != "firms" || r.Segments[1].ID != "bakeries" {
		t.Fatalf("result segments %+v", r)
	}
	firms := r.Segments[0]
	if firms.Kind != "contract" || firms.Accounts == nil || len(*firms.Accounts) != 2 || firms.Renewed == nil {
		t.Fatalf("firms %+v", firms)
	}
	var renewed, lost, pending int64
	for _, a := range *firms.Accounts {
		switch a.Outcome {
		case "renewed":
			renewed++
		case "lost":
			lost++
			if a.Cause == "" {
				t.Errorf("lost without a cause: %+v", a)
			}
		case "pending":
			pending++
		case "in_term":
		default:
			t.Errorf("account %+v", a)
		}
	}
	if *firms.Renewed != renewed || *firms.LostAccounts != lost || *firms.Pending != pending || (*firms.Accounts)[0].Outcome != "in_term" {
		t.Errorf("counts %d %d %d, accounts %+v", *firms.Renewed, *firms.LostAccounts, *firms.Pending, *firms.Accounts)
	}
	b := r.Segments[1]
	if b.Kind != "self_serve" || b.Accounts != nil || b.Renewed != nil || b.WonAcquisition != b.Won-b.WonPush-b.WonOffer {
		t.Errorf("bakeries %+v", b)
	}
	if om := d.Omniscient.Result; len(om.Segments) != 2 || om.Segments[1].Remembered == 0 {
		t.Errorf("omniscient result %+v", om)
	}
}

// A size only an offer's unlock_sizes adds is out of the player's
// catalogue until the offer is accepted; the omniscient view lists it from
// the start (req_player_view: the entries the scenario makes available).
//
// @test-link [[req_player_view]]
// @test-link [[rule_unavailable_actions_absent]]
func TestLockedSizeOutOfPlayerCatalogue(t *testing.T) {
	src := v03Scenario
	for _, r := range [][2]string{
		{"    - {id: db-1,", "    - {id: vm-2, for: server,   vcpu: 2, ram_mb: 4096, disk_gb: 80, price_per_month: \"30.00\"}\n    - {id: db-1,"},
		{"actions: [restart, accept_offer", "actions: [restart, resize, accept_offer"},
		{"        - {kind: add_expense,", "        - {kind: unlock_sizes, box: app, sizes: [vm-2]}\n        - {kind: add_expense,"},
	} {
		if strings.Count(src, r[0]) != 1 {
			t.Fatalf("%q is not in the scenario exactly once", r[0])
		}
		src = strings.Replace(src, r[0], r[1], 1)
	}
	set := registries(t)
	sc, err := scenario.Load(set, []byte(src), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	g := newGame(t, sc, set, sim.Options{})
	ids := func(v View) []string {
		var out []string
		for _, z := range State(g, sc, v).Catalogue.Sizes {
			out = append(out, z.ID)
		}
		return out
	}
	if got := ids(Player); !slices.Equal(got, []string{"vm-1", "db-1"}) {
		t.Errorf("player catalogue before the offer %v; want vm-2 left out", got)
	}
	if got := ids(Omniscient); !slices.Equal(got, []string{"vm-1", "vm-2", "db-1"}) {
		t.Errorf("omniscient catalogue %v; want every size", got)
	}
	step(t, g, 3601)
	g.Queue(sim.Action{Kind: "accept_offer", Target: "deal"})
	step(t, g, 1)
	if got := ids(Player); !slices.Equal(got, []string{"vm-1", "vm-2", "db-1"}) {
		t.Errorf("player catalogue after the offer %v; want vm-2", got)
	}
}
