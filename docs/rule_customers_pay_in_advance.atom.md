---
id: rule_customers_pay_in_advance
status: STABLE
parents:
  - [[req_economy]]
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, economy, billing]
dependents: []
human_name: Customers and expenses are paid in advance
---

# Customers and expenses are paid in advance

## INTENT
Payment timing follows a subscription business: the month is paid at its start, and a lost customer stops paying from the next bill.

## THE RULE / LOGIC
Customers present at the start have already paid for the current month; the starting balance reflects it. A customer who joins mid-month pays nothing until the next 1st (the partial month works as a trial); a customer who leaves mid-month is not refunded. Recurring expenses are paid in advance for the month starting; the current month's were paid before the start.

## TECHNICAL INTERFACE
subscription_revenue and recurring_expense entries on each 1st.

## EXPECTATION
A customer who joins on the 15th appears in the next 1st's subscription revenue only; customers lost after the last 1st of a game cost no cash within it.
