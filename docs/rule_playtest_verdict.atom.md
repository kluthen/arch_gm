---
id: rule_playtest_verdict
status: STABLE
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
Viable when a game is won, in any of the allowed games. Not viable when every allowed game was played to its end and lost. Inconclusive otherwise: no game was won and the games did not run out, because the time limit cut the playtest or the session ended before they did. A game cut short is neither won nor lost. The summary says which: a playtest cut by the limit is run again with more time; one whose session ended early is read in its report first. The first game, played blind, is reported separately.

## TECHNICAL INTERFACE
The summary's verdict.

## EXPECTATION
On hand-written saves: a win in game 3 of 5 gives viable; five losses give not viable; no win with the time limit reached gives inconclusive, cut by the limit; no win with the session ended before the limit and games left unplayed or unfinished gives inconclusive, not cut by the limit.
