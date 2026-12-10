---
id: rule_ui_forbids_framing
status: STABLE
type: RULE
layer: BUSINESS
version: 0.2
priority: 2
parents:
  - [[req_browser_ui]]
human_name: The UI cannot be framed by another page
tags: [v0.2, ui, guards, security]
dependents:
  - [[api_http_server]]
---

# The UI cannot be framed by another page

## INTENT
Another web page in the player's browser cannot trick the player into clicks on the game (clickjacking), which the server's Host and Origin checks alone do not stop.

## THE RULE / LOGIC
Every response that carries the UI forbids any other page from framing it, so the browser refuses to show the UI inside another site's page.

## TECHNICAL INTERFACE
Response headers on every UI response: Content-Security-Policy with frame-ancestors 'none', and X-Frame-Options: DENY for older browsers.

## EXPECTATION
A page from another origin that frames the UI is refused by the browser; every UI response carries both framing bans.
