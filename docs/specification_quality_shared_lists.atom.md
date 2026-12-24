---
id: specification_quality_shared_lists
status: REVIEW
type: SPECIFICATION
parents:
  - [[req_quality]]
dependents: []
layer: ARCHITECTURE
version: 0.5
priority: 2
human_name: The exceptions list
tags: [v0.5.2]
---

# The exceptions list, the ownership table and the sizes

## INTENT
The engine's split and the code's growth are checked against three committed lists every release reads the same way: the exceptions to the per-type size limits, the table saying who owns which state, and the planned sizes. None is kept in a person's head.

## THE RULE / LOGIC
- Three committed lists, all under tools/quality/, each shared by every chunk of a release: the exceptions list (tools/quality/type-exceptions.txt), the ownership table (tools/quality/ownership/owners.txt) and the sizes (tools/quality/package-sizes.txt).
- The exceptions list holds one line per Go type that exceeds a limit (40 declared methods, 20 fields): the type, the limit it exceeds, its ceiling and its reason. A ceiling only falls. A type at or under its limit loses its line. Adding a line or raising a ceiling is the owner's decision; lowering a ceiling or removing a line is anyone's. The shape tool fails on a type over a limit that is not listed, on a type over its ceiling, and on a line for a type no longer over its limit; it prints a ceiling above the type's count as one that can fall.
- The exceptions list's format: one line per type, `<package dir> <type> <methods|fields> <ceiling> <reason...>`, fields separated by blanks, the reason the rest of the line; `#` starts a comment line.
- The list opens with every type over a limit when the check lands, at its current count. In the engine each line names the cut that removes it; outside the engine each line says it is outside v0.5.2. The list is re-evaluated with the owner at the release's close.
- The ownership table names each owner (a subsystem, or one of durability's nine types), the state types each owns, the files of free functions each owns, a split mark and a done list. A test in tools/quality/ownership reads the engine's packages (internal/sim and below, tests excluded) with go/types and fails on any function that reads or writes an unexported field of a type owned by another owner; a keyed composite literal counts as writes. A function's owner is its receiver type's owner, or, for a free function, its file's owner. An owner is held to this from the chunk that marks it split and is listed done once its package passes; a done owner never goes back; the rule binds when either side of an access is split or done. No owner is marked split at the start. The table fails when it names a type or a file the code no longer holds.
- The ownership table's format: one record per line, `#` starting a comment; `owner NAME` declares an owner; `type NAME PKGDIR TYPE...` gives the state types it owns in a package directory; `files NAME FILE...` gives the repo-relative files of free functions it owns; `split NAME` marks it split; `done NAME` lists it done; `view PKGDIR TYPE...` names types held to the views' rule (no write of state, no pointer to it handed out) beside those called View or ending in View.
- The sizes hold the planned size, in functions and lines, of every Go package and every folder of web/, and the planned figures of sim.Game (its own methods, its fields, its fields with the embedded groups opened, the methods it gets from its read-only views, the functions that take the whole game, and the methods on the other types that hold it), one column a cut, with a line naming the current cut for Go and one for web/. A package or folder fails past its plan plus the margin (2 functions or 2 %, 60 lines or 3 %, the larger), without a row, or as a row without one; a figure of sim.Game fails past its plan, without margin, and so does a method sim.Game gets by embedding anything but a read-only view. A code file no measure saw fails, as does an import from tests/ in web/src. Lowering a figure is anyone's; raising one or adding a row is the owner's decision; a current-cut line only moves forward. The check is outside the ratchet: neither the baseline nor QUALITY_ALLOW reaches it. It holds for every version.

## TECHNICAL INTERFACE
tools/quality/type-exceptions.txt; tools/quality/ownership/owners.txt; tools/quality/package-sizes.txt. The shape tool (tools/quality/shape/main.go) reads the first, the ownership test (tools/quality/ownership/ownership_test.go) the second; shape measures the Go sizes and sim.Game (sizes.go, reading the views from the ownership table), ESLint the sizes of web/ (web/eslint.quality.config.js), and tools/quality/report.mjs compares both with the third.

## EXPECTATION
- Each check fails on a planted fault: a type with a 41st method, a foreign unexported field read inside an owner marked split in a fixture, and a package past its margin or without a row. A fix that stays inside the margin passes.
- The three checks run in the quality gate and in its chunk form, the sizes over every row, and the ratchet holds no per-type total and no planned size.
