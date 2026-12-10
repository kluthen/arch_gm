package scenario

import (
	"bytes"
	"reflect"
	"testing"
	"time"
)

// The optional block customers.reputation: absent, it is nil and the
// canonical form leaves it out, so a scenario written before v0.3 keeps its
// hash; present, its defaults are filled in and it round-trips.
//
// @test-link [[rule_reputation]]
// @test-link [[rule_scenario_canonical_json]]
func TestReputationBlock(t *testing.T) {
	reg := standIns(t)
	plain := mustLoad(t, reg, readFile(t, example), Input{})
	if plain.Customers.Reputation != nil {
		t.Errorf("a scenario without the block has %v", plain.Customers.Reputation)
	}
	if bytes.Contains(canonical(t, reg, plain), []byte("reputation")) {
		t.Error("the canonical form of a scenario without the block names it")
	}
	d := ReputationDefaults()
	if d["initial"].Decimal != 1 || d["spike_damage"].Decimal != 0.1 || d["recovery_half_life"].Duration != 30*24*time.Hour {
		t.Errorf("defaults %v", d)
	}

	data := edit(t, "\neconomy:", "\n  reputation: {initial: 0.8, recovery_half_life: 10d}\neconomy:")
	s := mustLoad(t, reg, data, Input{})
	r := s.Customers.Reputation
	if r["initial"].Decimal != 0.8 || r["spike_damage"].Decimal != 0.1 || r["recovery_half_life"].Duration != 10*24*time.Hour {
		t.Errorf("block %v; want initial 0.8, the default spike_damage, recovery_half_life 10d", r)
	}
	c := canonical(t, reg, s)
	if want := `"reputation":{"initial":"0.8","spike_damage":"0.1","recovery_half_life":"10d"}},"economy":`; !bytes.Contains(c, []byte(want)) {
		t.Errorf("canonical form lacks %s: %s", want, c)
	}
	back := mustLoad(t, reg, c, Input{})
	if !reflect.DeepEqual(back, s) || !bytes.Equal(canonical(t, reg, back), c) {
		t.Error("the block does not round-trip through the canonical form")
	}

	for _, bad := range []string{
		"{initial: 1.5}", "{spike_damage: -0.1}", "{recovery_half_life: 12h}", "{recovery: 1}", "0.5",
	} {
		if _, err := Load(reg, edit(t, "\neconomy:", "\n  reputation: "+bad+"\neconomy:"), Input{}); err == nil {
			t.Errorf("reputation %s loaded", bad)
		}
	}
}
