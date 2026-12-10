---
id: rule_validator_hardware_warnings
status: DRAFT
version: 0.4
priority: 2
human_name: Validator warnings for hardware
dependents: []
type: RULE
layer: BUSINESS
tags: [v0.4, validator, hardware]
parents:
  - [[req_sites_and_hardware]]
  - [[req_validator]]
---

# Validator warnings for hardware

## INTENT
The validator points out hardware a scenario cannot repair, or a cost it does not charge.

## THE RULE / LOGIC
Warnings, which do not fail validation: a part fails in the idle run and no route can replace it (no spare, nothing orderable of its kind, no ticket); a site box's size has a price, which is not charged; a part is past its expected retirement at the start (for the game master to confirm the intent); a model marked hidden that nothing unlocks (no offer's unlock_models, no catalogue_change); a site has background power cuts and no UPS.

## TECHNICAL INTERFACE
Validator warnings.

## EXPECTATION
Each warning has a fixture scenario that raises it.
