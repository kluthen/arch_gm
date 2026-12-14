---
id: entity_customer_minute_inputs
status: STABLE
priority: 2
human_name: The customer model minute inputs
tags: [v0.1, architecture, customer-model]
dependents:
  - [[specification_sim_losses]]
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
- The fields: E, the segment's weighted exposure over the minute (the sum over its journeys of each journey's weight times its offered requests); XE, the same sum with each journey's requests weighted by its Apdex; Asum, the segment's activity summed over the minute's sixty ticks; Reputation, the company's reputation as the acquisition stage reads it; Losses, the minute's data losses settled, each as its b in (0, 1], in loss order, none in every minute without one (the size of the shock a settled loss gives, rule_loss_shock_on_customers). With one journey of weight 1, E and XE are the journey's offered requests and request-weighted Apdex sum. The models derive the minute's Apdex as the segment felt it, X = XE / E, and the active share f = Asum / 60; with E below 1e-9 the minute has no traffic; Losses is read with or without traffic.
- Each segment has its own inputs, from its own journeys and activity only: a marketing push's visitors and the other segments' traffic count in none of them.
- The struct belongs to the customers package, not to the flow: the simulation fills it from its minute integrals (specification_segment_minute_integrals), so customers and flow do not import each other.
- Every trait model's minute method takes the whole struct. A later input is a new field, read by the models that need it and ignored by the others, as Reputation is read by bass alone.

## TECHNICAL INTERFACE
internal/customers: the minute inputs type, taken by the segment's minute step and by each trait model's minute method.

## EXPECTATION
Adding a field to the struct leaves every existing model's code and results unchanged.
