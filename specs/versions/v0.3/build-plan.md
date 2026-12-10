# v0.3 — Build plan

Status: v15 (2026-12-10): approved under the owner's delegation after
the reviewer's OKAY at G1 (spec D232); G2 and G4 done; lost accounts
kept in the state (spec D233, chunks 7, 15, 19); wave 1's and wave 2's
preflight corrections (captures, atoms and revisions of chunks 1–6;
spec D235) applied; chunk 5's W2-b atoms named; wave 3's preflight
corrections (chunks 7–12; spec D238) applied; chunk 9's follow-up 9c
(a kind's trait defaults, spec D239); the objectives' mode in the view
owned by chunk 15 (spec D243); chunk 12's issued-invoice check (spec
D244); wave 4's preflight corrections (chunks 12, 14, 15; spec D246);
chunk 14's `add_expense_in_background_offer` (spec D248); wave 5's
preflight corrections (chunks 16–20; spec D253); wave 6's preflight
corrections (chunks 21–23; spec D255).

Written from: [master-spec.md](master-spec.md) as consolidated and
amended 2026-12-09 (spec D200–D226), v0.2's
[access model](../v0.2/access-model.md) (unchanged for v0.3), the
standing [personas](../../personas.md), and the UI/UX design set at the
root of [`ui_ux/`](../../../ui_ux/README.md) as validated by ux-critic
(ALIGNED, round 3, 6267ede; ux D110–D125), its v0.3 changes marked
`[v0.3 new]` and `[v0.3 changed]`.

The model this plan follows is `~/.local/share/dev_team/references/build-plan-model.md`;
this page states only its deltas. "Items" in a chunk are those of the
master spec's [definition of done](master-spec.md#18-definition-of-done).
v0.2's plan ([../v0.2/build-plan.md](../v0.2/build-plan.md)) sets the
conventions this one keeps (branches, chunk checks, the reference
machine `armenelos`).

## Read first

- **v0.3 does not wait for v0.2's owner items** (MS §2): v0.2 is merged
  on `main` and not released; its G9, G10, G11, G13, H1 and H2 stay
  open and are the owner's. A reversal at v0.2's G11 becomes a ruling
  and a revision of this plan then. Wave 1 is cut from `main` once
  `v0.3-prep` (the spec, the design set, this plan) has merged into it
  (G5). No chunk edits `specs/versions/v0.1/`, `specs/versions/v0.2/`,
  `ui_ux/versions/` or any `archive/`.
