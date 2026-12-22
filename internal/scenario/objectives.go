package scenario

// @spec-link [[rule_objective_customer_count_per_segment]]
// @spec-link [[rule_objective_push_prospects_lost_at_most]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// paramAccount is account_renews' account, by its id in its segment.
const paramAccount = "account"

// paramPush is the marketing push an objective judged over a push names, by
// its event's id.
const paramPush = "push"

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
		_, o.Counts = e.Impl.(registry.ObjectiveCounter)
	}
}

// objective checks one objective's parameters: on and during not both,
// neither on a kind taking neither, its segment one of the scenario's, and
// for a renewal objective its account: in the file, one of its segment's
// renewing in the game; added by an offer, one of its segment's in the
// file or added by an offer.
// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_on_or_during]]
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
	c.tierData(base, o.Params)
	if p, ok := o.Params[paramPush]; ok && modes.Default == registry.ModePush {
		c.pushTiming(join(base, paramPush), p.Text)
	}
}

// pushTiming refuses an objective judged over a push whose push is no event
// starting a push (marketing_push), or one whose timing is not fixed or
// windowed: a background or conditional push has no one period known at
// load.
func (c *semantics) pushTiming(path, id string) {
	for _, ev := range c.s.Events {
		if ev.ID != id {
			continue
		}
		k, err := c.reg.EventKinds.Lookup(ev.Kind)
		if err != nil {
			return // stage 2 refused the kind
		}
		if _, ok := k.Impl.(registry.PushKind); !ok {
			break
		}
		if ev.Timing.Kind != TimingAt && ev.Timing.Kind != TimingWindow {
			c.add(path, CodePushObjective, fmt.Sprintf("the marketing push %q has a %s timing: an objective judged over a push names one with a fixed or windowed timing, whose period is known at load", id, ev.Timing.Kind))
		}
		return
	}
	c.add(path, CodeUnknownReference, fmt.Sprintf("no marketing_push event %q", id))
}

// StartingCustomers are the segment's customers at the start, every
// segment's together for an empty id: a self-serve segment's
// initial_customers, a contract segment's accounts, none for a segment
// declared inactive.
// @spec-link [[rule_customer_count_objective_is_a_floor]]
func (s *Scenario) StartingCustomers(segment string) int64 {
	var n int64
	for _, g := range s.Customers.Segments {
		if (segment != "" && g.ID != segment) || !g.Active {
			continue
		}
		if accounts, ok := g.Params[paramAccounts]; ok {
			n += int64(len(accounts.Blocks))
		} else {
			n += g.Params[paramInitialCust].Int
		}
	}
	return n
}

// ResolveMode is an objective's mode from its on or during, whose offsets
// are already resolved, and its kind's default, in a game spanning [start,
// end) (specification_objective_mode).
// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_on_or_during]]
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
					account, registry.InstantText(r), registry.InstantText(c.s.End)))
			}
			return
		}
	}
	c.add(path, CodeUnknownReference, fmt.Sprintf("no account %q in the contract segment %q", account, segment))
}

// tierData refuses a tier objective's data that the scenario does not hold.
func (c *semantics) tierData(base string, p registry.Block) {
	if id, ok := p[paramData]; ok && !c.isData(id.Text) {
		c.add(join(base, paramData), CodeUnknownReference, fmt.Sprintf("no data %q", id.Text))
	}
}

func (c *semantics) isData(id string) bool {
	for _, b := range c.s.Architecture.Boxes {
		if b.Data != nil && b.Data.ID == id {
			return true
		}
	}
	return false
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
	switch m {
	case registry.ModeRenewal:
		return "at its account's renewal"
	case registry.ModePush:
		return "over its push, from its start to its end"
	}
	return "over the whole game"
}
