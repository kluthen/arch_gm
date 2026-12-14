---
id: rule_ransomware_event
status: STABLE
layer: BUSINESS
type: RULE
version: 0.5
priority: 2
human_name: Event: ransomware
tags: [v0.5,durability,events]
parents:
  - [[req_data_durability]]
dependents: []
---

# Event: ransomware

## INTENT
What survives an attacker with credentials: locked copies and offline disks.

## THE RULE / LOGIC
ransomware loses every data and every copy except copies under an object lock and carried removable disks, and encrypts every server and database box, down until its image is restored or it is reinstalled. The player gets a notice with a ransom note.

## TECHNICAL INTERFACE
Event kind ransomware.

## EXPECTATION
- After ransomware only locked copies and carried disks remain usable.
