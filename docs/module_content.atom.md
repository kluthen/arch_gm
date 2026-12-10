---
id: module_content
status: STABLE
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
- internal/content holds every entry of the current catalogue, one file per entry: the components server and database (sizes are the scenario's catalogue, not entries); the segment kinds self_serve and contract; the trait models weekly_table, request_response, journey_mix, asymmetric_stock, peak_end, linear_hazard, remembered_hazard, steady_rate, bass, monthly_calendar, anniversary, contract_invoice, logistic_renewal, none (signals) and delayed_signals; the actions restart and resize; the event kinds crash and marketing_push; the event timings at, window, background and when; the objectives survive, customer_count, keep_cash_above, mrr_at_least, customers_lost_at_most and account_renews; the sensor host_metrics_basic; the notice kinds; the ledger entry kinds. Each entry carries its name, its parameter specification, its implementation behind its registry's interface (api_registry_entry_interfaces) and its full documentation.
- server and database share one component implementation and one parameter specification, and differ only by their defaults. Shared helpers read a checked block's values (a missing or mistyped value panics, as a bug) and write the models' defaults as parameter text.
- content.Register(set) registers every entry into an empty registry set and returns the first refused registration as an error. The binary's set is the one cli's registries() returns: a new set with content.Register applied; an error there is a bug and panics. Every command reads scenarios against that set, and the committed scenario schema is generated from it.
- Import direction: content imports registry, customers, money and the standard library; its timings take their streams through registry.TimingInput. sim imports registry and never content; content never imports sim. Outside tests neither imports the other: the simulation receives the set and calls the entries only through the registries' interfaces. sim's tests and the scenario loader's tests may import content to play the real entries; cli imports content to build the binary's set.
- A trait model entry wraps the model customers implements: it builds the model's Params struct from its checked parameter block (a list of 24 decimals into a [24]float64, durations as durations, an absent market_size as customers.NoMarketSize) and calls the model's constructor. A model built on another shares its parameters under the same names: peak_end takes asymmetric_stock's for its stock, remembered_hazard takes linear_hazard's, and each journey of journey_mix takes request_response's beside its id, label and weight. A trait model without behaviour here (none for signals, contract_invoice for billing) only marks its trait. A segment kind may give its own defaults for a model's parameters on its trait rule, written as parameter text: contract gives delayed_signals its own (ticket_delay 10m, tickets_per_hour 0.05, mentions_per_hour, baseline_mentions_per_hour and refund_share 0). Its parameters' declared defaults are customers' Default values written as parameter text, so the entry and the model agree. No second set of trait interfaces is defined.
- Each entry's defaults and ranges are the current catalogue's (req_simplest_catalogue) and the customer model's defaults; weekly_table's weekdays and weekend, every request_response parameter and step field but a step's calls (default 1), journey_mix's journeys and each journey's id and label, bass's market_size and background's mean_interval, and when's observable, op and value, are required and have no default.
- Notice kinds and ledger entry kinds carry no engine behaviour: the simulation names the notice kinds, and the ledger the entry kinds, with string constants equal to their registry names. content's test checks both ways that every such constant has an entry and every entry is named by a constant.
- The scenario loader's cross-parameter checks stay in the loader, keyed on the parameter names the entries declare: a journey step's box (steps[].box), the journey's timeout against its apdex_t, each also inside journey_mix's journeys, a journey id given twice in its segment, the satisfaction model's rise_time against its fall_time, bass's market_size against the segment's initial customers, the background occurrences drawn against the scenario's limit, an objective's on and during's to, which may equal end, its during's from before its to, on and during against the kind's modes, an objective's segment and account_renews' account and its renewal inside the game, a box's base_mem_mb against the RAM of its sizes, an event's recover_after, which goes with recovery auto only, a contract account's started and term_months against the start, its id given twice in its segment, delayed_signals' ticket_delay and social_delay in whole minutes and its refund_share on a contract segment, and a marketing_push's target, announce and ahead against its timing, and min_apdex against its target's adequacy. The entries declare exactly these names, so the finding codes, paths and messages are the loader's. A later model whose parameters relate differently brings a check method onto the entries then.
- The loader's stand-in entries stay test code: the binary's set holds only the real entries.

## TECHNICAL INTERFACE
internal/content/: one file per entry, named after it (server.go, database.go, self_serve.go, weekly_table.go, request_response.go, journey_mix.go, asymmetric_stock.go, peak_end.go, linear_hazard.go, remembered_hazard.go, steady_rate.go, bass.go, monthly_calendar.go, anniversary.go, contract.go, contract_invoice.go, logistic_renewal.go, no_signals.go, delayed_signals.go, restart.go, resize.go, crash.go, marketing_push.go, survive.go, customer_count.go, keep_cash_above.go, mrr_at_least.go, customers_lost_at_most.go, account_renews.go, host_metrics_basic.go, notice_kinds.go, ledger_entry_kinds.go), the four event timings together in timings.go; component.go, the components' shared implementation and parameter specification; values.go, the block readers and default writers; register.go: Register(*registry.Set) error; content_test.go. internal/cli/registries.go: registries() returns registry.NewSet() with content.Register applied. schema/scenario-v1.schema.json is regenerated from that set.

## EXPECTATION
- The set registries() returns passes the registry completeness check, and a scenario naming anything outside it is refused with the list of known names.
- Each trait model entry's defaults equal customers' Default values, and a segment without market_size gets NoMarketSize.
- internal/sim does not import internal/content, and internal/content does not import internal/sim.
- The loader's per-rule fixtures for timeout_too_short, rise_time_below_fall_time, an unknown journey step box, base_mem_above_ram and recover_after_with_auto_only give the same findings (code, path, line) against the real entries as against the stand-ins, and the master spec's example scenario loads against the real entries.
