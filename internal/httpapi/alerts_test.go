package httpapi

import (
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// outOfReachSession is first-server-hardware with its office's line failing
// half an hour in, and a rule on the app server's cpu: an hour later the
// player cannot reach the app server's site.
func outOfReachSession(t *testing.T) *session.Session {
	t.Helper()
	set := registries(t)
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile("../../testdata/scenarios/valid/first-server-hardware/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, e := range [][2]string{
		{"events:\n", "events:\n  - {id: dies, kind: part_failure, target: line1, timing: {at: \"2027-01-04T00:30:00Z\"}, expect: felt}\n"},
	} {
		if strings.Count(text, e[0]) != 1 {
			t.Fatalf("%q is not in the fixture once", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertSet("busy", "app.cpu>=0"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Step(3600, false); err != nil {
		t.Fatal(err)
	}
	return s
}

// With a site box out of reach, the player's alerts listing gives no
// observed value for the rule on its cpu, as the state shows no data, and
// the omniscient listing gives the real one.
//
// @test-link [[rule_player_reaches_site_box]]
// @test-link [[rule_hardware_health_sensor]]
// @test-link [[rule_two_views]]
// @test-link [[rule_alerts_listing_fields]]
func TestAlertsReadInTheRequestsView(t *testing.T) {
	s := outOfReachSession(t)
	rule := func(v view.View) AlertRule {
		t.Helper()
		d := Alerts(s, v)
		if len(d.Alerts) != 1 {
			t.Fatalf("the listing holds %d rules, want 1", len(d.Alerts))
		}
		return d.Alerts[0]
	}
	if r := rule(view.Player); r.Observed != nil {
		t.Errorf("the player's listing observes %v with the box out of reach", r.Observed)
	}
	if r := rule(view.Omniscient); r.Observed == nil {
		t.Error("the omniscient listing has no observed value")
	}
}
