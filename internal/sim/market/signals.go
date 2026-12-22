package market

// @spec-link [[req_signals_without_monitoring]]
// @spec-link [[rule_reputation]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/notice"
)

// The notice kinds of the signals (MS v0.3 §7.5, §11.1 item 6).
const (
	NoticeSupportTickets  NoticeKind = "support_tickets"
	NoticeSocialSpike     NoticeKind = "social_spike"
	NoticeRefundRequested NoticeKind = "refund_requested"
)

// signals is the market's signals: each delayed_signals segment's delay
// lines (tickets and mentions, their windows, the support tickets and the
// refund requests) and the company's mentions. It reads the segments it
// serves and damages the reputation on a spike; it holds no game.
// @spec-link [[specification_sim_market_front]]
type signals struct {
	// lines are the segments' delay lines, by segment index, nil under
	// signals none.
	lines []*customers.Signals
	// social is the company's mentions and its last spike, nil without a
	// delayed_signals segment.
	social *customers.Social

	// Its ports, handed once and never encoded: the segments, read; the
	// company's reputation, which a spike damages; the clock, a copy; the
	// books, for the refunds; the notice outbox.
	segs       *segments
	reputation *customers.Reputation
	clock      clock
	books      *books.Books
	out        *noticeOutbox
}

// Open hands the signals their ports.
// @spec-link [[specification_sim_market_front]]
func (sg *signals) open(segs *segments, c clock, b *books.Books, out *noticeOutbox) {
	sg.segs, sg.clock, sg.books, sg.out = segs, c, b, out
}

// hand gives the signals the segments' delay lines, in segment order, and
// the company's mentions when one of them is a line.
func (sg *signals) hand(lines []*customers.Signals, reputation *customers.Reputation) {
	sg.lines, sg.reputation = lines, reputation
	for _, l := range lines {
		if l != nil && sg.social == nil {
			sg.social = customers.NewSocial()
		}
	}
}

// begin opens the minute of tick t's mentions window.
func (sg *signals) begin(t int64) {
	if sg.social != nil {
		sg.social.Begin(t / secondsPerMinute)
	}
}

// socialLastHour is the company's mentions in the last hour, 0 without any.
func (sg *signals) socialLastHour() int64 {
	if sg.social == nil {
		return 0
	}
	return sg.social.LastHour()
}

// ticketsLastHour is segment i's tickets in the last hour, 0 under signals
// none.
func (sg *signals) ticketsLastHour(i int) int64 {
	if l := sg.lines[i]; l != nil {
		return l.TicketsLastHour()
	}
	return 0
}

// requestRefunds has segment i's unhappy leavers ask for refunds, due
// refund_delay after the minute's end, when it has delay lines.
// @spec-link [[rule_refund_requests]]
func (sg *signals) requestRefunds(i int, unhappy, t int64) {
	if l := sg.lines[i]; l != nil {
		l.RequestRefunds(unhappy, t+1+l.RefundDelaySeconds())
	}
}

// stage is the signals stage of segment i's minute at tick t
// (specification_signal_delay_lines): its delay lines advance on the
// minute's badness, the tickets and mentions that arrive are counted, a
// support_tickets notice follows when due, the company's mentions are
// checked for a spike, which damages the reputation at once, and the
// refund requests due by the minute's end are booked. Under signals none
// it does nothing.
// @spec-link [[specification_signal_delay_lines]]
// @spec-link [[rule_social_spike]]
// @spec-link [[rule_refund_requests]]
func (sg *signals) stage(i int, t int64, in customers.MinuteInputs) {
	sig := sg.lines[i]
	if sig == nil {
		return
	}
	s := sg.segs.seg(i)
	minute := t / secondsPerMinute
	b := 0.0
	if adequacy := s.Adequacy(); in.HasTraffic() && adequacy > 0 {
		b = max(0, adequacy-in.Apdex()) / adequacy
	}
	a := sig.Minute(minute, sg.population(i), in.ActiveShare(), b)
	for _, lb := range in.Losses {
		sig.Shock(minute, sg.population(i), lb)
	}
	if count, since, ok := sig.TicketsNotice(minute, a.Tickets); ok {
		sg.supportTickets(t, s.ID, count, since)
	}
	sg.social.Add(minute, a.Mentions)
	if a.Mentions > 0 {
		if mentions, ok := sg.social.Spike(t, minute, sg.baseline15()); ok {
			sg.reputation.Spike()
			sg.socialSpike(t, mentions)
		}
	}
	if n := sig.DueRefunds(t + 1); n > 0 {
		amount := money.Amount(n) * s.monthlyValue()
		sg.books.BookOutside(t, ledger.KindRefund, s.ID, refundDescription(n, s.monthlyValue()), -amount)
		sg.refundRequested(t, s.ID, n, amount)
	}
}

