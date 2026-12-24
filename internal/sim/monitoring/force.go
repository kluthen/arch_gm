// @spec-link [[specification_sim_monitoring_source]]
package monitoring

// RuleCount is the number of alert rules set.
func (m *Monitoring) RuleCount() int { return len(m.list) }

// ForceRuleState sets rule i's alert's state, for a test.
func (m *Monitoring) ForceRuleState(i int, s AlertState) { m.list[i].state = s }

// ForceRuleFresh marks rule i as set in the tick being run, for a test.
func (m *Monitoring) ForceRuleFresh(i int) { m.list[i].fresh = true }
