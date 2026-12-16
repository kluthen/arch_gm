---
id: req_box_states
status: STABLE
version: 0.5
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
  - [[rule_restoring_box_state]]
  - [[rule_site_box_states]]
  - [[specification_sim_boxes_api]]
  - [[specification_sim_boxes_state_route]]
  - [[specification_sim_boxlife]]
  - [[specification_sim_boxlife_api]]
layer: BUSINESS
---

# Box states

## INTENT
A box's condition decides whether it serves. Its states and transitions are fixed, so crashes, recoveries, restarts and resizes interact predictably.

## THE RULE / LOGIC
| State | Serves | Billed | Entered by | Left by |
|---|---|---|---|---|
| up | yes | yes (a box with no site); never (a site box) | start of game; end of a restart, resize or recovery | crash, out of memory, restart, resize; on a site, a failed part the box needs, a lost array, its site's power off |
| down | no | yes (a box with no site); never (a site box) | crash event; ransomware encrypting it, on a site or not (down until an image restore or a reinstall ends); on a site: every power supply of the box failed, its array lost, its site's power off, and during a reinstall | auto-recovery to up (if the crash has one), restart, resize; on a site, the box boots (to restarting) when power returns or the failed part is replaced, and goes up after a reinstall's boot |
| restarting | no | yes (a box with no site); never (a site box) | restart action, out of memory; on a site, power returning, a power supply swap that restores the box, the end of a reinstall | boot time elapsed to up, or back to down if a part the box needs has failed; a player restart or resize during an out-of-memory restart replaces it |
| resizing | no | yes, at the new size (only a box with no site resizes) | resize action | boot time elapsed to up, at the new size |
| restoring | no | yes (a box with no site); never (a site box) | a full or point-in-time restore of its data; an image restore or a reinstall, offered only on a server or database box down for a lost array or encryption | the end of the restore (an image restore or a reinstall then boots the box); a power loss or a failed restore puts the box back in the state it had before |

Entering any state other than up drops the box's backlog, so a box always comes back up empty. Auto-recovery brings a crashed box back up exactly its recover_after after the crash; that delay includes the reboot. An encrypted box cannot run: a restart is not offered on it, a power return does not boot it, and only the end of an image restore or a reinstall clears it. Restart and resize are not offered on an encrypted or restoring box. A partial restore leaves the box serving. Hardware adds no state: the reason a box is down or does not serve is the omniscient view's cause.

## TECHNICAL INTERFACE
A box's state is shown in the omniscient view; the player view hides it unless the player's own action is in progress on the box. The box state is a string in the API, the stream and the UI's types; its known values are up, down, restarting and resizing.

## EXPECTATION
Tests cover every transition in the table, including a restart issued during an auto-recovery wait and one issued during an out-of-memory restart.
