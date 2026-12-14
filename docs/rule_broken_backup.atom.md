---
id: rule_broken_backup
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
human_name: The broken backup
parents:
  - [[req_data_durability]]
tags: [v0.5,durability,events]
dependents:
  - [[specification_sim_losses]]
---

# The broken backup

## INTENT
Whether a backup works is hidden until a test or a restore, and its breaking is the game master's scripted event, never a random draw, because unfairness is the persona's boundary.

## THE RULE / LOGIC
A backup_broken event names a target, a data.<id> or an image.<box>: every policy on it, including any created while the event is active, makes unusable copies that report success. It is active from its time; revealed when a test or a restore meets a copy it made (a notice); ended when the player re-saves any policy on its target after it was revealed. Re-saving before the reveal changes nothing.

## TECHNICAL INTERFACE
Event kind backup_broken {target}.

## EXPECTATION
- Re-saving before the reveal does not fix it, after the reveal it does.
