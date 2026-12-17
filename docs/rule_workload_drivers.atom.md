---
id: rule_workload_drivers
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
tags: [v0.5,workloads]
parents:
  - [[req_more_boxes]]
dependents:
  - [[specification_scenario_workloads]]
  - [[specification_sim_workloads_api]]
type: RULE
human_name: The three workload drivers
---

# The three workload drivers

## INTENT
Three drivers cover batches, work that follows customers, and constant background traffic.

## THE RULE / LOGIC
scheduled: arrivals at the first step at a given rate while it runs, every a given interval (1 hour to 30 days), from a given UTC time, for a given duration. per_active_customer: the sum over the named segments of customers times their activity times a rate (users for a contract segment). steady: a constant rate, or one following a named segment's activity.

## TECHNICAL INTERFACE
Driver fields.

## EXPECTATION
- A scheduled workload running every day at 02:00 for two hours loads its box only in that window.
- A driver reads 0 from a segment that is not active.
