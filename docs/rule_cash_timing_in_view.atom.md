---
id: rule_cash_timing_in_view
status: DRAFT
version: 0.3
dependents: []
type: RULE
layer: BUSINESS
priority: 2
human_name: Receivables and upcoming movements in view
tags: [v0.3, economy, cash-timing, visibility]
parents:
  - [[req_cash_at_realistic_times]]
  - [[req_player_view]]
---

# Receivables and upcoming movements in view

## INTENT
The player sees cash coming, as a business owner does: what is owed to them and what will move in the next month.

## THE RULE / LOGIC
The player view shows the receivables, each open invoice with its account, amount, issue date and due date; and the upcoming movements, the cash movements due in the next 30 days that the company knows of, dated and labelled: subscription revenue by billing day (the customers now in each group times the price, an estimate), invoice payments, recurring expenses and payroll, and the next 1st's hosting (the unbilled hosting so far, an estimate). The upcoming movements are computed by the view, neither stored nor hashed.

## TECHNICAL INTERFACE
The state document's receivables and upcoming movements.

## EXPECTATION
- An invoice issued and not yet paid appears in the receivables, and its payment among the upcoming movements once due within 30 days.
- The upcoming movements are not part of the state or its hash: replay checkpoints never depend on them.
