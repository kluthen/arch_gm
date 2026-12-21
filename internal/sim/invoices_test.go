package sim

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// oneAccount is a contract scenario of one account, given as its list
// item's fields after its id and label.
func oneAccount(fields string) contractSpec {
	s := contractDefaults()
	s.accounts = `        - {id: elm, label: "Elm Partners", users: 120, ` + fields + `}
`
	return s
}

// invoicePayments is the invoice_payment entries booked so far.
func invoicePayments(g *Game) []ledger.Entry {
	var out []ledger.Entry
	for _, e := range g.books.Ledger().Journal().Entries(0) {
		if e.Kind == ledger.KindInvoicePayment {
			out = append(out, e)
		}
	}
	return out
}

// At the start, the invoices of each account's current term issued at or
// before it count as issued; those paid strictly after it are the
// receivables, in issue order. Acme's term from 1 June 2026, quarterly at
// net 60, has issued three of its four invoices, and the third, of
// 1 December, is due on 30 January; Brill's one-month term from
// 20 December has issued its one invoice, due on 19 January. Each is paid
// at its day's batch; the contract step issues Acme's fourth on 1 March.
//
// @test-link [[rule_contract_invoicing]]
// @test-link [[specification_contract_invoices_state]]
func TestReceivablesAtStartAndTheirPayments(t *testing.T) {
	s := contractDefaults()
	s.end = "2027-03-02T00:00:00Z"
	_, g := loadContract(t, s)
	acme, brill := market.SeamOf(&g.market).Account(0, 0), market.SeamOf(&g.market).Account(0, 1)
	if acme.Invoices() != 3 || brill.Invoices() != 1 {
		t.Fatalf("invoices issued at the start: acme %d, brill %d; want 3 and 1", acme.Invoices(), brill.Invoices())
	}
	type rec struct {
		account     string
		amount      money.Amount
		issued, due string
	}
	receivables := func() []rec {
		var out []rec
		for _, r := range g.Receivables() {
			if r.Segment != "firms" {
				t.Errorf("receivable of segment %s", r.Segment)
			}
			out = append(out, rec{r.Account, r.Amount, r.Issued.Format(time.DateOnly), r.Due.Format(time.DateOnly)})
		}
		return out
	}
	want := []rec{
		{"acme", 3000 * money.MicrosPerUnit, "2026-12-01", "2027-01-30"},
		{"brill", 416_670_833, "2026-12-20", "2027-01-19"},
	}
	if got := receivables(); !slices.Equal(got, want) {
		t.Fatalf("receivables at the start %+v, want %+v", got, want)
	}

	jan19 := tickOf(t, g, "2027-01-19T00:00:00Z")
	runTo(t, g, jan19)
	if p := invoicePayments(g); len(p) != 0 {
		t.Fatalf("paid before its day: %+v", p)
	}
	step(t, g, 1)
	if p := invoicePayments(g); len(p) != 1 || p[0].Tick != jan19 || p[0].Subject != "brill" || p[0].Amount != 416_670_833 ||
		p[0].Description != "Brill LLP, invoice of 2026-12-20" {
		t.Fatalf("payments at 19 January: %+v", p)
	}
	// Brill renews on 20 January, served well: its new term's first
	// invoice is issued then, due 30 days later.
	runTo(t, g, tickOf(t, g, "2027-01-20T00:00:00Z")+1)
	if brill.Renewals() != 1 || !brill.Active() || brill.Invoices() != 1 {
		t.Fatalf("brill after its renewal: %d renewals, lost %v, %d invoices", brill.Renewals(), brill.Lost(), brill.Invoices())
	}
	want = []rec{want[0], {"brill", 416_670_833, "2027-01-20", "2027-02-19"}}
	if got := receivables(); !slices.Equal(got, want) {
		t.Fatalf("receivables after brill's renewal %+v, want %+v", got, want)
	}

	runTo(t, g, tickOf(t, g, "2027-01-30T00:00:00Z")+1)
	if p := invoicePayments(g); len(p) != 2 || p[1].Subject != "acme" || p[1].Amount != 3000*money.MicrosPerUnit {
		t.Fatalf("payments by 30 January: %+v", p)
	}
	mar1 := tickOf(t, g, "2027-03-01T00:00:00Z")
	runTo(t, g, mar1)
	if acme.Invoices() != 3 {
		t.Fatalf("acme's fourth invoice issued before 1 March: %d", acme.Invoices())
	}
	step(t, g, 1)
	if acme.Invoices() != 4 {
		t.Fatalf("acme's fourth invoice not issued on 1 March: %d", acme.Invoices())
	}
	if got := receivables(); len(got) == 0 || got[len(got)-1] != (rec{"acme", 3000 * money.MicrosPerUnit, "2027-03-01", "2027-04-30"}) {
		t.Errorf("receivables on 1 March %+v", got)
	}
}

