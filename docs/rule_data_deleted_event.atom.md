---
id: rule_data_deleted_event
status: STABLE
type: RULE
version: 0.5
priority: 2
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_losses]]
layer: BUSINESS
human_name: Event: data deleted
tags: [v0.5,durability,events]
---

# Event: data deleted

## INTENT
An operator's mistake, and the mirror that copies it.

## THE RULE / LOGIC
data_deleted is an operator's mistake: one data lost, whole or a share; copies elsewhere are untouched; every disk of an array alike, since a mirror copies the deletion. The player learns of it by a notice (the team knows what it ran), unless it is a slow corruption.

## TECHNICAL INTERFACE
Event kind data_deleted {data, share, noticed}.

## EXPECTATION
- A mirrored array does not protect from a deletion.
