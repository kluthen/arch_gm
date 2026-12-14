---
id: rule_what_a_backup_holds
status: STABLE
version: 0.5
priority: 2
human_name: What a backup holds, by box kind
dependents: []
type: RULE
layer: BUSINESS
tags: [v0.5,durability,backups]
parents:
  - [[req_data_durability]]
---

# What a backup holds, by box kind

## INTENT
Every box kind has something worth backing up, and what it holds decides what a restore brings back.

## THE RULE / LOGIC
A database's copy holds its data (full, incremental or its change log) or its image (its installed state without the data). Object storage's copy holds its data (static files) or the copies it holds (a second copy of other backups). A server's copy holds its image (its installed state). Restoring data brings back the data as at the copy's point; writes since are lost. Restoring an image brings a lost or encrypted box back up, a database empty of its data. Backups apply to every box kind.

## TECHNICAL INTERFACE
Policy field what: data.<id>, image.<box>, copies.<policy>.

## EXPECTATION
- A policy may name a database's data, a server's image, and another policy's copies.
