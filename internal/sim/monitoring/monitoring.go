// Package monitoring holds the alert engine and the observables' list: the
// rules, the evaluation of their conditions, the list and its lookup. It is
// the gate that decides how each figure reaches the player (access.go),
// reads a figure through a Source and imports no subsystem.
package monitoring

import "fmt"

// Ref says which figure of a source an observable is: what the source's own
// numbering makes of Kind, Idx and At. monitoring never reads them.
// @spec-link [[specification_sim_monitoring_source]]
type Ref struct{ Kind, Idx, At int }

// Source answers for the figures of one subsystem. Read is the figure Ref
// names once ticks 0 … at−1 have run, no data when it has no value then. It
// is not told who reads: whether the player gets it is the figure's
// Access's.
// @spec-link [[specification_sim_monitoring_source]]
type Source interface {
	Read(r Ref, at int64) Value
}

// observable is one observable, where its value lives and how it reaches
// the player (access, nil when nothing grants it): seg is the segment whose
// business observable it is, −1 for any other: out of the player view while
// that segment is not active.
type observable struct {
	info   ObservableInfo
	src    Source
	ref    Ref
	seg    int
	access Access
}

// Monitoring is the observables and their lookup, the alert rules and their
// outbox.
// @spec-link [[module_alert_engine]]
type Monitoring struct {
	observables []observable
	byName      map[string]int // lookup only, never iterated
	// What the last tick and the last minute left for the omniscient
	// observables: outputs, not state.
	flowRan   bool // a tick has run since the game was built
	minuteRan bool // a minute has ended since the game was built

	rules  []alertRule // in the order they were set
	outbox []AlertChange

	// active tells whether segment i is active, handed once and never encoded.
	active func(seg int) bool
}

// Open hands monitoring the one thing it asks of what lies above it: whether
// a segment is active.
func (m *Monitoring) Open(active func(seg int) bool) {
	m.active = active
	m.byName = map[string]int{}
}

// Add appends an observable answered by src, in the list's fixed order, with
// the access by which it reaches the player: Own for the game's own, nil for
// one nothing grants (AddOfSegment).
func (m *Monitoring) Add(info ObservableInfo, src Source, ref Ref, access Access) {
	m.AddOfSegment(-1, info, src, ref, access)
}

// AddOfSegment appends the business observable of segment seg, −1 for none:
// out of the player view while that segment is not active. It refuses a name
// given twice, and a grant and an access that disagree: a granted figure
// without its access, a hidden one with an access, Own on any figure but the
// game's, another access on one of the game's. Each is a bug of the
// registration, so it panics and the game is not built.
// @spec-link [[specification_sim_figure_access]]
func (m *Monitoring) AddOfSegment(seg int, info ObservableInfo, src Source, ref Ref, access Access) {
	_, dup := m.byName[info.Name]
	_, own := access.(Own)
	switch {
	case dup:
		panic(fmt.Sprintf("monitoring: observable %q named twice", info.Name))
	case info.Grant != "" && access == nil:
		panic(fmt.Sprintf("monitoring: observable %q is granted by %s without its access", info.Name, info.Grant))
	case info.Grant == "" && access != nil:
		panic(fmt.Sprintf("monitoring: observable %q has an access and nothing grants it", info.Name))
	case (info.Grant == GrantGame) != own:
		panic(fmt.Sprintf("monitoring: observable %q is granted by %s with another's access", info.Name, info.Grant))
	}
	m.byName[info.Name] = len(m.observables)
	m.observables = append(m.observables, observable{info: info, src: src, ref: ref, seg: seg, access: access})
}

// FlowRan reports whether a tick has run since the game was built.
func (m *Monitoring) FlowRan() bool { return m.flowRan }

// SetFlowRan records that a tick has run (or, restoring, that it had).
func (m *Monitoring) SetFlowRan(v bool) { m.flowRan = v }

// MinuteRan reports whether a minute has ended since the game was built.
func (m *Monitoring) MinuteRan() bool { return m.minuteRan }

// SetMinuteRan records that a minute has ended (or, restoring, that it had).
func (m *Monitoring) SetMinuteRan(v bool) { m.minuteRan = v }
