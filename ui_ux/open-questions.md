# Open Questions

Only questions that are truly open appear here. IDs are stable; new
numbers come from `doc-ids next ux Q`. Cross-tree references use `spec`
or `ux` prefixes. Closed questions are archived: Q1 to Q5 in
[archive/2026-12-08-style-choice/](archive/2026-12-08-style-choice/README.md).

- **Q8 (2026-12-08) — for spec-writer: a live frame with no new minute
  sample.** A live stream frame comes about every 100 ms; at x1 that is
  a tenth of a game second, so most frames close no sensor minute. v0.1
  §14.7 gives each box observable `{min, max, mean, last}` "over the
  samples in the span, or `null` for no data", which reads as `null` for
  every frame without a sample: the gauges would flicker to "no data" at
  x1. The design needs `null` to mean only "the minute's sample is no
  data", and a span without a new sample to repeat the latest sample (or
  to say "no new sample" in a field of its own). *Provisional design:* a
  gauge keeps its last value until a frame carries a new sample, and
  shows "no data" only for `null`. See
  [screens/game/handoff.md](screens/game/handoff.md), States.

- **Q9 (2026-12-08) — for spec-writer: a short "no data" inside a valued
  frame.** At x10,000 one frame spans about 16 game minutes. If a box
  had no data for a few of them and values for the rest, the frame's
  min–max covers only the valued minutes, so the gap, which is v0.1's
  one hint of a crash, vanishes between two frames: the problem the
  min–max band solves for spikes. The design asks for a per-observable
  count of no-data minutes in the span (`nodata_minutes`, integer, 0 when
  none). *Provisional design:* the gauge has a "gap in span" mark
  (`data-gap`, [ui_common.css](ui_common.css) 4.7) shown only when that
  field is present and above 0; the history chart shows every gap
  regardless.

- **Q10 (2026-12-08) — for spec-writer: which game texts come worded,
  and which structured.** The UI must word some things and display
  others. Assumed, to confirm against the player view: notices carry an
  English `message` (v0.1 §11.7's example) plus their `kind`; objectives
  carry their `kind` and parameters (the UI words them: "At least 8
  customers on Mon 2027-02-15"); the briefing is plain text whose blank
  lines separate paragraphs (no markup rendered); ledger entries carry
  kind, label and signed amount; `speed` messages carry a `reason` from a
  closed list (the player's change, an alert's drop with the rule ids, a
  run-until bound, join, leave); the result's reason is a code
  (`bankrupt`, `objective_failed:<index>`, end). If any of these is
  otherwise, the screens that word it change, not the layout. See
  [screens/game/handoff.md](screens/game/handoff.md) and
  [screens/result/handoff.md](screens/result/handoff.md).
