---
id: rule_player_view_costs_block
status: STABLE
type: RULE
layer: BUSINESS
tags: [v0.2, api, visibility, economy]
parents:
  - [[req_player_view]]
version: 0.2
priority: 2
human_name: The player view gives the costs
dependents:
  - [[entity_state_document]]
---

# The player view gives the costs

## INTENT
The player sees what the service costs each month, computed once by the server, so no client adds prices up on its own.

## THE RULE / LOGIC
The player view's state carries a costs block: per box, its monthly hosting price at its current size; the recurring expense lines (label, monthly amount, and when each falls due: the 1st of the month or the month's last working day); the monthly hosting total, the expenses total and the total monthly cost; the hosting not yet billed this month; and the overdraft (how far below zero the cash may go before bankruptcy). Money is in the API's exact decimal strings. The block is computed from state that already exists, and it is what a business owner knows, not hidden state; it changes only on a resize, at a billing batch, and as the unbilled hosting grows.

## TECHNICAL INTERFACE
The costs block of GET /v1/games/{id} in the player view; costs.recurring_expenses[].due: first_of_month | last_working_day.

## EXPECTATION
The totals equal the sum of their lines; a resize changes the box's price and the totals; adding the block changes no save, no state hash and no golden replay.
