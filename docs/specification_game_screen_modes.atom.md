---
id: specification_game_screen_modes
status: DRAFT
priority: 2
parents:
  - [[entity_ui_game_store]]
  - [[req_ui_game_screen]]
  - [[rule_tab_holds_its_game_by_lease]]
  - [[rule_ui_shows_connection_loss]]
  - [[rule_ui_shows_result_at_end]]
  - [[rule_watching_is_read_only]]
version: 0.2
human_name: The game screen's modes
tags: [v0.2, architecture, ui, game-screen, lease, stream]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
---

# The game screen's modes

## INTENT
Every part of the game screen shows or removes its controls from one shared answer to whether this tab is playing, so no part ever offers a control another part withholds.

## THE RULE / LOGIC
- The game screen is in exactly one mode at a time: playing, watching, ended or reconnecting. The mode is derived in one place, from the game store's game status, connection status and this tab's lease, and every component of the screen reads it; no component works out its own.
- ended: the game's status is ended.
- playing: this tab holds a lease for the game that the server accepted on the stream, the connection is live and the game's state has been read.
- reconnecting: this tab holds the game's lease and its connection is reconnecting or the server is unreachable. It is playing with every control that changes the game kept in place but disabled, saying it is reconnecting; activating one does nothing.
- watching: every other case, including a game another client plays, a game waiting for its player, a game this tab has left or lost (game left), and the loading of the screen before the state is read. The banners tell these cases apart; the mode does not.
- The controls that change the game are the speed control and its popovers, Leave game, the alert strip's Acknowledge, the box actions, the alert rule form, and Acknowledge and Delete on rules. In watching and ended they are absent, not disabled; in ended the speed readout and reason are absent too. Reads, selection, the tabs, the drawers, Terms, Projection and the dots toggle stay in every mode.
- Beside the mode, every component reads whether the connection is live: while it is not, a failed part's Try again is disabled, since the next connection reads that part anyway. One exception: in an ended game, which has no next connection, a history chart keeps reading its history and its Try again stays enabled.

## TECHNICAL INTERFACE
One derived mode (playing | watching | ended | reconnecting) and the connection's liveness, computed from web/src/stores/game.ts (game status, connection status, this tab's lease) and provided by web/src/views/GameView.vue to every component of the game screen.

## EXPECTATION
- A game joined from the command line opens watching: no control that changes the game is in the DOM.
- A tab holding an accepted lease plays; cutting its stream turns every such control disabled, with the reconnecting description, and the controls come back enabled on reconnection.
- An ended game shows no control that changes it and no speed group; its history charts read, and a failed one's Try again is enabled.
- No component of the game screen derives the mode from the store on its own.
