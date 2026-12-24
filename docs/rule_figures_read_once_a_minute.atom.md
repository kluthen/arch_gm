---
id: rule_figures_read_once_a_minute
status: DRAFT
version: 0.6
priority: 2
tags: [v0.6, monitoring]
layer: BUSINESS
human_name: One reading a minute
parents:
  - [[req_monitoring]]
dependents:
  - [[module_sim_figures]]
type: RULE
---

# One reading a minute

## INTENT
Every figure has the same grain and the same memory, so graphs can be read against each other.

## THE RULE / LOGIC
Every figure has one reading a minute, the minute's average or count, and its readings are kept 14 days from the first, at the largest map too. Visitors a marketing push brings count like customers in every figure of a box and of a journey, since their requests are real.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- No figure has a finer reading than one a minute.
- At the largest map, everything monitored, a figure's readings of 14 days are still there.
