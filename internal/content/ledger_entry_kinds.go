package content

// @spec-link [[rule_ledger_append_only]]
// @spec-link [[rule_new_ledger_entry_kinds]]
// @spec-link [[module_content]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]

import "github.com/kluthen/arch_gm/internal/registry"

// ledgerEntryKind is a ledger entry kind (MS §11.8). It carries no
// behaviour: the ledger books it, naming it by a constant equal to its name.
type ledgerEntryKind struct{}

// ledgerEntryKindEntries are v0.1's ledger entry kinds, then those v0.3
// adds (MS v0.3 §9.5), then owned hardware's (MS v0.4 §13), then cloud
// object storage's, egress and couriers (MS v0.5 §20).
//
// @spec-link [[rule_cloud_storage_billing]]
// @spec-link [[rule_egress_charged]]
// @spec-link [[rule_removable_media_and_courier]]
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
		entry("hardware_purchase", "Negative, at the tick an order of parts is placed: the price times the count, paid in full, booked at once.",
			"Owned hardware is paid for up front: the money leaves the day it is ordered, not month by month.",
			"A line of the ledger for each order, the parts it bought."),
		entry("travel", "Negative, at the tick a trip to a site starts: the site's travel cost, booked at once.",
			"Going on site costs money as well as time: a trip is a decision, not a reflex.",
			"A line of the ledger for each trip, the site travelled to."),
		entry("remote_hands_fee", "Negative, at the tick a site's remote hands intervene: their cost per intervention, booked at once.",
			"Paying someone already on site is quick and costs a fee each time.",
			"A line of the ledger for each remote hands intervention, the site it was at."),
		entry("contractor_fee", "Negative, at the tick a contractor intervenes on a site: their cost per intervention, booked at once.",
			"A contractor can do what remote hands cannot, at a higher price.",
			"A line of the ledger for each contractor's intervention, the site it was at."),
		entry("service_fee", "Negative, one per internet line in use (none on a shared site, whose landlord's line the rent covers) then one per support contract on each 1st, for the month starting, after the recurring expenses; the start's month is not charged.",
			"Lines and support contracts are subscriptions: they cost every month, whether the part works that month or not.",
			"A line of the ledger for each internet line and support contract, the part or box it is for."),
		entry("storage", "Negative, one per cloud object storage box on each 1st, with the hosting: the month's mean stored size, "+
			"from the stored GB summed at each daily batch over the month's days, times the size's price_gb_month.",
			"Storage has a price that grows with what is kept: every copy kept in the cloud is paid for each month.",
			"A line of the ledger for each cloud object storage box, its mean GB-month and its price."),
		entry("egress", "Negative, as data leaves the cloud for a site: at $0.09 a GB after the calendar month's first "+
			"100 GB, booked when a transfer ends and at each month's start for what moved before it.",
			"Moving data out of the cloud costs money: a copy kept on a site, or a restore to one, pays for each GB.",
			"A line of the ledger for each transfer out of the cloud, the box it left, the GB moved and charged."),
		entry("courier", "Negative, when a courier sets off carrying a removable disk: the travel cost of the site it is carried to, "+
			"booked at once.",
			"An offline copy off the site has a price on every trip: the disk does not carry itself.",
			"A line of the ledger for each courier's trip, the site the disk is carried to."),
	}
}
