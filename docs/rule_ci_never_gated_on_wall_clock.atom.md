---
id: rule_ci_never_gated_on_wall_clock
status: DRAFT
type: RULE
version: 0.1
parents:
  - [[req_quality]]
dependents:
  - [[specification_ci_jobs]]
layer: BUSINESS
priority: 2
human_name: CI is never gated on wall-clock speed
tags: [v0.1, quality, performance]
---

# CI is never gated on wall-clock speed

## INTENT
Shared, noisy CI runners never fail a correct change.

## THE RULE / LOGIC
Nothing in CI is gated on wall-clock speed. CI may print timings but never fails on them; performance budgets are measured on the reference machine.

## TECHNICAL INTERFACE
CI workflows.

## EXPECTATION
No CI job fails on a timing.
