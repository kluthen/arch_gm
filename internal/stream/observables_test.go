package stream

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// signalsGame is few-days over half a day with delayed signals on the
// bakeries and a segment, cafes, not active until an offer opening at
// 01:00 activates it, accepted at once: its save at the end.
func signalsGame(t *testing.T, set *registry.Set) *save.Document {
	t.Helper()
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	text = text[:strings.Index(text, "\nevents:\n")] + `
events:
  - id: cafes-deal
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params: {category: business, title: "Cafes", offer: "Cafes.", answer_within: "1h", effects: [{kind: activate_segment, segment: cafes}]}
    expect: offered
`
	for _, e := range [][2]string{
		{`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-04T03:00:00Z"`},
		{`actions: [restart, resize]`, `actions: [restart, resize, accept_offer, decline_offer]`},
		{`      acquisition:   {model: steady_rate, per_month: 4}
`, `      acquisition:   {model: steady_rate, per_month: 4}
      signals:       {model: delayed_signals}
    - id: cafes
      kind: self_serve
      label: "Cafes"
      active: false
      initial_customers: 5
      price_per_month: "29.00"
      utc_offset: "+00:00"
      activity:      {model: weekly_table, weekdays: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1],
                      weekend: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1]}
      journey:       {model: request_response, requests_per_customer_per_second: 0.1,
                      apdex_t: "500ms", timeout: "30s", steps: [{box: app, cpu_ms: 10}]}
`},
		{`    - {from: app, to: db}`, `    - {from: cafes, to: app}
    - {from: app, to: db}`},
	} {
		if strings.Count(text, e[0]) != 1 {
			t.Fatalf("edit %q", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(3601, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act("accept_offer", "cafes-deal", nil); err != nil {
		t.Fatal(err)
	}
	for !s.Ended() {
		if _, err := s.Step(86400, false); err != nil {
			t.Fatal(err)
		}
	}
	return s.Save()
}

// v0.3's observables are in the stream (spec D229): hello lists each
// segment's MRR and tickets and the social mentions, an inactive
// segment's included; frames carry their values under their names, an
// inactive segment's left out until its activation; the omniscient
// stream adds the omniscient names to hello and to the frames' omniscient
// observables.
//
// @test-link [[specification_v03_stream_additions]]
// @test-link [[rule_business_observables_history]]
func TestStreamCarriesV03Observables(t *testing.T) {
	set := registries(t)
	doc := signalsGame(t, set)
	msgs, _, _ := cut(t, set, doc, view.Player, time.Hour)
	var names []string
	for _, o := range msgs[0].(*Hello).Observables {
		names = append(names, o.Name)
	}
	for _, n := range []string{"bakeries.mrr", "cafes.mrr", "bakeries.tickets", "cafes.tickets", "social", "cafes.customers"} {
		if !slices.Contains(names, n) {
			t.Errorf("hello lacks %s: %v", n, names)
		}
	}
	for _, n := range []string{"reputation", "bakeries.remembered"} {
		if slices.Contains(names, n) {
			t.Errorf("the player hello lists %s", n)
		}
	}
	fs := frames(msgs)
	if len(fs) != 3 {
		t.Fatalf("%d frames", len(fs))
	}
	figures := func(f *Frame) map[string]any {
		out := map[string]any{}
		for _, fig := range f.Business {
			out[fig.Name] = fig.Value
		}
		return out
	}
	first, last := figures(fs[0]), figures(fs[2])
	if first["bakeries.mrr"] != "490.00" || first["bakeries.tickets"] == nil || first["social"] == nil {
		t.Errorf("first frame %v", first)
	}
	if _, ok := first["cafes.mrr"]; ok {
		t.Errorf("cafes in a frame before its activation: %v", first)
	}
	if last["cafes.mrr"] != "145.00" || last["cafes.tickets"] != int64(0) {
		t.Errorf("last frame %v", last)
	}
	b, err := Marshal(fs[2])
	if err != nil {
		t.Fatal(err)
	}
	social, err := encode(last["social"])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"cafes.mrr":"145.00"`) || !strings.HasSuffix(string(b), `"social":`+string(social)+`}`) {
		t.Errorf("frame JSON %s", b)
	}

	msgs, _, _ = cut(t, set, doc, view.Omniscient, time.Hour)
	names = names[:0]
	for _, o := range msgs[0].(*Hello).Observables {
		names = append(names, o.Name)
	}
	om := frames(msgs)[0].Omniscient.Observables
	for _, n := range []string{"reputation", "bakeries.remembered", "cafes.worst", "bakeries.grievances"} {
		if _, ok := om[n]; !slices.Contains(names, n) || !ok {
			t.Errorf("the omniscient stream lacks %s", n)
		}
	}
}

// A billing notice with day-level cash carries invoice_payments after its
// revenue, any other v0.1's fields exactly; both validate, and no other
// order does.
//
// @test-link [[rule_notice_kinds]]
// @test-link [[specification_v03_stream_additions]]
func TestBillingNoticeFieldsValidate(t *testing.T) {
	raw, err := os.ReadFile("../../schema/stream-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(raw, &sch); err != nil {
		t.Fatal(err)
	}
	notice := func(fields ...string) string {
		var parts []string
		for _, f := range fields {
			parts = append(parts, `{"name":"`+f+`","value":"1.00"}`)
		}
		return `{"type":"notice","seq":2,"tick":0,"kind":"billing","severity":"info","text":"Billing.","fields":[` + strings.Join(parts, ",") + `]}`
	}
	for _, tc := range []struct {
		fields []string
		valid  bool
	}{
		{[]string{"revenue", "charges", "expenses", "balance"}, true},
		{[]string{"revenue", "invoice_payments", "charges", "expenses", "balance"}, true},
		{[]string{"revenue", "charges", "expenses", "balance", "invoice_payments"}, false},
		{[]string{"revenue", "invoice_payments", "charges", "expenses"}, false},
	} {
		errs := check(sch, sch, decode(t, notice(tc.fields...)), "")
		if (errs == nil) != tc.valid {
			t.Errorf("%v: valid %v, errors %v", tc.fields, errs == nil, errs)
		}
	}
}
