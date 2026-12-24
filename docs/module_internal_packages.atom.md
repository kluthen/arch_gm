---
id: module_internal_packages
status: STABLE
version: 0.1
human_name: The Go module and its internal packages
parents:
  - [[req_engine_api]]
  - [[rule_one_engine_one_binary]]
type: MODULE
layer: ARCHITECTURE
priority: 2
tags: [v0.1, architecture, repository]
dependents: []
---

# The Go module and its internal packages

## INTENT
The engine is one Go module whose only public surface is the archgm binary, each concern in a package of its own.

## THE RULE / LOGIC
- Module path github.com/kluthen/arch_gm.
- cmd/archgm is the single binary's entry point. Every other engine package is under internal/; a package leaves internal/ only when an outside consumer needs it. The playtest launcher lives under tools/playtest, outside the binary.
- The packages: sim, detmath, rng, money, calendar, flow, customers, ledger, registry, content, hardware, jsonschema, scenario, validate, view, avail, session, save, stream, live, httpapi, client, cli, version, webui, each holding the one concern its name gives (the clock and tick loop; the exponential and platform guard; randomness; amounts; the game's calendar (seconds per minute, hour, day and year, the longest game's days, instants and ticks, the next midnight); the flow model; segments; the ledger; the registry framework; the registry entries; the hardware catalogue, module_hardware_catalogue; the JSON Schema builder the printed schemas share, which imports the standard library only; the scenario format and loader; the validator; views; availability; the game's operations; the save and snapshot files; stream messages; the live driver; the HTTP server; the player commands' client; the commands; the engine and API versions; the browser UI's built files, module_webui).
- version imports nothing, so any package reads the engine and API versions there: the commands print them and the scenario loader names the engine in its format version refusal, without importing cli.
- Three leaf packages sit under sim, each importing nothing of the engine above it: internal/sim/codec (the canonical encoding's encoder and decoder), internal/sim/notice (the notice types and the outbox in emission order) and internal/sim/clock (the game's start and end instants and the tick-to-date arithmetic, importing calendar). Only sim imports them, and session reads the notice names through sim.
- Ten packages under sim hold a subsystem's state and its commands, each importing nothing of sim: internal/sim/boxes (the boxes' state, size, queue, readings and minute sums, changed only through its commands), internal/sim/books (the company's money: the ledger, the billing dates, the expense lines, the receivables), importing boxes, internal/sim/site (the equipment on the sites and where the player stands, with its facts, its reads and the one-method Reacher it asks of what lies above), internal/sim/disks (what each box's disk holds: the data's sizes, the I/O queue backlogs, the stored totals, the object storage's month), importing boxes, books and site, internal/sim/boxlife (a box's state decided in one place, with the recovery records and the cloud region's outage), importing boxes, site and disks, internal/sim/traffic (the flow's input: the call trees and their groups, the layout of the boxes' order and back edges, the marks, the run's outputs), importing boxes, site, boxlife and disks, internal/sim/workloads (the scenario's workloads and third parties and their drivers), importing traffic, internal/sim/durability (the backups, copies, transfers, restores and losses, behind one front and one view), importing boxes, books, site, disks, boxlife and traffic, internal/sim/market (the customers' side: signals, segments, accounts, pushes and offers behind one front, read through value views), importing books, traffic and the packages below them, and internal/sim/monitoring (the alert engine and the observables' list, reading a figure through its Source), importing only the leaves. The leaf clock also gives the one exported seconds conversion, clock.Seconds. Each carries test-only forces that no game code calls (Force…, in force.go; the market's in its seam, market_seam.go).
- One more package under sim, internal/sim/figures, holds no state of its own: it adds each tick's box readings into the boxes' minute sums, by a command of the fleet (module_sim_figures). It imports nothing of sim or of monitoring.
- Their dependency direction is specification_package_dependencies; which of them fall under the determinism rules is specification_determinism_rules_test.

## TECHNICAL INTERFACE
go.mod; cmd/archgm/main.go; internal/<package>/; internal/sim/codec, internal/sim/notice and internal/sim/clock; internal/sim/boxes, internal/sim/books, internal/sim/site, internal/sim/disks, internal/sim/boxlife, internal/sim/traffic, internal/sim/workloads, internal/sim/durability, internal/sim/market, internal/sim/monitoring and internal/sim/figures; internal/version/version.go (EngineVersion, APIVersion); internal/webui/ (module_webui); tools/playtest/.

## EXPECTATION
- The archgm binary is built from cmd/archgm alone.
- Every engine package is under internal/.
- internal/version imports nothing, and archgm version prints the versions it holds.
