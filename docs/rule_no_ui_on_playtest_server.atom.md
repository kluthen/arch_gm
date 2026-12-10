---
id: rule_no_ui_on_playtest_server
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: A playtest server serves no UI
tags: [v0.2, access, playtest, ui]
parents:
  - [[req_access_model]]
dependents:
  - [[api_http_server]]
version: 0.2
---

# A playtest server serves no UI

## INTENT
The playtest server belongs to the playtester, which plays blind and through its own client only.

## THE RULE / LOGIC
A server started in playtest mode serves no UI: a request for the UI there is answered not found (404), so the UI is hidden there rather than refused. The playtest server's API is unchanged.

## TECHNICAL INTERFACE
archgm serve --playtest; GET / answers 404 in playtest mode.

## EXPECTATION
A server in playtest mode answers 404 at / and at every UI path.
