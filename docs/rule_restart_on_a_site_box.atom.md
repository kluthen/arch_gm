---
id: rule_restart_on_a_site_box
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.4
human_name: Restarting a site box needs to reach it
tags: [v0.4, actions, sites]
parents:
  - [[req_hardware_repairs]]
  - [[rule_restart_action]]
priority: 2
dependents: []
---

# Restarting a site box needs to reach it

## INTENT
Turning a box off and on again from afar needs a way to it and a box able to answer, and a failed remote restart never tells a dead server from a dead switch.

## THE RULE / LOGIC
restart on a site box, from afar, needs the box reachable from the player and able to answer: powered, with a working power supply, its array not lost. Otherwise it is accepted and fails with action_failed, reason unreachable ("could not reach App server"), whichever the cause. The player on site restarts by hand: a box down for a failed part boots and goes back down, since a restart clears a crash, not its cause. Remote hands do not restart boxes.

## TECHNICAL INTERFACE
Action kind restart; notice action_failed {reason: unreachable}.

## EXPECTATION
- A remote restart of an office server while the office line is down, or while its only power supply has failed, is accepted, changes nothing, and gives action_failed with reason unreachable in both cases.
- On site, a restart of a box whose power supply failed boots it, and it goes back down.
