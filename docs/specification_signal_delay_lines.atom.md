---
id: specification_signal_delay_lines
status: REVIEW
type: SPECIFICATION
version: 0.3
priority: 2
human_name: The signals' delay lines
parents:
  - [[req_signals_without_monitoring]]
  - [[rule_refund_requests]]
  - [[rule_signal_delays_fixed]]
  - [[rule_social_spike]]
  - [[rule_state_encoded_only_when_present]]
  - [[rule_support_tickets_notice]]
dependents: []
layer: ARCHITECTURE
tags: [v0.3, customer-model, signals, state-encoding]
---

# The signals' delay lines

## INTENT
What a business hears of bad service waits in the state for its fixed delay and arrives in whole tickets, mentions and refunds, so the lag reads the same in every game and survives a save.

## THE RULE / LOGIC
- The signals stage of a segment's minute (specification_segment_minute_pipeline) runs its signals model; none does nothing. Under delayed_signals, with b and f_s as for satisfaction and n the segment's customers (self_serve) or its active accounts' users (contract), a push's visitors never among them:
  - Each of tickets and mentions has a delay line: a ring of float64 amounts, one slot per minute of its delay (ticket_delay, social_delay, in whole minutes), the slot of minute m being m modulo the ring's length, so no head is stored. At minute m the stage first takes the slot's amount, put there one delay earlier, and clears it; then it writes into that slot the amount due one delay later: n x f_s x b x tickets_per_hour / 60 for tickets; n x f_s x b x mentions_per_hour / 60 plus n x baseline_mentions_per_hour / 60 for mentions.
  - What arrives adds to the signal's accumulator, one per signal per segment, starting at one half; its whole part arrives and leaves it.
  - Arrivals are kept per minute in 60-slot windows: per segment its tickets, and one company-wide for mentions, every delayed_signals segment's added in. <segment>.tickets and social are their sums (specification_signal_observables); the last 15 slots of the mentions window are the spike's count.
  - support_tickets: per segment, the minute tickets last arrived, the minute of its last notice and the tickets since it. At a minute with tickets, a notice when none arrived in the 60 minutes before, or when its last notice is at least 60 minutes old; its count is the tickets since the last notice, its since the minute counting began, the minute after the last notice (the start for the first).
  - social_spike: checked in the stage when that segment's mentions arrive (at least one), against the company's baseline then (every active delayed_signals segment's n times its baseline_mentions_per_hour, over 4), when the last spike is at least 6 hours old: 3 mentions and three times the baseline in the last 15 minutes damage the reputation by spike_damage at once, so the segments after it in the minute feel it, and give the notice with mentions.
  - Refunds, self_serve only: at the churn stage, the minute's customers lost unhappy times refund_share add to the segment's refund accumulator (starting at one half); its whole part becomes requests due refund_delay after the minute's end, appended to the segment's list of (due tick, count). At the signals stage of the first minute end at or after their due tick, the due requests are booked: one refund entry for their count times the month's price (annual_price / 12 rounded down to the micro-unit under a yearly plan), one refund_requested notice with segment, count and amount, and the tick's cash checks run as for any entry outside a batch (specification_daily_batch_queue_entry): one entry and one notice per segment and minute, not one per request.
- Delays are whole scenario parameters, never draws; ticket_delay and social_delay are whole minutes, stage 3 refusing any other with not_whole_minute.
- A segment kind may set its own defaults for the model's parameters: contract's delayed_signals defaults to ticket_delay 10m, tickets_per_hour 0.05, no mentions (mentions_per_hour and baseline_mentions_per_hour 0) and no refunds (refund_share 0), social_delay and refund_delay keeping the model's; stage 3 refuses a refund_share above 0 on a contract segment with refund_on_contract.
- Encoding: an optional section, present when a segment has delayed_signals, registered after the sections before it. For each such segment in scenario order: its tickets and mentions rings (lengths fixed by the scenario, no prefix), their accumulators, its tickets window, its support_tickets state, its refund accumulator and its refund list (length-prefixed); then the company's mentions window and its last spike's tick (-1 for none). The reputation keeps its own section.

## TECHNICAL INTERFACE
internal/customers/signals.go: delay lines, accumulators, windows and the notice rules; internal/content/delayed_signals.go and internal/content/no_signals.go: the signals models' entries; internal/sim/market/market_front.go: the signals stage's hook and refunds at the churn stage; internal/sim/market/signals.go: the stage's work; internal/sim/market_sections.go: the section's registration.

## EXPECTATION
- A crash at 11:00 with ticket_delay 30m gives the segment's first tickets at 11:30.
- A scenario whose segments all have signals none encodes byte for byte as before and emits no signal notice.
- A spike in the first segment of a minute lowers the reputation the second segment's acquisition reads in that minute.
- A state saved mid-delay restores to the same arrivals at the same minutes.
