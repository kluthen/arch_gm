package content

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// testNames are two segments, a self-serve one and a contract one with an
// account, named by their labels.
type testNames struct{}

func (testNames) Segment(id string) string {
	return map[string]string{"bakeries": "Bakeries", "firms": "Accounting firms"}[id]
}

func (testNames) SegmentKind(id string) string {
	return map[string]string{"bakeries": "self_serve", "firms": customers.KindContract}[id]
}

func (testNames) Box(id string) string { return id }

func (testNames) Model(id string) string {
	return map[string]string{"hdd-8tb-nas": "8 TB NAS hard drive", "switch-16p": "16-port switch"}[id]
}

func (testNames) Account(_, id string) string {
	return map[string]string{"hartley": "Hartley Group"}[id]
}

// StartingCustomers: Bakeries starts with 10 customers, Accounting firms
// with 4 accounts.
func (testNames) StartingCustomers(segment string) int64 {
	if segment == "" {
		return 14
	}
	return map[string]int64{"bakeries": 10, "firms": 4}[segment]
}

// startNames are testNames whose segments start with start customers each.
type startNames struct {
	testNames
	start int64
}

func (n startNames) StartingCustomers(string) int64 { return n.start }

// An added customer count says "keep at least" at or below its segment's
// starting customers, "reach at least" above them, a deal's growth.
//
// @test-link [[rule_offer_added_objective_words]]
func TestAddObjectiveVerb(t *testing.T) {
	e, err := set(t).Effects.Lookup("add_objective")
	if err != nil {
		t.Fatal(err)
	}
	onOffset := registry.Value{Type: registry.Instant, Relative: true, Offset: 30 * 24 * time.Hour}
	for _, c := range []struct {
		start int64
		want  string
	}{
		{0, "A new objective: reach at least 8 customers in Bakeries by 30 days after accepting."},
		{7, "A new objective: reach at least 8 customers in Bakeries by 30 days after accepting."},
		{8, "A new objective: keep at least 8 customers in Bakeries by 30 days after accepting."},
		{10, "A new objective: keep at least 8 customers in Bakeries by 30 days after accepting."},
	} {
		p := registry.Block{paramObjective: {Type: registry.ObjectiveDef, Objective: &registry.ObjectiveValue{
			Kind: "customer_count", Params: registry.Block{
				"at_least": {Type: registry.Integer, Int: 8}, "segment": {Type: registry.Identifier, Text: "bakeries"}, "on": onOffset,
			}}}}
		if got := e.Impl.Text(p, startNames{start: c.start}); got != c.want {
			t.Errorf("starting with %d: Text = %q,\n want %q", c.start, got, c.want)
		}
	}
}

