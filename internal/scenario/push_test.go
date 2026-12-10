package scenario

import (
	"reflect"
	"strings"
	"testing"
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
