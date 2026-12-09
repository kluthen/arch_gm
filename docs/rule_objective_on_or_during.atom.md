---
id: rule_objective_on_or_during
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
human_name: Objectives at an instant or over a period
dependents: []
tags: [v0.3, winning-losing, objectives]
parents:
  - [[req_winning_and_losing]]
---

# Objectives at an instant or over a period

## INTENT
An objective can say when it is judged: at one instant, or held over a whole period, so a game master can ask for a cushion during a hard month or a count at a deadline.

## THE RULE / LOGIC
Every objective except account_renews may take on: <instant> (judged at that instant) or during: {from, to} (held over a period), not both; account_renews takes neither; each kind has a default. At an instant keeps its meaning: the state after the last tick before it. A during objective is judged at every minute's end and after every cash batch in [from, to), fails at the first judging point where it does not hold, and is met when the period ends unbroken. An objective whose period had not ended, or whose instant had not come, when the game ended lost is unresolved; at the scenario's end every other objective resolves. Defaults: survive, the whole game; customer_count, on the end; keep_cash_above, during the whole game (its earlier meaning); mrr_at_least, on the end; customers_lost_at_most, during the whole game (with on: T, the period from the start to T); account_renews, the account's renewal.

## TECHNICAL INTERFACE
Objective {kind, params, on | during: {from, to}}; each objective's on or during in the player view.

## EXPECTATION
- A customer_count objective during a week fails at the first minute's end in that week with fewer customers than at_least.
- A keep_cash_above with on is judged only at that instant.
- An objective with both on and during is refused.
- A scenario of objectives without on or during is judged exactly as before.
