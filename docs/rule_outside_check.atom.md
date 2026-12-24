---
id: rule_outside_check
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.6
priority: 2
tags: [v0.6, monitoring]
human_name: The outside check
parents:
  - [[req_monitoring]]
dependents: []
---

# The outside check

## INTENT
A check from outside says whether customers would be answered, even when none is online.

## THE RULE / LOGIC
For each journey whose entry box a monitoring service watches, the outside check says every minute, at every hour, whether a request from outside the company would be answered and how fast. It is read from what the engine computes for the journey: nothing is sent, so it loads no box and counts in no customer's experience. It does not go through a journey's prerequisites. A journey of a customer segment not yet active has no check.
- check.<segment>.<journey>.answer: 0 answered, 1 no answer; no answer when, over the minute, at least half of the requests made would fail.
- check.<segment>.<journey>.latency: milliseconds, no value while there is no answer.
- An unreachable site gives no answer, not a missing figure, since that is what customers get.

## TECHNICAL INTERFACE
Not yet built.

## EXPECTATION
- With no customer online, a failing journey still reads no answer.
- Cutting off a journey's site reads no answer.
