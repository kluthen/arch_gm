---
id: rule_no_inactivity_timeout
status: STABLE
type: RULE
layer: BUSINESS
version: 0.1
parents:
  - [[req_live_play]]
dependents: []
priority: 2
human_name: No inactivity timeout
tags: [v0.1, live-play]
---

# No inactivity timeout

## INTENT
A player's thinking time is game time.

## THE RULE / LOGIC
A joined game runs whether or not any client is connected, polling or waiting. A client that disappears without leaving leaves the game running. This holds for every join made without a lease; a game joined with a lease (as the browser UI joins) is left by the server once no stream has held its lease for 30 seconds.

## TECHNICAL INTERFACE
None: the absence of any timeout on a joined game.

## EXPECTATION
A joined game with no client connected keeps advancing at its speed.
