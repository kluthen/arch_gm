---
id: rule_absent_data_is_data
status: STABLE
type: RULE
version: 0.4
priority: 2
human_name: Absent data is data
layer: BUSINESS
tags: [v0.1, visibility, sensors]
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[module_view]]
  - [[specification_observable_names]]
---

# Absent data is data

## INTENT
A crash is never announced, but it is never invisible either: the metrics go blank, as they would in production. From afar, an unreachable box and a dead one look the same.

## THE RULE / LOGIC
A box that crashed shows no data from the first full minute it is down; a box the player cannot reach shows no data for every minute that ends while the player cannot reach it. That is the hint the monitoring gives, and it is honest: the basic metrics agent runs on the box and dies with it, and its data cannot cross a network that is down; so from afar an unreachable box and a dead one look the same, and going on site tells them apart. A player who sets an alert rule on no data is woken by it. Customers' signals (support tickets, social mentions), in a scenario that gives a segment signals, come later and only if customers felt the outage; no notice ever names the crash or its cause.

## TECHNICAL INTERFACE
Observables <box>.cpu and <box>.mem report no data; alert conditions <box>.cpu=nodata and <box>.mem=nodata.

## EXPECTATION
A crashed box's cpu and mem show no data from its first full minute down, and a nodata alert rule on it fires at that minute's evaluation; a running box on a site whose only switch has failed shows no data the same way.
