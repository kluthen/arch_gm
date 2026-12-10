---
id: rule_cash_timing_in_view
status: DRAFT
version: 0.4
dependents:
  - [[specification_contract_invoices_state]]
  - [[specification_ui_v03_formats]]
  - [[specification_ui_v03_store_slices]]
  - [[specification_v03_view_documents]]
type: RULE
layer: BUSINESS
priority: 2
human_name: Receivables and upcoming movements in view
tags: [v0.3, v0.4, economy, cash-timing, visibility]
parents:
  - [[req_cash_at_realistic_times]]
  - [[req_player_view]]
---

# Receivables and upcoming movements in view

## INTENT
The player sees cash coming, as a business owner does: what is owed to them and what will move in the next month.

## THE RULE / LOGIC
The player view shows the receivables: their total, and each open invoice with its segment, account, amount, issue date and due date. It shows the upcoming movements, the cash movements due in the next 30 days that the company knows of, in date order: subscription revenue by billing day (the customers now in each group times the price, an estimate), invoice payments, recurring expenses and payroll, the service fees of internet lines and support contracts, and the next 1st's hosting (the unbilled hosting so far, an estimate). Each upcoming movement gives its date, its kind (subscription revenue, invoice payment, recurring expense, service fee, hosting charge), its subject (the segment, account, expense line, part or box), a label in the server's words ("Bakeries, billing day 14", "Salaries"), its amount, signed (+ in, − out), and whether it is an estimate (true for subscription revenue and hosting). The upcoming movements are computed by the view, neither stored nor hashed.

## TECHNICAL INTERFACE
The state document's receivables {total, invoices[] {segment, account, amount, issued, due}} and upcoming[] {date, kind (an open string; known values subscription_revenue, invoice_payment, recurring_expense, service_fee, hosting_charge), subject, label, amount, estimate}.

## EXPECTATION
- An invoice issued and not yet paid appears in the receivables, and its payment among the upcoming movements once due within 30 days.
- The receivables' total equals the sum of its open invoices.
- Every upcoming subscription revenue and hosting movement is marked an estimate; invoice payments and expenses are not.
- The upcoming movements are not part of the state or its hash: replay checkpoints never depend on them.
