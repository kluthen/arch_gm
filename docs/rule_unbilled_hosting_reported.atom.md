---
id: rule_unbilled_hosting_reported
status: REVIEW
layer: BUSINESS
priority: 2
tags: [v0.1, economy, billing]
type: RULE
version: 0.1
human_name: Unbilled hosting is visible and reported
parents:
  - [[req_economy]]
dependents: []
---

# Unbilled hosting is visible and reported

## INTENT
The player sees what the current month's hosting is costing before it is billed.

## THE RULE / LOGIC
The hosting accrued so far in the current month, at the billing formula, is visible during play as unbilled. At the end of the game, the current month's unbilled hosting is reported in the result as unbilled, not booked.

## TECHNICAL INTERFACE
Observable unbilled; the result's unbilled field.

## EXPECTATION
unbilled grows every tick with the sizes the boxes are billed at, and restarts from zero at each billing.
