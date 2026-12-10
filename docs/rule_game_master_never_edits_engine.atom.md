---
id: rule_game_master_never_edits_engine
status: STABLE
layer: BUSINESS
version: 0.4
human_name: The game master never edits engine code
parents:
  - [[req_scenario_authoring]]
dependents: []
type: RULE
priority: 2
tags: [v0.1, authoring, game-master]
---

# The game master never edits engine code

## INTENT
Scenarios and hardware models stay data; the engine changes only through its own development.

## THE RULE / LOGIC
The game master never edits engine code. It writes scenarios and hardware models, which are data. A scenario that needs a mechanic the catalogue lacks, or a part that needs a kind the engine does not have, is reported to the owner as a request, not worked around.

## TECHNICAL INTERFACE
The game master agent's instructions.

## EXPECTATION
A brief needing a missing mechanic produces a request to the owner, not an engine change.
