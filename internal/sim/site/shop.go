package site

// @spec-link [[specification_shop_state]]
// @spec-link [[rule_shop_lists_what_can_be_bought_now]]
// @spec-link [[rule_unlock_models_offer_effect]]
// @spec-link [[rule_catalogue_change_event]]
// @spec-link [[specification_availability_state]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// shopMarks are the shop's marks by their encoded byte.
var shopMarks = []string{scenario.ShopShown, scenario.ShopMore, scenario.ShopHidden}

// shopModel is one model of the shop as it is now: its price, lead time,
// mark (an index in shopMarks) and reason.
type shopModel struct {
	price    money.Amount
	leadTime int64 // seconds
	mark     uint8
	reason   string
}

// ShopModel is one model of the shop as the views read it.
type ShopModel struct {
	ID, Kind, Label string
	Price           money.Amount
	LeadTime        time.Duration
	Mark            string // shown, more or hidden
	Reason          string
	// Sites are the sites, by id in the scenario's order, where the model
	// may be ordered or installed: every one, but network gear never on a
	// site whose network is the landlord's.
	Sites []string
}

// buildShop starts the shop as the scenario's resolved models, an unmarked
// model shown.
func (hw *hardwareState) buildShop() {
	hw.shop = make([]shopModel, len(hw.models))
	for i, m := range hw.models {
		mark := scenario.ShopShown
		if m.Shop != "" {
			mark = m.Shop
		}
		hw.shop[i] = shopModel{price: m.Price, leadTime: clock.Seconds(m.LeadTime), mark: uint8(slices.Index(shopMarks, mark)),
			reason: m.Reason}
	}
}

// Shop lists the shop's models, in the scenario's order; nil without
// hardware.
func (h *Hardware) Shop() []ShopModel {
	if h.hw == nil {
		return nil
	}
	out := make([]ShopModel, len(h.hw.shop))
	for i, s := range h.hw.shop {
		m := h.hw.models[i]
		var sites []string
		for _, st := range h.block.Sites {
			if st.Landlord == nil || !scenario.NetworkGear(m.Kind) {
				sites = append(sites, st.ID)
			}
		}
		out[i] = ShopModel{ID: m.ID, Kind: m.Kind, Label: m.Label, Price: s.price, LeadTime: time.Duration(s.leadTime) * time.Second,
			Mark: shopMarks[s.mark], Reason: s.reason, Sites: sites}
	}
	return out
}

// shopModelAt is the shop's model of that id; stage 3 checked it is one.
func (s *Hardware) shopModelAt(id string) *shopModel {
	i, ok := s.hw.modelAt[id]
	if !ok {
		panic(fmt.Sprintf("sim: the shop has no model %q", id))
	}
	return &s.hw.shop[i]
}

// encodeShop writes the shop's part of the hardware section: per model, in
// the scenario's order, its price, its lead time in seconds, its mark and
// its reason.
func (hw *hardwareState) encodeShop(e *codec.Encoder) {
	for _, m := range hw.shop {
		e.Int(int64(m.price))
		e.Int(m.leadTime)
		e.Byte(m.mark)
		e.String(m.reason)
	}
}

// decodeShop reads the shop's part of the hardware section, refusing a
// negative price or lead time and a mark out of range.
func (hw *hardwareState) decodeShop(d *codec.Decoder) {
	for i := range hw.shop {
		m := &hw.shop[i]
		m.price = money.Amount(d.Int())
		m.leadTime = d.Int()
		m.mark = d.Enum(uint8(len(shopMarks)), "shop mark")
		m.reason = d.String()
		if d.Err() == nil && (m.price < 0 || m.leadTime < 0) {
			d.Fail("model %s: price %d, lead time %d", hw.models[i].ID, m.price, m.leadTime)
		}
	}
}
