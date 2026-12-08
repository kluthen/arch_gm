---
id: rule_bugs_fixed_test_first
status: DRAFT
type: RULE
version: 0.1
human_name: Bugs are fixed test-first
tags: [v0.1, quality]
dependents: []
layer: BUSINESS
priority: 2
parents:
  - [[req_quality]]
---

# Bugs are fixed test-first

## INTENT
A fixed bug stays fixed.

## THE RULE / LOGIC
A bug is fixed test-first: a failing test reproduces the defect before the fix.

## TECHNICAL INTERFACE
The test suites.

## EXPECTATION
Every bug fix lands with a test that fails without it.
