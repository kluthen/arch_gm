---
id: specification_background_occurrences
status: DRAFT
type: SPECIFICATION
version: 0.3
priority: 2
parents:
  - [[rule_background_timing]]
  - [[rule_seeded_random_streams]]
  - [[rule_state_encoded_only_when_present]]
layer: ARCHITECTURE
tags: [v0.3, events, state-encoding]
dependents: []
human_name: Background occurrences drawn at load
---

# Background occurrences drawn at load

## INTENT
A background event's occurrences are fixed once, at load, from the seed and the scenario alone, so they replay identically, never shift another source's draws, and add state only to scenarios that have them.

## THE RULE / LOGIC
- Drawing, at load, from the stream keyed background:<event-id> derived from the scenario's seed (the event:<event-id> stream is not used for it). Starting at from (default the scenario's start): draw u, the gap is floor(-mean_interval x ln(1 - u)) seconds with ln Go's math.Log, at least 1 second; the next occurrence is the previous instant (from, for the first) plus the gap. An occurrence lies strictly after from, so none falls on from itself. Drawing stops at the first instant at or after to (default the scenario's end), which is not an occurrence, or once max occurrences are drawn.
- The limit: a scenario draws at most 1,000 occurrences over all its background events. Stage 3 draws them as the game does at load and counts them; more is the finding limit_exceeded at events. The limit is on the occurrences drawn, not on the sum of the events' max.
- Held: the event holds the list of its occurrences' ticks, in time order. The list comes from the scenario and the seed alone, so it is not encoded. The event timing's registry entry yields an event's ticks at load: one for at and window, the drawn occurrences for background.
- Identity: occurrence n, counted from 1 in time order, is <event-id>:<n>. Anything an occurrence opens (an offer) takes that id.
- Firing: each occurrence is a queue entry in the event class, due at its tick while not fired, ordered by its event's index in the file. One event's occurrences never share a tick, since gaps are at least 1 second. Each occurrence fires the event's kind with the event's target and parameters, and is a firing of its own.
- State: each occurrence's outcome (not fired, fired with effect, fired without effect, left out) is one byte, in the optional section background_occurrences (specification_state_optional_sections). The section is present when the scenario has a background event. It holds, for each background event in file order, one byte per drawn occurrence in time order, with no length prefix, since the count is fixed at load.
- Section 7 keeps one byte per event. For a background event that byte is left out when the event is left out of the run, and not fired otherwise; it never records a firing, and the decoder refuses a fired value there. Leaving a background event out of a run leaves out every one of its occurrences.

## TECHNICAL INTERFACE
internal/content/timings.go: the background timing's draw; internal/registry/engine.go: the event timing's ticks at load; internal/sim/state.go (buildEvents), internal/sim/queue.go (an occurrence's queue entry), internal/sim/encode.go and decode.go (the background_occurrences section).

## EXPECTATION
- Fixed vectors pin a background event's occurrence ticks for a given seed.
- Adding a second background event leaves the first's occurrences unchanged.
- A game without a background event encodes byte for byte as before; one with a background event restores from its encoding, directly and through a snapshot, to the same bytes.
- A background opportunity's third occurrence opens the offer <event-id>:3.