- **Additions only** ([MS §5](master-spec.md#5-what-v03-builds-on-and-what-stays-identical)):
  the scenario format stays 1, `api` stays 1, the save format stays 1.
  **v0.1's and v0.2's golden replays keep their checkpoints through
  every chunk**: a changed checkpoint is a defect. A chunk that cannot
  keep them stops and asks spec-writer: regenerating them is a ruling,
  not a chunk's choice. The short set's `result.json` and
  `stream.ndjson` change only in chunk 15, by the added fields, with a
  test that they are otherwise equal (as v0.2's spec D105): 15a the
  `result.json` files, 15b the `stream.ndjson` files.
- **The engine says 0.1.0 until the release gate** (spec D228): saves
  and validation reports carry the engine's version and the golden and
  fixture tests compare them byte for byte, so no chunk bumps it. The
  release gate sets 0.3.0 and rewrites only the `engine` field in the
  committed saves and reports, with a diff showing nothing else moved.
- **New observables enter the stream only in chunk 15** (spec D229):
  chunks 4, 6 and 9 add them to the simulation's observables table
  marked not yet streamed: the stream's `hello` list and frames
  (`internal/stream/frames.go`, chunk 4 adds the skip) leave them out;
  alert conditions, the observables listing and the omniscient tests
  read the whole table. Chunk 15 removes the mark and the skip, extends the added-fields golden
  test to added observables, and re-records the streams once.
- **v0.3 renames nothing v0.1 or v0.2 ships** (spec D226): a chunk that
  finds itself renaming a field, a reason or a code stops and asks.
- **A scenario that names only v0.1's models plays exactly as before,**
  its notices included: every v0.3 mechanic is off unless a scenario
  selects it (MS §5).
- **The UI holds no rule** (MS §11.1): every figure, label, default,
  status and estimate comes from the server; a UI chunk that finds
  itself computing one stops and asks spec-writer for a field.
- **Design is cited, not restated;** a gap goes to ux-writer (a design
  gate), never to a guess. The owner's review of v0.3's specimens
  follows the build (ux D124); a change it asks for becomes a
  correction.
- **Tests stay to the point** (v0.1's rule): no chunk and no wave gate
  plays a whole scenario; the whole-game checks run at the release
  gate. Chunk 23's playtests are the scenarios' own acceptance, not a
  test run.
- **No data preflight.** The project has no data register, and v0.3
  adds no user data (MS §16): scenarios' accounts and companies are
  fictional.
- **No new dependency is expected** (MS §16): Go's standard library and
  the UI's existing stack. A chunk that needs a package or a version
  change stops for a dependency check (skill
  `dependency-gating-protocol`); there is no dependency gate otherwise.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | **This plan's review and approval.** An independent `reviewer` pass over the plan against the master spec and the design set; spec-writer applies what it finds; the plan is then approved under the owner's delegation of this run, recorded in `decisions.md`. | reviewer, spec-writer | wave 1 | done (reviewer OKAY on v2; approved, spec D232) |
| G2 | **Intent ingestion.** `documentalist` ingested the master spec (25ad00c, 72 DRAFT atoms); a refinement over spec D224–D226 (the points it found vague, the UI's fields, the kept names) before wave 1's preflight. | documentalist | wave 1 | done (refined in 2da5912 over D224–D226; D230's two atom updates go to wave 1's preflight) |
| G3 | **The design set validated:** ux-critic ALIGNED (round 3, 6267ede). The build cites the root documents at the commit G4 leaves; the freeze into `ui_ux/versions/v0.3/` is ux-writer's at the release gate. | ux-writer, ux-critic | wave 5 | done (2026-12-09, 6267ede) |
| G4 | **The design follow-up to spec D225 and D226:** ux Q41 and Q42 closed against MS §11.1; the field names the handoffs assume aligned with §11.1 (the result's and segments' kept v0.1 names, `won_push`, an effect's `text`, offers' `status`, `upcoming` rows, objectives' explicit mode, the notice fields); *self-serve*, *outlook* and *estimate* marked as glossary terms now that the lexicon has them; a ux-critic check of the changed sections. A docs step on the wave branch, in no chunk. | ux-writer, ux-critic | wave 5 | done (8463ebf, ux D126–D130, ALIGNED) |
| G5 | **`v0.3-prep` merged into `main`** (the spec, the design set, this plan), after G1; wave 1 is cut from that `main`. | wave driver | wave 1 | done (d8cc3b9) |
| G6 | **The owner's end review of the delegated calls:** spec V1–V27 in [review.md](review.md), ux D110–D125, this plan's calls, and the atoms' STABLE promotions. A call the owner changes becomes a ruling and a plan revision; nothing in this run waits on it. Not done in this run. | owner | the release gate (recorded as not done) | open |
| G7 | **The owner's review of v0.3's specimens** ([`ui_ux/specimens/`](../../../ui_ux/specimens/index.html); ux D124). Follows the build; a change becomes a correction. Not done in this run. | owner | the release gate (recorded as not done) | open |
| G8 | **v0.2's owner items** (its G9 CI on GitHub, G10 a first-time player, G11 the end review, G13 the Node patch, H1, H2). Not v0.3's to clear; listed so the release gate records their state. v0.2's G11 also holds the STABLE atoms' revisions (Workflow deltas). | owner | nothing in v0.3's waves; the release gate records them | open |
| G9 | **CI on GitHub** for v0.3's merges, once the owner pushes `main`. Not done in this run. | owner | the release gate (recorded as not done) | open |
| G10 | **The calibration record** (item 9): from chunk 23's playtest reports, what outages and incidents cost in customers and cash, and whether the customer defaults look plausible; the wave driver records it under the delegation; changing a default is a ruling. | wave driver | the release gate | open |

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 3 | G1, G2, G5 | merged (2026-12-10) |
| 2 | 4, 5, 6 | wave 1 | merged (2026-12-10) |
| 3 | 7, 8, 9, 10, 11 | wave 2 | merged (2026-12-10) |
| 4 | 12, 14, 15 | wave 3 | merged (2026-12-10) |
| 5 | 16, 17, 18, 19, 20 | wave 4, G3, G4 | merged (2026-12-10) |
| 6 | 21, 22, 23 | wave 5 (chunk 23: chunk 22 and wave 4's validator) | merged (2026-12-10) |

There is no chunk 13: the offers' effects are chunk 12's second half
(12b), kept in its wave by the split rule.

In-wave edges, each a chain of two whose interface a capture fixes in
the wave preflight:

- wave 1: 1 → 3 (W1-a: how a section is marked present in the state
  encoding) and 2 → 3 (an ordering edge: both change
  `internal/sim/tick.go`, chunk 2 `flowPhase`'s call, chunk 3 `bill`
  and `tickCash`; W1-a also fixes `flowPhase`'s call);
- wave 2: 4 → 5 and 4 → 6 (W2-a: the per-segment minute pipeline and
  its hook table, the call-class input, the observables' names);
- wave 3: 7 → 8 and 7 → 11 (W3-a: the contract account's state and
  the renewal's queue entry);
- wave 4: 12 → 14 and 12 → 15 (W4-a: the offer's state, the accept
  run's interface, the listing's `target_kind`);
- wave 5: 16 → 17, 18, 19, 20 (W5-a: the game store's v0.3 slices, the
  notices' wording table, the rail's tab list with an Offers stub);
- wave 6: 22 → 23 (the skills chunk 23's game master and playtester
  read; no capture: tooling stays out of the intent record, spec D83).

```
w1   1 state encoded when present ──────────→ 3 daily batch, anniversary, payroll, ledger kinds ← 1,2
     2 call classes in the flow ────────────→ 3
w2   4 several segments and journeys ← 1,2 ──→ 5 event targets, background, conditional ← 4
                                           └─→ 6 peak_end, remembered_hazard, bass, reputation ← 4
w3   7 contract segments, renewal ← 4,6 ──→ 8 invoices, receivables, upcoming ← 3,7
                                       └──→ 11 objectives on/during, new kinds ← 3,7
     9 signals and refunds ← 3,4,6        10 marketing pushes ← 4,5
w4   12 offers (a lifecycle, b effects) ← 5,7,8,10,11 ──→ 14 validator ← 6,7,9,10,11,12
                                                     └──→ 15 view, API, CLI ← 3,6–12
w5   16 UI data layer, notices, glossary ← 15, G4 ──→ 17 offers tab and flow
                                                 ├─→ 18 map segments, unlocked entries
                                                 ├─→ 19 customers and cash
                                                 └─→ 20 briefing, objectives, result, rule form
w6   21 golden cases, reference scenario, budget ← 14,15
     22 skills and generated references ← 15 ──→ 23 the three scenarios ← 14,22
release gate ← every wave, G6–G10 (G6–G9 recorded as not done in this run)
```

**Critical path:** G1 → 1 → 4 → 6 → 7 → 11 → 12 → 15 → 16 → 19 →
release gate.

## Workflow deltas

- **κ = 2** (the owner's standing setting, kept from v0.1 and v0.2).
- **Branches and worktrees:** waves are `v0.3-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.3-w<n>`, cut from `main` (wave 1
  once G5 has merged `v0.3-prep`); chunks are `v0.3-c<id>-<slug>` in
  `/home/bastien/work/arch_gm-wt/v0.3-c<id>-<slug>`; the release gate is
  `v0.3-rg`. Never the main checkout. **The wave driver merges each
  gated wave into `main` under the owner's delegation of this run**
  (as v0.2's spec D186), then removes the merged worktrees and
  branches. **Nobody pushes:** the owner pushes `main` (G9).
- **Shared lists**, under the model's in-wave rule: `Makefile`'s
  targets; `internal/content/register.go`'s registrations;
  `internal/content/notice_kinds.go` and
  `internal/content/ledger_entry_kinds.go`; `internal/registry/registry.go`'s
  `Set` (chunk 12b adds offer effects); the scenario types and rules in
  `internal/scenario/types.go` and `internal/scenario/semantics.go`
  (each mechanic adds its fields and stage-3 rules); the per-segment
  minute pipeline's hook table in `internal/sim/segments.go` (chunk 4
  creates it with a stub per hook, W2-a; chunks 6, 7, 9, 10 replace
  their own); the queue classes in `internal/sim/queue.go`; the
  presence flags of the state encoding in `internal/sim/encode.go` and
  `decode.go` (chunk 1's mechanism; each chunk registers its section);
  the observables table in `internal/sim/observables.go`; the phase
  calls in `internal/sim/tick.go` (wave 3: chunks 7, 9, 10 each add
  their own call); the result's checks in `internal/sim/result.go`
  (chunks 10, 11); `internal/ledger/billing.go`'s booking functions
  (chunks 8, 11 each add their own); the warning
  codes and their checks in `internal/validate/warnings.go` (chunks 5,
  6 and 14 each add their own); `internal/sim/notices.go`'s kinds (a
  chunk's notices are emitted from its own file through the existing
  `notify`; chunks 7, 9, 10 add nothing else there); the invalid
  fixtures under `testdata/scenarios/invalid/` (one per new stage-3
  rule, each chunk its own); the generated `schema/*.schema.json`,
  `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md` and `web/src/api/types.gen.ts`
  (regenerated with `make generate` at each merge, never merged by
  hand); `web/src/messages.ts`, `web/src/glossary.json`,
  `web/src/notices.ts`'s wording table, the rail's tab list in
  `web/src/components/Rail.vue`; `docs/lexicon.md`.
- **Chunk checks**, in addition to the model's and to v0.2's (which stay:
  `make check-env`, `make lint` or its half, `go test` on the packages
  touched, `make generate` then `git diff --exit-code`, `doc-ids lint
  spec` and `doc-get lint plan` when `specs/` is touched; a `web/`
  change: `npm --prefix web run lint` and its unit tests; a screen
  built or changed: its own E2E spec on Chromium,
  `make e2e E2E_SPEC=<spec>`):
  - **every chunk:** the golden replays in check mode
    (`go test ./internal/save -run '^TestGolden$'`) pass with their
    checkpoints unchanged, and their `result.json` and `stream.ndjson`
    unchanged outside chunk 15. **Never `make golden`** in a chunk or a
    wave (it runs `-update-golden` and rewrites the whole-game set),
    except where this plan rules a chunk adds golden cases: chunk 21
    records its new cases only, and the existing files must come out
    byte-identical (`git diff --exit-code testdata/golden/<existing>`).
  - **every Go chunk:** `first-server`'s validation report unchanged
    (item 3): `make build`, copy `scenarios/first-server/` to
    `<scratch>/first-server/` (the folder keeps the scenario's id, which
    the validator requires), run `bin/archgm validate --write` on it, and
    `diff` its `validation.json` with the committed one; no difference.
    (`go test ./internal/validate/` skips first-server by design.)
  - a new registry entry: the registry's documentation test passes
    (the four parts).
- **Wave gate (the full quality command):** `make lint test`, then
  `make generate` and `git diff --exit-code`, the golden replays in
  check mode, `doc-ids lint spec`, the first-server validation diff
  above; from wave 5, `make e2e` (every spec,
  Chromium and Firefox), the lockfile check and the bundle size
  against the previous wave; M1 at every wave; the measurements this
  plan assigns to the wave; then the documentalist sync, after the
  tests. Never the whole-game checks.
- **The sweep** is the whole-game check (`make whole-game`, which runs
  `make golden` and the image check): at the release gate only.
- **Intent under this plan:** the STABLE business atoms that need a
  revision for v0.3 wait for the owner's end review of v0.2 (v0.2's
  G11; 24 at this plan's writing); each has a DRAFT rule carrying v0.3's
  behaviour. **A chunk linked to one preflights as
  PROCEED-WITH-SIGNOFF-PENDING, and its code shows as drift against the
  STABLE atom at the wave sync: expected, recorded in the wave log, not
  a defect.** The revisions apply once the owner has reviewed v0.2;
  nothing in this run waits on them.
- **Performance figures** on the reference machine (`armenelos`), with
  the processor and versions recorded; a virtual machine's or CI's
  figure never gates.
- **Design tokens and components:** every interface chunk builds with
  the `ui_common.css` blocks its design pieces name, the v0.3 blocks
  marked in its comments, never with values of its own.
- **Design changes during the build** go to ux-writer on the wave
  branch (a design gate for the chunk waiting on it).
- **Game master and playtester** (chunk 23): the chunk owner starts the
  `game-master` agent with each brief and the `bin/playtest` launcher
  (built by `make build`) for each playtest; it never writes a
  scenario or plays one itself.

## Measurements and hand checks

| Measurement or check | Who runs it | Records |
|---|---|---|
| M1. `first-server`: a tick's mean (≤ 2 µs, ceiling 10 µs) and a six-week idle run (≤ 10 s), `archgm bench` | every wave gate | figures, machine |
| M2. The v0.3 reference scenario: a tick's mean (≤ 5 µs, ceiling 20 µs), an eight-week idle run (≤ 30 s), its full validation (≤ 3 min, runs in parallel) | chunk 21, at wave 6's gate; again at the release gate | figures, machine |
| M3. The UI's bundle size, compressed, against v0.2's 1 MiB | every wave gate from wave 5 | bytes |
| M4. A live stream followed at x10,000 for 5 minutes on the reference scenario with the game screen open: no frame backlog, the subscriber never dropped | chunk 19, at wave 5's gate | figures, machine, browser |
| H1. A keyboard-only pass of v0.3's new screens and states (the offers tab and its confirmations, accounts, the next 30 days) | the release gate's driver | pass or fail per screen |
| H2. The projected check of v0.3's figures (owner) | owner, after this run | recorded as not done |

## Chunks

### Chunk 1 — The state encoded only when present

Status: merged (w1, 5ca7985)
Record: `optionalSections` in `internal/sim/encode.go` (a section: name, presence from the checked scenario, encode, decode; appended at the end); absent sections encode as before (same bytes, hash, checkpoints); snapshot round-trip tested.
Wave: 1
Depends on: G1, G2, G5
Architecture capture: W1-a: how the state encoding marks an optional
section present (a section written only for a scenario that has it,
nothing written otherwise, so a v0.1-shaped state hashes as before),
and how a later chunk registers its section. Atom:
`specification_state_optional_sections`.

- Goal: the encoding mechanism every v0.3 chunk uses to add state
  without moving v0.1's and v0.2's checkpoints.
- Scope: in: the presence mechanism in the encoder, the decoder and
  snapshots; one test section proving that a state with no v0.3
  section encodes byte for byte as before. Out: any v0.3 state itself;
  the engine's version (0.3.0 at the release gate, spec D228).
- Files: `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/state.go`, `internal/session/snapshot.go`; tests beside
  them.
- Spec sections: [5](master-spec.md#5-what-v03-builds-on-and-what-stays-identical);
  items 2, 3.
- Atoms: `rule_state_encoded_only_when_present`, `rule_golden_replays`,
  `req_deterministic_simulation`, `rule_old_scenarios_play_unchanged`.
- Revisions: `specification_state_encoding` (STABLE) gains the optional
  sections once v0.2's G11 allows (expected drift until then).
- Done when: the golden replays pass in check mode; a state with every
  section absent encodes to the same bytes as on `main`; a snapshot
  with an optional section round-trips.
- Verification: chunk checks.

### Chunk 2 — Call classes in the flow

Status: merged (w1, 1a1632a)
Record: `flow.Input` is boxes (one FIFO queue each) and journeys of classes `{Box, CPU, Calls}`; `Run` returns one v0.1-shaped `Output` per journey; a single class takes its own `D_c` (bit-for-bit reduction tested, seeded); `flowPhase` builds one class per step of the single journey.
Wave: 1
Depends on: G1, G5
Architecture capture: W1-a, atom `specification_flow_call_single_class`:
`flowPhase`'s call through the call-class input, with its one class
(the flow's multi-segment interface stays chunk 4's capture, W2-a).

- Goal: each box serves several call classes as one FIFO queue at
  their mean service time, reducing bit for bit to v0.1's arithmetic
  when a box carries one class.
- Scope: in: the multi-class equations of MS §6.3 in `internal/flow`
  (per box `Λ_b`, `D̄_b`, the shared wait, per-class `R_c`, admitted
  rates, memory), the single-class path taking `D_c` itself, the
  unweighted mean when nothing arrives; the sim's call through the new
  input with its one class. Out: building several segments' classes
  (chunk 4).
- Files: `internal/flow/flow.go`, `internal/flow/integrals.go`,
  `internal/flow/erlang.go`, `internal/sim/tick.go` (`flowPhase`'s
  call); `internal/flow/flow_test.go`.
- Spec sections: [6.3](master-spec.md#63-several-call-classes-at-one-box);
  items 3, 4.
- Atoms: `rule_one_queue_per_box`, `rule_flow_reduces_to_single_class`,
  `req_flow_model`.
- Revisions: `req_flow_model` and `api_flow_step` (STABLE) gain
  several call classes once v0.2's G11 allows (expected drift until
  then).
- Done when: a test drives one class through the new path and through
  v0.1's expressions and compares every output bit for bit, at
  saturation, with a box down and with no arrivals; a two-class test
  shows a heavy class raising a cheap class's response time; the
  golden replays pass in check mode.
- Verification: chunk checks; the reduction test is this chunk's
  point.

### Chunk 3 — The daily batch, anniversary billing, payroll and the ledger's kinds

Status: merged (w1, 7126224 3a; ad19d8d 3b)
Record: the daily batch per W1-b (only with day-level cash; the 1st's billing inside it; `bookOutside` checked at once, for chunks 8, 9, 12); payroll on the last working day; ledger kinds `invoice_payment`, `refund`, `offer_payment`; anniversary groups in `internal/ledger/groups.go` (31 and 366 entries; yearly start spread per spec D234); one billing notice shape (v0.1's names, `invoice_payments` only with day-level cash).
Wave: 1
Depends on: G1, G5, chunks 1 and 2 (in-wave, W1-a)
Architecture capture: W1-b: the daily batch as a queue entry of the
billing class, encoded only when the scenario has day-level cash, its
order (renewals and invoices first, then v0.1's 1st, anniversaries,
invoice payments, last-working-day expenses), and cash checks after
every batch and every out-of-batch entry. Atom:
`specification_daily_batch_queue_entry`.

- Goal: cash moves on any day: anniversary billing (monthly and yearly,
  groups by billing day), payroll on the last working day, the new
  ledger kinds, and cash checks wherever cash moves.
- Scope: in: the daily batch (the start instant belonging to before the
  game), `anniversary` with its fixed-array groups, the start spread
  and the leaving rule, a recurring expense's `due`, the ledger kinds
  `invoice_payment`, `refund`, `offer_payment` (registered; booked by
  chunks 8, 9, 12), out-of-batch booking with its cash check, MRR for
  yearly plans, the `billing` notice's parts (MS §11.1 item 6), the
  objectives' and bankruptcy checks after any batch. Out: invoices
  (chunk 8), refunds' requests (chunk 9), offers' payments (chunk 12),
  the view's receivables and upcoming (chunks 8, 15).
- Files: `internal/ledger/billing.go`, `internal/ledger/ledger.go`,
  `internal/ledger/journal.go`, `internal/ledger/cash.go`,
  `internal/ledger/groups.go` (new), `internal/content/anniversary.go`
  (new), `internal/content/monthly_calendar.go`,
  `internal/content/ledger_entry_kinds.go`,
  `internal/content/register.go`, `internal/sim/queue.go`,
  `internal/sim/tick.go` (`bill`, `tickCash`), `internal/sim/result.go`
  (`checks` after any batch), `internal/sim/notices.go`,
  `internal/scenario/types.go`, `internal/scenario/semantics.go`;
  tests and invalid fixtures.
- Spec sections: [9.1](master-spec.md#91-the-daily-batch),
  [9.2](master-spec.md#92-billing-model-anniversary-self-serve),
  [9.4](master-spec.md#94-expense-schedules-payroll),
  [9.5](master-spec.md#95-ledger-entry-kinds-added); items 1, 3.
- Atoms: `rule_daily_batch`, `rule_anniversary_billing`,
  `rule_payroll_last_working_day`, `rule_new_ledger_entry_kinds`,
  `rule_cash_checks_on_any_day`, `req_cash_at_realistic_times`,
  `req_economy`.
- Revisions: `req_economy`, `rule_customers_pay_in_advance`,
  `rule_tick_processing_order`, `module_ledger` and `entity_ledger_entry`
  (STABLE) gain day-level cash once v0.2's G11 allows (expected drift
  until then).
- Done when: a v0.1-shaped scenario books the same entries at the same
  ticks (golden replays); tests cover a sign-up paying at the next
  batch, the 31st in a 30-day month, a yearly plan's renewal and its
  29 February, the largest-group leaving rule, payroll on a month whose
  last day is a Sunday, bankruptcy between two 1sts, and nothing booked
  at the start instant.
- Verification: chunk checks.
- Split rule: 3a the batch, the expense schedule, the ledger kinds and
  the cash checks; 3b `anniversary` and its groups.

### Chunk 4 — Several segments and journeys

Status: merged (w2, 990da89)
Record: 4a fcbee20 (format, `journey_mix`, topology, limits), 4b 9531ec6 (segments, the pipeline `segmentPipeline` in `internal/sim/segments.go`, `func(g *Game, s *segment, t int64, in customers.MinuteInputs)`, integrals, observables marked not streamed); `JourneyModel.Journeys(p) []Journey`; inactive segments hold 0 customers, out of billing, flow and the player state (optional section `segments_active`).
Wave: 2
Depends on: chunks 1, 2
Architecture capture: W2-a: the per-segment minute pipeline (its order,
MS §7, and its hook table in `internal/sim/segments.go`, a stub per
hook for chunks 6, 7, 9, 10), the call-class input built from every
active segment's journeys and a push's visitors, the minute integrals
per segment (and per push), the omniscient observables' names, the
`active` flag. Five stages per segment, segment by segment (spec
D235): satisfaction (chunk 6's hook; chunk 7's `R_term` accumulates
here), signals (chunk 9), churn (chunk 6; nothing for `contract`),
acquisition (chunk 6), conversion (chunk 10). Atoms:
`specification_segment_minute_pipeline`,
`specification_flow_call_classes_from_journeys`,
`specification_segment_minute_integrals`,
`specification_added_observable_names`.

- Goal: up to 8 segments, each with up to 6 weighted journeys, on one
  server and one database, each segment feeling its own minute.
- Scope: in: lifting the one-segment limit in the sim and the loader;
  the `journey_mix` model; the v0.3 topology rule and limits; `active:
  false` segments (no classes, no `n_b` share, absent from the player
  view); per-segment `E_s`, `XE_s`, `Asum_s`; the pipeline's hook
  table with stubs; per-journey omniscient observables, `journey.*`
  kept for one segment with one journey; `<segment>.mrr` as a business
  observable with history, in the simulation only (the stream gains it
  in chunk 15, spec D229); the new traits `renewal` and `signals` on
  the kinds, `signals: none` the `self_serve` default; the validator's
  times printed in each segment's local time. Out: the models that
  fill the hooks (chunks 6, 7, 9, 10).
- Files: `internal/sim/state.go` (`buildSegments`, `buildPath`),
  `internal/sim/tick.go` (`flowPhase`, `minutePhase`),
  `internal/sim/segments.go` (new), `internal/sim/observables.go` (the
  not-yet-streamed mark), `internal/stream/frames.go` (its skip),
  `internal/customers/segment.go`, `internal/registry/engine.go`,
  `internal/registry/registry.go`, `internal/content/journey_mix.go`
  (new), `internal/content/request_response.go`,
  `internal/content/self_serve.go`, `internal/content/register.go`,
  `internal/scenario/types.go`, `internal/scenario/semantics.go`
  (`topology()`), `internal/validate/report.go`; tests and invalid
  fixtures.
- Spec sections: [6.1](master-spec.md#61-the-topology-rule-v03),
  [6.2](master-spec.md#62-journeys-model-journey_mix),
  [6.4](master-spec.md#64-what-a-segment-felt-in-a-minute),
  [15.2](master-spec.md#152-limits-input); items 1, 3.
- Atoms: `rule_topology_several_segments`, `rule_journey_mix_model`,
  `rule_segment_feels_weighted_journeys`, `rule_inactive_segment`,
  `rule_segment_minute_order`, `rule_traits_renewal_and_signals`,
  `rule_scenario_size_limits`, `req_segments_and_journeys`,
  `rule_segment_traits_are_models`, `rule_omniscient_customer_observables`,
  `rule_business_observables_history`.
- Revisions: STABLE architecture `module_simulation`,
  `module_customer_segment`, `entity_customer_minute_inputs`,
  `specification_observable_names`; expected business drift
  `rule_supported_topology`, `rule_segment_traits_are_models`,
  `req_customer_model`, `rule_slow_layers_read_minute_integrals`,
  `req_scenario_structure` (until v0.2's G11, Workflow deltas).
- Done when: a two-segment, three-journey fixture validates and runs;
  segments in different UTC offsets feel a crash at different local
  hours; the golden replays pass in check mode and their streams are
  unchanged (no observable added to `hello` or frames before chunk
  15); every new stage-3 rule has its invalid fixture.
- Verification: chunk checks.
- Split rule: 4a the format, `journey_mix`, the topology rule and the
  limits; 4b the sim's segments, pipeline, integrals and observables.

### Chunk 5 — Event targets, background and conditional timings

Status: merged (w2, 09ebf95)
Record: 5a 0f879da (event kinds declare `Target()` and `Expects()`; `Fire(g, target int, p)`; `EventTiming.Ticks`; stage-3 codes `target_required`, `target_refused`, `expect_not_for_kind`; `background` per W2-b, section `background_occurrences`), 5b 6bb0c33 (`when` judged at each minute's end via the alert conditions' checker, section `conditional_events`; warning `conditional_event_not_fired`).
Wave: 2
Depends on: chunk 4 (in-wave, W2-a)
Architecture capture: W2-b: an event kind's target kind (box, segment,
none) and allowed `expect` values; background occurrences drawn at load
(stream `background:<id>`); a conditional's evaluation at the minute's
end on omniscient observables and its queue entry. Atoms:
`specification_event_target_kind`,
`specification_background_occurrences`,
`specification_conditional_event_state`.

- Goal: events whose target and `expect` depend on their kind, and the
  two new timings.
- Scope: in: `target` required or refused by kind, `expect` by kind;
  `background` (gaps with `math.Log`, `from`, `to`, `max`, the
  1,000-occurrence cap) and `when` (condition, `for`, `delay`, fires
  once, its state encoded when present); the validator's stage 5 for
  them (a background event fires at least once; a conditional that
  never fires in the idle run is a warning). Out: the new kinds
  (chunks 10, 12).
- Files: `internal/content/timings.go`, `internal/content/crash.go`,
  `internal/registry/engine.go`, `internal/scenario/types.go`,
  `internal/scenario/semantics.go`, `internal/sim/state.go`
  (`buildEvents`), `internal/sim/queue.go`,
  `internal/sim/conditions.go`, `internal/sim/encode.go`,
  `internal/sim/decode.go`,
  `internal/validate/validate.go`, `internal/validate/warnings.go`;
  tests and invalid fixtures.
- Spec sections: [8](master-spec.md#8-offers-marketing-pushes-event-timings),
  [8.3](master-spec.md#83-timings-background-and-conditional); item 1.
- Atoms: `rule_event_target_and_expect_by_kind`,
  `rule_background_timing`, `rule_conditional_timing`,
  `rule_seeded_random_streams`, `rule_validator_events_fire_by_timing`,
  `rule_validator_customer_warnings`.
- Revisions: STABLE architecture `api_registry_entry_interfaces` (the
  `EventTiming` change, a timing yielding a list of ticks at load, and
  the `Fire` signature) and `specification_state_encoding` (two
  optional sections, `background_occurrences` and
  `conditional_events`); expected business drift
  `rule_seeded_random_streams`, `rule_event_declares_felt_or_unnoticed`,
  `rule_event_timing_fixed_or_windowed`, `rule_validator_warnings`,
  `rule_tick_processing_order` (until v0.2's G11).
- Done when: fixed vectors pin a background schedule; adding a second
  background event leaves the first's draws unchanged; a conditional on
  `bakeries.customers` fires once at the expected minute plus its delay;
  crash scenarios validate as before.
- Verification: chunk checks.
- Split rule: 5a event targets, `expect` by kind and `background`;
  5b `when` and its stage-5 warning.

### Chunk 6 — Remembered satisfaction, its churn, Bass acquisition and reputation

Status: merged (w2, 947afee)
Record: 6a d8fe165 (`peak_end`, `remembered_hazard`, warning `peak_end_with_simplest_models`; R recomputed, not encoded; section `segments_memories`), 6b 8e37c74 (`bass`, the company's reputation: section `reputation` present only with a signals model; recovers at the customer layer's start; chunk 9 damages it via `g.reputation.Spike()`); §7.1's table v0.3 column exact.
Wave: 2
Depends on: chunk 4 (in-wave, W2-a)
Architecture capture: none beyond W2-a (the hooks it fills).

- Goal: `peak_end`, `remembered_hazard`, `bass` and the company's
  reputation, filling chunk 4's satisfaction, churn and acquisition
  hooks.
- Scope: in: the worst episode, grievances and incidents, `R`, the
  defaults of MS §7.1; `remembered_hazard` on `R`; v0.1's models still
  reading `S`, with the validator's warning for `peak_end` paired only
  with them; `bass` with lost prospects as customers not won;
  reputation's stock, its recovery and its damage hook (chunk 9 calls
  it); `customers.reputation`; the omniscient observables
  `<segment>.remembered`, `.worst`, `.grievances`, `reputation`, in the
  simulation only (the stream gains them in chunk 15, spec D229). Out:
  signals (chunk 9), renewal (chunk 7).
- Files: `internal/customers/satisfaction.go`,
  `internal/customers/churn.go`, `internal/customers/acquisition.go`,
  `internal/customers/reputation.go` (new),
  `internal/content/peak_end.go` (new),
  `internal/content/remembered_hazard.go` (new),
  `internal/content/bass.go` (new), `internal/content/register.go`,
  `internal/sim/segments.go` (its hooks), `internal/sim/observables.go`,
  `internal/scenario/types.go`, `internal/validate/warnings.go`; tests.
- Spec sections: [7.1](master-spec.md#71-satisfaction-model-peak_end),
  [7.2](master-spec.md#72-churn-model-remembered_hazard),
  [7.4](master-spec.md#74-acquisition-model-bass); items 1, 3.
- Atoms: `rule_remembered_satisfaction`, `rule_worst_episode_remembered`,
  `rule_grievance_per_incident`, `rule_remembered_hazard_churn`,
  `rule_bass_acquisition`, `rule_reputation`, `req_full_customer_model`,
  `rule_omniscient_customer_observables`,
  `rule_validator_customer_warnings`.
- Revisions: `req_customer_model` and `rule_validator_warnings`
  (business) and `module_customer_segment` (architecture), STABLE,
  expected drift until v0.2's G11.
- Done when: a test reproduces MS §7.1's calibration table's v0.3
  column on its scenario shape (within one customer); `asymmetric_stock`
  scenarios are unchanged; Bass's fixed vectors pass; the golden
  streams are unchanged.
- Verification: chunk checks.
- Split rule: 6a `peak_end` and `remembered_hazard` with their
  warning; 6b `bass` and reputation.

### Chunk 7 — Contract segments and renewals

Status: merged (w3, ad89a73)
Record: 7a 13fb9de (the `contract` kind, accounts, `logistic_renewal`, users as traffic, R_term, section `contract_accounts`), 7b ee1d6e5 (the contract step before the batch, the draw, outcomes and causes, notices, outlook, pending/in_term; `AccountOutcomes()`); contract users as the signal population.
Wave: 3
Depends on: chunks 4, 6
Architecture capture: W3-a: an account's state (users, value, term,
`R_term`'s accumulator, its stream's draw count), the renewal's queue
entry before the day's batch, its notices and the outlook kept per
account. Atoms: `specification_contract_account_state`,
`specification_contract_renewal_step`.

- Goal: the `contract` kind: accounts with users, deciding only at
  renewal by `logistic_renewal`, with the account manager's outlook.
- Scope: in: the kind and its traits and defaults; accounts' fields and
  limits; users as traffic; customers as accounts and MRR; `R_term`
  over minutes with exposure; the renewal draw on
  `renewal:<segment>:<account>`, renewed and lost (with the lost
  cause), pending at or after `end`; notices `renewal_upcoming`,
  `account_renewed`, `account_lost` with their fields; each account's
  `outlook`; a lost account kept in the state to the end, with its
  status, instant and cause (spec D233). Out: invoices (chunk 8); `account_renews` (chunk 11);
  accounts added by offers (chunk 12b).
- Files: `internal/content/contract.go` (new),
  `internal/content/logistic_renewal.go` (new),
  `internal/customers/contract.go` (new), `internal/sim/accounts.go`
  (new), `internal/sim/segments.go` (its hook), `internal/sim/queue.go`,
  `internal/sim/notices.go`, `internal/content/notice_kinds.go`,
  `internal/content/register.go`, `internal/sim/encode.go`,
  `internal/sim/state.go`, `internal/sim/tick.go` (users as arrivals),
  `internal/scenario/types.go`, `internal/scenario/semantics.go`; tests
  and invalid fixtures.
- Spec sections: [7.3](master-spec.md#73-segment-kind-contract); items
  1, 3.
- Atoms: `req_contract_segments`, `rule_traits_renewal_and_signals`,
  `rule_renewal_by_draw`,
  `rule_renewal_outcome`, `rule_renewal_outlook`,
  `rule_renewal_after_end_pending`.
- Revisions: expected drift until v0.2's G11 on `api_registry_entry_interfaces`,
  `entity_scenario`, `module_customer_segment`, `module_simulation`
  (architecture) and `rule_tick_processing_order` (business, not on
  the contract's surface).
- Done when: fixed vectors pin a renewal's draw; an account served well
  renews and one served badly does not, on fixed seeds; the outlook
  notice comes `notice_ahead` before; a renewal at `end` is pending.
- Verification: chunk checks.
- Split rule: 7a the kind, accounts, users as traffic and `R_term`;
  7b the renewal's draw, its outcome, notices and outlook.

### Chunk 8 — Contract invoices, receivables and the next 30 days

Status: merged (w3, c4c2648)
Record: 91e5d75 (term invoices and their schedule, the open list paid by the batch between anniversary revenue and payroll, receivables at start, `Game.Upcoming()` and `Game.Receivables()` for chunk 15, `contract_invoice` as contract's billing model; section `contract_invoices`).
Wave: 3
Depends on: chunks 3, 7 (in-wave, W3-a)
Architecture capture: W3-a, atom `specification_contract_invoices_state`
(invoices and receivables in the state).

- Goal: accounts are invoiced per period and pay at net N; receivables
  and the upcoming 30 days exist in the state for the view.
- Scope: in: `contract_invoice` (the term's total, `ceil` periods, the
  remainder, payment at the first batch at or after terms), receivables
  at `start`, invoices kept after an account leaves; the upcoming rows'
  computation (dated, kind, subject, label, signed amount, estimate)
  as a function of the state, not stored. Out: their JSON (chunk 15).
- Files: `internal/content/contract_invoice.go` (new),
  `internal/ledger/invoices.go` (new), `internal/ledger/upcoming.go`
  (new), `internal/ledger/billing.go`, `internal/sim/accounts.go`,
  `internal/sim/encode.go`, `internal/sim/queue.go`; tests.
- Spec sections: [9.3](master-spec.md#93-billing-model-contract_invoice),
  [9.6](master-spec.md#96-cash-timing-in-the-player-view); item 1.
- Atoms: `rule_contract_invoicing`, `rule_cash_timing_in_view`.
- Revisions: `module_ledger` (STABLE architecture), expected drift
  until v0.2's G11.
- Done when: a 14-month annual term gives invoices of 12 and 2 months;
  a net-0 renewal invoice is paid the same day; a net-60 quarterly
  account's first payment lands 60 days after its term starts; the
  upcoming rows match a hand-worked fixture.
- Verification: chunk checks.

### Chunk 9 — Signals and refunds

Status: merged (w3, 463da23)
Record: 9a 5426c8a (delay lines, tickets, social, spikes, reputation damage, refunds; `DelayedSignalsModel`; signals' optional section), 9b e3c48d0 (refunds, alert and run conditions on `<segment>.tickets`, `social`, `<segment>.mrr`). Open: contract's per-kind defaults and the `refund_share` refusal (S1, ruled separately); contract users as the signal population (chunk 7's merge).
Wave: 3
Depends on: chunks 3, 4, 6
Architecture capture: W3-b: the signals' delay lines and accumulators
in the state (encoded when present), the observables `<segment>.tickets`
and `social` as business observables with history. Atoms:
`specification_signal_delay_lines`, `specification_signal_observables`.

- Goal: support tickets, social mentions and spikes, and refund
  requests, each delayed, as business figures alert rules may watch.
- Scope: in: `delayed_signals` and `none`; delay lines; the
  observables and their history; notices `support_tickets`,
  `social_spike` (the company-wide baseline), `refund_requested` with
  their fields; reputation's damage; refunds booked out of batch
  (self-serve only; a yearly plan's twelfth); alert rules and `run`
  conditions accepting `<segment>.tickets`, `social` and chunk 4's
  `<segment>.mrr` (spec D230); the observables in the simulation only
  (the stream gains them in chunk 15, spec D229). Out: the UI
  (chunk 19).
- Files: `internal/customers/signals.go` (new),
  `internal/content/delayed_signals.go` (new),
  `internal/content/no_signals.go`, `internal/content/register.go`,
  `internal/sim/segments.go` (its hook), `internal/sim/observables.go`,
  `internal/sim/notices.go`, `internal/content/notice_kinds.go`,
  `internal/sim/conditions.go`, `internal/session/conditions.go`,
  `internal/sim/encode.go`, `internal/sim/tick.go`,
  `internal/customers/reputation.go`;
  tests and invalid fixtures.
- Spec sections: [7.5](master-spec.md#75-signals-without-monitoring-model-delayed_signals);
  item 1.
- Atoms: `req_signals_without_monitoring`, `rule_signal_delays_fixed`,
  `rule_signals_are_business_observables`, `rule_social_spike`,
  `rule_support_tickets_notice`, `rule_refund_requests`,
  `rule_alert_conditions_on_signals`.
- Revisions: expected drift until v0.2's G11 on
  `rule_alert_condition_forms` (STABLE business, on the contract's
  surface: the alert condition forms), `specification_alert_conditions`,
  `specification_author_stop_conditions`,
  `specification_observable_names`, `api_registry_entry_interfaces`
  (architecture).
- Done when: a crash at 11:00 with `ticket_delay` 30m gives the first
  tickets at 11:30 (fixture); an alert rule on `<segment>.tickets > 0`
  fires, and one on `<segment>.mrr` below an amount; a spike costs
  reputation; a v0.1-shaped scenario emits none; the golden streams are
  unchanged.
- Verification: chunk checks.
- Split rule: 9a delay lines, tickets, social and spikes with
  reputation's damage; 9b refunds and the alert conditions.
- Follow-up 9c, on the wave branch after chunk 7 merges (chunk 7
  creates the `contract` kind): a segment kind's defaults for a trait
  model's parameters (spec D239: on the kind's registry entry, applied
  at load before range checks, in the catalogue, written resolved in
  the canonical form); `contract`'s `delayed_signals` defaults; stage 3
  refusing `refund_share > 0` on a contract segment. Files:
  `internal/registry/registry.go`, `internal/registry/engine.go`,
  `internal/scenario/semantics.go`, `internal/content/contract.go`,
  `internal/content/delayed_signals.go`; tests and an invalid fixture.

### Chunk 10 — Marketing pushes

Status: merged (w3, 1906ef8)
Record: 630e57b (`marketing_push` kind, `registry.Push`/`PushKind`, `StartPush` for chunk 12b, push journeys in the flow, conversion stage with source `push`, announcements, section `marketing_pushes` with a one-byte origin kind; `SegmentResult.WonPush`; five stage-3 codes).
Wave: 3
Depends on: chunks 4, 5
Architecture capture: W3-d, atom `specification_marketing_push_state`
(a push's state and visitors), beside W2-a (visitors' classes and
integrals) and W2-b (a segment target).

- Goal: the `marketing_push` event kind: visitors who load the service
  and convert by the Apdex they meet.
- Scope: in: the kind and its parameters; visitors as call classes at
  full activity; `E_p`, `XE_p` and conversion per minute into the
  segment (anniversary sign-ups paying at the next batch); not-won
  prospects; `customers_won`'s `source`; the announce notices; the
  refusal of a `contract` target. Out: a push started by an offer
  (chunk 12b uses this chunk's entry point).
- Files: `internal/content/marketing_push.go` (new),
  `internal/sim/push.go` (new), `internal/sim/segments.go` (its hook),
  `internal/sim/notices.go`, `internal/content/notice_kinds.go`,
  `internal/content/register.go`, `internal/sim/tick.go`,
  `internal/sim/encode.go`, `internal/sim/queue.go`,
  `internal/sim/result.go`, `internal/scenario/semantics.go`;
  tests and invalid fixtures.
- Spec sections: [8.2](master-spec.md#82-marketing-pushes-event-kind-marketing_push),
  [6.4](master-spec.md#64-what-a-segment-felt-in-a-minute); item 1.
- Atoms: `req_marketing_pushes`, `rule_push_announcement`,
  `rule_push_conversion_by_service_quality`,
  `rule_push_visitors_are_not_customers`.
- Revisions: `rule_customers_not_won_tracked` (STABLE business, not on
  the contract's surface) and `module_simulation` (architecture),
  expected drift until v0.2's G11.
- Done when: a push on a server sized for normal days converts less
  than the same push on a bigger size (fixture); visitors leave the
  segment's satisfaction untouched; a `none` push emits no notice.
- Verification: chunk checks.

### Chunk 11 — Objectives over a period, and three new kinds

Status: merged (w3, deb2d0d)
Record: 11a 4eab3e5 (`on`/`during` in the objective's params, registry type `period`, `Modes`/`Holds` and `ObjectiveCounter`; codes `on_with_during`, `mode_not_for_kind`, `renewal_outside_game`), 11b 01016eb (`mrr_at_least`, `customers_lost_at_most` with its period-start count section, `account_renews`). Not built: the player view stating each objective's mode (`rule_objective_on_or_during`).
Wave: 3
Depends on: chunks 3, 7 (in-wave, W3-a)
Architecture capture: W3-c: an objective's mode (`on`, `during`, or
judged at the whole game or the renewal) and its judging points (every
minute's end and every cash batch in the period). Atom:
`specification_objective_mode`.

- Goal: every objective judged at an instant or over a period; the
  kinds `mrr_at_least`, `customers_lost_at_most`, `account_renews`.
- Scope: in: `on` and `during` with each kind's default; the judging
  cadence; `customer_count`'s `segment`; the three kinds (a lost
  renewal's cause; `account_renews` refusing a period, its renewal in
  `[start, end)`); objectives added later taking the next index
  (chunk 12b adds them). Out: the result's per-segment fields
  (chunk 15).
- Files: `internal/content/customer_count.go`,
  `internal/content/keep_cash_above.go`, `internal/content/survive.go`,
  `internal/content/mrr_at_least.go` (new),
  `internal/content/customers_lost_at_most.go` (new),
  `internal/content/account_renews.go` (new),
  `internal/registry/engine.go` (`Objective`), `internal/sim/result.go`,
  `internal/sim/encode.go`, `internal/ledger/billing.go`,
  `internal/scenario/types.go`, `internal/scenario/semantics.go`;
  tests and invalid fixtures.
- Spec sections: [10](master-spec.md#10-objectives); items 1, 3.
- Atoms: `rule_objective_on_or_during`, `rule_objective_mrr_at_least`,
  `rule_objective_customers_lost_at_most`,
  `rule_objective_account_renews`,
  `rule_objective_customer_count_per_segment`,
  `rule_objective_customer_count`, `req_winning_and_losing`.
- Revisions: `rule_objective_customer_count` (STABLE) gains the
  optional segment and the modes once v0.2's G11 allows (expected drift
  until then); likewise `rule_objective_keep_cash_above`,
  `rule_objective_survive` (both on the contract's surface),
  `rule_objective_status`, `req_winning_and_losing` (business, not on
  it), `api_registry_entry_interfaces`, `entity_scenario`
  (architecture).
- Done when: v0.1's three objectives judge as before (golden replays);
  a `during` customer count fails at the first minute below; a
  `customers_lost_at_most` with `on` counts from `start`; `survive`
  and `account_renews` with `on` or `during` are refused (invalid
  fixtures, spec D230).
- Verification: chunk checks.
- Split rule: 11a `on`, `during` and the judging cadence on v0.1's
  three kinds; 11b the three new kinds.

### Chunk 12 — Offers

Status: merged (w4, eda0107)
Record: 12a d8c7b76 (lifecycle, answers, listing, availability as state, `StopOffer`, `Options.Accept`, section `offers`), 12b 5711341 + 4dbb2d0 (the effects registry and eight effects, section `availability`, offer payments, added expenses and objectives, pushes from offers, activation, `add_account`, the consistency pass with the issued-invoice check, history over activation, `NextCashCheck()`; `SegmentResult.WonOffer`). Three owners (context).
Wave: 4
Depends on: chunks 5, 7, 8, 10, 11
Architecture capture: W4-a: an offer's state (id, `<id>:<n>`, status,
instants, effects), the actions `accept_offer` and `decline_offer` and
the listing's `target_kind`, availability as state (encoded when
present), the speed reason and wait reason `offer` and `alert` over
`offer` on one tick, the offer-effects registry's interface, the accept
run's entry point for chunk 14. Atoms: `specification_offer_state`,
`specification_offer_answer_actions`, `specification_availability_state`,
`specification_offer_effects_registry`,
`specification_offer_speed_wait_and_strides`,
`specification_accept_run_entry_point`; W4-c (12b):
`specification_segment_activation`.

- Goal: the `opportunity` event kind, its answers, its lapse, its
  effects, and the drop to x1.
- Scope: in (12a): the kind; opening, the notices with their fields,
  deadline and lapse; the two actions on open offers, `already_pending`
  per offer, `action_unavailable` on a closed one; `target_kind` in the
  listing; availability as changing state; the drop to x1 once, the
  `speed` reason and the wait's reason, `alert` winning on one tick.
  In (12b): the offer-effects registry and its eight effects (MS §8.1),
  each with its English `text`; `add_account` only on an active
  segment or one an earlier effect activates; offsets `"+30d"` in an
  added objective; `segment_activated` and the activation path (W4-c,
  atom `specification_segment_activation`: customers set to
  `initial_customers` billing as start customers, contract accounts
  starting at the next 00:00 UTC, `g.layoutFlow()` again, the session's
  history list covering the segment's observables, no data while
  inactive, spec D238); stage-3 references of effects, and the refusal
  of `add_account` in a `background` offer (spec D238); the decoder's
  issued-invoice count check extended to activated segments' accounts
  and accounts added by offers (chunk 8's check, spec D244).
  Out: the view's JSON of offers (chunk 15), the validator's accept run
  (chunk 14), the UI (chunk 17).
- Files: 12a: `internal/content/opportunity.go` (new),
  `internal/content/accept_offer.go` (new),
  `internal/content/decline_offer.go` (new), `internal/sim/offers.go` (new), `internal/avail/avail.go`,
  `internal/session/act.go`, `internal/sim/alerts.go`,
  `internal/live/wait.go`, `internal/live/observer.go`,
  `internal/live/livelog.go`, `internal/sim/encode.go`,
  `internal/sim/decode.go`, `internal/sim/state.go`,
  `internal/sim/tick.go`, `internal/sim/notices.go`,
  `internal/session/conditions.go`, `internal/session/observe.go`,
  `internal/cli/author_run.go` (money strides ending after an offer's
  payment); 12b: `internal/sim/push.go`, `internal/sim/accounts.go`,
  `internal/sim/segments.go`,
  `internal/registry/registry.go`, `internal/registry/engine.go`,
  `internal/content/effects.go` (new), `internal/sim/offers.go`,
  `internal/session/history.go`,
  `internal/scenario/types.go`, `internal/scenario/semantics.go`;
  tests and invalid fixtures.
- Spec sections: [8.1](master-spec.md#81-offers-event-kind-opportunity),
  [11](master-spec.md#11-the-player-view-availability-and-the-api);
  items 1, 6.
- Atoms: `req_offers`, `req_offer_effects`, `rule_offer_answer_actions`,
  `rule_offer_accept_decline_lapse`, `rule_offer_requirements_are_words`,
  `rule_offer_drops_speed_to_x1`, `rule_offer_wakes_the_wait`,
  `rule_availability_widened_by_offers`, `rule_listing_target_kind`,
  `rule_objectives_added_by_offers`, `rule_availability_three_layers`,
  `req_blocking_wait`.
- Revisions: `rule_availability_three_layers` and `req_blocking_wait`
  (STABLE) gain changing availability and the `offer` reason once
  v0.2's G11 allows (expected drift until then); likewise
  `rule_one_action_per_box_or_rule_per_tick` (STABLE business, on the
  contract's surface), `entity_actions_listing`, `module_availability`
  (STABLE architecture), `specification_marketing_push_state` (REVIEW:
  a push's offer origin).
- Done when: an offer opens, drops x1 once, is accepted at the next
  tick and its effects apply in order; another lapses at its deadline;
  an answer to it is `action_unavailable`; a background offer's second
  occurrence is `<id>:2`; an unlocked size is offered by `resize`.
- Verification: chunk checks.
- Split rule: 12a the lifecycle, actions, listing, availability and
  speed; 12b the effects registry and its eight effects.

### Chunk 14 — The validator for v0.3

Status: merged (w4, bd5f31f)
Record: 0ec6f49 (felt/unnoticed on the whole customer state, accept runs, runs in parallel, per-segment report blocks, `accept`, `renewals`, five warnings, stage-3 `add_expense_in_background_offer`; `internal/sim/validator_reads.go`).
Wave: 4
Depends on: chunks 6, 7, 9, 10, 11, 12 (in-wave, W4-a)
Architecture capture: W4-a's `specification_accept_run_entry_point`
(the accept run's entry point).

- Goal: felt or unnoticed on each segment's whole customer state, an
  accept run per offer, the teaching warnings, parallel runs.
- Scope: in: MS §12 whole (stage 3's remaining cross-rules not already
  in the mechanic chunks, the whole-state comparison with `R`, `expect:
  offered` and accept runs, the new warnings, the per-segment report
  with renewals' draws and probabilities in the JSON, parallel runs);
  stage 3 refusing `add_expense` in an offer with a `background`
  timing (`add_expense_in_background_offer`, spec D248); the
  validation report's schema. Out: performance figures (chunk 21).
- Files: `internal/validate/ablation.go`, `internal/validate/validate.go`,
  `internal/validate/warnings.go`, `internal/validate/report.go`,
  `internal/validate/schema.go`, `internal/scenario/semantics.go`;
  tests and invalid fixtures under `testdata/scenarios/invalid/`, valid
  ones under `testdata/scenarios/valid/`.
- Spec sections: [12](master-spec.md#12-validator); items 3, 4, 5.
- Atoms: `rule_felt_on_whole_customer_state`, `rule_validator_accept_run`,
  `rule_validator_customer_warnings`, `rule_validator_runs_in_parallel`,
  `rule_validator_report_per_segment`,
  `rule_validator_references_for_offers_and_segments`,
  `rule_felt_or_unnoticed_by_ablation`, `rule_validator_warnings`,
  `rule_validator_report_contents`, `req_validator`.
- Revisions: `rule_felt_or_unnoticed_by_ablation`,
  `rule_validator_report_contents`, `req_validator` (STABLE business,
  all three on the contract's surface) and `entity_validation_report`
  (STABLE architecture) generalised once v0.2's G11 allows (expected
  drift until then).
- Done when: `first-server`'s report is unchanged; a fixture per new
  warning raises it; an offer whose accept run goes bankrupt is warned;
  the determinism stage passes with the runs in parallel, under the
  race detector off (v0.1's rule for the validator).
- Verification: chunk checks.
- Split rule: 14a stage 3's remaining cross-rules and felt or
  unnoticed on the whole customer state (the per-segment report with
  it); 14b accept runs and `expect: offered`, the new warnings,
  parallel runs and the report's schema.

### Chunk 15 — The view, the API and the CLI for v0.3

Status: merged (w4, e84abc9)
Record: 15a f4cff6e (state, listing and result documents and schemas: segments with accounts, offers with effects inline, receivables, upcoming, objective modes, omniscient additions), 15b 4f29b26 (notices' fields incl. the billing variant, observables in the stream as top-level frame keys, `hello` with every name, the CLI's state and result text); goldens' result.json and stream.ndjson re-recorded, saves byte-identical.
Wave: 4
Depends on: chunks 3, 6, 7, 8, 9, 10, 11, 12 (in-wave, W4-a)
Architecture capture: W4-b: the player view's and the result's v0.3
documents as MS §11.1 names them (the API's contract grows; `api`
stays 1). Atoms: `specification_v03_view_documents`,
`specification_v03_stream_additions`.

- Goal: every v0.3 figure reaches the player view, the stream, the
  journals, the result and the CLI with the names MS §11.1 fixes.
- Scope: in: MS §11.1 items 1–8 (the scenarios listing's segments and
  accounts; segments with their counters and price fields, contract
  accounts with their `status` (lost ones kept, spec D233), and the kept
  v0.1 names, customers not won left out of the state (result only,
  spec D230); offers with status and each effect's `text`; receivables
  and upcoming; objectives' explicit mode, `on`, `during` or `judged`
  with the defaults filled in, which chunk 11 left unbuilt (spec
  D243); notice fields; the result);
  the hidden list kept hidden; the omniscient additions; every
  observable added since chunk 4 entering the stream (`hello`'s list
  and frames: `<segment>.tickets`, `social`, `<segment>.mrr`, the
  omniscient ones), spec D229; the CLI acting on an
  offer and printing offers, receivables and upcoming; the schemas and
  the UI's types regenerated; the short golden set's `result.json` and
  `stream.ndjson` re-recorded by replaying their saves, with a test
  that they differ only by the added fields; that test
  (`TestGoldenFilesGainOnlyTheAddedFields`) extended to added
  observables (new names in `hello.observables`, new dotted keys in
  frames). Out: the UI (wave 5).
- Files: `internal/view/view.go` (objectives' mode among the rest),
  `internal/view/scenario.go`,
  `internal/view/notices.go`, `internal/view/observables.go`,
  `internal/httpapi/scenarios.go`, `internal/httpapi/documents.go`,
  `internal/httpapi/schema.go`, `internal/stream/messages.go`,
  `internal/stream/schema.go`, `internal/stream/frames.go`,
  `internal/sim/observables.go` (the not-yet-streamed mark removed),
  `internal/cli/game.go`,
  `internal/cli/author_state.go`, `internal/cli/author_result.go`,
  `internal/session/observe.go`,
  `internal/save/golden_test.go` (the added-fields comparison),
  `testdata/golden/*/result.json`, `testdata/golden/*/stream.ndjson`;
  generated files by `make generate`.
- Spec sections: [11](master-spec.md#11-the-player-view-availability-and-the-api),
  [11.1](master-spec.md#111-field-level-additions-the-ui-reads-never-derives),
  [7.6](master-spec.md#76-what-the-player-sees-of-customers),
  [9.6](master-spec.md#96-cash-timing-in-the-player-view); items 2, 6.
- Atoms: `req_player_view`, `rule_business_observables_history`,
  `rule_notice_kinds`, `rule_end_of_game_result`, `rule_two_views`,
  `req_visibility_and_availability`, `rule_objective_on_or_during`
  (the view's half; chunk 20 shows it).
- Revisions: `req_player_view`, `rule_notice_kinds` and
  `rule_end_of_game_result` (DRAFT) take v0.3's fields at the wave
  sync; `specification_observable_names` (STABLE architecture) and
  `specification_added_observable_names` (REVIEW) lose the
  not-yet-streamed mark; the documentalist bumps the contract's version
  for the additions at the wave sync (an additive change: PATCH, per the
  contract's own rule).
- Done when: the JSON Schemas describe every field of §11.1; a
  v0.1-shaped game's documents differ from `main`'s only by added
  fields; `archgm game act accept_offer <id>` works against a server;
  the golden replays' checkpoints are unchanged.
- Verification: chunk checks.
- Split rule: 15a the state, listing and result documents and their
  schemas, and the `result.json` re-record; 15b notices' fields, the
  observables in `hello` and frames, the added-fields test extended to
  observables, the CLI and the `stream.ndjson` re-record.

### Chunk 16 — The UI's data layer, notices and glossary for v0.3

Status: merged (w5, e782477)
Record: 73167ba (store slices and helpers `frameFigure`, `signalValue`, `segmentMrr`, `accountOf`, `openOffers`, `listingEntries`, `offeredObservables`; coalesced re-reads; v0.3 triggers; the notice table for all v0.3 kinds; formats; 28 glossary rows; five rail tabs with the Offers stub).
Wave: 5
Depends on: chunk 15, G3, G4
Architecture capture: W5-a: the game store's v0.3 slices (segments and
accounts, offers, receivables and upcoming, signals' histories,
objectives' modes), the notices' wording table for the new kinds, the
rail's tab list with an Offers stub; the frames' v0.3 keys read by
observable name (spec D249). Atoms: `specification_ui_v03_store_slices`,
`specification_ui_notice_wording`, `specification_ui_v03_formats`;
revised: `specification_ui_connection_reads`, `ui_game_screen_regions`.

- Goal: the UI reads every v0.3 field, words every new notice from its
  fields, and defines every new term.
- Scope: in: the store and its reducers on the regenerated types; the
  wording of every new notice kind and the billing notice's parts; the
  glossary entries from the lexicon; the rail's Offers tab as a stub;
  formats for signed amounts and estimates. Out: the screens (chunks
  17–20).
- Files: `web/src/stores/game.ts`, `web/src/notices.ts`,
  `web/src/messages.ts`, `web/src/glossary.json`, `web/src/format.ts`,
  `web/src/components/Rail.vue`, `web/src/gameScreen.ts`,
  `web/src/components/rail/OffersTab.vue` (new, the stub);
  `web/tests/game-store.test.ts`,
  `web/tests/notices.test.ts`, `web/tests/glossary.test.ts`.
- Spec sections: [11.1](master-spec.md#111-field-level-additions-the-ui-reads-never-derives),
  [14](master-spec.md#14-the-ui-what-v03-adds-for-ux-writer); items 7,
  11.
  Design docs: [game handoff](../../../ui_ux/screens/game/handoff.md)
  (Notice Wording; Stream to Screen; Rail; Formats);
  [glossary handoff](../../../ui_ux/screens/glossary/handoff.md)
  (Glossary Entries; Where Terms Are Marked).
- Atoms: `rule_notice_kinds`, `req_player_view`.
- Revisions: `specification_ui_connection_reads` and
  `ui_game_screen_regions` (W5-a's revisions; a re-read asked during a
  read of the same part reads once more after it lands, spec D253).
- Done when: every new notice kind is worded from its fields in a unit
  test; the glossary check passes against the lexicon; the store reduces
  the golden streams.
- Verification: chunk checks.

### Chunk 17 — The offers tab and the offers flow

Status: merged (w5, 07aab2c)
Record: 35df554 (`offers.ts` helpers, the Offers tab per screens/offers, the badge, the initial tab while an offer is open, Read the offer, the `offer` speed reason, refusal words for answers, `sendAnswer`; fixture `testdata/scenarios/ui/ui-offers`).
Wave: 5
Depends on: chunk 16 (in-wave, W5-a)
Architecture capture: none beyond W5-a.

- Goal: an offer's arrival, its terms, its answers, its lapse and
  returning to an open offer, as designed.
- Scope: in: the offers tab replacing its stub; arrival after the drop
  to x1; terms with each effect's `text`; the deadline twice;
  confirmed answers sending exactly the listing's actions; answered and
  lapsed offers; returning to a game with an offer open; the E2E parity
  test extended to offers. Out: other tabs.
- Files: `web/src/components/rail/OffersTab.vue` (replacing chunk 16's stub),
  `web/src/offers.ts` (new), `web/src/components/Rail.vue`,
  `web/src/actions.ts`, `web/src/views/GameView.vue` (the Offers tab
  first while an offer is open), `web/src/components/NoticesStrip.vue`
  (Read the offer), `web/src/speed.ts` and `SpeedControl.vue` (the
  `offer` reason and the run-until text), `web/src/refusals.ts` (an
  answer refused); `web/tests/offers.test.ts` (new),
  `web/tests/e2e/offers.spec.ts` (new), the UI test scenario
  `testdata/scenarios/ui/ui-offers/scenario.yaml` (new: two
  `opportunity` events, one to accept and one left to lapse).
- Spec sections: [8.1](master-spec.md#81-offers-event-kind-opportunity),
  [14](master-spec.md#14-the-ui-what-v03-adds-for-ux-writer); item 7.
  Design docs: [offers flow](../../../ui_ux/flows/offers/handoff.md)
  (Flow; Arrival; Answering; Lapsing; Returning to a Game; Routing
  Rules); [offers screen](../../../ui_ux/screens/offers/handoff.md)
  (Layout Tree; Components and Content; Focus and Keyboard; States),
  with its sections on opening the tab and the time left.
- Atoms: `rule_offer_answer_actions`, `rule_offer_accept_decline_lapse`,
  `rule_offer_drops_speed_to_x1`.
- Revisions: `rule_unavailable_actions_absent` (STABLE), expected
  drift until v0.2's G11.
- Done when: the E2E spec accepts one offer and lets one lapse on
  `ui-offers`; parity holds in each state; axe and CSP checks pass.
- Verification: chunk checks.

### Chunk 18 — Several segments on the map, unlocked actions and sizes

Status: merged (w5, 80f008c)
Record: 17cbb1d (the fan-in layout with one marked line, `Line.vue` polylines, the segment node's kind tag and count, unlocked sizes and actions in place; fixture `testdata/scenarios/ui/ui-segments`; the clock's "+n" accessible name fixed).
Wave: 5
Depends on: chunk 16 (in-wave, W5-a)
Architecture capture: none beyond W5-a.

- Goal: the map shows several segments feeding the server and a segment
  appearing when activated; unlocked actions and sizes appear in place.
- Scope: in: the layout of several segment nodes along the journey; the
  activated segment's appearance; box details' resize list growing; the
  "More actions locked" entry against current availability. Out: the
  customers tab (chunk 19).
- Files: `web/src/components/map/MapView.vue`,
  `web/src/components/map/layout.ts`, `web/src/components/map/Box.vue`,
  `web/src/components/map/MapKey.vue`,
  `web/src/components/rail/BoxTab.vue`; `web/tests/layout.test.ts`,
  `web/tests/box-tab.test.ts`, `web/tests/e2e/map.spec.ts`, the UI test
  scenario `testdata/scenarios/ui/ui-segments/scenario.yaml` (new: three
  segments, one `active: false` activated by an offer accepted at a
  fixed instant, unlocking a size).
- Spec sections: [6.1](master-spec.md#61-the-topology-rule-v03),
  [14](master-spec.md#14-the-ui-what-v03-adds-for-ux-writer); item 7.
  Design docs: [game handoff](../../../ui_ux/screens/game/handoff.md)
  (Map); [game intent](../../../ui_ux/screens/game/intent.md) (Several
  Segments); [box details](../../../ui_ux/screens/box-details/handoff.md)
  (Components and Content; States).
- Atoms: `rule_availability_widened_by_offers`, `rule_inactive_segment`.
- Revisions: `rule_unavailable_actions_absent` and
  `rule_absent_data_is_data` (STABLE), expected drift until v0.2's G11.
- Done when: an eight-segment fixture lays out without overlap at
  1280×720; an activated segment appears with its line; an unlocked
  size is offered in box details.
- Verification: chunk checks.

### Chunk 19 — Customers and cash

Status: merged (w5, 1bcb7db)
Record: e76dd26 (the Customers tab's segments, accounts with outlook, lost accounts, signals, next 30 days, receivables; the costs tab's due days and new ledger kinds; `invoicingParts`; fixture `testdata/scenarios/ui/ui-accounts`); a50113e fixed chunk 17's test fixture (D246's always-present lists).
Wave: 5
Depends on: chunk 16 (in-wave, W5-a)
Architecture capture: none beyond W5-a.

- Goal: the customers and cash tab and the costs tab for v0.3:
  segments by kind, accounts and their outlook, signals, receivables
  and the next 30 days, payroll's due day, the ledger's new kinds.
- Scope: in: each segment's figures (kind, local time, customers or
  accounts, MRR, tickets, won from pushes); lost accounts as the design
  shows them, and every account label in receivables and objectives
  read from the state's accounts (spec D233); accounts with users, value,
  term, renewal, invoicing and outlook; ticket and social charts;
  receivables with their total; the next 30 days (signed, labelled,
  estimates marked, ten rows then more); the costs tab's due rule per
  expense and the ledger's kinds; M4. Out: alert rules on signals
  (chunk 20).
- Files: `web/src/components/rail/CustomersTab.vue`,
  `web/src/components/rail/business.ts`,
  `web/src/components/rail/CostsTab.vue`,
  `web/src/components/HistoryChart.vue`; `web/tests/panels.test.ts`,
  `web/tests/e2e/customers.spec.ts` (new), the UI test scenario
  `testdata/scenarios/ui/ui-accounts/scenario.yaml` (new: a
  `self_serve` segment with anniversary billing and a `contract`
  segment whose account turns at risk, payroll on the last working
  day).
- Spec sections: [7.6](master-spec.md#76-what-the-player-sees-of-customers),
  [9.6](master-spec.md#96-cash-timing-in-the-player-view),
  [14](master-spec.md#14-the-ui-what-v03-adds-for-ux-writer); item 7.
  Design docs: [customers and cash](../../../ui_ux/screens/customers-and-cash/handoff.md)
  (Layout Tree; Components and Content; Opening at a Segment; States);
  [costs](../../../ui_ux/screens/costs/handoff.md) (Components and
  Content; States).
- Atoms: `rule_cash_timing_in_view`, `rule_renewal_outlook`,
  `rule_signals_are_business_observables`.
- Revisions: none known.
- Done when: the E2E spec shows a contract segment's accounts with an
  at-risk outlook and the next 30 days on `ui-accounts`; M4's figures
  recorded.
- Verification: chunk checks; M4 at wave 5's gate.
- Split rule: 19a segments, accounts and signals; 19b receivables, the
  next 30 days and the costs tab.

### Chunk 20 — Briefing, objectives, result and the rule form

Status: merged (w5, 8640ac5)
Record: 20a ba3da24 (the briefing's customers part, objectives worded with their instant or period, glossary per ux D141, fixture `testdata/scenarios/ui/ui-renewal`), 20b 072bb4c (the result's per-segment columns and accounts, the rule form's signals and segment MRR); d7754f6 home.spec's scenario list.
Wave: 5
Depends on: chunk 16 (in-wave, W5-a)
Architecture capture: none beyond W5-a.

- Goal: the briefing names several segments and accounts; objectives
  show their instant or period; the result holds the per-segment
  additions; the rule form offers the signals.
- Scope: in: the briefing's customers part from the scenarios listing;
  objective wording for the new kinds and modes; the result's
  per-segment figures and accounts (renewed, lost with cause, pending);
  the alert rule form's signals and each segment's MRR. Out: everything
  else.
- Files: `web/src/views/BriefingView.vue`,
  `web/src/components/BriefingBody.vue`, `web/src/objectives.ts`,
  `web/src/components/Objectives.vue`, `web/src/views/ResultView.vue`,
  `web/src/outcome.ts`, `web/src/components/RuleForm.vue`,
  `web/src/condition.ts`, `web/src/stores/home.ts` (if the listing's
  objectives need it); `web/tests/briefing.test.ts`,
  `web/tests/objectives.test.ts`, `web/tests/result.test.ts`,
  `web/tests/condition.test.ts`; E2E in `web/tests/e2e/home.spec.ts`
  (briefing), `web/tests/e2e/end.spec.ts` (result) and
  `web/tests/e2e/alerts.spec.ts` (rule form), on the UI test scenario
  `testdata/scenarios/ui/ui-renewal/scenario.yaml` (new: two segments,
  a `during` customer count, an account lost at renewal before `end`,
  tickets).
- Spec sections: [10](master-spec.md#10-objectives),
  [11.1](master-spec.md#111-field-level-additions-the-ui-reads-never-derives),
  [14](master-spec.md#14-the-ui-what-v03-adds-for-ux-writer); item 7.
  Design docs: [briefing](../../../ui_ux/screens/briefing/handoff.md)
  (The Customers Part; Objective Wording; States);
  [result](../../../ui_ux/screens/result/handoff.md) (Components and
  Content; Outcome Wording; What the Result Reads; States);
  [alert rules](../../../ui_ux/screens/alert-rules/handoff.md) (New Rule
  Form; Composing the Condition).
- Atoms: `rule_objective_on_or_during`, `rule_end_of_game_result`,
  `rule_alert_conditions_on_signals`, `rule_alert_condition_forms`.
- Revisions: `rule_alert_condition_forms` (STABLE, on the contract's
  surface), expected drift until v0.2's G11.
- Done when: the E2E specs read `ui-renewal`'s two-segment briefing, its
  `during` objective's status, its result with a lost account, and
  set a rule on tickets.
- Verification: chunk checks.
- Split rule: 20a briefing and objectives; 20b result and the rule form.

### Chunk 21 — New golden cases, the reference scenario and the budget

Status: merged (w6, f0906e5)
Record: 4ee4cf8 (six golden cases: segments-journeys, renewals, offers, marketing-push, background-event, anniversary-invoices; `testdata/scenarios/valid/v03-reference`; `BenchmarkTickV03Reference`; `make bench` over both scenarios). M2 1315.6 ns/tick, eight weeks 6.37 s, validation 22.5 s.
Wave: 6
Depends on: chunks 14, 15
Architecture capture: none.

- Goal: golden cases for v0.3's mechanics, the v0.3 reference scenario,
  and the budget measured.
- Scope: in: new golden cases (several segments and journeys; a
  renewal each way; an offer accepted and one lapsed; a push; a
  background event; anniversary billing and invoices with a bankruptcy
  between two 1sts), recorded for the new cases only; the fixture
  `testdata/scenarios/valid/v03-reference`; `archgm bench` and
  `make bench` on both scenarios; M2. Out: the whole-game set
  (release gate).
- Files: `testdata/golden/<new cases>/`,
  `testdata/scenarios/valid/v03-reference/scenario.yaml`,
  `internal/sim/bench_test.go` (with `@test-link
  [[req_performance_budget_customers_in_depth]]` on the v0.3 bench),
  `internal/cli/bench.go` and `internal/cli/bench_test.go` if it
  changes, `Makefile` (`bench`: `BENCH_SCENARIO` takes one scenario,
  so `make bench` runs it for both); `internal/save/golden_test.go`
  unchanged (`TestGolden` globs `testdata/golden/*`).
- Spec sections: [15.1](master-spec.md#151-tests),
  [15.3](master-spec.md#153-performance-budget); items 4, 10.
- Atoms: `rule_golden_replays`, `req_performance_budget_customers_in_depth`,
  `req_performance_budget`, `specification_golden_layout`.
- Revisions: `specification_golden_layout` (STABLE architecture: its
  short-set list is v0.1's; the new cases join it), expected drift
  until v0.2's G11.
- Recording: the new cases only, never `make golden`:
  `go test ./internal/save -run '^TestGolden$/^(<new cases>)$' -update-golden`
  (the new cases' names joined by `|`), then
  `git diff --exit-code testdata/golden/` on the existing cases'
  folders and `testdata/wholegame/`.
- Done when: the new cases replay in check mode; the existing cases'
  files are byte-identical (the `git diff` above is empty); M2 within
  budget, or the figures and the hot spot reported to spec-writer.
- Verification: chunk checks; M2 is this chunk's point.

### Chunk 22 — The skills and the generated references

Status: merged (w6, c33e4a3)
Record: b2f55be (the player reference's v0.3 observables, alert forms, offers and wait reason; `TestPlayerReferenceNamesEveryPlayerEntry`; scenario-writing SKILL, tuning.md by billing model with v0.3's sections, `example-v03.yaml`; player-cli's Offers, Signals, Cash; playtest step 5's `offer`).
Wave: 6
Depends on: chunk 15
Architecture capture: none (tooling, spec D83).

- Goal: the game master and the playtester know v0.3.
- Scope: in: `scenario-writing`'s lessons, tuning notes and a v0.3
  example beside its template; `player-cli`'s offers (the drop to x1,
  reading, answering, the deadline), signals and alert rules on them,
  receivables and upcoming; the catalogue and reference regenerated and
  checked complete (every v0.3 entry with its documentation).
- Files: `.claude/skills/scenario-writing/SKILL.md`,
  `.claude/skills/scenario-writing/tuning.md`,
  `.claude/skills/scenario-writing/template.yaml`,
  `.claude/skills/scenario-writing/example-v03.yaml` (new),
  `.claude/skills/player-cli/SKILL.md`,
  `.claude/skills/playtest/SKILL.md` (step 5's `offer` case, spec
  D255), `internal/cli/catalog.go` (the player reference's business
  observables and alert forms gain `<segment>.tickets`, `social`,
  `<segment>.mrr`), `internal/cli/game.go` (`wait`'s summary names
  the `offer` reason), `internal/cli/cli_test.go`; generated
  `.claude/skills/scenario-catalog/catalog.md` and
  `.claude/skills/player-cli/reference.md`.
- Spec sections: [13](master-spec.md#13-scenarios-the-game-master-and-the-playtester);
  item 8.
- Atoms: `req_scenario_authoring`, `req_customer_scenarios`,
  `req_generated_references`, `specification_generated_references_layout`,
  `rule_player_reference_names_no_scenario`,
  `user_story_game_master_writes_a_scenario`.
- Revisions: `specification_generated_references_layout` (STABLE
  architecture), expected drift until v0.2's G11. `tuning.md`
  qualifies "end after a 1st" by billing model and adds v0.3's
  cash-timing notes (spec D255).
- Done when: the example validates; the generated files match `make
  generate`; the player reference names every v0.3 action, observable
  and notice.
- Verification: chunk checks; `archgm validate` on the example.

### Chunk 23 — The three v0.3 scenarios

Status: merged (w6, 6c334e8)
Record: bc9de6e (23a: `two-time-zones`, `launch-week`), e0a496b (23b: `big-deal`, the three `<id>-solution` whole-game cases). Each validates; each playtest won in game 1 (costs USD 0.74, 0.57, 0.86).
Wave: 6
Depends on: chunks 14, 22 (in-wave)
Architecture capture: none.

- Goal: the three scenarios of MS §13, written by the `game-master`
  agent from briefs, valid, and playtested viable.
- Scope: in: three briefs from MS §13 (two time zones and a renewal;
  launch week; the big deal), each handed to the `game-master` agent;
  `archgm validate --write` passing; `bin/playtest <id>` (3–5 games)
  for each, viable when one game is won; each scenario's reference
  solution added to the whole-game set; the playtest reports'
  customer and cash figures gathered for G10. Out: changing an engine
  default (a ruling); a mechanic the game master asks for (back to
  spec-writer).
- Files: `scenarios/<three ids>/scenario.yaml`, `brief.md`,
  `validation.json`, `playtest/`; `testdata/wholegame/<id>-solution/`.
- Spec sections: [13](master-spec.md#13-scenarios-the-game-master-and-the-playtester);
  items 8, 9.
- Atoms: `req_customer_scenarios`, `domain_customers_and_business_lessons`,
  `req_playtest`, `rule_playtest_verdict`, `rule_reference_solution_choice`,
  `user_story_game_master_writes_a_scenario`,
  `rule_game_master_never_edits_engine`, `rule_golden_replays`,
  `specification_golden_layout`, `rule_playtester_answers_offers`.
- Revisions: `specification_golden_layout` (STABLE architecture),
  expected drift until v0.2's G11.
- Recording: the new whole-game cases only, never `make golden`:
  `go test -tags wholegame ./internal/save -run '^TestWholeGame$/^(<id>-solution|…)$' -update-golden`,
  then `git diff --exit-code testdata/wholegame/first-server*`.
- Done when: each scenario validates with its warnings understood in
  its brief; each playtest is viable; the reports say what outages cost.
- Verification: chunk checks; the playtests are this chunk's point.
- Split rule: 23a two scenarios; 23b the third and the whole-game
  references.

## Release gate

On branch `v0.3-rg`, cut from `main` after wave 6's merge:

1. The engine's version (spec D228): `internal/version/version.go`'s
   `EngineVersion` set to 0.3.0; the `engine` field rewritten to
   `"0.3.0"` in the six short golden saves, both whole-game saves, the
   ten `testdata/scenarios/valid/*/validation.json` and
   `scenarios/first-server/validation.json`, and nothing else; `git
   diff --word-diff` shows only that field moving, `archgm version`
   says 0.3.0, and the golden check mode, `go test ./...` and the
   first-server validation diff pass. The new golden cases (chunk 21)
   and the new scenarios (chunk 23) are rewritten the same way.
2. Every item of the [definition of done](master-spec.md#18-definition-of-done)
   checked on the merged code; item 7's specimen review (G7) and the
   owner's items (G6, G8, G9, H2) recorded as **not done in this run**.
3. `make whole-game` (the sweep, with `make golden`'s re-record of the
   whole-game set: first-server's unchanged, the new scenarios' added)
   and the image check.
4. M1 and M2 again; H1.
5. G10's calibration record written into the release notes.
6. ux-writer freezes the design set into `ui_ux/versions/v0.3/`;
   spec-writer archives what is closed (skill `milestone-archive`),
   keeping v0.3's review register live for G6.
7. The release notes (`release-notes.md`): what v0.3 does, its figures,
   what is not done yet.
