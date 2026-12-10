package content

// @spec-link [[req_offer_effects]]
// @spec-link [[specification_offer_effects_registry]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[rule_objectives_added_by_offers]]

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The offer effects' parameters (MS v0.3 §8.1). The scenario loader keys
// its stage 3 checks on these names.
const (
	paramAmount    = "amount"
	paramExpense   = "expense"
	paramSegmentID = "segment"
	paramAccount   = "account"
	paramObjective = "objective"
	paramActions   = "actions"
	paramBox       = "box"
	paramSizes     = "sizes"
	paramDelay     = "delay"
)

// The due values of an expense line (MS v0.3 §9.4), as the scenario's.
const (
	dueFirstOfMonth   = "first_of_month"
	dueLastWorkingDay = "last_working_day"
)

type (
	cashEffect            struct{}
	addExpenseEffect      struct{}
	activateSegmentEffect struct{}
	addAccountEffect      struct{}
	addObjectiveEffect    struct{}
	unlockActionsEffect   struct{}
	unlockSizesEffect     struct{}
	startPushEffect       struct{}
)

func (cashEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.BookOfferPayment(value(p, paramAmount, registry.Money).Money)
}

func (cashEffect) Text(p registry.Block, _ registry.Names) string {
	a := value(p, paramAmount, registry.Money).Money
	if a < 0 {
		return fmt.Sprintf("Costs %s at once.", (-a).Display())
	}
	return fmt.Sprintf("Pays %s at once.", a.Display())
}

// expenseLine reads an add_expense's line.
func expenseLine(p registry.Block) registry.ExpenseLine {
	b := value(p, paramExpense, registry.Record).Record
	return registry.ExpenseLine{
		ID:     value(b, "id", registry.Identifier).Text,
		Label:  value(b, "label", registry.Text).Text,
		Amount: value(b, paramAmount, registry.Money).Money,
		Due:    value(b, "due", registry.Enum).Text,
	}
}

func (addExpenseEffect) Apply(g registry.EffectGame, p registry.Block) { g.AddExpense(expenseLine(p)) }

func (addExpenseEffect) Text(p registry.Block, _ registry.Names) string {
	l := expenseLine(p)
	due := "on the 1st of each month"
	if l.Due == dueLastWorkingDay {
		due = "on each month's last working day"
	}
	return fmt.Sprintf("Adds the recurring expense %s, %s a month, paid %s.", l.Label, l.Amount.Display(), due)
}

func (activateSegmentEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.ActivateSegment(value(p, paramSegmentID, registry.Identifier).Text)
}

func (activateSegmentEffect) Text(p registry.Block, names registry.Names) string {
	return fmt.Sprintf("Opens the segment %s: its customers join.", names.Segment(value(p, paramSegmentID, registry.Identifier).Text))
}

func (addAccountEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.AddAccount(value(p, paramSegmentID, registry.Identifier).Text, account(value(p, paramAccount, registry.Record).Record))
}

func (addAccountEffect) Text(p registry.Block, names registry.Names) string {
	a := account(value(p, paramAccount, registry.Record).Record)
	return fmt.Sprintf("Adds the account %s to %s, %d users, %s a year for %d months, invoiced %s at net %d.",
		a.Label, names.Segment(value(p, paramSegmentID, registry.Identifier).Text), a.Users, a.ContractValue.Display(),
		a.TermMonths, a.Invoicing, a.PaymentTermsDays)
}

func (addObjectiveEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.AddObjective(*value(p, paramObjective, registry.ObjectiveDef).Objective)
}

// Text names the objective's kind and its parameters as written, a
// segment and an account by their labels, an offset from the acceptance.
func (addObjectiveEffect) Text(p registry.Block, names registry.Names) string {
	o := value(p, paramObjective, registry.ObjectiveDef).Objective
	keys := make([]string, 0, len(o.Params))
	for k := range o.Params {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, k+" "+objectiveValueText(k, o.Params, names))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("Adds the objective %s.", o.Kind)
	}
	return fmt.Sprintf("Adds the objective %s: %s.", o.Kind, strings.Join(parts, ", "))
}

