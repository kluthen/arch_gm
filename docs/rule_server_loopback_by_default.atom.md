---
id: rule_server_loopback_by_default
status: DRAFT
type: RULE
version: 0.1
priority: 2
human_name: The server binds to loopback by default
tags: [v0.1, api, http, guards]
parents:
  - [[req_http_api]]
layer: BUSINESS
dependents: []
---

# The server binds to loopback by default

## INTENT
The local server is not exposed to the network unless someone deliberately asks for it.

## THE RULE / LOGIC
The server binds to 127.0.0.1 by default. Binding to another address needs an explicit --addr and prints a warning.

## TECHNICAL INTERFACE
archgm serve --addr.

## EXPECTATION
Started without --addr, the server listens on loopback only; with a non-loopback --addr it warns.
