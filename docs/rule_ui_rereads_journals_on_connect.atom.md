---
id: rule_ui_rereads_journals_on_connect
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: The UI re-reads the journals on every connection
dependents:
  - [[specification_ui_connection_reads]]
version: 0.2
tags: [v0.2, ui, stream]
parents:
  - [[req_browser_ui]]
---

# The UI re-reads the journals on every connection

## INTENT
Nothing the player should know is lost to a dropped connection.

## THE RULE / LOGIC
On every connection to a game's stream, the first one included, the UI reads the state and the journals (notices, alert log, ledger) from the tick before the last tick it holds, and drops the entries it already has by their index in their journal, whatever the stream itself resumes from. Starting a tick early covers a drop that cut one tick's messages in half.

## TECHNICAL INTERFACE
The state read; the notices, alert log and ledger reads with a since tick, and each entry's index n in its journal; the stream.

## EXPECTATION
After the stream is cut and reconnects, including in the middle of one tick's messages, the UI holds every notice, alert-log entry and ledger entry of the game, none missing and none twice.
