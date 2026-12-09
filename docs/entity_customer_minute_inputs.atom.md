---
id: entity_customer_minute_inputs
status: STABLE
priority: 2
human_name: The customer model minute inputs
tags: [v0.1, architecture, customer-model]
dependents: []
version: 0.1
parents:
  - [[req_customer_model]]
  - [[rule_slow_layers_read_minute_integrals]]
type: ENTITY
layer: ARCHITECTURE
---

# The customer model minute inputs

## INTENT
What the customer model reads each minute is one struct, so a later input reaches the models without changing their signatures.

## THE RULE / LOGIC
- The fields: E, the offered requests over the minute; XE, the request-weighted Apdex sum; Asum, the activity summed over the minute's sixty ticks. The models derive the minute's Apdex X = XE / E and the active share f = Asum / 60; with E below 1e-9 the minute has no traffic.
- The struct belongs to the customers package, not to the flow: the simulation fills it from the flow's minute integrals, so customers and flow do not import each other.
- Every trait model's minute method takes the whole struct. A later input (a data-loss shock, for instance) is a new field, read by the models that need it and ignored by the others.

## TECHNICAL INTERFACE
internal/customers: the minute inputs type, taken by the segment's minute step and by each trait model's minute method.

## EXPECTATION
Adding a field to the struct leaves every existing model's code and results unchanged.
