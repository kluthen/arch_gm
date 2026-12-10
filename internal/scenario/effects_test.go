package scenario

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// allEffects are an opportunity's effects of every kind, in the order
// the test expects them: an inactive contract segment activated, then an
// account added to it in the same offer.
const allEffects = `      effects:
        - {kind: activate_segment, segment: cafes}
        - kind: add_account
          segment: cafes
          account: {id: loaf, label: "Loaf Ltd", users: 25, contract_value: "3000.00", term_months: 12, invoicing: monthly}
        - {kind: add_objective, objective: {kind: customer_count, params: {at_least: 5, on: "+30d"}}}
        - {kind: unlock_sizes, box: app, sizes: [vm-2]}
        - {kind: unlock_actions, actions: [resize]}
        - {kind: start_push, segment: bakeries, delay: "1d", prospects: 200, duration: "2d"}
        - {kind: cash, amount: "5000.00"}
        - {kind: add_expense, expense: {id: support, label: "Support desk", amount: "300.00"}}
`

// offerScenario is the add-account-segment-not-active fixture, a
// self-serve segment and an inactive contract segment, its events one
// opportunity with the given effects.
func offerScenario(t *testing.T, effects string) []byte {
	t.Helper()
	data := readFile(t, filepath.Join(invalidDir, "add-account-segment-not-active.yaml"))
	i := bytes.Index(data, []byte("\nevents:\n"))
	if i < 0 {
		t.Fatal("the fixture has no events")
	}
	return append(data[:i:i], `
events:
  - id: big-deal
    kind: opportunity
    timing: {at: "2027-01-20T09:00:00Z"}
    params:
      category: business
      title: "Cafe chains want in"
      offer: "Open the cafe chains, sign Loaf Ltd, and run a launch campaign."
      answer_within: "3d"
`+effects+`    expect: offered
`...)
}

// An opportunity with an effect of every kind loads against the real
// entries: its effects decoded in order, the added objective's on an
// offset from the acceptance that resolves to the acceptance plus 30 days,
// and its canonical JSON loads back to the same scenario and bytes.
//
// @test-link [[req_offer_effects]]
// @test-link [[specification_offer_effects_registry]]
func TestOfferEffectsLoad(t *testing.T) {
	reg := realEntries(t)
	s := mustLoad(t, reg, offerScenario(t, allEffects), Input{})
	if len(s.Events) != 1 {
		t.Fatalf("%d events, want 1", len(s.Events))
	}
	v := s.Events[0].Params["effects"]
	if v.Type != registry.EffectList {
		t.Fatalf("effects is a %v, want an effect list", v.Type)
	}
	var kinds []string
	for _, ev := range v.Effects {
		kinds = append(kinds, ev.Kind)
	}
	want := "activate_segment add_account add_objective unlock_sizes unlock_actions start_push cash add_expense"
	if got := strings.Join(kinds, " "); got != want {
		t.Fatalf("effect kinds %s, want %s", got, want)
	}

	if a := v.Effects[1].Params["account"].Record; a["id"].Text != "loaf" || a["payment_terms_days"].Int != 30 {
		t.Errorf("the added account %+v, want loaf with payment_terms_days 30 by default", a)
	}
	o := v.Effects[2].Params["objective"].Objective
	if o == nil || o.Kind != "customer_count" {
		t.Fatalf("the added objective %+v, want a customer_count", o)
	}
	on := o.Params[registry.ParamOn]
	if !on.Relative || on.Offset != 30*24*time.Hour || !on.Instant.IsZero() {
		t.Fatalf("on %+v, want an offset of 30 days, unresolved", on)
	}
	accepted := time.Date(2027, 1, 21, 15, 30, 0, 0, time.UTC)
	if r := on.Resolved(accepted); r.Relative || !r.Instant.Equal(accepted.Add(30*24*time.Hour)) {
		t.Errorf("on resolved against %s: %+v, want %s", accepted, r, accepted.Add(30*24*time.Hour))
	}

	c := canonical(t, reg, s)
	back := mustLoad(t, reg, c, Input{JSON: true})
	if !reflect.DeepEqual(back, s) {
		t.Errorf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
	if again := canonical(t, reg, back); !bytes.Equal(again, c) {
		t.Errorf("canonical(load(canonical(s))) differs:\n%s\n%s", again, c)
	}
}

// An effect of an unknown kind is refused, its message listing the known
// kinds.
//
// @test-link [[req_offer_effects]]
// @test-link [[specification_offer_effects_registry]]
func TestOfferEffectUnknownKind(t *testing.T) {
	reg := realEntries(t)
	data := offerScenario(t, strings.Replace(allEffects, "{kind: cash,", "{kind: refund,", 1))
	f := one(t, findings(t, reg, data, Input{}), StageSchema, CodeUnknownKind, "events[0].params.effects[6].kind")
	for _, k := range reg.Effects.Names() {
		if !strings.Contains(f.Message, k) {
			t.Errorf("message %q does not list the kind %s", f.Message, k)
		}
	}
}

// An added account_renews may name an account an earlier effect of its own
// offer adds; named before that effect, it is refused (the driver's ruling
// on chunk 12b, as another offer's account is). An add_expense whose id
// another offer's add_expense gives is refused as a duplicate id.
//
// @test-link [[rule_objectives_added_by_offers]]
// @test-link [[specification_offer_effects_registry]]
func TestOfferEffectReferencesInOrder(t *testing.T) {
	reg := realEntries(t)
	const add = `        - {kind: activate_segment, segment: cafes}
        - kind: add_account
          segment: cafes
          account: {id: loaf, label: "Loaf Ltd", users: 25, contract_value: "3000.00", term_months: 12, invoicing: monthly}
`
	const renews = "        - {kind: add_objective, objective: {kind: account_renews, params: {segment: cafes, account: loaf}}}\n"
	mustLoad(t, reg, offerScenario(t, "      effects:\n"+add+renews), Input{})
	one(t, findings(t, reg, offerScenario(t, "      effects:\n"+renews+add), Input{}), StageSemantics, CodeUnknownReference,
		"events[0].params.effects[0].objective.params.account")

	const expense = "        - {kind: add_expense, expense: {id: desk, label: \"Desk\", amount: \"1.00\"}}\n"
	data := offerScenario(t, "      effects:\n"+expense)
	data = append(data, `  - id: second-deal
    kind: opportunity
    timing: {at: "2027-01-22T09:00:00Z"}
    params:
      category: business
      title: "Another offer"
      offer: "More of the same."
      answer_within: "3d"
      effects:
`+expense+`    expect: offered
`...)
	one(t, findings(t, reg, data, Input{}), StageSemantics, CodeDuplicateID, "events[1].params.effects[0].expense.id")
}
