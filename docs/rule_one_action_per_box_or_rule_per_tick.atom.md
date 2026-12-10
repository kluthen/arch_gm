---
id: rule_one_action_per_box_or_rule_per_tick
status: STABLE
type: RULE
version: 0.4
priority: 2
human_name: One action per box or rule per tick
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[api_hardware_action_entries]]
  - [[api_session]]
layer: BUSINESS
tags: [v0.1, determinism, actions]
---

# One action per box or rule per tick

## INTENT
An action the game accepts always applies; nothing accepted is refused later, and an outcome that depends on hidden state comes back as a notice.

## THE RULE / LOGIC
An action is checked when it is submitted, against the state at tick n and the actions already accepted for tick n. At most one action per target (a box, a site, a part, or the offer an answer names), and one alert action per rule, may be stamped with a given tick, and the limit on alert rules counts the rules already set for that tick. A second action on the same target or rule is rejected with already_pending and not logged; the first one stands.

## TECHNICAL INTERFACE
Error code already_pending on act and on the alert actions.

## EXPECTATION
A second action on the same box, site or part, a second answer to the same offer, or a second alert action on the same rule, in one tick is refused with already_pending; every accepted action applies.
