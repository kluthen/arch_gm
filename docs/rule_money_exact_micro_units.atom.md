---
id: rule_money_exact_micro_units
status: REVIEW
version: 0.1
priority: 2
human_name: Money is exact, in micro-units
tags: [v0.1, economy, money]
dependents:
  - [[entity_ledger_entry]]
  - [[module_money]]
type: RULE
layer: BUSINESS
parents:
  - [[req_economy]]
---

# Money is exact, in micro-units

## INTENT
Money is never approximate, and is the same on every machine.

## THE RULE / LOGIC
Amounts are integers in micro-units (one millionth of the currency unit), never floating point. In files, amounts are decimal strings with at most six decimals, parsed exactly from their text. Display rounds half away from zero to the currency's two decimals; the API also returns the exact micro-unit integer. Ranges keep every product exact: a size's price_per_month is at most 1,000,000.00; a segment's price_per_month at most 100,000.00; starting_cash, overdraft, an expense's amount and an objective's amount at most 1,000,000,000.00 in absolute value.

## TECHNICAL INTERFACE
Money values in scenarios and API documents, e.g. "49.00", "0.0125".

## EXPECTATION
Parsing and pro-rating are exact to the micro-unit at the range limits; an amount with seven decimals, or out of its range, is rejected.
