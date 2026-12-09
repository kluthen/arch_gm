---
id: rule_scenario_size_limits
status: DRAFT
human_name: Scenario size limits
tags: [v0.3, scenario-format, validator, limits]
dependents: []
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
parents:
  - [[req_scenario_contract]]
  - [[rule_scenario_input_bounded]]
---

# Scenario size limits

## INTENT
A richer scenario is still untrusted input, so its size is bounded and its cost does not grow with customers.

## THE RULE / LOGIC
A scenario has at most 8 segments; 6 journeys per segment; 100 accounts per contract segment, those offers add included; 64 events; 1,000 background occurrences in all; 16 effects per offer; 32 objectives, those offers add included. The file's 1 MiB and depth 32 caps stay.

## TECHNICAL INTERFACE
Validator findings at the schema and references stages.

## EXPECTATION
A scenario one past any of these limits is refused.
