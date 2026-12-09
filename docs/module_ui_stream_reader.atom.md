---
id: module_ui_stream_reader
status: DRAFT
priority: 2
human_name: The UI's stream reader
version: 0.2
tags: [v0.2, architecture, ui, stream, lease]
parents:
  - [[rule_closing_the_browser_leaves_the_game]]
  - [[rule_tab_holds_its_game_by_lease]]
  - [[rule_ui_shows_connection_loss]]
  - [[rule_watching_is_read_only]]
dependents: []
type: MODULE
layer: ARCHITECTURE
---

# The UI's stream reader

## INTENT
The UI follows a game live, notices at once when the stream is lost, reconnects by itself in time to keep a played game, and knows from its own lease whether this tab is the game's player.

## THE RULE / LOGIC
- web/src/api/stream.ts opens a game's player stream, GET /v1/games/{id}/stream, adding ?lease=<id> when this tab holds a lease for the game. It reads the stream through fetch and a reader of the response body, never EventSource, so that a refused stream's error document and its code (no_such_lease, no_such_game, forbidden_origin) can be read. It parses the server-sent events into the generated stream message types and hands each message to its consumer in order.
- An attempt to open the stream ends accepted (the stream answered and is being read), refused (an error document, as the client's ApiError) or unreachable (no answer at all); the caller routes on that outcome.
- A stream is dropped when its response ends, when it errors, or when no message has arrived for 5 seconds of real time while the game's status is running. A stream that ends after its end message has not dropped: the game has ended.
- Reconnection: after a drop the first attempt runs at once, then after 1, 2, 4 and 8 seconds, then every 10 seconds without end, also while the tab is hidden, since a playing tab has 30 seconds to reopen its stream before the server leaves the game. An attempt answered with a server error, or not answered, counts as failed and the schedule goes on; a retry-now request runs an attempt at once and keeps the schedule's step. Attempts stop on no_such_lease, on a game the server does not know, on forbidden_origin, and once the game has ended. Every accepted attempt is a new connection, after which the game store reads the state, the listings and the journals again.
- This tab's lease: kept in sessionStorage under the key archgm.lease.<game id>, valued the lease id, so a reload keeps it, closing the tab drops it and another tab never sees it. It is stored when a join with a lease is accepted, and removed when this tab leaves the game, when the server refuses it (no_such_lease) and when the game ends. A tab plays a game exactly when it holds a lease the server accepts on the stream; the games listing's leased flag never decides it.

## TECHNICAL INTERFACE
web/src/api/stream.ts: opening a game's stream (game id, this tab's lease if any) with an accepted, refused or unreachable outcome and the messages in order; drop detection (end, error, 5 s without a message while running); the reconnection schedule (0, 1, 2, 4, 8 s, then every 10 s) with retry now; this tab's lease: read, keep and forget by game id, in sessionStorage under archgm.lease.<game id>.

## EXPECTATION
- A stream refused no_such_lease yields that code to its caller, and the tab's lease for the game is forgotten.
- After a drop, attempts run at 0, 1, 2, 4 and 8 seconds, then every 10 seconds, and stop on no_such_lease, an unknown game, forbidden_origin or the game's end.
- A running game's stream silent for 5 seconds counts as dropped.
- After a reload the tab still holds its lease and reopens the stream with it; another tab on the same game holds none.
