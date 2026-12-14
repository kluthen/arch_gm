---
id: req_access_model
status: STABLE
layer: BUSINESS
version: 0.1
priority: 1
dependents:
  - [[domain_local_trust_limits]]
  - [[rule_actor_follows_from_how_started]]
  - [[rule_author_mode_server]]
  - [[rule_backup_button]]
  - [[rule_denials_visible_but_blocked]]
  - [[rule_no_ui_on_playtest_server]]
  - [[rule_omniscient_view_author_only]]
  - [[rule_player_only_mode]]
  - [[rule_playtest_mode_server]]
  - [[rule_restore_button]]
  - [[rule_saves_author_only]]
  - [[rule_set_policy_action]]
human_name: Access model: player, playtester, author
tags: [v0.1, access]
parents: []
type: REQUIREMENT
---

# Access model: player, playtester, author

## INTENT
Who can see and do what in a local, single-player game without accounts. Access is mostly a game rule (the player sees only what the game lets a player see) rather than a security boundary: everything runs on the owner's machine.

## THE RULE / LOGIC
Actors (no authentication; the actor follows from the interface used and how it was started):
- player: anyone playing a live game through the player view (a person in the browser UI or at the command line, or any local process calling the server); the default for the UI, every archgm game command and every call to the server; watching a game is a player reading it, not a separate actor;
- playtester: the playtest agent, a non-human player confined to a sandbox and playing on a server of its own; it can never act as author;
- author: the owner or the game master agent; writes, validates and playtests scenarios, steps games on save files, inspects games in the omniscient view; an author may also play as player.
Permissions:
- Live game: create from a scenario id (player, author: allow; playtester: within the playtest budget); join, with or without a lease (no player yet); leave, set speed (joined, and the speed free or x1), act (answering an offer included) and alert actions (joined); wait, view the player view, list actions, subscribe to the player stream (allow); subscribe with a lease id (the lease matches); delete a game (player, author: allow; playtester: deny).
- Scenario listing: list (player, author: allow; playtester: its one scenario). The browser UI: load (player, author: not on a playtest server; playtester: hidden, since a playtest server serves no UI and answers not found).
- Omniscient view and omniscient stream: author only, and never offered in the UI, even to an author. The game master's conditional triggers and background schedules, the renewal probabilities and every other hidden figure of the customer model are seen only there.
- Saves (download a live game's save, create a game from a save or a scenario document, replay with verification, step): author only.
- Scenario files (create, edit, view, validate) and the game master catalogue: author; denied to the playtester; not prevented for a person at the machine. The player reference: everyone.
Conditions: joined (the game has a player and has not ended); no player (the game has no player and has not ended); speed free (no alert firing and unacknowledged, or the speed asked is x1); playtest budget (the playtest server has created fewer games than allowed); not playtest (the server was not started in playtest mode); lease matches (the lease id is the game's current lease: the game was joined with a lease that has neither expired nor been ended by a leave).
Watching: a UI that opens a game it holds no lease on, while another client plays it, shows it read-only and offers no operation that changes it. This is the UI's behaviour, not a server rule: the server does not know which client joined.
No operation is audited or needs step-up: game actions are recorded in the save as part of the game, and the live log is a playtest record.

## TECHNICAL INTERFACE
The browser UI, the player commands, the author and headless commands, the HTTP API (the join lease included), ARCHGM_PLAYER_ONLY, the server's --author and --playtest modes.

## EXPECTATION
Each denial in the matrix is refused with its error code; every allowed operation succeeds for its actor.
