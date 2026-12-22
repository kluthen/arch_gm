package scenario

// @spec-link [[req_offer_effects]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The stage 3 codes of the offer effects (MS v0.3 §8.1).
const (
	CodeStartedInactive      = "started_on_inactive_segment"     // started on an account of a segment declared active: false
	CodeActivateNotInactive  = "activate_segment_not_inactive"   // activate_segment on a segment active at the start
	CodeActivatedTwice       = "segment_activated_twice"         // a segment that more than one offer activates
	CodeAddAccountSegment    = "add_account_segment_not_active"  // add_account on a segment neither active at the start nor activated earlier in its offer
	CodeAddAccountBackground = "add_account_in_background_offer" // add_account in an offer with a background timing (spec D238)
	CodeAddExpenseBackground = "add_expense_in_background_offer" // add_expense in an offer with a background timing (each occurrence would add the same line id)
)

// EffectUnlockActions is the effect kind unlock_actions, declared here
// once: the simulation and durability name this constant.
// @spec-link [[specification_sim_registry_ports]]
const EffectUnlockActions = "unlock_actions"

// The effect kinds and fields stage 3 relates to the scenario.
const (
	effectActivateSegment = "activate_segment"
	effectAddAccount      = "add_account"
	effectAddObjective    = "add_objective"
	effectUnlockSizes     = "unlock_sizes"
	effectUnlockModels    = "unlock_models"
	effectStartPush       = "start_push"
	effectAddExpense      = "add_expense"
	fieldExpense          = "expense"
	fieldSegment          = "segment"
	fieldAccount          = "account"
	fieldObjective        = "objective"
	fieldActions          = "actions"
	fieldBox              = "box"
	fieldSizes            = "sizes"
	fieldModels           = "models"
	paramEffects          = "effects"
)

// offerEffects are an event's effects, none for an event opening no offer.
func offerEffects(e Event) []registry.EffectValue {
	if v, ok := e.Params[paramEffects]; ok && v.Type == registry.EffectList {
		return v.Effects
	}
	return nil
}

// OfferEffects are the effects of the scenario's offers, each with its
// event's index and its own, in event then effect order.
func (s *Scenario) OfferEffects(f func(event, effect int, ev registry.EffectValue)) {
	for i, e := range s.Events {
		for k, ev := range offerEffects(e) {
			f(i, k, ev)
		}
	}
}

// OfferSizes are the sizes some offer's unlock_sizes effect adds to a box's
// resize list, each once, in the order the effects name them.
func (s *Scenario) OfferSizes() []string {
	var out []string
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if ev.Kind != effectUnlockSizes {
			return
		}
		for _, z := range ev.Params[fieldSizes].Items {
			if !slices.Contains(out, z.Text) {
				out = append(out, z.Text)
			}
		}
	})
	return out
}

// AddedObjectives is how many objectives the scenario's offers may add, a
// background offer's once per occurrence it may draw at most.
// @spec-link [[rule_objectives_added_by_offers]]
func (c *semantics) addedObjectives() int {
	n := 0
	for i, e := range c.s.Events {
		per := 0
		for _, ev := range offerEffects(e) {
			if ev.Kind == effectAddObjective {
				per++
			}
		}
		if per == 0 {
			continue
		}
		occ := 1
		if e.Timing.Kind == TimingBackground {
			occ = c.occurrences(i)
		}
		n += per * occ
	}
	return n
}

// occurrences is how many occurrences background event i draws.
func (c *semantics) occurrences(i int) int {
	t, err := c.reg.EventTimings.Lookup(TimingBackground)
	if err != nil || t.Impl == nil || c.s.Events[i].Timing.Params == nil {
		return 0
	}
	return len(t.Impl.Ticks(TimingInputOf(c.s, c.s.Events[i])))
}

