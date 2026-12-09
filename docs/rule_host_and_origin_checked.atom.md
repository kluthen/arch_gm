---
id: rule_host_and_origin_checked
status: STABLE
type: RULE
version: 0.1
human_name: Host and Origin are checked
tags: [v0.1, api, http, guards]
layer: BUSINESS
priority: 2
parents:
  - [[req_http_api]]
dependents:
  - [[api_http_server]]
  - [[specification_game_image]]
---

# Host and Origin are checked

## INTENT
Another web page in the player's browser can neither drive the server nor read its games.

## THE RULE / LOGIC
Every request under /v1/, every request whose method is neither GET nor HEAD, and on a playtest server every request, must carry a Host header naming the server's public address, or localhost with its port, and an Origin header, when present, must be exactly one value equal, ignoring case, to the http origin of the public address (the scheme http, then the public address) or, when the public address has a port, to the http origin of localhost at that port. The public address is --public-addr, else ARCHGM_PUBLIC_ADDR, else the bound address; it differs from the bound address only behind a published port (the game image sets it to 127.0.0.1:8765). Anything else is refused with forbidden_origin and changes nothing. On a server that serves the UI (not a playtest server), a GET or HEAD for a path outside /v1/, decided on the cleaned path with /v1 itself counting as /v1/, is answered without these checks: the UI's files are the same public bytes for every visitor, change nothing and carry no game state, so a page opened at an address the server does not accept still loads, has its first API request refused forbidden_origin, and shows its own Wrong address explanation. This stops cross-site request forgery and DNS rebinding against the games. Request bodies must be application/json.

## TECHNICAL INTERFACE
archgm serve --public-addr, ARCHGM_PUBLIC_ADDR; error forbidden_origin.

## EXPECTATION
- A request under /v1/ with a foreign Host, or with an Origin other than the two accepted, is refused forbidden_origin and changes nothing; a write whose Host and Origin both name localhost with the public address's port is accepted.
- On a server that serves the UI, a GET or HEAD for the page or an asset with a foreign Host and Origin is answered 200; a request outside /v1/ with another method and a foreign Host is refused forbidden_origin.
- On a playtest server, a request outside /v1/ with a foreign Host is refused forbidden_origin.
