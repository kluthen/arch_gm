---
id: rule_validator_hardware_checks
status: DRAFT
layer: BUSINESS
version: 0.4
priority: 2
human_name: Validator: hardware references and semantics
tags: [v0.4, validator, hardware]
parents:
  - [[req_sites_and_hardware]]
  - [[req_validator]]
dependents: []
type: RULE
---

# Validator: hardware references and semantics

## INTENT
A scenario with hardware is well-formed before anyone plays it.

## THE RULE / LOGIC
The references and semantics stage also checks: every model resolved and valid, covering the preset; every part, site, spare, offer and event naming known models, parts and sites; part ids unique; kinds in the right places (a disk in an array, a switch on a site), counts and levels consistent; no player's network gear on a shared site; a site box's sizes (only its own); and a segment reaching a box on a site with no internet line is a finding.

## TECHNICAL INTERFACE
Validator findings at the references stage.

## EXPECTATION
A scenario with a switch inside a box, a raid1 of one disk, or a segment reaching a box on a site without a line, fails validation with the finding.
