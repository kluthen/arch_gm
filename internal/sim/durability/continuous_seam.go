package durability

// The continuous policies' logs' read and force methods (MS v0.5.2 §12): what
// the tests ask of the logs and the states they set by hand, never their
// fields. The forces are a test seam (spec D611): each is a plain write that
// only test files call, held by TestNoGameCodeCallsAForce.
//

import "slices"

// LogDayRec is the KB shipped on one UTC day.
type LogDayRec struct {
	Day int64
	KB  float64
}

// ShipRec is a continuous policy's log as its records keep it.
// @spec-link [[specification_durability_api]]
type ShipRec struct {
	Policy  string
	Since   int64
	Waiting []float64
	Head    int64
	Shipped int64
	Stopped bool
	Log     []LogDayRec
	Broken  [][2]int64
	Blocked bool
}

func shipRec(s shipState) ShipRec {
	r := ShipRec{Policy: s.policy, Since: s.since, Waiting: slices.Clone(s.waiting), Head: s.head, Shipped: s.shipped,
		Stopped: s.stopped, Broken: slices.Clone(s.broken), Blocked: s.blocked}
	for _, d := range s.log {
		r.Log = append(r.Log, LogDayRec{Day: d.day, KB: d.kb})
	}
	return r
}

func (r ShipRec) state() shipState {
	s := shipState{policy: r.Policy, since: r.Since, waiting: r.Waiting, head: r.Head, shipped: r.Shipped, stopped: r.Stopped,
		broken: r.Broken, blocked: r.Blocked}
	for _, d := range r.Log {
		s.log = append(s.log, logDay{day: d.Day, kb: d.KB})
	}
	return s
}

// Recs are the logs, in the policies' order.
// @spec-link [[specification_durability_api]]
func (ss *shipping) Recs() []ShipRec {
	out := make([]ShipRec, len(*ss.list))
	for k, s := range *ss.list {
		out[k] = shipRec(s)
	}
	return out
}

// Index is the index of policy id's log, −1 for none.
func (ss *shipping) Index(id string) int { return ss.list.index(id) }

// Count is the number of logs.
func (ss *shipping) Count() int { return len(*ss.list) }

// ForceEdit has edit change log k's record.
// @spec-link [[specification_durability_api]]
func (ss *shipping) ForceEdit(k int, edit func(*ShipRec)) {
	r := shipRec((*ss.list)[k])
	edit(&r)
	(*ss.list)[k] = r.state()
}

// LogGB is the GB of log the policy keeps at its target.
func (r ShipRec) LogGB() float64 {
	s := r.state()
	return s.logGB()
}

// WaitingKB is the KB of the closed segments still waiting, summed in order.
func (r ShipRec) WaitingKB() float64 {
	s := r.state()
	return s.waitingKB()
}