// effects checks every offer effect's references and relations (MS v0.3
// §8.1): segments, boxes, sizes and their component, action kinds; a
// segment activated declared active: false and activated by one offer at
// most; an account added to a contract segment active at the start or
// activated by an earlier effect of its offer, never in a background offer,
// its id unique in its segment; an expense line's id unique among the
// scenario's lines and the lines offers add; a push on a self_serve
// segment, its min_apdex below the segment's adequacy; models listed in the
// hardware block; an objective checked
// as a scenario objective, its absolute instants inside the game, an
// account it names in the file or added by an earlier effect of its offer.
// @spec-link [[specification_offer_effects_registry]]
// @spec-link [[specification_segment_activation]]
// @spec-link [[rule_unlock_models_offer_effect]]
func (c *semantics) effects() {
	segs := map[string]Segment{}
	for _, g := range c.s.Customers.Segments {
		segs[g.ID] = g
	}
	sizes, boxes, models := c.sizes(), c.boxes(), c.modelIDs()
	activatedBy := map[string]int{}
	accounts := c.fileAccounts()
	expenses := map[string]string{}
	for i, e := range c.s.Economy.RecurringExpenses {
		expenses[e.ID] = fmt.Sprintf("economy.recurring_expenses[%d].id", i)
	}
	for i, e := range c.s.Events {
		var activated []string
		for k, ev := range offerEffects(e) {
			base := fmt.Sprintf("events[%d].params.%s[%d]", i, paramEffects, k)
			p := ev.Params
			segID := p[fieldSegment].Text
			g, segOK := segs[segID]
			if _, has := p[fieldSegment]; has && !segOK {
				c.add(join(base, fieldSegment), CodeUnknownReference, fmt.Sprintf("no segment %q", segID))
			}
			switch ev.Kind {
			case effectAddExpense:
				if e.Timing.Kind == TimingBackground {
					c.add(base, CodeAddExpenseBackground, "an offer with a background timing cannot add an expense line: each occurrence would add the same line")
					continue
				}
				path := join(join(base, fieldExpense), paramAccountID)
				id := p[fieldExpense].Record[paramAccountID].Text
				if first, dup := expenses[id]; dup {
					c.add(path, CodeDuplicateID, fmt.Sprintf("the expense line id %q is already given at %s", id, first))
					continue
				}
				expenses[id] = path
			case effectActivateSegment:
				if !segOK {
					continue
				}
				if g.Active {
					c.add(join(base, fieldSegment), CodeActivateNotInactive, fmt.Sprintf("the segment %s is active at the start; activate_segment brings in a segment declared active: false", segID))
					continue
				}
				if j, twice := activatedBy[segID]; twice {
					c.add(join(base, fieldSegment), CodeActivatedTwice, fmt.Sprintf("the segment %s is activated by the offer %s already; one offer at most activates a segment", segID, c.s.Events[j].ID))
				}
				activatedBy[segID] = i
				activated = append(activated, segID)
			case effectAddAccount:
				if e.Timing.Kind == TimingBackground {
					c.add(base, CodeAddAccountBackground, "an offer with a background timing cannot add an account: each occurrence would add the same account")
				}
				if !segOK {
					continue
				}
				if !c.accountKind(g.Kind) || !(g.Active || slices.Contains(activated, segID)) {
					c.add(join(base, fieldSegment), CodeAddAccountSegment, fmt.Sprintf("the segment %s is not a contract segment active at the start or activated by an earlier effect of this offer", segID))
					continue
				}
				id := p[fieldAccount].Record[paramAccountID].Text
				if slices.Contains(accounts[segID], id) {
					c.add(join(join(base, fieldAccount), paramAccountID), CodeDuplicateID, fmt.Sprintf("the segment %s has an account %q already", segID, id))
				}
				accounts[segID] = append(accounts[segID], id)
			case effectStartPush:
				if !segOK {
					continue
				}
				switch {
				case g.Kind != kindSelfServe:
					c.add(join(base, fieldSegment), CodePushTargetKind, fmt.Sprintf("a marketing push brings prospects to a self_serve segment, and %s is a %s segment", g.ID, g.Kind))
					continue
				case !g.Active && !slices.Contains(activated, segID):
					c.add(join(base, fieldSegment), CodePushInactive, fmt.Sprintf("the segment %s is declared active: false; a push targets a segment active at the start or activated by an earlier effect of its offer", g.ID))
				}
				c.minApdex(join(base, paramMinApdex), g, p[paramMinApdex])
			case EffectUnlockActions:
				for j, a := range p[fieldActions].Items {
					if _, err := c.reg.Actions.Lookup(a.Text); err != nil {
						c.add(fmt.Sprintf("%s.%s[%d]", base, fieldActions, j), CodeUnknownAction, err.Error())
					}
				}
			case effectUnlockSizes:
				box, ok := boxes[p[fieldBox].Text]
				if !ok {
					resolve(c, join(base, fieldBox), "box", p[fieldBox].Text, boxes)
				}
				for j, z := range p[fieldSizes].Items {
					path := fmt.Sprintf("%s.%s[%d]", base, fieldSizes, j)
					if resolve(c, path, "size", z.Text, sizes) && ok {
						c.sizeFor(path, sizes[z.Text], box)
					}
				}
			case effectUnlockModels:
				for j, m := range p[fieldModels].Items {
					resolve(c, fmt.Sprintf("%s.%s[%d]", base, fieldModels, j), "model", m.Text, models)
				}
			}
		}
	}
	// Objectives last: an added account_renews may name a file account or
	// one an earlier effect of its own offer adds.
	c.s.OfferEffects(func(i, k int, ev registry.EffectValue) {
		if ev.Kind != effectAddObjective {
			return
		}
		c.addedAccounts = c.fileAccounts()
		for _, prev := range offerEffects(c.s.Events[i])[:k] {
			if prev.Kind == effectAddAccount {
				seg := prev.Params[fieldSegment].Text
				c.addedAccounts[seg] = append(c.addedAccounts[seg], prev.Params[fieldAccount].Record[paramAccountID].Text)
			}
		}
		o := ev.Params[fieldObjective].Objective
		if o == nil {
			return
		}
		e, err := c.reg.Objectives.Lookup(o.Kind)
		if err != nil {
			return
		}
		base := fmt.Sprintf("events[%d].params.%s[%d].%s.params", i, paramEffects, k, fieldObjective)
		c.objective(base, e, o.Params, true)
		c.absoluteInstants(base, o.Params)
	})
}

