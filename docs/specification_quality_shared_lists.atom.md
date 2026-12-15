---
id: specification_quality_shared_lists
status: DRAFT
type: SPECIFICATION
parents:
  - [[req_quality]]
dependents: []
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: The exceptions list and the ownership table
tags: [v0.5.2
---

# The exceptions list and the ownership table

## INTENT
A split of the engine is checked by two committed lists every release reads the same way: the exceptions to the per-type size limits, and the table saying who owns which state. Neither is kept in a person's head.

## THE RULE / LOGIC
- Two committed lists, both under tools/quality/, each shared by every later chunk of the release: the exceptions list (tools/quality/type-exceptions.txt) and the ownership table (tools/quality/ownership/owners.txt).
- The exceptions list holds one line per Go type that exceeds a limit (40 declared methods, 20 fields): the type, the limit it exceeds, its ceiling and its reason. A ceiling only falls. A type at or under its limit loses its line. Adding a line or raising a ceiling is the owner's decision; lowering a ceiling or removing a line is anyone's. The shape tool fails on a type over a limit that is not listed, or over its ceiling, and prints a ceiling that can fall.
- The list opens with every type over a limit when the check lands, at its current count. In the engine each line names the cut that removes it; outside the engine each line says it is outside v0.5.2. The list is re-evaluated with the owner at the release's close.
- The ownership table names each owner (a subsystem, or one of durability's nine types), the state types each owns, the files of free functions each owns, a split mark and a done list. A test in tools/quality/ownership reads the engine's packages with go/types and fails on any function that reads or writes an unexported field of a type owned by another owner. An owner is held to this from the chunk that marks it split and is listed done once its package passes; a done owner never goes back. No owner is marked split at the start.
- The lines' exact text format (separators, comment syntax, how an owner's types and files are written) is not fixed here: the chunk that builds each check fixes it, and this atom is then completed.

## TECHNICAL INTERFACE
tools/quality/type-exceptions.txt; tools/quality/ownership/owners.txt; the shape tool (tools/quality/shape/main.go) reads the first, the ownership test (tools/quality/ownership/ownership_test.go) reads the second.

## EXPECTATION
- Each check fails on a planted fault: a type with a 41st method, and a foreign unexported field read inside an owner marked split in a fixture.
- Both checks run in the quality gate and in its chunk form, and the ratchet holds no per-type total.
