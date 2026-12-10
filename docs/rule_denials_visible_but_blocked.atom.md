---
id: rule_denials_visible_but_blocked
status: STABLE
version: 0.1
parents:
  - [[req_access_model]]
type: RULE
layer: BUSINESS
priority: 2
human_name: Denials are visible but blocked
tags: [v0.1, access]
dependents:
  - [[api_session]]
---

# Denials are visible but blocked

## INTENT
A refused caller always knows it was refused and why, and nothing changes.

## THE RULE / LOGIC
Every denial is visible but blocked: the operation exists and is refused with an error the caller can read, and nothing else changes. Two things are hidden instead of refused: unavailable actions, which are absent from the actions listing, and the UI on a playtest server, which is not found there (404), since nothing on the playtester's server is meant for anyone else. A request that changes a game that has ended is refused with game_ended, with the result. Denials are not logged beyond the command's own output, and there is no lockout.

## TECHNICAL INTERFACE
Error documents and command exit status 1; the actions listing; not found (404) for the UI on a playtest server.

## EXPECTATION
Every refused operation returns its error code and leaves the game and the save unchanged; an unavailable action is absent from the actions listing; a playtest server answers not found (404) for the UI.
