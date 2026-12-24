---
id: rule_logged_errors_and_warnings
status: DRAFT
type: RULE
priority: 2
human_name: Logged errors and warnings are counts
parents:
  - [[req_monitoring]]
layer: BUSINESS
version: 0.6
tags: [v0.6, monitoring]
dependents: []
---

# Logged errors and warnings are counts

## INTENT
A log shows that something went wrong and how often, before logs say what.

## THE RULE / LOGIC
Only counts are sold, per minute, as box.<id>.log_errors and box.<id>.log_warnings: no text, type or cause.
- A logged error is a call the box refused or failed itself, lost data included. The entry box also logs each request of its journeys that failed further on or timed out; a request the entry box refuses itself is one error, not a second one as its journey's failure.
- A logged warning is a request answered more slowly than its journey's Apdex threshold, logged by the entry box, the one place where a slow journey is known. Other boxes have no warnings figure.
- Internal traffic and third parties have no threshold, so they give errors and no warnings.
- A box that is down logs nothing: its count stops, it is not zero.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- A request refused by the entry box adds one logged error there.
- A box that is not an entry box has no logged warnings figure.
