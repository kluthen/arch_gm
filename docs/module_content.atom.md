---
id: module_content
status: DRAFT
type: MODULE
layer: ARCHITECTURE
version: 0.1
human_name: content: the registry entries and their registration
parents:
  - [[req_simplest_catalogue]]
  - [[rule_registry_entry_contract]]
dependents: []
priority: 2
tags: [v0.1, architecture, catalogue, registries]
---

# content: the registry entries and their registration

## INTENT
The current catalogue's entries live in one package, one file per entry, registered into the engine's registry set in one place, so the simulation plays whatever the set holds without knowing any entry by name.

## THE RULE / LOGIC
- internal/content holds every entry of the current catalogue, one file per entry: the components server and database (sizes are the scenario's catalogue, not entries); the segment kind self_serve; the trait models weekly_table, request_response, asymmetric_stock, linear_hazard, steady_rate and monthly_calendar; the actions restart and resize; the event kind crash; the event timings at and window; the objectives survive, customer_count and keep_cash_above; the sensor host_metrics_basic; the notice kinds; the ledger entry kinds. Each entry carries its name, its parameter specification, its implementation behind its registry's interface (api_registry_entry_interfaces) and its full documentation.
- content.Register(set) registers every entry into an empty registry set and returns the first refused registration as an error. The binary's set is the one cli's registries() returns: a new set with content.Register applied; an error there is a bug. Every command reads scenarios against that set, and the committed scenario schema is generated from it.
- Import direction: content imports registry, customers, money, rng and the standard library. sim imports registry and never content; content never imports sim. Outside tests neither imports the other: the simulation receives the set and calls the entries only through the registries' interfaces. sim's tests may import content to play the real entries; cli imports content to build the binary's set.
- A trait model entry wraps the model customers implements: it builds the model's Params struct from its checked parameter block (a list of 24 decimals into a [24]float64, durations as durations, an absent market_size as customers.NoMarketSize) and calls the model's constructor. Its parameters' declared defaults are customers' Default values written as parameter text, so the entry and the model agree. No second set of trait interfaces is defined.
- Each entry's defaults and ranges are the current catalogue's (req_simplest_catalogue) and the customer model's defaults.
- Notice kinds and ledger entry kinds carry no engine behaviour: the simulation names the notice kinds, and the ledger the entry kinds, with string constants equal to their registry names. content's test checks both ways that every such constant has an entry and every entry is named by a constant.
- The scenario loader's cross-parameter checks stay in the loader, keyed on the parameter names the entries declare: a journey step's box (steps[].box), the journey's timeout against its apdex_t, the satisfaction model's rise_time against its fall_time, and an objective's on, which may equal end. The entries declare exactly these names, so the finding codes, paths and messages are unchanged. A later model whose parameters relate differently brings a check method onto the entries then.
- The loader's stand-in entries stay test code: the binary's set holds only the real entries.

## TECHNICAL INTERFACE
internal/content/: one file per entry, named after it (server.go, database.go, self_serve.go, weekly_table.go, request_response.go, asymmetric_stock.go, linear_hazard.go, steady_rate.go, monthly_calendar.go, restart.go, resize.go, crash.go, timings.go, survive.go, customer_count.go, keep_cash_above.go, host_metrics_basic.go, notice_kinds.go, ledger_entry_kinds.go; the owner may group the small ones); register.go: Register(*registry.Set) error; content_test.go. internal/cli/registries.go: registries() returns registry.NewSet() with content.Register applied. schema/scenario-v1.schema.json is regenerated from that set.

## EXPECTATION
- The set registries() returns passes the registry completeness check, and a scenario naming anything outside it is refused with the list of known names.
- Each trait model entry's defaults equal customers' Default values, and a segment without market_size gets NoMarketSize.
- internal/sim does not import internal/content, and internal/content does not import internal/sim.
- The loader's per-rule fixtures for timeout_too_short, rise_time_below_fall_time and an unknown journey step box give the same findings (code, path, line) against the real entries as against the stand-ins.
