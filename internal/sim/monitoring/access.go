package monitoring

import "fmt"

// Answer is how a figure reaches the player, ordered from the worst to the
// best: where several tools read one figure, the greatest wins. The zero
// value shows nothing.
// @spec-link [[rule_figure_states]]
type Answer uint8

// The answers.
const (
	NotMonitored     Answer = iota // nothing reads it for the player
	NoReadingYet                   // covered, never read: setup, first minute
	Stopped                        // read before, not now; the cause is never given
	NothingToMeasure               // read, but the figure has no value: no request in the minute
	Arriving                       // the last minute was read: the value
)

var answerNames = map[Answer]string{
	NotMonitored: "not monitored", NoReadingYet: "no reading yet", Stopped: "stopped",
	NothingToMeasure: "nothing to measure", Arriving: "arriving",
}

func (a Answer) String() string {
	if n, ok := answerNames[a]; ok {
		return n
	}
	return fmt.Sprintf("Answer(%d)", int(a))
}

// Access says how one figure, named as its Source is, reaches the player
// once ticks 0 … at−1 have run. It gives an answer, never a value, and never
// NothingToMeasure: that one is the gate's, when the source it then reads
// has no value.
// @spec-link [[specification_sim_figure_access]]
type Access interface {
	Answer(r Ref, at int64) Answer
}

// Own is the access of the game's own figures: they always arrive. It holds
// no state, and a figure GrantGame grants can be registered with no other,
// so nothing closes it.
// @spec-link [[rule_observables_granted_by_sensors]]
type Own struct{}

// Answer is Arriving, always.
func (Own) Answer(Ref, int64) Answer { return Arriving }

// watchable reports whether something may grant observable i to the player
// now: it has a grant, and is not of a segment not active.
func (m *Monitoring) watchable(i int) bool {
	o := &m.observables[i]
	return o.info.Grant != "" && (o.seg < 0 || m.active(o.seg))
}

// InPlayerView reports whether observable i is in the player view once ticks
// 0 … at−1 have run: something monitors it, whether or not its value
// arrives.
// @spec-link [[specification_observable_names]]
// @spec-link [[rule_observables_granted_by_sensors]]
func (m *Monitoring) InPlayerView(i int, at int64) bool {
	_, how := m.Read(i, at)
	return how != NotMonitored
}

// Read is the player's read, the gate every figure passes to reach the
// player: observable i's value once ticks 0 … at−1 have run, and how it
// arrives. The value has data exactly when the answer is Arriving. A figure
// nothing may grant now is not monitored, without its access being asked;
// the source is read when the access says Arriving alone.
// @spec-link [[specification_sim_figure_access]]
func (m *Monitoring) Read(i int, at int64) (Value, Answer) {
	if !m.watchable(i) {
		return Value{}, NotMonitored
	}
	o := &m.observables[i]
	if how := o.access.Answer(o.ref, at); how != Arriving {
		return Value{}, how
	}
	v := o.src.Read(o.ref, at)
	if !v.Data {
		return Value{}, NothingToMeasure
	}
	return v, Arriving
}

// OmniscientRead is observable i's value once ticks 0 … at−1 have run,
// whether or not it reaches the player: the author's, the validator's and
// the scenario events' read.
// @spec-link [[specification_sim_figure_access]]
func (m *Monitoring) OmniscientRead(i int, at int64) Value {
	o := &m.observables[i]
	return o.src.Read(o.ref, at)
}
