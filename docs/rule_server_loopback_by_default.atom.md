---
id: rule_server_loopback_by_default
status: REVIEW
type: RULE
version: 0.1
priority: 2
human_name: The server binds to loopback by default
tags: [v0.1, api, http, guards]
parents:
  - [[req_http_api]]
layer: BUSINESS
dependents:
  - [[api_http_server]]
  - [[specification_game_image]]
---

# The server binds to loopback by default

## INTENT
The local server is not exposed to the network unless someone deliberately asks for it.

## THE RULE / LOGIC
The server binds to 127.0.0.1 by default. Binding to another address needs an explicit --addr and prints a warning. Inside a container (the game image) the server binds the container's interface, 0.0.0.0, and the container is published on the host's loopback only, so the rule holds at the host; publishing it on another interface exposes it, as a non-loopback --addr does.

## TECHNICAL INTERFACE
archgm serve --addr; docker run -p 127.0.0.1:8765:8765.

## EXPECTATION
Started without --addr, the server listens on loopback only; with a non-loopback --addr it warns.
