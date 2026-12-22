package content

// @spec-link [[req_offers]]

import "github.com/kluthen/arch_gm/internal/registry"

// The offer's parameters (MS v0.3 §8.1).
const (
	paramCategory     = "category"
	paramTitle        = "title"
	paramOffer        = "offer"
	paramRequirements = "requirements"
	paramAnswerWithin = "answer_within"
	paramEffects      = "effects"
)

// expectOffered is what the game master expects of an offer: that it is
// put to the player, who answers it or lets it lapse.
const expectOffered = "offered"

// opportunity is the event kind `opportunity` (MS v0.3 §8.1): an offer put
// to the player, with its terms, its requirements in words and a deadline.
type opportunity struct{}

// Target is none: an offer is made to the business.
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (opportunity) Target() registry.TargetKind { return registry.TargetNone }

// Expects is offered.
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (opportunity) Expects() []string { return []string{expectOffered} }

// Fire opens the offer at the event's tick.
// @spec-link [[specification_offer_state]]
func (opportunity) Fire(g registry.Game, _ int, _ registry.Block) bool {
	g.OpenOffer()
	return true
}

// Offer reads the offer's terms; requirements is empty when absent.
// @spec-link [[rule_offer_requirements_are_words]]
func (opportunity) Offer(p registry.Block) registry.Offer {
	out := registry.Offer{
		Category:     value(p, paramCategory, registry.Enum).Text,
		Title:        value(p, paramTitle, registry.Text).Text,
		Text:         value(p, paramOffer, registry.Text).Text,
		AnswerWithin: value(p, paramAnswerWithin, registry.Duration).Duration,
		Effects:      value(p, paramEffects, registry.EffectList).Effects,
	}
	if r, ok := p[paramRequirements]; ok {
		out.Requirements = r.Text
	}
	return out
}

// @spec-link [[rule_guidance_offers_say_who_brings_them]]
func opportunityEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "opportunity",
		Params: registry.Spec{
			{Name: paramCategory, Type: registry.Enum, Values: []string{registry.OfferBusiness, registry.OfferTech}, Required: true,
				Doc: "A label: business (customers and deals) or tech (tools, discounts, free tiers)."},
			{Name: paramTitle, Type: registry.Text, Required: true,
				Doc: "The offer's title, as the player sees it."},
			{Name: paramOffer, Type: registry.Text, Required: true,
				Doc: "The offer's terms, in words."},
			{Name: paramRequirements, Type: registry.Text,
				Doc: "What the offer expects of the service, in words; optional. Nothing checks it: an objective the offer attaches does."},
			{Name: paramAnswerWithin, Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d", Required: true,
				Doc: "How long the player has to answer, in game time, from the opening; unanswered by then, the offer lapses."},
			{Name: paramEffects, Type: registry.EffectList, MinItems: 1, MaxItems: 16, Required: true,
				Doc: "What accepting the offer does, applied in order at the accepting tick: each {kind, ...fields}, a kind of the offer effects."},
		},
		Impl: opportunity{},
		Doc: registry.Doc{
			Summary: "An offer opens: the player accepts it, declines it, or lets it lapse at its deadline. " +
				"Opening it drops a live game's speed to x1 once, and wakes the player's wait.",
			Teaches: "A deal is a trade-off: a big account brings revenue and obligations, a tool or a discount a cost or a constraint. " +
				"Saying yes is a decision about what the service can carry.",
			WhenToUse: "To put a business or tech decision to the player at a time of the scenario's choosing. List accept_offer and " +
				"decline_offer in availability.actions; expect offered. Write the requirements as words, and attach what holds the " +
				"player to them as an objective. Say in the offer's text who brings it (sales, the customer, a vendor, marketing): " +
				"the player approves, they never negotiate.",
			TypicalValues: "answer_within 1d to 3d: game time passes in seconds at x10,000, so the speed drop is what lets a player meet it.",
			PlayerSees: "The offer_received notice and the open offer with its terms and deadline; accept_offer and decline_offer on it " +
				"in the actions listing; then offer_accepted, offer_declined or offer_lapsed.",
		},
	}
}
