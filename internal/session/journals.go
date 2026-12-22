package session

// @spec-link [[req_session_operations]]

import (
	"cmp"
	"slices"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/sim"
)

// Notices is a copy of the notices emitted at or after tick since, in
// emission order.
// @spec-link [[api_session]]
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
// @spec-link [[api_session]]
func (s *Session) Ledger(since int64) []ledger.Entry {
	out := s.g.LedgerEntries(since)
	if out == nil {
		out = []ledger.Entry{}
	}
	return out
}

// AlertLog is a copy of the alert changes that happened at or after tick
// since, in the order they happened.
// @spec-link [[api_session]]
func (s *Session) AlertLog(since int64) []sim.AlertChange {
	i, _ := slices.BinarySearchFunc(s.alertLog, since, func(c sim.AlertChange, t int64) int { return cmp.Compare(c.Tick, t) })
	return append([]sim.AlertChange{}, s.alertLog[i:]...)
}

// Each journal's entries are numbered by their index n in it, from 1, so
// a client re-reading a journal from a tick it partly holds drops the
// entries it has by n. The entries a read since a tick gives are the
// journal's last ones, numbered on from the first's n.

// NoticesFirst is the n of the first notice at or after tick since: one
// past the last notice's when there is none.
// @spec-link [[rule_journals_resume_exactly]]
func (s *Session) NoticesFirst(since int64) int {
	i, _ := slices.BinarySearchFunc(s.notices, since, func(n sim.Notice, t int64) int { return cmp.Compare(n.Tick, t) })
	return i + 1
}

// LedgerFirst is the n of the first ledger entry booked at or after tick
// since, from its place in the simulation's ledger journal.
// @spec-link [[rule_journals_resume_exactly]]
func (s *Session) LedgerFirst(since int64) int {
	return len(s.g.LedgerEntries(0)) - len(s.g.LedgerEntries(since)) + 1
}

// AlertLogFirst is the n of the first alert change at or after tick since.
// @spec-link [[rule_journals_resume_exactly]]
func (s *Session) AlertLogFirst(since int64) int {
	i, _ := slices.BinarySearchFunc(s.alertLog, since, func(c sim.AlertChange, t int64) int { return cmp.Compare(c.Tick, t) })
	return i + 1
}
