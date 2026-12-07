# Spec tree — index and status

The living specification of arch_gm. To resume cold: read this page, then
[open-questions.md](open-questions.md); look up decisions in
[decisions.md](decisions.md) by ID only. The input record (overview,
roadmap, concept notes, research) is [../docs/](../docs/overview.md); it
is not rewritten (D1).

Phase: **v0.1 specified, awaiting the owner's review.** The v0.1 spec was
written under the owner's delegation (D2): every judgment call is listed,
ranked, in [versions/v0.1/review.md](versions/v0.1/review.md). The
[v0.1 master spec](versions/v0.1/master-spec.md) is consolidated; no
build plan yet. Settled items are stated as fact; everything decided in
the owner's stead stays subject to that review.

## Documents

| Document | Purpose | Status |
|---|---|---|
| [versions/](versions/README.md) | One page per version; v0.1's [master spec](versions/v0.1/master-spec.md), [access model](versions/v0.1/access-model.md), [first scenario](versions/v0.1/first-scenario.md) and [review register](versions/v0.1/review.md) | v0.1 consolidated |
| [personas.md](personas.md) | Who arch_gm is for: U1 Learner, U2 Teacher-Author, U3 Curious Player | draft v1, proposed (O1) |
| [architecture.md](architecture.md) | Repository and Go module layout, the one binary, dependencies, branches, build | draft v1 |
| [engine.md](engine.md) | Clock, layers and their order, randomness, arithmetic rules for determinism, state hash, speed | draft v1 |
| [flow-model.md](flow-model.md) | Requests as rates: the v0.1 equations, OOM, box states | draft v1 |
| [customer-model.md](customer-model.md) | Satisfaction, churn, acquisition (v0.1 subset) | draft v1 |
| [economy.md](economy.md) | Money, ledger, billing, bankruptcy | draft v1 |
| [scenario-format.md](scenario-format.md) | The scenario file: format, values, structure, registries, versions, topology rule, folder | draft v1 |
| [catalogue.md](catalogue.md) | v0.1's registry entries: components, sizes, segment models, actions, events, sensor, objectives, notices | draft v1 |
| [validator.md](validator.md) | The deterministic gate: stages, felt or unnoticed, report | draft v1 |
| [visibility-and-availability.md](visibility-and-availability.md) | Views, observables, sensors; the three layers of availability and the listing | draft v1 |
| [api.md](api.md) | Session operations, CLI, HTTP, run conditions, live sessions, the state stream | draft v1 |
| [saves-and-replay.md](saves-and-replay.md) | Save format, replay, golden replays | draft v1 |
| [agents.md](agents.md) | The game master and the test agent, their skills, the playtest sandbox, generated references | draft v1 |
| [quality.md](quality.md) | Test layers, CI on amd64 and arm64, performance budget | draft v1 |
| [extension-points.md](extension-points.md) | Where each later version (v0.2 to v1.x) plugs into the v0.1 design | draft v1 |
| [open-questions.md](open-questions.md) | Open-questions register (O1–O7) | live |
| [decisions.md](decisions.md) | Decisions log (D1–D40) | live |

## Status snapshot — what is settled (pending the owner's review)

- One Go module, one binary `archgm` (CLI, validator, replayer, server);
  everything under `internal/`; two outside dependencies (D3, D4, D36).
- 1 tick = 1 game second; queue → flow → minute → day layers, billing on
  the 1st; an action submitted at tick n applies at tick n (D9).
- Determinism: every float product wrapped in `float64()`, only exact
  `math` functions, `detmath.Exp`, integers for money and counts, own
  xoshiro256\*\* streams per key, an analyzer in CI, golden replays on
  amd64 and arm64 (D7, D8, D32).
- Flow: fluid backlog + Erlang C, queue limit, exponential response for
  Apdex; OOM restarts a box invisibly (D10, D11).
- Customers: satisfaction stock in active time, no traffic no effect;
  churn linear in the shortfall; acquisition scaled by satisfaction
  (D13–D15).
- Money in micro-units; everything settles on the 1st; bankruptcy below
  minus the overdraft (D16, D17, D34).
- Scenario in strict YAML, schema in Go, JSON Schema generated; ten
  registries, segment traits as models; version bumps only on incompatible
  change (D5, D6, D21).
- Catalogue: server, database, sizes; restart, resize (with downtime);
  crash (fixed or windowed, auto or manual recovery, `expect: felt |
  unnoticed`); survive, customer_count, keep_cash_above (D12, D18, D19).
- Validator: seven stages, felt-by-ablation (D20).
- Player view: CPU% and mem% per minute, blank when the box is down;
  business figures; hidden state never leaks through actions or run
  conditions (D22, D23).
- CLI stateless over a save file; local HTTP + SSE; stream of span
  aggregates; saves embed the scenario with daily checkpoints (D24–D27).
- GM and sandboxed playtester as Claude Code agents; skill references
  generated from the registries; Claude Code only; one branch (D28–D31).

## History

Seeded on 2026-12-07 from the input record in `docs/`, after the roadmap
was reordered to put a headless foundation first (C30).
