package sim

// @spec-link [[rule_cash_timing_in_view]]
// @spec-link [[specification_contract_invoices_state]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]

import "github.com/kluthen/arch_gm/internal/ledger"

// Upcoming is the cash movements due in the next 30 days that the company
// knows of (MS v0.3 §9.6), computed from the state as the game is at, never
// stored nor hashed: the active segments' subscription revenue (an
// estimate), the open invoices' payments and those of the current terms'
// invoices not yet issued (never a next term's, whose renewal is not
// known), the recurring expenses and payroll, the service fees of the
// lines in use and the support contracts, and the next 1st's hosting (an
// estimate).
func (g *Game) Upcoming() []ledger.Upcoming {
	c := ledger.Coming{At: g.tick, DayCash: g.books.DayCash(), Expenses: g.books.Expenses(), Payroll: g.books.Payroll(), Fees: g.comingFees(true)}
	for _, b := range g.sc.Architecture.Boxes {
		c.BoxLabels = append(c.BoxLabels, b.Label)
	}
	var unissued ledger.Open
	for i := range g.market.segments {
		s := &g.market.segments[i]
		if !s.active {
			continue
		}
		label := g.sc.Customers.Segments[i].Label
		switch {
		case s.groups != nil:
			c.Anniversary = append(c.Anniversary, ledger.ComingGroups{ID: s.ID, Label: label, Groups: s.groups, Price: s.plan.Price})
		case s.contract != nil:
			for k := range s.contract.accounts {
				a := &s.contract.accounts[k]
				if a.status != accountActive {
					continue
				}
				for n := a.invoices; n < g.market.term(a).Invoices(); n++ {
					unissued.Add(g.market.invoice(i, k, a, n))
				}
			}
		default:
			c.Monthly = append(c.Monthly, ledger.ComingSegment{ID: s.ID, Label: label, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth})
		}
	}
	for _, list := range [][]ledger.Invoice{g.books.Invoices().List(), unissued.List()} {
		for _, inv := range list {
			p := g.market.paid(inv)
			c.Invoices = append(c.Invoices, ledger.ComingInvoice{Account: p.Account, Label: p.Label, Amount: inv.Amount, Due: inv.Due})
		}
	}
	return g.books.Ledger().Upcoming(c)
}
