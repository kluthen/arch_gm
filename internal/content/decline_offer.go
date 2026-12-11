package content

// @spec-link [[rule_offer_answer_actions]]
// @spec-link [[rule_offer_accept_decline_lapse]]
// @spec-link [[specification_offer_answer_actions]]

import "github.com/kluthen/arch_gm/internal/registry"

func declineOfferEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "decline_offer",
		Params: registry.NoParams,
		Impl:   offerAnswer{accepts: false},
		Words:  registry.Words{Default: "Decline offer:"},
		Doc: registry.Doc{
			Summary: "Decline an open offer: it closes, and nothing it offered applies.",
			Teaches: "Turning a deal down is a decision too: what the service could not carry is not worth its revenue.",
			WhenToUse: "List it in availability.actions, with accept_offer, in every scenario with an opportunity event " +
				"(stage 3 requires both).",
			TypicalValues: "None: it takes no parameter. Its target is the offer's id.",
			PlayerSees:    "A Decline action on each open offer, up to its deadline; then the offer_declined notice.",
		},
	}
}
