// Package ledger moves the game's money (MS §9): the append-only journal of
// cash entries, the usage meters per box and size, the billing calendar,
// the batch booked on each 1st and, with day-level cash, the daily batch
// (MS v0.3 §9.1), the unbilled hosting, and the cash checks after every
// batch and every entry booked outside one. It imports money and the
// standard library only: the simulation gives it the scenario's figures and
// the state it bills, queues each batch, and decides what a failed check
// does to the game.
package ledger

// @spec-link [[req_economy]]
// @spec-link [[req_cash_at_realistic_times]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

// Config is what the ledger takes from a checked scenario.
type Config struct {
	Start        time.Time    // the scenario's start, whole seconds
	StartingCash money.Amount // the balance at tick 0
	Overdraft    money.Amount // bankruptcy is a balance below minus this
	Boxes        []string     // the boxes' ids, in scenario order
	// Owned says, per box in Boxes' order, that it stands on a site: owned
	// hardware, never metered and never billed hosting. Nil for none.
	Owned          []bool
	SizePrices     map[string]money.Amount // each size's price per month, by size id
	CashObjectives []CashObjective         // the keep_cash_above objectives, in file order
}

// Ledger is a game's journal, meters and billing calendar.
// @spec-link [[module_ledger]]
type Ledger struct {
	start      int64 // the start instant, in Unix seconds
	overdraft  money.Amount
	sizePrices map[string]money.Amount
	objectives []CashObjective
	journal    *Journal
	meters     *Meters
}

// New makes a game's ledger, its balance the starting cash and its meters
// empty. It panics on a start with a fraction of a second, which a checked
// scenario never has.
// @spec-link [[module_ledger]]
func New(c Config) *Ledger {
	if c.Start.Nanosecond() != 0 {
		panic(fmt.Sprintf("ledger: start %s is not on a whole second", c.Start))
	}
	return &Ledger{
		start:      c.Start.Unix(),
		overdraft:  c.Overdraft,
		sizePrices: c.SizePrices,
		objectives: c.CashObjectives,
		journal:    NewJournal(c.StartingCash),
		meters:     newMeters(c.Boxes, c.Owned),
	}
}

// AddCashObjective adds a keep_cash_above objective an offer added: the
// cash checks test it from then on.
// @spec-link [[module_ledger]]
func (l *Ledger) AddCashObjective(o CashObjective) { l.objectives = append(l.objectives, o) }

// Journal is the game's journal of cash entries.
func (l *Ledger) Journal() *Journal { return l.journal }

// Meters are the game's usage meters, which the flow phase advances.
func (l *Ledger) Meters() *Meters { return l.meters }

// Balance is the current balance.
func (l *Ledger) Balance() money.Amount { return l.journal.Balance() }
