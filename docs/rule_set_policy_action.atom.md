---
id: rule_set_policy_action
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
dependents:
  - [[specification_scenario_policies]]
type: RULE
human_name: Action: set a policy
tags: [v0.5,durability,actions]
parents:
  - [[req_access_model]]
  - [[req_data_durability]]
---

# Action: set a policy

## INTENT
Creating, changing and deleting a policy is one action, and re-saving a policy is also the fix of a revealed broken backup.

## THE RULE / LOGIC
set_policy creates, changes or deletes a policy. It is a player action under the access model's rules, listed in the availability of actions and unlockable as any other.

## TECHNICAL INTERFACE
Action set_policy.

## EXPECTATION
- A policy created in play appears with its estimate and runs on schedule.
