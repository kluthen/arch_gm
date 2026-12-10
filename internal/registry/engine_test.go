package registry

import (
	"strings"
	"testing"
)

// bareModel declares its trait and implements no trait's interface.
type bareModel struct{ trait string }

func (m bareModel) Trait() string { return m.trait }

// activityOnly implements the activity trait's interface, whatever trait it
// declares.
type activityOnly struct {
	bareModel
}

func (activityOnly) Activity(Block) any { return nil }

// A trait model registered for a trait without that trait's interface fails
// the completeness check, naming the model and the interface; with it, it
// passes.
//
// @test-link [[api_registry_entry_interfaces]]
func TestCompletenessRequiresEachTraitsInterface(t *testing.T) {
	ifaces := map[string]string{
		TraitActivity: "ActivityModel", TraitJourney: "JourneyModel", TraitSatisfaction: "SatisfactionModel",
		TraitChurn: "ChurnModel", TraitAcquisition: "AcquisitionModel", TraitBilling: "BillingModel",
		TraitRenewal: "RenewalModel", TraitSignals: "SignalsModel",
	}
	for _, trait := range Traits {
		for what, impl := range map[string]TraitModel{
			"no interface":      bareModel{trait},
			"another signature": activityOnly{bareModel{trait}},
		} {
			s := NewSet()
			if err := s.TraitModels.Register(Entry[TraitModel]{Name: "odd", Params: NoParams, Impl: impl, Doc: fullDoc()}); err != nil {
				t.Fatal(err)
			}
			err := s.CheckComplete()
			if err == nil {
				t.Errorf("%s model, %s: no error", trait, what)
				continue
			}
			if want := `trait model "odd": a ` + trait + " model without the " + ifaces[trait] + " interface"; !strings.Contains(err.Error(), want) {
				t.Errorf("%s model, %s: error %q, want it to say %q", trait, what, err, want)
			}
		}
		s := NewSet()
		if err := s.TraitModels.Register(Entry[TraitModel]{Name: "full", Params: NoParams, Impl: testModel{trait}, Doc: fullDoc()}); err != nil {
			t.Fatal(err)
		}
		if err := s.CheckComplete(); err != nil {
			t.Errorf("%s model with its interface: %v", trait, err)
		}
	}
}

// The value types read as the specification names them.
//
// @test-link [[api_entry_state_access]]
// @test-link [[api_registry_entry_interfaces]]
func TestEngineValueNames(t *testing.T) {
	var got []string
	for _, s := range []BoxState{BoxUp, BoxDown, BoxRestarting, BoxResizing, 0} {
		got = append(got, s.String())
	}
	for _, m := range []ObjectiveMode{ModeOn, ModeDuring, ModeWholeGame, ModeRenewal, 0} {
		got = append(got, m.String())
	}
	for _, p := range []PartPlace{PlaceArray, PlaceBox, PlaceSite, PlaceNone, 0} {
		got = append(got, p.String())
	}
	for _, c := range []CurveUnit{CurveNone, CurveAFR, CurvePerYear, 0} {
		got = append(got, c.String())
	}
	if want := "up down restarting resizing BoxState(0) on during whole_game renewal ObjectiveMode(0)" +
		" array box site none PartPlace(0) none afr per_year CurveUnit(0)"; strings.Join(got, " ") != want {
		t.Fatalf("names %q, want %q", strings.Join(got, " "), want)
	}
}
