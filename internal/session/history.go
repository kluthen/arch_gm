package session

// @spec-link [[req_session_operations]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// HistoryMinutes is how many minute samples a series keeps: 14 days.
const HistoryMinutes = 14 * 24 * 60

// Series is one observable's minute samples, oldest first.
type Series struct {
	Observable string
	Unit       sim.Unit
	Samples    []Sample
}

// Sample is one minute's sample. Time is the minute's start, so the minute
// it covers is [Time, Time + 1 minute) and History's [from, to) selects
// whole minutes; Value is the observable's value at the minute's end: a
// sensor's reading for that minute, a business figure's value then.
type Sample struct {
	Time  time.Time
	Value sim.Value
}

// histories holds the last HistoryMinutes samples of each observable the
// player view holds or may hold, in rings that share their minutes.
type histories struct {
	obs    []sim.ObservableInfo
	index  []int // each observable's index in the game's Observables
	start  time.Time
	ticks  []int64 // ring: each sample's minute's first tick
	values [][]sim.Value
	size   int // the samples a ring holds: HistoryMinutes
	head   int // the oldest sample's place in the ring
	n      int // the samples held
	last   int64
}

// newHistories prepares a series for each observable the player view holds
// or may hold, in the observables table's order: a segment's business
// observables included while it is not active, so that the list is fixed
// for the session (specification_segment_activation); start is the
// scenario's start, tick 0's instant.
// @spec-link [[specification_segment_activation]]
func newHistories(g *sim.Game, start time.Time) *histories {
	h := &histories{start: start, size: HistoryMinutes, last: -1}
	for i, o := range g.Observables() {
		if o.Grant == "" {
			continue
		}
		h.obs = append(h.obs, o)
		h.index = append(h.index, i)
		h.values = append(h.values, make([]sim.Value, 0, 64))
	}
	h.ticks = make([]int64, 0, 64)
	return h
}

// sample records each observable's value when the game is at the end of a
// minute it has not sampled yet: the game's tick a multiple of 60, the
// start lying on a whole minute.
// @spec-link [[api_session]]
func (h *histories) sample(g *sim.Game) {
	t := g.Tick()
	if t == 0 || t%60 != 0 || t == h.last {
		return
	}
	h.last = t
	if h.n < h.size {
		h.ticks = append(h.ticks, t-60)
		for k, i := range h.index {
			h.values[k] = append(h.values[k], viewValue(g, i))
		}
		h.n++
		return
	}
	h.ticks[h.head] = t - 60
	for k, i := range h.index {
		h.values[k][h.head] = viewValue(g, i)
	}
	h.head = (h.head + 1) % h.size
}

// viewValue is observable i's value as the player view holds it now: no
// data while it is outside the view, its segment not active.
// @spec-link [[specification_segment_activation]]
func viewValue(g *sim.Game, i int) sim.Value {
	if !g.InPlayerView(i) {
		return sim.Value{}
	}
	return g.Value(i)
}

// History is the series of an observable of the player view now, the
// samples whose minute starts in [from, to), in either view; any other
// observable is refused with unknown_observable.
// @spec-link [[api_session]]
// @spec-link [[rule_business_observables_history]]
func (s *Session) History(v view.View, observable string, from, to time.Time) (Series, error) {
	h := s.hist
	k := -1
	for i, o := range h.obs {
		if o.Name == observable && s.g.InPlayerView(h.index[i]) {
			k = i
		}
	}
	if k < 0 {
		return Series{}, &Error{Code: CodeUnknownObservable, Path: "observable",
			Message: fmt.Sprintf("%q is not an observable of the player view", observable)}
	}
	out := Series{Observable: observable, Unit: h.obs[k].Unit, Samples: []Sample{}}
	for j := range h.n {
		at := (h.head + j) % len(h.ticks)
		when := calendar.Instant(h.start, h.ticks[at])
		if when.Before(from) || !when.Before(to) {
			continue
		}
		out.Samples = append(out.Samples, Sample{Time: when, Value: h.values[k][at]})
	}
	return out, nil
}
