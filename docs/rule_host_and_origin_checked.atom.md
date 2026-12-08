---
id: rule_host_and_origin_checked
status: DRAFT
type: RULE
version: 0.1
human_name: Host and Origin are checked
tags: [v0.1, api, http, guards]
layer: BUSINESS
priority: 2
parents:
  - [[req_http_api]]
dependents: []
---

# Host and Origin are checked

## INTENT
Another web page in the player's browser can neither drive the server nor read it.

## THE RULE / LOGIC
On every request the Host header must name the bound address, or localhost with the bound port, and an Origin header, when present, must be the server's own origin. Anything else is refused with forbidden_origin and changes nothing. This stops cross-site request forgery and DNS rebinding. Request bodies must be application/json.

## TECHNICAL INTERFACE
Error forbidden_origin.

## EXPECTATION
A request with a foreign Host or Origin is refused with forbidden_origin.
