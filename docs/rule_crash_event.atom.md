---
id: rule_crash_event
status: STABLE
layer: BUSINESS
priority: 2
dependents: []
type: RULE
version: 0.1
human_name: Event: a box crashes
tags: [v0.1, catalogue, events]
parents:
  - [[req_simplest_catalogue]]
---

# Event: a box crashes

## INTENT
Crashes happen; some fix themselves, some need the player.

## THE RULE / LOGIC
A crash has a target box and a recovery, auto (the provider or a watchdog brings it back) or manual (it stays down until the player restarts or resizes it); recover_after, a duration from 1m to 7d, is required with auto and only with auto. From the event's tick the box is down and serves nothing; with auto it is back up exactly recover_after later. A crash fires with effect only if its target is up at the event's tick; otherwise it is recorded as fired without effect.

## TECHNICAL INTERFACE
Scenario event {id, kind: crash, target, timing, params: {recovery, recover_after}, expect}.

## EXPECTATION
A crash on an up box puts it down at the event's tick; a crash on a box that is not up is recorded as fired without effect.
