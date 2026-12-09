---
id: rule_validator_warnings
status: STABLE
type: RULE
layer: BUSINESS
tags: [v0.1, validator]
parents:
  - [[req_validator]]
dependents:
  - [[module_validate]]
  - [[rule_validator_customer_warnings]]
version: 0.1
priority: 2
human_name: Validator warnings
---

# Validator warnings

## INTENT
The validator flags what is probably a mistake without deciding for the game master.

## THE RULE / LOGIC
Warnings do not fail validation. The validator warns when: the idle run is already won, or an objective is already met at the start; the server's utilisation in the idle run never exceeds 50% while resize is available; the healthy run has an active minute whose Apdex is below adequacy, or settles below the churn threshold; apdex_t is less than five times the healthy run's mean response time; the runway at zero customers is longer than the game (bankruptcy cannot happen); a felt event fires after the game's last 1st (the customers it costs cost no cash within the game).

## TECHNICAL INTERFACE
Warnings in the validation report.

## EXPECTATION
Each warning has a valid fixture that produces it and still validates.
