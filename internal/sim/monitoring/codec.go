package monitoring

// @spec-link [[specification_state_encoding]]

import "github.com/kluthen/arch_gm/internal/sim/codec"

// Encode writes the alerts section: the rules in the order they were set,
// each as its id, its condition as set and its alert's state.
func (m *Monitoring) Encode(e *codec.Encoder) {
	e.Int(int64(len(m.rules)))
	for i := range m.rules {
		r := &m.rules[i]
		e.String(r.id)
		e.String(r.cond.Text)
		e.Byte(uint8(r.state))
	}
}

// Decode reads what Encode writes, checking each condition as the engine
// does, and refusing a rule set twice or past the most a game holds.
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
		cond, err := m.CheckCondition(text, false)
		if err != nil {
			d.Fail("alert rule %q: %v", id, err)
			break
		}
		m.rules = append(m.rules, alertRule{id: id, cond: cond, state: st})
	}
}