// A renewal invoice at net 0 is paid the same day: the contract step
// renews the account and issues its new term's first invoice before the
// day's batch, which pays it.
//
// @test-link [[rule_contract_invoicing]]
// @test-link [[specification_contract_renewal_step]]
// @test-link [[specification_daily_batch_queue_entry]]
func TestNetZeroRenewalInvoicePaidTheSameDay(t *testing.T) {
	_, g := loadContract(t, oneAccount(`contract_value: "12000.00", term_months: 1,
           started: "2026-12-05T00:00:00Z", invoicing: monthly, payment_terms_days: 0`))
	if len(g.books.Invoices().List()) != 0 {
		t.Fatalf("a net-0 invoice issued before the start is a receivable: %+v", g.books.Invoices().List())
	}
	renewal := tickOf(t, g, "2027-01-05T00:00:00Z")
	runTo(t, g, renewal)
	g.TakeNotices()
	step(t, g, 1)
	elm := market.SeamOf(&g.market).Account(0, 0)
	if elm.Renewals() != 1 || !elm.Active() {
		t.Fatalf("elm: %d renewals, lost %v; want renewed", elm.Renewals(), elm.Lost())
	}
	p := invoicePayments(g)
	if len(p) != 1 || p[0].Tick != renewal || p[0].Amount != 1000*money.MicrosPerUnit || p[0].Description != "Elm Partners, invoice of 2027-01-05" {
		t.Fatalf("payments %+v, want 1,000.00 on the renewal's day", p)
	}
	if len(g.books.Invoices().List()) != 0 {
		t.Errorf("left open: %+v", g.books.Invoices().List())
	}
	billing := takeNotices(g, NoticeBilling)
	if len(billing) != 1 || fieldsOf(billing[0])["invoice_payments"] != registry.MoneyText(1000*money.MicrosPerUnit) {
		t.Errorf("billing notices %+v", billing)
	}
}

// A net-60 quarterly account whose term starts with the game has its first
// invoice issued at the start and paid 60 days later, at that day's batch.
//
// @test-link [[rule_contract_invoicing]]
// @test-link [[specification_contract_invoices_state]]
func TestNet60QuarterlyFirstPayment(t *testing.T) {
	s := oneAccount(`contract_value: "12000.00", term_months: 12,
           started: "2027-01-04T00:00:00Z", invoicing: quarterly, payment_terms_days: 60`)
	s.end = "2027-03-10T00:00:00Z"
	_, g := loadContract(t, s)
	elm := market.SeamOf(&g.market).Account(0, 0)
	if elm.Invoices() != 1 || len(g.books.Invoices().List()) != 1 {
		t.Fatalf("at the start: %d invoices issued, open %+v", elm.Invoices(), g.books.Invoices().List())
	}
	due := int64(60 * secondsPerDay)
	runTo(t, g, due)
	if p := invoicePayments(g); len(p) != 0 {
		t.Fatalf("paid before 60 days: %+v", p)
	}
	step(t, g, 1)
	if p := invoicePayments(g); len(p) != 1 || p[0].Tick != due || p[0].Amount != 3000*money.MicrosPerUnit {
		t.Fatalf("payments %+v, want 3,000.00 at tick %d (2027-03-05)", p, due)
	}
}

// An account that does not renew still pays what it was invoiced: its
// Open invoice stays in the list after it is lost and is paid on its day.
//
// @test-link [[rule_contract_invoicing]]
// @test-link [[specification_contract_invoices_state]]
func TestLostAccountStillPays(t *testing.T) {
	s := renewing("elm", "400", "")
	s.accounts = strings.Replace(s.accounts, "invoicing: monthly", "invoicing: monthly, payment_terms_days: 60", 1)
	_, g := loadContract(t, s)
	runTo(t, g, 86400+1)
	elm := market.SeamOf(&g.market).Account(0, 0)
	if !elm.Lost() {
		t.Fatal("elm renewed, served badly")
	}
	if r := g.Receivables(); len(r) != 1 || r[0].Account != "elm" || r[0].Due.Format(time.DateOnly) != "2027-02-03" {
		t.Fatalf("receivables of the lost account %+v", r)
	}
	feb3 := tickOf(t, g, "2027-02-03T00:00:00Z")
	runTo(t, g, feb3+1)
	if p := invoicePayments(g); len(p) != 1 || p[0].Tick != feb3 || p[0].Amount != 1000*money.MicrosPerUnit {
		t.Fatalf("payments %+v", p)
	}
	if len(g.Receivables()) != 0 {
		t.Errorf("left open: %+v", g.Receivables())
	}
}

