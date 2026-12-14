---
id: rule_player_view_costs_block
status: STABLE
type: RULE
layer: BUSINESS
tags: [v0.2, v0.4, api, visibility, economy]
parents:
  - [[req_player_view]]
version: 0.5
priority: 2
human_name: The player view gives the costs
dependents:
  - [[entity_state_document]]
  - [[specification_v04_view_documents]]
  - [[specification_v05_view_documents]]
---

# The player view gives the costs

## INTENT
The player sees what the service costs each month, computed once by the server, so no client adds prices up on its own.

## THE RULE / LOGIC
The player view's state carries a costs block: per box, its monthly hosting price at its current size, a box on a site given as owned, with a hosting price of 0, since it is not billed hosting; per internet line and per support contract the company pays for, a service fee row with its label and the monthly fee it pays, none for a line on a shared site, which the rent covers; the recurring expense lines (label, monthly amount, and when each falls due: the 1st of the month or the month's last working day); the monthly hosting total, the expenses total and the total monthly cost, which counts the service fees beside the hosting and the expenses; the hosting not yet billed this month; cloud object storage's charge so far this month, as a month-to-date estimate marked as an estimate, beside its price per GB-month; and the overdraft (how far below zero the cash may go before bankruptcy). Money is in the API's exact decimal strings. The block is computed from state that already exists, and it is what a business owner knows, not hidden state; it changes only on a resize, at a billing batch, as the unbilled hosting grows, and when an internet line or a support contract starts being paid for. A client shows the rows as sent and adds nothing up.

## TECHNICAL INTERFACE
The costs block of GET /v1/games/{id} in the player view; costs.recurring_expenses[].due: first_of_month | last_working_day; a site box's row marked owned; the service fee rows, only in a game with a hardware block.

## EXPECTATION
- The totals equal the sum of their lines; a resize changes the box's price and the totals; adding the block changes no save, no state hash and no golden replay.
- A box on a site shows as owned at 0.00 and adds nothing to the hosting total.
- An office line and a support contract give two service fee rows, each the fee it pays, and the total monthly cost counts them; a line on a shared site gives no row.
- A game without a hardware block has the block it had before, byte for byte.
