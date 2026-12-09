---
id: rule_traits_renewal_and_signals
status: DRAFT
human_name: Traits renewal and signals
tags: [v0.3, customer-model, scenario-format, registries]
dependents: []
type: RULE
version: 0.3
parents:
  - [[req_full_customer_model]]
  - [[rule_segment_traits_are_models]]
layer: BUSINESS
priority: 2
---

# Traits renewal and signals

## INTENT
Contracts and signals arrive as models chosen per segment, like every other customer behaviour.

## THE RULE / LOGIC
The segment trait list gains two traits: renewal and signals. The self_serve kind takes signals (default none) and no renewal; the contract kind requires activity and journey, takes satisfaction (default peak_end), renewal (default logistic_renewal), billing (default contract_invoice) and signals (default delayed_signals), and takes no churn and no acquisition trait. The signals trait has the models none and delayed_signals.

## TECHNICAL INTERFACE
Segment trait blocks renewal and signals; the segment kinds' allow-lists.

## EXPECTATION
- A self_serve segment without a signals block has no signals.
- A contract segment with a churn or acquisition block is refused.
