package scenario

// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[rule_objective_customer_count_per_segment]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
)

// objectives is stage 3 on the objectives (MS v0.3 §10): on and during
// not both, neither on a kind taking neither, a segment named one of the
// scenario's; and each objective's mode resolved, its default filled in.
func (c *semantics) objectives() {
	for i := range c.s.Objectives {
		o := &c.s.Objectives[i]
		e, err := c.reg.Objectives.Lookup(o.Kind)
		if err != nil {
			continue // stage 2 refused the kind
		}
		base := fmt.Sprintf("objectives[%d].params", i)
		on, hasOn := o.Params[registry.ParamOn]
		during, hasDuring := o.Params[registry.ParamDuring]
		modes := e.Impl.Modes()
		switch {
		case !modes.OnOrDuring && (hasOn || hasDuring):
			name := registry.ParamOn
			if !hasOn {
				name = registry.ParamDuring
			}
			c.add(join(base, name), CodeModeNotForKind, fmt.Sprintf("a %s objective takes neither on nor during: it is judged %s", o.Kind, fixedModeText(modes.Default)))
		case hasOn && hasDuring:
			c.add(join(base, registry.ParamDuring), CodeOnWithDuring, "an objective is judged at an instant (on) or over a period (during), not both")
		}
		if id, ok := o.Params[paramSegment]; ok && !c.isSegment(id.Text) {
			c.add(join(base, paramSegment), CodeUnknownReference, fmt.Sprintf("no segment %q", id.Text))
		}
		o.Mode = ObjectiveMode{Mode: modes.Default}
		switch {
		case !modes.OnOrDuring:
		case hasOn:
			o.Mode = ObjectiveMode{Mode: registry.ModeOn, On: on.Instant}
		case hasDuring:
			o.Mode = ObjectiveMode{Mode: registry.ModeDuring, From: during.Period.From, To: during.Period.To}
		case modes.Default == registry.ModeOn:
			o.Mode.On = c.s.End
		default:
			o.Mode.From, o.Mode.To = c.s.Start, c.s.End
		}
	}
}

func (c *semantics) isSegment(id string) bool {
	for _, g := range c.s.Customers.Segments {
		if g.ID == id {
			return true
		}
	}
	return false
}

// fixedModeText is how a kind taking neither on nor during is judged.
func fixedModeText(m registry.ObjectiveMode) string {
	if m == registry.ModeRenewal {
		return "at its account's renewal"
	}
	return "over the whole game"
}