// population is n, who raises segment i's signals: its customers, a
// contract segment's active accounts' users (MS v0.3 §7.5).
func (sg *signals) population(i int) float64 { return float64(sg.segs.seg(i).people()) }

// baseline15 is the company's baseline of mentions for 15 minutes: every
// active delayed_signals segment's n · baseline_mentions_per_hour / 4, at
// this point of the minute.
// @spec-link [[rule_social_spike]]
func (sg *signals) baseline15() float64 {
	var sum float64
	for i, l := range sg.lines {
		if l != nil && sg.segs.seg(i).Active() {
			sum += l.Baseline15(sg.population(i))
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
// @spec-link [[rule_support_tickets_notice]]
func (sg *signals) supportTickets(t int64, segment string, count, since int64) {
	at := sg.clock.Instant(since * secondsPerMinute)
	what := "support tickets"
	if count == 1 {
		what = "support ticket"
	}
	sg.out.Notify(t, NoticeSupportTickets, notice.Warning,
		fmt.Sprintf("%d %s from %s since %s.", count, what, segment, registry.InstantText(at)),
		Field{Name: "segment", Value: segment}, Field{Name: "count", Value: intText(count)}, Field{Name: "since", Value: registry.InstantText(at)})
}

// socialSpike emits social_spike with the company's mentions of the last 15
// minutes, at tick t.
// @spec-link [[rule_social_spike]]
func (sg *signals) socialSpike(t, mentions int64) {
	sg.out.Notify(t, NoticeSocialSpike, notice.Warning,
		fmt.Sprintf("Social media spike: %d mentions of the company in the last 15 minutes.", mentions),
		Field{Name: "mentions", Value: intText(mentions)})
}

// refundRequested emits refund_requested for the refunds a segment's
// customers asked for in a minute, granted and booked, at tick t.
func (sg *signals) refundRequested(t int64, segment string, count int64, amount money.Amount) {
	who := CustomersText(count)
	sg.out.Notify(t, NoticeRefundRequested, notice.Warning,
		fmt.Sprintf("%s of %s asked for a refund: %s refunded.", who, segment, amount.Display()),
		Field{Name: "segment", Value: segment}, Field{Name: "count", Value: intText(count)}, Field{Name: "amount", Value: registry.MoneyText(amount)})
}

// HasDelayedSignals reports whether a scenario has a delayed_signals
// segment.
func HasDelayedSignals(s *scenario.Scenario) bool {
	for _, g := range s.Customers.Segments {
		for _, t := range g.Traits {
			if t.Trait == registry.TraitSignals && t.Model == customers.ModelDelayedSignals {
				return true
			}
		}
	}
	return false
}

// encode writes the signals' optional state section, present only in a
// scenario with a delayed_signals segment: for each such segment, in
// scenario order, its tickets and mentions delay lines (their lengths the
// scenario's), their accumulators, its tickets window, its support_tickets
// state, its refund accumulator and its refund requests (length-prefixed);
// then the company's mentions window and its last spike's tick.
// @spec-link [[specification_signal_delay_lines]]
func (sg *signals) encode(e *encoder) {
	for _, sig := range sg.lines {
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
	for _, c := range sg.social.Window {
		e.Int(c)
	}
	e.Int(sg.social.LastSpike)
}

// decode reads the signals section of a state at tick tick.
func (sg *signals) decode(d *decoder, tick int64) {
	if sg.decodeLines(d) {
		sg.decodeSocial(d, tick)
	}
}

// decodeLines reads each delayed_signals segment's delay lines and
// their state.
func (sg *signals) decodeLines(d *decoder) bool {
	for i, sig := range sg.lines {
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
			d.Fail("segment %s: %d refund requests", sg.segs.seg(i).ID, n)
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
			d.Fail("segment %s: signals state out of range", sg.segs.seg(i).ID)
			return false
		}
	}
	return true
}

// decodeSocial reads the company's mentions window and its last spike, in
// a state at tick tick.
func (sg *signals) decodeSocial(d *decoder, tick int64) {
	for k := range sg.social.Window {
		sg.social.Window[k] = d.Int()
	}
	sg.social.LastSpike = d.Int()
	if d.Err() != nil {
		return
	}
	for _, c := range sg.social.Window {
		if c < 0 {
			d.Fail("the company's mentions window holds %d", c)
			return
		}
	}
	if sg.social.LastSpike < -1 || sg.social.LastSpike >= tick {
		d.Fail("last social spike at tick %d, not before tick %d", sg.social.LastSpike, tick)
	}
}

// maxRefundRequests bounds a decoded refund list: at most one request group
// per minute of the longest refund_delay, 30 days.
const maxRefundRequests = 30 * 24 * 60
