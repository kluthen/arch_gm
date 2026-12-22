---
id: specification_objective_mode
status: REVIEW
version: 0.4
priority: 2
human_name: An objective's mode and its judging points
parents:
  - [[rule_objective_account_renews]]
  - [[rule_objective_customer_count_per_segment]]
  - [[rule_objective_customers_lost_at_most]]
  - [[rule_objective_mrr_at_least]]
  - [[rule_objective_on_or_during]]
dependents: []
layer: ARCHITECTURE
tags: [v0.3, objectives]
type: SPECIFICATION
---

# An objective's mode and its judging points

## INTENT
Every objective is judged by one engine rule according to its mode, at an instant, over a period, over the whole game or at a renewal, so each kind says only what it measures and v0.1's three objectives judge exactly as before.

## THE RULE / LOGIC
- Each objective kind's registry entry declares the modes it takes and its default: on and during, with on: end by default (customer_count, mrr_at_least) or during the whole game (keep_cash_above, customers_lost_at_most); or a fixed mode taking neither, whole_game (survive), renewal (account_renews) or push (push_prospects_lost_at_most). Stage 3 refuses on and during together, and either on a kind taking neither.
- At load each objective's mode is resolved, its default filled in: on T; during [from, to), the whole game being [start, end); whole_game; renewal, with its segment's and account's indexes; push, with its marketing push event's index, its period the push's, from the event's tick to the end of the minute that converts its last arrivals (specification_push_prospects_lost_count). customers_lost_at_most with on: T is held as during [start, T). The game holds the resolved mode, from the scenario; the player view states each objective's mode, on, during or judged, defaults filled in, a mode written in the file shown as written (specification_v03_view_documents).
- A tick t is in a period when its instant, the start plus t seconds, lies in [from, to); the period's last tick is the last tick before to. Its judging points are its ticks at which the minute layer ran or the cash checks ran, and its last tick; nothing else is a judging point, so a loss at a renewal decided mid-minute counts at that minute's end.
- For a kind taking on and during, the kind says only whether its figure holds on a judgment's inputs; the engine applies the mode at the tick's game checks, on the state after the tick, objectives in index order as before. on: judged once, at its dated tick (the last tick before T, or tick 0), met if it holds, else failed. during: failed at the first judging point where it does not hold; met at the period's last tick if it held throughout. keep_cash_above during keeps v0.1's path: its failures inside the period come from the cash check's result (its floor applied only to checks at ticks in the period), so the failures of one tick keep their order.
- push is judged as during is, over its push's period: failed at the first judging point inside it where the kind's figure does not hold, met at the period's last tick if it held throughout.
- whole_game is judged as survive was. renewal is judged at the game checks of the tick at which its account's renewal is decided (specification_contract_renewal_step): met if renewed, failed if lost; the renewal judged is the account's first in the game for a file objective, the first after acceptance for one an offer adds.
- A judgment's inputs, added to the existing ones: customers and MRR, all segments and per segment; the balance; per segment, the customers lost since the start by cause (churn's for self_serve, accounts lost at renewal for contract); the renewals decided at this tick, each with its segment, account and outcome.
- customers_lost_at_most counts the losses inside its period: the state keeps, per such objective whose period starts after the start, its count of the losses it watches at the period's first tick, taken before that tick runs. Encoded in an optional section present when the scenario has an objective of a counting kind (its Counts, read from the kind's registry entry at load, never from a kind's name) whose period starts after the start, registered after the sections before it; the resolved modes need no encoding, the scenario giving them.
- At the end, every objective still pending resolves as before, except a renewal objective whose renewal was not decided, which is unresolved. An unresolved objective never costs the win: a game not lost is won at its last tick when no objective failed. It arises only with an objective an offer adds, as stage 3 requires a file account_renews' renewal inside [start, end) (renewal_outside_game).
- Objectives an offer adds take the next indexes (specification_offer_state), judged by the same rule.

## TECHNICAL INTERFACE
internal/registry/engine.go: the Objective entry's modes and default, and the judgment's inputs; internal/sim/result.go: the game checks; internal/scenario/types.go and internal/scenario/semantics.go: on and during in the file, the resolved mode and its stage-3 checks; internal/content/customer_count.go, keep_cash_above.go, survive.go, mrr_at_least.go, customers_lost_at_most.go, account_renews.go, push_prospects_lost_at_most.go: each kind's figure; internal/sim/conditions.go: the counts-since section and its presence; internal/sim/objectives.go: the modes applied to each objective, and the counts; internal/sim/market/push_objective.go: a push objective's period.

## EXPECTATION
- v0.1's three objectives judge on the same ticks with the same results: every golden replay reaches its checkpoints.
- A customer_count during a period fails at the first minute's end inside it with fewer customers than at_least.
- A customers_lost_at_most with on: T counts losses from the start to T.
- survive or account_renews written with on or during is refused.