// TestAddObjectiveText words an added objective of every kind, in every
// mode: its default, an instant and a period, absolute or an offset from
// the acceptance (MS v0.3 §11.1 item 3).
//
// @test-link [[specification_offer_effects_registry]]
// @test-link [[req_offers]]
func TestAddObjectiveText(t *testing.T) {
	id := func(s string) registry.Value { return registry.Value{Type: registry.Identifier, Text: s} }
	integer := func(n int64) registry.Value { return registry.Value{Type: registry.Integer, Int: n} }
	amount := func(units int64) registry.Value {
		return registry.Value{Type: registry.Money, Money: money.Amount(units * 1_000_000)}
	}
	cause := func(c string) registry.Value { return registry.Value{Type: registry.Enum, Text: c} }
	feb15 := time.Date(2027, 2, 15, 0, 0, 0, 0, time.UTC)
	feb1 := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	on := registry.Value{Type: registry.Instant, Instant: feb15}
	onNoon := registry.Value{Type: registry.Instant, Instant: time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)}
	onOffset := registry.Value{Type: registry.Instant, Relative: true, Offset: 30 * day}
	onOffsetMixed := registry.Value{Type: registry.Instant, Relative: true, Offset: 36 * time.Hour}
	during := registry.Value{Type: registry.Period, Period: registry.PeriodValue{From: feb1, To: feb15}}
	duringOffset := registry.Value{Type: registry.Period, Period: registry.PeriodValue{FromRel: true, ToRel: true, ToOffset: 30 * day}}
	duringOffsets := registry.Value{Type: registry.Period, Period: registry.PeriodValue{
		FromRel: true, FromOffset: day, ToRel: true, ToOffset: 7 * day}}
	duringFromDate := registry.Value{Type: registry.Period, Period: registry.PeriodValue{From: feb1, ToRel: true, ToOffset: 30 * day}}
	duringToDate := registry.Value{Type: registry.Period, Period: registry.PeriodValue{FromRel: true, To: feb15}}

	for _, c := range []struct {
		name   string
		kind   string
		params registry.Block
		want   string
	}{
		{"survive", "survive", registry.Block{},
			"A new objective: survive to the end without going bankrupt."},
		{"account_renews", "account_renews", registry.Block{"segment": id("firms"), "account": id("hartley")},
			"A new objective: Hartley Group in Accounting firms renews."},

		{"customer_count default", "customer_count", registry.Block{"at_least": integer(8), "segment": id("bakeries")},
			"A new objective: keep at least 8 customers in Bakeries at the end of the game."},
		{"customer_count all segments", "customer_count", registry.Block{"at_least": integer(8)},
			"A new objective: keep at least 8 customers at the end of the game."},
		{"customer_count one", "customer_count", registry.Block{"at_least": integer(1), "on": on},
			"A new objective: keep at least 1 customer on 2027-02-15."},
		{"customer_count contract", "customer_count", registry.Block{"at_least": integer(3), "segment": id("firms"), "on": on},
			"A new objective: keep at least 3 accounts in Accounting firms on 2027-02-15."},
		{"customer_count on time", "customer_count", registry.Block{"at_least": integer(8), "segment": id("bakeries"), "on": onNoon},
			"A new objective: keep at least 8 customers in Bakeries on 2027-01-20 12:00 UTC."},
		{"customer_count on offset", "customer_count", registry.Block{"at_least": integer(8), "segment": id("bakeries"), "on": onOffset},
			"A new objective: keep at least 8 customers in Bakeries by 30 days after accepting."},
		{"customer_count during", "customer_count", registry.Block{"at_least": integer(8), "segment": id("bakeries"), "during": during},
			"A new objective: keep at least 8 customers in Bakeries from 2027-02-01 to 2027-02-15."},
		{"customer_count during offset", "customer_count", registry.Block{"at_least": integer(8), "segment": id("bakeries"), "during": duringOffset},
			"A new objective: keep at least 8 customers in Bakeries from accepting to 30 days after."},

		{"keep_cash_above default", "keep_cash_above", registry.Block{"amount": amount(100)},
			"A new objective: keep cash above 100.00 throughout the game."},
		{"keep_cash_above on", "keep_cash_above", registry.Block{"amount": amount(100), "on": on},
			"A new objective: keep cash above 100.00 on 2027-02-15."},
		{"keep_cash_above on offset", "keep_cash_above", registry.Block{"amount": amount(100), "on": onOffsetMixed},
			"A new objective: keep cash above 100.00 by 1 day 12 hours after accepting."},
		{"keep_cash_above during", "keep_cash_above", registry.Block{"amount": amount(100), "during": during},
			"A new objective: keep cash above 100.00 from 2027-02-01 to 2027-02-15."},
		{"keep_cash_above during offsets", "keep_cash_above", registry.Block{"amount": amount(100), "during": duringOffsets},
			"A new objective: keep cash above 100.00 from 1 day after accepting to 7 days after."},
		{"keep_cash_above during from a date", "keep_cash_above", registry.Block{"amount": amount(100), "during": duringFromDate},
			"A new objective: keep cash above 100.00 from 2027-02-01 to 30 days after accepting."},
		{"keep_cash_above during to a date", "keep_cash_above", registry.Block{"amount": amount(100), "during": duringToDate},
			"A new objective: keep cash above 100.00 from accepting to 2027-02-15."},

		{"mrr_at_least default", "mrr_at_least", registry.Block{"amount": amount(1000), "segment": id("bakeries")},
			"A new objective: MRR of at least 1000.00 in Bakeries at the end of the game."},
		{"mrr_at_least all segments on", "mrr_at_least", registry.Block{"amount": amount(1000), "on": on},
			"A new objective: MRR of at least 1000.00 on 2027-02-15."},
		{"mrr_at_least on offset", "mrr_at_least", registry.Block{"amount": amount(1000), "segment": id("bakeries"), "on": onOffset},
			"A new objective: MRR of at least 1000.00 in Bakeries by 30 days after accepting."},
		{"mrr_at_least during", "mrr_at_least", registry.Block{"amount": amount(1000), "segment": id("firms"), "during": during},
			"A new objective: MRR of at least 1000.00 in Accounting firms from 2027-02-01 to 2027-02-15."},
		{"mrr_at_least during offset", "mrr_at_least", registry.Block{"amount": amount(1000), "during": duringOffset},
			"A new objective: MRR of at least 1000.00 from accepting to 30 days after."},

		{"customers_lost_at_most default", "customers_lost_at_most",
			registry.Block{"count": integer(2), "segment": id("bakeries"), "cause": cause("unhappy")},
			"A new objective: at most 2 customers lost in Bakeries, unhappy with the service, throughout the game."},
		{"customers_lost_at_most no cause", "customers_lost_at_most", registry.Block{"count": integer(2)},
			"A new objective: at most 2 customers lost, unhappy with the service, throughout the game."},
		{"customers_lost_at_most other", "customers_lost_at_most",
			registry.Block{"count": integer(2), "segment": id("bakeries"), "cause": cause("other")},
			"A new objective: at most 2 customers lost in Bakeries, for other reasons, throughout the game."},
		{"customers_lost_at_most any", "customers_lost_at_most",
			registry.Block{"count": integer(2), "segment": id("bakeries"), "cause": cause("any")},
			"A new objective: at most 2 customers lost in Bakeries throughout the game."},
		{"customers_lost_at_most none", "customers_lost_at_most",
			registry.Block{"count": integer(0), "segment": id("bakeries"), "cause": cause("unhappy")},
			"A new objective: no customer lost in Bakeries, unhappy with the service, throughout the game."},
		{"customers_lost_at_most one account", "customers_lost_at_most",
			registry.Block{"count": integer(1), "segment": id("firms"), "cause": cause("any")},
			"A new objective: at most 1 account lost in Accounting firms throughout the game."},
		{"customers_lost_at_most none contract", "customers_lost_at_most",
			registry.Block{"count": integer(0), "segment": id("firms"), "cause": cause("any")},
			"A new objective: no account lost in Accounting firms throughout the game."},
		{"push_prospects_lost_at_most", "push_prospects_lost_at_most",
			registry.Block{"push": id("launch"), "at_most": integer(60)},
			"A new objective: lose at most 60 of launch's prospects to poor service."},
		{"customers_lost_at_most on", "customers_lost_at_most",
			registry.Block{"count": integer(2), "segment": id("bakeries"), "cause": cause("unhappy"), "on": on},
			"A new objective: at most 2 customers lost in Bakeries, unhappy with the service, by 2027-02-15."},
		{"customers_lost_at_most on offset", "customers_lost_at_most",
			registry.Block{"count": integer(2), "segment": id("bakeries"), "cause": cause("any"), "on": onOffset},
			"A new objective: at most 2 customers lost in Bakeries by 30 days after accepting."},
		{"customers_lost_at_most during", "customers_lost_at_most",
			registry.Block{"count": integer(2), "cause": cause("other"), "during": during},
			"A new objective: at most 2 customers lost, for other reasons, from 2027-02-01 to 2027-02-15."},
		{"customers_lost_at_most during offset", "customers_lost_at_most",
			registry.Block{"count": integer(2), "segment": id("bakeries"), "cause": cause("unhappy"), "during": duringOffset},
			"A new objective: at most 2 customers lost in Bakeries, unhappy with the service, from accepting to 30 days after."},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, err := set(t).Effects.Lookup("add_objective")
			if err != nil {
				t.Fatal(err)
			}
			p := registry.Block{paramObjective: {Type: registry.ObjectiveDef,
				Objective: &registry.ObjectiveValue{Kind: c.kind, Params: c.params}}}
			if got := e.Impl.Text(p, testNames{}); got != c.want {
				t.Errorf("Text = %q,\n want %q", got, c.want)
			}
		})
	}
}

