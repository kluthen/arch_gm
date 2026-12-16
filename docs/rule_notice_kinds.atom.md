---
id: rule_notice_kinds
status: STABLE
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[entity_notice]]
  - [[rule_backup_notices]]
  - [[rule_hardware_notice_kinds]]
  - [[specification_sim_notice_outbox]]
  - [[specification_ui_notice_wording]]
  - [[specification_v03_stream_additions]]
type: RULE
version: 0.5
layer: BUSINESS
priority: 2
human_name: Notices the game shows
tags: [v0.1, v0.3, visibility, notices]
---

# Notices the game shows

## INTENT
The game tells the player, in its own voice, what happened to the business and to their own actions.

## THE RULE / LOGIC
Notices are player-visible, tick-stamped messages, each with a kind, a severity (info, warning, critical) and a message in English, with the fields it is worded from beside it; the ids a notice names are resolved to labels from the state. The current kinds: game_started (info, tick 0, with the briefing); customers_lost (warning, a minute in which customers left, with the reason); customers_won (info, a minute in which customers joined, with the reason and its source, acquisition or a marketing push); billing (info, each billing batch that booked anything, the 1st's or a daily batch, with v0.1's parts and names: revenue, the subscription revenue, monthly and anniversary; charges, the hosting; expenses, the recurring expenses, payroll included, and the service fees; and the balance; plus invoice payments when the scenario has day-level cash, present in each of its billing notices and zero when nothing, absent otherwise, so a game without day-level cash gets v0.1's billing notice exactly); action_started (info, a player action applied); action_completed (info, a restart or resize finished); objective_met (info, an objective met before the end); objective_failed (critical); game_ended (critical if lost, info if won, with the result); offer_received, offer_accepted, offer_declined (info) and offer_lapsed (warning); marketing_push_announced and marketing_push_started (info); support_tickets, social_spike and refund_requested (warning); renewal_upcoming (info when on track, warning when at risk); account_renewed (info); account_lost (critical); segment_activated (info); and the hardware notices, outcomes of the player's hardware actions, as rule_hardware_notice_kinds states; and the backup notices (runs, continuous shipping, tests, restores, a box encrypted, data lost), as rule_backup_notices states. Nothing else that happens to a box or a part unprompted is a notice.

## TECHNICAL INTERFACE
The notices journal (notices since a tick) and the stream's notice messages. Fields beside text, in this order: game_started {briefing}; customers_lost {segment, unhappy, other}; customers_won {segment, count, source (acquisition | push) when the scenario can start a push}; billing {revenue, charges, expenses, balance}, with invoice_payments after revenue when the scenario has day-level cash; action_started {kind, target, size and up_at when given}; action_completed {kind, target}; objective_met and objective_failed {index, kind}; game_ended {outcome, reason}; support_tickets {segment, count, since}; social_spike {mentions}; refund_requested {segment, count, amount}; renewal_upcoming {segment, account, renewal, outlook}; account_renewed {segment, account, next_renewal}; account_lost {segment, account, cause}; marketing_push_announced {segment, starts}; marketing_push_started {segment, ends}; offer_received {offer, title, deadline}; offer_accepted, offer_declined and offer_lapsed {offer, title}; segment_activated {segment}; the hardware notices' and the backup notices' fields as listed in the API schema.

## EXPECTATION
Each kind is emitted at its stated moment with its stated severity.
