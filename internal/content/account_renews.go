package content

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// accountRenews is the objective `account_renews` (MS v0.3 §10): judged
// at its account's renewal, neither on nor during.
type accountRenews struct{}

// Modes: the renewal, fixed.
// @spec-link [[rule_objective_account_renews]]
// @spec-link [[api_registry_entry_interfaces]]
func (accountRenews) Modes() registry.ObjectiveModes {
	return registry.ObjectiveModes{Default: registry.ModeRenewal}
}

// CashFloor: account_renews is not judged on cash.
// @spec-link [[api_registry_entry_interfaces]]
func (accountRenews) CashFloor(registry.Block) (money.Amount, bool) { return 0, false }

// Holds: its account's renewal decided at this tick renewed it.
// @spec-link [[rule_objective_account_renews]]
// @spec-link [[api_registry_entry_interfaces]]
func (accountRenews) Holds(in registry.ObjectiveInputs, p registry.Block) bool {
	seg, acc := value(p, "segment", registry.Identifier).Text, value(p, "account", registry.Identifier).Text
	for _, r := range in.Renewals {
		if r.Segment == seg && r.Account == acc {
			return r.Renewed
		}
	}
	return false
}

func accountRenewsEntry() registry.Entry[registry.Objective] {
	return registry.Entry[registry.Objective]{
		Name: "account_renews",
		Params: registry.Spec{
			{Name: "segment", Type: registry.Identifier, Required: true,
				Doc: "The contract segment the account is in, by its id."},
			{Name: "account", Type: registry.Identifier, Required: true,
				Doc: "The account, by its id in the segment. In the scenario file its renewal falls inside the game."},
		},
		Impl: accountRenews{},
		Doc: registry.Doc{
			Summary: "Keep an account: judged at its renewal, met if it renews, failed if it is lost. It takes neither on nor during; " +
				"in the file its account renews inside the game, added by an offer it judges the first renewal after the acceptance.",
			Teaches: "A contract customer decides once a term, on everything the service did in it: the renewal is the reckoning.",
			WhenToUse: "When the stake is one big account: an offer's obligation, or a scenario's key customer whose renewal " +
				"falls late in the game.",
			TypicalValues: "segment and account of a contract account renewing in the game's second half.",
			PlayerSees:    "The objective in the briefing and the result; the renewal_upcoming notice, then objective_met or objective_failed at the renewal.",
		},
	}
}
