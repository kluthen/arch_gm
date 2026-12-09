---
id: rule_saves_author_only
status: STABLE
type: RULE
version: 0.1
priority: 2
tags: [v0.1, access, saves]
parents:
  - [[req_access_model]]
layer: BUSINESS
human_name: Saves are authors' documents
dependents: []
---

# Saves are authors' documents

## INTENT
A save embeds the scenario and its events, so handing one to a player would spoil the game.

## THE RULE / LOGIC
Only an author may download a live game's save, create a game from a save or a scenario document, replay a save with verification, or step a save file. A server without --author refuses the save download and games from documents with author_only; a playtest server never serves them.

## TECHNICAL INTERFACE
GET /v1/games/{id}/save; POST /v1/games with {scenario_document} or {save}; error author_only.

## EXPECTATION
A save download on a server without --author is refused with author_only.
