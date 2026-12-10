---
id: specification_state_encoding
status: STABLE
type: SPECIFICATION
layer: ARCHITECTURE
human_name: The canonical state encoding and the daily checkpoint
tags: [v0.1, architecture, simulation, determinism]
dependents: []
version: 0.1
priority: 2
parents:
  - [[req_deterministic_simulation]]
  - [[rule_alert_evaluation_points]]
  - [[rule_daily_state_checkpoints]]
---

# The canonical state encoding and the daily checkpoint

## INTENT
Two games are equal exactly when their encoded states are, so a hash dates the first day two plays differ, and the same bytes can restore a game between two ticks.

## THE RULE / LOGIC
- The encoding is the whole simulation state between two ticks, as bytes. An integer, a count or a length is an int64, little-endian; a float64 is its IEEE 754 bits as a uint64, little-endian; a boolean or an enumeration is one byte (its values numbered from 0 in their declared order); a string is its byte length then its UTF-8 bytes. A list whose length the play can change (a box's meter usage, the ledger's journal, the final tick's failures, the alert rules) is its length then its items; a section whose count the scenario and the registry set fix (the boxes, a box's sensor readings, the segments, a segment's journeys, the events, a background event's drawn occurrences, the objectives) carries no length prefix. No padding, no map, no pointer.
- Its sections, in this order:
  1. Header: the bytes archgm-state, with no length prefix, then the encoding version, 1.
  2. Clock: the tick the game is at; the status (running, ended).
  3. Boxes, in scenario order: state (up, down, restarting, resizing); generation; current size id; billed size id; whether the player's own action is in progress; the pending completion's tick, −1 when none; backlog; then each sensor's latest readings, sensors in their registry order and readings in their observables' order, each a value and a data flag.
  4. Segments, in scenario order: customers, satisfaction, the base churn, dissatisfaction churn and acquisition accumulators, customers not won, customers won, customers lost unhappy, customers lost for other reasons, the customer-minutes of bad service.
  5. The minute integrals: per segment in scenario order, each of its journeys in file order with its offered requests, its request-weighted Apdex sum and its request-weighted error sum, then the segment's activity sum; then per box in metering order (the boxes as the segments' journeys first reach them, the server before the database, then any other box in scenario order), the ticks up, the busy sum and the memory share sum. One segment with one journey writes exactly the single journey's sums and its path's boxes, as before.
  6. Ledger: the next billing tick; the meters, per box in scenario order, each size used this month in the order first used, as size id and seconds; the journal, each entry as tick, kind, subject, description, amount in micro-units and balance after.
  7. Events, in file order: not yet fired, fired with effect, fired without effect, or left out. A background event's byte is left out or not fired, never a firing: its occurrences' outcomes are in the section background_occurrences.
  8. Objectives, the scenario's in file order: pending, met, failed or unresolved; those offers add are in the offers section.
  9. The final tick's failures, empty while the game runs: each −1 for bankruptcy, else the failed objective's index, in order.
  10. Alerts: the rules, a list in the order they were set, each as its id, its condition as the player set it, and its alert's state (resolved, firing, acknowledged).
