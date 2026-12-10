---
id: rule_validator_customer_warnings
status: DRAFT
dependents: []
human_name: Validator warnings on customers and offers
parents:
  - [[req_validator]]
  - [[rule_validator_warnings]]
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.3, validator]
---

# Validator warnings on customers and offers

## INTENT
The validator flags what is probably a mistake in a scenario with customers in depth, without deciding for the game master.

## THE RULE / LOGIC
Warnings, which do not fail validation, are added for: a felt event that raises no ticket and no mention in the idle run while some segment has delayed_signals; a contract account that does not renew in the healthy run; a marketing push that converts nobody in the idle run; a segment active at the start whose healthy settle level of remembered satisfaction is below its churn or renewal threshold (a segment an offer activates is judged by its accept run, not by the healthy run); a segment never active during the game; an offer whose accept run ends lost while the idle run does not; a conditional event that does not fire in the idle run; a segment with peak_end whose churn and acquisition models are only the simplest ones (linear_hazard, steady_rate), whose memories therefore change nothing but its signals.

## TECHNICAL INTERFACE
Warnings in the validation report.

## EXPECTATION
Each warning has a valid fixture that produces it and still validates.
