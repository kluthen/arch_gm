---
id: rule_playtest_verdict
status: DRAFT
layer: BUSINESS
tags: [v0.1, playtest]
parents:
  - [[req_playtest]]
dependents:
  - [[entity_playtest_summary]]
type: RULE
version: 0.1
priority: 2
human_name: Playtest verdict: viable, not viable, inconclusive
---

# Playtest verdict: viable, not viable, inconclusive

## INTENT
Learning from one game to the next is part of the game: a scenario is viable when it can be won, not only when it is won on the first try.

## THE RULE / LOGIC
Viable when a game is won, in any of the allowed games. Not viable when every allowed game was played to its end and lost. Inconclusive when no game was won and the time limit cut the playtest before the games ran out: a game cut short is neither won nor lost, and the playtest is run again with more time. The first game, played blind, is reported separately.

## TECHNICAL INTERFACE
The summary's verdict.

## EXPECTATION
On hand-written saves: a win in game 3 of 5 gives viable; five losses give not viable; no win with the time limit reached gives inconclusive.
