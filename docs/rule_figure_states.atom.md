---
id: rule_figure_states
status: DRAFT
human_name: What a figure says when it is missing
parents:
  - [[req_monitoring]]
type: RULE
layer: BUSINESS
dependents:
  - [[specification_sim_figure_access]]
version: 0.6
priority: 2
tags: [v0.6, monitoring]
---

# What a figure says when it is missing

## INTENT
Missing is never one thing: not watched, not yet read, nothing to measure and stopped are told apart everywhere.

## THE RULE / LOGIC
A figure is in one of five states, shown in the same words wherever it shows: not monitored (nothing reads it); no reading yet (watched and never read: setup, first minute); a reading (the last minute was read; zero is a value); no requests (it is read, but the minute had no request, so no response time or error rate exists, which is not a stop); stopped (read before and not now, shown with its last reading). Where several installations read one figure, the best answer shows, best first: reading, no requests, stopped, no reading yet, not monitored.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- Each of the five states is told apart wherever a figure shows.
- A figure whose installation the player stopped reads not monitored, not stopped.
