package scenario

import (
	"bytes"
	"testing"
	"time"
)

// A data's label and tier, settle_after and the data-loss events load, and
// come back as written from the canonical JSON; a default leaves no trace.
//
// @test-link [[specification_scenario_box_data]]
// @test-link [[rule_data_named_apart_from_box]]
// @test-link [[rule_service_tiers_and_objectives]]
func TestDataLabelTargetsAndLossEventsLoad(t *testing.T) {
	reg := registered(t)
	data := editSix(t,
		"data: {id: main, gb: 50}", `data: {id: main, gb: 50, label: "Orders", targets: {rpo: 1h, rto: 4h}}`,
		"\ncustomers:\n", "\nsettle_after: 24h\ncustomers:\n",
		"  - {kind: survive}\n", "  - {kind: survive}\n  - {kind: rpo_met, params: {data: main}}\n  - {kind: rto_met}\n",
		"events: []", `events:
  - {id: oops, kind: data_deleted, target: data.main, timing: {at: "2027-01-05T10:00:00Z"}, params: {share: 0.5, noticed: false}, expect: unnoticed}
  - {id: locked, kind: ransomware, timing: {at: "2027-01-05T11:00:00Z"}, expect: felt}
  - {id: region, kind: region_outage, timing: {at: "2027-01-05T12:00:00Z"}, params: {duration: 2h, data_lost: true}, expect: felt}
  - {id: bb, kind: backup_broken, target: image.db-main-1, timing: {at: "2027-01-05T13:00:00Z"}, expect: unnoticed}`)
	s, err := Load(reg, data, Input{})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	d := s.Architecture.Boxes[indexOfBox(t, s, "db-main-1")].Data
	if d.Label != "Orders" || !d.HasTargets || d.Targets.RPO != time.Hour || d.Targets.RTO != 4*time.Hour || s.SettleAfter != 24*time.Hour {
		t.Fatalf("data %+v, settle_after %v", d, s.SettleAfter)
	}
	c := canonical(t, reg, s)
	back := mustLoad(t, reg, c, Input{})
	if !bytes.Equal(canonical(t, reg, back), c) || back.SettleAfter != 24*time.Hour {
		t.Error("the canonical JSON does not load back to itself")
	}
	plain := mustLoad(t, reg, editSix(t, "\ncustomers:\n", "\nsettle_after: 72h\ncustomers:\n"), Input{})
	if bytes.Contains(canonical(t, reg, plain), []byte("settle_after")) {
		t.Error("the default settle_after is written")
	}
}

// A data-loss event on a data or an image that does not exist, and a tier
// objective on a data that does not, are refused.
//
// @test-link [[rule_event_target_and_expect_by_kind]]
func TestLossEventTargetsAreChecked(t *testing.T) {
	reg := registered(t)
	for _, c := range []struct{ event, objective string }{
		{`{id: e, kind: data_deleted, target: data.nope, timing: {at: "2027-01-05T10:00:00Z"}, expect: felt}`, "{kind: survive}"},
		{`{id: e, kind: data_deleted, target: db-main-1, timing: {at: "2027-01-05T10:00:00Z"}, expect: felt}`, "{kind: survive}"},
		{`{id: e, kind: backup_broken, target: image.gateway, timing: {at: "2027-01-05T10:00:00Z"}, expect: felt}`, "{kind: survive}"},
		{`{id: e, kind: ransomware, target: data.main, timing: {at: "2027-01-05T10:00:00Z"}, expect: felt}`, "{kind: survive}"},
		{`{id: e, kind: ransomware, timing: {at: "2027-01-05T10:00:00Z"}, expect: felt}`, "{kind: rpo_met, params: {data: nope}}"},
	} {
		data := editSix(t, "events: []", "events:\n  - "+c.event, "  - {kind: survive}\n", "  - "+c.objective+"\n")
		if _, err := Load(reg, data, Input{}); err == nil {
			t.Errorf("accepted event %s with objective %s", c.event, c.objective)
		}
	}
}

func indexOfBox(t testing.TB, s *Scenario, id string) int {
	t.Helper()
	for i, b := range s.Architecture.Boxes {
		if b.ID == id {
			return i
		}
	}
	t.Fatalf("no box %s", id)
	return -1
}
