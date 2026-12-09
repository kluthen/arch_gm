---
id: rule_notice_kinds
status: DRAFT
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[entity_notice]]
type: RULE
version: 0.1
layer: BUSINESS
priority: 2
human_name: Notices the game shows
tags: [v0.1, visibility, notices]
---

# Notices the game shows

## INTENT
The game tells the player, in its own voice, what happened to the business and to their own actions.

## THE RULE / LOGIC
Notices are player-visible, tick-stamped messages, each with a kind, a severity (info, warning, critical) and a message in English. The current kinds: game_started (info, tick 0, with the briefing); customers_lost (warning, a minute in which customers left, with the reason); customers_won (info, a minute in which customers joined); billing (info, each billing batch: revenue, charges, expenses, balance); action_started (info, a player action applied); action_completed (info, a restart or resize finished); objective_met (info, an objective met before the end); objective_failed (critical); game_ended (critical if lost, info if won, with the result).

## TECHNICAL INTERFACE
The notices journal (notices since a tick) and the stream's notice messages.

## EXPECTATION
Each kind is emitted at its stated moment with its stated severity.
