---
id: rule_journals_resume_exactly
status: STABLE
type: RULE
layer: BUSINESS
tags: [v0.2, api, session, journals]
version: 0.2
priority: 2
human_name: Journal reads resume exactly
parents:
  - [[req_session_operations]]
dependents:
  - [[api_session]]
---

# Journal reads resume exactly

## INTENT
A client that re-reads a journal after losing its connection can recover every entry it lacks, and hold none twice.

## THE RULE / LOGIC
Each entry of a journal (the notices, the ledger, the alert log) carries its index in that journal, counting from 1. A journal read since a tick returns the entries at or after that tick. A client that re-reads from a tick it already partly holds drops, by their index, the entries it already has.

## TECHNICAL INTERFACE
The notices, ledger and alert-log reads (GET /v1/games/{id}/notices, /ledger, /alert-log with since=<tick>): each entry's n; since inclusive.

## EXPECTATION
A read since tick t returns every entry stamped t or later and none stamped earlier; re-read with since after a reconnection, its entries dropped by index, a journal gives exactly the entries missed; the indexes of one journal run 1, 2, 3 without a gap or a repeat.
