---
id: rule_loss_rates_guidance
status: STABLE
parents:
  - [[req_data_durability]]
  - [[req_scenario_authoring]]
dependents: []
type: RULE
version: 0.5
priority: 2
tags: [v0.5,game-master,data]
layer: BUSINESS
human_name: Data-loss rates guidance for the game master
---

# Data-loss rates guidance for the game master

## INTENT
Losses should be as rare as in real life, so protection is a bet and not a certainty.

## THE RULE / LOGIC
The game master's tuning notes give the rates of the events as assumptions: an operator's deletion about once in 3 years; ransomware reaching the backups about 2% a year for a small business; a multi-hour outage of a cloud region about 0.3 a year; and tiers that match the business each data serves.

## TECHNICAL INTERFACE
scenario-writing tuning notes.

## EXPECTATION
A scenario's data-loss events follow these rates unless the lesson says otherwise.