- Then the optional sections, state that only some scenarios have (specification_state_optional_sections): those the game has, after section 10, in one fixed registration order. Whether a game has one is read from its checked scenario alone, never from the bytes, which carry no marker for it; an absent section writes nothing, so a game without any encodes as above. The current ones, in order: daily_batch, the next daily batch's tick, present when the scenario has day-level cash; anniversary, per anniversary segment in scenario order its pending sign-ups then its billing-day groups (31 or 366 counts, no length prefix), present when the scenario has an anniversary segment; segments_active, each segment's active flag in scenario order, present when a segment is declared active: false; segments_memories, per segment in scenario order its worst episode, its grievances and whether an incident is in progress, present when a segment's satisfaction model is peak_end; reputation, the company's reputation, present when a segment's signals model is not none; background_occurrences, per background event in file order one outcome byte per drawn occurrence in time order (specification_background_occurrences), present when the scenario has a background event; conditional_events, per conditional event in file order its consecutive true minute ends and its due tick (specification_conditional_event_state), present when the scenario has a when timing; signals, the delayed_signals segments' delay lines and the company's mentions (specification_signal_delay_lines), present when a segment has delayed_signals; contract_accounts, the contract segments' accounts (specification_contract_account_state), present when the scenario has a contract segment; marketing_pushes, the customers won from pushes and the running pushes (specification_marketing_push_state), present when the scenario has a marketing_push event or a start_push effect; objective counts, each customers_lost_at_most's count at its period's start (specification_objective_mode), present when one's period starts after the start; contract_invoices, the open invoices (specification_contract_invoices_state), present when the scenario has a contract segment; offers, the offer list and the added objectives' statuses and counts (specification_offer_state), present when the scenario has an opportunity event; availability, the game's availability (specification_availability_state), present when an offer has an unlock_actions or unlock_sizes effect.
- Not encoded: the speed; the notices and their outbox, the alert changes and their outbox, and every journal the session keeps; the observables' last-tick and last-minute flow values, which are outputs; which rules were set in the tick being run, which never outlives its tick; player actions waiting for their tick (they are the session's action log); and anything the scenario alone gives (prices, parameters, the models' constants, the events' drawn ticks, a background event's occurrences); and what the rest of the state gives back (a segment's remembered satisfaction, recalled from its satisfaction and memories). A field added to the state is added to its section in the same change.
- The state hash is the SHA-256 of the encoding, written sha256: then 64 lowercase hexadecimal digits.
- A checkpoint is recorded on every tick t whose end is a UTC midnight (start + t + 1 is 00:00 UTC), once the whole tick has run, every step included, the alert step last: it is (t + 1, the hash of the state then), t + 1 being the tick the game is at. It hashes the state between two ticks, the state a snapshot restores. A game that ends on such a tick still records it.
- Decoding: sim.Restore reads an encoding back into a game of the same scenario, the header and encoding version checked, every section read with the counts the scenario fixes, the optional sections read where the scenario has them, then a final consistency pass over what the offers derive (specification_offer_state), every value in its range, nothing left over, and the state re-encoding to the same bytes; anything else is refused. Section 9's failures may name an objective index past the scenario's, checked once the offers are read. The outputs the encoding leaves out travel beside it in their own encoding (Game.EncodeOutputs: the bytes archgm-outputs, its version 1, then, in the same primitive forms, whether a tick has run, the last tick's flow output for each journey of the flow's input in its order, whether a minute has ended, and each segment's journeys' last-minute traffic, Apdex and error rate, in scenario then file order).

## TECHNICAL INTERFACE
internal/sim/encode.go: Game.Encode() []byte, the encoding of the current state, and the registration list of the optional sections (optionalSections), each with its presence condition, encoder and decoder; Game.Hash() string, the state hash in the sha256: form the save carries. internal/sim/segments.go, state.go and conditions.go: the optional sections segments_active, segments_memories, reputation, background_occurrences and conditional_events; internal/sim/offers.go and effects.go: offers, availability and the consistency pass. internal/sim/state.go: the checkpoint record Checkpoint{Tick int64; Hash string} and Game.Checkpoints(); internal/sim/tick.go records them. internal/sim/decode.go: sim.Restore, the decoder, and Game.EncodeOutputs.

## EXPECTATION
- Two states differing in any encoded field hash differently; two identical plays have identical checkpoints.
- Two games differing only in their alert rules or their alerts' states hash differently.
- A game started at 00:00 UTC records its first checkpoint at tick 86400.
- A game whose scenario has no optional section encodes to sections 1 to 10 alone, nothing after them; one that has them restores from its encoding, directly and through a snapshot, to a state that re-encodes to the same bytes.
- The speed, the notices and the session's journals change no hash.
- A game restored from its encoding encodes to the same bytes, hashes the same, and plays on exactly as the original; an encoding truncated, followed by other bytes or under another header is refused, and one with a byte changed is refused or decodes to another state, never a panic.
