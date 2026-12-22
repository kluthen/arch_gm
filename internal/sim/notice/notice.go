// Package notice holds the game's notice outbox and the notice's own types
// (specification_sim_notice_outbox): a notice's kind, severity and field
// pair, and the outbox that keeps emission order. It knows no kind's wording
// or fields: those stay with the subsystem that raises the kind. It imports
// the standard library only.
package notice

import "fmt"

// Kind is a notice's kind: the name of its registry entry.
type Kind string

// Severity is a notice's severity.
type Severity int

// The severities.
const (
	Info Severity = iota + 1
	Warning
	Critical
)

func (s Severity) String() string {
	switch s {
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Critical:
		return "critical"
	}
	return fmt.Sprintf("Severity(%d)", int(s))
}

// Field is one of a notice's fields: its name and its value as text in its
// canonical form (integers in decimal, money with at least two decimals,
// instants in RFC 3339 UTC).
// @spec-link [[entity_notice]]
type Field struct {
	Name  string
	Value string
}

// Notice is a player-visible, tick-stamped message (entity_notice). Notices
// are not game state: they are not encoded and change no hash.
// @spec-link [[entity_notice]]
type Notice struct {
	Tick     int64 // the tick being processed when it was emitted; 0 for game_started
	Kind     Kind
	Severity Severity
	Text     string // the sentence the player reads
	Fields   []Field
}

// Outbox is the notices emitted and not yet taken, in emission order. The
// zero value is an empty outbox.
// @spec-link [[specification_sim_notice_outbox]]
type Outbox struct {
	notices []Notice
}

// Notify emits a notice at tick t.
// @spec-link [[specification_sim_notice_outbox]]
func (o *Outbox) Notify(t int64, kind Kind, sev Severity, text string, fields ...Field) {
	o.notices = append(o.notices, Notice{Tick: t, Kind: kind, Severity: sev, Text: text, Fields: fields})
}

// Take returns the notices emitted since the last call, in emission order,
// and empties the outbox.
// @spec-link [[specification_sim_notice_outbox]]
// @spec-link [[entity_notice]]
func (o *Outbox) Take() []Notice {
	out := o.notices
	o.notices = nil
	return out
}

// Len is the number of notices waiting.
func (o *Outbox) Len() int { return len(o.notices) }

// Pending lists the notices waiting, in emission order, without emptying the
// outbox; the slice is valid until the next emission or Take.
func (o *Outbox) Pending() []Notice { return o.notices }
