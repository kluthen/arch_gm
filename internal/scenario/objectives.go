package scenario

// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[rule_objective_customer_count_per_segment]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// paramAccount is account_renews' account, by its id in its segment.
const paramAccount = "account"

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
			c.add(join(base, name), CodeModeNotForKind, fmt.Sprintf("the objective %s takes neither on nor during: it is judged %s", o.Kind, fixedModeText(modes.Default)))
		case hasOn && hasDuring:
			c.add(join(base, registry.ParamDuring), CodeOnWithDuring, "an objective is judged at an instant (on) or over a period (during), not both")
		}
		if id, ok := o.Params[paramSegment]; ok && !c.isSegment(id.Text) {
			c.add(join(base, paramSegment), CodeUnknownReference, fmt.Sprintf("no segment %q", id.Text))
		} else if acc, ok := o.Params[paramAccount]; ok && modes.Default == registry.ModeRenewal {
			c.renewalInGame(join(base, paramAccount), id.Text, acc.Text)
		}
		o.Mode = ObjectiveMode{Mode: modes.Default}
		switch {
		case !modes.OnOrDuring:
		case hasOn && modes.OnFromStart:
			o.Mode = ObjectiveMode{Mode: registry.ModeDuring, From: c.s.Start, To: on.Instant}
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

// renewalInGame refuses an account_renews in the file whose account is not
// one of its segment's, or whose renewal does not fall in [start, end).
func (c *semantics) renewalInGame(path, segment, account string) {
	for _, g := range c.s.Customers.Segments {
		if g.ID != segment {
			continue
		}
		for _, a := range g.Params[paramAccounts].Blocks {
			if a[paramAccountID].Text != account {
				continue
			}
			started, ok := a[paramStarted]
			months, ok2 := a[paramTermMonths]
			if !ok || !ok2 {
				return
			}
			if r := customers.RenewalInstant(started.Instant, months.Int); !r.Before(c.s.End) {
				c.add(path, CodeRenewalOutside, fmt.Sprintf("the account %q renews at %s, not before end %s: an account_renews in the file judges a renewal inside the game",
					account, canonicalInstant(r), canonicalInstant(c.s.End)))
			}
			return
		}
	}
	c.add(path, CodeUnknownReference, fmt.Sprintf("no account %q in the contract segment %q", account, segment))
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
