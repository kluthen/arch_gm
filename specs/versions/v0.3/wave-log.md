# v0.3 — Wave log

The wave driver's record of v0.3's build: one entry per wave (start,
preflight verdicts, chunks and their figures, the gate, the sync, the
merge). Plan: [build-plan.md](build-plan.md). Authoritative for what
happened; the plan holds what is to be built.

The whole run is under the owner's delegation (owner unavailable): the
driver takes the recommended option at every decision point, records it
as a delegated call, and merges each gated wave into `main` (spec D186,
kept for v0.3 by the plan's Workflow deltas). Nothing is pushed.

## Preparation (2026-12-09 to 2026-12-10)

- **Master spec** (spec-writer, `v0.3-prep`): drafts eb9946e, personas
  f397f5d, master spec 03e4f7a, review register 8c77973; reviewer OKAY
  with should-fix items, settled e6d6061 (D220–D223); documentalist's
  vague points settled f351a9c (D224); the design's gaps a66a75d,
  101b49f (D225), b6d2e9c (D226: v0.1's result names kept).
- **Design set** (ux-writer): a46c64d…6267ede (ux D110–D125, specimens,
  ux-critic ALIGNED round 3); G4 follow-up 8463ebf (ux D126–D130).
- **Intent** (documentalist): ingestion 25ad00c (72 DRAFT atoms), D224
  029a50a, D225–D226 2da5912. 24 STABLE business atoms need revisions
  that wait for v0.2's G11; one more proposed (`rule_customers_not_won_tracked`,
  resolved instead by D230 keeping `not_won` end-only). Contract: PATCH
  0.1.3 at the release gate.
- **Build plan:** v1 d279375; reviewer REJECT (the engine version
  stamped in saves and reports; new observables in the golden streams;
  the first-server check; same-file chunks); v2 1cd2a2d (D228–D230);
  reviewer OKAY; v3 9f13470 (approved, D232); v4 788fc5d (D233: lost
  accounts kept in the state; lexicon's *acquisition* = organic).
- **G5:** `v0.3-prep` merged into `main` by the driver, d8cc3b9.

## Wave 1 (started 2026-12-10)

Branch `v0.3-w1`, cut from `main` at d8cc3b9. Chunks 1, 2, 3 (3 after
1 and 2).

- **Preflight** (documentalist, b06b2fa): chunks 1, 2, 3 all
  PROCEED-WITH-SIGNOFF-PENDING (STABLE atoms awaiting v0.2's G11; their
  drift at the sync is expected: `specification_state_encoding`;
  `req_flow_model`, `api_flow_step`; `req_economy`,
  `rule_customers_pay_in_advance`, `rule_tick_processing_order`,
  `module_ledger`, `entity_ledger_entry`). Captures (DRAFT): W1-a
  `specification_state_optional_sections` (presence read from the
  scenario, sections after section 10 in registration order, no marker)
  and `specification_flow_call_single_class`; W1-b
  `specification_daily_batch_queue_entry` (the 1st's billing booked
  inside the day's batch when one exists). D230's and D233's atom updates
  applied; `req_player_view` no longer puts `not_won` in play. Three
  capture calls are documentalist's under the delegation, for G6.
- Plan corrections (captures and expected-drift atoms named on chunks
  1–3's lines) sent to spec-writer before the first chunk.
- ux-writer, in parallel on the wave branch: the design follow-up to
  D233, for wave 5: done, 86c6712 (ux D131 labels of lost accounts from
  the state, D130 retired, Q44 closed; ux D132 lost accounts listed apart
  under "Lost", delegated; ux-critic ALIGNED round 1).
- **Chunk 1** merged (5ca7985; chunk fb41fb6): the optional-sections
  list per W1-a; golden replays and first-server's report unchanged;
  encoded bytes identical to main's (SHA-256 compared). Risk noted: a
  section's presence condition reads the scenario only; if chunk 3 needs
  the registry, the signature widens (shared list). Figures: 1 agent, 30
  tool calls, 2.4M tokens in / 22k out, max context 105k, $1.39.
- **Chunk 2** merged (1a1632a; chunk 1c6e24a): the call-class input per
  MS §6.3 and W1-a; the single-class reduction bit for bit (named cases
  and 20 seeded paths × 1000 ticks; two mutations shown to fail it);
  the heavy class slows the cheap one; golden replays and first-server
  unchanged; 0 allocations per tick. For W2-a (chunk 4): in a journey's
  `Output.Boxes[k]`, arrivals/admitted/response/hold are the class's,
  the rest the box's. Figures: 1 agent, 41 tool calls, 4.2M tokens in /
  53k out, max context 133k, $2.51.
- **Chunk 3, half 3a** merged (7126224; a77b311): the daily batch per
  W1-b, payroll on the last working day, bankruptcy between two 1sts,
  out-of-batch entries checked at once (`bookOutside`, for chunks 8, 9,
  12), the new ledger kinds; golden replays and first-server unchanged.
  Choices: `due` written in the canonical JSON only when not the default
  (hashes kept); a batch that books nothing runs no checks and no notice.
  **Half 3b stopped** (WIP 84099d5, worktree kept): the yearly groups'
  date-keyed array cannot place a start customer with m = 12 in the
  next year (MS §9.2). Also raised: the billing notice's D225 parts
  rename v0.1's `charges` to `hosting` (D226 forbids renames); the
  chunk kept v0.1's shape without day-level cash. Both sent to
  spec-writer.
- **Rulings:** spec D234 (488143b): the yearly start spread (first bill
  at start's date plus 1 + floor(k·365/N) days); one billing notice
  shape with v0.1's names, `invoice_payments` only with day-level cash;
  canonical `due` only when not the default. ux D133 (496a75c) aligned
  the billing notice's wording.
- **Chunk 3, half 3b** merged (ad19d8d; d465f6f), resumed by a fresh
  owner from the WIP with D234; it also brought 3a's batch notice to
  D234's shape. Chunk 3's figures: 2 agents, 137 tool calls, 18.8M
  tokens in / 105k out, max context 231k, $7.18.

### Wave 1 gate (2026-12-10, armenelos)

- `make lint test`: pass (Go: every package; web: 396 tests).
- `make generate` then `git diff --exit-code`: clean.
- Golden replays in check mode: 7 passed, checkpoints unchanged.
- `doc-ids lint spec`: 0 errors; `doc-get lint plan`: 0 unresolved.
- First-server's validation report: identical.
- **M1** (AMD Ryzen 5 PRO 8640HS, Go 1.27.5): 240 ns per tick
  (≤ 2 µs), the six-week run 0.871 s (≤ 10 s); BenchmarkTick 243.9
  ns/op, 0 allocations.
- Wave figures: `agent-stats wave 1` counts every "wave 1" agent on this
  machine, v0.2's included (57 agents, $136.56), so it is no figure for
  v0.3's wave 1; the chunks' own lines above sum to 4 agents, 208 tool
  calls, $11.08, plus the preflight, the ux follow-ups and the sync.

### Wave 1 sync and report

- **Sync** (documentalist, 35bc70e): D234 folded into `rule_anniversary_billing`,
  `rule_notice_kinds`, `entity_notice`, `rule_payroll_last_working_day`;
  the plan's Revisions applied to four STABLE ARCHITECTURE atoms (guard
  allows; kept STABLE; for G11 ratification): `specification_state_encoding`,
  `api_flow_step`, `module_ledger`, `entity_ledger_entry`. Six DRAFT atoms
  to REVIEW. Expected STABLE BUSINESS drift proposed for G11, not applied:
  `req_flow_model`, `req_economy`, `rule_customers_pay_in_advance`,
  `rule_tick_processing_order`. Unexpected drift: `module_simulation`,
  `module_content`, `api_registry_entry_interfaces` (STABLE ARCHITECTURE/API,
  applied by the driver's call under the delegation, for G11);
  `rule_ledger_append_only` and `rule_scenario_canonical_json` (STABLE
  BUSINESS, proposed for G11; the latter on the Contract's surface: `due`
  omitted when default, meaning and hash kept — no bump, or folded into
  PATCH 0.1.3, the owner's call).
- **Driver's call** (delegated): a daily batch that books nothing runs no
  cash checks (the code stands; invisible to the player); the DRAFT atoms
  say so.
- Follow-up (documentalist, bb7232e): `module_simulation`,
  `module_content`, `api_registry_entry_interfaces` applied; the DRAFT
  batch atoms say a batch that books nothing runs no checks. For G11:
  ratify 7 STABLE revisions; decide 6 proposals.
- No dependency changed: no security check.
- **Merged into `main`** by the driver (spec D186, as the plan's deltas
  keep it for v0.3).

## Wave 2 (started 2026-12-10)

Branch `v0.3-w2`, cut from `main` at 21e6046. Chunks 4, 5, 6 (5 and 6
after 4).

- **Preflight** (documentalist, 5c32f6f): chunks 4, 5, 6 all
  PROCEED-WITH-SIGNOFF-PENDING. Captures (DRAFT): W2-a
  `specification_segment_minute_pipeline` (segment by segment, each its
  whole minute; the hook table in `internal/sim/segments.go`:
  satisfaction, signals, churn, acquisition, conversion),
  `specification_flow_call_classes_from_journeys` (one input per tick,
  every active segment's journeys then pushes'; boxes some journey
  reaches), `specification_segment_minute_integrals` (per segment
  weighted E/XE, per journey unweighted, per push apart, per box),
  `specification_added_observable_names` (`<segment>.mrr` business;
  omniscient per-journey and remembered-state names; after existing
  names; not yet streamed); W2-b `specification_event_target_kind`.
  Three capture calls by documentalist under the delegation, for G6.
  Expected STABLE drift (G11): chunk 4 — five business, four
  architecture atoms; chunk 5 — five business, `api_registry_entry_interfaces`;
  chunk 6 — `req_customer_model`, `rule_validator_warnings`,
  `module_customer_segment`.
- Sent: plan corrections and three spec gaps (the pipeline's order and
  company-wide reputation; an unreached database's sensors; the
  per-journey rate's meaning) to spec-writer; the rest of W2-b
  (background occurrences, the conditional's evaluation and state) to
  documentalist, before chunk 5.
- **Plan v6** (32648a4, spec D235: the minute segment by segment; an
  unreached database metered idle; per-journey observables keep
  journey.*'s meaning) and **v7** (324acbc: chunk 5's W2-b atoms
  `specification_background_occurrences`, `specification_conditional_event_state`,
  documentalist 06570ea, with six capture calls for G6).
- **Chunk 4** merged (990da89; 4a fcbee20, 4b 9531ec6): a two-segment,
  three-journey fixture validates and runs; segments in different
  offsets feel a crash at their own local hours; golden replays,
  streams and first-server unchanged; one-segment encodings
  byte-identical; ten invalid fixtures. Choices sent to spec-writer to
  confirm: finding codes `no_active_segment`, `limit_exceeded`; box
  observables summing classes (`<box>.response` the calls-weighted
  mean); validator's healthy-run figures null beyond one journey until
  chunk 14; `request_response` segments get no journey observables in
  multi-segment games. Drift for the sync: `JourneyModel.Journeys`
  (STABLE `api_registry_entry_interfaces`); a `Text` parameter type.
  **For chunk 10:** activation sets customers to `initial_customers`,
  calls `g.layoutFlow()`, and must make the session's history list pick
  up the segment's observables (fixed at session start).
- **Spec D236** (a6a741f): chunk 4's choices confirmed (codes, a shared
  box's figures, the healthy run's figures null beyond one journey as
  the final rule, `request_response` without journey observables, the
  `text` type).
- **Chunk 6** merged (947afee; 6a d8fe165, 6b 8e37c74): §7.1's v0.3
  column exactly (0, 1, 2, 3, 4, 1, 4); `asymmetric_stock` scenarios
  bit-identical; Bass's fixed vectors; golden replays, streams and
  first-server unchanged. Bass's lost prospects counted in `not_won`.
- **Chunk 5** merged (09ebf95; 5a 0f879da, 5b 6bb0c33; shared-list
  conflicts with chunk 6 resolved, generated files regenerated): fixed
  vectors pin a background schedule, a second event leaves the first's
  draws alone, a conditional fires once at minute plus delay; crash
  scenarios validate as before (every fixture report unchanged).
  Choices sent to spec-writer: a conditional's observable checked at
  `sim.New` and reported as a stage-3 finding; the 1,000-occurrence limit
  counts occurrences drawn; a conditional that didn't fire is left out
  of the report's `events` list.
- **Spec D237** (206b019): chunk 5's choices confirmed.

### Wave 2 gate (2026-12-10, armenelos)

- `make lint test`: pass (Go 904 tests after the fix; web 396).
- `make generate` then `git diff --exit-code`: clean.
- Golden replays in check mode: pass, checkpoints unchanged.
- `doc-ids lint spec`: 0 errors; `doc-get lint plan`: 0 unresolved.
- First-server's validation report: identical.
- **M1 regressed** at first run: 547.9 ns/tick, 8 allocations per tick
  (wave 1: 240.0, 0). Cause: chunk 4's per-tick finiteness checks built
  their error names by string joins before checking. **Fix**
  (coding-executor, 292a72e): `detmath.IsFinite` first, the name only on
  failure; `TestTickAllocs` pins 0 allocations per tick on first-server.
- **M1 after the fix** (AMD Ryzen 5 PRO 8640HS, Go 1.27.5): 233.4 ns per
  tick (≤ 2 µs), flow layer 217.8; BenchmarkTick 240.0 ns/op, 0 allocs;
  the six-week run ~0.85 s (≤ 10 s). One allocation per box per minute
  remains in the `host_metrics_basic` sensor (as in wave 1).
- Chunk figures: chunk 4 — 1 agent, 132 tool calls, 26.9M tokens in /
  111k out, **max context 304k** (over 300k: the chunk's two halves were
  run in one session; the split rule produced two commits but not two
  owners), $9.02; chunk 5 — 159 tool calls, 28.7M / 103k, max 268k,
  $9.00; chunk 6 — 117 tool calls, 19.5M / 83k, max 242k, $6.63.

### Wave 2 sync and report

- **Sync** (documentalist, 947b7c0; follow-up 0693083): seven STABLE
  ARCHITECTURE revisions named by the plan applied (`module_simulation`,
  `module_customer_segment`, `entity_customer_minute_inputs`,
  `specification_observable_names`, `api_registry_entry_interfaces`,
  `entity_parameter_specification` for the `text` type,
  `specification_state_encoding`); `specification_flow_call_single_class`
  narrowed to one segment with one journey; captures completed with
  D235–D237; twelve atoms DRAFT → REVIEW. **Driver's calls** (delegated):
  nine unexpected-drift STABLE ARCHITECTURE/API atoms revised
  (`module_content`, `module_validate`, `entity_flow_minute_integrals`,
  `entity_scenario`, `entity_validation_report`, `api_game_reads`,
  `module_view`, `module_rng`, `api_session`), kept STABLE for G11; six
  missing link tags placed by documentalist (comment lines only).
- **For G11:** ten STABLE BUSINESS revisions proposed (chunk 4: five;
  chunk 5: five; chunk 6 repeats two), five of them on the Contract's
  surface, so a PATCH bump of `contract_arch_gm` with them.
- **Leftover for the release gate:** `flow.Minute` in
  `internal/flow/integrals.go` has no caller in the simulation since
  chunk 4 (only `flow.BoxMinute` is used): remove it or keep it, a code
  decision.
- No dependency changed: no security check.
- **Merged into `main`** by the driver (spec D186).

## Wave 3 (started 2026-12-10)

Branch `v0.3-w3`, cut from `main` at c6e3376. Chunks 7, 8, 9, 10, 11
(8 and 11 after 7); κ = 2.

- **Preflight** (documentalist, da1cb17): all five chunks
  PROCEED-WITH-SIGNOFF-PENDING. Captures (DRAFT):
  `specification_contract_account_state`, `specification_contract_renewal_step`
  (W3-a), `specification_contract_invoices_state` (chunk 8),
  `specification_signal_delay_lines`, `specification_signal_observables`
  (W3-b), `specification_objective_mode` (W3-c),
  `specification_marketing_push_state` (chunk 10),
  `specification_segment_activation` (moved to chunk 12b). Thirteen
  capture calls, confirmed by spec D238.
- **Plan v8 and spec D238** (spec-writer, 0017e2f, 5ad59ba): captures,
  Revisions and Files on chunks 7–11; activation to chunk 12b; three
  wave-3 shared lists (`tick.go`'s phase calls; `result.go`'s checks;
  `billing.go`'s booking). Rulings: an unresolved offer obligation never
  costs the win; result outcomes `renewed`/`lost`/`pending` (notice given,
  renewal at or after `end`)/`in_term`; the 13 calls confirmed; stage 3
  refuses `add_account` on a background offer. Of this wave's STABLE
  BUSINESS drift, `rule_alert_condition_forms`,
  `rule_objective_keep_cash_above`, `rule_objective_survive` are on the
  Contract's surface.
- **Chunk 9** merged (463da23; 9a 5426c8a, 9b e3c48d0): tickets after
  their delay, alerts on `<segment>.tickets`, `social`, `<segment>.mrr`,
  spikes cost reputation, refunds after their delay (bankruptcy
  possible), a v0.1-shaped scenario raises nothing; goldens and
  first-server unchanged. **Stopped on S1** (contract's own
  `delayed_signals` defaults: the registry has one default per
  parameter; the `refund_share` refusal on contract waits) — sent to
  spec-writer; S2 (contract users as the signal population) sent to
  chunk 7's owner for its merge. Choices to confirm: `not_whole_minute`
  at stage 3 for delays; the tickets notice's expectation reworded;
  `since` = the minute after the previous notice.
- **Spec D239** (708ebc2, plan v9): a segment kind supplies per-trait
  parameter defaults; contract's `delayed_signals` defaults; stage 3
  refuses `refund_share > 0` on contract — follow-up 9c after chunk 7.
  Chunk 9's three choices confirmed.
- **Chunk 7** merged (ad89a73; 7a 13fb9de, 7b ee1d6e5; chunk 9
  integrated: signals counted by a contract segment's users): a pinned
  renewal draw; served well renews, badly is lost (`unhappy`) and stays
  in the state; the outlook `notice_ahead` before; a renewal at `end`
  pending; goldens and first-server unchanged. Choices sent to
  spec-writer (a short renewed term's notice at its start; outcome
  precedence; `account_not_in_term`; invoices-issued encoded at 0; an
  inactive contract segment not stepped) and a prose slip in §7.3
  (p ≈ 0.475 at 0.70, not 0.45).
- **Spec D241** (d37cf21): chunk 7's five choices confirmed; §7.3's
  figure corrected (p = 0.475 at R̄ 0.70).
- **Follow-up 9c** merged (461a9e4; coding-executor, 1b27818): a segment
  kind's per-trait parameter defaults (`Set.TraitModel`, checked for
  completeness, shown in the catalogue and the schema); contract's
  signals default to `delayed_signals` with §7.5's contract column;
  stage-3 code `refund_on_contract` (named by the executor, the spec
  names none). Goldens and first-server unchanged.
- **Driver's deviation:** chunk 8 was dispatched while chunks 10 and 11
  still ran (three in flight against κ = 2), since 9c had been small.
- **Chunk 10** merged (1906ef8; 630e57b, rebased on chunks 7 and 9c,
  shared lists only): a push converts by the service it met (1 on vm-1,
  12 on vm-2); visitors leave satisfaction untouched; `none` gives no
  notice; announcements `at_start`/`ahead` (tick 0 when earlier);
  restore mid-push; goldens and first-server unchanged. Calls sent to
  spec-writer: `customers_won`'s `source` only in scenarios with a push;
  the stage-3 code names (`push_target_not_self_serve`,
  `push_target_inactive`, `ahead_with_announce_ahead_only`,
  `announce_ahead_with_when`, `min_apdex_not_below_adequacy`, and 9c's
  `refund_on_contract`); `Won` includes `WonPush`; not won also shrinks
  bass's market. For chunk 14: a push that wins nobody may be refused
  `barely_felt`.
- **Spec D242** (3b0da2c): chunk 10's and 9c's calls confirmed; the six
  stage-3 codes named in the spec; "felt" (MS §12) also covers customers
  not won differing by one or more, so a push that wins nobody is felt
  (for chunk 14).
- **Chunk 11** merged (deb2d0d; 11a 4eab3e5, 11b 01016eb): v0.1's three
  objectives judge as before (goldens unchanged); a `during` customer
  count fails at the first minute below; `customers_lost_at_most` with
  `on` counts from `start`; `survive`/`account_renews` with a mode
  refused (`mode_not_for_kind`). Modes written in `params:` (v0.1 files
  and hashes unchanged); `ledger/billing.go` untouched (the floor is
  filtered by tick in the simulation). **Not built:** the player view
  stating each objective's mode — asked of spec-writer which chunk owns
  it. Risk noted: `customers_lost_at_most` sees a mid-minute loss at the
  next minute's end.
- **Spec D243** (dd4a78f, plan v10): the objectives' explicit mode in
  the player view goes to chunk 15 (`internal/view/view.go`), shown by
  chunk 20; judging only at minute ends, cash batches and the period's
  end confirmed in §10.
- **Chunk 8** merged (c4c2648; 91e5d75): a 14-month annual term gives
  invoices of 12 and 2 months; a net-0 renewal invoice is paid the same
  day; a net-60 quarterly account's first payment lands 60 days after
  its term starts; the next 30 days match a hand-worked fixture;
  goldens and first-server unchanged. Calls sent to spec-writer (the
  next-1st estimate for `monthly_calendar` revenue, the window's ends,
  hosting rows per box, zero rows dropped, labels; the invoices atom's
  "due at or before the start" versus §9.3 for a start not at 00:00).
  Risk for chunk 12: the decoder's issued-invoice check must extend to
  activated segments and offer accounts.
- **Spec D244** (099e358, plan v11): chunk 8's six calls confirmed
  (§9.3, §9.6); chunk 12b's line extends the issued-invoice check.

### Wave 3 gate (2026-12-10, armenelos)

- `make lint test`: pass (Go, web 396 tests). `make generate`, then
  `git diff --exit-code`: clean. Golden replays (check mode): pass,
  unchanged. `doc-ids lint spec`: 0/0. `doc-get lint plan`: 22 chunks, 0
  unresolved. first-server's report: identical.
- **M1** (`make bench`, AMD Ryzen 5 PRO 8640HS, Go 1.27.5): 232.6 ns/tick,
  0 allocations (wave 2: 233.4).

### Wave 3 sync and report

- **Sync** (documentalist, 0df9fc9; follow-up 784437e): the chunks'
  STABLE ARCHITECTURE revisions applied (`api_registry_entry_interfaces`,
  `entity_scenario`, `module_customer_segment`, `module_simulation`,
  `module_ledger`, `specification_alert_conditions`,
  `specification_author_stop_conditions`, `specification_observable_names`);
  unexpected drift revised, kept STABLE for G11 (`entity_scenario_finding`
  with five earlier unrecorded codes, `api_entry_state_access`,
  `api_game_reads`, `entity_ledger_entry`, `entity_parameter_specification`,
  `module_content`, `module_registry`, `module_rng`,
  `specification_scenario_canonical_json`, `specification_state_encoding`,
  `specification_generated_references_layout`); seven captures DRAFT →
  REVIEW (`specification_segment_activation` stays DRAFT, chunk 12b); three
  tags placed. Bloated atoms flagged by the audit, not split (six).
- **Spec D245** (a355d2f) on the sync's points: refunds are not day-level
  cash (the code right, records fixed); author money stop conditions
  judged after every cash check — **fix 768d52c** (coding-executor:
  `Game.CashChecked()`, `Game.NextCashBatch()`; the refund kind's doc
  reworded); `not_whole_minute` one rule at stages 2 and 3.
- **For chunk 12 (wave 4 preflight):** an offer payment booked inside a
  minute is seen by `run --until` only at the minute's end — either a
  stride ends after an offer's acceptance, or D245 accepts it.
- **For G11:** nine STABLE BUSINESS proposals; five on the Contract's
  surface (`rule_alert_condition_forms`, `rule_objective_keep_cash_above`,
  `rule_objective_survive`, `rule_objective_customer_count`,
  `rule_segment_traits_are_models`), so `contract_arch_gm` 0.1.2 → 0.1.3
  with them; four not (`rule_objective_status`, `req_winning_and_losing`,
  `rule_customers_not_won_tracked`, `rule_tick_processing_order`). Spec
  calls D238–D245.
- No dependency changed: no security check.
- **Merged into `main`** by the driver (spec D186).

## Wave 4 (started 2026-12-10)

Branch `v0.3-w4`, cut from `main` at d10df0f. Chunks 12 (12a, 12b), 14,
15 (14 and 15 after 12); κ = 2.

- **Preflight** (documentalist, 311fa3f): chunks 12, 14, 15
  PROCEED-WITH-SIGNOFF-PENDING. Captures (DRAFT): W4-a
  `specification_offer_state`, `specification_offer_answer_actions`,
  `specification_availability_state`, `specification_offer_effects_registry`,
  `specification_offer_speed_wait_and_strides`,
  `specification_accept_run_entry_point`; W4-b
  `specification_v03_view_documents`, `specification_v03_stream_additions`;
  W4-c `specification_segment_activation` completed. The offer-payment
  stride settled by `Game.NextCashCheck()`; the issued-invoice check moves
  into a consistency pass after all sections are read.
- **Plan v12 and spec D246** (spec-writer, c0ff866): Files, Revisions and
  captures on chunks 12, 14, 15; chunk 15's three atoms DRAFT, not
  STABLE; the contract bump is PATCH. The preflight's calls confirmed
  (answerable through the deadline tick; added accounts count from their
  term start; `won_offer` in `won`; lists always present; modes as
  written; `hello` lists inactive segments' names). Alerts keep their
  minute-end evaluation — judging them at every cash movement is listed
  for G11 as the owner's choice.
- **Chunk 12a** committed on its branch (d8c7b76; not merged until 12b):
  an offer opens and drops to x1 once (an alert on the same tick wins);
  accepted at the next tick; lapses at its deadline tick, then
  `action_unavailable`; `<id>:2`; `Options.Accept` for chunk 14; the
  `offers` section; stage-3 `offer_answers_not_available`. Calls:
  `more_locked` ignores the two answer actions; the `offer` reason added
  to the API's wait enum, `live.Reasons` and the player reference. Paused
  on context (287k); 12b resumed by a fresh owner with the effects, the
  availability section, `NextCashCheck()`, activation.
- **Chunk 12b, second owner** (WIP 5711341, paused on context 286k):
  the effects registry and eight effects, scenario decoding and stage 3
  (five codes), unlocks and the `availability` section, offer payments,
  added expenses and objectives, pushes from offers, the consistency
  pass. A third owner finishes activation, `add_account`, the
  issued-invoice check, history and `NextCashCheck()`.
- **Spec D247** (8482f63): the driver's calls on 12b's risks ratified
  (`add_expense` ids unique; an added `account_renews` names a file
  account or one added earlier by the same offer; baselines at
  acceptance; availability in name order); `start_push` from an offer
  is announced at its start; effect sentences write amounts as notices
  do ("36000.00").
- **For ux-writer before wave 5:** `ui_ux/specimens/offers.html` quotes
  effect sentences with "$36,000.00"; D247 makes the server write
  "36000.00" (as notices do) — the specimen and the offers screen's
  examples follow, or the UI formats the amount (a design call).
- **Chunk 12** merged (eda0107; 12a d8c7b76, 12b 5711341 + 4dbb2d0, three
  owners): every Done-when item met (drop to x1, effects in order, lapse
  then `action_unavailable`, `<id>:2`, unlocked size by `resize`);
  activation (self-serve and contract), `add_account` counting from its
  term start, history with no data while inactive, author money stride
  after an offer's payment (3602 vs 3660); goldens and first-server
  unchanged. **Driver's call** (delegated, sent to spec-writer): stage 3
  refuses `add_expense` in a background offer (as D238 does
  `add_account`), built by chunk 14. For chunk 15: `WonOffer` and
  never-activated segments in the view and result JSON.
- **Chunk 15** merged (e84abc9; 15a f4cff6e, 15b 4f29b26): schemas
  describe every §11.1 field; a v0.1-shaped game's documents differ from
  main's only by added fields; `archgm game act accept_offer` works
  against a server; golden checkpoints unchanged (result.json and
  stream.ndjson re-recorded by replay, saves byte-identical). Calls sent
  to spec-writer and ux-writer (the JSON shapes wave 5 reads): business
  figures as top-level frame keys named by the observable; an effect's
  fields inline; `upcoming.date` an RFC 3339 instant; listing objectives
  carry their mode; `omniscient.segments` and `omniscient.reputation`.
- **Chunk 14** merged (bd5f31f; 0ec6f49): first-server's report and
  every v0.1/v0.2 fixture's byte-identical; a fixture per new warning;
  an accept run that ends lost is warned; parallel runs give identical
  reports and hashes (a race found and fixed under the race detector).
  Calls sent to spec-writer: per-segment blocks only for a non-v0.1
  shape (the report stays format 1); offered events keep a measured,
  unjudged ablation (`barely_felt` in `measured`, `offered` in
  `expect`); five warning codes named; three warnings' readings; the
  ledger compared through cash at minute ends; accounts by outcome.
  Note: a customer-state section added later must join
  `CustomerStateHash`.
- **Context sizes:** chunk 15's owner reached 299k (one owner, 160 tool
  calls: the view, API, stream and CLI in one chunk); chunk 12 needed
  three owners (284k, 286k, 237k).
- **Spec D249** (d78ec76, 5a6b598): chunk 15's JSON shapes confirmed
  (frame keys by observable name; effects inline with `text`;
  `upcoming[].date` an instant; modes in the listing; omniscient
  additions; `kind` a string; the billing variant); no conflict with
  ux-writer's handoffs. **Spec D250** (d93aa63): chunk 14's calls
  confirmed; §12 corrected (the ledger compared through cash at minute
  ends). Driver's slip: d78ec76 (my log commit) carried spec-writer's
  in-progress §11.1 edits; nothing lost.

### Wave 4 gate (2026-12-10, armenelos)

- `make lint test` (pipefail): pass, no failing test. `make generate`, then
  `git diff --exit-code`: clean. Golden replays (check mode): pass.
  `doc-ids lint spec`: 0/0. `doc-get lint plan`: 22 chunks, 0
  unresolved. first-server's report: identical.
- **M1** (`make bench`, AMD Ryzen 5 PRO 8640HS, Go 1.27.5): 224.9 ns/tick,
  0 allocations (wave 3: 232.6).

### Wave 4 sync and report

- **Sync** (documentalist, 714fdab): the chunks' STABLE ARCHITECTURE
  revisions applied (`entity_actions_listing`, `module_availability`,
  `entity_validation_report`, `specification_observable_names`); unexpected
  drift revised, kept STABLE for G11 (`api_registry_entry_interfaces`,
  `api_entry_state_access`, `api_game_reads`, `module_registry`,
  `entity_parameter_specification`, `entity_scenario`,
  `entity_scenario_finding`, `specification_state_encoding`,
  `specification_scenario_canonical_json`,
  `specification_author_stop_conditions`, `module_simulation`,
  `module_content`, `module_ledger`, `module_live_driver`,
  `module_validate`, `module_view`); nine captures DRAFT → REVIEW; the
  not-yet-streamed mark removed (D229 ends); tags placed in 20 files.
  Five bloated atoms flagged, not split.
- **For G11:** twelve STABLE BUSINESS proposals, nine on the Contract's
  surface (`rule_one_action_per_box_or_rule_per_tick`, `req_validator`,
  `rule_felt_or_unnoticed_by_ablation`, `rule_validator_report_contents`,
  `req_blocking_wait`, `rule_unavailable_actions_absent`, `req_live_play`,
  `rule_registry_entry_contract`, `rule_validator_reference_checks`); one
  PATCH 0.1.2 → 0.1.3 covers waves 3 and 4. Spec calls D246–D250.
- **Open, to spec-writer on wave 5's branch:** the settle-level warning
  skips segments inactive at the start (`!f.Active`,
  internal/validate/warnings.go); the DRAFT rule doesn't say so.
- No dependency changed: no security check.
- **Merged into `main`** by the driver (spec D186).

## Wave 5 (started 2026-12-10)

Branch `v0.3-w5`, cut from `main` at 72ab6dc. Chunks 16, 17, 18, 19, 20
(17–20 after 16); κ = 2. From this wave the gate adds `make e2e`
(Chromium and Firefox), the lockfile check and M3.

- **Spec D251** (49ce17f): the settle-level warning covers segments
  active at the start only (code right).
- **ux-writer** (01bee5a, ux D134–D136, ux-critic ALIGNED): effect
  sentences shown as the server writes them (amounts not reformatted);
  D249/D246 confirmed; the Watch field leaves out inactive segments'
  observables.
- **Spec D252** (ed1696c): an added objective's sentence worded as the
  player view words objectives; **follow-up 8231e70** (coding-executor,
  fa44754): `add_objective`'s sentence per kind and mode (32 cases;
  `registry.Names.SegmentKind`); nine unworded combinations chosen by the
  executor (defaults "at the end of the game" / "throughout the game";
  `customers_lost_at_most` with `on` reads "by <date>").
- **Preflight** (documentalist, c917339): 16 and 19 PROCEED; 17, 18, 20
  PROCEED-WITH-SIGNOFF-PENDING. Captures W5-a:
  `specification_ui_v03_store_slices`, `specification_ui_notice_wording`,
  `specification_ui_v03_formats`; `specification_ui_connection_reads` and
  `ui_game_screen_regions` revised. D251's atom rewording included.
- **Plan v14 and spec D253** (c1f97fe): chunk 16–20 lines corrected
  (17 owns GameView, NoticesStrip, speed, refusals; 20's "status" not
  "progress"); display arithmetic on instants is presentation; the
  preflight's five calls (signals "not yet known" before a frame; reads
  coalesce once after an in-flight one — changed from v0.2).
- ux-writer on the preflight's three design gaps: running.
- **ux-writer** (ae786c0, ux D137–D139): "not yet known" for a signal no
  frame has carried (Customers tab, the rule form's preview; MRR and
  counts fall back to the state); re-reads coalesce in the connection
  flow; the frame wording fixed; D252's sentence in the specimens.
  ux-critic DRIFT (two findings), both fixed; recheck asked. New state
  for the owner's specimen review: "not yet known"
  (`specimens/customers-v03.html`).
- **Chunk 16** merged (e782477; 73167ba): every v0.3 notice kind worded
  from its fields (13 kinds, fallbacks to the server's text); the
  glossary check passes against the lexicon; the store reduces the six
  golden streams, figures read under their observable names; reads
  coalesce (D253). Web 444 tests. Touched NoticesStrip.vue and
  actions.ts (one line each; chunk 17's files). Sent to ux-writer: the
  glossary's "recurring expense" and "run until" rows differ from the
  lexicon, and "recurring expense" ("paid on the 1st") conflicts with
  v0.3's last-working-day payroll.
- **ux-writer** (9629cee, ux D140 correction, D141 delegated; ux-critic
  ALIGNED after one DRIFT): "recurring expense" reworded (payroll on the
  last working day), and billing, billing date, subscription,
  subscription revenue reworded to v0.3's money timing, in the lexicon
  and the glossary handoff; "run until" was a stale handoff row; the
  handoff gains the 17 rows v0.2 shipped; the frozen v0.2 glossary
  handoff corrected to match what shipped. **For chunk 20:**
  `web/src/glossary.json`'s `definition` of `billing`, `billing date`,
  `recurring expense`, `subscription`, `subscription revenue` replaced
  verbatim from the root glossary handoff.
- **Chunk 18** merged (80f008c; 17cbb1d): eight segments lay out without
  overlap at 1280×720; an activated segment appears with its line (e2e,
  with axe); an unlocked size is offered in box details. One-segment
  layout unchanged. Outside its Files: `Line.vue`, and `Clock.vue` — the
  axe scan found a pre-existing `label-content-name-mismatch` on the
  "+n" button (three or more segments); its name now starts with the
  visible "+1" (for ux-writer to confirm at the design freeze).
- **Chunk 17** merged (07aab2c; 35df554): the e2e accepts one offer and
  lets one lapse on `ui-offers`; parity (answer buttons = the listing's
  offer entries) in each state; axe and CSP pass; offers, parity and
  speed specs pass on Chromium and Firefox. Bundle 342.34 kB (109.73 kB
  gzipped). Two details the design leaves open: the listing-error line
  only when an offer is open; answered-terms toggles kept per game
  screen.
- **Chunk 19** merged (1bcb7db; e76dd26, and a50113e fixing chunk 17's
  test fixture): the e2e shows an account's outlook turning at risk, the
  next 30 days (10 then "Show all 15"), receivables, both due days on
  the costs tab; axe clean; web 489 tests. **Three defects found in
  merged code** (sent to spec-writer): a `renewal_upcoming` at tick 0 is
  journaled after `game_started` and dropped by the UI's cut-off (the
  e2e moved its notice to 00:05); zero-amount hosting rows in
  `upcoming` (MS §9.6: no row for 0); the invoice payment row's label
  (server "Brightbooks", §9.6 "<account>, invoice of <date>").
- **Spec D254** (f09f467): tick-0 notices journaled at game creation with
  `game_started` (guard: goldens byte-identical); upcoming rows rounding
  to 0.00 dropped; the upcoming invoice row's label is the account's
  label (the code right; §9.6 reworded). Fixes 1 and 2 dispatched to a
  coding-executor.
- **Fix 5376e47** (coding-executor, ef960c9; D254): `sim.New` runs an
  `opening()` step that journals tick 0's start-time notices with
  `game_started`; tick 0's step applies only actions; a tick-0 state
  restores only as `New`'s game; upcoming rows rounding to 0.00 dropped
  (`money.Amount.RoundsToZero`). Goldens byte-identical; go 1089,
  web 489, customers e2e pass. For the sync: `api_session` says `New`
  journals `game_started` — also tick 0's start-time notices.
- **Chunk 20** merged (8640ac5; 20a ba3da24, 20b 072bb4c; d7754f6 the
  home spec's scenario list after chunks 19 and 20): a two-segment
  briefing with objectives worded by their period; the `during`
  objective's status on the rail and the result; the result with a lost
  account matching `archgm game result --json`; a rule on tickets and on
  a segment's MRR. The UI applies no default mode (an objective without
  one reads as an unknown kind). Noted for ux-writer: the rule form's
  customers now line reads "Now: 10" where the design says "Now: 10
  customers" (v0.2's text, outside the chunk).

### Wave 5 gate (2026-12-10, armenelos; coding-executor)

- `make lint test`: pass (Go 23 packages, web 504). `make generate`
  clean. Golden replays: pass. `doc-ids lint spec` 0/0; `lint plan` 22
  chunks, 0 unresolved. `make check-lockfile`: pass (287 packages).
  first-server's report: identical. `make e2e` Chromium and Firefox: first
  run 167 passed, 2 failed; after two test-only fixes **169 passed, 7
  skipped, 0 failed**.
- **Fixes:** 6630eea (harness spec's scenario list lacked the four new UI
  fixtures); dc60578 (chunk 20's rule-on-a-signal test crashed Firefox
  159 through Playwright's label engine — ISS-001's crash without axe; the
  test reads the select by CSS; ISS-001 updated).
- **M1** 227.4 ns/tick, 0 allocations (`archgm bench` 238.6 ns/tick, six
  weeks 0.866 s). **M3** 125,871 B gzip (JS 116,418, CSS 9,182, HTML
  271), 12.0% of 1 MiB, +16,899 on wave 4. **M4** (opt-in
  `web/tests/measure/`, 1440×900, 5 min at x10,000 on `ui-accounts`):
  Chromium 159.0.8154.6 and Firefox 159.0 both x10,000, lag sawtooth
  within ~1,000 game s never growing (no backlog), one stream, no
  reconnect, longest frame gap 16.8 / 17.3 ms, no long task (Chromium).
- **Driver's call** (delegated): M4 ran on `ui-accounts` because v0.3's
  reference scenario (`v03-reference`) comes with chunk 21; M4 is rerun
  on it at the release gate.

### Wave 5 sync and report

- **Sync** (documentalist, 69968b5): W5-a's five captures DRAFT → REVIEW;
  unexpected drift revised, kept STABLE for G11 (`module_simulation`,
  `specification_snapshot_validity`: D254's opening step); rewordings
  (`rule_ui_holds_no_rule`, `rule_end_of_game_result`, `api_session`,
  `req_offers`, `req_ui_alert_rules`); three tags placed.
- **For G11:** four STABLE BUSINESS proposals
  (`rule_unavailable_actions_absent` and `rule_alert_condition_forms` on
  the Contract's surface, inside the PATCH 0.1.3 of waves 3–4;
  `rule_absent_data_is_data`, `rule_tick_processing_order` not).
- **ux-writer** (ce4bb5a, ux D142–D143, ux-critic ALIGNED): the clock's
  "+n" name confirmed, its tip hidden from assistive technology (code);
  the rule form's now line carries its unit (code, chunk 20's defect).
  UI follow-up dispatched (coding-executor).
- **For the release sync** (spec-writer, no spec change; MS §14 covers
  it): `req_ui_game_screen` and `rule_ui_shows_result_at_end` take
  v0.3's content (offers, segments, accounts, signals, receivables, the
  next 30 days, objectives' periods, unlocks; the result's per-segment
  figures and accounts).
- No dependency changed (`npm ci`, 0 vulnerabilities): no security check.
- **UI follow-up e0e6e93** (coding-executor, bd3e522): the clock's "+n"
  read once (no description); the rule form's now line with its count
  noun ("Now: 10 customers"; "Now: 1 account" for a contract segment's
  customers observable, as the map and Customers tab count them);
  unused `offeredObservables` removed. Web 505; alerts and map e2e on
  Chromium and Firefox 37 passed. Noted: an observable for a box the
  game lacks would be offered under "Other" (none exists today).
- **Merged into `main`** by the driver (spec D186).

## Wave 6 (started 2026-12-10)

Branch `v0.3-w6`, cut from `main` at 59be526. Chunks 21, 22, 23 (23
after 22 and wave 4's validator); κ = 2. No captures.

- **Preflight** (documentalist, 96daba6): 21 PROCEED; 22 and 23
  PROCEED-WITH-SIGNOFF-PENDING (STABLE user stories off the Contract).
  New DRAFT `rule_playtester_answers_offers` (MS §13, missed at
  ingestion). Plan corrections and DC-W6-1 (the playtest skill's step 5
  gains the `offer` reason), DC-W6-2 (tuning notes by billing model) sent
  to spec-writer.
- **Plan v15 and spec D255** (706bba8): chunks 21–23's Files, Atoms,
  Revisions and chunk 23's recording command; DC-W6-1, DC-W6-2 and the
  generated reference's growth confirmed.
- **Chunk 22** merged (c33e4a3; b2f55be): the v0.3 example validates
  with no warning (idle lost, healthy won; lines played on the author
  path); generated files match; the player reference names every v0.3
  action, observable and notice (new test). Noticed outside its files,
  for a follow-up: `archgm game state`'s short text shows no tickets,
  `social` or segment MRR; an offer's multi-line terms print unindented;
  the catalogue's `self_serve` still says "the one segment of a v0.1
  scenario".
- **Chunk 21** merged (f0906e5; 4ee4cf8): six new golden cases replay in
  check mode, recorded only by their own filter; existing golden and
  whole-game files byte-identical. **M2** (armenelos): 1315.6 ns/tick
  (budget 5 µs), eight-week idle run 6.37 s (30 s), full validation
  22.5 s wall (3 min); `BenchmarkTickV03Reference` 1610 ns/op, 7
  allocs/op (no allocation budget for v0.3). The reference scenario
  avoids bass, remembered_hazard, anniversary and offer `requirements`
  because every valid fixture seeds the scenario package's fuzz test
  against its stand-in registry (sent to spec-writer). Web tests adapted
  to the new golden streams (517).
- **Spec D256** (48ff934): the reference scenario meets MS §15.1 as
  built; M2 stands. The richest-model reference is open question O22 for
  v0.4 (grow the stand-in registry or decouple the fuzz seeding).
- CLI text follow-up dispatched (coding-executor): `game state` shows
  tickets, `social` and a segment's MRR; offer terms indented; the
  catalogue's `self_serve` wording.
- **CLI text follow-up** merged (94f845b; fc4208a): `game state` and
  `author state` print a segment's MRR and tickets and `social` (signals
  read from the history's last minute sample; `nodata` before the first
  minute ends); offer terms indented; `self_serve`'s wording for v0.3.
  Go 1081 passed; goldens and first-server unchanged.
- **Chunk 23** merged (6c334e8; 23a bc9de6e, 23b e0a496b): the three
  scenarios validate (`two-time-zones`, `launch-week`: one warning each,
  `runway_longer_than_game`, explained; `big-deal`: none); each
  playtest viable, won blind in game 1 (USD 0.74, 0.57, 0.86); three
  whole-game references recorded by the new-cases-only command. G10
  figures in its report (to the release gate's calibration record):
  a contract outage costs nothing in the game and lands on the renewal
  draw (0.895 at +2 min to 0.328 idle); launch week's idle line −60
  customers and GBP 1,646.53; the big deal's saturation bankrupts before
  the net-60 invoice pays. Found: ISS-002 (validator compares counts at
  the wrong instant when a game ends on a renewal tick, Medium),
  ISS-003 (healthy run's overall Apdex "none" with several segments,
  Low); `first-server`'s two whole-game cases fail in check mode on the
  wave branch before this chunk (the release gate re-records them for
  v0.3's fields; to be shown to be only those). Teaching notes:
  `two-time-zones` crash seen first as `app.cpu` no data, not tickets;
  `launch-week`'s flash crowd unfelt by a player who resizes at once.
- **`first-server` whole-game diagnosis** (coding-executor, no commit):
  the only differences are added fields; every value the committed
  files held is unchanged (same end, same notices, 1028 and 1042 stream
  lines). Added: the result's `segments[].kind`, `won_acquisition`,
  `won_push`, `won_offer`, `omniscient.reputation`,
  `omniscient.segments[].remembered`; each frame's `<segment>.mrr`,
  `<segment>.tickets`, `social` and four omniscient observables;
  `hello`'s observables 42 → 49, appended. Failing since chunk 15 (wave
  4, 72ab6dc): the wave gates do not run the whole-game set (by hand
  only), so it went unseen. The release gate re-records it; its check
  `gainsOnlyTheAddedFields` against v0.1's hashes then decides.
- **Fixes** merged (dc0b224; coding-leader): ISS-002 fixed (e573231;
  both runs compared at the same tick; new fixture `ends-on-renewal`;
  `two-time-zones`' `sydney-morning` now reports 1 customer lost, as
  expected); an offer-locked size left out of the player view until a
  box has it (461accb; narrow reading of `req_player_view`, broader one
  to the owner); a contract segment's state line names accounts, not
  "0.00 a month" (3581322); history after the game ends is the 14-day
  retention by design. ISS-003 stopped as a spec gap (MS §12 makes the
  overall figures null for several segments): the driver took the
  text-only option, "none (see each segment below)", sent to an
  executor; both calls to spec-writer to record. make lint test clean;
  goldens byte-identical; `first-server`'s report identical.
- **Spec D257** (69ca5db): ISS-003's text-only wording and the narrow
  reading of offer-locked sizes; the broader reading is open question
  O23. **ISS-003** fixed (27f3661; 0b990e5), its file removed.
- **Gate** (driver, armenelos, AMD Ryzen 5 PRO 8640HS, Go 1.27.5,
  2026-12-10): `make lint test` pass (web 517); `make generate` clean;
  golden replays pass, unchanged; `doc-ids lint spec` 0/0; plan lint 22
  chunks, 0 unresolved; `first-server`'s report identical; lockfile
  check passes; `make e2e` Chromium and Firefox 169 passed, 7 skipped.
  **M1** 233.3 ns/tick, 0.846 s (BenchmarkTick 225.3 ns, 0 allocs).
  **M2** `v03-reference` 1291.9 ns/tick, eight weeks 6.251 s
  (BenchmarkTickV03Reference 1290 ns, 7 allocs). **M3** 125,840 B gzip
  (−31 on wave 5).

### Wave 6 sync and report

- **Sync** (documentalist, 1328f13): STABLE ARCHITECTURE revised and
  kept STABLE for G11 (`specification_golden_layout`,
  `specification_generated_references_layout`, `module_view`); D255–D257
  applied to DRAFT and REVIEW atoms (`req_player_view`,
  `entity_state_document`, `rule_validator_report_per_segment`,
  `req_performance_budget_customers_in_depth`,
  `specification_v03_view_documents`). G11 proposals:
  `user_story_game_master_writes_a_scenario` by billing model (off the
  Contract); a sentence added to wave 4's `rule_validator_report_contents`
  proposal (inside PATCH 0.1.3). DRAFT atoms the owner could confirm:
  `rule_playtester_answers_offers`, `req_customer_scenarios`,
  `req_performance_budget_customers_in_depth`.
- **Drift found and fixed:** the CLI text follow-up (94f845b) broke
  `req_player_cli` (Contract §5: one HTTP request per command) by
  reading tickets and `social` from history. The driver ruled option
  (a), keeping the Contract: 713d38c (7bed78f) drops them from the state
  text (read with `history`); one request again, tested. Documentalist
  667e816 aligned `specification_v03_view_documents`. The driver's
  follow-up brief caused it: a brief that adds output to a player
  command checks `req_player_cli` first.
- **Cost:** 14 agents, 667 tool calls, 67.5M tokens in / 413k out, max context 364k, $32.15 at API prices
- **Merged into `main`** by the driver (spec D186).

## Release gate (2026-12-10)

Branch `v0.3-rg`, cut from `main` at a9c08e6.

- **Gate** (coding-leader; 962268e engine 0.3.0 in 41 files and nothing
  else; 6bfbb85 the whole-game re-record, first-server's two cases
  gaining only v0.3's fields, checked leaf by leaf and against v0.1's
  hashes; f5cf766 M4 and H1; b3b079d release notes). `make whole-game`
  passed (validate 4, replay --verify 9, golden 5, fuzz 2, bench 4, the
  image 19 MB playing first-server to "Won" on Chromium and Firefox).
  M1 218.7 ns/tick (0.793 s); M2 1,241.5 ns/tick (6.007 s; validation
  22.9 s); M3 125,895 B; M4 on `v03-reference` 5 min at x10,000, no
  backlog, no reconnect, longest frame gap 16.8 ms (Chromium) and
  17.3 ms (Firefox). H1 keyboard-only: pass on every screen, both
  browsers. MS §18: items 1–12 met (7's specimen review G7 not done);
  G6–G9 and H2 not done in this run. Final checks: make lint test,
  e2e 169/7, lockfile, generate clean.
- **Spec D258** (the gate's calls) and **D259** (the archive,
  `v0.3-built`, partial: G6 open), 1bf49a6; plan v16.
- **Design freeze** (ux-writer, d7cf4ea): `ui_ux/versions/v0.3/`; ux
  D142, D143 and H1's two notes checked against the build; the
  specimens stay at the root for G7.
- **Release sync** (documentalist, e2d4478): `req_ui_game_screen` and
  `rule_ui_shows_result_at_end` carry v0.3 (DRAFT);
  `specification_golden_layout` revised, kept STABLE.

### For the owner: the consolidated G11 list (documentalist, e2d4478)

41 STABLE BUSINESS revisions proposed, none applied (no `--force`);
the exact wording is in each source report (the ingestion 25ad00c and
the wave syncs, cited per wave above).

**Status (2026-12-10): A, B, D and E applied on the owner's sign-off**
("promote the atoms"; documentalist, branch `owner-atom-promotions`):
the 41 revisions of A and B (worded from the settled spec, the DRAFT
rules carrying v0.3's behaviour and the code, the source reports'
texts not being in the repository) and `contract_arch_gm` 0.1.2 →
0.1.3, the one PATCH also covering v0.2's API additions; A's three
DRAFT surface atoms and E's six promoted to STABLE; D's 30 ratified as
they stand. **C stays open** (D246's alert evaluation points, O23).
The rest of G6, the review of the delegated calls, is not done.

**A. On the Contract's surface (21), all covered by the one PATCH
0.1.2 → 0.1.3** (each widens a guarantee): `rule_supported_topology`,
`req_scenario_structure`, `rule_scenario_canonical_json` (could be no
bump), `req_simplest_catalogue`, `rule_segment_traits_are_models`,
`rule_event_declares_felt_or_unnoticed`,
`rule_event_timing_fixed_or_windowed`, `rule_objective_customer_count`,
`rule_objective_keep_cash_above`, `rule_objective_survive` (refuses
fields v0.1 never had), `rule_registry_entry_contract`,
`req_validator`, `rule_felt_or_unnoticed_by_ablation` (v0.1 verdicts
unchanged), `rule_validator_report_contents`,
`rule_validator_reference_checks`,
`rule_one_action_per_box_or_rule_per_tick`, `req_blocking_wait`,
`req_live_play`, `rule_unavailable_actions_absent`,
`rule_alert_condition_forms`, `rule_observables_granted_by_sensors`
(optional). The same PATCH lists any v0.3 DRAFT surface atom promoted
(`req_player_view`, `rule_notice_kinds`, `rule_end_of_game_result`).

**B. Off the surface (20):** `req_run_an_online_service`,
`req_customer_model`, `req_economy`, `req_flow_model`,
`rule_seeded_random_streams`, `rule_whole_customers_through_accumulators`,
`rule_availability_three_layers`, `rule_tick_processing_order`
(cumulative over waves 1–5), `rule_customers_pay_in_advance`,
`rule_billing_on_the_first` (optional), `rule_validator_warnings`,
`req_performance_budget`, `rule_customers_not_won_tracked`,
`rule_ledger_append_only`, `rule_slow_layers_read_minute_integrals`,
`rule_objective_status`, `req_winning_and_losing`,
`rule_absent_data_is_data`, `user_story_game_master_writes_a_scenario`,
`user_story_playtester_plays_a_scenario`.

**C. The owner's choices:** alerts judged at minute ends or at every
cash movement (D246); O23, which sizes the player view lists (D257).

**D. STABLE ARCHITECTURE revised under the delegation, kept STABLE
(30), for ratification:** `specification_state_encoding`,
`api_flow_step`, `module_ledger`, `entity_ledger_entry`,
`module_simulation`, `module_content`, `api_registry_entry_interfaces`,
`module_customer_segment`, `entity_customer_minute_inputs`,
`specification_observable_names`, `entity_parameter_specification`,
`module_validate`, `entity_flow_minute_integrals`, `entity_scenario`,
`entity_validation_report`, `api_game_reads`, `module_view`,
`module_rng`, `specification_alert_conditions`,
`specification_author_stop_conditions`, `entity_scenario_finding`,
`api_entry_state_access`, `module_registry`,
`specification_scenario_canonical_json`,
`specification_generated_references_layout`, `entity_actions_listing`,
`module_availability`, `module_live_driver`,
`specification_snapshot_validity`, `specification_golden_layout`.

**E. DRAFT atoms ready to confirm:** `rule_golden_replays`,
`req_performance_budget_customers_in_depth`, `req_customer_scenarios`,
`rule_playtester_answers_offers`, `req_ui_game_screen`,
`rule_ui_shows_result_at_end`.

- **Merged into `main`** by the driver (spec D186). Not released: G6–G9
  and H2 are the owner's.
