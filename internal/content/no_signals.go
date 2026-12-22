package content

import "github.com/kluthen/arch_gm/internal/registry"

// modelNoSignals is the signals model that raises none, self_serve's
// default (MS v0.3 §7).
const modelNoSignals = "none"

// noSignals is the signals model `none`: the segment's customers raise no
// ticket and no mention.
type noSignals struct{}

// @spec-link [[rule_traits_renewal_and_signals]]
func (noSignals) Trait() string { return registry.TraitSignals }

// Signals marks the model as a signals model.
func (noSignals) Signals() {}

// @spec-link [[rule_traits_renewal_and_signals]]
// @spec-link [[module_content]]
func noSignalsEntry() registry.Entry[registry.TraitModel] {
	return registry.Entry[registry.TraitModel]{
		Name:   modelNoSignals,
		Params: registry.NoParams,
		Impl:   noSignals{},
		Doc: registry.Doc{
			Summary:       "The segment's customers make no grievance heard: no ticket, no mention.",
			Teaches:       "Without signals, bad service shows only in the customers who leave.",
			WhenToUse:     "The self_serve default, as in v0.1 and v0.2; it takes no parameter.",
			TypicalValues: "None: it takes no parameter.",
			PlayerSees:    "Nothing: no ticket and no mention from this segment.",
		},
	}
}
