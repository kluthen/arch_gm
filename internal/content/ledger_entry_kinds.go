package content

// @spec-link [[rule_ledger_append_only]]
// @spec-link [[rule_new_ledger_entry_kinds]]
// @spec-link [[module_content]]

import "github.com/kluthen/arch_gm/internal/registry"

// ledgerEntryKind is a ledger entry kind (MS §11.8). It carries no
// behaviour: the ledger books it, naming it by a constant equal to its name.
type ledgerEntryKind struct{}

// ledgerEntryKindEntries are v0.1's ledger entry kinds, then those v0.3
// adds (MS v0.3 §9.5).
func ledgerEntryKindEntries() []registry.Entry[registry.LedgerEntryKind] {
	const (
		whenToUse = "The engine books it; a scenario never names it."
		values    = "None: it takes no parameter."
	)
	entry := func(name, summary, teaches, sees string) registry.Entry[registry.LedgerEntryKind] {
		return registry.Entry[registry.LedgerEntryKind]{
			Name: name, Params: registry.NoParams, Impl: ledgerEntryKind{},
			Doc: registry.Doc{Summary: summary, Teaches: teaches, WhenToUse: whenToUse, TypicalValues: values, PlayerSees: sees},
		}
	}
	return []registry.Entry[registry.LedgerEntryKind]{
		entry("subscription_revenue", "Positive, one per segment on each billing day: the customers present times the monthly price.",
			"Revenue is the customers who stayed: each one lost is a month's price missing from every bill after.",
			"A line of the ledger for each segment, zero when it has no customers."),
		entry("hosting_charge", "Negative, one per box on each billing day: the previous month's usage of its sizes.",
			"Hosting is paid for the time a size runs: a bigger size costs more from the moment it is chosen.",
			"A line of the ledger for each box, the hosting it used the month before."),
		entry("recurring_expense", "Negative, one per scenario expense line on each billing day, for the month starting.",
			"A business pays more than its hosting: fixed costs run whatever the service does.",
			"A line of the ledger for each recurring expense."),
		entry("invoice_payment", "Positive, the day an account's invoice is paid, at that day's batch.",
			"Money invoiced is not cash until it is paid: a large unpaid invoice can leave a profitable company short.",
			"A line of the ledger for each invoice paid, on the day it is paid."),
		entry("refund", "Negative, one per segment per minute when refund requests fall due: a month's price for each request, booked outside any batch at the first minute end at or after its due tick, with one refund_requested notice.",
			"Unhappy customers cost more than their lost subscription: some ask for their money back.",
			"A line of the ledger for each segment's refund requests of a minute, booked the minute they fall due."),
		entry("offer_payment", "Positive or negative, at the tick an offer is accepted: the offer's cash effect, booked at once.",
			"Some deals move cash the moment they are signed, a payment in or a cost out.",
			"A line of the ledger when an accepted offer pays or costs cash."),
	}
}
