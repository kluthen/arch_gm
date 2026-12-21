package sim

// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_customers_lost_at_most]]
// @spec-link [[rule_objective_account_renews]]
// @spec-link [[specification_push_prospects_lost_count]]

import (
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/market"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The parameters a renewal objective names its account by.
const (
	paramSegment = "segment"
	paramAccount = "account"
)

// decided reports whether the renewal objective's renewal was decided at
// this tick.
func (g *Game) decided(o *objective) bool {
	return g.marketView.Accounts().DecidedAt(o.seg, o.acc)
}

// sinceStep takes, before tick t runs, the count of each pending counting
// objective whose period starts at t, after the start.
func (g *Game) sinceStep(t int64) {
	var in *registry.ObjectiveInputs
	for i := range g.objectives {
		o := &g.objectives[i]
		if o.counter == nil || o.mode != registry.ModeDuring || o.first != t || t == 0 || o.status != ObjectivePending {
			continue
		}
		if in == nil {
			in = g.objectiveInputs(false)
		}
		o.since = o.counter.Count(*in, o.params)
	}
}

// counting reports whether the objective keeps a count taken at its
// period's start: a counting kind's period starting after the start.
func counting(o *objective) bool {
	return o.counter != nil && o.mode == registry.ModeDuring && o.first > 0
}

// sinceSection is the counts the counting objectives took at their
// period's start (specification_objective_mode), in index order: present
// when the scenario has an objective of a counting kind (its Counts, read
// from the registry at load) whose period starts after the start.
var sinceSection = &optionalSection{
	name: "objective counts",
	present: func(s *scenario.Scenario) bool {
		for _, o := range s.Objectives {
			if o.Counts && o.Mode.Mode == registry.ModeDuring && o.Mode.From.After(s.Start) {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.sc.Objectives {
			if o := &g.objectives[i]; counting(o) {
				e.Int(o.since)
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.sc.Objectives {
			if o := &g.objectives[i]; counting(o) {
				o.since = d.Int()
				if o.since < 0 {
					d.Fail("objective %d: a count of %d", i, o.since)
				}
			}
		}
	},
}

// buildPushLost lays out the counts of the pushes the objectives name, all
// at zero, and each push objective's period, once the events have their
// ticks.
func (g *Game) buildPushLost() {
	g.market.BuildLost()
	for i := range g.objectives {
		if o := &g.objectives[i]; o.mode == registry.ModePush {
			g.pushPeriod(o)
		}
	}
}

// pushPeriod sets an objective judged over a push to its push's ticks: from
// the event's tick to the minute's end that converts its last arrivals.
func (g *Game) pushPeriod(o *objective) {
	start, end := g.pushSpan(o.push)
	o.first = start
	o.last = (end+secondsPerMinute-1)/secondsPerMinute*secondsPerMinute - 1
}

// pushSpan is the ticks of event i's push: its start, the event's tick,
// and its end, the tick after its last arrival.
func (g *Game) pushSpan(i int) (start, end int64) {
	e := &g.events[i]
	return e.tick, e.tick + clk.Seconds(e.push.Duration)
}

// eventIndex is the index of the event with the id, in file order.
func (g *Game) eventIndex(id string) (int, bool) {
	for i := range g.sc.Events {
		if g.sc.Events[i].ID == id {
			return i, true
		}
	}
	return 0, false
}

// PushPeriod is what an objective judged over a push tells of its push: its
// start and end instants (the end being when its last prospects arrive),
// and whether the player knows them, the push having been announced. ok is
// false for an objective of another mode.
type PushPeriod struct {
	Start, End time.Time
	Announced  bool
}

// ObjectivePush is objective i's push period, ok false when the objective
// is not judged over a push.
func (g *Game) ObjectivePush(i int) (PushPeriod, bool) {
	if i < 0 || i >= len(g.objectives) || g.objectives[i].mode != registry.ModePush {
		return PushPeriod{}, false
	}
	n := g.objectives[i].push
	start, end := g.pushSpan(n)
	e := &g.events[n]
	announced := false
	switch e.push.Announce {
	case registry.AnnounceAhead:
		announced = e.outcome != EventLeftOut && g.tick > market.AnnounceTick(e.tick, e.push.Ahead)
	case registry.AnnounceAtStart:
		announced = e.outcome != EventLeftOut && e.outcome != EventNotFired
	}
	return PushPeriod{Start: g.clock.Instant(start), End: g.clock.Instant(end), Announced: announced}, true
}

// encodeAddedObjectives writes the objectives the accepted offers added:
// each status, and a counting one's count at its period's start.
func (g *Game) encodeAddedObjectives(e *encoder) {
	for i := len(g.sc.Objectives); i < len(g.objectives); i++ {
		o := &g.objectives[i]
		e.Byte(uint8(o.status))
		if counting(o) {
			e.Int(o.since)
		}
	}
}

// decodeAddedObjectives reads the objectives the accepted offers added,
// once the offers' effects are derived.
func (g *Game) decodeAddedObjectives(d *decoder) {
	for i := len(g.sc.Objectives); i < len(g.objectives); i++ {
		o := &g.objectives[i]
		o.status = ObjectiveStatus(d.Enum(uint8(ObjectiveUnresolved)+1, "objective status"))
		if counting(o) {
			if o.since = d.Int(); d.Err() == nil && o.since < 0 {
				d.Fail("objective %d: a count of %d", i, o.since)
			}
		}
	}
}
