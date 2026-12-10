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
- A segment holds its id; its customer count N (an int64); its satisfaction stock S; under peak_end, its worst episode P, its grievances G and whether an incident is in progress (all zero under asymmetric_stock); its remembered satisfaction R; the base churn, dissatisfaction churn and acquisition accumulators, each starting at one half; the customers not won NW, starting at 0 (under bass, the prospects turned away); its customers won and lost by cause so far; and its fixed UTC offset in whole minutes, an int as the registry's utc_offset value holds it, so the package takes no registry value.
- Activity, satisfaction, churn and acquisition are each a Go interface of the customers package, with its models as implementations: weekly_table; asymmetric_stock and peak_end; linear_hazard and remembered_hazard; steady_rate and bass. The registry entries for these models wrap them; a segment holds whichever model its scenario names for each trait.
- The satisfaction interface also gives the remembered satisfaction R from the segment's state: S itself under asymmetric_stock; under peak_end, (1 - worst_weight) x S + worst_weight x (1 - P) - grievance_penalty x max(0, G - patience), clamped to [0, 1]. R is derived, never kept apart from the rest of the state: it is set when the segment is built, after each satisfaction minute, and by Recall once a state is restored. remembered_hazard and bass read R; linear_hazard and steady_rate read S.
- The journey and billing traits carry no behaviour here: the journeys are data the flow reads, the billing is data the ledger reads. A segment whose customers leave only at renewal and join only through offers (contract) takes NoChurn and NoAcquisition, which lose and win nobody.
- The renewal trait is a Renewal interface of this package, P(rBar), Threshold() and NoticeAhead(), with logistic_renewal as its model: p = renew_base / (1 + exp(-steepness x (rBar - threshold))). The package also holds a contract account's arithmetic, which the simulation calls: RenewalInstant (a term's start plus its months in calendar months, the day clamped to the month's last day); the R_term accumulator Term, a sum of R and a count of minutes with traffic, whose mean is R itself over none; RBar, half R_term plus half R; the outlook, at_risk when p is below 0.5, else on_track; the lost cause, unhappy when rBar is below the threshold, else other; and a contract segment's MRR, its active accounts' yearly values summed over 12, rounded down to the micro-unit.
- The signals trait under delayed_signals is this package's Signals, one per segment: its tickets and mentions delay lines, their accumulators, its tickets window, its support_tickets state and its refund requests, stepped once a minute by the simulation's signals stage (specification_signal_delay_lines); and Social, one per game, the company's mentions window and its last spike. none has no state here.
- The company's reputation is a value of this package, one per game, not a segment's: it starts at its initial value, each social spike takes its spike damage off it, floored at 0, and every minute it recovers towards its initial value with its recovery half-life. The acquisition stage reads it through the minute inputs.
- Activity is asked each tick for the segment's local time, the tick's UTC instant shifted by the offset: Monday to Friday read the weekdays table, Saturday and Sunday the weekend table, one value for the whole local hour.
- A segment's minute is three steps, each callable on its own so a caller can run them as stages with others between: SatisfactionMinute (the satisfaction model's minute, then R refreshed), ChurnMinute (the customers lost by cause, taken from N) and AcquisitionMinute (the customers won, added to N and counting from the next tick). Each reads the segment's minute inputs (entity_customer_minute_inputs). Minute runs the three in that order and returns the customers lost by cause and won.
- When base churn and dissatisfaction churn both reach whole customers in the same minute and together exceed the customers left, base churn is counted first and dissatisfaction churn takes only what remains, so N never goes below 0.
- CheckFinite fails, naming the tick, on any non-finite quantity of the segment's state, R and the memories included.
- A model is built once from its checked parameters (a Params struct per model, every default filled in) and converts rates written per month, per day or per year, and half-lives, into per-minute constants then; a month counts 30 days and a year 365 days for that conversion only. The default values are constants of this package, which the registry entries declare as their parameters' defaults. A market size left unset is the sentinel NoMarketSize = -1, to which the registry entry maps an absent market_size: the market never fills.

## TECHNICAL INTERFACE
internal/customers: segment.go (the segment state, the minute inputs, the minute's three steps, Recall and CheckFinite), activity.go, satisfaction.go (asymmetric_stock and peak_end), churn.go (linear_hazard and remembered_hazard), acquisition.go (steady_rate and bass), each trait's interface, its models and their Params structs; reputation.go (the company's reputation and its Params); contract.go (the renewal model and a contract account's arithmetic, NoChurn, NoAcquisition); signals.go (Signals, Social and SignalsParams). The package imports detmath, money and the standard library (math, time) only, nothing from flow, ledger, sim, scenario or registry.

## EXPECTATION
- A minute without traffic leaves satisfaction unchanged; base churn still runs on the calendar and dissatisfaction churn does not advance.
- Within a minute, satisfaction is updated before churn, and churn before acquisition.
- Both churn causes crossing one on the last customer in the same minute leave N at 0, never below.
- Under asymmetric_stock, R equals S at every minute; remembered_hazard then churns exactly as linear_hazard.
- A restored segment's R equals the R it had when encoded.
- A model written for a test satisfies its trait's interface and can replace the current model in a segment.
