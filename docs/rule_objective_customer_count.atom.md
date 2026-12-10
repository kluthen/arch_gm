---
id: rule_objective_customer_count
status: STABLE
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
human_name: Objective: customer count
tags: [v0.1, winning-losing, objectives]
dependents:
  - [[rule_customer_count_objective_is_a_floor]]
  - [[rule_objective_customer_count_per_segment]]
parents:
  - [[req_winning_and_losing]]
---

# Objective: customer count

## INTENT
Keep enough customers.

## THE RULE / LOGIC
customer_count takes at_least (an integer), an optional segment (then it counts that segment's customers, a contract segment's active accounts; without it, every segment's), and either on (an instant, the scenario's end by default; it may equal the end) or during {from, to} (a period), not both. The customers at the instant on are those of the state after the last tick before on; an on equal to the start, which has no tick before it, is judged after tick 0, whose state still has the starting customers. Judged on, it is met if those customers are at least at_least, and failed if they are fewer. Judged during, it fails at the first judging point of the period (a minute's end, or after a batch of cash entries) with fewer customers than at_least, and is met when the period ends unbroken.

## TECHNICAL INTERFACE
Objective {kind: customer_count, params: {at_least, segment?, on? | during: {from, to}?}}.

## EXPECTATION
With at_least 8 and 7 customers at the instant on, the objective fails and the game ends, lost. With on equal to the start, it is judged after tick 0 against the starting customers. With a segment, only that segment's customers count. During a week, it fails at the first judging point in that week with fewer customers than at_least.
