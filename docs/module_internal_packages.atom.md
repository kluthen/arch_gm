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
- Their dependency direction is specification_package_dependencies; which of them fall under the determinism rules is specification_determinism_rules_test.

## TECHNICAL INTERFACE
go.mod; cmd/archgm/main.go; internal/<package>/; internal/version/version.go (EngineVersion, APIVersion); internal/webui/ (module_webui); tools/playtest/.

## EXPECTATION
- The archgm binary is built from cmd/archgm alone.
- Every engine package is under internal/.
- internal/version imports nothing, and archgm version prints the versions it holds.
