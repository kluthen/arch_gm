---
id: rule_box_changes_unannounced
status: STABLE
version: 0.1
priority: 2
human_name: What happens to a box unprompted is never announced
dependents:
  - [[api_entry_state_access]]
  - [[entity_notice]]
tags: [v0.1, visibility, notices]
parents:
  - [[req_visibility_and_availability]]
type: RULE
layer: BUSINESS
---

# What happens to a box unprompted is never announced

## INTENT
The player learns of trouble the way an operator does: through what they watch, not through a message from the world.

## THE RULE / LOGIC
Nothing that happens to a box unprompted (a crash, running out of memory, a recovery) produces a notice. The player learns of it only through what they can see and through the alert rules they set.

## TECHNICAL INTERFACE
The notices journal.

## EXPECTATION
A crash, an out-of-memory kill and an auto-recovery emit no notice.
