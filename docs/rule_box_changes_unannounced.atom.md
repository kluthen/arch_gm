---
id: rule_box_changes_unannounced
status: STABLE
version: 0.4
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
Nothing that happens to a box or a part unprompted (a crash, running out of memory, a recovery, a part failing, a power cut, a network outage) produces a notice. The player learns of it only through what they can see and through the alert rules they set.

## TECHNICAL INTERFACE
The notices journal.

## EXPECTATION
A crash, an out-of-memory kill, an auto-recovery, a part failure, a power cut and a network outage emit no notice.
