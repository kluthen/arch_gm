---
id: rule_hardware_sensor_for_sale
status: DRAFT
priority: 2
tags: [v0.6, monitoring]
dependents: []
layer: BUSINESS
version: 0.6
human_name: The hardware sensor is sold per site
parents:
  - [[req_monitoring]]
type: RULE
---

# The hardware sensor is sold per site

## INTENT
Watching the hardware can be bought as well as granted.

## THE RULE / LOGIC
A scenario may sell the hardware sensor, per site, as its own product. It gives exactly what a scenario's grant of it gives: the status of every part, array and power of the site. Scenarios that grant it still do, free. A part that appears during a game on a watched site has its status too, and one on a site whose sensor is for sale reads not monitored until it is bought.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A bought sensor and a granted one give the same figures for the same site.
