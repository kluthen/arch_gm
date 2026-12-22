---
id: specification_contract_renewal_step
status: REVIEW
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
human_name: The contract step: renewals
parents:
  - [[rule_daily_batch]]
  - [[rule_renewal_after_end_pending]]
  - [[rule_renewal_by_draw]]
  - [[rule_renewal_outcome]]
  - [[rule_renewal_outlook]]
priority: 2
tags: [v0.3, customer-model, contracts, economy]
dependents: []
---

# The contract step: renewals

## INTENT
Renewals, the account manager's reads and a term's invoices happen at their own instants through one queue entry that comes before the day's billing, so a net-0 renewal invoice is paid the same day and every renewal is decided from the state alone.

## THE RULE / LOGIC
- The contract step is a queue entry of the billing class, the contract step's kind, ranked before the billing's, derived from the state like every entry: the tick it is next due at is computed from the accounts, never encoded. It is due at every tick before the end tick at whose instant (the scenario's start plus the tick in seconds) an active account of an active contract segment has its renewal_upcoming notice, its renewal or an invoice of its current term to issue. On a tick where the 1st's billing or the daily batch is also due, the contract step applies first, so at 00:00 UTC it is the batch's first part as specification_daily_batch_queue_entry orders it; it books nothing, and the cash checks still run once, after the batch.
- Within the step, contract segments in scenario order, and in each its accounts in list order. For each active account, in this order: its renewal_upcoming notice if due, then its renewal if due, then, renewed, its new term's renewal_upcoming if already due, then the invoices of its current term whose issue instant has come, a renewed account's first invoice among them.
- renewal_upcoming is due at the renewal instant minus notice_ahead, or at the term's start when that is later (a term shorter than notice_ahead), or at tick 0 when that is at or before the start; with notice_ahead 0, on the renewal's own tick, before it. It is given for a renewal at or after the end too, when its notice falls inside the game. The outlook is computed then: R_bar from the account's R_term and the segment's R as they are, p from them, at_risk when p is below 0.5, else on_track. The account keeps that outlook for its current term; notice renewal_upcoming (info on track, warning at risk) with segment, account, renewal and outlook.
- A renewal is decided only on a tick before the end tick. R_bar = half R_term plus half the segment's R now; p by logistic_renewal's parameters; u is the account's stream's next value, counted in its renewals decided. Renewed when u is below p: the term restarts at the renewal instant (specification_contract_account_state); notice account_renewed (info) with segment, account and next_renewal. Otherwise lost: status lost, the tick and the cause, unhappy when R_bar is below threshold, other otherwise; the segment's customers, users and MRR recomputed; its accounts lost by cause grow by one; notice account_lost (critical) with segment, account and cause.
- An objective judged at a renewal reads that tick's decision at the tick's game checks (specification_objective_mode).
- A renewal at or after the end is never decided; the account ends the game with that renewal pending.
- An account's outcome, as the result reports it, segments in scenario order and accounts in list order, the first that applies: lost (with its cause); renewed, when a renewal was decided for it in the game; pending, when its current term's renewal_upcoming was given and its renewal not decided; in_term otherwise.
- The R the step reads is the one the last minute's end left: the queue phase runs before the tick's minute layer.

## TECHNICAL INTERFACE
internal/sim/queue.go: the contract step's entry kind in the billing class, ranked before the 1st's billing or the daily batch; internal/sim/tick.go: the queue phase's call; internal/sim/market/accounts_step.go: the step's planning (planContract), the step itself and its outlook; internal/sim/market/market_views.go: Game.AccountOutcomes(); internal/customers/contract.go: R_bar, the outlook and the lost cause; internal/content/logistic_renewal.go: the renewal model's p; internal/content/notice_kinds.go, internal/sim/market/accounts_step.go and internal/sim/notices.go: renewal_upcoming, account_renewed and account_lost.

## EXPECTATION
- An account whose term ends at 00:00 UTC is decided before that day's batch, and a net-0 invoice of its new term is paid in that same batch.
- The same scenario and seed draw the same u for an account's renewal whatever the player does; what the player changes is p.
- renewal_upcoming comes notice_ahead before the renewal, or at tick 0 when that instant is not after the start.
- A renewal at or after the end is not decided and draws nothing.
