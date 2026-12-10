---
id: rule_failure_rate_presets
status: DRAFT
layer: BUSINESS
priority: 2
parents:
  - [[req_hardware_catalogue]]
dependents:
  - [[module_hardware_catalogue]]
version: 0.4
human_name: Failure-rate presets
tags: [v0.4, hardware, catalogue, failures]
type: RULE
---

# Failure-rate presets

## INTENT
The game master chooses how harsh the hardware is, for the whole game, without retuning every model.

## THE RULE / LOGIC
Each part model carries two failure curves, modern (recent fleet data) and harsh (older field studies). The scenario's hardware.preset (modern, the default, or harsh) picks which curve every model uses, for the whole game. A parts shortage is scenario data: the scenario raises a model's price and lead time.

## TECHNICAL INTERFACE
Scenario hardware.preset: modern | harsh.

## EXPECTATION
The same scenario with preset harsh draws failures from the harsh curves of every model, and with no preset from the modern ones.
