package session

import (
	"errors"
	"fmt"

	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// CheckCondition checks a condition on an observable in view v with the
// simulation's condition check in that view's scope, so it accepts exactly
// the names Observables(v) lists. A refusal is an *Error with
// invalid_condition or unknown_observable, as AlertSet gives it. No game
// time moves.
// @spec-link [[api_session]]
// @spec-link [[specification_author_stop_conditions]]
func (s *Session) CheckCondition(v view.View, text string) (sim.Condition, error) {
	c, err := s.g.CheckConditionIn(text, v == view.Omniscient)
	if err != nil {
		var ce *sim.ConditionError
		if !errors.As(err, &ce) {
			panic(fmt.Sprintf("session: CheckConditionIn: %v", err))
		}
		return c, &Error{Code: ce.Code, Path: "condition", Message: err.Error()}
	}
	return c, nil
}

// CashChecked reports whether the last tick run ran its cash checks (a
// batch that booked entries, or an entry booked outside a batch): a money
// stop condition is judged after it, as the objectives are.
// @spec-link [[specification_author_stop_conditions]]
func (s *Session) CashChecked() bool { return s.g.CashChecked() }

// NextCashCheck is the tick the game's cash checks next run at: its next
// cash batch, or the tick an answer accepting an offer with a cash effect
// applies at when one is queued (spec D245).
func (s *Session) NextCashCheck() int64 { return s.g.NextCashCheck() }

// Holds judges a condition CheckCondition accepted on the values now,
// between two ticks, with the alert rules' own judgment on the
// observable's value: counts and money compare as exact integers. A figure
// in the player's view is judged as the player reads it, whatever the view
// the condition was checked in; any other as the omniscient view reads it.
// @spec-link [[specification_author_stop_conditions]]
// @spec-link [[specification_sim_figure_access]]
func (s *Session) Holds(c sim.Condition) bool {
	if s.g.InPlayerView(c.Observable) {
		return c.Holds(s.g.Value(c.Observable))
	}
	return c.Holds(s.g.OmniscientValue(c.Observable))
}