// objectiveValueText is one of an added objective's parameters in words.
func objectiveValueText(name string, params registry.Block, names registry.Names) string {
	v := params[name]
	instant := func(rel bool, off time.Duration, t time.Time) string {
		if rel {
			return durationWords(off) + " after the acceptance"
		}
		return t.UTC().Format(time.RFC3339)
	}
	switch {
	case name == paramSegmentID:
		return names.Segment(v.Text)
	case name == paramAccount:
		if s, ok := params[paramSegmentID]; ok {
			return names.Account(s.Text, v.Text)
		}
		return v.Text
	}
	switch v.Type {
	case registry.Integer:
		return fmt.Sprint(v.Int)
	case registry.Decimal:
		return decimalText(v.Decimal)
	case registry.Money:
		return v.Money.Display()
	case registry.Duration:
		return durationWords(v.Duration)
	case registry.Instant:
		return instant(v.Relative, v.Offset, v.Instant)
	case registry.Period:
		return "from " + instant(v.Period.FromRel, v.Period.FromOffset, v.Period.From) +
			" to " + instant(v.Period.ToRel, v.Period.ToOffset, v.Period.To)
	}
	return v.Text
}

// durationWords is a duration as a scenario writes it, "0s" for none.
func durationWords(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	return durationText(d)
}

// texts are a list of identifiers' texts.
func texts(p registry.Block, name string) []string {
	var out []string
	for _, v := range value(p, name, registry.List).Items {
		out = append(out, v.Text)
	}
	return out
}

func (unlockActionsEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.UnlockActions(texts(p, paramActions))
}

func (unlockActionsEffect) Text(p registry.Block, _ registry.Names) string {
	return fmt.Sprintf("Makes %s available.", strings.Join(texts(p, paramActions), ", "))
}

func (unlockSizesEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.UnlockSizes(value(p, paramBox, registry.Identifier).Text, texts(p, paramSizes))
}

func (unlockSizesEffect) Text(p registry.Block, names registry.Names) string {
	return fmt.Sprintf("Lets %s be resized to %s.", names.Box(value(p, paramBox, registry.Identifier).Text),
		strings.Join(texts(p, paramSizes), ", "))
}

// startPushPush reads a start_push's push: the marketing push's
// parameters, announced at its start.
func startPushPush(p registry.Block) registry.Push {
	return registry.Push{
		Prospects:   value(p, paramProspects, registry.Integer).Int,
		Duration:    value(p, paramDuration, registry.Duration).Duration,
		VisitLength: value(p, paramVisitLength, registry.Duration).Duration,
		Conversion:  value(p, paramConversion, registry.Decimal).Decimal,
		MinApdex:    value(p, paramMinApdex, registry.Decimal).Decimal,
		Announce:    registry.AnnounceAtStart,
	}
}

func (s startPushEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.StartPush(s.Push(p))
}

// Push reads the push the effect starts: its segment, its parameters and
// its delay from the acceptance.
func (startPushEffect) Push(p registry.Block) (string, registry.Push, time.Duration) {
	return value(p, paramSegmentID, registry.Identifier).Text, startPushPush(p), value(p, paramDelay, registry.Duration).Duration
}

func (startPushEffect) Text(p registry.Block, names registry.Names) string {
	push := startPushPush(p)
	when := "at once"
	if d := value(p, paramDelay, registry.Duration).Duration; d > 0 {
		when = durationWords(d) + " after the acceptance"
	}
	return fmt.Sprintf("Starts a marketing push on %s %s: %d prospects over %s.",
		names.Segment(value(p, paramSegmentID, registry.Identifier).Text), when, push.Prospects, durationWords(push.Duration))
}

