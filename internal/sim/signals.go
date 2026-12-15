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
func signalsStage(g *Game, s *segment, t int64, in customers.MinuteInputs) {
	sig := s.signals
	if sig == nil {
		return
	}
	m := t / secondsPerMinute
	b := 0.0
	if in.HasTraffic() && s.adequacy > 0 {
		b = max(0, s.adequacy-in.Apdex()) / s.adequacy
	}
	a := sig.Minute(m, s.signalPopulation(), in.ActiveShare(), b)
	for _, lb := range in.Losses {
		sig.Shock(m, s.signalPopulation(), lb)
	}
	if count, since, ok := sig.TicketsNotice(m, a.Tickets); ok {
		g.supportTickets(s.ID, count, since)
	}
	g.social.Add(m, a.Mentions)
	if a.Mentions > 0 {
		if mentions, ok := g.social.Spike(t, m, g.baseline15()); ok {
			g.reputation.Spike()
			g.socialSpike(mentions)
		}
	}
	if n := sig.DueRefunds(t + 1); n > 0 {
		amount := money.Amount(n) * s.monthlyValue()
		g.bookOutside(ledger.KindRefund, s.ID, refundDescription(n, s.monthlyValue()), -amount)
		g.refundRequested(s.ID, n, amount)
	}
}

// signalPopulation is n, who raises the segment's signals: its customers,
// a contract segment's active accounts' users (MS v0.3 §7.5).
func (s *segment) signalPopulation() float64 { return float64(s.people()) }

// baseline15 is the company's baseline of mentions for 15 minutes: every
// active delayed_signals segment's n · baseline_mentions_per_hour / 4, at
// this point of the minute.
func (g *Game) baseline15() float64 {
	var sum float64
	for i := range g.segments {
		s := &g.segments[i]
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
// the previous such notice, counted from the minute since.
func (g *Game) supportTickets(segment string, count, since int64) {
	at := g.clock.instant(since * secondsPerMinute)
	what := "support tickets"
	if count == 1 {
		what = "support ticket"
	}
	g.notify(NoticeSupportTickets, Warning,
		fmt.Sprintf("%d %s from %s since %s.", count, what, segment, registry.InstantText(at)),
		Field{"segment", segment}, Field{"count", intText(count)}, Field{"since", registry.InstantText(at)})
}

// socialSpike emits social_spike with the company's mentions of the last 15
// minutes.
func (g *Game) socialSpike(mentions int64) {
	g.notify(NoticeSocialSpike, Warning,
		fmt.Sprintf("Social media spike: %d mentions of the company in the last 15 minutes.", mentions),
		Field{"mentions", intText(mentions)})
}

// refundRequested emits refund_requested for the refunds a segment's
// customers asked for in a minute, granted and booked.
func (g *Game) refundRequested(segment string, count int64, amount money.Amount) {
	who := customersText(count)
	g.notify(NoticeRefundRequested, Warning,
		fmt.Sprintf("%s of %s asked for a refund: %s refunded.", who, segment, amount.Display()),
		Field{"segment", segment}, Field{"count", intText(count)}, Field{"amount", registry.MoneyText(amount)})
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
	encode: func(g *Game, e *encoder) {
		for i := range g.segments {
			sig := g.segments[i].signals
			if sig == nil {
				continue
			}
			for _, v := range sig.Tickets {
				e.float(v)
			}
			for _, v := range sig.Mentions {
				e.float(v)
			}
			e.float(sig.TicketAcc)
			e.float(sig.MentionAcc)
			for _, c := range sig.TicketWindow {
				e.int(c)
			}
			e.int(sig.LastTicket)
			e.int(sig.LastNotice)
			e.int(sig.SinceNotice)
			e.float(sig.RefundAcc)
			e.int(int64(len(sig.Refunds)))
			for _, r := range sig.Refunds {
				e.int(r.Due)
				e.int(r.Count)
			}
		}
		for _, c := range g.social.Window {
			e.int(c)
		}
		e.int(g.social.LastSpike)
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.segments {
			s := &g.segments[i]
			sig := s.signals
			if sig == nil {
				continue
			}
			for k := range sig.Tickets {
				sig.Tickets[k] = d.float()
			}
			for k := range sig.Mentions {
				sig.Mentions[k] = d.float()
			}
			sig.TicketAcc = d.float()
			sig.MentionAcc = d.float()
			for k := range sig.TicketWindow {
				sig.TicketWindow[k] = d.int()
			}
			sig.LastTicket = d.int()
			sig.LastNotice = d.int()
			sig.SinceNotice = d.int()
			sig.RefundAcc = d.float()
			n := d.int()
			if d.err != nil {
				return
			}
			if n < 0 || n > maxRefundRequests {
				d.fail("segment %s: %d refund requests", s.ID, n)
				return
			}
			sig.Refunds = make([]customers.RefundRequest, n)
			for k := range sig.Refunds {
				sig.Refunds[k] = customers.RefundRequest{Due: d.int(), Count: d.int()}
			}
			if d.err != nil {
				return
			}
			if !sig.Valid() {
				d.fail("segment %s: signals state out of range", s.ID)
				return
			}
		}
		for k := range g.social.Window {
			g.social.Window[k] = d.int()
		}
		g.social.LastSpike = d.int()
		if d.err != nil {
			return
		}
		for _, c := range g.social.Window {
			if c < 0 {
				d.fail("the company's mentions window holds %d", c)
				return
			}
		}
		if g.social.LastSpike < -1 || g.social.LastSpike >= g.tick {
			d.fail("last social spike at tick %d, not before tick %d", g.social.LastSpike, g.tick)
		}
	},
}

// maxRefundRequests bounds a decoded refund list: at most one request group
// per minute of the longest refund_delay, 30 days.
const maxRefundRequests = 30 * 24 * 60
