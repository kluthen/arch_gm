package content

// @spec-link [[rule_contract_invoicing]]
// @spec-link [[rule_segment_traits_are_models]]
// @spec-link [[module_content]]

import "github.com/kluthen/arch_gm/internal/registry"

// modelContractInvoice is the contract kind's billing model; equal to
// scenario.BillingContractInvoice, which says a scenario has day-level
// cash.
const modelContractInvoice = "contract_invoice"

// contractInvoice is the billing model `contract_invoice` (MS v0.3 §9.3).
// It takes no parameter: each account's own fields (contract_value,
// term_months, invoicing, payment_terms_days) make its invoices, which the
// simulation issues and the ledger books.
type contractInvoice struct{}

func (contractInvoice) Trait() string { return registry.TraitBilling }

// Billing marks the model as a billing model.
func (contractInvoice) Billing() {}

func contractInvoiceEntry() registry.Entry[registry.TraitModel] {
	return registry.Entry[registry.TraitModel]{
		Name:   modelContractInvoice,
		Params: registry.NoParams,
		Impl:   contractInvoice{},
		Doc: registry.Doc{
			Summary: "Each account is invoiced at the start of each period of its term (annual, quarterly or monthly), " +
				"the last period taking the rest of the term's value, and pays each invoice payment_terms_days days " +
				"later, at that day's batch.",
			Teaches: "Contracts defer the cash: an invoice is owed, not cash, until it is paid weeks later, so a big " +
				"deal can leave a small company short of cash.",
			WhenToUse: "Taken by default by a contract segment, the only billing model it may have; it takes no " +
				"parameter, each account's fields set its invoices.",
			TypicalValues: "None: it takes no parameter. An account of \"12000.00\" a year invoiced quarterly at net 60 " +
				"issues four invoices of 3,000.00, each paid 60 days after its issue.",
			PlayerSees: "The receivables, each open invoice with its account, amount, issue and due dates; its payment " +
				"among the next 30 days once due within them; an invoice_payment line in the ledger and in the " +
				"billing notice of the day it is paid.",
		},
	}
}
