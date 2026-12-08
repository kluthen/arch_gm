# Spec tree — index and status

The living specification of arch_gm. To resume cold: read this page, then
[open-questions.md](open-questions.md); look up decisions in
[decisions.md](decisions.md) by ID only. The input record (overview,
roadmap, concept notes, research, the [lexicon](../docs/lexicon.md)) is
[../docs/](../docs/overview.md); it is not rewritten (D1), except the
lexicon, which every spec change keeps current.

Phase: **v0.1 settled; its build plan approved (D71), wave 1 waiting
on the host prerequisites (plan gate G7).** The v0.1 spec was written under the owner's
delegation (D2), reviewed by the owner and by two independent reviews,
revised on 2026-12-08 (D41–D54), then settled on the second global
review and the dependency check (D55, D61–D66) under the owner's
delegation of the rest of v0.1's preparation. Every call made in the
owner's stead is listed in [versions/v0.1/review.md](versions/v0.1/review.md)
(§7 the revision's, §8 the delegated preparation's), for the owner's
end review. The [build plan](versions/v0.1/build-plan.md) has 31 chunks
in 9 waves; its review settled D67–D70 (replay in `session`,
player-only mode, the reference solution, a YAML depth fallback).

**The [v0.1 master spec](versions/v0.1/master-spec.md) is authoritative.**
The topic drafts below feed it, section by section; where a draft and
the master spec differ, the master spec wins, and a change is made to the
master spec (and to its draft, while the drafts are kept).

## Documents

| Document | Purpose | Status |
|---|---|---|
| [versions/](versions/README.md) | One page per version; v0.1's [master spec](versions/v0.1/master-spec.md) (authoritative), [access model](versions/v0.1/access-model.md), [first scenario](versions/v0.1/first-scenario.md), [review register](versions/v0.1/review.md) and [build plan](versions/v0.1/build-plan.md) | v0.1 settled 2026-12-08; build plan approved 2026-12-08 (D71), now v6 (D78, D79) |
| [personas.md](personas.md) | Who arch_gm is for: U1 Learner, U2 Teacher-Author, U3 Curious Player | settled v2 (O1, D94) |
| [ui.md](ui.md) | v0.2: the browser UI's behaviour and the server additions it needs | draft v1, feeds the v0.2 master spec |
| [architecture.md](architecture.md) | Repository and Go module layout, the one binary, dependencies, branches, build, the development container, the game image | draft v4, feeds master §5 |
| [engine.md](engine.md) | Clock, layers and their order, the alert step, randomness, arithmetic rules for determinism on one platform, state hash, speed | draft v5, feeds master §6 |
| [flow-model.md](flow-model.md) | Requests as rates: the v0.1 equations, OOM, box states | draft v2, feeds master §7 |
| [customer-model.md](customer-model.md) | Satisfaction, churn by cause, acquisition (v0.1 subset); what outages cost | draft v2, feeds master §8 |
| [economy.md](economy.md) | Money, ledger, billing, bankruptcy | draft v2, feeds master §9 |
| [scenario-format.md](scenario-format.md) | The scenario file: format, values, structure, registries, versions, topology rule, folder | draft v3, feeds master §10 |
| [catalogue.md](catalogue.md) | v0.1's registry entries: components, sizes, segment models, actions, events, sensor, objectives and the result, notices | draft v2, feeds master §11 |
| [validator.md](validator.md) | The deterministic gate: stages, idle and healthy runs, felt or unnoticed, report and warnings | draft v2, feeds master §12 |
| [visibility-and-availability.md](visibility-and-availability.md) | Views, observables, sensors; the three layers of availability and the listing | draft v2, feeds master §13 |
| [api.md](api.md) | Live games in the server, alert rules, the wait, the CLI (player, author, headless), HTTP and its guards (inside a container too), the stream, the author path | draft v4, feeds master §14 |
| [saves-and-replay.md](saves-and-replay.md) | Save format, who writes it, replay, golden replays, reference solutions, snapshots | draft v3, feeds master §15 |
| [agents.md](agents.md) | The game master and the playtester, their skills, the live playtest and its launcher, generated references | draft v3, feeds master §16 |
| [quality.md](quality.md) | Test layers and tiers, CI, whole-game checks (the game image included), performance budget | draft v5, feeds master §17 |
| [extension-points.md](extension-points.md) | Where each later version (v0.2 to v1.x) plugs into the v0.1 design | draft v3, feeds master §19 |
| [open-questions.md](open-questions.md) | Open-questions register (O5–O7, O11–O13 open) | live |
| [decisions.md](decisions.md) | Decisions log | live |

**v0.2 (the UI)** is being prepared on branch `v0.2-prep` under the
owner's delegation: [versions/v0.2/](versions/v0.2/README.md) holds its
master spec, access model and review register; the design set is in
[../ui_ux/](../ui_ux/README.md) (direction A, Control Room, owner's
ruling).

## Status snapshot — v0.2, settled under delegation

- The UI is served by `archgm serve` from files embedded behind a build
  tag; strict CSP, no framing; no UI on a playtest server (D87).
- Closing the browser leaves the game: a lease held by the UI's stream,
  30 s grace (D85). Firing alerts shown on screen, no sound (D86).
- Watching: a game another client plays opens read-only (D89).
- The UI holds no rule; additive server changes (scenarios listing,
  games listing, costs block, segment UTC offsets, lease), `api` stays 1
  (D88, D90).
- Desktop browsers from 1280×720, WCAG 2.2 AA, English (D92); glossary
  from the lexicon (D93); map laid out along the journey (D91).
- Stack: Node 26, npm 12, Vue the only runtime dependency, SVG charts,
  CSP with no `unsafe-*` (D95). The fields the UI needs from the
  documents (D104); golden replays keep their checkpoints, outputs gain
  only the added fields (D105).
- Notices worded by the UI from their kind and `fields`, the English
  sentence a fallback; creating a game refused with `no_such_scenario`
  or `invalid_scenario` (D133; asked of v0.1 as O11 (f)).
- Design set: direction A, Control Room (owner), validated by ux-critic;
  its design calls approved by the owner on 2026-12-08 (D132). Build
  plan v4, 17 chunks in 4 waves, approved under delegation (D106).
  **v0.2 starts only once v0.1 is concluded** (owner's ruling, D132;
  plan G4). The spec and plan calls stay open for the owner's review.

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
- Determinism on one platform, x86-64 Linux, built at `GOAMD64=v1`
  (checked by `make` and a build constraint); `Exp` from an in-repo copy
  of the standard library's portable code; integers for money and
  counts; own PRNG streams; no map iteration, goroutines or wall clock
  in a tick; golden replays. No ARM support (D8, D74).
- One development environment, `.devcontainer/`; agents run on the
  host. The release delivers a Dockerfile for the whole game, built
  locally, never pushed; the server binds the container's interface,
  published on the host's loopback, and checks a public address (D75,
  D76).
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
  hand every few milestones, the game image's check among them (D52,
  D76).
- An accepted action always applies: one per box, one alert action per
  rule, per tick (D55). Saves load from a snapshot at their last daily
  checkpoint (D61). `wait` reports since the previous wait; a live
  stream may take a game-time cadence; batches stop at 10 ms (D62).
- YAML v4, the one outside module; `toolchain go1.27.4` at least, input
  limits on every file and request (D64, D74); the playtest launcher in
  Go, with a time limit (D63).

## History

Seeded on 2026-12-07 from the input record in `docs/`, after the roadmap
was reordered to put a headless foundation first (C30). Revised on
2026-12-08 on the owner's rulings and two independent reviews.
