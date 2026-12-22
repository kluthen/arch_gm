package market

import (
	"math"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// ParamPush is the marketing push an objective judged over a push names, by
// its event's id.
const ParamPush = "push"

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
			named[o.Params[ParamPush].Text] = true
		}
	}
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if o, ok := ev.Params["objective"]; ok && o.Objective != nil {
			if p, ok := o.Objective.Params[ParamPush]; ok {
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

// buildLost lays out the counts of the pushes the objectives name, all
// at zero.
func (ps *pushes) buildLost() {
	for _, i := range pushNamed(ps.sc) {
		ps.lost = append(ps.lost, pushLost{event: i})
	}
}

// countLost adds a minute's prospects not won to its push's count, when
// an objective names the push.
// @spec-link [[specification_push_prospects_lost_count]]
func (ps *pushes) countLost(p *push, notWon float64) {
	if p.origin.kind != OriginEvent {
		return
	}
	for k := range ps.lost {
		if int64(ps.lost[k].event) == p.origin.index {
			ps.lost[k].notWon += notWon
		}
	}
}

// objectivePushes are the named pushes' counts as the objectives read them,
// rounded down.
// @spec-link [[rule_objective_push_prospects_lost_at_most]]
func (ps *pushes) objectivePushes() []registry.ObjectivePush {
	if len(ps.lost) == 0 {
		return nil
	}
	out := make([]registry.ObjectivePush, len(ps.lost))
	for k, c := range ps.lost {
		out[k] = registry.ObjectivePush{Event: ps.sc.Events[c.event].ID, NotWon: int64(math.Floor(c.notWon))}
	}
	return out
}

func (ps *pushes) encodeLost(e *encoder) {
	for _, c := range ps.lost {
		e.Float(c.notWon)
	}
}

func (ps *pushes) decodeLost(d *decoder) {
	for k := range ps.lost {
		c := &ps.lost[k]
		c.notWon = d.Float()
		if d.Err() == nil && (!(c.notWon >= 0) || math.IsInf(c.notWon, 1)) {
			d.Fail("push %s: %v prospects not won", ps.sc.Events[c.event].ID, c.notWon)
			return
		}
	}
}

// HasPushObjectives reports whether a scenario has an objective judged over a
// marketing push, which a section holds the counts of.
// @spec-link [[specification_push_prospects_lost_count]]
func HasPushObjectives(s *scenario.Scenario) bool { return len(pushNamed(s)) > 0 }
