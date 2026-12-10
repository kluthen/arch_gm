---
id: rule_customers_pay_in_advance
status: STABLE
parents:
  - [[req_economy]]
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.1, economy, billing]
dependents: []
human_name: Customers and expenses are paid in advance
---

# Customers and expenses are paid in advance

## INTENT
Payment timing follows a subscription business: the month is paid at its start, and a lost customer stops paying from the next bill.

## THE RULE / LOGIC
Customers pay in advance and are never refunded the rest of a period they leave in, unless an unhappy customer's refund request brings one later. Under billing on the calendar's 1st: customers present at the start have already paid for the current month, the starting balance reflecting it; a customer who joins mid-month pays nothing until the next 1st (the partial month works as a trial); a customer who leaves mid-month is not refunded. Under anniversary billing, a customer pays its first period at the next daily batch after signing up, then on its own billing day each period; customers present at the start have paid their current period. A contract account is invoiced at the start of each invoicing period and pays at its net terms. Recurring expenses due on the 1st are paid in advance for the month starting; the current month's were paid before the start.

## TECHNICAL INTERFACE
subscription_revenue and recurring_expense entries on each 1st, or at the daily batch a customer's billing day falls in; invoice_payment entries.

## EXPECTATION
Under billing on the 1st, a customer who joins on the 15th appears in the next 1st's subscription revenue only, and customers lost after the last 1st of a game cost no cash within it.
