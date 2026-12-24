package sim

import (
	"bytes"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/market"
)

// A game of a peak_end segment with remembered_hazard churn and an hour's
// outage at 11:00 on its first Wednesday.
func peakEndSpec() spec {
	s := defaults()
	s.satisfaction = "{model: peak_end}"
	s.churn = "{model: remembered_hazard}"
	s.events = crashAt("outage", "app", "2027-01-06T11:00:00Z", "1h")
	return s
}

// Under peak_end the omniscient view reads the segment's remembered
// satisfaction, worst episode and grievances; an hour's outage raises the
// worst episode and ends in a grievance, and lowers R below the stock's
// share. The memories' section is present, and a game restored from its
// encoding mid-game is the same game, R included.
//
// @test-link [[rule_omniscient_customer_observables]]
// @test-link [[rule_remembered_satisfaction]]
// @test-link [[rule_grievance_per_incident]]
// @test-link [[specification_state_optional_sections]]
func TestPeakEndMemoriesInTheGame(t *testing.T) {
	g := newGame(t, peakEndSpec(), Options{})
	if !slices.Contains(g.optional, memoriesSection) {
		t.Fatal("a peak_end game has no memories section")
	}
	s := market.SeamOf(&g.market).Seg(0)
	if r := omniscient(t, g, "bakeries.remembered"); !r.Data || r.Float != s.State().Remembered || r.Float <= s.State().Satisfaction {
		t.Errorf("remembered at the start %+v; want R %v, above the stock %v", r, s.State().Remembered, s.State().Satisfaction)
	}
	stepTo(t, g, 2*86400+12*3600+10*60) // 10 minutes after the restart's end
	if s.State().Worst < 0.9 || s.State().Grievances < 0.99 || s.State().Incident {
		t.Errorf("after the outage: worst %v, grievances %v, incident %v; want a worst episode near 1 and one grievance",
			s.State().Worst, s.State().Grievances, s.State().Incident)
	}
	for name, want := range map[string]float64{
		"bakeries.remembered": s.State().Remembered, "bakeries.worst": s.State().Worst, "bakeries.grievances": s.State().Grievances,
	} {
		if v := omniscient(t, g, name); !v.Data || v.Float != want {
			t.Errorf("%s = %+v; want %v", name, v, want)
		}
	}
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	if market.SeamOf(&r.market).Seg(0).State().Remembered != s.State().Remembered {
		t.Errorf("restored R %v; want %v", market.SeamOf(&r.market).Seg(0).State().Remembered, s.State().Remembered)
	}

	// A truncated memories section is refused.
	enc := g.Encode()
	if _, err := Restore(g.sc, g.set, enc[:len(enc)-1], g.EncodeOutputs()); err == nil {
		t.Error("a truncated memories section restored")
	}
	// An out-of-range worst episode is refused: the section's first value.
	bad := bytes.Clone(enc)
	copy(bad[len(bad)-17:], []byte{0, 0, 0, 0, 0, 0, 0, 0x40}) // 2.0
	if _, err := Restore(g.sc, g.set, bad, g.EncodeOutputs()); err == nil {
		t.Error("a worst episode of 2 restored")
	}
}

// A scenario naming only v0.1's models has no memories section: its games
// encode as before.
//
// @test-link [[rule_state_encoded_only_when_present]]
func TestNoMemoriesWithoutPeakEnd(t *testing.T) {
	g := newGame(t, defaults(), Options{})
	if slices.Contains(g.optional, memoriesSection) {
		t.Error("a game without peak_end has the memories section")
	}
	s := market.SeamOf(&g.market).Seg(0)
	stepTo(t, g, 3600)
	if v := omniscient(t, g, "bakeries.remembered"); v.Float != s.State().Satisfaction {
		t.Errorf("remembered %v under asymmetric_stock; want the stock %v", v.Float, s.State().Satisfaction)
	}
}