// fakeEffectGame records the models an unlock_models unlocks.
type fakeEffectGame struct {
	registry.EffectGame
	unlocked [][]string
}

func (g *fakeEffectGame) UnlockModels(models []string) { g.unlocked = append(g.unlocked, models) }

// unlock_models takes 1 to 16 model ids and marks them shown through the
// game, in order; its sentence names them by their labels.
//
// @test-link [[rule_unlock_models_offer_effect]]
// @test-link [[req_offer_effects]]
// @test-link [[specification_offer_effects_registry]]
func TestUnlockModels(t *testing.T) {
	e, err := set(t).Effects.Lookup("unlock_models")
	if err != nil {
		t.Fatal(err)
	}
	list := func(n int) registry.Raw {
		r := registry.Raw{Kind: registry.RawList}
		for i := range n {
			r.Items = append(r.Items, str(fmt.Sprintf("model-%d", i)))
		}
		return r
	}
	p := check(t, e.Params, block(map[string]registry.Raw{"models": {Kind: registry.RawList,
		Items: []registry.Raw{str("hdd-8tb-nas"), str("switch-16p")}}}))
	g := &fakeEffectGame{}
	e.Impl.Apply(g, p)
	if len(g.unlocked) != 1 || !slices.Equal(g.unlocked[0], []string{"hdd-8tb-nas", "switch-16p"}) {
		t.Errorf("unlocked %v", g.unlocked)
	}
	if got, want := e.Impl.Text(p, testNames{}), "Makes 8 TB NAS hard drive, 16-port switch available to buy."; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
	check(t, e.Params, block(map[string]registry.Raw{"models": list(16)}))
	for _, n := range []int{0, 17} {
		if _, errs := e.Params.Check(block(map[string]registry.Raw{"models": list(n)})); errs == nil {
			t.Errorf("%d models accepted", n)
		}
	}
}
