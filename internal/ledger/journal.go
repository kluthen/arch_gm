package ledger

// @spec-link [[rule_money_exact_micro_units]]

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/money"
)

// EntryKind is a ledger entry kind, equal to its registry name; the wire
// and the saves carry its text.
type EntryKind string

// The ledger entry kinds of v0.1 (MS §11.8) and those v0.3 adds (MS v0.3
// §9.5), named as the registry names them. The ledger imports no registry
// entry.
const (
	KindSubscriptionRevenue EntryKind = "subscription_revenue"
	KindHostingCharge       EntryKind = "hosting_charge"
	KindRecurringExpense    EntryKind = "recurring_expense"
	// @spec-link [[rule_new_ledger_entry_kinds]]
	KindInvoicePayment EntryKind = "invoice_payment" // +, the day an account's invoice is paid
	// @spec-link [[rule_new_ledger_entry_kinds]]
	KindRefund EntryKind = "refund" // −, when a refund request arrives
	// @spec-link [[rule_new_ledger_entry_kinds]]
	KindOfferPayment EntryKind = "offer_payment" // ±, at the tick an offer is accepted
)

// Entry is one cash entry of the journal (MS §9.2).
// @spec-link [[entity_ledger_entry]]
type Entry struct {
	Tick         int64        // the tick it was booked at
	Kind         EntryKind    // a ledger entry kind's registry name
	Subject      string       // the id of the segment, box, expense line or account it is for
	Description  string       // for people
	Amount       money.Amount // signed
	BalanceAfter money.Amount // the balance once it is booked
}

// Journal is the append-only journal of cash entries: no entry is changed
// or removed, and each entry's balance after is the previous balance plus
// its amount, the first counting from the starting cash.
// @spec-link [[rule_ledger_append_only]]
type Journal struct {
	startingCash money.Amount
	balance      money.Amount
	entries      []Entry
}

// NewJournal makes an empty journal whose balance is the starting cash.
func NewJournal(startingCash money.Amount) *Journal {
	return &Journal{startingCash: startingCash, balance: startingCash}
}

// Append books an entry, a zero amount like any other, and returns it.
// It panics if the balance would leave the int64 range, which the ranges
// of MS §9.1 keep far away.
// @spec-link [[entity_ledger_entry]]
// @spec-link [[rule_ledger_append_only]]
func (j *Journal) Append(tick int64, kind EntryKind, subject, description string, amount money.Amount) Entry {
	after := j.balance + amount
	if (amount > 0 && after < j.balance) || (amount < 0 && after > j.balance) {
		panic(fmt.Sprintf("ledger: balance %d plus %d overflows", j.balance, amount))
	}
	e := Entry{Tick: tick, Kind: kind, Subject: subject, Description: description, Amount: amount, BalanceAfter: after}
	j.entries = append(j.entries, e)
	j.balance = after
	return e
}

// StartingCash is the balance before the first entry.
func (j *Journal) StartingCash() money.Amount { return j.startingCash }

// Balance is the current balance: the starting cash plus every entry.
func (j *Journal) Balance() money.Amount { return j.balance }

// Len is the number of entries booked.
func (j *Journal) Len() int { return len(j.entries) }

// Entries returns a copy of the entries booked from index from on, in
// booking order.
func (j *Journal) Entries(from int) []Entry {
	return slices.Clone(j.entries[from:])
}
