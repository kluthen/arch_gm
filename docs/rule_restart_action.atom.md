---
id: rule_restart_action
status: STABLE
type: RULE
human_name: Action: restart a box
tags: [v0.1, catalogue, actions]
parents:
  - [[req_simplest_catalogue]]
layer: BUSINESS
version: 0.5
priority: 2
dependents:
  - [[rule_restart_on_a_site_box]]
---

# Action: restart a box

## INTENT
The first response to a box in trouble: turn it off and on again.

## THE RULE / LOGIC
restart targets a box and takes no parameters; it is not offered on an encrypted or restoring box, and one queued when the box became so fails with action_failed, reason encrypted or restoring. The box goes restarting for its boot_time, then up with an empty backlog. It costs no money directly. On a site box, a restart from afar needs the box reachable from the player and able to answer (powered, with a working power supply, its array not lost), and otherwise is accepted and fails with a notice; a restart by hand on site boots a box down for a failed part, which goes back down; as rule_restart_on_a_site_box states.

## TECHNICAL INTERFACE
Action kind restart, target a box id, params {}.

## EXPECTATION
A restarted box serves nothing for its boot_time, then serves again with an empty backlog; the ledger is unchanged by the action itself. A remote restart of an unreachable site box fails with an action_failed notice.
