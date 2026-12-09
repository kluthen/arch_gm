---
id: rule_author_mode_server
status: REVIEW
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, access, http]
parents:
  - [[req_access_model]]
dependents:
  - [[api_http_server]]
type: RULE
human_name: Author mode of the server
---

# Author mode of the server

## INTENT
An author can use the live server with everything an author may do, by asking for it at start.

## THE RULE / LOGIC
archgm serve --author turns on what only an author may do: the omniscient view, downloading a save, and creating a game from a scenario document or a save. Without it, those are refused (author_only, or view_forbidden for the view).

## TECHNICAL INTERFACE
archgm serve --author.

## EXPECTATION
With --author the three operations succeed; without it each is refused.
