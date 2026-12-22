package site

// @spec-link [[specification_availability_state]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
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

// Shop is the scenario's hardware models and the shop's state: each model's
// price, lead time, mark and reason now (specification_shop_state), by its
// index among the scenario's. It reads no sibling.
// @spec-link [[specification_shop_state]]
// @spec-link [[specification_sim_site_front]]
type Shop struct {
	on bool
	// Handed when the game is built, read only: the scenario's hardware
	// block and the part kinds' registry.
	block     *scenario.Hardware
	partKinds *registry.Registry[registry.PartKind]
	// The scenario's models, by index: their curve for the preset, whether
	// it counts outages a year, and their ids.
	models  []scenario.PartModel
	modelAt map[string]int // lookup only, never iterated
	curves  []hardware.Curve
	perYear []bool
	// entries are each model's price, lead time, mark and reason now.
	entries []shopModel
}

// newShop makes the shop.
func newShop() *Shop { return &Shop{} }

// hand takes what the shop reads of the scenario and the registries.
func (s *Shop) hand(sc *scenario.Scenario, set *registry.Set) {
	s.on, s.block, s.partKinds = sc.Hardware != nil, sc.Hardware, set.PartKinds
}

// build starts the shop as the scenario's resolved models, an unmarked
// model shown, with each model's curve for the preset.
func (s *Shop) build() error {
	h := s.block
	s.models, s.modelAt = h.Models, map[string]int{}
	for i, m := range h.Models {
		k, err := s.partKinds.Lookup(m.Kind)
		if err != nil {
			return fmt.Errorf("sim: model %s: %w", m.ID, err)
		}
		s.modelAt[m.ID] = i
		s.curves = append(s.curves, m.Failure.Curve(h.Preset))
		s.perYear = append(s.perYear, k.Impl.Terms().Curve == registry.CurvePerYear)
	}
	s.entries = make([]shopModel, len(s.models))
	for i, m := range s.models {
		mark := scenario.ShopShown
		if m.Shop != "" {
			mark = m.Shop
		}
		s.entries[i] = shopModel{price: m.Price, leadTime: clock.Seconds(m.LeadTime), mark: uint8(slices.Index(shopMarks, mark)),
			reason: m.Reason}
	}
	return nil
}

// List lists the shop's models, in the scenario's order; nil without
// hardware.
// @spec-link [[rule_shop_lists_what_can_be_bought_now]]
func (s *Shop) List() []ShopModel {
	if !s.on {
		return nil
	}
	out := make([]ShopModel, len(s.entries))
	for i, e := range s.entries {
		m := s.models[i]
		var sites []string
		for _, st := range s.block.Sites {
			if st.Landlord == nil || !scenario.NetworkGear(m.Kind) {
				sites = append(sites, st.ID)
			}
		}
		out[i] = ShopModel{ID: m.ID, Kind: m.Kind, Label: m.Label, Price: e.price, LeadTime: time.Duration(e.leadTime) * time.Second,
			Mark: shopMarks[e.mark], Reason: e.reason, Sites: sites}
	}
	return out
}

// ModelFacts are the scenario's hardware models, in the block's order, as
// the shop marks them now.
func (s *Shop) ModelFacts() []registry.ModelFacts {
	out := make([]registry.ModelFacts, len(s.models))
	for i, m := range s.models {
		k := s.kindOf(m.Kind)
		place := k.Installed().Place
		f := registry.ModelFacts{ID: m.ID, Kind: m.Kind, Place: place, Monthly: k.Terms().Monthly,
			Shown: shopMarks[s.entries[i].mark] == scenario.ShopShown}
		f.Spare = place != registry.PlaceNone && !f.Monthly
		if m.Disk != nil {
			f.CapacityGB = m.Disk.CapacityGB
		}
		out[i] = f
	}
	return out
}

// kindOf is the part kind of that name; the scenario's checks made it one.
func (s *Shop) kindOf(name string) registry.PartKind {
	e, err := s.partKinds.Lookup(name)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Impl
}

