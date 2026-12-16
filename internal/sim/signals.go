package sim

// @spec-link [[specification_signal_delay_lines]]
// @spec-link [[req_signals_without_monitoring]]
// @spec-link [[rule_support_tickets_notice]]
// @spec-link [[rule_social_spike]]
// @spec-link [[rule_refund_requests]]
// @spec-link [[rule_reputation]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The notice kinds of the signals (MS v0.3 §7.5, §11.1 item 6).
const (
	NoticeSupportTickets  NoticeKind = "support_tickets"
	NoticeSocialSpike     NoticeKind = "social_spike"
	NoticeRefundRequested NoticeKind = "refund_requested"
)

// signalsStage is the signals stage of a delayed_signals segment's minute
// (specification_signal_delay_lines): its delay lines advance on the
// minute's badness, the tickets and mentions that arrive are counted, a
// support_tickets notice follows when due, the company's mentions are
// checked for a spike, which damages the reputation at once, and the
// refund requests due by the minute's end are booked. Under signals none
// it does nothing.
func signalsStage(m *market, s *segment, t int64, in customers.MinuteInputs) {
	sig := s.signals
	if sig == nil {
		return
	}
	minute := t / secondsPerMinute
	b := 0.0
	if in.HasTraffic() && s.adequacy > 0 {
		b = max(0, s.adequacy-in.Apdex()) / s.adequacy
	}
	a := sig.Minute(minute, s.signalPopulation(), in.ActiveShare(), b)
	for _, lb := range in.Losses {
		sig.Shock(minute, s.signalPopulation(), lb)
	}
	if count, since, ok := sig.TicketsNotice(minute, a.Tickets); ok {
		m.supportTickets(t, s.ID, count, since)
	}
	m.social.Add(minute, a.Mentions)
	if a.Mentions > 0 {
		if mentions, ok := m.social.Spike(t, minute, m.baseline15()); ok {
			m.reputation.Spike()
			m.socialSpike(t, mentions)
		}
	}
	if n := sig.DueRefunds(t + 1); n > 0 {
		amount := money.Amount(n) * s.monthlyValue()
		m.books.BookOutside(t, ledger.KindRefund, s.ID, refundDescription(n, s.monthlyValue()), -amount)
		m.refundRequested(t, s.ID, n, amount)
	}
}

// signalPopulation is n, who raises the segment's signals: its customers,
// a contract segment's active accounts' users (MS v0.3 §7.5).
func (s *segment) signalPopulation() float64 { return float64(s.people()) }

// baseline15 is the company's baseline of mentions for 15 minutes: every
// active delayed_signals segment's n · baseline_mentions_per_hour / 4, at
// this point of the minute.
func (m *market) baseline15() float64 {
	var sum float64
	for i := range m.segments {
		s := &m.segments[i]
		if s.signals != nil && s.active {
			sum += s.signals.Baseline15(s.signalPopulation())
		}
	}
	return sum
}

func refundDescription(n int64, each money.Amount) string {
	if n == 1 {
		return "Refund: 1 customer at " + each.Display()
	}
	return fmt.Sprintf("Refund: %d customers at %s", n, each.Display())
}

// supportTickets emits support_tickets: the tickets from a segment since
// the previous such notice, counted from the minute since, at tick t.
func (m *market) supportTickets(t int64, segment string, count, since int64) {
	at := m.clock.Instant(since * secondsPerMinute)
	what := "support tickets"
	if count == 1 {
		what = "support ticket"
	}
	m.out.Notify(t, NoticeSupportTickets, Warning,
		fmt.Sprintf("%d %s from %s since %s.", count, what, segment, registry.InstantText(at)),
		Field{Name: "segment", Value: segment}, Field{Name: "count", Value: intText(count)}, Field{Name: "since", Value: registry.InstantText(at)})
}

// socialSpike emits social_spike with the company's mentions of the last 15
// minutes, at tick t.
func (m *market) socialSpike(t, mentions int64) {
	m.out.Notify(t, NoticeSocialSpike, Warning,
		fmt.Sprintf("Social media spike: %d mentions of the company in the last 15 minutes.", mentions),
		Field{Name: "mentions", Value: intText(mentions)})
}

// refundRequested emits refund_requested for the refunds a segment's
// customers asked for in a minute, granted and booked, at tick t.
func (m *market) refundRequested(t int64, segment string, count int64, amount money.Amount) {
	who := customersText(count)
	m.out.Notify(t, NoticeRefundRequested, Warning,
		fmt.Sprintf("%s of %s asked for a refund: %s refunded.", who, segment, amount.Display()),
		Field{Name: "segment", Value: segment}, Field{Name: "count", Value: intText(count)}, Field{Name: "amount", Value: registry.MoneyText(amount)})
}

