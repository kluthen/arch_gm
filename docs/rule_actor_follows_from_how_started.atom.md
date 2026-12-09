---
id: rule_actor_follows_from_how_started
status: STABLE
layer: BUSINESS
priority: 2
human_name: The actor follows from how the process was started
parents:
  - [[req_access_model]]
dependents: []
type: RULE
version: 0.1
tags: [v0.1, access]
---

# The actor follows from how the process was started

## INTENT
Without accounts, roles are fixed by how a process starts, and cannot be widened from inside.

## THE RULE / LOGIC
Nobody grants roles. ARCHGM_PLAYER_ONLY=1 removes author for that process and every process it starts, and cannot be lifted from inside. A server started with --author serves author operations for its whole life; restarted without the flag, it refuses them to new requests, while open streams keep the view they were opened with until they close. A server started in playtest mode can never serve author operations.

## TECHNICAL INTERFACE
ARCHGM_PLAYER_ONLY; archgm serve --author, --playtest.

## EXPECTATION
A child process of a player-only process is player-only too; a server restarted without --author refuses author operations.
