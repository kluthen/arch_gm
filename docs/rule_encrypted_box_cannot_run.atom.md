---
id: rule_encrypted_box_cannot_run
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_recovery_record]]
  - [[specification_v05_durability_view]]
priority: 2
human_name: An encrypted box cannot run
tags: [v0.5,durability,ransomware,box-states]
---

# An encrypted box cannot run

## INTENT
Ransomware must leave a box down whatever else happens.

## THE RULE / LOGIC
An encrypted box, on a site or in the cloud, cannot run and does not answer: a restart is not offered, a power return does not boot it, and only the end of an image restore or a reinstall clears it. Its cause is shown as encrypted. Restart and resize are not offered on an encrypted or restoring box, and one already queued when the box became so fails with the reason encrypted or restoring.

## TECHNICAL INTERFACE
Box cause encrypted; action-failed reasons encrypted, restoring.

## EXPECTATION
- A restart and a power return leave an encrypted box down.