// startPushParams are a marketing push's parameters but its announcement,
// which a start_push makes at the push's start.
func startPushParams() registry.Spec {
	var out registry.Spec
	for _, p := range marketingPushEntry().Params {
		if p.Name != paramAnnounce && p.Name != paramAhead {
			out = append(out, p)
		}
	}
	return out
}

// segmentParam is an effect's segment.
func segmentParam(doc string) registry.Param {
	return registry.Param{Name: paramSegmentID, Type: registry.Identifier, Required: true, Doc: doc}
}

// effectEntries are the offer effects, in the order MS v0.3 §8.1 lists them.
func effectEntries() []registry.Entry[registry.Effect] {
	return []registry.Entry[registry.Effect]{
		{
			Name: "cash",
			Params: registry.Spec{
				{Name: paramAmount, Type: registry.Money, Min: "-1000000000.00", Max: "1000000000.00", Required: true,
					Doc: "What the business receives (positive) or pays (negative), at once."},
			},
			Impl: cashEffect{},
			Doc: registry.Doc{
				Summary:       "Books an offer_payment at once, at the accepting tick; the cash checks run then.",
				Teaches:       "A deal can bring money up front, or cost it: a signing bonus, a setup fee.",
				WhenToUse:     "A one-off payment that comes with the offer.",
				TypicalValues: "\"5000.00\" for a signing bonus; \"-2000.00\" for a setup fee.",
				PlayerSees:    "The payment in the ledger and the cash at the accepting tick.",
			},
		},
		{
			Name: "add_expense",
			Params: registry.Spec{
				{Name: paramExpense, Type: registry.Record, Required: true,
					Doc: "The recurring expense line, as economy.recurring_expenses writes one.",
					Fields: registry.Spec{
						{Name: "id", Type: registry.Identifier, Required: true, Doc: "The line's id, unique among the expense lines."},
						{Name: "label", Type: registry.Text, Required: true, Doc: "The line's label, as the player reads it."},
						{Name: paramAmount, Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true, Doc: "The monthly amount."},
						{Name: "due", Type: registry.Enum, Values: []string{dueFirstOfMonth, dueLastWorkingDay}, Default: dueFirstOfMonth,
							Doc: "When the expense is paid: first_of_month or last_working_day."},
					}},
			},
			Impl: addExpenseEffect{},
			Doc: registry.Doc{
				Summary:       "Adds a recurring expense line after the others; it is first paid on its next due date after the acceptance.",
				Teaches:       "A tool or a service is a monthly cost that stays.",
				WhenToUse:     "A tech offer whose tool costs a subscription, or a deal that needs staff.",
				TypicalValues: "amount \"200.00\" to \"5000.00\" a month.",
				PlayerSees:    "The line among the costs, and its payments in the ledger.",
			},
		},
		{
			Name: "activate_segment",
			Params: registry.Spec{
				segmentParam("A segment declared active: false, which no other offer activates."),
			},
			Impl: activateSegmentEffect{},
			Doc: registry.Doc{
				Summary: "The segment becomes active: a self-serve segment with its initial customers, billing as customers present at the start; " +
					"a contract segment with its accounts, their terms starting at the next 00:00 UTC. Notice segment_activated.",
				Teaches:       "A new market brings its customers and its traffic at once.",
				WhenToUse:     "A deal that opens a market: declare the segment active: false and let the offer bring it in.",
				TypicalValues: "One per inactive segment.",
				PlayerSees:    "The segment_activated notice, then the segment, its customers and its figures.",
			},
		},
		{
			Name: "add_account",
			Params: registry.Spec{
				segmentParam("A contract segment active at the start, or activated by an earlier effect of the same offer."),
				{Name: paramAccount, Type: registry.Record, Required: true,
					Doc:    "The account, as a contract segment's accounts write one, without started: its term starts at the next 00:00 UTC.",
					Fields: accountFields(false)},
			},
			Impl: addAccountEffect{},
			Doc: registry.Doc{
				Summary: "The account joins its segment; its term starts at the next 00:00 UTC after the acceptance, its first invoice issued then. " +
					"Refused in an offer with a background timing.",
				Teaches:       "A big account brings revenue and traffic, and judges the service at its renewal.",
				WhenToUse:     "A business offer for a new customer under contract.",
				TypicalValues: "users 100 to 1,000; contract_value \"12000.00\" to \"60000.00\"; term_months 12.",
				PlayerSees:    "The account in its segment from the acceptance; its users, MRR and invoices from its term's start.",
			},
		},
		{
			Name: "add_objective",
			Params: registry.Spec{
				{Name: paramObjective, Type: registry.ObjectiveDef, Required: true,
					Doc: "An objective, as the objectives list writes one ({kind, params}); its instants may be offsets from the acceptance, written \"+30d\"."},
			},
			Impl: addObjectiveEffect{},
			Doc: registry.Doc{
				Summary:       "Adds the objective after the scenario's, in acceptance order, its offsets resolved against the acceptance.",
				Teaches:       "An offer's requirements bind through an objective: saying yes commits the business.",
				WhenToUse:     "To hold the player to what the offer's requirements say: an account_renews, an mrr_at_least by a date.",
				TypicalValues: "account_renews for an added account; on: \"+90d\".",
				PlayerSees:    "The objective among the others from the acceptance.",
			},
		},
		{
			Name: "unlock_actions",
			Params: registry.Spec{
				{Name: paramActions, Type: registry.List, MinItems: 1, MaxItems: 16, Elem: &registry.Param{Type: registry.Identifier},
					Required: true, Doc: "The action kinds added to the availability."},
			},
			Impl: unlockActionsEffect{},
			Doc: registry.Doc{
				Summary:       "Adds the action kinds to the availability, in order, each one not already there.",
				Teaches:       "A tool lets the business do what it could not.",
				WhenToUse:     "A tech offer that brings a capability.",
				TypicalValues: "resize, for a scenario that starts without it.",
				PlayerSees:    "The actions in the listing from the next tick.",
			},
		},
		{
			Name: "unlock_sizes",
			Params: registry.Spec{
				{Name: paramBox, Type: registry.Identifier, Required: true, Doc: "The box whose resize list grows."},
				{Name: paramSizes, Type: registry.List, MinItems: 1, MaxItems: 16, Elem: &registry.Param{Type: registry.Identifier},
					Required: true, Doc: "Catalogue sizes for the box's component, added to its resize list."},
			},
			Impl: unlockSizesEffect{},
			Doc: registry.Doc{
				Summary:       "Adds sizes to the box's resize list, in order, each one not already there.",
				Teaches:       "A discount or a free tier is a cheaper size made available.",
				WhenToUse:     "A tech offer of a cheaper or bigger machine.",
				TypicalValues: "One or two sizes.",
				PlayerSees:    "resize to the sizes in the listing from the next tick.",
			},
		},
		{
			Name: "start_push",
			Params: append(registry.Spec{
				segmentParam("A self-serve segment."),
				{Name: paramDelay, Type: registry.Duration, Unit: "s", Min: "0s", Max: "30d", Default: "0s",
					Doc: "From the acceptance to the push's start."},
			}, startPushParams()...),
			Impl: startPushEffect{},
			Doc: registry.Doc{
				Summary:       "Starts a marketing push on the segment at the acceptance plus delay, announced at its start.",
				Teaches:       "A partnership brings a crowd of prospects: they sign up only if the service holds.",
				WhenToUse:     "A business offer of a campaign or a partnership; the push's parameters are marketing_push's.",
				TypicalValues: "prospects 200 to 2,000 over 1d to 7d; delay 0s to 7d.",
				PlayerSees:    "marketing_push_started at its start, then customers_won from the push.",
			},
		},
	}
}
