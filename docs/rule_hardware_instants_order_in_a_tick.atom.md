---
id: rule_hardware_instants_order_in_a_tick
status: DRAFT
layer: BUSINESS
version: 0.4
priority: 2
parents:
  - [[req_parts_and_failures]]
  - [[rule_tick_processing_order]]
dependents:
  - [[specification_hardware_instants_queue]]
  - [[specification_sim_site_front]]
type: RULE
human_name: Hardware instants within a tick
tags: [v0.4, hardware, determinism, clock]
---

# Hardware instants within a tick

## INTENT
Several hardware instants may fall on one tick; their order is fixed, so a game replays identically.

## THE RULE / LOGIC
Hardware instants are completions, in the tick's existing class order (billing, completions, events, actions). Among them: power returning and outages ending, then ticket resolutions, then deliveries, then arrivals (and a repair the player travelled to do, applying on arrival), then rebuild and reinstall ends, then failures; ties in the order the scenario lists sites, boxes and parts. A power cut or a scripted failure is an event, after the completions; a player's action comes last.

## TECHNICAL INTERFACE
The tick's processing order.

## EXPECTATION
A delivery and a failure on the same tick apply delivery first, so a spare delivered on the tick a disk fails is on the shelf when the failure lands.
