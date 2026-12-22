// @spec-link [[specification_sim_registry_ports]]
package durability

// What makes the durability section present (MS v0.5 §13): the scenario's
// policies, an image size of its own, what the losses need, or a policy
// action available or unlockable.
//

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// Present tells whether scenario s makes the durability section present
// before any offer or object storage does.
// @spec-link [[rule_state_encoded_only_when_present]]
func Present(s *scenario.Scenario) bool {
	return len(s.Policies) > 0 || explicitImage(s) || usesLosses(s)
}

// usesLosses tells whether the scenario has what the losses need (MS v0.5
// §22): a data with targets, a settle_after, or an event of kind
// backup_broken, data_deleted, ransomware or region_outage (which, though
// the spec names it with data_lost only, keeps its end in the section).
// @spec-link [[rule_state_encoded_only_when_present]]
func usesLosses(s *scenario.Scenario) bool {
	if s.SettleAfter != 0 && s.SettleAfter != scenario.DefaultSettleAfter {
		return true
	}
	for _, b := range s.Architecture.Boxes {
		if b.Data != nil && b.Data.HasTargets {
			return true
		}
	}
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool {
		return slices.Contains([]string{eventBackupBroken, "data_deleted", "ransomware", "region_outage"}, e.Kind)
	})
}

// explicitImage tells whether a box's image_gb departs from its default:
// the default image does not make the section present.
func explicitImage(s *scenario.Scenario) bool {
	for _, b := range s.Architecture.Boxes {
		if v, ok := b.Params[registry.ImageGB]; ok && v.Decimal != defaultImageGB {
			return true
		}
	}
	return false
}

// defaultImageGB is image_gb's default (MS v0.5 §12).
const defaultImageGB = 20

// PolicyActionReachable tells whether scenario sc makes a policy action
// available, or an offer can unlock one.
func PolicyActionReachable(sc *scenario.Scenario, set *registry.Set) bool {
	isPolicy := func(kind string) bool {
		e, err := set.Actions.Lookup(kind)
		if err != nil {
			return false
		}
		_, restore := e.Impl.(registry.RestoreAction)
		return registry.RouteOf(e.Impl) == registry.RoutePolicy || restore
	}
	found := slices.ContainsFunc(sc.Availability.Actions, isPolicy)
	sc.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if ev.Kind != scenario.EffectUnlockActions {
			return
		}
		for _, v := range ev.Params[paramUnlockActions].Items {
			found = found || isPolicy(v.Text)
		}
	})
	return found
}

// paramUnlockActions is unlock_actions' list of action kinds.
const paramUnlockActions = "actions"
