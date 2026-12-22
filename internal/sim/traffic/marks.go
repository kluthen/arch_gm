package traffic

import (
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// The marks (MS v0.5.2 §7.1): which calls cannot reach their box and which
// classes read lost data, computed once, just before the run, when one of
// their inputs moved, and by traffic alone.

// marks is what the trees' classes are marked from: the site, nil when no
// call is checked for reach; the boxes' life, nil when no restoring box
// fails a call; each box's share of its data lost, as durability tells it;
// the revisions last marked at, and whether a layout or a lost share moved
// since.
type marks struct {
	site             *site.Hardware
	life             *boxlife.Boxlife
	lost             []float64
	siteRev, lifeRev uint64
	stale            bool
}

// MarkFrom sets what the marks read: the site s, nil when no call is
// checked for reach (a game without hardware); the boxes' life l, nil when
// no box can be restoring for the marks (neither hardware nor backups).
func (t *Traffic) MarkFrom(s *site.Hardware, l *boxlife.Boxlife) {
	t.marks.site, t.marks.life, t.marks.stale = s, l, true
}

// SetLost is durability telling the share of box b's data that is lost; the
// next run marks again when it moved.
// @spec-link [[specification_sim_flow_marks]]
func (t *Traffic) SetLost(b int, share float64) {
	if t.marks.lost[b] != share {
		t.marks.lost[b], t.marks.stale = share, true
	}
}

// mark marks every laid-out tree's classes, when the classes are new, a
// lost share moved, or the site's or the boxes' life's revision moved
// since the last marking: a call unreached when its box is restoring or
// its caller cannot reach it, a class's lost share its box's.
// @spec-link [[specification_sim_flow_marks]]
func (t *Traffic) mark() {
	m := &t.marks
	var siteRev, lifeRev uint64
	if m.site != nil {
		siteRev = m.site.Reach().Rev()
	}
	if m.life != nil {
		lifeRev = m.life.Rev()
	}
	if !m.stale && siteRev == m.siteRev && lifeRev == m.lifeRev {
		return
	}
	m.stale, m.siteRev, m.lifeRev = false, siteRev, lifeRev
	for _, g := range t.groups {
		for _, h := range g {
			if ts := &t.trees[h]; ts.out >= 0 && !ts.Unmarked {
				m.tree(ts, t.in.Journeys[ts.out].Path)
			}
		}
	}
}

// tree marks tree ts's classes cls.
func (m *marks) tree(ts *treeState, cls []flow.Class) {
	for k, st := range ts.Path {
		cls[k].Unreached = m.unreached(ts, st)
		cls[k].Lost = m.lost[st.Box]
	}
}

// unreached tells whether step st of tree ts fails before its box: the box
// is restoring, serving only the restore's classes; or its call, if it
// makes one, cannot reach the box.
func (m *marks) unreached(ts *treeState, st PathStep) bool {
	if m.life != nil && m.life.Restoring(st.Box) {
		return true
	}
	if m.site == nil || (st.Caller < 0 && ts.Inside) {
		return false
	}
	return !m.site.Reach().CallReaches(CallerBox(ts.Path, st), st.Box)
}
