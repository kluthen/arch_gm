---
id: rule_player_action_replaces_pending_recovery
status: STABLE
tags: [v0.1, box-states]
parents:
  - [[req_box_states]]
dependents:
  - [[api_entry_state_access]]
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: A player's restart or resize replaces a pending recovery
---

# A player's restart or resize replaces a pending recovery

## INTENT
The player can always take a box back into their own hands, whatever the box was doing on its own.

## THE RULE / LOGIC
A restart or resize issued while a box waits for auto-recovery, or while it restarts after running out of memory, replaces it: the earlier completion no longer applies, and the box comes up when the player's action completes. Every state change invalidates the completions scheduled before it.

## TECHNICAL INTERFACE
The restart and resize actions.

## EXPECTATION
A restart during an auto-recovery wait brings the box up after its boot time, not at the recovery instant; the stale recovery has no effect.
