package monitoring

import "github.com/kluthen/arch_gm/internal/sim/codec"

// Encode writes the alerts section: the rules in the order they were set,
// each as its id, its condition as set and its alert's state.
// @spec-link [[specification_state_encoding]]
func (m *Monitoring) Encode(e *codec.Encoder) {
	e.Int(int64(len(m.rules)))
	for i := range m.rules {
		r := &m.rules[i]
		e.String(r.id)
		e.String(r.cond.Text)
		e.Byte(uint8(r.state))
	}
}

// Decode reads what Encode writes, refusing a rule set twice or past the
// most a game holds. The conditions are read as text only: CheckRules checks
// them, once the rest of the state is read.
// @spec-link [[specification_state_encoding]]
func (m *Monitoring) Decode(d *codec.Decoder) {
	n := d.Count(17)
	if d.Err() == nil && n > MaxAlertRules {
		d.Fail("%d alert rules, over the %d a game holds", n, MaxAlertRules)
	}
	for range n {
		id, text := d.String(), d.String()
		st := AlertState(d.Enum(uint8(AlertAcknowledged)+1, "alert state"))
		if d.Err() != nil {
			break
		}
		if m.RuleIndex(id) >= 0 {
			d.Fail("alert rule %q set twice", id)
			break
		}
		m.rules = append(m.rules, alertRule{id: id, cond: Condition{Text: text, Observable: -1}, state: st})
	}
}

// CheckRules ends the rules' decoding: it checks each condition Decode read
// as the engine does when a rule is set, but for one thing: the figure must
// exist for the player in the decoded state, not be monitored then, since a
// rule outlives what monitored its figure. It is called once the segments'
// active flags are read, which the encoding holds after the rules: a rule
// may watch a segment activated in play.
// @spec-link [[specification_state_encoding]]
// @spec-link [[specification_sim_figure_access]]
func (m *Monitoring) CheckRules(d *codec.Decoder) {
	for i := range m.rules {
		r := &m.rules[i]
		cond, err := m.check(r.cond.Text, playerScope, m.watchable)
		if err != nil {
			d.Fail("alert rule %q: %v", r.id, err)
			return
		}
		r.cond = cond
	}
}
