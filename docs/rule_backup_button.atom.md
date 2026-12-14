---
id: rule_backup_button
status: STABLE
human_name: The backup button
tags: [v0.5,durability,actions]
parents:
  - [[req_access_model]]
  - [[req_data_durability]]
dependents: []
version: 0.5
priority: 2
type: RULE
layer: BUSINESS
---

# The backup button

## INTENT
Sometimes the player wants a copy now, before a risky change or to try a policy.

## THE RULE / LOGIC
backup runs a policy now, outside its schedule, with all its settings. It is a player action under the access model's rules, listed in the availability of actions and unlockable as any other.

## TECHNICAL INTERFACE
Action backup {policy}.

## EXPECTATION
- backup starts a run of the named policy at once; a watcher is refused as for any action.
