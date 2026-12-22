---
id: specification_sim_registry_ports
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.5.2]
version: 0.5
priority: 2
human_name: registry.Game as five ports and the adapters
parents:
  - [[req_offer_effects]]
  - [[rule_registry_entry_contract]]
dependents: []
---

# registry.Game as five ports and the adapters

## INTENT
An entry of the registry asks of the game only the port it needs, and each port is a small adapter that runs one command of one subsystem, so the catalogue's entries never change when the engine's parts move.

## THE RULE / LOGIC
- registry.Game is composed of five named ports: boxes, hardware, data, customers and player. Its method set is unchanged, so no entry of content changes, and an entry can ask for only the port it needs.
- In sim the two adapters, entryGame (registry.Game) and effectGame (registry.EffectGame), are small: each method is one command of one subsystem, then the facts handed on. An adapter decides nothing: a power cut's or an outage's drawn duration is the decision of the coordinator's events' schedule, which the adapter asks before its one command. What it held beyond that is moved down: ransomware and the region's outage are durability's, the array rebuild checks are the site's. effectGame's nine methods each call one command of books, market, site, the objectives or the availability.
- The effect kind unlock_actions is declared once, exported from scenario; sim and durability name that constant and declare none of their own.
- A read added to a subsystem's parts goes on its Inventory, never on Parts.

## TECHNICAL INTERFACE
internal/registry/engine.go (Game as the five ports BoxesPort, HardwarePort, DataPort, CustomersPort and PlayerPort, and EffectGame); internal/sim/ports.go (the adapters entryGame and effectGame); internal/sim/schedule.go (the duration draw); internal/scenario/effects.go (the exported unlock_actions constant); internal/sim/durability/presence.go (names it).

## EXPECTATION
- No entry of content changes; the golden replays pass unchanged.
- Each adapter method calls one command.
- Of scenario, sim and durability, only scenario declares unlock_actions, exported.
