package sim

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// contractSpec is a contract test scenario's variable parts: one contract
// segment, firms, beside an optional self_serve one, bakeries.
type contractSpec struct {
	start, end   string
	activity     string // the 24 hourly values, weekdays and weekend alike
	accounts     string // the accounts list's items
	renewal      string // the renewal trait's block, or empty for the default
	satisfaction string // the satisfaction trait's block, or empty for the default
	cpuMS        string // the server's CPU per request
	bakeries     bool   // a self_serve segment beside it
	objectives   string // the objectives list's items after survive
}

func contractDefaults() contractSpec {
	return contractSpec{
		start: "2027-01-04T00:00:00Z", end: "2027-02-15T00:00:00Z",
		activity: strings.TrimSuffix(strings.Repeat("1,", 24), ","),
		accounts: `        - {id: acme, label: "Acme & Co", users: 120, contract_value: "12000.00", term_months: 12,
           started: "2026-06-01T00:00:00Z", invoicing: quarterly, payment_terms_days: 60}
        - {id: brill, label: "Brill LLP", users: 30, contract_value: "5000.05", term_months: 1,
           started: "2026-12-20T00:00:00Z", invoicing: monthly}
`,
		cpuMS: "2",
	}
}

func (s contractSpec) yaml() string {
	traits := ""
	if s.satisfaction != "" {
		traits += "      satisfaction: " + s.satisfaction + "\n"
	}
	if s.renewal != "" {
		traits += "      renewal: " + s.renewal + "\n"
	}
	lines, bakeries := "", ""
	if s.bakeries {
		lines = "    - {from: bakeries, to: app}\n"
		bakeries = fmt.Sprintf(`    - id: bakeries
      kind: self_serve
      label: "Bakeries"
      initial_customers: 10
      price_per_month: "49.00"
      utc_offset: "+00:00"
      activity: {model: weekly_table, weekdays: [%s], weekend: [%s]}
      journey: {model: request_response, requests_per_customer_per_second: 0.5, apdex_t: "500ms", timeout: "30s",
                steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]}
`, s.activity, s.activity)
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
    - {id: db-1, for: database, vcpu: 1, ram_mb: 2048, disk_gb: 20, price_per_month: "25.00"}
architecture:
  boxes:
    - {id: app, kind: server,   label: "App server", size: vm-1}
    - {id: db,  kind: database, label: "Database",   size: db-1}
  lines:
    - {from: firms, to: app}
%s    - {from: app, to: db}
customers:
  segments:
    - id: firms
      kind: contract
      label: "Accounting firms"
      utc_offset: "+00:00"
      accounts:
%s      activity: {model: weekly_table, weekdays: [%s], weekend: [%s]}
      journey: {model: request_response, requests_per_customer_per_second: 0.05, apdex_t: "500ms", timeout: "30s",
                steps: [{box: app, cpu_ms: %s}, {box: db, cpu_ms: 1, calls: 1}]}
%s%seconomy:
  starting_cash: "800.00"
  recurring_expenses:
    - {id: tools, label: "Tools", amount: "40.00"}
availability:
  actions: [restart]
  sizes: {app: [vm-1], db: [db-1]}
objectives:
  - {kind: survive}
%sevents: []
`, s.start, s.end, lines, s.accounts, s.activity, s.activity, s.cpuMS, traits, bakeries, s.objectives)
}

func loadContract(t testing.TB, s contractSpec) (*scenario.Scenario, *Game) {
	t.Helper()
	set := registries(t)
	sc, err := scenario.Load(set, []byte(s.yaml()), scenario.Input{})
	if err != nil {
		t.Fatalf("loading the contract scenario: %v\n%s", err, s.yaml())
	}
	g, err := New(sc, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return sc, g
}

// A contract segment's customers are its accounts, its MRR the sum of
// their yearly values over 12, rounded down; its users make its traffic;
// it has no churn and no acquisition, and pays nothing on the 1st.
//
// @test-link [[req_contract_segments]]
// @test-link [[specification_contract_account_state]]
func TestContractSegmentFigures(t *testing.T) {
	s := contractDefaults()
	s.bakeries = true
	_, g := loadContract(t, s)
	firms := market.SeamOf(&g.market).Seg(0)
	if !market.SeamOf(&g.market).HasContract(0) || market.SeamOf(&g.market).HasContract(1) {
		t.Fatal("firms is not the contract segment")
	}
	// (12000.00 + 5000.05) / 12 = 1416.670833…, rounded down.
	wantMRR := money.Amount(1_416_670_833)
	if firms.State().Customers != 2 || market.SeamOf(&g.market).Seg(0).Users() != 150 || firms.MRR() != wantMRR {
		t.Fatalf("customers %d, users %d, MRR %d; want 2, 150, %d", firms.State().Customers, market.SeamOf(&g.market).Seg(0).Users(), firms.MRR(), wantMRR)
	}
	if v := g.value(g.monitoring.obsByName["firms.mrr"], 0); v.Int != int64(wantMRR) {
		t.Errorf("firms.mrr %d", v.Int)
	}
	if v := g.value(g.monitoring.obsByName["mrr"], 0); v.Int != int64(wantMRR)+10*49*money.MicrosPerUnit {
		t.Errorf("mrr %d: the contract segment's and the self-serve one's", v.Int)
	}
	if v := g.value(g.monitoring.obsByName["customers"], 0); v.Int != 12 {
		t.Errorf("customers %d, want 2 accounts and 10 customers", v.Int)
	}
	// contract_invoice by default gives it day-level cash, so a daily
	// batch; peak_end by default keeps its memories, delayed_signals by
	// default the reputation and its delay lines; then the accounts and
	// the open invoices.
	if !slices.Equal(g.optional, []*optionalSection{dailyBatchSection, memoriesSection, reputationSection, signalsSection, accountsSection, invoicesSection}) {
		t.Errorf("sections %v, want the daily batch's, the memories', the reputation's, the signals', the accounts' and the open invoices'", g.optional)
	}
	if line, ok := market.SeamOf(&g.market).SignalLine(0); !ok || len(line.Tickets) != 10 {
		t.Errorf("firms' signals %+v, want delayed_signals with the contract kind's 10-minute ticket delay line", line)
	}

	// The users raise its signals, the customers the self-serve one's.
	if float64(firms.People()) != 150 || float64(market.SeamOf(&g.market).Seg(1).People()) != 10 {
		t.Errorf("signal populations %v and %v, want 150 users and 10 customers", float64(firms.People()), float64(market.SeamOf(&g.market).Seg(1).People()))
	}

	// The users make the arrivals: 150 users × 0.05 × activity 1.
	step(t, g, 1)
	if got := g.traffic.Input().Journeys[g.place(firms.Journey(0).Tree())].Arrivals; got != 150*0.05 {
		t.Errorf("firms' arrivals %v, want 7.5", got)
	}
	if got := g.traffic.Input().Journeys[g.place(market.SeamOf(&g.market).Seg(1).Journey(0).Tree())].Arrivals; got != 10*0.5 {
		t.Errorf("bakeries' arrivals %v, want 5", got)
	}

	// The 1st's billing books nothing for the contract segment.
	runTo(t, g, tickOf(t, g, "2027-02-01T00:00:00Z")+1)
	for _, e := range g.books.Ledger().Journal().Entries(0) {
		if e.Subject == "firms" {
			t.Errorf("a ledger entry for the contract segment: %+v", e)
		}
	}
	if firms.State().Customers != 2 || firms.State().Won != 0 || firms.State().LostUnhappy+firms.State().LostOther != 0 {
		t.Errorf("after a month, customers %d, won %d, lost %d: no churn and no acquisition", firms.State().Customers, firms.State().Won, firms.State().LostUnhappy+firms.State().LostOther)
	}
	g.status = ended // the result's per-segment figures, read mid-game
	r, _ := g.Result()
	if sr := r.Segments[0]; sr.CustomersStart != 2 || sr.MRRStart != wantMRR || sr.MRREnd != wantMRR {
		t.Errorf("the result's firms: %+v", sr)
	}
}

// R_term takes in the segment's R at the end of each minute with traffic,
// and nothing in a minute without.
//
// @test-link [[specification_contract_account_state]]
// @test-link [[rule_renewal_by_draw]]
func TestRTermAccumulatesOverMinutesWithTraffic(t *testing.T) {
	s := contractDefaults()
	// Active from 01:00 to 02:00 only.
	hours := make([]string, 24)
	for i := range hours {
		hours[i] = "0"
	}
	hours[1] = "1"
	s.activity = strings.Join(hours, ",")
	_, g := loadContract(t, s)
	acme := market.SeamOf(&g.market).Account(0, 0)
	if got := acme.Term().Mean(0.42); got != 0.42 {
		t.Errorf("R_term of a term without traffic %v, want R itself", got)
	}
	runTo(t, g, 3600)
	if acme.Term().Count != 0 || acme.Term().Sum != 0 {
		t.Fatalf("after an hour without traffic: %+v", acme.Term())
	}
	runTo(t, g, 7200)
	if acme.Term().Count != 60 {
		t.Fatalf("after an hour of traffic: %d minutes counted, want 60", acme.Term().Count)
	}
	r := market.SeamOf(&g.market).Seg(0).State().Remembered
	if acme.Term().Sum <= 59*r || acme.Term().Sum > 60 {
		t.Errorf("R sum %v over 60 minutes, R now %v", acme.Term().Sum, r)
	}
	runTo(t, g, 3*3600)
	if acme.Term().Count != 60 {
		t.Errorf("an hour without traffic counted: %d", acme.Term().Count)
	}
	if brill := market.SeamOf(&g.market).Account(0, 1); brill.Term() != acme.Term() {
		t.Errorf("every active account takes in the same minutes: %+v, %+v", brill.Term(), acme.Term())
	}
}

// The accounts' section comes after the sections registered before it, and
// a state restores, directly and through a snapshot, to one that
// re-encodes to the same bytes and draws the same next renewal value.
//
// @test-link [[specification_contract_account_state]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestAccountsRestore(t *testing.T) {
	if i := slices.Index(optionalSections, accountsSection); i != slices.Index(optionalSections, signalsSection)+1 {
		t.Errorf("the accounts' section at %d of %d, not right after the signals'", i, len(optionalSections))
	}
	sc, g := loadContract(t, contractDefaults())
	runTo(t, g, 2*3600)
	c := market.SeamOf(&g.market).Contract(0)
	c.Account(1).ForceRenewals(0)
	c.Account(1).ForceTerm(customers.Term{Sum: 30, Count: 60})
	state, outputs := g.Encode(), g.EncodeOutputs()
	r, err := Restore(sc, g.set, state, outputs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) {
		t.Fatal("the restored state encodes differently")
	}
	rc := market.SeamOf(&r.market).Contract(0)
	for k := range c.AccountCount() {
		if a, b := c.Account(k).Draw(), rc.Account(k).Draw(); a != b {
			t.Errorf("account %d draws %v, restored %v", k, a, b)
		}
		if c.Account(k).RenewalTick() != rc.Account(k).RenewalTick() {
			t.Errorf("account %d renews at %d, restored %d", k, c.Account(k).RenewalTick(), rc.Account(k).RenewalTick())
		}
	}
	if market.SeamOf(&r.market).Seg(0).State().Customers != 2 || market.SeamOf(&r.market).Seg(0).Users() != 150 || market.SeamOf(&r.market).Seg(0).ContractMRR() != market.SeamOf(&g.market).Seg(0).ContractMRR() {
		t.Errorf("restored figures: %d customers, %d users, MRR %d", market.SeamOf(&r.market).Seg(0).State().Customers, market.SeamOf(&r.market).Seg(0).Users(), market.SeamOf(&r.market).Seg(0).ContractMRR())
	}
	step(t, g, 600)
	step(t, r, 600)
	if !bytes.Equal(g.Encode(), r.Encode()) {
		t.Error("the restored game runs differently")
	}
}

// Decoding refuses an account out of range.
//
// @test-link [[specification_contract_account_state]]
func TestAccountsDecodeRefuses(t *testing.T) {
	sc, g := loadContract(t, contractDefaults())
	runTo(t, g, 120)
	good := g.Encode()
	// The section is the encoding's last: per account 67 bytes, the
	// second account's last.
	last := len(good) - 67
	for _, c := range []struct {
		name string
		at   int // offset in the second account's 67 bytes
		v    byte
	}{
		{"origin", 0, 5},
		{"status", 16, 2},
		{"lost while active", 16, 1},
		{"term start", 17, 1},
		{"renewals", 25, 1},
		{"outlook", 57, 3},
		{"cause", 66, 1},
	} {
		bad := bytes.Clone(good)
		bad[last+c.at] = c.v
		if _, err := Restore(sc, g.set, bad, g.EncodeOutputs()); err == nil {
			t.Errorf("%s: a corrupt account restored", c.name)
		}
	}
	if _, err := Restore(sc, g.set, good, g.EncodeOutputs()); err != nil {
		t.Fatal(err)
	}
}

// A scenario without a contract segment has no accounts' section.
//
// @test-link [[rule_state_encoded_only_when_present]]
func TestNoAccountsSectionWithoutContract(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	if slices.Contains(g.optional, accountsSection) || market.SeamOf(&g.market).HasContract(0) {
		t.Error("a self-serve game has accounts")
	}
}
