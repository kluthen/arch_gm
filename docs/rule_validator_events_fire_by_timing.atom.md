---
id: rule_validator_events_fire_by_timing
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.3
parents:
  - [[req_validator]]
dependents: []
priority: 2
human_name: Events fire, by timing
tags: [v0.3, validator, events]
---

# Events fire, by timing

## INTENT
Every event the game master wrote is shown to happen, in the form its timing allows.

## THE RULE / LOGIC
In the idle run: a background event fires at least once; an opportunity fires when its offer opens; a conditional event that does not fire is a warning, not a finding, since it may be meant for one line of play only and is checked on the author path.

## TECHNICAL INTERFACE
Validator stage events fire; the report's events.

## EXPECTATION
- A background event with no occurrence before the idle run ends is a finding.
- A conditional event whose condition never holds in the idle run passes with a warning.