// The open invoices are an optional section after the accounts': a state
// with them restores to one that encodes alike and lists the same
// receivables and upcoming rows; the decoder refuses an invoice out of
// range or out of order and an account whose issued count is not its
// term's. The upcoming rows are no part of the state: computing them
// changes no hash.
//
// @test-link [[specification_contract_invoices_state]]
// @test-link [[rule_cash_timing_in_view]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestInvoicesRestore(t *testing.T) {
	if i := slices.Index(optionalSections, invoicesSection); i <= slices.Index(optionalSections, accountsSection) {
		t.Errorf("the open invoices' section at %d, before the accounts' at %d", i, slices.Index(optionalSections, accountsSection))
	}
	sc, g := loadContract(t, contractDefaults())
	runTo(t, g, tickOf(t, g, "2027-01-20T00:00:00Z")+3600)
	hash := g.Hash()
	upcoming := g.Upcoming()
	if g.Hash() != hash {
		t.Fatal("computing the upcoming rows changed the hash")
	}
	state, outputs := g.Encode(), g.EncodeOutputs()
	r, err := Restore(sc, g.set, state, outputs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) {
		t.Fatal("the restored state encodes differently")
	}
	if !slices.Equal(r.Receivables(), g.Receivables()) || !slices.Equal(r.Upcoming(), upcoming) {
		t.Errorf("restored receivables %+v and upcoming %+v", r.Receivables(), r.Upcoming())
	}

	open := slices.Clone(g.books.Invoices().List())
	if len(open) != 2 {
		t.Fatalf("open invoices %+v, want acme's and brill's", open)
	}
	for _, c := range []struct {
		what   string
		change func()
	}{
		{"a due instant off its payment terms", func() { g.books.Invoices().List()[0].Due++ }},
		{"an amount below 0", func() { g.books.Invoices().List()[0].Amount = -1 }},
		{"no such account", func() { g.books.Invoices().List()[1].Account = 7 }},
		{"no such segment", func() { g.books.Invoices().List()[1].Segment = 1 }},
		{"out of order", func() { g.books.Invoices().Set([]ledger.Invoice{open[1], open[0]}) }},
		{"an issue not yet reached", func() {
			l := g.books.Invoices().List()
			l[1].Issued, l[1].Due = g.tick, g.tick+30*secondsPerDay
		}},
		{"a paying batch past", func() {
			l := g.books.Invoices().List()
			l[0].Issued, l[0].Due = l[0].Issued-30*secondsPerDay, l[0].Due-30*secondsPerDay
		}},
		{"an issued count off the term's", func() { a := market.SeamOf(&g.market).Account(0, 0); a.ForceInvoices(a.Invoices() - 1) }},
	} {
		g.books.Invoices().Set(slices.Clone(open))
		acme := market.SeamOf(&g.market).Account(0, 0)
		issued := acme.Invoices()
		c.change()
		if _, err := Restore(sc, g.set, g.Encode(), outputs); err == nil {
			t.Errorf("%s: restored", c.what)
		}
		acme.ForceInvoices(issued)
	}
}

// The upcoming rows at the start: Brill's invoice on 19 January and
// Acme's on 30 January, both open; the tools on 1 February. Acme's fourth
// invoice, not yet issued, is paid past the window; Brill's next term,
// whose renewal is not known, has none.
//
// @test-link [[rule_cash_timing_in_view]]
// @test-link [[specification_contract_invoices_state]]
func TestUpcomingFromTheState(t *testing.T) {
	_, g := loadContract(t, contractDefaults())
	var got []string
	for _, u := range g.Upcoming() {
		got = append(got, g.clock.Instant(u.Tick).Format(time.DateOnly)+" "+string(u.Kind)+" "+u.Subject+" "+u.Label+" "+u.Amount.Display())
	}
	want := []string{
		"2027-01-19 invoice_payment brill Brill LLP 416.67",
		"2027-01-30 invoice_payment acme Acme & Co 3000.00",
		"2027-02-01 recurring_expense tools Tools -40.00",
	}
	if !slices.Equal(got, want) {
		t.Errorf("upcoming at the start:\n%v\nwant\n%v", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
