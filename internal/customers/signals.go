package customers

// @spec-link [[req_signals_without_monitoring]]
// @spec-link [[rule_signal_delays_fixed]]

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// ModelDelayedSignals is the signals model whose customers raise tickets,
// mentions and refund requests, each late (MS v0.3 §7.5).
const ModelDelayedSignals = "delayed_signals"

// The defaults of `delayed_signals` for a self_serve segment (MS v0.3 §7.5).
const (
	DefaultTicketDelay             = 30 * time.Minute
	DefaultTicketsPerHour          = 0.5
	DefaultSocialDelay             = 5 * time.Minute
	DefaultMentionsPerHour         = 0.1
	DefaultBaselineMentionsPerHour = 0.002
	DefaultRefundShare             = 0.5
	DefaultRefundDelay             = 3 * 24 * time.Hour
)

// The signals' fixed rules (MS v0.3 §7.5).
const (
	signalWindowMinutes           = 60                          // <segment>.tickets and social: the last 60 minutes
	spikeWindowMinutes            = 15                          // a spike's mentions: the last 15 minutes
	spikeGapSeconds               = 6 * calendar.SecondsPerHour // at most one spike every 6 hours
	spikeLeastMentions            = 3
	spikeBaselineFactor           = 3
	ticketQuietMinutes            = 60 // an hour without tickets
	ticketNoticeGapMinutes        = 60 // at most one support_tickets notice an hour
	minutesPerHour                = calendar.MinutesPerHour
	spikeBaselineQuartersOfAnHour = 4
)

// SignalsParams are the parameters of `delayed_signals`, checked, every
// default filled in. The delays are whole minutes (stage 3 refuses any
// other), refund_delay whole seconds.
type SignalsParams struct {
	TicketDelay             time.Duration
	TicketsPerHour          float64 // per customer (per user on a contract segment) in a fully bad, fully active hour
	SocialDelay             time.Duration
	MentionsPerHour         float64 // likewise
	BaselineMentionsPerHour float64 // per customer, whatever the service
	RefundShare             float64 // of the customers lost unhappy, those who ask for a refund
	RefundDelay             time.Duration
}

// DefaultSignalsParams are the parameters of a self_serve scenario that
// sets none.
func DefaultSignalsParams() SignalsParams {
	return SignalsParams{
		TicketDelay: DefaultTicketDelay, TicketsPerHour: DefaultTicketsPerHour,
		SocialDelay: DefaultSocialDelay, MentionsPerHour: DefaultMentionsPerHour,
		BaselineMentionsPerHour: DefaultBaselineMentionsPerHour,
		RefundShare:             DefaultRefundShare, RefundDelay: DefaultRefundDelay,
	}
}

// RefundRequest is refund requests due at a tick: how many.
type RefundRequest struct {
	Due   int64 // the tick from which they are booked
	Count int64
}

// Signals is a delayed_signals segment's signals state
// (specification_signal_delay_lines): each signal's delay line, a ring of
// one slot per minute of its delay, the slot of minute m being m modulo
// its length; each signal's accumulator; the tickets that arrived in each
// of the last 60 minutes; the support_tickets notice's state; and the
// refund requests' accumulator and those waiting. All of it is state.
// @spec-link [[module_customer_segment]]
type Signals struct {
	p SignalsParams

	Tickets, Mentions      []float64 // the delay lines
	TicketAcc, MentionAcc  float64   // starting at one half
	TicketWindow           [signalWindowMinutes]int64
	LastTicket, LastNotice int64 // minutes, −1 for none
	SinceNotice            int64 // tickets since the last support_tickets notice
	RefundAcc              float64
	Refunds                []RefundRequest // in due order
}

// NewSignals starts a segment's signals: empty delay lines, accumulators
// at one half, no ticket and no notice yet.
func NewSignals(p SignalsParams) *Signals {
	return &Signals{
		p:          p,
		Tickets:    make([]float64, max(1, int(p.TicketDelay/time.Minute))),
		Mentions:   make([]float64, max(1, int(p.SocialDelay/time.Minute))),
		TicketAcc:  0.5,
		MentionAcc: 0.5,
		LastTicket: -1,
		LastNotice: -1,
		RefundAcc:  0.5,
	}
}

