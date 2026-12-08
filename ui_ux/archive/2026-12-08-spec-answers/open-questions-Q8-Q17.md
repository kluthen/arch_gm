# Open questions Q8 to Q17, closed 2026-12-08

> **Archived 2026-12-08.** Closed by the v0.2 master spec's answers
> (spec D104), in ux D46 to D55. Live summary: [README.md](README.md).
> Relative links were written from `ui_ux/`.

Verbatim from `ui_ux/open-questions.md` as they stood when closed.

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

- **Q11 (2026-12-08) — for spec-writer: an action in progress, field by
  field.** The state lists "actions in progress" without fields. The
  progress line and bar need, per box: the action's kind, the tick it
  started, the tick the box is up, and for a resize the target size.
  Ideally the stream's `action` message carries them too. *Provisional:*
  the UI re-reads the state and the listing on each `action` message
  and on the `action_started` and `action_completed` notices. See
  [screens/box-details/handoff.md](screens/box-details/handoff.md).

- **Q12 (2026-12-08) — for spec-writer: what the alerts endpoints
  return.** Needed per rule from `GET /v1/games/{id}/alerts`: `rule`,
  `condition`, its parsed parts (`observable`, `op`, `value`), `state`,
  `acknowledged`, `observed` (null for no data), `since` (the tick it
  entered its state), and the game's `limit` (32). Also: what an
  accepted set, delete or acknowledge answers (assumed "applied at the
  next tick"), and which code refuses a malformed rule id; a refusal
  carrying `field` (`rule` or `condition`) would let the UI place it.
  *Provisional:* the UI parses `condition`, takes observed and since from
  the latest alert log entry, and hardcodes 32. See
  [screens/alert-rules/handoff.md](screens/alert-rules/handoff.md).

- **Q13 (2026-12-08) — for spec-writer: what frames and journals
  carry.** Frames carry total customers but not per-segment counts, nor
  objective statuses or costs; and journal entries have no id, so
  entries re-read with `?since=` after a reconnection are de-duplicated
  by tick and content (fragile), and whether `since` is inclusive is
  unstated. Asked: `segments: {id: customers}` in frames; an `id` or
  sequence on each journal entry; `since` exclusive. *Provisional:* the
  UI re-reads the state after an objective, action, billing, customers
  lost or customers won notice, so segment counts stay current.
  See [screens/game/handoff.md](screens/game/handoff.md#stream-to-screen).

- **Q14 (2026-12-08) — for spec-writer: deleting and listing games.**
  (a) The access model allows `delete` with no `no-player` condition, so
  the server deletes a game being played; the UI checks first, but a
  race remains: refuse it server-side? (b) Spec §7.2's delete after a
  refused join should except `already_joined` (another client joined
  the new game first). (c) A `created` field in the games listing would
  order "newest first" exactly; the UI uses the id's number. See
  [screens/home/handoff.md](screens/home/handoff.md).

- **Q15 (2026-12-08) — for spec-writer: the scenario's text inside a
  game.** The in-game briefing, the objectives' wording and money
  formatting need, in the game's own state: `title`, `company`,
  `start`, `end`, `currency`, `briefing`, and the objectives as kind and
  parameters. *Provisional:* from the state where present, else from
  `GET /v1/scenarios` by the game's scenario id (breaks if the scenario
  file changed or went). See
  [screens/briefing/handoff.md](screens/briefing/handoff.md).

- **Q16 (2026-12-08) — for spec-writer: run until and what holds the
  speed.** The chosen instant's format (assumed RFC 3339 UTC), the code
  refusing one in the past or after the end (assumed `invalid_speed`);
  the `until` bound in the state and the `speed` message, so a watcher
  can say which bound was reached; what holds the speed, as a list of
  rule ids. See
  [flows/control-speed/handoff.md](flows/control-speed/handoff.md).

- **Q17 (2026-12-08) — for spec-writer: codes and the result's shape.**
  An unknown game id has no code (assumed HTTP 404; `no_such_game`
  asked). `objective_failed:<index>` counts from 0 or 1 (assumed 0; the
  UI shows objectives from 1). The result: MRR per segment or total,
  the list field for every failure of the final tick, and whether the
  games listing's `outcome` reason uses the result's codes. See
  [screens/result/handoff.md](screens/result/handoff.md).
