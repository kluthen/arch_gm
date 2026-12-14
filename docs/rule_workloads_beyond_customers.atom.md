---
id: rule_workloads_beyond_customers
status: STABLE
parents:
  - [[req_more_boxes]]
layer: BUSINESS
version: 0.5
priority: 2
human_name: Workloads: traffic that is not a customer journey
dependents:
  - [[specification_scenario_workloads]]
  - [[specification_sim_class_index]]
  - [[specification_state_workloads_section]]
type: RULE
tags: [v0.5,workloads]
---

# Workloads: traffic that is not a customer journey

## INTENT
Someone else's traffic shares your capacity: a batch job, a sync, a partner's webhooks.

## THE RULE / LOGIC
A scenario may declare workloads: each has an id, a label, steps (a call tree) and a driver, and inbound traffic names its source third party. A workload has no Apdex, timeout, weight or exposure; its classes share the boxes' queues, and its failure reaches customers only through the boxes it loads. Its success share is kept for its owner. Internal traffic is the game master's batches and syncs: the player has no action on them. A scheduled workload needs no state: whether it runs follows from the clock.

## TECHNICAL INTERFACE
Scenario block architecture.workloads {id, label, steps, driver, source}; observables workload.<id>.rate and .success in the omniscient view.

## EXPECTATION
- A nightly batch at a database slows the customers' queries during its window and not outside it.
- A scenario with no workloads creates none of their state.