// Params are the model's parameters.
func (s *Signals) Params() SignalsParams { return s.p }

// Arrivals are the whole tickets and mentions that arrived in a minute.
type Arrivals struct {
	Tickets, Mentions int64
}

// Minute advances both delay lines at minute m, n the segment's customers
// (users on a contract segment), f its active share and b its badness, in
// [0, 1]: each line first gives up the amount put in its slot one delay
// earlier, then takes in that slot the amount due one delay later. What
// arrives goes through the signal's accumulator; its whole part arrives,
// the tickets kept in the minute's slot of the tickets window.
// @spec-link [[specification_signal_delay_lines]]
func (s *Signals) Minute(m int64, n, f, b float64) Arrivals {
	tk := &s.Tickets[m%int64(len(s.Tickets))]
	s.TicketAcc += *tk
	*tk = n * f * b * s.p.TicketsPerHour / minutesPerHour
	mk := &s.Mentions[m%int64(len(s.Mentions))]
	s.MentionAcc += *mk
	*mk = n*f*b*s.p.MentionsPerHour/minutesPerHour + n*s.p.BaselineMentionsPerHour/minutesPerHour
	a := Arrivals{Tickets: takeWhole(&s.TicketAcc), Mentions: takeWhole(&s.MentionAcc)}
	s.TicketWindow[m%signalWindowMinutes] = a.Tickets
	return a
}

// Shock puts a settled data loss's tickets into minute m's slot of the
// tickets line, after Minute has taken the minute's own: n customers each
// raise TicketsPerHour · b of an hour's tickets, arriving one ticket delay
// later (MS v0.5 §19, a tuning default: in proportion to b).
func (s *Signals) Shock(m int64, n, b float64) {
	if b > 0 {
		s.Tickets[m%int64(len(s.Tickets))] += n * b * s.p.TicketsPerHour
	}
}

// TicketsLastHour is the tickets that arrived in the last 60 minutes, as
// the last minute's end left them.
func (s *Signals) TicketsLastHour() int64 {
	var n int64
	for _, c := range s.TicketWindow {
		n += c
	}
	return n
}

// TicketsNotice counts the tickets that arrived at minute m and says
// whether they make a support_tickets notice: at the first minute tickets
// arrive after an hour without any, then at most once an hour while they
// keep arriving. A notice gives the tickets since the previous one and the
// minute counting began, the one after the previous notice (0, the start,
// for the first).
// @spec-link [[specification_signal_delay_lines]]
// @spec-link [[rule_support_tickets_notice]]
func (s *Signals) TicketsNotice(m, tickets int64) (count, since int64, ok bool) {
	if tickets <= 0 {
		return 0, 0, false
	}
	quiet := s.LastTicket < 0 || s.LastTicket < m-ticketQuietMinutes
	s.LastTicket = m
	s.SinceNotice += tickets
	if !quiet && s.LastNotice >= 0 && m-s.LastNotice < ticketNoticeGapMinutes {
		return 0, 0, false
	}
	count, since = s.SinceNotice, s.LastNotice+1
	s.SinceNotice, s.LastNotice = 0, m
	return count, since, true
}

// RequestRefunds takes the customers lost unhappy in a minute: refund_share
// of them, through the refund accumulator, ask for a refund due at the
// tick due.
// @spec-link [[rule_refund_requests]]
func (s *Signals) RequestRefunds(unhappy, due int64) {
	if unhappy <= 0 || s.p.RefundShare == 0 {
		return
	}
	s.RefundAcc += float64(unhappy) * s.p.RefundShare
	if n := takeWhole(&s.RefundAcc); n > 0 {
		s.Refunds = append(s.Refunds, RefundRequest{Due: due, Count: n})
	}
}

