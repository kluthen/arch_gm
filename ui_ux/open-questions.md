# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes; concept-note IDs (C#, P#) refer to
[docs/concept-notes.md](../docs/concept-notes.md).

- **Q1 (2026-12-07) — which style direction to take forward.** Three
  directions are mocked up in [explorations/](explorations/README.md).
  *Owner leans towards A, Control Room (C29), and is gathering opinions.*
  Mocked up:
  Control Room, Service Lines and Workshop. The owner picks one, a
  hybrid, or asks for another round. Recommendation (not a decision):
  Service Lines with Workshop's staging bay and Control Room's min–max
  gauge band, see explorations/README.md, Recommendation. The choice also
  settles light vs dark, which matters for classroom projection.

- **Q2 (2026-12-07) — no personas document; the audience is only C7's
  list.** C7 names the owner, students and possibly the public, and the
  three directions weigh them differently (see the "Serves first" row in
  explorations/README.md). Which audience comes first, and their context
  of use (classroom projector, laptop, alone or led by a teacher), is a
  business decision for `spec-writer`'s personas document, not for this
  tree. Needed before the Tier 1 strategy, not before Q1.

- **Q3 (2026-12-07) — does the map show flow on an unmonitored box or
  line?** *Owner decision (C27, 2026-12-07): without monitoring the dots
  are decorative: fixed rate, no information. The mockups are not to be
  reworked for this: the owner considers them done for what they show
  (2026-12-07). The rule applies to the real UI.* Original question: P10 hides metrics the player has not bought. The dots picture
  request rates, so strictly they are a metric too. All three mockups
  assume flow stays visible (the v0.1 brief shows dots before any
  monitoring exists) and only gauges are hidden. If rate is hidden
  without monitoring, every direction needs an "unknown flow" line
  treatment. Product rule, for `spec-writer` (the engine API's visibility
  rules).

- **Q4 (2026-12-07) — the speed ladder grows past x1000.** *Owner
  decision taken (C22, 2026-12-07):* x1, x10, x100, x1000, x10,000 and a
  "run until" mode (next alert, a date, month end). Still open on the
  design side: a design pass on the speed control, which may show target
  vs achieved speed (time-model.md §4.6). Every mockup has room for the
  fifth step and the menu.

- **Q5 (2026-12-07) — alert lifecycle after the drop to x1.** The
  reference scene assumes the player acknowledged the alert and resumed
  x100 while it stays active until its condition clears. Open: does an
  active, acknowledged alert block a speed-up, re-drop the speed if it
  re-fires, or stay silent until cleared? Product rule (P3), for
  `spec-writer`; the alert treatment in each direction depends on it.
