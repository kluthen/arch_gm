---
id: rule_policy_targets
status: STABLE
type: RULE
layer: BUSINESS
tags: [v0.5,durability,policy]
parents:
  - [[req_data_durability]]
version: 0.5
priority: 2
human_name: Where a policy writes
dependents:
  - [[specification_scenario_policies]]
---

# Where a policy writes

## INTENT
A copy next to the original dies with it; where copies go is the heart of the lesson.

## THE RULE / LOGIC
A policy has one to three targets, written in order: the first from the source, the others copied from the first. A target is an object storage box (cloud or NAS), another database box, the source's own box (a local copy: fast, lost with it), or a site box's removable disks. A copy on a database box uses that box's capacity.

## TECHNICAL INTERFACE
Policy where; removable.<box>.

## EXPECTATION
- A copy on the source's own box is lost with the box.
