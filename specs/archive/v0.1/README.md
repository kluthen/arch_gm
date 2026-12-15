# Archive: v0.1 (foundation, headless)

Status: archived 2026-12-09. v0.1's release gate passed on branch
`v0.1-rg`, the owner's end review (G6) cleared every delegated call
(D171), and every ATD atom is STABLE (contract 0.1.1). What v0.1 is and
does is stated in its [master spec](../../versions/v0.1/master-spec.md)
and the topic documents at the root of `specs/`; this folder keeps the
working record that led there.

## Archived files

| File | What it was |
|---|---|
| [review.md](review.md) | The owner's review register: every judgment call made in the owner's stead, the owner's rulings (§6), the revision's calls (§7), the delegated preparation's calls L1–L120 (§8). Closed by G6 (D171). |
| [mechanics-review.md](mechanics-review.md) | The independent review of the business mechanics, applied 2026-12-08. |
| [global-review.md](global-review.md) | The independent review of the whole spec, two passes, both applied 2026-12-08. |
| [decisions-D1-D167.md](decisions-D1-D167.md) | The decisions log's entries D1 to D167, verbatim. |
| [open-questions-O1-O2.md](open-questions-O1-O2.md) | O1 (the personas' order) and O2 (arm64 in CI), both closed. |

Relative links in `review.md` and the two reviews were written from
`specs/versions/v0.1/`; in the two register slices, from `specs/`.

## Left in place

| Document | Role | Why it stays |
|---|---|---|
| [versions/v0.1/master-spec.md](../../versions/v0.1/master-spec.md) | v0.1's specification, authoritative | The contract for the running code; cited by `.tech`, the root README, the lexicon and every "Now in" below. |
| [versions/v0.1/access-model.md](../../versions/v0.1/access-model.md) | Who sees and does what | The master spec's companion; cited by `personas.md`. |
| [versions/v0.1/first-scenario.md](../../versions/v0.1/first-scenario.md) | The first scenario's brief | Part of the master spec (§18); cited by `customer-model.md`. |
| [versions/v0.1/release-notes.md](../../versions/v0.1/release-notes.md) | What v0.1 does, its figures, its known limits | A release deliverable; linked from the root README. |
| [versions/v0.1/build-plan.md](../../versions/v0.1/build-plan.md) | The build plan, 31 chunks in 9 waves, v26 | v0.1's build record beside its release notes; cited by the live decisions D168–D174. |
| [versions/v0.1/wave-log.md](../../versions/v0.1/wave-log.md) | The wave driver's execution record, through the release gate | The driver's record, beside the plan and the release notes, where readers of the release look for it. |

## Where it now lives

Each archived decision and question, and the live document that states
it. "History" marks a ruling that was superseded or that governed only
how v0.1 was built; "MS" is the v0.1 master spec, "plan" the v0.1 build
plan.

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O1 | personas: who comes first, and in what context | [personas.md](../../personas.md) §1 (the order, no grading) | closed; the personas' contexts of use settled since (personas.md v2, D94, from `v0.2-prep`) |
| O2 | arm64 in CI: native runner or QEMU | — | history: moot since D74 (no arm64) |
| D1 | the spec tree is seeded from docs/ | [README.md](../../README.md), [personas.md](../../personas.md) | fact |
| D2 | the owner delegated v0.1's spec | [review.md](review.md) | history: the delegation, its calls reviewed in [review.md](review.md) |
| D3 | repository and Go module layout | [repository-and-build.md](../../repository-and-build.md) §1 | fact, as revised by D41, D51 |
| D4 | one binary, `archgm` | [repository-and-build.md](../../repository-and-build.md) §2, [api.md](../../api.md) §2 | fact |
| D5 | scenarios in strict YAML, schema defined in Go | [scenario-format.md](../../scenario-format.md) §1–2 | fact |
| D6 | value syntax | [scenario-format.md](../../scenario-format.md) §3 | fact |
| D7 | determinism by explicit rounding, not fixed point | [engine.md](../../engine.md) §5 | history: superseded by D74 (MS §6.5) |
| D8 | own PRNG | [engine.md](../../engine.md) §4 | fact |
| D9 | tick, layers, order, stamping | [engine.md](../../engine.md) §1–3 | fact, as revised by D41, D43 |
| D10 | v0.1 flow equations | [flow-model.md](../../flow-model.md) §2 | fact |
| D11 | out-of-memory restarts a box | [flow-model.md](../../flow-model.md) §3 | fact |
| D12 | components, sizes and the two actions | [catalogue.md](../../catalogue.md) §1, §3 | fact, as revised by D53 |
| D13 | satisfaction stock | [customer-model.md](../../customer-model.md) §2 | fact, as revised by D48 |
| D14 | churn hazard linear in the shortfall | [customer-model.md](../../customer-model.md) §3 | fact, as revised by D48 |
| D15 | acquisition at a steady rate scaled by satisfaction and an optional market size | [customer-model.md](../../customer-model.md) §4 | fact, as revised by D48 |
| D16 | v0.1 billing on the 1st | [economy.md](../../economy.md) §2, §4 | fact |
| D17 | bankruptcy below minus the overdraft | [economy.md](../../economy.md) §3 | fact |
| D18 | three objectives | [catalogue.md](../../catalogue.md) §6 | fact, as revised by D49, D50 |
| D19 | crash event, two timings, declared `expect` | [catalogue.md](../../catalogue.md) §4 | fact |
| D20 | validator stages and felt-by-ablation | [validator.md](../../validator.md) | fact, as revised by D50 |
| D21 | registries, trait models, entry documentation | [scenario-format.md](../../scenario-format.md) §5 | fact |
| D22 | availability | [visibility-and-availability.md](../../visibility-and-availability.md) §3 | fact, as revised by D53 |
| D23 | views, observables, sensors | [visibility-and-availability.md](../../visibility-and-availability.md) §1–2 | fact |
| D24 | stateless file-backed CLI; run conditions on visible observables | [api.md](../../api.md) §2, §4 | history: superseded by D41, D43, D45 |
| D25 | local HTTP/JSON with server-sent events | [api.md](../../api.md) §3 | fact, as revised by D46 |
| D26 | stream messages | [api.md](../../api.md) §6 | fact, as revised by D43, D62 |
| D27 | saves embed the scenario; daily checkpoints | [saves-and-replay.md](../../saves-and-replay.md) | fact, as revised by D41, D46 |
| D28 | two agents and a sandboxed playtest | [agents.md](../../agents.md) §2–3 | fact, as revised by D45, D47 |
| D29 | skill references generated from the registries, checked in CI | [agents.md](../../agents.md) §4 | fact, as revised by D47 |
| D30 | Claude Code only in v0.1 | [agents.md](../../agents.md) §5 | fact |
| D31 | one branch, no sealed GM folder in v0.1 | [repository-and-build.md](../../repository-and-build.md) §4 | fact |
| D32 | test layers and CI on two architectures | [quality.md](../../quality.md) §1–2 | fact, as revised by D52, D74 |
| D33 | performance budget and measured triggers | [quality.md](../../quality.md) §4 | fact, as revised by D52, D61 |
| D34 | money in micro-units of a scenario-declared currency, default USD | [economy.md](../../economy.md) §1 | fact |
| D35 | speed and pause in v0.1 | [engine.md](../../engine.md) §7, [api.md](../../api.md) §5 | history: superseded by D42, D43 |
| D36 | dependencies | [repository-and-build.md](../../repository-and-build.md) §3 | fact, as revised by D64, D74 |
| D37 | v0.1 accepts one topology | [scenario-format.md](../../scenario-format.md) §6 | fact |
| D38 | proposed personas | [personas.md](../../personas.md) | fact |
| D39 | a v0.1 access model | [versions/v0.1/access-model.md](../../versions/v0.1/access-model.md) | fact, as revised by D41, D46 |
| D40 | the first scenario's brief | [versions/v0.1/first-scenario.md](../../versions/v0.1/first-scenario.md) | fact, as revised by D47, D50 |
| D41 | the game runs live in `archgm serve`; the CLI is its thin client | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.5, §15.1 | fact, as revised by D55, D62 |
| D42 | speed ladder, run until, no pause | [MS](../../versions/v0.1/master-spec.md) §6.7, §14.2 | fact |
| D43 | player alert rules in v0.1 | [MS](../../versions/v0.1/master-spec.md) §6.3, §14.3 | fact |
| D44 | a blocking wait with a real-time timeout | [MS](../../versions/v0.1/master-spec.md) §14.4 | fact, as revised by D62 |
| D45 | the author path keeps stepping | [MS](../../versions/v0.1/master-spec.md) §14.5, §14.8 | fact, as revised by D62 |
| D46 | the local server guards itself | [MS](../../versions/v0.1/master-spec.md) §14.6, [access model](../../versions/v0.1/access-model.md) §5–7 | fact |
| D47 | the playtest under live play | [MS](../../versions/v0.1/master-spec.md) §16.3, §16.4 | fact, as revised by D63 |
| D48 | customer model after the mechanics review | [MS](../../versions/v0.1/master-spec.md) §8 | fact |
| D49 | undefined cases settled | [MS](../../versions/v0.1/master-spec.md) §7.2, §9.1–9.3, §11.6 | fact |
| D50 | the result and the validator teach what is hidden | [MS](../../versions/v0.1/master-spec.md) §11.6, §12 | fact |
| D51 | the arithmetic rules widen; Go 1.27 | [MS](../../versions/v0.1/master-spec.md) §5.5, §6.5 | fact, as revised by D64, D74 |
| D52 | tests to the point (C34) | [MS](../../versions/v0.1/master-spec.md) §15.3, §17 | fact, as revised by D61, D65, D74 |
| D53 | restart and resize stay offered during an out-of-memory restart | [MS](../../versions/v0.1/master-spec.md) §11.3, §13.3 | fact |
| D54 | the lexicon's words | [MS](../../versions/v0.1/master-spec.md) §4, §10.4, [README.md](../../README.md) | fact |
| D55 | an accepted action always applies | [MS](../../versions/v0.1/master-spec.md) §6.3, §14.1, §14.3 | fact |
| D61 | state snapshots in v0.1, as a cache for loading | [MS](../../versions/v0.1/master-spec.md) §15.4, §17.4 | fact |
| D62 | live play, closer rules | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.4, §14.7, §14.8 | fact |
| D63 | the playtest launcher is a Go command with a time limit | [MS](../../versions/v0.1/master-spec.md) §16.3, §17.1 | fact |
| D64 | YAML v4, pins, input limits | [MS](../../versions/v0.1/master-spec.md) §5.3, §5.5, §10.1, §14.6 | fact |
| D65 | arm64 in CI under QEMU, native by one variable | [MS](../../versions/v0.1/master-spec.md) §17.2 | history: superseded by D74 |
| D66 | the v0.1 master spec is settled for the build | [MS](../../versions/v0.1/master-spec.md) header, [versions/v0.1/build-plan.md](../../versions/v0.1/build-plan.md) | history: the master spec settled for the build |
| D67 | replay and snapshots live in `session` | [MS](../../versions/v0.1/master-spec.md) §5.1 | fact |
| D68 | player-only mode refuses every author and headless command but `version` | [MS](../../versions/v0.1/master-spec.md) §14.5, [access model](../../versions/v0.1/access-model.md) §7 | fact |
| D69 | a reference solution may be a dodging win, flagged, when no clean win exists | [MS](../../versions/v0.1/master-spec.md) §16.3, [lexicon](../../../docs/lexicon.md) | fact |
| D70 | a fallback for the YAML depth limit | [MS](../../versions/v0.1/master-spec.md) §10.1 | fact |
| D71 | the v0.1 build plan is approved | [versions/v0.1/build-plan.md](../../versions/v0.1/build-plan.md) | history: the plan approved |
| D74 | one platform, linux/amd64 at `GOAMD64=v1`; no ARM | [MS](../../versions/v0.1/master-spec.md) §5, §6.5, §17, §20–22 | fact |
| D75 | one development environment, `.devcontainer/` | [MS](../../versions/v0.1/master-spec.md) §5.6 | fact |
| D76 | the release delivers a Dockerfile for the whole game | [MS](../../versions/v0.1/master-spec.md) §5.7, §14.6 | fact |
| D77 | `detmath.Exp` is held to the exact value, and to within two units in the last place of `ma … | [MS](../../versions/v0.1/master-spec.md) §6.5, §17.1; [plan](../../versions/v0.1/build-plan.md) v5, chunk 2 | fact |
| D78 | a UTC offset is a value of the format and a ninth registry parameter type, `utc_offset`, a … | [MS](../../versions/v0.1/master-spec.md) §10.3, §11.2; [plan](../../versions/v0.1/build-plan.md) v6, chunk 6 | fact |
| D79 | the engine and API versions live in a leaf package `internal/version` … | [MS](../../versions/v0.1/master-spec.md) §5.1; [plan](../../versions/v0.1/build-plan.md) v6, chunk 12 | fact, as revised by D80 |
| D80 | chunk 6 moves the versions to `internal/version`, not chunk 12 | [plan](../../versions/v0.1/build-plan.md) v7, chunks 6, 12 | history: a chunk-order call, built |
| D81 | stage 3 checks that the `id` equals its folder's name … | [MS](../../versions/v0.1/master-spec.md) §10.7, §12.1; [plan](../../versions/v0.1/build-plan.md) v7, chunk 6 | fact |
| D82 | in the canonical JSON, integers are JSON integers and every other number a decimal string … | [MS](../../versions/v0.1/master-spec.md) §10.1 | fact |
| D83 | tooling is outside the intent record | [quality.md](../../quality.md) §5 | fact |
| D96 | κ = 3 for v0.1: up to three chunks at a time | [plan](../../versions/v0.1/build-plan.md) v8, workflow deltas | history: build concurrency |
| D97 | when both churn causes would take more customers than are left, base churn counts first an … | [MS](../../versions/v0.1/master-spec.md) §8.3 | fact |
| D98 | the daily checkpoint hashes the state once the whole tick ending at a UTC midnight has run … | [MS](../../versions/v0.1/master-spec.md) §6.2, §6.3, §6.6; [plan](../../versions/v0.1/build-plan.md) v9, chunk 11 | fact |
| D99 | stage 3 checks each box's `base_mem_mb` against the `ram_mb` of its size and of every size … | [MS](../../versions/v0.1/master-spec.md) §11.1, §12.1; [plan](../../versions/v0.1/build-plan.md) v9, chunk 10 | fact |
| D100 | `registry` imports `customers`, `money` and `rng` for its interfaces, so the model package … | [MS](../../versions/v0.1/master-spec.md) §5.1 | fact |
| D101 | stage 3 checks that a crash's `recover_after` is given when its `recovery` is `auto`, and … | [MS](../../versions/v0.1/master-spec.md) §11.4, §12.1 | fact |
| D102 | stage 3 checks each segment's `market_size`, when given, against its `initial_customers` … | [MS](../../versions/v0.1/master-spec.md) §8.5, §12.1; [plan](../../versions/v0.1/build-plan.md) v10, chunk 15 | fact |
| D103 | `weekly_table`'s lists and every `request_response` parameter but `calls` are required; a … | [MS](../../versions/v0.1/master-spec.md) §11.2, §11.6 | fact |
| D108 | chunk 15 depends on chunk 13 | [plan](../../versions/v0.1/build-plan.md) v11, waves, chunks 13 to 17 | history: a chunk-order call, built |
| D109 | `archgm schema validation-report` prints the validation report's schema; §13.2 shows the b … | [MS](../../versions/v0.1/master-spec.md) §13.2, §14.5; [plan](../../versions/v0.1/build-plan.md) v11, chunk 15 | fact |
| D110 | `journey` is a reserved identifier | [MS](../../versions/v0.1/master-spec.md) §10.3; [plan](../../versions/v0.1/build-plan.md) v11, chunk 15 | fact |
| D111 | the player view carries the recurring expense lines and the overdraft | [MS](../../versions/v0.1/master-spec.md) §9.3, §13.2; [plan](../../versions/v0.1/build-plan.md) v12, chunk 14 | fact |
| D112 | `history` serves every player observable, the business figures included; the games listing … | [MS](../../versions/v0.1/master-spec.md) §13.2, §14.1, §14.6; [plan](../../versions/v0.1/build-plan.md) v12, chunks 17, 24 | fact |
| D113 | a reconnected stream starts afresh at `seq` 1 (`Last-Event-ID` ignored); a frame whose spa … | [MS](../../versions/v0.1/master-spec.md) §14.6, §14.7; [plan](../../versions/v0.1/build-plan.md) v12, chunks 20, 24 | fact |
| D114 | κ = 2 from wave 4's resume | [plan](../../versions/v0.1/build-plan.md) v12, workflow deltas | history: build concurrency |
| D115 | an ended game's action listing is empty (`actions` `[]`, `more_locked` false); an action o … | [MS](../../versions/v0.1/master-spec.md) §13.3, [access model](../../versions/v0.1/access-model.md); [plan](../../versions/v0.1/build-plan.md) v13, chunk 17 | fact |
| D116 | the validator's text and messages round each measure to fixed decimals (four for a fractio … | [MS](../../versions/v0.1/master-spec.md) §12.3; [plan](../../versions/v0.1/build-plan.md) v13, chunk 23 | fact |
| D117 | a `game_ended` error carries `result`, the game's result in the caller's view | [MS](../../versions/v0.1/master-spec.md) §14.1, [access model](../../versions/v0.1/access-model.md); [plan](../../versions/v0.1/build-plan.md) v14, chunk 17 | fact, as revised by D121 |
| D118 | `history` keeps series for player observables only, any other refused `unknown_observable` … | [MS](../../versions/v0.1/master-spec.md) §14.1; [plan](../../versions/v0.1/build-plan.md) v14, chunk 17 | fact |
| D119 | `make golden` rewrites the golden files; `--rerecord` with `--verify` is a usage error (ex … | [MS](../../versions/v0.1/master-spec.md) §15.2, §15.3; [plan](../../versions/v0.1/build-plan.md) v14, chunk 18 | fact |
| D120 | a snapshot also carries the simulation's outputs the state encoding leaves out (last tick' … | [MS](../../versions/v0.1/master-spec.md) §15.4; [plan](../../versions/v0.1/build-plan.md) v14, chunks 17, 19 | fact |
| D121 | a `game_ended` error's `result` is the player view's | [MS](../../versions/v0.1/master-spec.md) §14.1, [access model](../../versions/v0.1/access-model.md) | fact |
| D122 | chunk 17's calls confirmed: a history sample is dated at its minute's start, holding the m … | [MS](../../versions/v0.1/master-spec.md) §14.1; [plan](../../versions/v0.1/build-plan.md) v15, chunks 21, 22, 25 | fact |
| D123 | a save records the running engine's version, not the loaded save's | [MS](../../versions/v0.1/master-spec.md) §15.1; [plan](../../versions/v0.1/build-plan.md) v15, chunk 22 | fact |
| D124 | `archgm replay` prints the result, or the events with `--events`; `--json` prints that one … | [MS](../../versions/v0.1/master-spec.md) §14.5, §15.2; [plan](../../versions/v0.1/build-plan.md) v15, chunks 20, 26 | fact |
| D125 | re-recording keeps the replay's end checks; a reference solution whose game now ends earli … | [MS](../../versions/v0.1/master-spec.md) §15.3; [plan](../../versions/v0.1/build-plan.md) v15, chunks 23, 31 | fact |
| D126 | a snapshot's session part needs no checksum of its own; a snapshot over 64 MiB is not read … | [MS](../../versions/v0.1/master-spec.md) §15.4 | fact |
| D127 | `internal/validate` is tested without the race detector | [MS](../../versions/v0.1/master-spec.md) §17.2; [plan](../../versions/v0.1/build-plan.md) v15, chunk 23 | fact |
| D128 | the live stream is built in `stream`, on an observer `live` offers; MS §5.1's layering sta … | [MS](../../versions/v0.1/master-spec.md) §14.7; [plan](../../versions/v0.1/build-plan.md) v16, chunks 20, 21 | fact |
| D129 | `archgm author run` takes `[--view player\|omniscient]`, the player view by default; its co … | [MS](../../versions/v0.1/master-spec.md) §14.5, §14.8; [plan](../../versions/v0.1/build-plan.md) v16, chunk 22 | fact |
| D130 | a refused stop condition leaves the save unchanged; command-line durations are MS §10.3's … | [MS](../../versions/v0.1/master-spec.md) §14.5, §14.8, §15.4; [plan](../../versions/v0.1/build-plan.md) v16, chunks 20, 22 | fact |
| D131 | plan calls of wave 6's preflight: chunk 21 fixes the live log's field names, chunk 26 read … | [plan](../../versions/v0.1/build-plan.md) v16, chunks 20–24, 26 | history: plan calls, built |
| D134 | a stop condition on an observable is checked and judged by `sim`'s condition code, reached … | [MS](../../versions/v0.1/master-spec.md) §14.1, §14.8; [plan](../../versions/v0.1/build-plan.md) v17, chunk 22 | fact |
| D135 | every stop condition on an observable is judged at each minute's end and is level-triggere … | [MS](../../versions/v0.1/master-spec.md) §4, §14.8; lexicon; [plan](../../versions/v0.1/build-plan.md) v17, chunk 22 | fact, as revised by D137 |
| D136 | the author commands' calls confirmed | [MS](../../versions/v0.1/master-spec.md) §13.2, §14.5, §15.4; [plan](../../versions/v0.1/build-plan.md) v17, chunks 22, 24, 25 | fact |
| D137 | stop conditions on money (`cash`, `mrr`, `unbilled`) are also judged after each tick with … | [MS](../../versions/v0.1/master-spec.md) §4, §14.8; lexicon; [plan](../../versions/v0.1/build-plan.md) v18, chunk 25 | fact |
| D138 | the list routes' documents are `{api, tick, <name>: [...]}` (`notices`, `ledger`, `alert_l … | [MS](../../versions/v0.1/master-spec.md) §14.6; [plan](../../versions/v0.1/build-plan.md) v18, chunk 24 | fact |
| D139 | chunk 21's calls confirmed | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.3, §14.7; [plan](../../versions/v0.1/build-plan.md) v18, chunks 24, 26 | fact, as revised by D150 |
| D140 | `DELETE /v1/games/{id}` removes a game in any status, with its save, snapshot and live log … | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.6; [plan](../../versions/v0.1/build-plan.md) v18, chunk 24 | fact |
| D141 | chunk 20's calls confirmed | [MS](../../versions/v0.1/master-spec.md) §14.7 | fact |
| D142 | chunk 23's calls confirmed | [MS](../../versions/v0.1/master-spec.md) §12.3, §15.3, §17.2; [plan](../../versions/v0.1/build-plan.md) v18, chunk 31 | fact |
| D143 | wave 7's captures confirmed on two spec points: | [MS](../../versions/v0.1/master-spec.md) §14.5, §14.6; [plan](../../versions/v0.1/build-plan.md) v19, chunks 24, 25 | fact |
| D144 | `PUT speed` `max` with `until` at or before the game's time is refused `invalid_params`, p … | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.5; [plan](../../versions/v0.1/build-plan.md) v19, chunk 24 | fact |
| D145 | no win, nothing cut by the limit, the session ended before the games ran out: the verdict … | [MS](../../versions/v0.1/master-spec.md) §16.3; [plan](../../versions/v0.1/build-plan.md) v19, chunk 26 | fact |
| D146 | a playtest server reads a create body naming no source, `{}`, as its own scenario; any oth … | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.5, §14.6; [plan](../../versions/v0.1/build-plan.md) v20, wave 7 | fact |
| D147 | among the player commands, only `game state` prints local times; the others print UTC | [MS](../../versions/v0.1/master-spec.md) §14.5 | fact |
| D148 | chunk 24's codes confirmed | [MS](../../versions/v0.1/master-spec.md) §14.2, §14.5, §14.6, §14.7 | fact |
| D149 | the playtest launcher writes `sandbox/briefing.md` from `scenario.yaml` (title, then `brie … | [MS](../../versions/v0.1/master-spec.md) §16.3; [plan](../../versions/v0.1/build-plan.md) v20, wave 7 | fact |
| D150 | the live log records the game's end (event `end`, status `ended`), closing the last runnin … | [MS](../../versions/v0.1/master-spec.md) §14.2; [plan](../../versions/v0.1/build-plan.md) v20, wave 7 | fact |
| D151 | the player's advice and the business observables' lines are fixed text of the catalogue ge … | [MS](../../versions/v0.1/master-spec.md) §16.4; [plan](../../versions/v0.1/build-plan.md) v21, chunk 27 | fact |
| D152 | W8-a's other calls confirmed: the player reference leaves out components, objectives and l … | [MS](../../versions/v0.1/master-spec.md) §16.4; [plan](../../versions/v0.1/build-plan.md) v21, chunk 27 | fact |
| D153 | chunk 29's probe also checks that the session loads no skill or agent from the repository' … | [plan](../../versions/v0.1/build-plan.md) v21, chunk 29; [MS](../../versions/v0.1/master-spec.md) §16.3 once the probe shows it applies | history: applied as built by D157 |
| D154 | if the probe shows the playtester cannot read its skill's `reference.md`, the launcher app … | [plan](../../versions/v0.1/build-plan.md) v21, chunk 29 | history: applied as built by D157 |
| D155 | an oversized save in `POST /v1/games` is `too_large`, path `save`; a body over its cap `to … | [MS](../../versions/v0.1/master-spec.md) §14.2 | fact |
| D156 | a request field the API schema marks required is not checked for presence apart: an absent … | [MS](../../versions/v0.1/master-spec.md) §14.6 | fact |
| D157 | D153 and D154 applied as chunk 29 built them; the sandbox (under the system's temporary di … | [MS](../../versions/v0.1/master-spec.md) §16.3; topic draft [agents.md](../../agents.md) | fact |
| D158 | the playtester's session loads no MCP server: the launcher passes `--strict-mcp-config` (n … | [MS](../../versions/v0.1/master-spec.md) §16.3; topic draft [agents.md](../../agents.md) | fact |
| D159 | §16.2's tuning note reads "end a scenario after a 1st (past 00:00 on it)" | [MS](../../versions/v0.1/master-spec.md) §16.2; topic draft [agents.md](../../agents.md) | fact |
| D160 | the game master's catalogue's parameter tables carry a seventh column, Meaning (the parame … | the game master's catalogue as generated (`.claude/skills/scenario-catalog/catalog.md`); built | fact |
| D163 | the game image's references are generated in its build stage by `archgm catalog` with `mak … | [MS](../../versions/v0.1/master-spec.md) §5.7; [plan](../../versions/v0.1/build-plan.md) v23, chunk 32 | fact |
| D164 | `image-check` publishes on a free loopback port with `ARCHGM_PUBLIC_ADDR` set to it; a use … | [MS](../../versions/v0.1/master-spec.md) §5.7; [plan](../../versions/v0.1/build-plan.md) v23, chunk 32 | fact |
| D165 | `image-check`'s fixture scenarios reach the image by a read-only bind mount over `/game/sc … | [plan](../../versions/v0.1/build-plan.md) v23, chunk 32 | fact |
| D166 | a `=nodata` condition is false until the game's first minute has ended; a rule on no data … | [MS](../../versions/v0.1/master-spec.md) §14.3; [plan](../../versions/v0.1/build-plan.md) v24, wave 9's fix | fact |
| D167 | the playtester's settings allow file writes in the sandbox by one `Edit(./**)` rule … | [MS](../../versions/v0.1/master-spec.md) §16.3; [plan](../../versions/v0.1/build-plan.md) v25 | fact |
