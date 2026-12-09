---
id: rule_playtest_never_in_ci
status: REVIEW
human_name: Playtests never run in CI
tags: [v0.1, playtest, quality]
parents:
  - [[req_playtest]]
type: RULE
dependents: []
layer: BUSINESS
version: 0.1
priority: 2
---

# Playtests never run in CI

## INTENT
LLM playtests cost time and money, so they run deliberately.

## THE RULE / LOGIC
A playtest runs once per scenario, at publication, started by the owner or by the game master after validation; never in CI.

## TECHNICAL INTERFACE
bin/playtest, run by hand.

## EXPECTATION
No CI workflow starts a playtest.
