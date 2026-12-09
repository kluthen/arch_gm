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
Another web page in the player's browser can neither drive the server nor read it.

## THE RULE / LOGIC
On every request the Host header must name the server's public address, or localhost with its port, and an Origin header, when present, must be the public address's origin. The public address is --public-addr, else ARCHGM_PUBLIC_ADDR, else the bound address; it differs from the bound address only behind a published port (the game image sets it to 127.0.0.1:8765). Anything else is refused with forbidden_origin and changes nothing. This stops cross-site request forgery and DNS rebinding. Request bodies must be application/json.

## TECHNICAL INTERFACE
archgm serve --public-addr, ARCHGM_PUBLIC_ADDR; error forbidden_origin.

## EXPECTATION
A request with a foreign Host or Origin is refused with forbidden_origin.
