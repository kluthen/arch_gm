---
id: rule_restart_action
status: STABLE
type: RULE
human_name: Action: restart a box
tags: [v0.1, catalogue, actions]
parents:
  - [[req_simplest_catalogue]]
layer: BUSINESS
version: 0.1
priority: 2
dependents: []
---

# Action: restart a box

## INTENT
The first response to a box in trouble: turn it off and on again.

## THE RULE / LOGIC
restart targets a box and takes no parameters. The box goes restarting for its boot_time, then up with an empty backlog. It costs no money directly.

## TECHNICAL INTERFACE
Action kind restart, target a box id, params {}.

## EXPECTATION
A restarted box serves nothing for its boot_time, then serves again with an empty backlog; the ledger is unchanged by the action itself.
