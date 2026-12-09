---
id: rule_incompatible_change_means_new_entry
status: REVIEW
layer: BUSINESS
version: 0.1
type: RULE
priority: 2
human_name: An incompatible change means a new entry
tags: [v0.1, scenario-format, registries, versioning]
parents:
  - [[req_scenario_contract]]
dependents:
  - [[module_registry]]
---

# An incompatible change means a new entry

## INTENT
Old scenarios never change meaning silently.

## THE RULE / LOGIC
Changing a registry entry incompatibly means adding a new entry with a new name beside the old one (a new churn model beside linear_hazard), never changing the old one's meaning. Old scenarios keep working, or fail loudly once an entry is retired.

## TECHNICAL INTERFACE
Registry entry names.

## EXPECTATION
No entry name is ever reused with a different parameter meaning.
