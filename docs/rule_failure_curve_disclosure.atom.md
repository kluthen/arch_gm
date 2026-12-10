---
id: rule_failure_curve_disclosure
status: DRAFT
layer: BUSINESS
priority: 2
human_name: The game master may disclose failure curves
parents:
  - [[req_hardware_player_view]]
version: 0.4
tags: [v0.4, visibility, hardware]
dependents: []
type: RULE
---

# The game master may disclose failure curves

## INTENT
A teacher can show the bathtub curve to the player, or keep it to be learnt.

## THE RULE / LOGIC
The scenario's hardware.disclose lists what the player is shown beyond the default. The key failure_curve adds each model's curve for the preset to the shop and the asset inventory. The set of disclosure keys is open, for later additions.

## TECHNICAL INTERFACE
Scenario hardware.disclose: [failure_curve].

## EXPECTATION
Without disclose, no failure curve appears in the player view; with failure_curve, every model in the shop and the inventory shows its preset's curve.