// hasDelayedSignals reports whether a scenario has a delayed_signals
// segment.
func hasDelayedSignals(s *scenario.Scenario) bool {
	for _, g := range s.Customers.Segments {
		for _, t := range g.Traits {
			if t.Trait == registry.TraitSignals && t.Model == customers.ModelDelayedSignals {
				return true
			}
		}
	}
	return false
}

// signalsSection is the signals' optional state section, present only in a
// scenario with a delayed_signals segment: for each such segment, in
// scenario order, its tickets and mentions delay lines (their lengths the
// scenario's), their accumulators, its tickets window, its support_tickets
// state, its refund accumulator and its refund requests (length-prefixed);
// then the company's mentions window and its last spike's tick.
var signalsSection = &optionalSection{
	name:    "signals",
	present: hasDelayedSignals,
	encode:  func(g *Game, e *encoder) { g.market.encodeSignals(e) },
	decode:  func(g *Game, d *decoder) { g.market.decodeSignals(d, g.tick) },
}

func (m *market) encodeSignals(e *encoder) {
	for i := range m.segments {
		sig := m.segments[i].signals
		if sig == nil {
			continue
		}
		for _, v := range sig.Tickets {
			e.Float(v)
		}
		for _, v := range sig.Mentions {
			e.Float(v)
		}
		e.Float(sig.TicketAcc)
		e.Float(sig.MentionAcc)
		for _, c := range sig.TicketWindow {
			e.Int(c)
		}
		e.Int(sig.LastTicket)
		e.Int(sig.LastNotice)
		e.Int(sig.SinceNotice)
		e.Float(sig.RefundAcc)
		e.Int(int64(len(sig.Refunds)))
		for _, r := range sig.Refunds {
			e.Int(r.Due)
			e.Int(r.Count)
		}
	}
	for _, c := range m.social.Window {
		e.Int(c)
	}
	e.Int(m.social.LastSpike)
}

// decodeSignals reads the signals section of a state at tick tick.
func (m *market) decodeSignals(d *decoder, tick int64) {
	if m.decodeSignalLines(d) {
		m.decodeSocial(d, tick)
	}
}

// decodeSignalLines reads each delayed_signals segment's delay lines and
// their state.
func (m *market) decodeSignalLines(d *decoder) bool {
	for i := range m.segments {
		s := &m.segments[i]
		sig := s.signals
		if sig == nil {
			continue
		}
		for k := range sig.Tickets {
			sig.Tickets[k] = d.Float()
		}
		for k := range sig.Mentions {
			sig.Mentions[k] = d.Float()
		}
		sig.TicketAcc = d.Float()
		sig.MentionAcc = d.Float()
		for k := range sig.TicketWindow {
			sig.TicketWindow[k] = d.Int()
		}
		sig.LastTicket = d.Int()
		sig.LastNotice = d.Int()
		sig.SinceNotice = d.Int()
		sig.RefundAcc = d.Float()
		n := d.Int()
		if d.Err() != nil {
			return false
		}
		if n < 0 || n > maxRefundRequests {
			d.Fail("segment %s: %d refund requests", s.ID, n)
			return false
		}
		sig.Refunds = make([]customers.RefundRequest, n)
		for k := range sig.Refunds {
			sig.Refunds[k] = customers.RefundRequest{Due: d.Int(), Count: d.Int()}
		}
		if d.Err() != nil {
			return false
		}
		if !sig.Valid() {
			d.Fail("segment %s: signals state out of range", s.ID)
			return false
		}
	}
	return true
}

// decodeSocial reads the company's mentions window and its last spike, in
// a state at tick tick.
func (m *market) decodeSocial(d *decoder, tick int64) {
	for k := range m.social.Window {
		m.social.Window[k] = d.Int()
	}
	m.social.LastSpike = d.Int()
	if d.Err() != nil {
		return
	}
	for _, c := range m.social.Window {
		if c < 0 {
			d.Fail("the company's mentions window holds %d", c)
			return
		}
	}
	if m.social.LastSpike < -1 || m.social.LastSpike >= tick {
		d.Fail("last social spike at tick %d, not before tick %d", m.social.LastSpike, tick)
	}
}

// maxRefundRequests bounds a decoded refund list: at most one request group
// per minute of the longest refund_delay, 30 days.
const maxRefundRequests = 30 * 24 * 60
