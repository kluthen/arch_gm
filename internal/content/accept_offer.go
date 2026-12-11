package content

// @spec-link [[rule_offer_answer_actions]]
// @spec-link [[rule_offer_accept_decline_lapse]]
// @spec-link [[specification_offer_answer_actions]]

import "github.com/kluthen/arch_gm/internal/registry"

// offerAnswer is an action on an open offer: its precondition, that the
// offer is open, is read from the offer list by the listing, and it never
// acts on a box.
type offerAnswer struct{ accepts bool }

var _ registry.OfferAction = offerAnswer{}

// Available is true: an answer's precondition is the offer's being open,
// which the listing reads; no box action of the player's bears on it.
func (offerAnswer) Available(bool) bool { return true }

// Apply is never called: an answer targets an offer, not a box.
func (offerAnswer) Apply(registry.Game, int, registry.Block) {
	panic("content: an offer answer applied to a box")
}

// Accepts reports whether the answer accepts the offer.
func (a offerAnswer) Accepts() bool { return a.accepts }

func acceptOfferEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name:   "accept_offer",
		Params: registry.NoParams,
		Impl:   offerAnswer{accepts: true},
		Words:  registry.Words{Default: "Accept offer:"},
		Doc: registry.Doc{
			Summary: "Accept an open offer: its effects apply, in order, at the action's tick.",
			Teaches: "Saying yes to a deal binds the business to what it brings, the obligations included.",
			WhenToUse: "List it in availability.actions, with decline_offer, in every scenario with an opportunity event " +
				"(stage 3 requires both).",
			TypicalValues: "None: it takes no parameter. Its target is the offer's id.",
			PlayerSees:    "An Accept action on each open offer, up to its deadline; then the offer_accepted notice.",
		},
	}
}
