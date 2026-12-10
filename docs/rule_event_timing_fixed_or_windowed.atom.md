---
id: rule_event_timing_fixed_or_windowed
status: STABLE
type: RULE
version: 0.3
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
A fixed timing ({at: <instant>}) fires at that instant's tick. A windowed timing ({window: {from, to}}) fires at a tick drawn once, at load, uniformly over the window's whole seconds, both ends included, from the event's own random stream. An event's timing may instead be background (occurrences recurring at random, drawn at load) or when (once a condition holds, with an optional delay), each stated by its own rule.

## TECHNICAL INTERFACE
The key under an event's timing: at, window, background or when.

## EXPECTATION
The same seed draws the same tick for a windowed event; the drawn tick always lies within the window, ends included.
