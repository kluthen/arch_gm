---
id: rule_validator_durability_warnings
status: STABLE
type: RULE
version: 0.5
priority: 2
tags: [v0.5,durability,validator]
layer: BUSINESS
human_name: The validator's durability warnings
parents:
  - [[req_data_durability]]
  - [[req_validator]]
dependents: []
---

# The validator's durability warnings

## INTENT
The author trusts a scenario's protection lesson before students see it.

## THE RULE / LOGIC
New warnings: a data with no policy, a tier no policy could meet, a policy whose estimate exceeds its target's free space, and a carry_to that is not a site. The validator's report adds each loss's achieved RPO and RTO and each tier objective's outcome on the idle run.

## TECHNICAL INTERFACE
Validation report.

## EXPECTATION
- Each warning has a fixture.
