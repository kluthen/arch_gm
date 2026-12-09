---
id: rule_anniversary_billing
status: REVIEW
type: RULE
version: 0.3
human_name: Billing model anniversary
parents:
  - [[req_cash_at_realistic_times]]
dependents: []
layer: BUSINESS
priority: 2
tags: [v0.3, economy, cash-timing, billing]
---

# Billing model anniversary

## INTENT
Self-serve customers pay on their own date, as subscriptions really do, so revenue arrives through the month rather than on the 1st.

## THE RULE / LOGIC
Under the billing model anniversary (self-serve), a customer pays at sign-up, then on the same day each month (period month, the default) or each year (period year, paying annual_price, default 12 x price_per_month, where an annual plan's discount is written). Customers are held in groups by billing day (month: day of the month 1 to 31; year: month and day), as counts in a fixed array per segment (31 entries for month, 366 for year, indexed by the day of a leap year), iterated in index order. A billing day missing from a month (the 31st, the 29th of February) bills on that month's last day. Sign-ups pay their first period up front at the next daily batch, and that day becomes their billing day; one subscription_revenue entry per segment per batch counts the group due and the sign-ups. Customers present at the start have paid their current period: customer k of N (from 0) has the billing day d = 1 + floor(k x 28 / N). With month, they bill on day d of each month. With year, their billing date is the start's date (UTC) plus 1 + floor(k x 365 / N) days, so every one falls in the year after the start and none before it, and the same date each year after; the 366-entry array keys it by its day of a leap year. A game spans at most 366 days, so a customer present at the start pays at most once in it. A customer who leaves is taken from the largest group (ties: the earliest billing day), without refund unless a refund request follows. MRR stays customers x price_per_month; with year, annual_price / 12 per customer, rounded down to the micro-unit.

## TECHNICAL INTERFACE
Billing trait model anniversary, parameters period, annual_price; subscription_revenue entries; each segment's price_per_month, billing_period (month | year) and annual_price (with year) in the player view.

## EXPECTATION
- Ten customers at the start bill on ten days spread from the 1st to the 26th.
- A customer whose billing day is the 31st pays on the 30th of a 30-day month and on the 28th or 29th of February.
- The cost of billing does not grow with the number of customers.