// minApdex refuses a push's min_apdex at or above its segment's adequacy.
func (c *semantics) minApdex(path string, g Segment, minApdex registry.Value) {
	for _, t := range g.Traits {
		if t.Trait != registry.TraitSatisfaction {
			continue
		}
		if adequacy, ok := t.Params[paramAdequacy]; ok && minApdex.Decimal >= adequacy.Decimal {
			c.add(path, CodeMinApdex, fmt.Sprintf("min_apdex %s is not below the segment %s's adequacy %s: nobody could ever sign up", registry.DecimalText(minApdex.Decimal), g.ID, registry.DecimalText(adequacy.Decimal)))
		}
	}
}

// absoluteInstants refuses an added objective's instant, written as an
// instant rather than an offset, outside the game; a period written so
// must not be reversed.
// @spec-link [[rule_objectives_added_by_offers]]
func (c *semantics) absoluteInstants(base string, params registry.Block) {
	s := c.s
	check := func(path string, t time.Time, endIncluded bool) {
		if t.Before(s.Start) || t.After(s.End) || (t.Equal(s.End) && !endIncluded) {
			c.add(path, CodeInstantOutside, fmt.Sprintf("%s is outside the game [%s, %s)", registry.InstantText(t), registry.InstantText(s.Start), registry.InstantText(s.End)))
		}
	}
	if v, ok := params[registry.ParamOn]; ok && !v.Relative {
		check(join(base, registry.ParamOn), v.Instant, true)
	}
	if v, ok := params[registry.ParamDuring]; ok {
		p := v.Period
		if !p.FromRel {
			check(join(base, registry.ParamDuring)+".from", p.From, false)
		}
		if !p.ToRel {
			check(join(base, registry.ParamDuring)+".to", p.To, true)
		}
		if p.FromRel == p.ToRel && !(p.From.Add(p.FromOffset)).Before(p.To.Add(p.ToOffset)) {
			c.add(join(base, registry.ParamDuring), CodeWindowReversed, "the period does not start before it ends")
		}
	}
}

// fileAccounts are each contract segment's file accounts' ids.
func (c *semantics) fileAccounts() map[string][]string {
	out := map[string][]string{}
	for _, g := range c.s.Customers.Segments {
		for _, a := range g.Params[paramAccounts].Blocks {
			out[g.ID] = append(out[g.ID], a[paramAccountID].Text)
		}
	}
	return out
}

// accountExists refuses an added objective's account that is neither in
// its segment's file accounts nor added to it by an earlier effect of its
// offer.
func (c *semantics) accountExists(path, segment, account string) {
	if !slices.Contains(c.addedAccounts[segment], account) {
		c.add(path, CodeUnknownReference, fmt.Sprintf("no account %q in the contract segment %q, in the file or added by an earlier effect of this offer", account, segment))
	}
}

// accountStarted checks started against the segment's activity at the
// start: required on an account of a segment active at the start, refused
// on one of a segment declared active: false, whose terms start when it is
// activated.
// @spec-link [[specification_segment_activation]]
func (c *semantics) accountStarted(base string, g Segment) {
	for k, a := range g.Params[paramAccounts].Blocks {
		_, has := a[paramStarted]
		path := fmt.Sprintf("%s.%s[%d]", base, paramAccounts, k)
		switch {
		case g.Active && !has:
			c.add(join(path, paramStarted), CodeMissingField, "missing required parameter: an account of a segment active at the start gives its term's start")
		case !g.Active && has:
			c.add(join(path, paramStarted), CodeStartedInactive, fmt.Sprintf("the segment %s is declared active: false: its accounts' terms start at the next 00:00 UTC after its activation", g.ID))
		}
	}
}
