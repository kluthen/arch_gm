---
id: rule_hardware_health_sensor
status: DRAFT
parents:
  - [[req_hardware_player_view]]
  - [[rule_observables_granted_by_sensors]]
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
human_name: Sensor: hardware health
tags: [v0.4, sensors, hardware, alerts]
dependents:
  - [[specification_known_hardware_projection]]
---

# Sensor: hardware health

## INTENT
Watching the hardware is a choice the business pays for: the RAID controller's and the UPS's own alerts.

## THE RULE / LOGIC
The sensor hardware_health, granted by the game master per scenario, gives the observables <part>.status (0 working, 1 failed), <box>.array (0 ok, 1 degraded, 2 rebuilding, 3 lost) and <site>.power (0 on, 1 on battery, 2 off), with no data while the player cannot reach them. Alert rules may watch them.

## TECHNICAL INTERFACE
Sensor hardware_health; observables <part>.status, <box>.array, <site>.power.

## EXPECTATION
- With the sensor, an alert rule on <box>.array > 0 fires when a disk of the array fails, while the player is elsewhere and the site online.
- With the site offline, the sensor's observables show no data.
