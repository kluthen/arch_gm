---
id: rule_host_metrics_basic_sensor
status: REVIEW
tags: [v0.1, catalogue, sensors, visibility]
dependents: []
layer: BUSINESS
parents:
  - [[req_simplest_catalogue]]
type: RULE
version: 0.1
priority: 2
human_name: Sensor: basic host metrics
---

# Sensor: basic host metrics

## INTENT
The player gets the basic host metrics a hosting provider shows, and they fail with the box they watch.

## THE RULE / LOGIC
host_metrics_basic is on every box, free and not removable. Each minute it publishes, for its box: cpu, the mean busy share over the minute's ticks the box was up, as an integer percent rounded half up; mem, the mean of memory ÷ RAM over the same ticks, as an integer percent capped at 100. If the box was up for none of the minute's ticks, the minute has no data for both: the agent runs on the box and dies with it. History is kept for 14 days.

## TECHNICAL INTERFACE
Observables <box>.cpu and <box>.mem, at one-minute resolution, or no data.

## EXPECTATION
A box down for a whole minute shows no data for cpu and mem in that minute; a box up part of a minute reports the mean over its up ticks.
