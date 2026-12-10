package scenario

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

const nightCrash = "kind: crash\n    target: app\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    params: {recovery: auto, recover_after: \"25m\"}\n    expect: unnoticed"

// Stage 3 checks each event against its kind: a target required and
// resolved among the boxes or the segments by the kind, refused for a kind
// acting on nothing, and an expect value the kind accepts.
//
// @test-link [[rule_event_target_and_expect_by_kind]]
// @test-link [[specification_event_target_kind]]
func TestEventTargetAndExpectByKind(t *testing.T) {
	reg := standIns(t)
	for _, c := range []struct {
		name, event, code, path string
	}{
		{"a crash without target", "kind: crash\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    params: {recovery: manual}\n    expect: felt", CodeTargetRequired, "events[0]"},
		{"a crash on a segment", strings.Replace(nightCrash, "target: app", "target: bakeries", 1), CodeUnknownReference, "events[0].target"},
		{"a crash expected offered", strings.Replace(nightCrash, "expect: unnoticed", "expect: offered", 1), CodeExpectNotForKind, "events[0].expect"},
		{"a segment kind without target", "kind: segment_standin\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    expect: felt", CodeTargetRequired, "events[0]"},
		{"a segment kind on a box", "kind: segment_standin\n    target: app\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    expect: felt", CodeUnknownReference, "events[0].target"},
		{"a segment kind expected unnoticed", "kind: segment_standin\n    target: bakeries\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    expect: unnoticed", CodeExpectNotForKind, "events[0].expect"},
		{"a kind without target given one", "kind: none_standin\n    target: app\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    expect: offered", CodeTargetRefused, "events[0].target"},
	} {
		t.Run(c.name, func(t *testing.T) {
			one(t, findings(t, reg, edit(t, nightCrash, c.event), Input{}), StageSemantics, c.code, c.path)
		})
	}

	for _, ok := range []string{
		"kind: segment_standin\n    target: bakeries\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    expect: felt",
		"kind: none_standin\n    timing: {at: \"2027-01-12T02:00:00Z\"}\n    expect: offered",
	} {
		s, err := Load(reg, edit(t, nightCrash, ok), Input{})
		if err != nil {
			t.Fatalf("%s: %v", ok, err)
		}
		roundTrip(t, s)
	}
}

// A background timing loads with its defaults, writes its block in the
// canonical JSON, and loads back the same; from and to lie within the game,
// to possibly at its end.
//
// @test-link [[rule_background_timing]]
func TestBackgroundTimingLoads(t *testing.T) {
	reg := standIns(t)
	data := edit(t, "timing: {at: \"2027-01-12T02:00:00Z\"}", "timing: {background: {mean_interval: \"14d\", to: \"2027-02-15T00:00:00Z\"}}")
	s, err := Load(reg, data, Input{})
	if err != nil {
		t.Fatal(err)
	}
	tm := s.Events[0].Timing
	if tm.Kind != TimingBackground || tm.Params["max"].Int != 100 || tm.Params["mean_interval"].Duration.Hours() != 14*24 {
		t.Errorf("timing %+v", tm)
	}
	c := roundTrip(t, s)
	if !bytes.Contains(c, []byte(`"timing":{"background":{"mean_interval":"14d","to":"2027-02-15T00:00:00Z","max":100}}`)) {
		t.Errorf("canonical JSON: %s", c)
	}
	one(t, findings(t, reg, edit(t, "timing: {at: \"2027-01-12T02:00:00Z\"}", "timing: {background: {mean_interval: \"14d\", from: \"2027-02-15T00:00:00Z\"}}"), Input{}),
		StageSemantics, CodeInstantOutside, "events[0].timing.background.from")
	one(t, findings(t, reg, edit(t, "timing: {at: \"2027-01-12T02:00:00Z\"}", "timing: {background: {mean_interval: \"30m\"}}"), Input{}),
		StageSchema, CodeOutOfRange, "events[0].timing.background.mean_interval")
}

// roundTrip checks load(canonical(s)) is s, and returns the canonical JSON.
func roundTrip(t *testing.T, s *Scenario) []byte {
	t.Helper()
	reg := standIns(t)
	c, err := Canonical(reg, s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Load(reg, c, Input{JSON: true})
	if err != nil {
		t.Fatalf("the canonical JSON does not load: %v\n%s", err, c)
	}
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
	return c
}

// A when timing loads with its defaults and its delay beside it, 0 when
// absent, writes both in the canonical JSON and loads back the same; a
// delay without when, or out of its range, is refused.
//
// @test-link [[rule_conditional_timing]]
func TestConditionalTimingLoads(t *testing.T) {
	reg := standIns(t)
	at := "timing: {at: \"2027-01-12T02:00:00Z\"}"
	s, err := Load(reg, edit(t, at, "timing: {when: {observable: bakeries.customers, op: \">\", value: 12}, delay: \"2h\"}"), Input{})
	if err != nil {
		t.Fatal(err)
	}
	tm := s.Events[0].Timing
	if tm.Kind != TimingWhen || tm.Delay.Hours() != 2 || tm.Params["for"].Duration.Minutes() != 1 || tm.Params["observable"].Text != "bakeries.customers" || tm.Params["value"].Decimal != 12 {
		t.Errorf("timing %+v", tm)
	}
	c := roundTrip(t, s)
	if !bytes.Contains(c, []byte(`"timing":{"when":{"observable":"bakeries.customers","op":">","value":"12","for":"1m"},"delay":"2h"}`)) {
		t.Errorf("canonical JSON: %s", c)
	}
	s, err = Load(reg, edit(t, at, "timing: {when: {observable: cash, op: \"<\", value: \"5000.50\", for: \"1d\"}}"), Input{})
	if err != nil {
		t.Fatal(err)
	}
	if s.Events[0].Timing.Delay != 0 {
		t.Errorf("delay %v without one", s.Events[0].Timing.Delay)
	}
	roundTrip(t, s)

	one(t, findings(t, reg, edit(t, at, at[:len(at)-1]+", delay: \"1h\"}"), Input{}), StageSchema, CodeBadValue, "events[0].timing.delay")
	one(t, findings(t, reg, edit(t, at, "timing: {when: {observable: cash, op: \"<\", value: 1}, delay: \"31d\"}"), Input{}), StageSchema, CodeOutOfRange, "events[0].timing.delay")
	one(t, findings(t, reg, edit(t, at, "timing: {when: {observable: cash, op: \"<\", value: 1, for: \"30s\"}}"), Input{}), StageSchema, CodeOutOfRange, "events[0].timing.when.for")
}
