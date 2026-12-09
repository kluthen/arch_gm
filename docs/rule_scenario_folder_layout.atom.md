---
id: rule_scenario_folder_layout
status: STABLE
version: 0.1
priority: 2
tags: [v0.1, scenario-format, authoring]
type: RULE
layer: BUSINESS
human_name: The scenario folder
parents:
  - [[req_scenario_contract]]
dependents:
  - [[specification_scenario_folder]]
---

# The scenario folder

## INTENT
Everything about a scenario lives together, versioned, under one name.

## THE RULE / LOGIC
A scenario lives in scenarios/<id>/, and its id is the folder name: whenever the file is read as a folder's scenario.yaml, the validator rejects an id that is not the folder's name, at its references and semantics stage. The folder holds: scenario.yaml (the scenario, authoritative); brief.md (the brief the game master was given, and its design notes); validation.json (the last validator report, written by validate --write); and a playtest/ subfolder with report.md (the playtester's report), summary.json (the launcher's summary of every game played), games/<n>.save.json (every game of the playtest, in order) and solution.save.json (the reference solution). Everything there is versioned in git; there is no sealed part: keeping the events from the player is the interface's job.

## TECHNICAL INTERFACE
The scenarios/ directory; the server's --scenarios root.

## EXPECTATION
Every scenario folder holds its scenario.yaml with an id equal to the folder name; after a playtest it holds the report, every game's save, the summary and the reference solution.
