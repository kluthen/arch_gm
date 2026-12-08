---
id: module_money
status: REVIEW
type: MODULE
layer: ARCHITECTURE
version: 0.1
human_name: money: micro-unit amounts
tags: [v0.1, architecture, economy, money]
parents:
  - [[rule_hosting_prorated_to_the_second]]
  - [[rule_money_exact_micro_units]]
  - [[rule_single_currency_label]]
priority: 2
dependents: []
---

# money: micro-unit amounts

## INTENT
Every amount the engine handles is an exact integer, parsed, bounded, displayed and pro-rated the same way everywhere.

## THE RULE / LOGIC
- An amount is an int64 count of micro-units (one millionth of the currency unit).
- Parsing reads a decimal string exactly from its text, never through a float: at most six decimals, no exponent; a value outside its field's range is refused.
- Display rounds half away from zero to the currency's two decimals.
- Range constants: a size's price_per_month at most 1,000,000.00; a segment's price_per_month at most 100,000.00; starting_cash, overdraft, an expense's amount and an objective's amount at most 1,000,000,000.00 in absolute value. Within them every product the engine forms fits in an int64.
- The package embeds the list of ISO 4217 currency codes with two decimals (minor unit 2), against which a scenario's currency is accepted or refused.
- Pro-rating is integer: price per month times seconds used, divided once by the seconds in that calendar month, rounded down to the micro-unit.

## TECHNICAL INTERFACE
internal/money: the amount type; parse; display; the range constants; the two-decimal currency list; the pro-rating function.

## EXPECTATION
- Parsing refuses a seventh decimal, an exponent and an out-of-range amount.
- Pro-rating is exact to the micro-unit over 28-, 29-, 30- and 31-day months, and a full month costs exactly the monthly price.
