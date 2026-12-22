package content

import "github.com/kluthen/arch_gm/internal/registry"

// The shop's marks (MS v0.4 §11), as the scenario's.
// @spec-link [[rule_shop_lists_what_can_be_bought_now]]
const (
	shopShown  = "shown"
	shopMore   = "more"
	shopHidden = "hidden"
)

// catalogueChange's parameters. The scenario loader keys its stage 3
// checks on these names.
const (
	paramModel    = "model"
	paramPrice    = "price"
	paramLeadTime = "lead_time"
	paramShop     = "shop"
	paramReason   = "reason"
)

// catalogueChange is the event kind catalogue_change (MS v0.4 §11): at its
// timing it sets on its model each of price, lead time, shop mark and
// reason it gives.
type catalogueChange struct{}

// @spec-link [[rule_catalogue_change_event]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (catalogueChange) Target() registry.TargetKind { return registry.TargetNone }

// @spec-link [[rule_event_declares_felt_or_unnoticed]]
// @spec-link [[rule_event_target_and_expect_by_kind]]
func (catalogueChange) Expects() []string { return []string{expectUnnoticed} }

// Fire sets the fields given on the model; it has an effect whatever they
// were before.
// @spec-link [[rule_catalogue_change_event]]
// @spec-link [[specification_shop_state]]
func (catalogueChange) Fire(g registry.Game, _ int, p registry.Block) bool {
	var c registry.ModelChange
	if _, ok := p[paramPrice]; ok {
		price := value(p, paramPrice, registry.Money).Money
		c.Price = &price
	}
	if _, ok := p[paramLeadTime]; ok {
		d := value(p, paramLeadTime, registry.Duration).Duration
		c.LeadTime = &d
	}
	if _, ok := p[paramShop]; ok {
		c.Shop = value(p, paramShop, registry.Enum).Text
	}
	if _, ok := p[paramReason]; ok {
		r := value(p, paramReason, registry.Text).Text
		c.Reason = &r
	}
	g.ChangeModel(value(p, paramModel, registry.Text).Text, c)
	return true
}

func catalogueChangeEntry() registry.Entry[registry.EventKind] {
	return registry.Entry[registry.EventKind]{
		Name: "catalogue_change",
		Params: registry.Spec{
			{Name: paramModel, Type: registry.Text, Required: true, Doc: "A model listed in hardware.models."},
			{Name: paramPrice, Type: registry.Money, Min: "0", Doc: "The model's new price: at order, or per month for a line or a contract."},
			{Name: paramLeadTime, Type: registry.Duration, Unit: "s", Min: "0s", Max: "365d", Doc: "The model's new lead time."},
			{Name: paramShop, Type: registry.Enum, Values: []string{shopShown, shopMore, shopHidden},
				Doc: "The model's new shop mark: shown (orderable), more (under more, with the reason, not orderable) or hidden."},
			{Name: paramReason, Type: registry.Text, Doc: "Why it cannot be bought, shown under more."},
		},
		Impl: catalogueChange{},
		Doc: registry.Doc{
			Summary: "At its timing, sets on one model of the scenario each of price, lead_time, shop and reason it gives; " +
				"at least one is given. Orders already placed keep their price and delivery. It always fires with effect.",
			Teaches: "Prices and stock move: a parts shortage starts and ends, a model comes to market.",
			WhenToUse: "To start a parts shortage (a higher price, a longer lead time, a model marked more with its reason) " +
				"and a later one to end it; or to bring a hidden model to the shop. Declare expect: unnoticed.",
			TypicalValues: "price twice the usual and lead_time 21d, or shop: more with reason \"None in stock\"; " +
				"a second event weeks later setting them back.",
			PlayerSees: "The shop as it is now: the new price and lead time, the model under more with its reason, " +
				"or the model appearing. Nothing announces the change.",
		},
	}
}
