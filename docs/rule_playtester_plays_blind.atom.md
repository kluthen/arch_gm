---
id: rule_playtester_plays_blind
status: STABLE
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
Nothing of the repository or the account reaches the playtest session beyond what the launcher hands it: its working directory is a sandbox outside the repository, holding only the briefing; the playtester's definition, its skills and its settings reach it through its command line; no other setting source is loaded, and no MCP server or claude.ai connector is available. The game is held by a server process outside the sandbox: the sandbox holds no save and no scenario, the player commands write no file, and the playtest server never hands out a save, the omniscient view or an author operation. The playtester's settings allow only the archgm game commands and file writes in the sandbox, and deny reading the scenarios, the test data, the spec tree, the docs, the server data directories and the playtest's own server directory. ARCHGM_PLAYER_ONLY=1 makes archgm refuse the omniscient view, the author and headless commands, and any server but the launcher's. This is isolation by construction and by trust, not a security boundary: it rests on the playtester not trying to escape. The report records that it played blind.

## TECHNICAL INTERFACE
The playtest launcher's session command: working directory the sandbox, --settings .claude/playtester.settings.json, --setting-sources empty, --strict-mcp-config with no MCP configuration, ENABLE_CLAUDEAI_MCP_SERVERS=false, ARCHGM_PLAYER_ONLY=1, ARCHGM_SERVER; the playtest server.

## EXPECTATION
The session starts in a sandbox outside the repository, with the launcher's settings as its only setting source and no MCP server; from it, the omniscient view, author commands and other servers are refused, and so are reads of the denied directories.
