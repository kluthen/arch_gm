---
id: req_box_states
status: STABLE
version: 0.1
human_name: Box states
parents:
  - [[req_run_an_online_service]]
type: REQUIREMENT
priority: 1
tags: [v0.1, box-states]
dependents:
  - [[api_entry_state_access]]
  - [[module_simulation]]
  - [[rule_player_action_replaces_pending_recovery]]
  - [[rule_site_box_states]]
layer: BUSINESS
---

# Box states

## INTENT
A box's condition decides whether it serves. Its states and transitions are fixed, so crashes, recoveries, restarts and resizes interact predictably.

## THE RULE / LOGIC
| State | Serves | Billed | Entered by | Left by |
|---|---|---|---|---|
| up | yes | yes | start of game; end of a restart, resize or recovery | crash, out of memory, restart, resize |
| down | no | yes | crash event | auto-recovery to up (if the crash has one), restart, resize |
| restarting | no | yes | restart action, out of memory | boot time elapsed to up; a player restart or resize during an out-of-memory restart replaces it |
| resizing | no | yes, at the new size | resize action | boot time elapsed to up, at the new size |

Entering any state other than up drops the box's backlog, so a box always comes back up empty. Auto-recovery brings a crashed box back up exactly its recover_after after the crash; that delay includes the reboot.

## TECHNICAL INTERFACE
A box's state is shown in the omniscient view; the player view hides it unless the player's own action is in progress on the box.

## EXPECTATION
Tests cover every transition in the table, including a restart issued during an auto-recovery wait and one issued during an out-of-memory restart.
