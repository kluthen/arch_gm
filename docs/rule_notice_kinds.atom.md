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
Notices are player-visible, tick-stamped messages, each with a kind, a severity (info, warning, critical) and a message in English, with the fields it is worded from beside it. The current kinds: game_started (info, tick 0, with the briefing); customers_lost (warning, a minute in which customers left, with the reason); customers_won (info, a minute in which customers joined, with the reason, from the marketing push among them); billing (info, each billing batch that booked anything: revenue, charges, expenses, balance); action_started (info, a player action applied); action_completed (info, a restart or resize finished); objective_met (info, an objective met before the end); objective_failed (critical); game_ended (critical if lost, info if won, with the result); offer_received, offer_accepted, offer_declined (info) and offer_lapsed (warning); marketing_push_announced and marketing_push_started (info); support_tickets, social_spike and refund_requested (warning); renewal_upcoming (info when on track, warning when at risk); account_renewed (info); account_lost (critical); segment_activated (info). Nothing that happens to a box unprompted is a notice.

## TECHNICAL INTERFACE
The notices journal (notices since a tick) and the stream's notice messages.

## EXPECTATION
Each kind is emitted at its stated moment with its stated severity.
