package content

// @spec-link [[specification_spares_and_orders_state]]

import "github.com/kluthen/arch_gm/internal/registry"

// The order limits (MS v0.4 §10): a site's spares plus its orders in
// transit, per model, and one order's count.
const (
	maxStock int64 = 20
	maxOrder int64 = 10
)

// orderPart is the action `order_part` (MS v0.4 §10): parts for a site's
// shelf, delivered after the model's lead time.
type orderPart struct{}

var _ registry.ModelAction = orderPart{}

// Available is false: order_part never targets a box.
func (orderPart) Available(bool) bool { return false }

// Apply is never called: order_part targets a site.
func (orderPart) Apply(registry.Game, int, registry.Block) {
	panic("content: order_part applied to a box")
}

// Targets is a site.
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[rule_listing_target_kind]]
func (orderPart) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetSite} }

// AvailableOn a site with a model it may order.
func (a orderPart) AvailableOn(v registry.HardwareView, kind registry.TargetKind, site int) bool {
	return len(a.ModelChoices(v, kind, site)) > 0
}

// ModelChoices are the models of a part kind kept as spares, shown in the
// shop, that the site may hold (an enclosure only where an object storage
// box stands without one, spec D495), each with room under the limit: at
// most 10, or what is left under 20.
//
// @spec-link [[specification_part_kind_enclosure]]
// @spec-link [[rule_order_part_action]]
// @spec-link [[api_hardware_listing_options]]
func (orderPart) ModelChoices(v registry.HardwareView, _ registry.TargetKind, site int) []registry.ModelChoice {
	var out []registry.ModelChoice
	for _, m := range v.Models() {
		if !m.Spare || !m.Shown || !v.Holds(site, m.ID) {
			continue
		}
		if room := maxStock - v.Stock(site, m.ID); room > 0 {
			out = append(out, registry.ModelChoice{Model: m.ID, MaxCount: min(room, maxOrder)})
		}
	}
	return out
}

// HandsFree: an order needs no hands, and takes no by.
// @spec-link [[api_hardware_listing_options]]
func (orderPart) HandsFree(registry.HardwareView, registry.Block) bool { return true }

// ApplyOn places the order: price × count booked now, the parts on the
// shelf after the lead time.
// @spec-link [[rule_order_part_action]]
// @spec-link [[api_hardware_action_entries]]
func (orderPart) ApplyOn(g registry.Game, _ registry.TargetKind, site int, p registry.Block) {
	g.OrderPart(site, p[registry.ParamModel].Text, p[registry.ParamCount].Int)
}

func orderPartEntry() registry.Entry[registry.Action] {
	return registry.Entry[registry.Action]{
		Name: "order_part",
		Params: registry.Spec{
			{Name: registry.ParamModel, Type: registry.Identifier, Required: true,
				Doc: "The model ordered: a part kept as a spare, shown in the shop, that the site may hold; " +
					"an enclosure only for a site where an object storage box stands without one."},
			{Name: registry.ParamCount, Type: registry.Integer, Required: true, Min: "1", Max: "10",
				Doc: "How many: 1 to 10, and at most the room left under 20 of the model at the site, spares and orders in transit counted."},
		},
		Impl:  orderPart{},
		Words: registry.Words{Default: "Order a part for"},
		Doc: registry.Doc{
			Summary: "Order parts for a site's shelf: price × count is booked at once, and the parts join the site's spares " +
				"after the model's lead time, both the shop's when the order is placed.",
			Teaches: "A part not on the shelf takes days to come: a spare bought ahead turns a failure into a short repair.",
			WhenToUse: "List it in availability.actions in a scenario with sites, whenever the player may buy spares; " +
				"the shop's marks say which models they may order.",
			TypicalValues: "A model shown in the shop and a count from 1 to 10; a site holds at most 20 of a model, " +
				"its spares and orders in transit counted.",
			PlayerSees: "An Order part action on each site with a model they may order, each model with its price, lead time " +
				"and the most they may take; the hardware_purchase entry in the ledger, then the parts_delivered notice.",
		},
	}
}
