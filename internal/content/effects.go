package content

// @spec-link [[req_offer_effects]]

import (
	"fmt"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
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
	paramModels    = "models"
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
	unlockModelsEffect    struct{}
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

// @spec-link [[rule_objectives_added_by_offers]]
func (addObjectiveEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.AddObjective(*value(p, paramObjective, registry.ObjectiveDef).Objective)
}

// Text words the objective as the player view words objectives (MS v0.3
// §11.1 item 3): "A new objective: " then the kind's phrase, segments and
// accounts by their labels, amounts as the notices write them, then when
// it is judged, an offset from the acceptance in words.
// @spec-link [[rule_offer_added_objective_words]]
func (addObjectiveEffect) Text(p registry.Block, names registry.Names) string {
	o := value(p, paramObjective, registry.ObjectiveDef).Objective
	return "A new objective: " + objectiveWords(o.Kind, o.Params, names) + "."
}

// objectiveWords is an added objective's phrase and its instant or period.
// @spec-link [[rule_offer_added_objective_words]]
func objectiveWords(kind string, params registry.Block, names registry.Names) string {
	in := ""
	if s, ok := params[paramSegmentID]; ok {
		in = " in " + names.Segment(s.Text)
	}
	switch kind {
	case surviveEntry().Name:
		return "survive to the end without going bankrupt"
	case accountRenewsEntry().Name:
		seg := params[paramSegmentID].Text
		return names.Account(seg, params[paramAccount].Text) + in + " renews"
	case customerCountEntry().Name:
		n := params["at_least"].Int
		verb := "keep"
		if n > names.StartingCustomers(params[paramSegmentID].Text) {
			verb = "reach" // a deal's growth, above the start
		}
		return fmt.Sprintf("%s at least %d %s%s", verb, n, customerNoun(params, names, n), in) +
			objectiveWhen(params, customerCount{}.Modes(), "on", "")
	case keepCashAboveEntry().Name:
		return "keep cash above " + params[paramAmount].Money.Display() +
			objectiveWhen(params, keepCashAbove{}.Modes(), "on", "")
	case mrrAtLeastEntry().Name:
		return "MRR of at least " + params[paramAmount].Money.Display() + in +
			objectiveWhen(params, mrrAtLeast{}.Modes(), "on", "")
	case customersLostAtMostEntry().Name:
		n := params["count"].Int
		words := fmt.Sprintf("at most %d %s lost%s", n, customerNoun(params, names, n), in)
		if n == 0 {
			words = "no " + customerNoun(params, names, 1) + " lost" + in
		}
		sep := ""
		switch params["cause"].Text {
		case lostOther:
			words, sep = words+", for other reasons", ","
		case lostAny:
		default:
			words, sep = words+", unhappy with the service", ","
		}
		return words + objectiveWhen(params, customersLostAtMost{}.Modes(), "by", sep)
	case pushProspectsLostAtMostEntry().Name:
		return fmt.Sprintf("lose at most %d of %s's prospects to poor service", params["at_most"].Int, params[paramPush].Text)
	}
	return kind + objectiveWhen(params, registry.ObjectiveModes{}, "on", "")
}

// customerNoun is "customer" or "account" (a contract segment's customers
// are its accounts), plural unless n is 1.
func customerNoun(params registry.Block, names registry.Names, n int64) string {
	noun := "customer"
	if s, ok := params[paramSegmentID]; ok && names.SegmentKind(s.Text) == customers.KindContract {
		noun = "account"
	}
	if n != 1 {
		noun += "s"
	}
	return noun
}

// objectiveWhen is when an added objective is judged, after a space and
// after sep: its on as "<onWord> <date>" or "by <offset> after accepting",
// its during as "from … to …", or the kind's default, "at the end of the
// game" or "throughout the game"; nothing for a kind taking neither.
func objectiveWhen(params registry.Block, modes registry.ObjectiveModes, onWord, sep string) string {
	var when string
	if v, ok := params[registry.ParamOn]; ok {
		if v.Relative {
			when = "by " + offsetWords(v.Offset, true)
		} else {
			when = onWord + " " + dateWords(v.Instant)
		}
	} else if v, ok := params[registry.ParamDuring]; ok {
		from, to := dateWords(v.Period.From), dateWords(v.Period.To)
		if v.Period.FromRel {
			from = offsetWords(v.Period.FromOffset, true)
		}
		if v.Period.ToRel {
			to = offsetWords(v.Period.ToOffset, !v.Period.FromRel)
		}
		when = "from " + from + " to " + to
	} else if modes.OnOrDuring && modes.Default == registry.ModeOn {
		when = "at the end of the game"
	} else if modes.OnOrDuring {
		when = "throughout the game"
	}
	if when == "" {
		return ""
	}
	return sep + " " + when
}

// offsetWords is an offset from the acceptance: "accepting" for none, else
// "30 days after accepting", or "30 days after" when the acceptance was
// named just before.
func offsetWords(d time.Duration, naming bool) string {
	if d == 0 {
		return "accepting"
	}
	if naming {
		return durationPhrase(d) + " after accepting"
	}
	return durationPhrase(d) + " after"
}

// durationPhrase is a duration in words: "30 days", "1 day 12 hours".
func durationPhrase(d time.Duration) string {
	var parts []string
	for _, u := range []struct {
		name string
		size time.Duration
	}{{"day", 24 * time.Hour}, {"hour", time.Hour}, {"minute", time.Minute}, {"second", time.Second}} {
		if n := d / u.size; n > 0 {
			w := fmt.Sprintf("%d %s", n, u.name)
			if n != 1 {
				w += "s"
			}
			parts = append(parts, w)
			d -= n * u.size
		}
	}
	return strings.Join(parts, " ")
}

// dateWords is an absolute instant as a date, "2027-02-15", with its time
// when it is not 00:00 UTC, "2027-01-20 12:00 UTC".
func dateWords(t time.Time) string {
	t = t.UTC()
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 {
		return t.Format(time.DateOnly)
	}
	return t.Format("2006-01-02 15:04 UTC")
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

// @spec-link [[rule_availability_widened_by_offers]]
func (unlockActionsEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.UnlockActions(texts(p, paramActions))
}

func (unlockActionsEffect) Text(p registry.Block, _ registry.Names) string {
	return fmt.Sprintf("Makes %s available.", strings.Join(texts(p, paramActions), ", "))
}

// @spec-link [[rule_availability_widened_by_offers]]
func (unlockSizesEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.UnlockSizes(value(p, paramBox, registry.Identifier).Text, texts(p, paramSizes))
}

func (unlockSizesEffect) Text(p registry.Block, names registry.Names) string {
	return fmt.Sprintf("Lets %s be resized to %s.", names.Box(value(p, paramBox, registry.Identifier).Text),
		strings.Join(texts(p, paramSizes), ", "))
}

// @spec-link [[rule_unlock_models_offer_effect]]
func (unlockModelsEffect) Apply(g registry.EffectGame, p registry.Block) {
	g.UnlockModels(texts(p, paramModels))
}

func (unlockModelsEffect) Text(p registry.Block, names registry.Names) string {
	ids := texts(p, paramModels)
	labels := make([]string, len(ids))
	for i, id := range ids {
		labels[i] = names.Model(id)
	}
	return fmt.Sprintf("Makes %s available to buy.", strings.Join(labels, ", "))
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
// @spec-link [[specification_offer_effects_registry]]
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

// effectEntries are the offer effects, in the order MS v0.3 §8.1 lists them,
// v0.4's unlock_models after unlock_sizes (MS v0.4 §11).
// @spec-link [[specification_offer_effects_registry]]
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
			Name: "unlock_models",
			Params: registry.Spec{
				{Name: paramModels, Type: registry.List, MinItems: 1, MaxItems: 16, Elem: &registry.Param{Type: registry.Text},
					Required: true, Doc: "Part models listed in hardware.models, marked shown in the shop."},
			},
			Impl: unlockModelsEffect{},
			Doc: registry.Doc{
				Summary:       "Marks each model shown in the shop from the accepting tick: listed with its price and lead time, and orderable.",
				Teaches:       "A deal can open hardware the company could not buy before: a vendor's partnership, a new supplier.",
				WhenToUse:     "A tech offer that brings a supplier or a model: mark the models hidden or more in hardware.models and let the offer show them.",
				TypicalValues: "One to three models.",
				PlayerSees:    "The models in the shop from the acceptance, orderable.",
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
