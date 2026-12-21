package sim

// The signals' read methods (spec D611): the segments' delay lines and the
// company's mentions, which the customers package types, as the tests read
// and write them.
//
// @spec-link [[specification_sim_market_api]]

import "github.com/kluthen/arch_gm/internal/customers"

// Line is segment k's delay line, nil for a segment without one.
func (sg *signals) Line(k int) *customers.Signals { return sg.lines[k] }

// Mentions are the company's mentions, nil without a delayed_signals segment.
func (sg *signals) Mentions() *customers.Social { return sg.social }
