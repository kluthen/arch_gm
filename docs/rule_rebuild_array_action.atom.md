---
id: rule_rebuild_array_action
status: DRAFT
layer: BUSINESS
version: 0.4
human_name: Action: rebuild an array
parents:
  - [[req_hardware_repairs]]
  - [[rule_rebuild_window]]
dependents: []
type: RULE
priority: 2
tags: [v0.4, actions, repairs, raid]
---

# Action: rebuild an array

## INTENT
The player decides when to open the window of risk, which keeps the lesson visible.

## THE RULE / LOGIC
rebuild_array targets a site box and takes no parameters. It is available when no rebuild or reinstall the player started is in progress on the box; one in progress runs to its scheduled end, except a rebuild that a disk failure halts: a failure that loses its array, or that of a disk it copies onto. It needs no hands: it is possible with the player on site, or from afar when the box is reachable from the player and powered (its console, not its system), a lost array's reinstall included; otherwise it is accepted and fails with action_failed, reason unreachable. The listing never depends on it. It starts a rebuild if a replaced member awaits one, or a reinstall if the array is lost and every failed member has been replaced; otherwise it does nothing, with a notice saying why. Rebuilds never start on their own after a swap.

## TECHNICAL INTERFACE
Action kind rebuild_array, target a box id, params {}; notices rebuild_started, rebuild_finished, rebuild_failed, reinstall_finished, action_failed {reason: array_ok | no_replacement | unreachable}.

## EXPECTATION
- rebuild_array on an array with nothing to rebuild changes nothing and gives action_failed with reason array_ok.
- A swap with no rebuild_array leaves the array degraded for the rest of the game.
