---
id: rule_omniscient_view_author_only
status: STABLE
type: RULE
priority: 2
human_name: The omniscient view is for authors only
tags: [v0.1, access, visibility]
layer: BUSINESS
version: 0.1
parents:
  - [[req_access_model]]
dependents:
  - [[specification_omniscient_lanes_block]]
---

# The omniscient view is for authors only

## INTENT
No player can see hidden state, even by asking for it.

## THE RULE / LOGIC
The server refuses the omniscient view (state, results and stream) unless it was started with --author, and always in playtest mode. The command line refuses it under ARCHGM_PLAYER_ONLY=1. The refusal is view_forbidden, naming the reason (player-only mode, a server without --author, or a playtest server); nothing else changes.

## TECHNICAL INTERFACE
--view omniscient, ?view=omniscient; error view_forbidden.

## EXPECTATION
A request for the omniscient view on a server without --author, or on a playtest server, is refused with view_forbidden.
