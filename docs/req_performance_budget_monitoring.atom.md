---
id: req_performance_budget_monitoring
status: DRAFT
version: 0.6
priority: 2
human_name: Performance with everything monitored
dependents: []
tags: [v0.6, monitoring]
parents:
  - [[req_monitoring]]
type: REQUIREMENT
layer: BUSINESS
---

# Performance with everything monitored

## INTENT
Monitoring everything must not make the game slow, and monitoring nothing costs nothing.

## THE RULE / LOGIC
- The speed limits that hold without monitoring hold with everything monitored.
- The history of figures may take up to 128 MiB, so that the largest game, fully monitored, keeps its 14 days.
- Loading a game reads its history back within a second.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- On an idle machine, the largest map with everything monitored meets the speed limits.
