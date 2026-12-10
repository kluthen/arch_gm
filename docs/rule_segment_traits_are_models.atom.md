---
id: rule_segment_traits_are_models
status: STABLE
layer: BUSINESS
version: 0.3
human_name: A segment is a kind plus one model per trait
tags: [v0.1, scenario-format, registries, customer-model]
parents:
  - [[req_scenario_contract]]
dependents:
  - [[api_registry_entry_interfaces]]
  - [[module_customer_segment]]
  - [[rule_traits_renewal_and_signals]]
type: RULE
priority: 2
---

# A segment is a kind plus one model per trait

## INTENT
Richer customer behaviour arrives as new models chosen per segment, not as a rewrite.

## THE RULE / LOGIC
A segment is a segment kind plus one model per trait (activity, journey, satisfaction, churn, acquisition, billing, renewal, signals). The segment kind lists which traits it requires, which it takes with a default model when omitted, which it refuses, and which models it accepts for each.

## TECHNICAL INTERFACE
Segment fields kind and each trait's model.

## EXPECTATION
A segment naming a model its kind does not accept, or a trait block its kind refuses, is rejected.
