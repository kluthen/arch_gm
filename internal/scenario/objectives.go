package scenario

// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[rule_objective_customer_count_per_segment]]

import (
	"fmt"
	"time"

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
		c.objective(fmt.Sprintf("objectives[%d].params", i), e, o.Params, false)
		o.Mode = ResolveMode(e.Impl.Modes(), o.Params, c.s.Start, c.s.End)
	}
}

// objective checks one objective's parameters: on and during not both,
// neither on a kind taking neither, its segment one of the scenario's, and
// for a renewal objective its account: in the file, one of its segment's
// renewing in the game; added by an offer, one of its segment's in the
// file or added by an offer.
func (c *semantics) objective(base string, e registry.Entry[registry.Objective], params registry.Block, added bool) {
	o := struct {
		Kind   string
		Params registry.Block
	}{e.Name, params}
	_, hasOn := o.Params[registry.ParamOn]
	_, hasDuring := o.Params[registry.ParamDuring]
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
		if added {
			c.accountExists(join(base, paramAccount), id.Text, acc.Text)
		} else {
			c.renewalInGame(join(base, paramAccount), id.Text, acc.Text)
		}
	}
}

// ResolveMode is an objective's mode from its on or during, whose offsets
// are already resolved, and its kind's default, in a game spanning [start,
// end) (specification_objective_mode).
func ResolveMode(modes registry.ObjectiveModes, params registry.Block, start, end time.Time) ObjectiveMode {
	on, hasOn := params[registry.ParamOn]
	during, hasDuring := params[registry.ParamDuring]
	m := ObjectiveMode{Mode: modes.Default}
	switch {
	case !modes.OnOrDuring:
	case hasOn && modes.OnFromStart:
		m = ObjectiveMode{Mode: registry.ModeDuring, From: start, To: on.Instant}
	case hasOn:
		m = ObjectiveMode{Mode: registry.ModeOn, On: on.Instant}
	case hasDuring:
		m = ObjectiveMode{Mode: registry.ModeDuring, From: during.Period.From, To: during.Period.To}
	case modes.Default == registry.ModeOn:
		m.On = end
	default:
		m.From, m.To = start, end
	}
	return m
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
