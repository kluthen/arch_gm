---
id: rule_observables_granted_by_sensors
status: STABLE
type: RULE
priority: 2
tags: [v0.1, visibility, sensors]
dependents:
  - [[api_game_reads]]
  - [[module_view]]
  - [[rule_hardware_health_sensor]]
  - [[specification_observable_names]]
  - [[specification_sim_figure_access]]
layer: BUSINESS
version: 0.4
human_name: Observables are granted, by the game or by sensors
parents:
  - [[req_visibility_and_availability]]
---

# Observables are granted, by the game or by sensors

## INTENT
What the player can see is a set of named quantities, granted explicitly, so seeing more can later be bought without changing the rules.

## THE RULE / LOGIC
Every quantity a view can show is an observable with a stable name: <box>.cpu, <box>.mem, <segment>.customers, customers (all segments), <segment>.mrr, mrr, cash, unbilled, and, for a segment with signals, <segment>.tickets and social; under the hardware_health sensor, <part>.status, <box>.array and <site>.power; the omniscient view adds names such as <box>.backlog, <segment>.satisfaction, <segment>.remembered, reputation, journey.apdex. The player view contains an observable only if something grants it: business observables (cash, ledger, customers, MRR, signals, notices, time) are granted by the game itself; technical observables are granted by sensors: host_metrics_basic on boxes, hardware_health on a scenario's sites and their parts. A sensor produces data only while what it runs on is up and the player can reach it. A segment not yet active has no observable in the player view. One gate in the simulation decides how every observable's value reaches the player, and screens, alert rules, history and stream all pass it, so nothing hidden on one route is shown on another; what the player learns of hardware by being on a site is not an observable and does not pass it.

## TECHNICAL INTERFACE
Observable names in history, alert conditions, stop conditions and stream frames; the stream's hello message lists the observables in its view.

## EXPECTATION
No technical observable appears in the player view without a sensor granting it.
