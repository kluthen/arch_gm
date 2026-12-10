package scenario

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

const push = "kind: marketing_push\n    target: bakeries\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    params: {prospects: 6000, duration: \"1d\"}\n    expect: felt"

// Stage 3 checks a marketing push (MS v0.3 §8.2): ahead with announce ahead
// and only then; never announced ahead with a when timing; min_apdex below
// the target's adequacy; its target a segment, expected felt. A push that
// keeps them loads. (A contract target and an inactive one have their
// fixtures.)
//
// @test-link [[req_marketing_pushes]]
// @test-link [[rule_push_announcement]]
// @test-link [[specification_marketing_push_state]]
func TestMarketingPushChecks(t *testing.T) {
	reg := realEntries(t)
	params := func(p string) string {
		return strings.Replace(push, `{prospects: 6000, duration: "1d"}`, `{prospects: 6000, duration: "1d", `+p+`}`, 1)
	}
	for _, c := range []struct {
		name, event, code, path string
	}{
		{"announce ahead without ahead", params(`announce: ahead`), CodeAheadOnly, "events[0].params.ahead"},
		{"ahead with announce at_start", params(`announce: at_start, ahead: "2d"`), CodeAheadOnly, "events[0].params.ahead"},
		{"ahead with announce none", params(`ahead: "2d"`), CodeAheadOnly, "events[0].params.ahead"},
		{"announce ahead with when", strings.Replace(params(`announce: ahead, ahead: "2d"`), `{at: "2027-01-12T02:00:00Z"}`,
			`{when: {observable: bakeries.customers, op: ">", value: 12}}`, 1), CodeAheadWithWhen, "events[0].params.announce"},
		{"min_apdex at adequacy", params(`min_apdex: 0.85`), CodeMinApdex, "events[0].params.min_apdex"},
		{"min_apdex above adequacy", params(`min_apdex: 0.9`), CodeMinApdex, "events[0].params.min_apdex"},
		{"a push on a box", strings.Replace(push, "target: bakeries", "target: app", 1), CodeUnknownReference, "events[0].target"},
		{"a push expected unnoticed", strings.Replace(push, "expect: felt", "expect: unnoticed", 1), CodeExpectNotForKind, "events[0].expect"},
	} {
		t.Run(c.name, func(t *testing.T) {
			one(t, findings(t, reg, edit(t, nightCrash, c.event), Input{}), StageSemantics, c.code, c.path)
		})
	}

	for _, ok := range []string{
		push,
		params(`announce: ahead, ahead: "2d", min_apdex: 0.84, visit_length: "1h", conversion: 0.3`),
		strings.Replace(params(`announce: at_start`), `{at: "2027-01-12T02:00:00Z"}`, `{when: {observable: bakeries.customers, op: ">", value: 12}}`, 1),
		strings.Replace(params(`announce: ahead, ahead: "30d"`), `{at: "2027-01-12T02:00:00Z"}`, `{background: {mean_interval: "14d"}}`, 1),
	} {
		s, err := Load(reg, edit(t, nightCrash, ok), Input{})
		if err != nil {
			t.Fatalf("%s: %v", ok, err)
		}
		c, err := Canonical(reg, s)
		if err != nil {
			t.Fatal(err)
		}
		if back, err := Load(reg, c, Input{JSON: true}); err != nil || !reflect.DeepEqual(back, s) {
			t.Fatalf("load(canonical(s)) differs from s: %v\n%s", err, c)
		}
	}
}

// Stage 3 checks an objective judged over a push (MS §15.1): its push a
// marketing_push event with a fixed or windowed timing, never background or
// conditional (push_objective_timing); neither on nor during; a push of
// another id, or an event that starts none, refused as a reference. One
// naming a fixed or windowed push loads, its mode the fixed push mode.
//
// @test-link [[rule_objective_push_prospects_lost_at_most]]
func TestPushObjectiveChecks(t *testing.T) {
	reg := realEntries(t)
	const objective = "  - {kind: customer_count, params: {at_least: 8}}\n"
	withObjective := func(event, params string) []byte {
		data := edit(t, nightCrash, event)
		o := objective + "  - {kind: push_prospects_lost_at_most, params: {" + params + "}}\n"
		return []byte(strings.Replace(string(data), objective, o, 1))
	}
	timing := func(t string) string { return strings.Replace(push, `{at: "2027-01-12T02:00:00Z"}`, t, 1) }
	for _, c := range []struct {
		name, event, params, code, path string
	}{
		{"a background push", timing(`{background: {mean_interval: "14d"}}`), "push: night-crash, at_most: 10",
			CodePushObjective, "objectives[2].params.push"},
		{"a conditional push", timing(`{when: {observable: bakeries.customers, op: ">", value: 12}}`), "push: night-crash, at_most: 10",
			CodePushObjective, "objectives[2].params.push"},
		{"with on", push, `push: night-crash, at_most: 10, on: "2027-01-20T00:00:00Z"`,
			CodeModeNotForKind, "objectives[2].params.on"},
		{"with during", push, `push: night-crash, at_most: 10, during: {from: "2027-01-10T00:00:00Z", to: "2027-01-20T00:00:00Z"}`,
			CodeModeNotForKind, "objectives[2].params.during"},
		{"no such event", push, "push: launch, at_most: 10", CodeUnknownReference, "objectives[2].params.push"},
		{"an event starting no push", nightCrash, "push: night-crash, at_most: 10", CodeUnknownReference, "objectives[2].params.push"},
	} {
		t.Run(c.name, func(t *testing.T) {
			one(t, findings(t, reg, withObjective(c.event, c.params), Input{}), StageSemantics, c.code, c.path)
		})
	}
	for _, event := range []string{push, timing(`{window: {from: "2027-01-12T00:00:00Z", to: "2027-01-13T00:00:00Z"}}`)} {
		s, err := Load(reg, withObjective(event, "push: night-crash, at_most: 10"), Input{})
		if err != nil {
			t.Fatalf("%s: %v", event, err)
		}
		if o := s.Objectives[2]; o.Mode.Mode != registry.ModePush || !o.Counts {
			t.Errorf("%s: mode %v, counts %t; want push, counting", event, o.Mode.Mode, o.Counts)
		}
	}
}

// A segment's customers at the start: a self-serve segment's
// initial_customers, a contract segment's accounts, every segment's
// together for no id, and none for a segment declared inactive.
//
// @test-link [[rule_customer_count_objective_is_a_floor]]
func TestStartingCustomers(t *testing.T) {
	reg := standIns(t)
	data := readFile(t, validDir+"/v03-reference/scenario.yaml")
	s := mustLoad(t, reg, data, Input{})
	for _, c := range []struct {
		segment string
		want    int64
	}{{"bakeries", 60}, {"firms", 10}, {"cafes", 30}, {"", 100}, {"nobody", 0}} {
		if got := s.StartingCustomers(c.segment); got != c.want {
			t.Errorf("StartingCustomers(%q) = %d, want %d", c.segment, got, c.want)
		}
	}
	const cafes = "      label: \"Cafes\"\n"
	if strings.Count(string(data), cafes) != 1 {
		t.Fatalf("%q is not in v03-reference exactly once", cafes)
	}
	inactive := mustLoad(t, reg, []byte(strings.Replace(string(data), cafes, cafes+"      active: false\n", 1)), Input{})
	if got := inactive.StartingCustomers("cafes"); got != 0 {
		t.Errorf("an inactive segment's StartingCustomers = %d, want 0", got)
	}
	if got := inactive.StartingCustomers(""); got != 70 {
		t.Errorf("every segment's StartingCustomers with cafes inactive = %d, want 70", got)
	}
}
