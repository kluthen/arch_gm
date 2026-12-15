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
- sim knows the model packages and hardware; the model packages (flow, customers, ledger) know only detmath, money and calendar, and none of them imports registry.
- hardware, the catalogue, knows registry, calendar and money.
- registry imports calendar, customers, money and rng for its interfaces' signatures.
- content, the registry entries, knows registry and the model packages it wraps (customers), money and rng; cli imports content to build the binary's registry set. sim never imports content and content never imports sim: the simulation calls the entries only through the registries' interfaces.
- view, avail and session sit above sim; live sits above session.
- The transports httpapi and stream sit above live and session and never import sim.
- session uses save for the save document and the snapshot file; save imports neither session nor anything above it. Replay, checkpoint verification and the snapshot's capture, check and restore live in session. The golden tests, an external test package, may import both.
- cli uses client for the player commands and session for the author and headless ones.
- jsonschema, the JSON Schema builder the printed schemas share, imports the standard library only and owns no domain type: the packages that print a schema (scenario, validate, httpapi, stream, save) and view, for the notice kinds' alternatives (jsonschema.Alternative, view.NoticeAlternatives), import it, and it imports none of them.
- webui imports nothing of the engine; httpapi uses it to serve the UI, and cli reads its Built.
- There is no import cycle.

## TECHNICAL INTERFACE
The import graph of internal/.

## EXPECTATION
- go build ./... succeeds: the compiler finds no import cycle.
- No package under internal/httpapi or internal/stream imports internal/sim; internal/save imports no package above it.
