---
id: rule_data_growth_guidance
status: STABLE
type: RULE
version: 0.5
priority: 2
human_name: Data growth guidance for the game master
tags: [v0.5,game-master,data]
parents:
  - [[req_more_boxes]]
  - [[req_scenario_authoring]]
dependents: []
layer: BUSINESS
---

# Data growth guidance for the game master

## INTENT
A scenario's data should grow like a real service's, so a disk fills in a believable time.

## THE RULE / LOGIC
The game master sets a data's start size and its steps' writes_kb so that yearly growth lands near 100 MB per active user per year (range 12 to 1,200 MB), index overhead included.

## TECHNICAL INTERFACE
scenario-writing tuning notes.

## EXPECTATION
A scenario's data grows within that range per active user per year.
