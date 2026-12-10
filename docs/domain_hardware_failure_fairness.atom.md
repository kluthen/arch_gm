---
id: domain_hardware_failure_fairness
status: DRAFT
dependents:
  - [[rule_validator_runs_with_hardware]]
version: 0.4
priority: 2
human_name: A failure drawn by chance must not feel unfair
parents:
  - [[req_sites_and_hardware]]
type: DOMAIN
layer: BUSINESS
tags: [v0.4, hardware, personas, fairness]
---

# A failure drawn by chance must not feel unfair

## INTENT
A disk failing by a random draw can feel unfair to a learner; the design answers that tension rather than removing failures.

## THE RULE / LOGIC
Failures are fixed by the scenario's seed and rise with age, so a game replays the same failures and old parts fail more; each part's install date and expected retirement date are available to the player; the game master chooses the failure-rate preset and sees every drawn failure, in the validator's report, before students play.

## TECHNICAL INTERFACE
Context for the failure draw, the asset inventory and the validator's idle-run report. No direct interface.

## EXPECTATION
No hardware mechanic draws a failure the game master cannot see before play, or hides a part's age from the player.
