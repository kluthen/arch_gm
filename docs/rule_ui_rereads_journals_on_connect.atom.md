---
id: rule_ui_rereads_journals_on_connect
status: DRAFT
type: RULE
layer: BUSINESS
priority: 2
human_name: The UI re-reads the journals on every connection
dependents: []
version: 0.2
tags: [v0.2, ui, stream]
parents:
  - [[req_browser_ui]]
---

# The UI re-reads the journals on every connection

## INTENT
Nothing the player should know is lost to a dropped connection.

## THE RULE / LOGIC
On every connection to a game's stream, the first one included, the UI reads the state and the journals (notices, alert log, ledger) since the last tick it holds, whatever the stream itself resumes from.

## TECHNICAL INTERFACE
The state read; the notices, alert log and ledger reads with a since tick; the stream.

## EXPECTATION
After the stream is cut and reconnects, the UI holds every notice, alert-log entry and ledger entry of the game, none missing and none twice.
