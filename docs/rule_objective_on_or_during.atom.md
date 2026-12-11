---
id: rule_objective_on_or_during
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
human_name: Objectives at an instant or over a period
dependents:
  - [[specification_objective_mode]]
  - [[specification_ui_v03_store_slices]]
  - [[specification_v03_view_documents]]
tags: [v0.3, winning-losing, objectives]
parents:
  - [[req_winning_and_losing]]
---

# Objectives at an instant or over a period

## INTENT
An objective can say when it is judged: at one instant, or held over a whole period, so a game master can ask for a cushion during a hard month or a count at a deadline.

## THE RULE / LOGIC
Every objective except survive, account_renews and push_prospects_lost_at_most may take on: <instant> (judged at that instant) or during: {from, to} (held over a period), not both; survive, account_renews and push_prospects_lost_at_most take neither, and one written with on or during is refused; each kind has a default. At an instant keeps its meaning: the state after the last tick before it. A during objective is judged at every minute's end and after every cash batch in [from, to), fails at the first judging point where it does not hold, and is met when the period ends unbroken. An objective whose period had not ended, or whose instant had not come, when the game ended lost is unresolved; at the scenario's end every other objective resolves. Defaults: survive, the whole game; customer_count, on the end; keep_cash_above, during the whole game (its earlier meaning); mrr_at_least, on the end; customers_lost_at_most, during the whole game (with on: T, the period from the start to T); account_renews, the account's renewal; push_prospects_lost_at_most, the push's period. The player view states each objective's mode explicitly, its default filled in: on with its instant, or during with its from and to, never neither; survive and account_renews instead state how they are judged, over the whole game or at the renewal; push_prospects_lost_at_most states it is judged over its push: with the push's start and end once the push is announced, without them before.

## TECHNICAL INTERFACE
Objective {kind, params, on | during: {from, to}}; in the player view, each objective's on (instant) or during {from, to}, or for survive and account_renews judged: whole_game | renewal, and for push_prospects_lost_at_most judged: push with over {from, to} once the push is announced.

## EXPECTATION
- A customer_count objective during a week fails at the first minute's end in that week with fewer customers than at_least.
- A keep_cash_above with on is judged only at that instant.
- An objective with both on and during is refused.
- A survive or account_renews objective with on or during is refused.
- A scenario of objectives without on or during is judged exactly as before.
- An objective written without on or during shows its default mode in the player view: a keep_cash_above as during the whole game, an mrr_at_least as on the end.
