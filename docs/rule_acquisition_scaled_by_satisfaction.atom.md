---
id: rule_acquisition_scaled_by_satisfaction
status: REVIEW
tags: [v0.1, customer-model, acquisition]
parents:
  - [[req_customer_model]]
dependents: []
priority: 2
human_name: Acquisition scales with satisfaction
type: RULE
layer: BUSINESS
version: 0.1
---

# Acquisition scales with satisfaction

## INTENT
Happy customers recommend the service; unhappy ones do not, and growth slows.

## THE RULE / LOGIC
Sign-ups arrive at a steady per_month rate, scaled each minute by a word-of-mouth proxy and, optionally, by how full the market is: w = clamp((S − θ_acq)/(1 − θ_acq), 0, 1); v = independent_share + (1 − independent_share)·w; m = 1 − N/market_size, clamped at 0 (1 without a market size). The acquisition accumulator grows by per_month/(30 × 1440) × v × m. The independent share is sign-ups that do not depend on satisfaction (people who find the service on their own), so a service fixed slowly still regrows.

## TECHNICAL INTERFACE
Trait model steady_rate, parameters per_month, threshold, independent_share, market_size; customers_won notice.

## EXPECTATION
With satisfaction at or below the acquisition threshold, sign-ups continue at the independent share of the rate only.
