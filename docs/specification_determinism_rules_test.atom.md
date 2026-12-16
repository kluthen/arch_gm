---
id: specification_determinism_rules_test
status: STABLE
layer: ARCHITECTURE
priority: 2
version: 0.1
human_name: The determinism rules test and its package sets
tags: [v0.1, architecture, determinism]
parents:
  - [[req_deterministic_simulation]]
dependents: []
type: SPECIFICATION
---

# The determinism rules test and its package sets

## INTENT
The determinism rules that can be read from the source are enforced by a test over named package sets, not by memory or review alone.

## THE RULE / LOGIC
- Two package sets. The simulation packages compute game state: sim, every package under internal/sim (found in the tree, so a new one is covered without a hand list), detmath, rng, money, flow, customers, ledger, content, hardware, registry, scenario, calendar. The presentation packages compute what a client is shown, or the validator's report, from game state: validate, view, avail, session, stream. The other packages (save, live, httpapi, client, cli) are in neither set; live reads the wall clock to pace a game and never computes a game quantity.
- A test in internal/detmath reads the sources of every package in both sets with the standard library's Go parser and fails when a package in either set imports math/rand, math/rand/v2 or unsafe, or calls math.Exp, or when a simulation package starts a goroutine or calls time.Now, time.Since or time.Until.
- The test also refuses a dot import of math or time in either set, which would hide their functions from the check.
- A listed package not yet in the tree is skipped. A new simulation package outside internal/sim, or a new presentation package, is added to its set in the change that creates it.
- Iteration over maps is left to review and to the test that runs the same game twice in one process and compares the state hash.

## TECHNICAL INTERFACE
internal/detmath/rules_test.go: the two package lists and the source checks.

## EXPECTATION
- The test flags a fixture for each construct it refuses: a math/rand, math/rand/v2 or unsafe import, a math.Exp call, and, in a simulation package, a go statement and a time.Now call.
- A wall-clock call in a nested package under internal/sim is found without that package being listed; a testdata directory is not read.
- Every package in the two sets that exists passes.
