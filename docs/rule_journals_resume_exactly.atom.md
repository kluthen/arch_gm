---
id: rule_journals_resume_exactly
status: DRAFT
type: RULE
layer: BUSINESS
tags: [v0.2, api, session, journals]
version: 0.2
priority: 2
human_name: Journal reads resume exactly
parents:
  - [[req_session_operations]]
dependents: []
---

# Journal reads resume exactly

## INTENT
A client that re-reads a journal after losing its connection gets every entry it lacks, and none twice.

## THE RULE / LOGIC
Each entry of a journal (the notices, the ledger, the alert log) carries its index in that journal, counting from 1. A journal read since a tick returns the entries after that tick, not those at it.

## TECHNICAL INTERFACE
The notices, ledger and alert-log reads (GET /v1/games/{id}/notices, /ledger, /alert-log with since=<tick>): each entry's n; since exclusive.

## EXPECTATION
A read since tick t returns no entry stamped t or earlier; the indexes of one journal run 1, 2, 3 without a gap or a repeat.
