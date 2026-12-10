---
id: rule_renewal_by_draw
status: DRAFT
version: 0.3
priority: 2
human_name: A renewal is a draw against a probability
parents:
  - [[req_contract_segments]]
tags: [v0.3, customer-model, contracts, randomness]
dependents:
  - [[specification_contract_account_state]]
  - [[specification_contract_renewal_step]]
type: RULE
layer: BUSINESS
---

# A renewal is a draw against a probability

## INTENT
A renewal stays uncertain, so the player hedges rather than computes, and the odds, not the draw, are what the player's service changes. This settles a tension between practising under uncertainty and randomness that feels unfair: the draw is fixed by the scenario's seed, the account manager warns ahead, and the game master sees the odds.

## THE RULE / LOGIC
Under the renewal model logistic_renewal, each account's renewal falls at its current term's start plus term_months calendar months (the day of the month clamped to that month's last day), and is decided in the queue phase of that tick, before scenario events. R_term is the mean of the segment's remembered satisfaction, taken at each minute's end, over the minutes of the current term in which the segment's weighted exposure was at least 1e-9 (someone used the service); the remembered satisfaction itself if the term has had none; the renewal reads R_bar = half of R_term plus half of the remembered satisfaction now, how the whole term went and how it ends. The probability is p = renew_base / (1 + exp(-steepness x (R_bar - threshold))). The draw u is the next value in [0, 1) of the account's own random stream (renewal:<segment>:<account>), one value per renewal in order; the account renews if u is below p. Defaults and ranges: renew_base 0.95 (0 to 1), steepness 15 (1 to 50), threshold 0.70 (0.05 to 0.95). With these, p is about 0.86 at R_bar 0.85, 0.45 at 0.70 and 0.05 at 0.50.

## TECHNICAL INTERFACE
Renewal trait model logistic_renewal, parameters renew_base, steepness, threshold, notice_ahead; random stream renewal:<segment>:<account>.

## EXPECTATION
- The same scenario and seed draw the same value for each renewal, whatever the player does; the player's play changes only p.
- A renewal due on the 31st of a month with 30 days falls on the 30th.
