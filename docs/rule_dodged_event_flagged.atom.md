---
id: rule_dodged_event_flagged
status: STABLE
human_name: A dodged event is flagged
tags: [v0.1, playtest]
layer: BUSINESS
priority: 2
parents:
  - [[req_playtest]]
dependents:
  - [[entity_playtest_summary]]
type: RULE
version: 0.1
---

# A dodged event is flagged

## INTENT
A win that relies on knowing the future is visible as such.

## THE RULE / LOGIC
A dodged event is one that fired without effect in a game after the first: the player, knowing it was coming, restarted or resized the box just before it. The summary flags every dodged event.

## TECHNICAL INTERFACE
The summary's per-game events.

## EXPECTATION
A crash that fired without effect in a later game is flagged as dodged; the same in the first game is not.
