---
id: rule_whole_customers_through_accumulators
status: STABLE
layer: BUSINESS
priority: 2
human_name: Whole customers through accumulators
tags: [v0.1, customer-model]
type: RULE
version: 0.3
parents:
  - [[req_customer_model]]
dependents: []
---

# Whole customers through accumulators

## INTENT
Customer counts are whole and deterministic, without randomness wherever customers come and go by the minute.

## THE RULE / LOGIC
Each accumulator (one per churn cause, one for acquisition, one for a marketing push's conversion) adds the expected fraction of a customer every minute; when it reaches one or more, that whole number of customers leaves (or joins) at that minute and the remainder stays. The accumulators start at one half, so expected losses and gains round to the nearest whole customer instead of always down. These use no random draw; a contract segment's customers are whole accounts, which join only through offers and leave only at renewal.

## TECHNICAL INTERFACE
Customer model state; the omniscient view shows the accumulators.

## EXPECTATION
Only whole customers leave or join; with the accumulators at one half, an expected loss of half a customer loses one.
