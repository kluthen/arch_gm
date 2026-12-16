package sim

// @spec-link [[specification_push_prospects_lost_count]]
// @spec-link [[rule_objective_push_prospects_lost_at_most]]

import (
	"math"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// paramPush is the marketing push an objective judged over a push names, by
// its event's id.
const paramPush = "push"

// pushLost is a push's prospects not won, for a marketing_push event an
// objective judged over a push names: the running sum over its minutes of
// arrivals × conversion × (1 − q). State.
type pushLost struct {
	event  int // the event's index in file order
	notWon float64
}

// pushNamed are the marketing_push events the scenario's objectives judged
// over a push name, its own and those its offers may add, by index in file
// order, each once.
func pushNamed(s *scenario.Scenario) []int {
	named := map[string]bool{}
	for _, o := range s.Objectives {
		if o.Mode.Mode == registry.ModePush {
			named[o.Params[paramPush].Text] = true
		}
	}
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if o, ok := ev.Params["objective"]; ok && o.Objective != nil {
			if p, ok := o.Objective.Params[paramPush]; ok {
				named[p.Text] = true
			}
		}
	})
	var out []int
	for i, e := range s.Events {
		if named[e.ID] {
			out = append(out, i)
		}
	}
	return out
}

// buildPushLost lays out the counts of the pushes the objectives name, all
// at zero, and each push objective's period, once the events have their
// ticks.
func (g *Game) buildPushLost() {
	g.market.buildPushLost()
	for i := range g.objectives {
		if o := &g.objectives[i]; o.mode == registry.ModePush {
			g.pushPeriod(o)
		}
	}
}

// buildPushLost lays out the counts of the pushes the objectives name, all
// at zero.
func (m *market) buildPushLost() {
	for _, i := range pushNamed(m.sc) {
		m.pushLost = append(m.pushLost, pushLost{event: i})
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

// countPushLost adds a minute's prospects not won to its push's count, when
// an objective names the push.
func (m *market) countPushLost(p *push, notWon float64) {
	if p.origin.kind != originEvent {
		return
	}
	for k := range m.pushLost {
		if int64(m.pushLost[k].event) == p.origin.index {
			m.pushLost[k].notWon += notWon
		}
	}
}

// objectivePushes are the named pushes' counts as the objectives read them,
// rounded down.
func (m *market) objectivePushes() []registry.ObjectivePush {
	if len(m.pushLost) == 0 {
		return nil
	}
	out := make([]registry.ObjectivePush, len(m.pushLost))
	for k, c := range m.pushLost {
		out[k] = registry.ObjectivePush{Event: m.sc.Events[c.event].ID, NotWon: int64(math.Floor(c.notWon))}
	}
	return out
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
		announced = e.outcome != EventLeftOut && g.tick > announceTick(e.tick, e.push.Ahead)
	case registry.AnnounceAtStart:
		announced = e.outcome != EventLeftOut && e.outcome != EventNotFired
	}
	return PushPeriod{Start: g.clock.Instant(start), End: g.clock.Instant(end), Announced: announced}, true
}

// pushLostSection is the named pushes' counts (specification_push_prospects_lost_count):
// each named push's prospects not won, in event file order; present when
// the scenario has an objective judged over a push, its own or one its
// offers may add.
var pushLostSection = &optionalSection{
	name:    "push_prospects_lost",
	present: func(s *scenario.Scenario) bool { return len(pushNamed(s)) > 0 },
	encode:  func(g *Game, e *encoder) { g.market.encodePushLost(e) },
	decode:  func(g *Game, d *decoder) { g.market.decodePushLost(d) },
}

func (m *market) encodePushLost(e *encoder) {
	for _, c := range m.pushLost {
		e.Float(c.notWon)
	}
}

func (m *market) decodePushLost(d *decoder) {
	for k := range m.pushLost {
		c := &m.pushLost[k]
		c.notWon = d.Float()
		if d.Err() == nil && (!(c.notWon >= 0) || math.IsInf(c.notWon, 1)) {
			d.Fail("push %s: %v prospects not won", m.sc.Events[c.event].ID, c.notWon)
			return
		}
	}
}
