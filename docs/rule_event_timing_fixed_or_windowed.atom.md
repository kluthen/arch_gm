---
id: rule_event_timing_fixed_or_windowed
status: STABLE
type: RULE
version: 0.1
human_name: Event timing: fixed or windowed
parents:
  - [[req_simplest_catalogue]]
dependents: []
layer: BUSINESS
priority: 2
tags: [v0.1, catalogue, events, randomness]
---

# Event timing: fixed or windowed

## INTENT
An event happens at a set instant, or somewhere in a window so the seed matters.

## THE RULE / LOGIC
A fixed timing ({at: <instant>}) fires at that instant's tick. A windowed timing ({window: {from, to}}) fires at a tick drawn once, at load, uniformly over the window's whole seconds, both ends included, from the event's own random stream.

## TECHNICAL INTERFACE
The key under an event's timing: at or window.

## EXPECTATION
The same seed draws the same tick for a windowed event; the drawn tick always lies within the window, ends included.
