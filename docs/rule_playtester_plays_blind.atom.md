---
id: rule_playtester_plays_blind
status: DRAFT
layer: BUSINESS
human_name: The playtester plays blind
tags: [v0.1, playtest, access]
parents:
  - [[req_playtest]]
type: RULE
version: 0.1
priority: 2
dependents:
  - [[specification_playtest_launch]]
---

# The playtester plays blind

## INTENT
The playtester sees what a player sees and nothing more.

## THE RULE / LOGIC
The game is held by a server process outside the playtester's sandbox: the sandbox holds no save and no scenario, the player commands write no file, and the playtest server never hands out a save, the omniscient view or an author operation. The playtester's settings deny reading anything outside the sandbox (scenarios, test data, the spec tree, the docs, the server data directories, the playtest's own server directory) and allow only the archgm game commands and file writes in the sandbox. ARCHGM_PLAYER_ONLY=1 makes archgm refuse the omniscient view, the author and headless commands, and any server but the launcher's. The report records that it played blind.

## TECHNICAL INTERFACE
.claude/playtester.settings.json; ARCHGM_PLAYER_ONLY; the playtest server.

## EXPECTATION
From the sandbox, the omniscient view, author commands, other servers and files outside the sandbox are all refused.
