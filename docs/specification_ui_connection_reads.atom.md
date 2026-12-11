---
id: specification_ui_connection_reads
status: STABLE
layer: ARCHITECTURE
priority: 2
human_name: What the UI reads on every connection
tags: [v0.2, v0.3, architecture, ui, stream]
version: 0.3
parents:
  - [[entity_ui_game_store]]
  - [[rule_ui_rereads_journals_on_connect]]
dependents: []
type: SPECIFICATION
---

# What the UI reads on every connection

## INTENT
A dropped connection loses nothing and doubles nothing: whatever the stream resumes, the game store ends as if it had never been cut.

## THE RULE / LOGIC
- Every connection to a game, the first included, runs the same steps. The stream is opened first and its messages are buffered. Once it is accepted, the state, the alert rules, the actions listing and the three journals (notices, alert log, ledger) are read in parallel, and the reads replace what the store holds.
- Every read of the state, on connection or again within it, has the games listing read beside it, which gives the game's status.
- Each journal is read with since set to one tick before the latest tick for which the store received a message, on the last connection where that journal's read succeeded; without since on its first read, and when that tick is 0 or less. The server's since is inclusive (the entries at or after that tick), and the read is the truth for every tick it covers: the entries held for those ticks are replaced by the read's, in the order of n, so an entry already held is never held twice and a tick whose messages a drop cut in half is completed. A failed read leaves its tick where it was, so the next connection reads that journal from before the failure.
- Each read sets a cut-off for every stream message of its connection, buffered or arriving later: frames, speed and action messages apply when their tick is at or after the state's tick; an alert message for a rule applies when its tick is later than that rule's since as the rules read gave it (a rule the read did not list: always); a journal message (a notice, a ledger entry, an alert as an alert-log row) applies when its tick is later than the last tick that journal's read returned, or than its since when it returned none, and always when the read had no since and returned nothing. A message that fails its cut-off is dropped; hello and end always apply.
- Within a connection, a part is also read again when a message calls for it: the actions listing on an action message, and the state too for a resize and for a go_on_site (the trip); the state on an alert that fires; the state on an action_completed or billing notice (a billing batch may come on any day); the actions listing on an action_started or action_completed notice; the alert rules on an alert for a rule they do not list; the state and the actions listing on the notices offer_received, offer_accepted, offer_declined, offer_lapsed, segment_activated, account_renewed and account_lost; the state and the actions listing on the hardware notices arrived_on_site, parts_delivered, part_swapped, part_installed, line_installed, rebuild_started, rebuild_finished, rebuild_failed, reinstall_finished, action_failed, ticket_opened, ticket_updated and ticket_resolved; the state and the actions listing on the connection's first frame carrying a hardware_rev that the opening state read's cut-off lets through, whatever its value, and then on each frame whose hardware_rev differs from the latest one the connection received (frames the cut-off drops included); the state alone on renewal_upcoming, customers_won, customers_lost, marketing_push_announced and marketing_push_started (the last two change a push objective's mode, from "over the launch" to the push's dates), on a ledger message, and when a frame's time passes 00:00 UTC (the daily batch may issue invoices and move the upcoming rows without booking anything). Such a read holds its part's messages while in flight, then replaces and sets its cut-off as above.
- A message that calls for a part while a read of it is already in flight within the connection does not restart that read: the part is read once more when the read in flight lands, however many messages called for it meanwhile. So at most one read of a part is in flight and at most one more waits, and at high speed, where customers_won comes every game minute, a read always lands.
- A read that fails while the stream is accepted leaves the connection made: its part shows an error with a way to read it again; until that read succeeds, that part's stream messages apply as they come, and when it does it replaces and sets its cut-off as above.

## TECHNICAL INTERFACE
web/src/stores/game.ts with web/src/api/stream.ts and web/src/api/client.ts: on every accepted stream, GET /v1/games/{id} with GET /v1/games beside it, /alerts, /actions, and /notices, /alert-log, /ledger with since; each journal's entries by n.

## EXPECTATION
- A stream cut and reconnected, including in the middle of one tick's messages, leaves the store holding every notice, alert-log entry and ledger entry of the game, none missing and none twice.
- A stream message older than its read's cut-off is dropped and does not undo a newer state.
- In a game with a hardware block, the connection's first frame past the opening state read's cut-off calls for one read of the state and of the actions listing, and after it only a frame whose hardware_rev moved does.
- Each notice, ledger message and 00:00 UTC crossing listed above leads to a read of its parts; a burst of them while a read is in flight leads to exactly one more read of that part once it lands.
- A marketing_push_announced notice (or marketing_push_started, for a push announced as it starts) leads to one read of the state, after which the push objective carries the push's dates.
