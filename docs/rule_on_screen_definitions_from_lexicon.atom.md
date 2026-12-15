---
id: rule_on_screen_definitions_from_lexicon
status: STABLE
dependents:
  - [[specification_ui_v05_durability_slices]]
  - [[specification_ui_v05_store_slices]]
type: RULE
layer: BUSINESS
priority: 2
tags: [v0.2, ui, words]
parents:
  - [[req_browser_ui]]
version: 0.2
human_name: Every game term is defined on screen
---

# Every game term is defined on screen

## INTENT
A player with no teacher understands every word the game uses, and the game's words mean the same everywhere.

## THE RULE / LOGIC
Every game term the UI shows (box, size, utilisation, no data, alert rule, firing, acknowledge, notice, run until, MRR, churn, overdraft, ledger, briefing, and every other) has its definition one action away (hover, focus or tap on the term), in plain words. The definitions are written from the project lexicon's meanings, and every defined term is a lexicon term: a new on-screen term enters the lexicon first. The UI is in English, in the lexicon's terms.

## TECHNICAL INTERFACE
The UI's glossary of on-screen definitions, checked against the project lexicon.

## EXPECTATION
Every term the UI defines is a term of the lexicon, and a check fails when one is not; every game term on screen opens its definition by hover, focus or tap.
