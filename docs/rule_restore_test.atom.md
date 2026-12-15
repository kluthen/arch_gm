---
id: rule_restore_test
status: STABLE
layer: BUSINESS
human_name: Restore tests
tags: [v0.5,durability,restore,testing]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_restore_expected_end]]
  - [[specification_sim_restore]]
type: RULE
version: 0.5
priority: 2
---

# Restore tests

## INTENT
A backup is only a backup once it has been restored.

## THE RULE / LOGIC
A restore test is the restore button aimed at another box of the source's kind, or a policy's test_every and test_into. It runs as a restore into that box, which keeps serving its own data; the test's copy uses its space while it runs and is discarded at the end; the source is not touched. An image test needs a spare box: it is restoring during the test and comes back as it was. A test tells the player whether the copy is usable (hidden until then), marking it proved or failed, and its measured duration, the RTO to expect. Tests cost their load and transfer.

## TECHNICAL INTERFACE
Policy test_every, test_into.

## EXPECTATION
- A test proves a copy and measures its time; a test of a broken copy marks it failed.
