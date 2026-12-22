package validate

import (
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The names the hardware warnings read.
const (
	kindPartFailure    = "part_failure"  // the event kind that fails a part
	kindPowerCut       = "power_cut"     // the event kind that cuts a site's power
	effectUnlockModels = "unlock_models" // the offer effect that shows hidden models
	paramModels        = "models"        // unlock_models' models
	paramShop          = "shop"          // catalogue_change's shop mark
	partKindUPS        = "ups"           // the part kind that carries a site through a cut
	partKindLine       = "isp_line"      // the part kind its ISP repairs
	partKindSwitch     = "switch"        // with a line, a shared site's landlord's
)

// ReportHardware is what a scenario with hardware adds to the report: the
// idle run's drawn failures, in the order they happened.
// @spec-link [[entity_validation_report]]
type ReportHardware struct {
	Failures []ReportFailure `json:"failures"`
}

// ReportFailure is a part's drawn failure in the idle run: its instant, the
// part and its effect then.
// @spec-link [[entity_validation_report]]
type ReportFailure struct {
	Time   string `json:"time"`
	Part   string `json:"part"`
	Effect string `json:"effect"`
}

// hardwareReport is the report's hardware block, nil without a hardware
// block in the scenario.
// @spec-link [[rule_validator_runs_with_hardware]]
// @spec-link [[rule_validator_report_contents]]
func (o *Outcome) hardwareReport() *ReportHardware {
	if o.Scenario.Hardware == nil {
		return nil
	}
	h := &ReportHardware{Failures: []ReportFailure{}}
	for _, f := range o.Idle.Failures {
		h.Failures = append(h.Failures, ReportFailure{Time: o.at(f.Tick), Part: f.Part, Effect: string(f.Effect)})
	}
	return h
}

// placedPart is an installed part of the scenario, with where it stands.
type placedPart struct {
	scenario.Part
	kind string
	site string // its site, or its box's
	box  *scenario.Box
}

// scenarioParts are the scenario's installed parts, each site's first,
// then each box's disks and power supplies, in the scenario's order.
func scenarioParts(s *scenario.Scenario) []placedPart {
	kinds := map[string]string{}
	for _, m := range s.Hardware.Models {
		kinds[m.ID] = m.Kind
	}
	var out []placedPart
	for _, st := range s.Hardware.Sites {
		for _, p := range st.Parts {
			out = append(out, placedPart{Part: p, kind: kinds[p.Model], site: st.ID})
		}
	}
	for i := range s.Architecture.Boxes {
		b := &s.Architecture.Boxes[i]
		if b.Hardware == nil {
			continue
		}
		for _, p := range slices.Concat(b.Hardware.Array.Disks, b.Hardware.PSUs) {
			out = append(out, placedPart{Part: p, kind: kinds[p.Model], site: b.Site, box: b})
		}
	}
	return out
}

// hardwareWarnings adds a valid scenario's hardware warnings, in the order
// of MS v0.4 §14; none without a hardware block.
// @spec-link [[rule_validator_hardware_warnings]]
// @spec-link [[module_validate]]
func (o *Outcome) hardwareWarnings(add func(code, format string, args ...any)) {
	s := o.Scenario
	if s.Hardware == nil {
		return
	}
	parts := scenarioParts(s)
	o.unrepairableWarnings(parts, add)
	pricedSizeWarnings(s, add)
	pastRetirementWarnings(s, parts, add)
	hiddenModelWarnings(s, add)
	cutsWithoutUPSWarnings(s, add)
}

// unrepairableWarnings warns of each part that fails in the idle run with
// no route to replace or repair it.
// @spec-link [[rule_validator_hardware_warnings]]
func (o *Outcome) unrepairableWarnings(parts []placedPart, add func(code, format string, args ...any)) {
	s := o.Scenario
	byID := map[string]placedPart{}
	for _, p := range parts {
		byID[p.ID] = p
	}
	for _, f := range o.idleFailures() {
		p, ok := byID[f.Part]
		if !ok || o.repairable(p) {
			continue
		}
		add(WarnUnrepairable, "the %s %s fails at %s in the idle run, and nothing can replace it: no spare of its kind on %s, no %s model the shop sells, no supplier to open a ticket with",
			p.kind, p.ID, When(s, o.Facts, f.Tick), p.site, p.kind)
	}
}

// pricedSizeWarnings warns of each site box whose size has a price that is
// never charged: a monthly price, or a NAS's price per GB-month (MS v0.5
// §11.5).
// @spec-link [[rule_validator_hardware_warnings]]
func pricedSizeWarnings(s *scenario.Scenario, add func(code, format string, args ...any)) {
	for _, b := range s.Architecture.Boxes {
		if b.Site == "" {
			continue
		}
		for _, z := range s.Catalogue.Sizes {
			if z.ID == b.Size && z.PricePerMonth > 0 {
				add(WarnPricedSize, "the box %s stands on %s, and its size %s has a price, %s %s a month, which is never charged: a site box books no hosting",
					b.ID, b.Site, z.ID, z.PricePerMonth.Display(), s.Currency)
			}
			if z.ID == b.Size && z.PriceGBMonth > 0 {
				add(WarnPricedSize, "the box %s stands on %s, and its size %s has a price, %s %s per GB-month, which is never charged: a NAS stores on its own disks",
					b.ID, b.Site, z.ID, strconv.FormatFloat(float64(z.PriceGBMonth)/money.MicrosPerUnit, 'f', -1, 64), s.Currency)
			}
		}
	}
}

// hardwareModels indexes the scenario's part models by id.
func hardwareModels(s *scenario.Scenario) map[string]scenario.PartModel {
	models := map[string]scenario.PartModel{}
	for _, m := range s.Hardware.Models {
		models[m.ID] = m
	}
	return models
}

// pastRetirementWarnings warns of each part already past its expected
// retirement at the start.
func pastRetirementWarnings(s *scenario.Scenario, parts []placedPart, add func(code, format string, args ...any)) {
	models := hardwareModels(s)
	for _, p := range parts {
		life := models[p.Model].Life
		if retire := p.Installed.Add(life); life > 0 && retire.Before(s.Start) {
			add(WarnPastRetirement, "the %s %s, installed %s, is past its expected retirement, %s, at the start: confirm it is meant to be old",
				p.kind, p.ID, registry.InstantText(p.Installed), registry.InstantText(retire))
		}
	}
}

// hiddenModelWarnings warns of each hidden model nothing ever shows.
func hiddenModelWarnings(s *scenario.Scenario, add func(code, format string, args ...any)) {
	for _, m := range s.Hardware.Models {
		if m.Shop == scenario.ShopHidden && !unlocked(s, m.ID) {
			add(WarnHiddenModel, "the model %s is hidden, and no offer's unlock_models nor any catalogue_change shows it: the player never sees it", m.ID)
		}
	}
}

// cutsWithoutUPSWarnings warns of each site with background power cuts and
// no UPS.
func cutsWithoutUPSWarnings(s *scenario.Scenario, add func(code, format string, args ...any)) {
	models := hardwareModels(s)
	for _, st := range s.Hardware.Sites {
		if !backgroundCuts(s, st.ID) || slices.ContainsFunc(st.Parts, func(p scenario.Part) bool { return models[p.Model].Kind == partKindUPS }) {
			continue
		}
		add(WarnCutsWithoutUPS, "the site %s has background power cuts and no UPS: every cut takes the whole site off", st.ID)
	}
}

// idleFailures are the idle run's part failures: the drawn ones, then each
// part_failure event that fired with effect, at its first occurrence.
func (o *Outcome) idleFailures() []sim.PartFailure {
	out := slices.Clone(o.Idle.Failures)
	for i, e := range o.Scenario.Events {
		if st := o.Idle.Events[i]; e.Kind == kindPartFailure && st.Outcome == sim.EventFiredWithEffect {
			out = append(out, sim.PartFailure{Tick: st.Tick, Part: e.Target})
		}
	}
	return out
}

// repairable reports whether a route can replace part p or repair it: a
// spare of its kind on its site, a model of its kind the shop sells (at
// the start, or once an offer or a catalogue_change shows it), or a
// supplier covering it: the ISP for a line, a shared site's landlord for
// its switches and lines, a vendor for a box under a support contract.
func (o *Outcome) repairable(p placedPart) bool {
	s := o.Scenario
	kinds := map[string]string{}
	for _, m := range s.Hardware.Models {
		kinds[m.ID] = m.Kind
	}
	if siteRepairs(s, p, kinds) {
		return true
	}
	switch {
	case p.kind == partKindLine:
		return true
	case p.box != nil && p.box.Hardware.Support != "":
		return true
	}
	for _, m := range s.Hardware.Models {
		if m.Kind == p.kind && (m.Shop == "" || shownLater(s, m.ID)) {
			return true
		}
	}
	return false
}

// siteRepairs reports whether part p's site can replace or repair it: a
// spare of its kind there, or a shared site's landlord for its switches
// and lines.
func siteRepairs(s *scenario.Scenario, p placedPart, kinds map[string]string) bool {
	for _, st := range s.Hardware.Sites {
		if st.ID != p.site {
			continue
		}
		if slices.ContainsFunc(st.Spares, func(sp scenario.Spare) bool { return sp.Count > 0 && kinds[sp.Model] == p.kind }) {
			return true
		}
		if st.Landlord != nil && (p.kind == partKindSwitch || p.kind == partKindLine) {
			return true
		}
	}
	return false
}

// shownLater reports whether an offer's unlock_models or a catalogue_change
// marks the model shown during the game.
func shownLater(s *scenario.Scenario, model string) bool {
	return unlockedByOffer(s, model) || catalogueChangeSets(s, model, func(mark string) bool { return mark == scenario.ShopShown })
}

// unlocked reports whether a hidden model ever leaves hidden: an offer's
// unlock_models names it, or a catalogue_change gives it another mark.
func unlocked(s *scenario.Scenario, model string) bool {
	return unlockedByOffer(s, model) || catalogueChangeSets(s, model, func(mark string) bool { return mark != scenario.ShopHidden })
}

func unlockedByOffer(s *scenario.Scenario, model string) bool {
	found := false
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if ev.Kind != effectUnlockModels {
			return
		}
		for _, m := range ev.Params[paramModels].Items {
			found = found || m.Text == model
		}
	})
	return found
}

// catalogueChangeSets reports whether a catalogue_change sets the model's
// shop mark to one ok accepts.
func catalogueChangeSets(s *scenario.Scenario, model string, ok func(mark string) bool) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool {
		mark, has := e.Params[paramShop]
		return e.Kind == kindCatalogueChange && e.Params["model"].Text == model && has && ok(mark.Text)
	})
}

// backgroundCuts reports whether a power_cut with a background timing
// targets the site.
func backgroundCuts(s *scenario.Scenario, site string) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool {
		return e.Kind == kindPowerCut && e.Target == site && e.Timing.Kind == scenario.TimingBackground
	})
}
