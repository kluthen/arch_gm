---
id: rule_customer_count_objective_is_a_floor
status: DRAFT
human_name: A customer count is a floor
type: RULE
version: 0.4
layer: BUSINESS
priority: 2
tags: [v0.4, player-character, objectives]
parents:
  - [[req_objective_wording]]
  - [[rule_objective_customer_count]]
dependents:
  - [[rule_guidance_customer_count_is_a_floor]]
  - [[rule_segment_customers_at_start_shown]]
  - [[rule_validator_warns_customer_count_above_start]]
---

# A customer count is a floor

## INTENT
A customer count asks the player to keep customers, not to win them (OW2).

## THE RULE / LOGIC
A customer_count objective's at_least is at most the segment's customers at the start (every segment's, without a segment), and it is worded "keep N of your M". The one exception is growth an offer in the scenario can bring, under the rule on growth objectives: such a count is worded "reach at least N", never "keep". Losses are better bounded with customers_lost_at_most, which acquisition cannot offset. So that words need no counting, the game gives each customer-count objective of, the customers at the start it is measured against, and floor, whether its at_least is at most of.

## TECHNICAL INTERFACE
Objective {kind: customer_count, params: {at_least, segment?}}; the segment's customers at the start; a customer-count objective's of and floor in the scenarios listing and the game's state.

## EXPECTATION
- A shipped scenario with 10 starting customers in a segment and no offer adding customers to it asks at most 10 of them, worded "keep at least N of your 10".
- A scenario asking more customers than the start with no offer able to add them gets the validator's warning.
- An objective of 8 customers in a segment that starts with 10 carries of 10 and floor true; one of 8 in a segment that starts with none carries of 0 and floor false.