// DueRefunds takes the refund requests due at or before tick, and returns
// how many there are.
// @spec-link [[rule_refund_requests]]
func (s *Signals) DueRefunds(tick int64) int64 {
	var n int64
	k := 0
	for k < len(s.Refunds) && s.Refunds[k].Due <= tick {
		n += s.Refunds[k].Count
		k++
	}
	if k > 0 {
		s.Refunds = append(s.Refunds[:0], s.Refunds[k:]...)
	}
	return n
}

// RefundDelaySeconds is refund_delay in whole seconds.
func (s *Signals) RefundDelaySeconds() int64 { return int64(s.p.RefundDelay / time.Second) }

// Valid reports whether the state is one the model can reach: finite,
// non-negative amounts, accumulators in [0, 1), counts at least 0,
// minutes at least −1 and the refunds in due order.
func (s *Signals) Valid() bool {
	ok := func(f float64) bool { return f >= 0 && !math.IsInf(f, 1) }
	acc := func(f float64) bool { return f >= 0 && f < 1 }
	for _, v := range s.Tickets {
		if !ok(v) {
			return false
		}
	}
	for _, v := range s.Mentions {
		if !ok(v) {
			return false
		}
	}
	for _, c := range s.TicketWindow {
		if c < 0 {
			return false
		}
	}
	for i, r := range s.Refunds {
		if r.Count <= 0 || (i > 0 && r.Due < s.Refunds[i-1].Due) {
			return false
		}
	}
	return acc(s.TicketAcc) && acc(s.MentionAcc) && acc(s.RefundAcc) &&
		s.LastTicket >= -1 && s.LastNotice >= -1 && s.SinceNotice >= 0
}

// Social is the company's mentions (MS v0.3 §7.5): those that arrived in
// each of the last 60 minutes, every delayed_signals segment's added in,
// and the tick of the last social spike, −1 for none. State.
// @spec-link [[module_customer_segment]]
type Social struct {
	Window    [signalWindowMinutes]int64
	LastSpike int64
}

// NewSocial starts the company's mentions: none, and no spike yet.
func NewSocial() *Social { return &Social{LastSpike: -1} }

// Begin empties minute m's slot before the segments' mentions arrive.
func (c *Social) Begin(m int64) { c.Window[m%signalWindowMinutes] = 0 }

// Add counts mentions that arrived at minute m.
func (c *Social) Add(m, mentions int64) { c.Window[m%signalWindowMinutes] += mentions }

// LastHour is the mentions of the last 60 minutes.
func (c *Social) LastHour() int64 {
	var n int64
	for _, v := range c.Window {
		n += v
	}
	return n
}

// Last15 is the mentions of the last 15 minutes, minute m included.
func (c *Social) Last15(m int64) int64 {
	var n int64
	for k := int64(0); k < spikeWindowMinutes; k++ {
		n += c.Window[((m-k)%signalWindowMinutes+signalWindowMinutes)%signalWindowMinutes]
	}
	return n
}

// Spike reports whether the mentions of the last 15 minutes at minute m
// make a social spike at tick: at least 3, and at least three times the
// company's baseline for 15 minutes, the last spike at least 6 hours old.
// A spike is remembered at its tick.
// @spec-link [[specification_signal_delay_lines]]
// @spec-link [[rule_social_spike]]
func (c *Social) Spike(tick, m int64, baseline15 float64) (mentions int64, ok bool) {
	if c.LastSpike >= 0 && tick-c.LastSpike < spikeGapSeconds {
		return 0, false
	}
	x := c.Last15(m)
	if x < spikeLeastMentions || float64(x) < spikeBaselineFactor*baseline15 {
		return 0, false
	}
	c.LastSpike = tick
	return x, true
}

// Baseline15 is a segment's share of the company's baseline for 15
// minutes: n · baseline_mentions_per_hour / 4.
func (s *Signals) Baseline15(n float64) float64 {
	return n * s.p.BaselineMentionsPerHour / spikeBaselineQuartersOfAnHour
}
