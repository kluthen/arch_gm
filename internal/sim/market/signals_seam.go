package market

// The signals' read and force methods (spec D611, D636): the segments' delay
// lines and the company's mentions, which the customers package types, as the
// tests read them, as copies, and the states they set by hand. The Force
// methods are plain writes that only test files call.
//

import "github.com/kluthen/arch_gm/internal/customers"

// Line is segment k's delay line as a copy, false for a segment without one.
// @spec-link [[specification_sim_market_api]]
func (sg *signals) Line(k int) (customers.Signals, bool) {
	if sg.lines[k] == nil {
		return customers.Signals{}, false
	}
	return *sg.lines[k], true
}

// setTicketAcc sets segment k's ticket accumulator.
// @spec-link [[specification_sim_market_api]]
func (sg *signals) setTicketAcc(k int, acc float64) { sg.lines[k].TicketAcc = acc }

// HasMentions reports whether the company has mentions.
func (sg *signals) HasMentions() bool { return sg.social != nil }

// MentionsLastHour is the company's mentions of the last hour.
func (sg *signals) MentionsLastHour() int64 { return sg.social.LastHour() }

// MentionsWindow is the mentions of window slot i.
func (sg *signals) MentionsWindow(i int) int64 { return sg.social.Window[i] }

// addMentions counts mentions that arrived at minute m.
// @spec-link [[specification_sim_market_api]]
func (sg *signals) addMentions(m, mentions int64) { sg.social.Add(m, mentions) }

// MentionsSpike asks the mentions for a spike at tick over the baseline.
func (sg *signals) MentionsSpike(tick, m int64, baseline float64) (int64, bool) {
	return sg.social.Spike(tick, m, baseline)
}
