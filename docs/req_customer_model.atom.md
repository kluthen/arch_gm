---
id: req_customer_model
status: STABLE
type: REQUIREMENT
layer: BUSINESS
version: 0.3
priority: 1
human_name: Customer model
parents:
  - [[req_run_an_online_service]]
tags: [v0.1, customer-model]
dependents:
  - [[entity_customer_minute_inputs]]
  - [[module_customer_segment]]
  - [[req_full_customer_model]]
  - [[rule_acquisition_scaled_by_satisfaction]]
  - [[rule_base_churn_on_calendar_time]]
  - [[rule_churn_counted_by_cause]]
  - [[rule_customers_not_won_tracked]]
  - [[rule_dissatisfaction_churn_in_active_time]]
  - [[rule_no_traffic_no_satisfaction_change]]
  - [[rule_satisfaction_falls_fast_recovers_slowly]]
  - [[rule_whole_customers_through_accumulators]]
---

# Customer model

## INTENT
Customers who are served badly grow unhappy, unhappy customers leave and stop paying, and happy customers bring more: the simplest customer model that makes the core loop work, tunable by the game master without code, and the base the richer customer models are chosen beside, per segment.

## THE RULE / LOGIC
- A self-serve segment: small businesses on a subscription, all with the same price, activity pattern and journeys.
- State: customers N (an integer), satisfaction S in [0, 1], one accumulator per churn cause and one for acquisition (fractions of a customer), and customers not won.
- The model runs in the minute layer, on the minute's integrals, in this order: satisfaction, then churn, then acquisition (with signals after satisfaction and a marketing push's conversion last, when the segment has them). New customers count from the next tick.
- Every parameter is scenario data under the segment's trait blocks, with an engine default when omitted: satisfaction (initial in 0–1, adequacy in 0–1, fall_time 1m–30d, rise_time 1m–90d and at least fall_time); churn (threshold 0.05–0.95, base_per_month 0–0.5, dissatisfied_per_active_day 0–1); acquisition (per_month 0–10,000, threshold 0–0.95, independent_share 0–1, market_size at least the initial customers, none by default). The default values are first guesses awaiting calibration by playtests.
- Left out of this model, and chosen per segment as richer models beside it: worst-episode memory, grievances, word-of-mouth diffusion, reputation, contracts and signals such as tickets. A segment that names only these simplest models plays as this model says.

## TECHNICAL INTERFACE
Segment trait models asymmetric_stock (satisfaction), linear_hazard (churn), steady_rate (acquisition). The player sees the customer count, MRR and the customers_lost / customers_won notices; the result reports customers by cause and customers not won; satisfaction appears only in the omniscient view.

## EXPECTATION
- Customers are never negative; satisfaction stays in [0, 1].
- Tests cover: no satisfaction change in a minute without traffic; dissatisfaction churn advancing only in active time; whole customers only, counted by cause; accumulators starting at one half.
