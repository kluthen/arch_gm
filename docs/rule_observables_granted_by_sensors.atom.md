---
id: rule_observables_granted_by_sensors
status: STABLE
type: RULE
priority: 2
tags: [v0.1, visibility, sensors]
dependents:
  - [[api_game_reads]]
  - [[module_view]]
  - [[specification_observable_names]]
layer: BUSINESS
version: 0.1
human_name: Observables are granted, by the game or by sensors
parents:
  - [[req_visibility_and_availability]]
---

# Observables are granted, by the game or by sensors

## INTENT
What the player can see is a set of named quantities, granted explicitly, so seeing more can later be bought without changing the rules.

## THE RULE / LOGIC
Every quantity a view can show is an observable with a stable name: <box>.cpu, <box>.mem, <segment>.customers, customers (all segments), mrr, cash, unbilled; the omniscient view adds names such as <box>.backlog, <segment>.satisfaction, journey.apdex. The player view contains an observable only if something grants it: business observables (cash, ledger, customers, MRR, notices, time) are granted by the game itself; technical observables are granted by sensors attached to boxes. A sensor produces data only while what it runs on is up.

## TECHNICAL INTERFACE
Observable names in history, alert conditions, stop conditions and stream frames; the stream's hello message lists the observables in its view.

## EXPECTATION
No technical observable appears in the player view without a sensor granting it.
