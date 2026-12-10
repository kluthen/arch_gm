---
id: rule_hardware_notice_kinds
status: DRAFT
layer: BUSINESS
version: 0.4
human_name: Notices of hardware actions
dependents: []
type: RULE
priority: 2
tags: [v0.4, notices, hardware, repairs]
parents:
  - [[req_hardware_player_view]]
  - [[rule_notice_kinds]]
---

# Notices of hardware actions

## INTENT
The player hears the outcome of what they did, never of what happened to the hardware unprompted.

## THE RULE / LOGIC
New notice kinds, outcomes of the player's actions, each with the fields it is worded from: arrived_on_site; parts_delivered; part_swapped; part_installed; line_installed (an internet line the provider installed after its lead time); rebuild_started; rebuild_finished; rebuild_failed (the array lost to an unreadable sector); reinstall_finished; ticket_opened; ticket_resolved, with the ticket's status (resolved, no fault found, known incident); action_failed, with its reason (unreachable, no_replacement, array_ok). A failure itself produces no notice.

## TECHNICAL INTERFACE
The notices journal and the stream; every new notice's fields listed in the API schema.

## EXPECTATION
- A disk failure produces no notice; the swap that replaces it produces part_swapped.
- A rebuild hit by a URE ends with rebuild_failed.
- A power supply installed from a spare produces part_installed; a line subscribed during play produces line_installed when the provider installs it.
