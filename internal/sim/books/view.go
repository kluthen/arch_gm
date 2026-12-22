package books

import (
	"cmp"
	"slices"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
)

// View is the books' read-only view: it holds no state and changes none.
// @spec-link [[specification_sim_package_views]]
type View struct{ b *Books }

// ViewOf gives the books' view.
// @spec-link [[specification_sim_package_views]]
func ViewOf(b *Books) View { return View{b} }

// Balance is the company's cash.
func (v View) Balance() money.Amount { return v.b.Ledger().Balance() }

// LedgerEntries is a copy of the ledger journal's entries booked at or after
// tick since, in booking order: the session's ledger journal, which is game
// state and so is read here rather than kept beside the game.
// @spec-link [[api_game_reads]]
func (v View) LedgerEntries(since int64) []ledger.Entry {
	entries := v.b.Ledger().Journal().Entries(0)
	// the first entry booked at or after since: the journal is in tick order
	i, _ := slices.BinarySearchFunc(entries, since, func(e ledger.Entry, t int64) int { return cmp.Compare(e.Tick, t) })
	return slices.Clip(entries[i:])
}

// CashChecked reports whether the last tick run ran its cash checks: its
// batch booked entries, or an entry was booked outside a batch in it. The
// cash objectives are judged after such a tick (MS v0.3 §9.1). It is false
// before a tick has run in this process: what the cash checks found is not
// game state.
// @spec-link [[api_game_reads]]
func (v View) CashChecked() bool { return v.b.Cash().Checked }

// NextCashBatch is the tick the next cash batch is due at: the daily batch
// with day-level cash, else the month's billing.
// @spec-link [[api_game_reads]]
func (v View) NextCashBatch() int64 { return v.b.NextCashBatch() }
