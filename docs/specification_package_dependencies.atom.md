---
id: specification_package_dependencies
status: STABLE
version: 0.1
priority: 2
human_name: The packages' dependency direction
tags: [v0.1, architecture, repository]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
parents:
  - [[req_engine_api]]
---

# The packages' dependency direction

## INTENT
No client reaches past the session to the simulation, and the save format never depends on the game that writes it.

## THE RULE / LOGIC
- Packages are named by their full path under internal/ (sim/boxes, not boxes).
- sim knows the model packages and hardware; the model packages (flow, customers, ledger) know only detmath, money and calendar, and none of them imports registry.
- A package under internal/sim imports only the packages below it in the simulation's layering, plus the leaves codec, notice and clock (sim/codec, sim/notice, sim/clock); none imports sim, which sits above all of them. The layering, lowest first: boxes, books, site, disks, boxlife, traffic, then workloads, market, durability and figures; monitoring imports only the leaves. A package under internal/sim imports outside sim only the lowest packages of the simulation (calendar, detmath, money, registry, scenario and the model packages its work needs: site imports hardware and rng; disks imports flow and ledger; traffic imports flow and scenario; workloads imports customers, flow and scenario beside traffic; durability imports flow, ledger and scenario beside the packages below it; figures imports registry, detmath and flow, and of the packages under sim boxes, boxlife, traffic and what lies below them, never monitoring; market imports customers, flow, ledger, rng and scenario, and of the packages under sim books and traffic beside the leaves). Of the packages under sim, only site and market import rng. monitoring imports calendar and money beside the leaves, and no model or subsystem package.
- An entry of the allowed list for a package not yet created is inert.
- hardware, the catalogue, knows registry, calendar and money.
- registry imports calendar, customers, money and rng for its interfaces' signatures.
- content, the registry entries, knows registry and the model packages it wraps (customers), money and rng; cli imports content to build the binary's registry set. sim never imports content and content never imports sim: the simulation calls the entries only through the registries' interfaces.
- view, avail and session sit above sim; live sits above session.
- The transports httpapi and stream sit above live and session and never import sim or any package under internal/sim; save and live do not either.
- session uses save for the save document and the snapshot file; save imports neither session nor anything above it. Replay, checkpoint verification and the snapshot's capture, check and restore live in session. The golden tests, an external test package, may import both.
- cli uses client for the player commands and session for the author and headless ones.
- jsonschema, the JSON Schema builder the printed schemas share, imports the standard library only and owns no domain type: the packages that print a schema (scenario, validate, httpapi, stream, save) and view, for the notice kinds' alternatives (jsonschema.Alternative, view.NoticeAlternatives), import it, and it imports none of them.
- webui imports nothing of the engine; httpapi uses it to serve the UI, and cli reads its Built.
- There is no import cycle.

## TECHNICAL INTERFACE
The import graph of internal/.

## EXPECTATION
- go build ./... succeeds: the compiler finds no import cycle.
- No package under internal/httpapi or internal/stream imports internal/sim or a package under it; internal/save and internal/live import no package under internal/sim; internal/save imports no package above it.
- A test over the whole tree, nested packages included, fails on an import the allowed list does not name and on a package the list lacks.
