package stream

// @spec-link [[req_http_api]]

import (
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/session"
)

// The journals' entries as the stream's messages carry them, without their
// seq: the stream sends them, and the server's journal routes and the
// author commands give their content with each entry's tick and time.

// LedgerMessages are the cash entries booked at or after tick since.
// @spec-link [[specification_state_stream]]
func LedgerMessages(s *session.Session, since int64) []*Ledger {
	out := []*Ledger{}
	for _, e := range s.Ledger(since) {
		out = append(out, &Ledger{
			Header: Header{Type: TypeLedger, Tick: e.Tick}, Kind: string(e.Kind), Subject: e.Subject, Description: e.Description,
			Amount: e.Amount.Display(), BalanceAfter: e.BalanceAfter.Display(),
		})
	}
	return out
}

// NoticeMessages are the notices emitted at or after tick since.
// @spec-link [[specification_state_stream]]
func NoticeMessages(s *session.Session, since int64) []*Notice {
	out := []*Notice{}
	for _, n := range s.Notices(since) {
		m := &Notice{Header: Header{Type: TypeNotice, Tick: n.Tick}, Kind: string(n.Kind), Severity: n.Severity.String(), Text: n.Text, Fields: []NoticeField{}}
		for _, f := range n.Fields {
			m.Fields = append(m.Fields, NoticeField{Name: f.Name, Value: f.Value})
		}
		out = append(out, m)
	}
	return out
}

// AlertMessages are the alert changes at or after tick since.
// @spec-link [[specification_state_stream]]
func AlertMessages(s *session.Session, since int64) []*Alert {
	out := []*Alert{}
	for _, ch := range s.AlertLog(since) {
		unit := ch.Unit.String()
		out = append(out, &Alert{
			Header: Header{Type: TypeAlert, Tick: ch.Tick}, Rule: ch.Rule, Condition: ch.Condition,
			State: AlertState(ch.Change.String()), Unit: unit, Value: AlertValue(unit, ch.Value.Data, ch.Value.Int, ch.Value.Float),
		})
	}
	return out
}

// AlertState is an alert's state after a change (fired, resolved,
// acknowledged or deleted).
func AlertState(change string) string { return alertStates[change] }

// alertStates is an alert's state after each change.
var alertStates = map[string]string{
	"fired": "firing", "resolved": "resolved", "acknowledged": "acknowledged", "deleted": "deleted",
}

// AlertValue is an observable's value in unit as a message gives it: a
// number in its unit, money as an amount's text, nil for no data.
func AlertValue(unit string, data bool, i int64, f float64) any {
	if !data {
		return nil
	}
	switch unit {
	case "number":
		return f
	case "money":
		return money.Amount(i).Display()
	}
	return i
}
