package site

// The site hardware's facts (specs/versions/v0.5.2/master-spec.md §6.1): a
// command of the site hardware changes the equipment and records what
// happened, in order. The coordinator, in sim, takes the facts and hands each
// to its receiver by its fixed table; this file holds the vocabulary alone.
//

import "github.com/kluthen/arch_gm/internal/sim/notice"

// FactKind is the kind of a fact: what a command of the site hardware did
// that something above it must hear of.
// @spec-link [[specification_sim_site_api]]
type FactKind uint8

const (
	// FactNone is no fact.
	FactNone FactKind = iota
	// FactBoxChanged is a box's equipment changed, with whether the box was
	// down for want of a power supply and whether the player's own swap made
	// the change.
	FactBoxChanged
	// FactPowerBack is power back for a box, its site's cut ended.
	FactPowerBack
	// FactDataLost is an array's data lost, the array of the fact's box.
	FactDataLost
	// FactReinstallEnded is a reinstall of a box's array ended.
	FactReinstallEnded
	// FactNotice is a notice, for the outbox.
	FactNotice
	// FactArrived is the player arrived on a site, with the actions waiting
	// for it, each applied through the player's entry for its kind.
	FactArrived
	// FactFailure is a part's failure, to record for the validator.
	FactFailure
	// FactKinds is the number of kinds, the table's length.
	FactKinds
)

// Fact is one fact: its kind and the index it concerns, a box's (a part's
// for a failure), with what its kind carries.
// @spec-link [[specification_sim_site_facts]]
// @spec-link [[specification_sim_site_api]]
type Fact struct {
	Kind FactKind
	At   int
	// Unpowered and Swap qualify a box's change: the box was down for want
	// of a power supply; the player's own swap made the change.
	Unpowered, Swap bool
	// Notice is a notice's kind, severity, text and fields.
	Notice NoticeFact
	// Then are the actions waiting for the player's arrival, in acceptance
	// order.
	Then []ThenAction
}

// NoticeFact is a notice as a fact carries it to the outbox.
// @spec-link [[specification_sim_site_api]]
type NoticeFact struct {
	Kind   notice.Kind
	Sev    notice.Severity
	Text   string
	Fields []notice.Field
}

// noticeFactOf is the fact of a notice.
func noticeFactOf(kind notice.Kind, sev notice.Severity, text string, fields ...notice.Field) Fact {
	return Fact{Kind: FactNotice, Notice: NoticeFact{Kind: kind, Sev: sev, Text: text, Fields: fields}}
}

// factLog is the facts the commands recorded and the coordinator has not
// yet handed on, in the order they happened: one slice, reused, so a quiet
// tick allocates nothing. The front owns it; the inner types record through
// it.
type factLog struct{ facts []Fact }

// record appends facts, in order.
// @spec-link [[specification_sim_site_facts]]
func (l *factLog) record(f ...Fact) { l.facts = append(l.facts, f...) }

// Facts are the facts the commands recorded and the coordinator has not yet
// handed on, in the order they happened.
func (h *Hardware) Facts() []Fact {
	if h.log == nil {
		return nil
	}
	return h.log.facts
}

// Forget drops the facts from n on, handed on, the slice kept for reuse.
// @spec-link [[specification_sim_site_facts]]
func (h *Hardware) Forget(n int) { h.log.facts = h.log.facts[:n] }