// model is the scenario's model at index m, count their number.
func (s *Shop) model(m int) *scenario.PartModel { return &s.models[m] }
func (s *Shop) count() int                      { return len(s.models) }

// perYearOf tells whether model m's rates are outages a year.
func (s *Shop) perYearOf(m int) bool { return s.perYear[m] }

// ModelIndex is the model id's index among the scenario's.
func (s *Shop) ModelIndex(id string) (int, bool) {
	i, ok := s.modelAt[id]
	return i, ok
}

// ModelCurve is model m's failure curve for the preset.
func (s *Shop) ModelCurve(m int) hardware.Curve { return s.curves[m] }

// FailureCurve is the model's failure curve for the scenario's preset, and
// whether its rates are outages a year rather than a percent a year.
func (s *Shop) FailureCurve(model string) (hardware.Curve, bool) {
	m := s.modelAt[model]
	return s.curves[m], s.perYear[m]
}

// DisclosesFailureCurve tells whether the scenario shows the player each
// model's failure curve for its preset (rule_failure_curve_disclosure); false
// without hardware.
func (s *Shop) DisclosesFailureCurve() bool {
	return s.block != nil && slices.Contains(s.block.Disclose, scenario.DiscloseFailureCurve)
}

// ModelLabelPrice are the label and the price of the model at index m among
// the scenario's.
func (s *Shop) ModelLabelPrice(m int) (string, money.Amount) {
	return s.models[m].Label, s.models[m].Price
}

// entry is the shop's model of that id; stage 3 checked it is one.
func (s *Shop) entry(id string) *shopModel {
	i, ok := s.modelAt[id]
	if !ok {
		panic(fmt.Sprintf("sim: the shop has no model %q", id))
	}
	return &s.entries[i]
}

// price and leadTime are the model's price and lead time now.
func (s *Shop) price(model string) money.Amount { return s.entry(model).price }
func (s *Shop) leadTime(model string) int64     { return s.entry(model).leadTime }

// ChangeModel sets each field c gives on the shop's model.
// @spec-link [[specification_shop_state]]
// @spec-link [[rule_catalogue_change_event]]
// @spec-link [[specification_sim_site_view]]
func (s *Shop) ChangeModel(model string, c registry.ModelChange) {
	m := s.entry(model)
	if c.Price != nil {
		m.price = *c.Price
	}
	if c.LeadTime != nil {
		m.leadTime = clock.Seconds(*c.LeadTime)
	}
	if c.Shop != "" {
		k := slices.Index(shopMarks, c.Shop)
		if k < 0 {
			panic(fmt.Sprintf("sim: no shop mark %q", c.Shop))
		}
		m.mark = uint8(k)
	}
	if c.Reason != nil {
		m.reason = *c.Reason
	}
}

// UnlockModels marks the models shown; decoding leaves the shop to the
// hardware section, which holds it.
// @spec-link [[specification_shop_state]]
// @spec-link [[rule_unlock_models_offer_effect]]
// @spec-link [[specification_sim_site_view]]
func (s *Shop) UnlockModels(models []string) {
	for _, id := range models {
		s.entry(id).mark = uint8(slices.Index(shopMarks, scenario.ShopShown))
	}
}

// encode writes the shop's part of the hardware section: per model, in
// the scenario's order, its price, its lead time in seconds, its mark and
// its reason.
func (s *Shop) encode(e *codec.Encoder) {
	for _, m := range s.entries {
		e.Int(int64(m.price))
		e.Int(m.leadTime)
		e.Byte(m.mark)
		e.String(m.reason)
	}
}

// decode reads the shop's part of the hardware section, refusing a
// negative price or lead time and a mark out of range.
func (s *Shop) decode(d *codec.Decoder) {
	for i := range s.entries {
		m := &s.entries[i]
		m.price = money.Amount(d.Int())
		m.leadTime = d.Int()
		m.mark = d.Enum(uint8(len(shopMarks)), "shop mark")
		m.reason = d.String()
		if d.Err() == nil && (m.price < 0 || m.leadTime < 0) {
			d.Fail("model %s: price %d, lead time %d", s.models[i].ID, m.price, m.leadTime)
		}
	}
}
