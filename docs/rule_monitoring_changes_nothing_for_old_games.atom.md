---
id: rule_monitoring_changes_nothing_for_old_games
status: DRAFT
type: RULE
version: 0.6
priority: 2
tags: [v0.6, monitoring]
human_name: Games that buy nothing play as before
dependents: []
layer: BUSINESS
parents:
  - [[req_deterministic_simulation]]
  - [[req_monitoring]]
---

# Games that buy nothing play as before

## INTENT
Selling monitoring must not change how a game that buys none of it plays.

## THE RULE / LOGIC
Every existing scenario plays as before and recorded games replay identically, but for one expected difference: the alert log records a figure stopping and being read again, which can change the saved state and stream of a game that holds alert rules. Such a game is recorded again only when a comparison shows those entries to be the only difference: the same alerts firing at the same instants, the same customers, the same money. A game that buys nothing is no slower.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Each re-recorded game is listed with that comparison.
