---
id: rule_backup_policy
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
dependents:
  - [[specification_scenario_policies]]
  - [[specification_state_durability_section]]
  - [[specification_ui_v05_durability_slices]]
human_name: The backup policy
tags: [v0.5,durability,policy]
parents:
  - [[req_data_durability]]
---

# The backup policy

## INTENT
The policy is the centre of the part: what, when, how often, where, for how long, and what it costs, shown before the player saves it.

## THE RULE / LOGIC
A policy has an id and says what it protects (a data, a box's image, or the copies another policy made, the 3-2-1 rule's other medium or off-site copy), its kind, its schedule (every, from 1 hour to 7 days, at a UTC time), where it writes (one to three targets), its retention, an optional object lock, an optional throttle, optional testing and optional carrying. A scenario may declare policies and existing copies in its starting state; the player creates, changes and deletes them in play. There are at most 16 policies. A run that would start while the policy's previous one still runs is skipped and reported.

## TECHNICAL INTERFACE
Scenario policies {id, what, kind, full_every, every, at, where, retention, object_lock, throttle_mb_s, test_every, test_into, carry_to}; action set_policy.

## EXPECTATION
- A policy can be created, changed and deleted in play; a skipped run is reported.
