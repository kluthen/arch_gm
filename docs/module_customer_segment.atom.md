---
id: module_customer_segment
status: STABLE
type: MODULE
version: 0.1
priority: 2
human_name: customers: the segment and its trait models
tags: [v0.1, architecture, customer-model]
dependents: []
layer: ARCHITECTURE
parents:
  - [[req_customer_model]]
  - [[rule_segment_traits_are_models]]
---

# customers: the segment and its trait models

## INTENT
A customer segment is a state plus one model per trait, stepped minute by minute, so a later model replaces one trait without touching the others or the simulation.

## THE RULE / LOGIC
- A segment holds its id; its customer count N (an int64); its satisfaction S; the base churn, dissatisfaction churn and acquisition accumulators, each starting at one half; the customers not won NW, starting at 0; its customers won and lost by cause so far; and its fixed UTC offset in whole minutes, an int as the registry's utc_offset value holds it, so the package takes no registry value.
- Activity, satisfaction, churn and acquisition are each a Go interface of the customers package, with the current model as its implementation: weekly_table, asymmetric_stock, linear_hazard, steady_rate. The registry entries for these models wrap them; a segment holds whichever model its scenario names for each trait.
- The journey and billing traits carry no behaviour here: the journey is data the flow reads, and the monthly_calendar billing is data the ledger reads.
- Activity is asked each tick for the segment's local time, the tick's UTC instant shifted by the offset: Monday to Friday read the weekdays table, Saturday and Sunday the weekend table, one value for the whole local hour.
- At the end of each minute the segment takes the minute's inputs (entity_customer_minute_inputs) and runs satisfaction, then churn, then acquisition, and returns the customers lost by cause and won in that minute. Customers won count from the next tick.
- When base churn and dissatisfaction churn both reach whole customers in the same minute and together exceed the customers left, base churn is counted first and dissatisfaction churn takes only what remains, so N never goes below 0.
- A model is built once from its checked parameters (a Params struct per model, every default filled in) and converts rates written per month or per day into per-minute constants then; a month counts 30 days for that conversion only. The default values are constants of this package, which the registry entries declare as their parameters' defaults. A market size left unset is the sentinel NoMarketSize = -1, to which the registry entry maps an absent market_size: the market never fills.

## TECHNICAL INTERFACE
internal/customers: segment.go (the segment state, the minute inputs and the minute step), activity.go, satisfaction.go, churn.go, acquisition.go (each trait's interface, its model and its Params struct). The package imports detmath and the standard library (math, time) only, nothing from flow, ledger, sim, scenario or registry.

## EXPECTATION
- A minute without traffic leaves satisfaction unchanged; base churn still runs on the calendar and dissatisfaction churn does not advance.
- Within a minute, satisfaction is updated before churn, and churn before acquisition.
- Both churn causes crossing one on the last customer in the same minute leave N at 0, never below.
- A model written for a test satisfies its trait's interface and can replace the current model in a segment.
