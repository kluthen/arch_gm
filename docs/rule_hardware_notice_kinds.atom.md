---
id: rule_hardware_notice_kinds
status: DRAFT
layer: BUSINESS
version: 0.4
human_name: Notices of hardware actions
dependents:
  - [[specification_ui_notice_wording]]
  - [[specification_v04_view_documents]]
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
New notice kinds, outcomes of the player's actions, each with the fields it is worded from: arrived_on_site; parts_delivered; part_swapped; part_installed; line_installed (an internet line the provider installed after its lead time); rebuild_started; rebuild_finished; rebuild_failed, with its cause: unreadable_sector, member_failed or replacement_failed; reinstall_finished; ticket_opened; ticket_updated (a known incident); ticket_resolved, with the ticket's status (resolved, no fault found, known incident); action_failed, with its reason (unreachable, no_replacement, array_ok). A failure itself produces no notice. rebuild_failed comes wherever the site: for member_failed on the tick of the failure that loses the array, after any data_lost; for replacement_failed on the tick a disk the rebuild copies onto fails without losing the array; for unreadable_sector at the rebuild's scheduled end. A reinstall's start is announced by action_started, with up_at. Every notice naming a model carries model and model_label; one naming a part, part and part_label; one naming a supplier, supplier, supplier_kind and supplier_label. The ticket notices (ticket_opened, ticket_updated, ticket_resolved) carry ticket, the supplier's three fields, part, part_label and status; ticket_opened also carries expected_by. A known incident's ticket_resolved keeps status known_incident.

## TECHNICAL INTERFACE
The notices journal and the stream; every new notice's fields listed in the API schema.

## EXPECTATION
- A disk failure produces no notice; the swap that replaces it produces part_swapped.
- A rebuild hit by a URE ends with rebuild_failed, cause unreadable_sector; one whose array another member's failure loses halts at once with rebuild_failed, cause member_failed; one whose replacement disk fails with the array not lost halts at once with rebuild_failed, cause replacement_failed.
- A power supply installed from a spare produces part_installed; a line subscribed during play produces line_installed when the provider installs it.
