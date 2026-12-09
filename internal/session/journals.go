package session

// @spec-link [[api_session]]
// @spec-link [[req_session_operations]]

import (
	"cmp"
	"slices"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/sim"
)

// Notices is a copy of the notices emitted at or after tick since, in
// emission order.
func (s *Session) Notices(since int64) []sim.Notice {
	i, _ := slices.BinarySearchFunc(s.notices, since, func(n sim.Notice, t int64) int { return cmp.Compare(n.Tick, t) })
	out := make([]sim.Notice, 0, len(s.notices)-i)
	for _, n := range s.notices[i:] {
		n.Fields = slices.Clone(n.Fields)
		out = append(out, n)
	}
	return out
}

// Ledger is a copy of the ledger's entries booked at or after tick since,
// in booking order: the journal is game state, read from the simulation.
func (s *Session) Ledger(since int64) []ledger.Entry {
	out := s.g.LedgerEntries(since)
	if out == nil {
		out = []ledger.Entry{}
	}
	return out
}

// AlertLog is a copy of the alert changes that happened at or after tick
// since, in the order they happened.
func (s *Session) AlertLog(since int64) []sim.AlertChange {
	i, _ := slices.BinarySearchFunc(s.alertLog, since, func(c sim.AlertChange, t int64) int { return cmp.Compare(c.Tick, t) })
	return append([]sim.AlertChange{}, s.alertLog[i:]...)
}
