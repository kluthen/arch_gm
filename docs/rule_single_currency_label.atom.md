---
id: rule_single_currency_label
status: STABLE
tags: [v0.1, economy, money]
parents:
  - [[req_economy]]
dependents:
  - [[module_money]]
version: 0.1
priority: 2
type: RULE
layer: BUSINESS
human_name: One currency per scenario, as a label
---

# One currency per scenario, as a label

## INTENT
Amounts read in a currency the player knows, without any exchange mechanics.

## THE RULE / LOGIC
A scenario declares one currency, an ISO 4217 code, USD by default. It is a label only: there is no exchange. Only currencies with two decimals (ISO 4217 minor unit 2) are accepted; any other code is rejected.

## TECHNICAL INTERFACE
Scenario field currency.

## EXPECTATION
A scenario in a currency without two decimals is rejected by the validator.
