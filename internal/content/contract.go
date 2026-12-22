package content

// @spec-link [[req_contract_segments]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The contract kind's parameters the scenario loader keys its stage 3
// checks on (MS v0.3 §7.3).
const (
	paramAccounts   = "accounts"
	paramStarted    = "started"
	paramTermMonths = "term_months"
)

// The invoicing periods an account may have (MS v0.3 §7.3).
const (
	invoicingAnnual    = "annual"
	invoicingQuarterly = "quarterly"
	invoicingMonthly   = "monthly"
)

// contract is the segment kind `contract` (MS v0.3 §7.3).
type contract struct{}

// Traits: activity and journey named by the scenario; satisfaction peak_end,
// billing contract_invoice, renewal logistic_renewal and signals
// delayed_signals by default, the last
// with the kind's own defaults (MS v0.3 §7.5: tickets per user, no mentions
// and no refunds). No churn and no acquisition: accounts leave only at
// renewal and join only through offers.
// @spec-link [[rule_traits_renewal_and_signals]]
func (contract) Traits() []registry.TraitRule {
	return []registry.TraitRule{
		{Trait: registry.TraitActivity, Required: true, Models: []string{customers.ModelWeeklyTable}},
		{Trait: registry.TraitJourney, Required: true, Models: []string{modelRequestResponse, modelJourneyMix}},
		{Trait: registry.TraitSatisfaction, Models: []string{customers.ModelAsymmetricStock, customers.ModelPeakEnd}, Default: customers.ModelPeakEnd},
		{Trait: registry.TraitBilling, Models: []string{modelContractInvoice}, Default: modelContractInvoice},
		{Trait: registry.TraitRenewal, Models: []string{customers.ModelLogisticRenewal}, Default: customers.ModelLogisticRenewal},
		{Trait: registry.TraitSignals, Models: []string{modelNoSignals, customers.ModelDelayedSignals}, Default: customers.ModelDelayedSignals,
			ParamDefaults: contractSignalsDefaults()},
	}
}

// contractSignalsDefaults are the contract kind's defaults for
// delayed_signals, MS v0.3 §7.5's second column; social_delay and
// refund_delay keep the model's.
// @spec-link [[module_content]]
func contractSignalsDefaults() []registry.ParamDefault {
	var out []registry.ParamDefault
	for _, d := range []struct{ param, value string }{
		{paramTicketDelay, "10m"},
		{paramTicketsPerHour, "0.05"},
		{paramMentionsPerHour, "0"},
		{paramBaselineMentions, "0"},
		{paramRefundShare, "0"},
	} {
		out = append(out, registry.ParamDefault{Model: customers.ModelDelayedSignals, Param: d.param, Default: d.value})
	}
	return out
}

// Segment reads the segment's own parameters: its accounts make its
// customers.
func (contract) Segment(p registry.Block) registry.SegmentSpec {
	return registry.SegmentSpec{UTCOffset: value(p, "utc_offset", registry.UTCOffset).UTCOffset}
}

// Accounts reads the accounts, in file order; Started is zero for an
// account of a segment declared active: false, which has none.
// @spec-link [[specification_contract_account_state]]
func (contract) Accounts(p registry.Block) []registry.Account {
	var out []registry.Account
	for _, b := range value(p, paramAccounts, registry.List).Blocks {
		out = append(out, account(b))
	}
	return out
}

// account reads one account's block; started is optional.
// @spec-link [[specification_contract_account_state]]
func account(b registry.Block) registry.Account {
	a := registry.Account{
		ID:               value(b, "id", registry.Identifier).Text,
		Label:            value(b, "label", registry.Text).Text,
		Users:            value(b, "users", registry.Integer).Int,
		ContractValue:    value(b, "contract_value", registry.Money).Money,
		TermMonths:       value(b, paramTermMonths, registry.Integer).Int,
		Invoicing:        value(b, "invoicing", registry.Enum).Text,
		PaymentTermsDays: value(b, "payment_terms_days", registry.Integer).Int,
	}
	if _, ok := b[paramStarted]; ok {
		a.Started = value(b, paramStarted, registry.Instant).Instant
	}
	return a
}

// @spec-link [[module_content]]
func contractEntry() registry.Entry[registry.SegmentKind] {
	return registry.Entry[registry.SegmentKind]{
		Name: customers.KindContract,
		Params: registry.Spec{
			{Name: "utc_offset", Type: registry.UTCOffset, Required: true,
				Doc: "The segment's local time, a fixed offset from UTC (\"+01:00\"): its activity table is read at that time."},
			{Name: paramAccounts, Type: registry.List, MinItems: 0, MaxItems: 100, Required: true,
				Doc:    "The segment's accounts at the start, each one business customer under contract; offers may add more, to 100 in all.",
				Fields: accountFields(true)},
		},
		Impl: contract{},
		Doc: registry.Doc{
			Summary: "Business customers under contract: each account has many users, who make the traffic, " +
				"and decides only at the end of its term whether to renew.",
			Teaches: "Contracts defer the bill: an account does not cancel during an outage; it decides months later, " +
				"at renewal, on how the whole term went and how it ended.",
			WhenToUse: "A segment of business accounts, each worth a yearly contract: name its activity and journey and list " +
				"its accounts; satisfaction is peak_end, billing contract_invoice, renewal logistic_renewal and signals delayed_signals (with the " +
				"kind's own defaults: tickets per user, no mentions, no refunds) unless set.",
			TypicalValues: "1 to 20 accounts; users 20 to 2,000; contract_value \"12000.00\" a year; term_months 12; " +
				"invoicing quarterly; payment_terms_days 30 to 60; utc_offset the customers' own.",
			PlayerSees: "Each account's label, users, contract value, term, invoicing, payment terms and status; for an active " +
				"account its renewal date and the account manager's outlook, for a lost one when it left and why.",
		},
	}
}

// accountFields are an account's fields, with started (a file account's)
// or without it (an account an offer adds, whose term starts at the next
// 00:00 UTC after the acceptance).
func accountFields(withStarted bool) registry.Spec {
	s := registry.Spec{
		{Name: "id", Type: registry.Identifier, Required: true, Doc: "The account's id, unique in its segment."},
		{Name: "label", Type: registry.Text, Required: true, Doc: "The customer's name, as the player reads it."},
		{Name: "users", Type: registry.Integer, Unit: "users", Min: "1", Max: "100000", Required: true,
			Doc: "The account's users, who make its traffic through the segment's journeys."},
		{Name: "contract_value", Type: registry.Money, Min: "0", Max: "10000000", Required: true,
			Doc: "What the account pays per year under its contract."},
		{Name: paramTermMonths, Type: registry.Integer, Unit: "months", Min: "1", Max: "36", Required: true,
			Doc: "The contract's term; the account decides whether to renew at its end."},
		{Name: paramStarted, Type: registry.Instant,
			Doc: "When the current term started, at or before the start; its renewal falls term_months later, after the start. " +
				"Required on an account of a segment active at the start, refused on one declared active: false, whose terms start at the next 00:00 UTC after its activation."},
		{Name: "invoicing", Type: registry.Enum, Values: []string{invoicingAnnual, invoicingQuarterly, invoicingMonthly}, Required: true,
			Doc: "How often the account is invoiced over its term."},
		{Name: "payment_terms_days", Type: registry.Integer, Unit: "days", Min: "0", Max: "120", Default: "30",
			Doc: "The days the account takes to pay an invoice."},
	}
	if !withStarted {
		s = slices.DeleteFunc(s, func(p registry.Param) bool { return p.Name == paramStarted })
	}
	return s
}
