---
id: specification_scenario_workloads
status: REVIEW
type: SPECIFICATION
version: 0.5
priority: 2
human_name: The scenario block of workloads and their drivers
tags: [v0.5,architecture,scenario-format,workloads]
layer: ARCHITECTURE
parents:
  - [[rule_call_tree_start_points]]
  - [[rule_workload_drivers]]
  - [[rule_workloads_beyond_customers]]
dependents: []
---

# The scenario block of workloads and their drivers

## INTENT
A workload is traffic that is not a customer journey, written as a call tree with a driver that says when and how much it arrives.

## THE RULE / LOGIC
- architecture gains an optional workloads list, each {id, label, steps, driver, source}: steps are a call tree as for a journey (id, from, cpu_ms and the step costs); source names a third party for inbound traffic, absent for internal traffic. A workload has no weight, Apdex threshold, timeout or requires.
- The driver is a tagged value, its kind a registry-checked word, an entry of the workload drivers registry (api_registry_entry_interfaces), with its own parameters: scheduled {rate, every (1 hour to 30 days), at (a UTC time), runs_for}; per_active_customer {segments (a list of segment ids), rate}; steady {rate, follows (an optional segment id)}. Units and ranges come from the driver's parameter specification, as every other parameter's.
- A workload's first step may be at any box; a workload with a source starts at a server box. An internal workload's first step makes no call and is always reached; an inbound one's is called from outside, by its third party, and is reached as a segment's call is. A workload's id is never workload (a reserved identifier). Ids are unique among workloads; the list is capped at 32.
- Absent, the list is empty and not written in the canonical JSON.

## TECHNICAL INTERFACE
internal/scenario/types.go, decode.go, semantics.go, canonical.go; the driver kinds are entries of the workload drivers registry, internal/content/workload_drivers.go (scheduled, per_active_customer, steady), their parameters' specifications read by the scenario's checks; the catalogue and schema regenerated.

## EXPECTATION
- A nightly scheduled workload, a steady background one and an inbound one with a source load; a source naming no third party is refused.
- The three drivers appear in the game master's catalogue with their parameters.
- A scenario without workloads has the canonical JSON it had.
