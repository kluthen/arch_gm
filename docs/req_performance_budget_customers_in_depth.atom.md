---
id: req_performance_budget_customers_in_depth
status: STABLE
tags: [v0.3, quality, performance]
type: REQUIREMENT
layer: BUSINESS
version: 0.3
priority: 1
parents:
  - [[req_performance_budget]]
  - [[req_quality]]
dependents: []
human_name: Performance budget with customers in depth
---

# Performance budget with customers in depth

## INTENT
A game with several segments, contracts and offers still runs fast enough to play at top speed and to validate quickly, and the simplest game is not made slower by it.

## THE RULE / LOGIC
- first-server keeps its budget: a mean tick at most 2 µs (ceiling 10 µs), a six-week idle run at most 10 s, its validation at most 60 s.
- A reference scenario of the richer model (three segments, one of them contract with 10 accounts, seven journeys, two offers, a marketing push, a background event, eight weeks): a mean tick at most 5 µs (ceiling 20 µs), an eight-week idle run at most 30 s, its full validation at most 3 minutes with the runs in parallel. Its models are those the scenario fuzz test's stand-in registry knows (peak_end, linear_hazard, steady_rate, monthly billing, delayed_signals); anniversary and contract_invoice billing are timed by their golden case.
- Cost per tick grows with the call classes (at most 96) and stays one Erlang C per box; cost per minute grows with segments and accounts. The benchmark runs both scenarios, measured on the reference machine.

## TECHNICAL INTERFACE
archgm bench; make bench; testdata/scenarios/valid/v03-reference.

## EXPECTATION
On the reference machine both scenarios meet their budgets.
