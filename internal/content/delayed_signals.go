package content

// @spec-link [[req_signals_without_monitoring]]
// @spec-link [[rule_refund_requests]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/registry"
)

// delayed_signals' parameters. The scenario loader keys its stage 3 checks
// on the names ticket_delay, social_delay (whole minutes) and refund_share
// (0 on a contract segment); the contract kind overrides some defaults.
const (
	paramTicketDelay      = "ticket_delay"
	paramTicketsPerHour   = "tickets_per_hour"
	paramSocialDelay      = "social_delay"
	paramMentionsPerHour  = "mentions_per_hour"
	paramBaselineMentions = "baseline_mentions_per_hour"
	paramRefundShare      = "refund_share"
	paramRefundDelay      = "refund_delay"
)

// delayedSignals is the signals model `delayed_signals` (MS v0.3 §7.5):
// tickets, mentions and refund requests, each after its fixed delay.
type delayedSignals struct{}

// @spec-link [[rule_traits_renewal_and_signals]]
func (delayedSignals) Trait() string { return registry.TraitSignals }

// Signals marks the model as a signals model.
func (delayedSignals) Signals() {}

// DelayedSignals gives the delay lines' parameters.
// @spec-link [[rule_signal_delays_fixed]]
// @spec-link [[module_content]]
func (delayedSignals) DelayedSignals(p registry.Block) customers.SignalsParams {
	return customers.SignalsParams{
		TicketDelay:             value(p, paramTicketDelay, registry.Duration).Duration,
		TicketsPerHour:          value(p, paramTicketsPerHour, registry.Decimal).Decimal,
		SocialDelay:             value(p, paramSocialDelay, registry.Duration).Duration,
		MentionsPerHour:         value(p, paramMentionsPerHour, registry.Decimal).Decimal,
		BaselineMentionsPerHour: value(p, paramBaselineMentions, registry.Decimal).Decimal,
		RefundShare:             value(p, paramRefundShare, registry.Decimal).Decimal,
		RefundDelay:             value(p, paramRefundDelay, registry.Duration).Duration,
	}
}

// @spec-link [[rule_signal_delays_fixed]]
// @spec-link [[rule_traits_renewal_and_signals]]
// @spec-link [[module_content]]
func delayedSignalsEntry() registry.Entry[registry.TraitModel] {
	d := customers.DefaultSignalsParams()
	return registry.Entry[registry.TraitModel]{
		Name: customers.ModelDelayedSignals,
		Params: registry.Spec{
			{Name: paramTicketDelay, Type: registry.Duration, Unit: "s", Min: "1m", Max: "24h", Default: durationText(d.TicketDelay),
				Doc: "How long after a bad minute its support tickets arrive, in whole minutes."},
			{Name: paramTicketsPerHour, Type: registry.Decimal, Unit: "tickets per customer per hour", Min: "0", Max: "10", Default: registry.DecimalText(d.TicketsPerHour),
				Doc: "Tickets a customer (a user, in a contract segment) writes in an hour of fully bad service while fully active."},
			{Name: paramSocialDelay, Type: registry.Duration, Unit: "s", Min: "1m", Max: "6h", Default: durationText(d.SocialDelay),
				Doc: "How long after a bad minute its social media mentions appear, in whole minutes."},
			{Name: paramMentionsPerHour, Type: registry.Decimal, Unit: "mentions per customer per hour", Min: "0", Max: "10", Default: registry.DecimalText(d.MentionsPerHour),
				Doc: "Mentions a customer (a user, in a contract segment) posts in an hour of fully bad service while fully active."},
			{Name: paramBaselineMentions, Type: registry.Decimal, Unit: "mentions per customer per hour", Min: "0", Max: "1", Default: registry.DecimalText(d.BaselineMentionsPerHour),
				Doc: "Mentions a customer (a user, in a contract segment) posts in an hour whatever the service: the company's baseline."},
			{Name: paramRefundShare, Type: registry.Decimal, Min: "0", Max: "1", Default: registry.DecimalText(d.RefundShare),
				Doc: "The share of the customers lost unhappy with the service who ask for a refund of a month's price; 0 in a contract segment, whose accounts leave at renewal."},
			{Name: paramRefundDelay, Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d", Default: durationText(d.RefundDelay),
				Doc: "How long after leaving a customer's refund request arrives."},
		},
		Impl: delayedSignals{},
		Doc: registry.Doc{
			Summary: "The segment's customers make bad service heard, late: support tickets, social media mentions " +
				"and, from those who leave unhappy, refund requests, each after a fixed delay.",
			Teaches: "A business hears of an outage before, or without, monitoring, and late: tickets half an hour " +
				"after, mentions minutes after, refunds days after; a burst of mentions is a social spike that dents " +
				"the company's reputation.",
			WhenToUse: "A segment whose complaints the player should hear; with no sensor, the tickets and mentions " +
				"are all the player has to go on. Refunds are self_serve only. A contract segment has it by default, " +
				"with the contract kind's own defaults.",
			TypicalValues: "ticket_delay 30m, tickets_per_hour 0.5, social_delay 5m, mentions_per_hour 0.1, " +
				"baseline_mentions_per_hour 0.002, refund_share 0.5, refund_delay 3d.",
			PlayerSees: "The business observables <segment>.tickets and social, the notices support_tickets, " +
				"social_spike and refund_requested, and refund entries in the ledger.",
		},
	}
}
