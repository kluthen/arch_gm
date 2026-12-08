# Spec tree — index and status

The living specification of arch_gm. To resume cold: read this page, then
[open-questions.md](open-questions.md); look up decisions in
[decisions.md](decisions.md) by ID only. The input record (overview,
roadmap, concept notes, research, the [lexicon](../docs/lexicon.md)) is
[../docs/](../docs/overview.md); it is not rewritten (D1), except the
lexicon, which every spec change keeps current.

Phase: **v0.1 revised on the owner's rulings, for the owner to read
before the build plan.** The v0.1 spec was written under the owner's
delegation (D2), reviewed by the owner and by two independent reviews,
and revised on 2026-12-08 (D41–D54). Every call made in the owner's
stead is listed, ranked, in [versions/v0.1/review.md](versions/v0.1/review.md)
(the revision's own calls in its §7). No build plan yet: the owner wants
to see the revised spec first.

**The [v0.1 master spec](versions/v0.1/master-spec.md) is authoritative.**
The topic drafts below feed it, section by section; where a draft and
the master spec differ, the master spec wins, and a change is made to the
master spec (and to its draft, while the drafts are kept).

## Documents

| Document | Purpose | Status |
|---|---|---|
| [versions/](versions/README.md) | One page per version; v0.1's [master spec](versions/v0.1/master-spec.md) (authoritative), [access model](versions/v0.1/access-model.md), [first scenario](versions/v0.1/first-scenario.md) and [review register](versions/v0.1/review.md) | v0.1 revised 2026-12-08 |
| [personas.md](personas.md) | Who arch_gm is for: U1 Learner, U2 Teacher-Author, U3 Curious Player | draft v1, proposed (O1) |
| [architecture.md](architecture.md) | Repository and Go module layout, the one binary, dependencies, branches, build | draft v2, feeds master §5 |
| [engine.md](engine.md) | Clock, layers and their order, the alert step, randomness, arithmetic rules for determinism, state hash, speed | draft v2, feeds master §6 |
| [flow-model.md](flow-model.md) | Requests as rates: the v0.1 equations, OOM, box states | draft v2, feeds master §7 |
| [customer-model.md](customer-model.md) | Satisfaction, churn by cause, acquisition (v0.1 subset); what outages cost | draft v2, feeds master §8 |
| [economy.md](economy.md) | Money, ledger, billing, bankruptcy | draft v2, feeds master §9 |
| [scenario-format.md](scenario-format.md) | The scenario file: format, values, structure, registries, versions, topology rule, folder | draft v2, feeds master §10 |
| [catalogue.md](catalogue.md) | v0.1's registry entries: components, sizes, segment models, actions, events, sensor, objectives and the result, notices | draft v2, feeds master §11 |
| [validator.md](validator.md) | The deterministic gate: stages, idle and healthy runs, felt or unnoticed, report and warnings | draft v2, feeds master §12 |
| [visibility-and-availability.md](visibility-and-availability.md) | Views, observables, sensors; the three layers of availability and the listing | draft v2, feeds master §13 |
| [api.md](api.md) | Live games in the server, alert rules, the wait, the CLI (player, author, headless), HTTP and its guards, the stream, the author path | draft v2, feeds master §14 |
| [saves-and-replay.md](saves-and-replay.md) | Save format, who writes it, replay, golden replays, reference solutions | draft v2, feeds master §15 |
| [agents.md](agents.md) | The game master and the playtester, their skills, the live playtest and its launcher, generated references | draft v2, feeds master §16 |
| [quality.md](quality.md) | Test layers and tiers, CI on amd64 and arm64, whole-game checks, performance budget | draft v2, feeds master §17 |
| [extension-points.md](extension-points.md) | Where each later version (v0.2 to v1.x) plugs into the v0.1 design | draft v2, feeds master §19 |
| [open-questions.md](open-questions.md) | Open-questions register (O1, O2, O4–O8) | live |
| [decisions.md](decisions.md) | Decisions log (D1–D54) | live |

## Status snapshot — what is settled

- One Go module (Go 1.27), one binary `archgm` (server, player client,
  author commands, validator, replayer); everything under `internal/`;
  two outside dependencies (D3, D4, D36, D51).
- 1 tick = 1 game second; queue → flow → minute → day layers, then the
  game checks, then the alert step; billing on the 1st; an action
  applies at the tick it lands on (D9, D41, D43).
- **Live play:** games run in `archgm serve` at x1 to x10,000 or run
  until; no pause, x1 the minimum, leaving the only stop; explicit join
  and leave; the server writes the saves (D41, D42).
- **Alert rules** in v0.1 on the free metrics and business figures:
  firing, resolved, acknowledged; firing drops to x1, unacknowledged
  holds it; a blocking wait with a timeout (D43, D44).
- Authors step save files deterministically (`archgm author`); players
  never can (D45). The server guards Host and Origin; `--author` gates
  the omniscient view and saves (D46).
- Determinism: explicit rounding on simulation and presentation code,
  checked float-to-integer conversions, own PRNG streams, an analyzer,
  golden replays on amd64 and arm64 (D7, D8, D32, D51).
- Customers: satisfaction stock in active time; churn by cause, the
  dissatisfied part in active time only; 5% of sign-ups independent of
  satisfaction; accumulators start at one half; `initial` 0.95 (D13–D15,
  D48).
- Money in micro-units, two-decimal currencies, ranges that fit;
  everything settles on the 1st; bankruptcy below minus the overdraft
  (D16, D17, D34, D49).
- Scenario in strict YAML, schema in Go; `lines`, not `links`; ten
  registries; version bumps only on incompatible change (D5, D6, D21,
  D54).
- Validator: seven stages with idle and healthy runs, felt-by-ablation,
  teaching warnings; the result shows customers by cause, not won, and
  MRR (D20, D50).
- Playtest: live, blind, on the launcher's own server; viable when any
  of 3–5 games is won; dodges flagged (D47).
- Tests to the point: targeted tests on every push, whole-game checks by
  hand every few milestones (D52).

## History

Seeded on 2026-12-07 from the input record in `docs/`, after the roadmap
was reordered to put a headless foundation first (C30). Revised on
2026-12-08 on the owner's rulings and two independent reviews.
