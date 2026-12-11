# Decisions log

Append-only. Look an entry up by its ID; never read the log whole. New
numbers come from `doc-ids next spec D`. Archived IDs keep their meaning
and are never reused or renumbered.

**Archived:** D1–D167 (v0.1, settled and built) in
[archive/v0.1/decisions-D1-D167.md](archive/v0.1/decisions-D1-D167.md);
where each now lives: [archive/v0.1/README.md](archive/v0.1/README.md).
D168–D175 (v0.1's last rulings, applied) in
[archive/v0.2-built/decisions-D168-D175.md](archive/v0.2-built/decisions-D168-D175.md);
where each now lives: [archive/v0.2-built/README.md](archive/v0.2-built/README.md).
D176 was never issued.

The entries below are v0.2's rulings, kept live for the owner's end
review (v0.2's plan gate G11). D84–D95, D104–D107 and D132–D133 were
taken on branch `v0.2-prep` before v0.1 closed and merged here on
2026-12-09. In them, "MS" and "MS v0.2" are the
[v0.2 master spec](versions/v0.2/master-spec.md), "v0.1 MS" is the
[v0.1 master spec](versions/v0.1/master-spec.md) (authoritative for
everything v0.2 does not change), and "plan" is the
[v0.2 build plan](versions/v0.2/build-plan.md).

- **D84 (2026-12-08): v0.2's scope: a browser UI for v0.1's game, and
  only the server additions it needs.** No new mechanic, action or
  component; no architecture editing, omniscient view, post-mortem,
  sound, mobile layout or second language. Under the owner's delegation
  of v0.2's preparation. Call V1. Now in: [ui.md](ui.md) §1.
- **D85 (2026-12-08): closing the UI leaves the game, through a lease.**
  The UI joins with a lease held by its stream; 30 s after the last such
  stream closed, the server leaves the game. Rejected: a `leave` sent on
  page close (lost on a crash or a killed tab) and leaving on any
  subscriber's absence (a watching tab would keep the game). Closes O8.
  Call V2. Now in: [ui.md](ui.md) §3.5, §4.
- **D86 (2026-12-08): a firing alert reaches the UI player on screen,
  everywhere, without colour alone,** with one action to acknowledge, a
  map mark on its box and a count in the tab's title; no sound or desktop
  notification in v0.2. Closes O4. Call V3. Now in: [ui.md](ui.md) §3.4.
- **D87 (2026-12-08): `archgm serve` serves the UI, embedded behind a
  build tag,** with a strict CSP and `frame-ancestors 'none'`; not in
  playtest mode; development through a proxy that rewrites `Host` and
  `Origin`. Rejected: an allowed-origins list in the server. Call V4.
  Now in: [ui.md](ui.md) §2.
- **D88 (2026-12-08): v0.2's server additions:** a scenarios listing, a
  fuller games listing, a `costs` block and each segment's UTC offset in
  the player view, the join lease, business-figure history if missing;
  all additive, `api` stays 1. Calls V5, V6. Now in: [ui.md](ui.md) §4.
- **D89 (2026-12-08): a game another client is playing opens
  read-only in the UI (watching),** with no control that changes it; the
  tab holding the lease plays. No take-over. Call V7. Now in:
  [ui.md](ui.md) §3.6.
- **D90 (2026-12-08): the UI holds no game rule:** it formats what the
  server sends, its API types are generated from `schema/`, and it
  re-reads the journals on every (re)connection. Call V8. Now in:
  [ui.md](ui.md) §3.8, §4.
- **D91 (2026-12-08): the map lays itself out along the journey;** no
  positions in the scenario format until v0.7 decides; dots decorative
  in v0.2 (C27). Call V9. Now in: [ui.md](ui.md) §3.3, §5.
- **D92 (2026-12-08): desktop browsers from 1280×720, WCAG 2.2 AA,
  English with one message file, projection legibility,** and a live
  stream followed at x10,000. Call V10. Now in: [ui.md](ui.md) §7.
- **D93 (2026-12-08): on-screen definitions of the game's terms,** from
  a glossary file checked against the lexicon. Call V11. Now in:
  [ui.md](ui.md) §6.
- **D94 (2026-12-08): personas settled v2 for v0.2:** contexts of use
  made concrete (U1's laptop and class, U2's projector), a current
  alternative per persona, phones and tablets a non-target, and the
  projector against the owner's dark direction a tension the design
  resolves inside that direction. Call V12. Now in:
  [personas.md](personas.md).
- **D95 (2026-12-08): the UI's stack and supply-chain rules,** from the
  dependency preflight: Node 26 LTS, npm 12 (not pnpm: npm 12 blocks
  install scripts and has a minimum release age, without another tool),
  Vue the only runtime dependency, charts in hand-written SVG, a CSP with
  no `unsafe-*`. TypeScript stays on 6.x (7 breaks vue-tsc and
  typescript-eslint). Calls V13, V14. Now in: MS §6, §11.2; plan G3.
- **D104 (2026-12-08): the documents' fields the UI needs, settled from
  ux Q8–Q17:** frames with `samples` and `nodata_minutes` (`null` only
  for "no data"), per-segment counts and objective statuses in frames,
  the scenario text, run-until bound and actions in progress in the
  state, alert and result fields, journals' `n` and exclusive `since`,
  RFC 3339 run-until instants, `no_such_game`, a `created` time. A game
  being played stays deletable through the API (rejected: refusing it
  server-side, a v0.1 change for a case the UI never offers). Call V15.
  Now in: MS v0.2 §8 item 8; O11 (e).
- **D105 (2026-12-08): v0.2's added fields and the golden replays.**
  Checkpoints (state hashes) stay identical; the expected `result.json`
  and `stream.ndjson` may gain only MS v0.2 §8's fields, re-recorded in
  the chunk that adds them, with a test that they equal the old files
  once those fields are removed. A presentation change, not a model
  change (v0.1 MS §15.3): no reference solution re-recorded. Found by
  the plan's review. Call B6. Now in: MS v0.2 §5, §12, §14 item 3; plan
  chunk 3.
- **D106 (2026-12-08): the v0.2 build plan is approved** (v3), under
  the owner's delegation of v0.2's preparation, after a reviewer's
  REJECT (fixed: D105, wave 2's edges) and OKAY, its should-fix items
  applied. The owner's end review (plan G11) may still change any call;
  wave 1 waits for v0.1's release (G4). Call B1. Now in:
  [versions/v0.2/build-plan.md](versions/v0.2/build-plan.md).
- **D107 (2026-12-08): three wording points from the ingestion's
  refinement.** The UI re-reads the journals from the tick before the
  last it holds and drops repeats by `n` (a drop may cut a tick's
  messages); ledger entries keep v0.1's `description`, not a new
  `label`; every refusal of a request with body fields names the field
  in `path`, not only the alerts'. Now in: MS v0.2 §7.8, §8 item 8;
  plan G2.
- **D132 (2026-12-08): the owner approves v0.2's design calls and
  rules that v0.2 starts only once v0.1 is concluded.** Reviewing the
  component specimens (ui_ux b2e2ecf), the owner found no obvious
  defect ("for v0.2 it lays the groundwork quite well") and agreed to
  approve the design calls X1–X15; the spec calls V1–V15 (V16 came
  after) and plan calls B1–B6 stay open for the end review, silence
  rule unchanged. Plan gate
  G4 is now the owner's ruling, not only the plan's. Now in:
  [versions/v0.2/review.md](versions/v0.2/review.md) §1c; plan v4, G4.
- **D133 (2026-12-08): the UI words notices from their kind and
  fields; creating a game has named refusal codes** (ux Q18). Notices
  carry `fields` (the engine's own, canonical values) beside `message`;
  the UI formats them as the rest of the screen, `message` the fallback
  for an unknown kind. Rejected: the engine writing display text (one
  sentence cannot serve terminal, agents and screen; presentation in
  the engine), and the UI parsing `message`. Create adds
  `no_such_scenario`, `invalid_scenario`. A v0.1 point, not a v0.1
  change: O11 (f). Call V16. Now in: MS v0.2 §7.3, §7.9, §8 item 8.
- **D177 (2026-12-09): v0.2's server additions keep every v0.1 name and
  meaning; `api` stays 1 and `contract_arch_gm` only grows** (O19, G5).
  A notice keeps `text` and its `fields` list; the speed reason `alert`
  (and `ended`) stay; `since` stays inclusive, entries gain `n`; v0.1's
  `invalid_params` (paths `until`, `rule`, `scenario`) and
  `internal_error` (a scenario that does not load) stay, an `until` at
  or after the end is accepted; an action keeps `up_at`. Renaming would
  break the command line, the agents and a STABLE contract for no
  player gain. Reverses D133's create codes. A path outside `/v1/`
  answering the UI page is MS §6, outside the API. Call V17. Now in:
  MS v0.2 §5, §8; plan v6, chunks 3, 4, G12.
- **D178 (2026-12-09): no `company` in v0.2.** The scenario format has
  none and v0.2 does not change it (MS §5); its briefing names the
  company. Rejected: an optional scenario field (a format change for a
  label). Call V18. Now in: MS v0.2 §7.1, §8 items 1, 8; plan G12.
- **D179 (2026-12-09): the launcher records the playtest's cost in
  v0.2's wave 1, as a chunk of its own** (O18, D168): Claude Code's
  closing JSON record's `total_cost_usd` into `summary.json`, `null`
  when absent. Go only, no Node. Call B7. Now in: MS v0.2 §2, §11.5,
  §14 item 12; plan v6, chunk 18.
- **D180 (2026-12-09): O11 closed by G5's read of v0.1's code.** The
  stream starts afresh at `seq` 1 and ignores `Last-Event-ID`; v0.2
  builds no resume (the UI re-reads the journals, MS v0.2 §7.8). The
  recurring expenses, overdraft, business history, `no_such_game` and
  segments' `utc_offset` ship; the rest of MS v0.2 §8 is chunks 3, 4
  and 5. Now in: plan v6, G5, chunks 3, 4.
- **D181 (2026-12-09): five UI pins stepped back to versions past the
  7-day release age** (G3's re-run, the wave driver taking
  security-advisor's advice; none is a security fix): `vue` 3.5.46,
  `vite` 8.4.1, `vue-tsc` 3.3.14, `typescript-eslint` 8.74.0,
  `prettier` 3.10.1. Call B8. Now in: plan v6, G3's pins.
- **D183 (2026-12-09): the owner's ruling: v0.2 builds on Node 26.14.0
  until the 2026-12-09 security release's 26.x patch is published**
  ("i allow you to work on the currently installed version of node…
  it's only a security patch"; "if need be install node 26"). The owner
  accepts the risk (26.14.0 treated as affected, HIGH, no CVE IDs yet);
  the patch then lands in one small change, before the release gate.
  Now in: plan v8, G3's pins, G3, G7, G8, G13;
  [versions/v0.2/review.md](versions/v0.2/review.md) §4.
- **D184 (2026-12-09): the lockfile check gains an install-script
  exemption list; scoped `overrides` named by a dependency check are
  allowed.** The wave driver's call under the owner's delegation of
  v0.2, on security-advisor's vetting: `fsevents` 2.3.3 (`vite`'s
  optional macOS watcher) is exempted by name, version and integrity;
  two scoped overrides clear four medium findings on `glob` and
  `minimatch`. Rejected: a platform-wide exemption (too broad), an
  `overrides` stub for `fsevents` (a new dependency). Call B9. Now in:
  MS v0.2 §11.2; plan v9, G3, G3's pins, chunk 1.
- **D185 (2026-12-09): the E2E fixture's interface is fixed in the
  plan, and the UI test scenarios get their own root
  `testdata/scenarios/ui/`.** Under the owner's delegation, on the
  wave 2 preflight: test tooling stays out of ATD, so the plan states
  the interface chunk 10 builds on; four scenarios, `ui-quiet` with
  `more_locked` false. Rejected: `ui-*` beside `valid/` and `invalid/`
  (listed as broken folders). Call B10. Now in: plan v10, chunk 8.
- **D186 (2026-12-09): the wave driver merges each v0.2 wave into
  `main` once its gate passes, and removes the merged worktrees and
  branches.** The wave driver's call under the owner's delegation of
  this run (owner unavailable), on the owner's standing instruction for
  it. Rejected: waiting for the owner to merge and remove, as until
  wave 2. The owner still pushes `main` (G9). Call B11. Now in: plan
  v14, Workflow deltas.
- **D187 (2026-12-09): the game screen has four modes only** (playing,
  watching, ended, reconnecting); the design's other cases (waiting,
  game left, unreachable, loading) fold into watching or reconnecting.
  The wave driver's call under the owner's delegation of this run
  (owner unavailable), on wave 3's preflight (W3-a). Rejected: more
  mode values. Call B12. Now in: plan v12, chunk 11.
- **D188 (2026-12-09): chunk 11's game store reads the games listing
  on each connection for the live status, and re-reads the state on
  every firing alert.** "Stopped" is in no state document, and a hold
  at x1 sends no speed message. The wave driver's call under the
  owner's delegation of this run (owner unavailable); the atom
  `entity_ui_game_store` revised at the wave sync. Rejected: a server
  addition (the API stays as v0.1 ships it). Call B13. Now in: chunk 11;
  `docs/` atom `entity_ui_game_store`.
- **D189 (2026-12-09): wave 3's design calls under delegation**, each
  the wave driver's call under the owner's delegation of this run
  (owner unavailable), recorded in full in `ui_ux/decisions.md`: ux
  D92–D93 (home's games message), D94 (taller top bar at wide), D95
  (the state re-read recorded), D97 (map node words beside the button),
  D98 (a refusal whose control left; the focus rule), D99 (segment
  focus: a click moves it to the heading, keys stay on the map), D100
  (a chart's head is its figcaption). Call X16. Now in:
  [versions/v0.2/review.md](versions/v0.2/review.md) §1c.
- **D190 (2026-12-09): wave 3's sync revisions accepted.**
  `ui_game_screen_regions` (GameView's full role, `GameBanners.vue`, the
  Customers request's activation) and `specification_ui_connection_reads`
  (the added re-reads) revised to match the code; the rail tabs'
  own liveness rule fixed in code to read `screen.live` (the atom wins);
  `specification_game_screen_modes`' ended-game exception for charts,
  revised at wave 4's preflight. The wave driver's call under the
  owner's delegation of this run (owner unavailable). Rejected: changing
  the code to GameView's narrower role. Call B14. Now in: `docs/` atoms.
- **D191 (2026-12-09): chunk 17's two STABLE atom revisions approved**
  in the plan: `rule_whole_game_checks_by_hand` gains the UI step (MS
  §12), `specification_game_image` the `web` stage and its checks. The
  wave driver's call under the owner's delegation of this run (owner
  unavailable). Rejected: holding chunk 17 for the owner's sign-off.
  Call B15. Now in: plan v15, chunk 17's Revisions.
- **D192 (2026-12-09): ux D101 taken: a failed part's Try again on the
  game screen is disabled, with a hint naming the reason, only while a
  connection is on its way** (connecting, reconnecting, unreachable);
  enabled, reading once, in Game left and Ended, charts included; the
  opening read enabled. The wave driver's call under the owner's
  delegation of this run (owner unavailable). Rejected: disabling it
  whenever not live (strands a failed part of an ended game under
  review until a reload). Call X17. Now in: atom
  `specification_game_screen_modes` (b3d3128); code, the D101
  follow-up (204da5e).
- **D193 (2026-12-09): chunk 15's two gaps against the design fixed in
  the wave**, not recorded as design changes: no "Not sent" on a lost
  Acknowledge in the strip, the held explanation and the resize dialog;
  attention on "+n more firing" rows. And the whole-game UI step
  restarts the app server at both firings (night-crash recovers by
  itself, but the player cannot see it). The wave driver's call under
  the owner's delegation of this run (owner unavailable). Rejected:
  asserting recovery without a restart. Call B16. Now in: wave 4.
- **D194 (2026-12-09): the accepted origins follow the accepted hosts,
  and the UI's files are served at any address** (GET/HEAD outside
  `/v1/`, not on a playtest server), so `localhost` works and any other
  address shows Wrong address. The wave driver's call under the owner's
  delegation of this run (owner unavailable). Rejected: exempting the
  files from the Origin check only (the page at another name stays raw
  JSON; at `localhost` the reads pass, the first write is refused); a
  server-written Wrong address page (a second copy of the design); a
  redirect to the public address (may be unreachable). Call V19. Now
  in: MS v0.2 §6, §12; api.md §6.
- **D195 (2026-12-09): the release gate's design calls ux D102–D105**:
  no rail, strip or banners without a game (D102); a briefing's single
  line break is a soft wrap (D103); " · last known" kept on each stat
  (D104); `th.num` right-aligned and the stage's one shrinkable column
  (D105). The wave driver's call under the owner's delegation of this
  run (owner unavailable); rejected alternatives in each ux entry.
  Call X18. Now in: `ui_ux/decisions.md` D102–D105.
- **D196 (2026-12-09): the achieved speed's x1-reads-x2 artefact fixed
  in the server, the API unchanged**; achieved lingering up to about a
  second after a speed change (frames carry it at the frame interval)
  accepted as a known limit of v0.2. The wave driver's call under the
  owner's delegation of this run (owner unavailable). Rejected: achieved
  in the speed-change message (an API change); a UI rule hiding it until
  the first frame at the new target (a rule in the UI). Call V20. Now
  in: `internal/live/pacing.go` (13c4cba); v0.2 release notes.
- **D197 (2026-12-09): `contract_arch_gm` 0.1.1 → 0.1.2 (PATCH) with
  D194's guard revision**: the `localhost` origin and the UI's files at
  any address only widen the guarantee, and v0.1 already refused a
  multi-valued Origin, so nothing breaks. The wave driver's call under
  the owner's delegation of this run (owner unavailable). Rejected: a
  MINOR bump to 0.2.0 (for a breaking change, which this is not). Call
  V21. Now in: atom `contract_arch_gm`.
- **D198 (2026-12-09): the lexicon's v0.2 gaps settled** (MS v0.2 §14
  item 11): eighteen terms the UI shows added; *run until* says "a chosen
  instant" (the UI and v0.1 §4 were right); *recurring expense* defined
  once; the UI's "More options locked" becomes "More actions locked" and
  "this action's options" its "parameters"; "no-data spell" becomes
  *gap*; *watch* as a verb kept (only naming the rule "a watch" is
  avoided); the **(engine)** mark in the legend. The wave driver's call
  under the owner's delegation of this run (owner unavailable). Rejected:
  "Metric" for the rule form's Watch field (customers and cash are
  business figures). Call V22. Now in: `docs/lexicon.md`.
- **D199 (2026-12-09): v0.2 is built, its release gate's automated
  items passed; what is closed is archived, the rest stays live for the
  owner's items** (G9, G10, G11, G13, H1, H2 still open): D168–D175 and
  O11, O18, O19, verbatim; v0.2's review register, its rulings
  (D84–D198) and every v0.2 document stay live until G11, for a later
  `v0.2` archive. Now in:
  [archive/v0.2-built/README.md](archive/v0.2-built/README.md).

**v0.3's preparation (2026-12-09, branch `v0.3-prep`).** Every entry
from D200 is a call made in the owner's stead under the owner's
delegation of this run (owner unavailable), listed for the owner's end
review in [versions/v0.3/review.md](versions/v0.3/review.md) (calls
V1–V50, B1–B3; D231, D240 unused; D259 records the archive pass). "MS v0.3" is the
[v0.3 master spec](versions/v0.3/master-spec.md).

- **D200 (2026-12-09): v0.3's scope is the roadmap's whole section,
  with named deferrals; it does not wait for v0.2's open owner items.**
  Deferred: free-to-paid conversion, a sales pipeline stock, NPS
  surveys, recovery actions (status updates, apologies, credits),
  newcomer cohorts, late payers, hosting on day 3, batch journeys.
  v0.3 builds on `main` as it is; a G11 reversal becomes a ruling
  applied then. Spec-writer's call under the owner's delegation of this
  run (owner unavailable). Rejected: waiting for G9–G13. Call V1. Now
  in: MS v0.3 §2.
- **D201 (2026-12-09): everything v0.3 adds is an addition:** scenario
  format 1, `api` 1, save format 1; v0.1's models and kinds unchanged;
  v0.1's and v0.2's golden replays keep their checkpoints (v0.3's state
  encoded only when present); engine version 0.3.0. Regenerating the
  golden replays is a ruling, not a chunk's choice. Spec-writer's call
  under the owner's delegation of this run (owner unavailable).
  Rejected: a format 2; regenerated golden replays. Call V2. Now in: MS
  v0.3 §5.
- **D202 (2026-12-09): several segments (≤ 8) and journeys (≤ 6 each)
  on one server and one database; each box one FIFO queue at its
  calls' mean service time; the read/write ratio written as journeys.**
  Journey model `journey_mix` with weights. Spec-writer's call under the
  owner's delegation of this run (owner unavailable). Rejected: per-class
  priority queues; a `writes` share on steps; more boxes (v0.7). Calls
  V3, V4. Now in: MS v0.3 §6; [flow-model.md](flow-model.md) §6.
- **D203 (2026-12-09): satisfaction model `peak_end`:** v0.1's stock
  plus a fading worst episode and grievances past a patience, giving a
  remembered satisfaction `R`; defaults ω 0.3, worst half-life 7 d,
  patience 2, grievance half-life 30 d, penalty 0.1, from a calibration
  script (one outage costs about as in v0.1; repeated short ones now
  cost). Spec-writer's call under the owner's delegation of this run
  (owner unavailable). Rejected: the research's ω 0.5 and 30 d (doubles
  an outage's cost). Call V5. Now in: MS v0.3 §7.1.
- **D204 (2026-12-09): churn model `remembered_hazard`, v0.1's linear
  form on `R`.** Spec-writer's call under the owner's delegation of this
  run (owner unavailable). Rejected: the research's exponential hazard
  (barely reacts, hard to tune, as in v0.1). Call V6. Now in: MS v0.3
  §7.2.
- **D205 (2026-12-09): segment kind `contract`:** accounts with users,
  a yearly value and a term, deciding only at renewal by a logistic
  probability of the term's mean and ending `R`, against one draw per
  renewal from the account's own stream; an outlook notice 30 days
  ahead. Spec-writer's call under the owner's delegation of this run
  (owner unavailable). Rejected: a deterministic threshold (one cliff);
  per-account satisfaction. Call V7. Now in: MS v0.3 §7.3.
- **D206 (2026-12-09): acquisition model `bass`** with signed word of
  mouth, prospects lost to bad word of mouth as customers not won, and
  a hidden company reputation damaged by social spikes. Spec-writer's
  call under the owner's delegation of this run (owner unavailable).
  Rejected: a sales pipeline stock (offers stand in). Call V8. Now in:
  MS v0.3 §7.4.
- **D207 (2026-12-09): signals without monitoring — tickets, social
  mentions, refund requests — with fixed delays, as business
  observables alert rules may watch, and coalesced notices;** trait
  `signals`, default `none` for `self_serve` (v0.1 unchanged).
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable). Rejected: drawn delays and noise; signals only as
  notices. Call V9. Now in: MS v0.3 §7.5.
- **D208 (2026-12-09): offers** (the roadmap's opportunities): an event
  kind, accepted or declined by two player actions while open, lapsing
  at a deadline; accepting applies typed effects from a new registry;
  requirements are words, checked only through objectives the offer
  attaches. Spec-writer's call under the owner's delegation of this run
  (owner unavailable). Rejected: preconditions to accept. Call V10. Now
  in: MS v0.3 §8.1.
- **D209 (2026-12-09): marketing pushes bring prospects whose trial
  visits load the service and who convert by the Apdex they meet;**
  converts join the segment's stock. Spec-writer's call under the
  owner's delegation of this run (owner unavailable). Rejected:
  newcomer cohorts with their own satisfaction; a churned-customer pool
  (O21). Call V11. Now in: MS v0.3 §8.2.
- **D210 (2026-12-09): timings `background` (a Poisson process drawn at
  load on its own stream) and `when` (once, on an omniscient
  observable's condition held for a while).** Spec-writer's call under
  the owner's delegation of this run (owner unavailable). Rejected:
  conditions on the player view only. Call V12. Now in: MS v0.3 §8.3.
- **D211 (2026-12-09): every objective takes `on` or `during`; new kinds
  `mrr_at_least`, `customers_lost_at_most`, `account_renews`.**
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable). Call V13. Now in: MS v0.3 §10.
- **D212 (2026-12-09): cash at realistic times:** a daily batch;
  anniversary billing (monthly or yearly) with customers grouped by
  billing day; contract invoices paid at net N; payroll on the last
  working day; refunds; receivables and the next 30 days in view;
  hosting stays on the 1st. Spec-writer's call under the owner's
  delegation of this run (owner unavailable). Rejected: hosting on day 3
  (v0.9). Call V14. Now in: MS v0.3 §9; [economy.md](economy.md) §5.
- **D213 (2026-12-09): the validator judges felt or unnoticed on each
  segment's whole customer state, runs an accept run per offer, and
  gains teaching warnings.** Spec-writer's call under the owner's
  delegation of this run (owner unavailable). Call V15. Now in: MS v0.3
  §12.
- **D214 (2026-12-09): performance budget:** the first scenario keeps
  v0.1's; a v0.3 reference scenario ticks in ≤ 5 µs and validates in
  ≤ 3 minutes with its runs in parallel. Spec-writer's call under the
  owner's delegation of this run (owner unavailable). Call V16. Now in:
  MS v0.3 §15.
- **D215 (2026-12-09): three new scenarios from the game master's
  briefs** (two segments and a renewal; a launch-week push on a traffic
  mix; a big deal against cash timing), validated and playtested.
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable). Call V17. Now in: MS v0.3 §13.
- **D216 (2026-12-09): O5 closed: v0.1's customer defaults stay;**
  v0.3's playtests report what outages cost, checked at its release
  gate. The one playtest so far (first-server) gave no evidence against
  them, and changing them would break v0.1's golden replays.
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable). Closes O5. Call V18. Now in: MS v0.3 §18.
- **D217 (2026-12-09): personas unchanged for v0.3, one tension added
  (a renewal's draw); the access model is not rewritten:** v0.3 adds
  player actions under v0.2's rules and no kind of user. Spec-writer's
  call under the owner's delegation of this run (owner unavailable).
  Call V19. Now in: [personas.md](personas.md) §6; MS v0.3 §3, §16.
- **D218 (2026-12-09): the UI shows v0.3 through the same rule-free
  client:** offers to answer, signals, segments and accounts, cash
  timing and objectives' periods; ux-writer designs them before any
  chunk builds them. Spec-writer's call under the owner's delegation of
  this run (owner unavailable). Call V20. Now in: MS v0.3 §14.
- **D219 (2026-12-09): an offer opening drops the speed to x1, once,
  without holding it; the wait returns with reason `offer`.** An offer's
  deadline is game time, which passes in seconds at x10,000; the player
  and the playtester must meet it. Spec-writer's call under the owner's
  delegation of this run (owner unavailable). Rejected: an alertable
  `offers_open` figure (the player must think of it first); holding x1
  until answered (a hold the player did not ask for). Call V21. Now in:
  MS v0.3 §8.1; [opportunities-and-events.md](opportunities-and-events.md) §7.
- **D220 (2026-12-09): contract invoices and refunds at the edges.** A
  term's total is `contract_value · term_months / 12`; it is cut into
  `ceil(term / period)` invoices, the last taking the remainder (no
  multiple required). Refunds are self-serve only; an annual plan's
  refund is `annual_price` / 12. Spec-writer's call under the owner's
  delegation of this run (owner unavailable), on the master spec's
  review. Rejected: requiring whole periods (offers would need it too).
  Call V22. Now in: MS v0.3 §7.5, §9.3.
- **D221 (2026-12-09): what the state encoding gains, and only when
  present:** the next billing keeps its meaning (the next 1st); the
  daily batch, the availability state and v0.3's other state are
  encoded only when the scenario has them; billing-day groups are fixed
  arrays; `n_b` counts active segments' classes. Spec-writer's call
  under the owner's delegation of this run (owner unavailable), on the
  review. Call V23. Now in: MS v0.3 §5, §6.3, §9.2.
- **D222 (2026-12-09): a lost renewal's cause is *unhappy* when its
  `R̄` is below the threshold, else *other*; each account shows its
  latest outlook; push visitors count only in the flow and their own
  conversion; background offer ids are `<id>:<n>`; a constraint is an
  attached objective.** Spec-writer's call under the owner's delegation
  of this run (owner unavailable), on the review. Rejected: always
  *unhappy* (a draw against good odds is not the service's fault); a
  validator rule on id collisions. Call V24. Now in: MS v0.3 §2, §6.4,
  §7.3, §7.6, §8.1, §8.2.
- **D223 (2026-12-09): day boundaries:** the start instant belongs to
  before the game (the first daily batch is strictly after `start`);
  renewals and their invoices come before the day's batch, and an
  invoice is paid at the first batch at or after issue plus its terms.
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable), on the review. Call V25. Now in: MS v0.3 §9.1, §9.3.
- **D224 (2026-12-09): seven points the spec ingestion found vague,
  settled:** v0.1's churn and acquisition models keep reading `S`; the
  yearly start-date formula; the 1st's billing keeps v0.1's order and
  books every `first_of_month` line; the social baseline is
  company-wide; `customers_lost_at_most` counts inside its period and
  `account_renews` takes no period; `R_term` over minutes with
  exposure; `add_account` only to a segment already active. Spec-writer's
  call under the owner's delegation of this run (owner unavailable).
  Rejected: v0.1's models reading `R` (a changed meaning). Call V26.
  Now in: MS v0.3 §7.1, §7.3, §7.5, §8.1, §9.1, §9.2, §10.
- **D225 (2026-12-09): the fields the v0.3 UI reads, settled from the
  design's questions** (ux Q41, Q42 and its handoffs): the scenarios
  listing's segments and accounts; segments' counters and price fields;
  offers with each effect's `text` and their status; receivables'
  total and the next 30 days' rows; objectives' explicit mode; every
  new notice's fields; `alert` over `offer` on one tick; the result's
  names. The owner's specimen review follows the build (ux D124). The
  lexicon gains *self-serve*, *outlook*, *estimate*. Spec-writer's call
  under the owner's delegation of this run (owner unavailable).
  Rejected: the UI deriving any of them. Call V27. Now in: MS v0.3
  §11.1, §18 item 7; `docs/lexicon.md`.
- **D226 (2026-12-09): the result and the segments keep v0.1's field
  names** (`won` as the total, `lost_unhappy`, `lost_other`, `not_won`)
  and add `won_acquisition`, `won_push`, `won_offer` beside them; D225's
  nested `won` and `lost` objects would have renamed shipped fields.
  Spec-writer's correction under the owner's delegation of this run
  (owner unavailable), found reading `internal/view/view.go` for the
  plan. Call V27. Now in: MS v0.3 §11.1 items 2, 8.
- **D227 (2026-12-09): the v0.3 build plan v1 is written:** 22 chunks
  in six waves (chunk 13 folded into 12 as its half 12b); the
  golden-replay compatibility first (chunks 1, 2), the view and API in
  one chunk after the mechanics, the UI in wave 5 after the design
  follow-up (G4), the scenarios last. Its approval under the owner's
  delegation waits for a reviewer pass (G1). Spec-writer's call under
  the owner's delegation of this run (owner unavailable). Call B1. Now
  in: [versions/v0.3/build-plan.md](versions/v0.3/build-plan.md).
- **D228 (2026-12-09): the engine reports 0.3.0 only from the release
  gate.** Saves and validation reports carry the engine's version and
  are compared byte for byte, so a bump mid-build would rewrite every
  golden save and fixture report; kept at 0.1.0, any byte change
  during the waves is a real defect. The release gate rewrites only
  the `engine` field, with a diff showing nothing else moved.
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable), on the plan review at G1. Call B2. Now in:
  [build plan](versions/v0.3/build-plan.md), Read first and the release
  gate's step 1.
- **D229 (2026-12-09): new observables enter the stream only in chunk
  15.** Chunks 4, 6, 9 add them to the simulation marked not yet
  streamed; chunk 15 streams them, extends the added-fields golden
  test to observables and re-records the streams once. Rejected:
  re-recording `stream.ndjson` in chunks 4, 6, 9 (three re-records, a
  test unable to express them until extended). Spec-writer's call under
  the owner's delegation of this run (owner unavailable). Call B2. Now
  in: [build plan](versions/v0.3/build-plan.md), Read first, chunks 4,
  6, 9, 15.
- **D230 (2026-12-09): three points the ingestion refinement found:**
  customers not won stay out of the in-play state, as v0.1's STABLE
  intent has it (the result alone reports them; showing them in play is
  an option for v0.2's G11 review); `survive` refuses `on` and `during`,
  as `account_renews`; alert rules and `run` conditions may watch
  `<segment>.mrr`, a business figure with history like `mrr`.
  Spec-writer's call under the owner's delegation of this run (owner
  unavailable). Call V28. Now in: MS v0.3 §10, §11, §11.1 items 2, 8,
  §14; api §9; visibility-and-availability; scenario-format.
- **D232 (2026-12-09): the v0.3 build plan is approved (v3)** after the
  reviewer's OKAY on v2 at G1, with its two small fixes applied (the
  first-server check's copy keeps the folder name; chunk 20's rule form
  offers each segment's MRR). G2 is done; D230's atom updates go to
  wave 1's preflight. Spec-writer's call under the owner's delegation
  of this run (owner unavailable). Call B2. Now in:
  [build plan](versions/v0.3/build-plan.md), gates G1, G2.
- **D233 (2026-12-10): every contract account stays in the state to
  the end,** with `status` `active` or `lost` (`lost_at`, `cause`), as
  `offers` keeps its answered ones; so receivables and objectives
  naming a lost account find its label (ux Q44). Rejected: copying the
  label into receivables and objectives (the same label in three
  places). The lexicon's *acquisition* now means organic arrival only,
  as the API's `won_acquisition`. Spec-writer's call under the owner's
  delegation of this run (owner unavailable). Call V29. Now in: MS v0.3
  §7.3, §11.1 item 2; plan v4 chunks 7, 15, 19; `docs/lexicon.md`.
- **D234 (2026-12-10): two points from wave 1's chunk 3.** (1) A yearly
  customer present at `start` bills first on `start`'s date plus
  `1 + floor(k · 365 / N)` days, all in the year after `start`;
  the month spread put the last twelfth in `start`'s month of the
  first year, billed at once (rejected: a day-of-game index, a hold
  list). (2) The `billing` notice keeps v0.1's parts and names
  (`charges`, not D225's `hosting`, per D226) and adds
  `invoice_payments` only when the scenario has day-level cash, so
  v0.1-shaped games' streams stay identical. Recorded: the canonical
  JSON writes `due` only when `last_working_day`. Spec-writer's call
  under the owner's delegation (owner unavailable). Call V30. Now in:
  MS v0.3 §9.2, §9.4, §11.1 item 6; economy §5; scenario-format.
- **D235 (2026-12-10): three gaps from wave 2's preflight.** (a) The
  minute runs segment by segment in the file's order, every stage of
  one segment before the next, so a spike's damage to reputation
  reaches later segments the same minute; a contract segment's
  `R_term` accumulates at the satisfaction stage. (b) A database no
  active journey reaches is still metered, with idle readings (cpu 0,
  memory at its base). (c) Per-journey observables keep `journey.*`'s
  semantics (`.apdex`, `.error_rate` the last minute's; `.rate` the last
  tick's arrivals). Spec-writer's call under the owner's delegation
  (owner unavailable). Call V31. Now in: MS v0.3 §6.1, §7, §11; plan
  v6 chunks 4–6.
- **D236 (2026-12-10): chunk 4's unnamed choices confirmed:** finding
  codes (`no_active_segment`, `limit_exceeded`; nine segments
  `topology_not_supported`; seven journeys `out_of_range`); a shared
  box's calls summed and response calls-weighted; the healthy run's
  top-level apdex and response null beyond one segment with one journey
  (chunk 14 adds per-segment figures); per-journey observables for
  `journey_mix` only (a `request_response` journey wanting them is
  written as a `journey_mix` of one); a `text` parameter type for a
  journey's label. Spec-writer's call under the owner's delegation
  (owner unavailable). Call V32. Now in: MS v0.3 §6.2, §12, §15.2.
- **D237 (2026-12-10): chunk 5's three choices confirmed:** a
  conditional's observable and value checked when the game is built
  (stage-3 findings `unknown_observable`, `invalid_condition`, with the
  alert conditions' value rules); the 1,000 background occurrences
  counted as drawn, not as the sum of `max`; an unfired conditional
  absent from the report's `events` (no `tick: -1`), named by its
  warning; chunk 14 adds nothing for it. Spec-writer's call under the
  owner's delegation (owner unavailable). Call V33. Now in: MS v0.3
  §8.3.
- **D238 (2026-12-10): wave 3's preflight rulings.** An unresolved
  objective (an offer's `account_renews` whose renewal falls at or
  after `end`) never costs the win. A result account is `pending` when
  its `renewal_upcoming` was given in the game, else `in_term`. An
  offer with a `background` timing may not `add_account` (stage 3;
  rejected: suffixing the account id). Documentalist's 13 calls
  confirmed (file accounts, renewals at any instant, accounts in
  felt-or-unnoticed, upcoming invoices, payment order, refunds per
  minute, whole-minute delays, push edges and refusals, early
  announcements, activation). Spec-writer's call under the owner's
  delegation (owner unavailable). Call V34. Now in: MS v0.3 §7.3,
  §7.5, §8.1, §8.2, §9.5, §9.6, §10, §11.1 item 8; plan v8.
- **D239 (2026-12-10): a segment kind may override a trait model's
  parameter defaults** (per trait and parameter on the kind's registry
  entry, applied at load before range checks, both shown in the
  catalogue, the canonical form writing the resolved values; no
  existing hash moves). `contract` so overrides `delayed_signals`;
  stage 3 refuses `refund_share > 0` there. Chunk 9's choices
  confirmed: `not_whole_minute` for a delay; tickets notices' counts
  plus waiting tickets equal arrivals; `since` the minute after the
  previous notice or the start. Built as follow-up 9c on the wave
  branch after chunk 7. Spec-writer's call under the owner's delegation
  (owner unavailable). Call V35. Now in: MS v0.3 §7.5.
- **D241 (2026-12-10): chunk 7's choices confirmed:** a term shorter
  than `notice_ahead` gets its `renewal_upcoming` at the term's start;
  result outcomes take `lost`, `renewed`, `pending`, `in_term` in that
  order (agrees with D238: `renewed` means renewed in the game, whatever
  comes next); `account_not_in_term` for both file-account refusals;
  an invoices-issued count in the accounts' state (an encoding detail);
  an inactive contract segment holds 0 customers, accounts unstepped.
  §7.3's `p` at 0.70 corrected to 0.475. Spec-writer's call under the
  owner's delegation (owner unavailable). Call V36. Now in: MS v0.3
  §7.3, §11.1 item 8.
- **D242 (2026-12-10): chunks 10 and 9c's choices confirmed:**
  `customers_won` carries `source` only when the scenario has a push
  (an event or a `start_push` effect), else exactly v0.1's notice; the
  stage-3 codes of pushes and contract refunds named; push wins in
  `won` with `won_push` their part, not-won prospects leaving `bass`'s
  remaining market; for chunk 14, customers not won differing by at
  least one counts as felt, so a push that wins nobody is felt
  (rejected: exempting pushes). Spec-writer's call under the owner's
  delegation (owner unavailable). Call V37. Now in: MS v0.3 §7.5,
  §8.2, §11.1 item 6, §12.
- **D243 (2026-12-10): chunk 15 builds the objectives' mode in the
  player view** (`on`, `during` or `judged`, defaults filled in),
  which chunk 11 left out; chunk 20 shows it. Objectives are judged
  only at minute ends, cash batches and the period's end, so an account
  lost at a mid-minute renewal counts at that minute's end. Spec-writer's
  call under the owner's delegation (owner unavailable). Call V38. Now
  in: MS v0.3 §10; plan v10 chunk 15.
- **D244 (2026-12-10): chunk 8's choices confirmed:** the next 30 days
  also list `monthly_calendar` revenue and per-box hosting on the next
  1st; the window from the current tick to 30 days after, both ends,
  past `end` too; no zero rows; the rows' labels; receivables at
  `start` are invoices paid at a batch after the start instant (the
  invoices atom reworded at the sync). Chunk 12 extends chunk 8's
  issued-invoice check to activated and added accounts. Spec-writer's
  call under the owner's delegation (owner unavailable). Call V39. Now
  in: MS v0.3 §9.3, §9.6; plan v11 chunk 12.
- **D245 (2026-12-10): wave 3's sync points.** Day-level cash does not
  include refunds: they are booked outside any batch at their minute
  (the code is right; the spec's list corrected). An author's money
  stop conditions are judged after every cash check, as objectives
  (D243); `internal/cli/author_run.go` changes to match.
  `not_whole_minute` is one rule given at stage 2 and stage 3.
  Spec-writer's call under the owner's delegation (owner unavailable).
  Call V40. Now in: MS v0.3 §5, §7.5, §9.1.
- **D246 (2026-12-10): wave 4's preflight calls confirmed:** an offer
  answerable through its deadline tick; added or activated accounts
  listed from acceptance, counting from their term's start;
  `won_offer` (in `won`) counts added accounts and activated
  customers, the latter without a `customers_won` notice; an inactive
  segment's start customers 0, its pipeline from the minute after
  activation; empty `offers`, `receivables`, `upcoming` always present;
  a written mode shown as written; the omniscient state's additions;
  `hello` naming inactive segments' observables; an offer's payment
  ending an author's money stride; alerts keeping their evaluation
  points (STABLE `rule_alert_evaluation_points`; judging at every cash
  check is an option for v0.2's G11). Spec-writer's call under the
  owner's delegation (owner unavailable). Call V41. Now in: MS v0.3
  §8.1, §9.1, §11.1 item 5; plan v12 chunks 12, 14, 15.
- **D247 (2026-12-10): chunk 12b's calls ratified:** stage 3 refuses
  an `add_expense` id already used by a scenario line or another
  offer; an added `account_renews` must name a file account or one
  added earlier in the same offer (`unknown_reference`); a counting
  objective added with a period already begun takes its baseline at
  the acceptance; the availability section indexes actions in the
  action registry's name order (an encoding detail); `start_push`
  takes neither `announce` nor `ahead`; effect sentences write amounts
  as notices do. Spec-writer's call under the owner's delegation
  (owner unavailable). Call V42. Now in: MS v0.3 §8.1, §11.1 item 3.
- **D248 (2026-12-10): stage 3 refuses `add_expense` in an offer with a
  `background` timing** (`add_expense_in_background_offer`): each
  occurrence would add the same expense line id, as D238 refuses
  `add_account` there. Chunk 14 builds it. Spec-writer's call under
  the owner's delegation (owner unavailable). Call V42. Now in: MS v0.3
  §8.1; plan v13 chunk 14.
- **D249 (2026-12-10): chunk 15's JSON shapes confirmed:** business
  figures as top-level frame keys named by the observable, inactive
  segments' left out; an effect one object with its fields inline and
  `text`; `upcoming[].date` the batch's 00:00 UTC instant; the
  listing's objectives with their mode; the omniscient additions in
  `omniscient.segments` and `omniscient.reputation`; a segment's
  `kind` a plain string; the billing notice v0.1's with
  `invoice_payments` after `revenue` when present. Spec-writer's call
  under the owner's delegation (owner unavailable). Call V43. Now in:
  MS v0.3 §11.1 items 2, 3, 4, 5, 6.
- **D250 (2026-12-10): chunk 14's validator choices confirmed:**
  per-segment report blocks only for scenarios not shaped as v0.1's,
  empty `renewals` and `accept` left out (old reports unchanged);
  offered events measured, never judged (`measured: barely_felt`,
  `expect: offered`); the five warning codes and their readings; the
  ledger compared through cash at minute ends, as v0.1; accounts
  compared by outcome, a term-mean difference alone barely felt.
  Spec-writer's call under the owner's delegation (owner unavailable).
  Call V44. Now in: MS v0.3 §12.
- **D251 (2026-12-10): the settle-level warning covers segments active
  at `start` only;** a segment an offer activates is judged by the
  accept run, not the healthy run (the code is right; no change).
  Spec-writer's call under the owner's delegation (owner unavailable).
  Call V44. Now in: MS v0.3 §12.
- **D252 (2026-12-10): an `add_objective` effect's sentence words the
  objective as the player view words objectives** (labels, never kind
  ids or raw parameters; offsets from the acceptance in words), per
  kind in §11.1 item 3; `internal/content/effects.go` changes to match.
  §11.1 item 3's example sentence updated to the engine's. From ux Q45.
  Spec-writer's call under the owner's delegation (owner unavailable).
  Call V45. Now in: MS v0.3 §11.1 item 3.
- **D253 (2026-12-10): wave 5's preflight calls.** Display arithmetic
  on server instants (time left, local time) is presentation, not a
  rule (`rule_ui_holds_no_rule` reworded at the sync). Confirmed:
  signals read "not yet known" until a frame carries them, never 0;
  histories read by the charts, not the store; names offered in the
  rule form limited to boxes and segments in the state; a re-read
  asked during a read of the same part reads once more after it lands,
  no restart (v0.2's "newest supersedes" changed); chunk 16 creates
  the Offers stub. `rule_end_of_game_result` aligned to D238/D241 at
  the sync. Spec-writer's call under the owner's delegation (owner
  unavailable). Call V46. Now in: MS v0.3 §11.1; plan v14 chunks 16–20.
- **D254 (2026-12-10): chunk 19's three defects.** (1) Tick 0's
  start-time notices are journaled at the game's creation with
  `game_started`, so a tick's entries arrive together (the UI's
  cut-off rule kept); executor: run tick 0's start-time work in game
  creation, golden replays unchanged. (2) An upcoming row whose amount
  rounds to 0.00 is dropped; executor: filter in the upcoming rows.
  (3) An upcoming invoice-payment row is labelled by the account
  alone; the ledger entry keeps "<account>, invoice of <date>" (§9.6
  reworded; code right). Spec-writer's call under the owner's
  delegation (owner unavailable). Call V47. Now in: MS v0.3 §9.6, §11.
- **D255 (2026-12-10): wave 6's preflight calls.** The playtest
  skill's wait loop gains the `offer` reason (read the offer, answer or
  let it lapse, set the speed again); MS §13's "procedure unchanged"
  means acting on the wait's reason. `tuning.md` qualifies "end after a
  1st" by billing model and adds v0.3's cash timing. The player
  reference's business observables grow with v0.3's. Plan v15:
  chunks 21–23's files, atoms and the whole-game recording command.
  Spec-writer's call under the owner's delegation (owner unavailable).
  Call V48. Now in: MS v0.3 §13; plan v15.
- **D256 (2026-12-10): chunk 21's reference scenario meets MS §15.1;**
  M2 (1315.6 ns/tick) stands. It does not use the richest models
  (`bass`, `remembered_hazard`, anniversary billing, offer
  `requirements`): every valid fixture seeds `FuzzCanonicalRoundTrip`
  against the scenario package's stand-in registry, which lacks them;
  anniversary and invoices are timed by their golden case. The
  coupling is carried as O22 for v0.4. Spec-writer's call under the
  owner's delegation (owner unavailable). Call V49. Now in: MS v0.3
  §15.3.
- **D257 (2026-12-10): two wave 6 calls.** (1) ISS-003: the text
  report prints the healthy run's null overall Apdex and response as
  "none (see each segment below)" for several segments or journeys;
  JSON unchanged; v0.3 defines no overall figure. (2) The player
  view's catalogue hides a size an offer unlocks until accepted (fix
  461accb), and keeps sizes no box may use, the narrow reading of
  `req_player_view`; the broader one is O23 for the owner.
  Spec-writer's call under the owner's delegation (owner unavailable).
  Call V50. Now in: MS v0.3 §11, §12.
- **D258 (2026-12-10): the release gate's calls.** (a) The nine
  playtest saves under `scenarios/*/playtest/` keep `engine` 0.1.0
  (records, not references; item 1's list followed to the letter);
  `replay --verify` passes on them. (b) The two tests that spell the
  engine version follow it to 0.3.0. (c) M4 ran on `v03-reference`
  (wave 5's used `ui-accounts`) through a hand-started server, raising
  the speed back after each offer's drop. (d) H1 by a keyboard-only
  Playwright script, opt-in (`web/tests/measure/h1-keyboard.spec.ts`):
  pass on every screen, both browsers. (e) `flow.Minute` kept (two
  atoms' links); its removal a v0.4 leftover. (f) `TestInvalidFixtures`'
  code list completed (14 of 67 codes). (g) G10's calibration record is
  the driver's delegated reading; no default changed. Under the owner's
  delegation (owner unavailable). Call B3. Now in:
  [release notes](versions/v0.3/release-notes.md) "Calls taken at this
  gate"; [plan](versions/v0.3/build-plan.md) v16, Release gate.
- **D259 (2026-12-10): v0.3 is built, its release gate passed under
  the delegation; what is closed is archived, the rest stays live for
  the owner's items** (G6–G9, H2): O5 (closed by D216), verbatim;
  v0.3's review register, its rulings (D200–D258) and every v0.3
  document stay live until G6, for a later `v0.3` archive. Now in:
  [archive/v0.3-built/README.md](archive/v0.3-built/README.md).

**v0.4's preparation (2026-12-10, branch `v0.4-prep`).** D260–D267
are the owner's rulings of 2026-12-10. From D268, each entry is a call
made in the owner's stead under the owner's instruction to work
autonomously (owner available, "take the recommended option"), listed
for the owner's review in [versions/v0.4/review.md](versions/v0.4/review.md).
"MS v0.4" is the [v0.4 master spec](versions/v0.4/master-spec.md).

- **D260 (2026-12-10): v0.4 starts lean, built roomy.** Owner's ruling.
  Sites: office and shared premises. Parts: disk (RAID or not), power
  supply, switch, internet line, UPS; power cuts. Repairs: go on site,
  swap a part (spares, support contract, order), rebuild an array, open
  a ticket. Later: cooling and heat, correlated disk failures, theft and
  fire. A GM adds hardware entries easily, with a dedicated GM skill and
  generated references. Now in: MS v0.4 §2, §7, §15.
- **D261 (2026-12-10): a lost disk without RAID is an outage only in
  v0.4,** no data-loss cost; v0.5 (backups) prices data loss. Owner's
  ruling. Now in: MS v0.4 §8.3.
- **D262 (2026-12-10): the failure-rate preset is the GM's choice,**
  `modern` (Backblaze 2025) by default, `harsh` (2007 studies)
  available; the hardware cost table is easy for a GM to reach and
  tweak per scenario (a parts shortage). Owner's ruling. Now in: MS
  v0.4 §7.4, §7.5.
- **D263 (2026-12-10): the player's time costs nothing; the engine
  tracks where the player is; remote hands per site are the GM's
  choice.** Who acts: the player on site at once; else remote hands at
  once; else the player travels (time and cost set by the GM) then
  acts; or a contractor at once, at a cost. Player cost later: an
  extension point. Owner's ruling. Now in: MS v0.4 §9.
- **D264 (2026-12-10): each installed part shows its install date and
  expected retirement date on demand,** not by default; further data at
  the GM's discretion. A GM-owned **hardware catalogue** of part models
  starts now; the player's side is the **asset inventory**. Owner's
  ruling. Now in: MS v0.4 §7, §8.1, §12.
- **D265 (2026-12-10): unsourced failure rates (power supply, office
  switch, consumer router, theft and fire) are accepted as tuning
  assumptions,** marked as such in the catalogue. Owner's ruling. Now
  in: MS v0.4 §7.6; [hardware-catalogue.md](hardware-catalogue.md) §7.
- **D266 (2026-12-10): O22 closed:** v0.4's test and reference
  scenarios use the models v0.3's reference left out (`bass`,
  `remembered_hazard`, anniversary billing, offer `requirements`); the
  test plumbing is spec-writer's call (D283). Owner's ruling. Now in:
  MS v0.4 §17.1.
- **D267 (2026-12-10): O23 closed, narrow reading:** the player's
  catalogue lists only what can be bought or used now; a "more" control
  reveals further options under conditions. The GM's three marks
  (shown, more with a reason, hidden until unlocked) recommended, the
  owner to confirm (O24). Owner's ruling. Now in: MS v0.4 §11.
- **D268 (2026-12-10): everything v0.4 adds is an addition** (format
  1, `api` 1, saves 1, golden replays unchanged, engine 0.4.0); the box
  state and upcoming-kind enums open to strings with known values; v0.4
  does not wait for v0.3's owner items (G6–G9, H2). Rejected: a format
  2. Call W1. Now in: MS v0.4 §2, §5.
- **D269 (2026-12-10): sites:** `office` and `shared` (a registry);
  traits local time, business hours, travel `{time, cost}` from
  anywhere, remote hands and contractor `{cost}` or absent. A box
  without a site stays provider-hosted; a site box is owned (no hosting
  charge, no resize). Rejected: a travel matrix. Call W2. Now in: MS
  v0.4 §6.
- **D270 (2026-12-10): the catalogue is data on disk,** one file per
  model under `hardware/`, read at load; scenarios `use` models with
  overrides or define them inline; canonical JSON writes resolved
  models, so saves never depend on the catalogue; a published model
  never changes meaning. Rejected: embedding in the binary. Call W3.
  Now in: MS v0.4 §7.
- **D271 (2026-12-10): part kinds and array levels are registries;**
  kinds `disk`, `psu`, `switch`, `isp_line`, `ups` (+ service
  `support_contract`); levels `single`, `raid1`, `raid5`. Unreachable
  boxes do not serve (no flow change) and show the player no data.
  Rejected: network gear as boxes on the map. Call W4. Now in: MS v0.4
  §8.
- **D272 (2026-12-10): one failure draw per part at install,** on
  `part:<id>:<gen>`, walked over the model's AFR age bands; nothing
  redraws in v0.4; event kind `part_failure` adds a scripted one.
  Rejected: integer ppm hazards (float under the arithmetic rules, as
  the background timing). Call W5. Now in: MS v0.4 §8.2.
- **D273 (2026-12-10): rebuilds are started by the player, remotely
  possible,** last capacity ÷ rate, with one URE draw at start; a lost
  array needs its disks swapped then a reinstall (default 4 h); no
  degraded-performance penalty. Rejected: automatic rebuilds. Call W6.
  Now in: MS v0.4 §8.3.
- **D274 (2026-12-10): power cuts and network outages are event
  kinds** on a site (fixed or drawn duration); everything on the site
  runs through its UPS; boxes boot when power returns. Rejected: a
  per-site power profile (the background timing gives the rate). Call
  W7. Now in: MS v0.4 §8.4.
- **D275 (2026-12-10): six actions:** `go_on_site`, `order_part`,
  `swap_part`, `install_part` (O25), `rebuild_array`, `open_ticket`;
  `by` names the doer; repair clocks `{business|always, hours}`; a
  remote action on an unreachable box fails with a notice. Rejected: a
  `diagnose` action. Call W8. Now in: MS v0.4 §9.2, §9.3, §10.
- **D276 (2026-12-10): a part's status is known only on an attended
  site** (the player there, or remote hands) **or through the
  `hardware_health` sensor** the GM grants; install and retirement
  dates always in the data; the failure curve disclosed at the GM's
  choice. Rejected: statuses always shown. Call W9. Now in: MS v0.4 §12.
- **D277 (2026-12-10): the shop's marks** `shown`, `more` (+ reason),
  `hidden`, for models and sizes; offer effect `unlock_models`, event
  kind `catalogue_change`. Proposed pending O24. Call W10. Now in: MS
  v0.4 §11.
- **D278 (2026-12-10): shared premises, lean:** the landlord's switch
  and line, repaired on the landlord's ticket clock; landlord events
  as `network_outage`. Deferred: carrier-grade NAT, static IP,
  contended bandwidth, blocklisted shared IP (O26). Call W11. Now in:
  MS v0.4 §2, §6.1.
- **D279 (2026-12-10): money:** `hardware_purchase` at order (no
  depreciation), `travel`, `remote_hands_fee`, `contractor_fee` when
  taken, `service_fee` monthly on the 1st. Call W12. Now in: MS v0.4
  §13.
- **D280 (2026-12-10): the validator:** models resolved, preset
  covered, the healthy run without hazards, the idle run's hardware
  failures listed, new warnings; the new event kinds judged felt by
  ablation. Call W13. Now in: MS v0.4 §14.
- **D281 (2026-12-10): the GM skill `hardware-catalogue`,** with
  generated `models.md` and `kinds.md`, a template and `archgm hardware
  check`; the game master may write `hardware/`. Call W14. Now in: MS
  v0.4 §15.
- **D282 (2026-12-10): the starting catalogue:** ten models with their
  numbers and sources, unsourced ones marked. Call W15. Now in:
  [hardware-catalogue.md](hardware-catalogue.md) §7; MS v0.4 §7.6.
- **D283 (2026-12-10): O22's plumbing: the fuzz is seeded against the
  real registry** (`content.Register`, no import cycle); the stand-ins
  stay for unit tests; the v0.4 reference scenario uses `bass`,
  `remembered_hazard`, anniversary billing and `requirements`.
  Rejected: growing the stand-ins. Call W16. Now in: MS v0.4 §17.1.
- **D284 (2026-12-10): the canonical-JSON drift: the code is right,**
  as its parent rule atom says (fields added after v0.1 written only
  away from their default, so old hashes hold); the specification
  atom's sentence is corrected, pending the owner's sign-off on a
  STABLE atom (O27). v0.4's fields follow the same rule. Call W17. Now
  in: MS v0.4 §5.
- **D285 (2026-12-10): `flow.Minute` is removed** (dead code); its two
  intent links move to the sim's minute sums. Call W18. Now in: MS
  v0.4 §5.
- **D286 (2026-12-10): budget and scenarios:** a v0.4 reference ticks
  in ≤ 5 µs; three new GM scenarios (the office server, the power cut,
  the coworking space). Call W19. Now in: MS v0.4 §15, §17.3.
- **D287 (2026-12-10): personas unchanged, one tension added; v0.2's
  access model stands** (no new kind of user; the game master's new
  skill is an author-side capability). Call W20. Now in:
  [personas.md](personas.md) §6; MS v0.4 §3, §18.
- **D288 (2026-12-10): the UI shows v0.4 through the same rule-free
  client:** sites and the player's location, the asset inventory with
  "more info", statuses where known, the shop with its "more" control,
  repairs with their doer, delay and cost from the server, orders and
  tickets; ux-writer designs them before any chunk builds them. Call
  W21. Now in: MS v0.4 §16.
- **D289 (2026-12-10): the independent review's fixes to the master
  spec draft:** a line's curve in outages a year; every repair (swap,
  install, resolved ticket) a new generation and draw; a rebuild "in
  progress" until its scheduled end, a loss reported then; a remote
  restart of a box that cannot answer fails as "could not reach",
  whatever the reason; hardware instants' order within a tick; shared
  premises' gear the landlord's, a UPS there the player's. Call W22.
  Now in: MS v0.4 §6.1, §7.3, §8.2–§8.4, §10.
- **D290 (2026-12-10): five points the declared-intent ingestion found
  vague:** remote hands attend their site continuously and free, paid
  per swap or install; only swaps and installs need hands; a ticket on
  a part that has not failed closes "no fault found" (an outage ends on
  its own); service fees skip the start's month, as recurring expenses
  do; a call crosses only the caller's and the callee's sites. Call
  W23. Now in: MS v0.4 §6.1, §8.5, §9.2, §13.
- **D291 (2026-12-10): the player character is written down,** apart
  from the personas: the technical co-founder of a small software
  company, who runs the platform, pays for it, approves the deals it
  must carry (a founder-shareholder's agreement) and may tell the
  business it has headroom; sales, marketing, pricing (O31) and
  customers' choices are not theirs. Approver on every offer, as the
  engine's binding accept/decline already is (consulted: O32; the
  headroom claim as a mechanic: O34). Term *player character*, not
  *persona* nor *player role* (the access model's roles). Owner's
  request; calls W24. Now in: [player-character.md](player-character.md)
  §1–§5; [lexicon](../docs/lexicon.md).
- **D292 (2026-12-10): objectives are worded by rule OW** (only what
  is the player character's; a customer count is a floor, "keep N of
  your M"; growth only through an offer they approve; others' targets
  attributed). The audit's 13 mismatches go to a game-master brief
  (scenarios, template, skill) and to a build plan (catalogue guidance,
  UI words, a validator warning); launch-week waits on O33. Call W25.
  Now in: [player-character.md](player-character.md) §6–§7.
- **D293 (2026-12-10): O30 ruled: the player character is part of
  v0.4,** a versioned document cited from both trees: one file outside
  the version folders, never archived, with a change record per
  version; each master spec that changes it includes it in its scope;
  the UI/UX design set cites it as the source for who the player is,
  as it cites the personas. The audit's fixes join v0.4's build.
  Owner's ruling. Now in: [player-character.md](player-character.md)
  header; MS v0.4 §2, §3, §20, §21.
- **D294 (2026-12-10): a board meeting milestone joins the roadmap as
  a candidate, unscheduled:** the player at the table for pricing,
  growth targets, hiring and campaigns; it may answer O31, O32 and O34
  together. Owner's input. Now in:
  [roadmap](../docs/roadmap.md); [player-character.md](player-character.md) §3.
- **D295 (2026-12-10): reworded scenarios' saves are re-recorded,
  not preserved:** the v0.4 build may reword the existing scenarios'
  briefings and offers freely; committed saves embedding the old words
  are re-recorded or replaced. Scoped to those saves; the saves
  format's versioning is unchanged. Owner's ruling ("past is done for
  anyway"). Now in: MS v0.4 §2, §20 item 11.
- **D296 (2026-12-10): O24 ruled: the shop's three marks,** `shown`,
  `more` with its reason, `hidden` until an offer (`unlock_models`) or
  an event (`catalogue_change`) unlocks it; for models and sizes.
  Owner's ruling. Now in: MS v0.4 §11.
- **D297 (2026-12-10): O25 ruled: `install_part` stays in v0.4:** a
  PSU, a switch, a UPS from the spares, a line by subscription; the
  RAID level is the GM's, fixed. Owner's ruling. Now in: MS v0.4 §2,
  §10.
- **D298 (2026-12-10): O26 ruled: shared premises lean** (NAT, static
  IP, contended bandwidth, blocklisting deferred), **plus a supplier
  interface:** the player opens and follows repair tickets with the
  landlord, the ISPs and the vendor in one simple place; the first form
  of the cloud's support cases (an extension point). A ticket during a
  network outage closes "known incident" when it ends (refines D290).
  Owner's ruling. Now in: MS v0.4 §2, §6.2, §10, §12.2, §16 item 10;
  [extension-points.md](extension-points.md).
- **D299 (2026-12-10): O27 ruled: the corrected wording of
  `specification_scenario_canonical_json`** (naming the fields left out
  at their default) is approved; the code stays. Applied by
  documentalist on the owner's sign-off. Owner's ruling. Now in: MS
  v0.4 §5.
- **D300 (2026-12-10): O28 ruled: the 31 STABLE atom revisions v0.4
  implies are signed off, `contract_arch_gm` 0.1.4 as a PATCH**
  (enums widened to strings). Applied by documentalist with `--force`
  on this sign-off. Owner's ruling; the owner also agreed with every
  proposal of the review register (W1–W23), approving the master spec.
  Now in: MS v0.4 header, §5.
- **D301 (2026-12-10): the master spec checked against the player
  character (D291–D295):** coherent: the technical co-founder is the
  one who goes on site, pays for hardware and approves offers that
  unlock models; hardware objectives follow rule OW. No change needed
  beyond §2, §3, §20 item 11 already written. Spec-writer's check. Now
  in: MS v0.4 §3.
- **D302 (2026-12-10): saves owe nothing to the past until v1.0**
  (owner: "saved games can be lost for now"), widening D295: any save
  may be re-recorded, replaced or dropped when a change needs it, with
  a logged reason. Revisited: W1's additions kept on merit (format,
  `api`, save format 1; golden replays kept as a proof, no longer a
  constraint); W17 kept (a scenario's identity should not move with an
  unused feature); "a model never changes meaning" changed: a model's
  numbers may be corrected in place. Owner's ruling. Now in: MS v0.4
  §5, §7.2, §17.1, §20; [saves-and-replay.md](saves-and-replay.md) §6.
- **D303 (2026-12-10): O31 ruled: pricing is not the player
  character's in v0.4,** and the player is not consulted on it; the
  board meeting milestone (D294) is where the player may later take
  part in such questions. Owner's ruling. Now in:
  [player-character.md](player-character.md) §3; MS v0.4 §3; roadmap.
- **D304 (2026-12-10): O32 ruled: no consulted-only offers now:**
  every offer expects the player's approval or refusal, and it binds;
  consultation, and the chance of being overruled, arrive with the
  board meeting milestone. Owner's ruling. Now in:
  [player-character.md](player-character.md) §4; MS v0.4 §3; roadmap.
- **D305 (2026-12-10): O34 ruled: the capacity claim arrives with
  monitoring (v0.6), not v0.4,** probably as a slider: the player's
  **capacity estimate** (how many customers the platform can hold,
  whether it has headroom), on which the company proposes marketing
  pushes. Owner's ruling. Now in: [extension-points.md](extension-points.md)
  v0.6 row; roadmap v0.6; [player-character.md](player-character.md)
  §2; lexicon.
- **D306 (2026-12-10): O35 ruled: contract 0.2.0 (MINOR);** item 4
  rewritten: a save replays under the version that recorded it, and
  until v1.0 no later version owes it; `req_save_and_replay` and
  `rule_replay_verifies_checkpoints` softened to match. Applied by
  documentalist on this sign-off. Owner's ruling. Now in: MS v0.4 §5;
  [saves-and-replay.md](saves-and-replay.md) §6.
- **D307 (2026-12-10): O33 ruled: objective kind
  `push_prospects_lost_at_most`** ("lose at most N of the launch's
  prospects to poor service"); launch-week's 75 customers named as
  marketing's target in its briefing; the attributed wording until the
  kind is built. Owner's ruling. Now in: MS v0.4 §2, §15.1, §16, §20;
  [player-character.md](player-character.md) §5–§7.
- **D308 (2026-12-10): the player character document becomes atoms
  with the v0.4 build plan,** before any rewording is built: a
  prerequisite of the plan. Owner's ruling (on spec-writer's
  recommendation). Now in: [versions/v0.4/README.md](versions/v0.4/README.md);
  MS v0.4 §2, §20 item 13.
- **D309 (2026-12-10): W24 and W25 ratified as they stand:** the player
  character (D291) and rule OW (D292). Every call of v0.4's review
  register is now reviewed by the owner. Owner's ruling. Now in:
  [player-character.md](player-character.md); MS v0.4 §3.
- **D310 (2026-12-10): the design set's questions on the player view
  (ux Q47, Q48, Q50, Q53, Q54, Q57, Q59, Q62):** parts carry their
  model's facts; `battery_ends`; box `action` kinds `rebuild`,
  `reinstall`, `boot` (unstarted boots only where known); a pending
  swap on the trip's `then`; no return to "elsewhere"; a `hardware_rev`
  counter in frames, moved only by knowable changes; where the player
  started and segments' customers at start. Call W26. Now in: MS v0.4
  §12.3 items 1–6, 17–19.
- **D311 (2026-12-10): the design set's questions on actions, notices
  and the shop (ux Q52, Q55, Q56, Q58, Q60):** a rebuild or reinstall
  from afar needs the box reachable and powered, else fails as
  unreachable; notice fields named (`cause`, model, supplier, part);
  `=nodata` on hardware observables; one shop per game, models with
  their `sites`, `more` sizes in the shop, never in the resize listing.
  Call W27. Now in: MS v0.4 §12.3 items 7–10.
- **D312 (2026-12-10): costs and the supplier interface (ux Q51,
  Q61):** a site box's costs row `owned`; service fees as monthly rows;
  four result totals; tickets cost nothing (`included`); `about` an
  optional enum; suppliers and tickets kept all game; `known_incident`
  set at the clock's end (`ticket_updated`), closed with
  `ticket_resolved` when the outage ends; ticket notices' fields. Call
  W28. Now in: MS v0.4 §12.3 items 11–16.
- **D313 (2026-12-10): three more design questions (ux Q63–Q65):**
  the scenarios listing gives each site's travel, remote hands and
  contractor; `ticket_opened` carries `expected_by`, and a known
  incident's final status stays `known_incident`; `hardware_rev` moves
  whenever a box action the view shows starts or ends, so every visible
  boot's end is followed by a read. Ux Q66 (the landlord's line billed
  or not) left to the owner. Call W29. Now in: MS v0.4 §12.3 items 6,
  16, 17.
- **D314 (2026-12-10): v0.4's build plan v1 approved by the owner**
  ("it's approved"); its G1 met. D186's per-wave merge delegation is
  not renewed: each wave merges on the owner's word. Owner's ruling.
  Now in: [versions/v0.4/build-plan.md](versions/v0.4/build-plan.md)
  header, G1.
- **D315 (2026-12-10): OW3 is the exception to OW2:** a customer count
  above the start is set only when an offer can bring it; A3's
  guidance says so instead of "never", which would forbid the deal
  objectives offers already add (A7 already reads this way). Call W30,
  for the owner's review (G8). Now in: [player-character.md](player-character.md)
  §6 OW2, §7 A3.
- **D316 (2026-12-10): an offer's added objective gets its verb:**
  audit row A14 ("keep at least" at or below the segment's start,
  "reach at least" above); a customer-count objective carries `floor`
  so the UI words it without comparing (A1). Call W30. Now in: MS v0.4
  §12.3 item 19; [player-character.md](player-character.md) §7 A1, A14;
  build plan chunks 4, 22, gate G12.
- **D317 (2026-12-10): `rule_objective_mrr_at_least`'s intent reads
  "Keep a level of recurring revenue, or reach one through a deal"**
  (OW5), documentalist's proposal; applied to the DRAFT atom by
  documentalist. Call W30. Now in: the atom.
- **D318 (2026-12-10): a milestone joins the roadmap at v0.7, right
  after observability and alerting:** random events (a library of
  minor incidents and minor offers the game master owns, each scenario
  opting in, resolved into its canonical JSON, "minor" enforced by
  caps and an ablation of the whole library), fictional competitors,
  and a news feed. Working title (O37). Owner's ruling. Now in:
  [roadmap](../docs/roadmap.md) v0.7; [extension-points.md](extension-points.md) v0.7 row.
- **D319 (2026-12-10): the versions after v0.6 move up by one**
  (scaling out v0.8 … security v0.14). Records written before keep
  the old numbers, read through the roadmap's table; the live drafts
  and v0.4's master spec now use the new ones. Rejected: a fractional
  number (v0.6.5), which breaks one number per theme. Call in the
  owner's stead (W31). Now in: [roadmap](../docs/roadmap.md),
  "Inserted at v0.7".
- **D320 (2026-12-10): data the game master owns that several
  scenarios share gets its own folder, check, generated reference and
  skill;** what lives in one scenario stays in `scenario-writing`.
  Hardware is the first. Owner's ruling (agreed in discussion). Now in:
  [agents.md](agents.md) §8; [roadmap](../docs/roadmap.md), cross-cutting tracks.
- **D321 (2026-12-10): v0.4's chunk 15 splits `scenario-writing`'s
  `tuning.md` (452 lines) by topic,** in the same skill; `tuning.md`
  stays as the index. Owner's ruling (agreed in discussion); the cut
  into four files is spec-writer's. The plan is approved (D314); a
  small revision inside a chunk that already rewrites the skill, no
  re-approval asked. Now in: [build plan](versions/v0.4/build-plan.md) chunk 15.
- **D322 (2026-12-10): v0.7's working terms:** *random event* (O37
  keeps the name open), *minor incident* over the owner's *mishap* (the
  trade's word, an incident of low severity), *minor offer* over
  *business opportunity*, *competitor*, *news feed*, *publicity* and
  *press coverage*. Call in the owner's stead (W31). Now in:
  [lexicon](../docs/lexicon.md), "The market around the company".
- **D323 (2026-12-10): wave 1's preflight revisions P1–P13 written
  into chunks 1–4's Revisions lines;** added after the plan's
  approval, so all but P7 (approved with D300) wait for the owner's
  sign-off before the wave sync applies them. No chunk waits. Plan
  correction at the driver's request. Now in:
  [build plan](versions/v0.4/build-plan.md) chunks 1–4, gate G13.
- **D324 (2026-12-10): the four hardware registries' entries get a
  static implementation from chunk 1,** a value of the kind's type
  giving the data the master spec states for it, so `module_registry`'s
  completeness check holds unchanged. Rejected: relaxing its
  "implementation" clause for entries whose behaviour comes later (a
  STABLE rule weakened for one chunk, and nil entries later chunks
  could miss). Call W34. Now in: build plan chunk 1.
- **D325 (2026-12-10): chunk 4's view fields are built before G3's
  atoms;** the wave 1 sync reports them as code with no ARCHITECTURE
  atom yet, an expected gap G3 closes. Rejected: ingesting §12.3
  item 19 alone ahead of G3, which would cut the view's atoms
  piecemeal; the state side is P8. Call W34. Now in: build plan
  chunk 4, G3.
- **D326 (2026-12-10): two capture readings confirmed:** resolved
  models are written inline with no `use`, so canonical text loads
  with no catalogue (MS §7.2); the image's `CMD` passes `--hardware
  /game/hardware` as it passes `--scenarios`, the image having no
  working directory holding `hardware/`. Call W34. Now in: build plan
  chunks 1, 2.
- **D327 (2026-12-10): O42 ruled: no network delay in v0.7;**
  large-scale network events are news only there. Networking is worked
  on later, with the eras (v1.x) and going global's latency (v0.11);
  an internet exchange point losing capacity is a candidate event for
  then. Owner's ruling. Now in: [roadmap](../docs/roadmap.md) v0.7,
  v0.11, eras; [lexicon](../docs/lexicon.md) *network delay*.
- **D328 (2026-12-10): O37 ruled: v0.7 is "The world around the
  company";** the lexicon's terms stay (*random event*, *minor
  incident*, *minor offer*, *competitor*, *news feed*). Owner's ruling,
  on spec-writer's proposal. Now in: [roadmap](../docs/roadmap.md) v0.7;
  [lexicon](../docs/lexicon.md).
- **D329 (2026-12-10): O38 ruled: a random event lands on the player's
  company on a 1 in 6 chance (a d6), otherwise on a competitor;** one
  picked for the player that does not apply falls to a competitor.
  Owner's ruling. Now in: [roadmap](../docs/roadmap.md) v0.7;
  [extension-points.md](extension-points.md) v0.7 row.
- **D330 (2026-12-10): O40 ruled in part: a random event is rolled
  every 2 to 3 days,** the gap to the next roll drawn at random between
  2 and 3 days (not v0.3's exponential background gap); with D329's
  d6, about one event on the player every 15 days, the rest news about
  competitors (2 to 3 items a week). The draw's shape is for v0.7's
  spec. Owner's ruling (amending a first "once a week" the same day).
  Now in: [roadmap](../docs/roadmap.md) v0.7.
- **D331 (2026-12-10): O39: a competitor's incident is news only in
  v0.7;** its customers looking elsewhere stays a later lever. Simplest,
  and it keeps the player's result moved only by what lands on them.
  Call in the owner's stead (W32). Now in: [roadmap](../docs/roadmap.md) v0.7.
- **D332 (2026-12-10): O40's rest: quiet periods and spacing:** no
  random event within 48 h before or after an event the game master
  declares felt (after only, for one whose moment is known only in
  play), nor inside a quiet window the scenario sets; a roll that falls
  there is dropped whole, news included, not moved, so later rolls
  stay the same. At D330's rate that drops one or two rolls around
  each felt event and keeps the feed quiet while the lesson plays. A
  scenario may lengthen the gaps (D318's scaling), never shorten them.
  The 48 h is a tuning assumption for the spec.
  Call in the owner's stead (W32). Now in: [roadmap](../docs/roadmap.md) v0.7.
- **D333 (2026-12-10): O41: an entry's wording uses placeholders from
  a closed list** (competitor, part, amount, site, segment), checked by
  the library's check and filled by the engine when the event lands
  (its target is known only then); the canonical JSON holds the
  entry's text, and a replay reproduces the words. Rejected: one whole
  text per variant (the library multiplies). Call in the owner's stead
  (W32). Now in: [roadmap](../docs/roadmap.md) v0.7.
- **D334 (2026-12-10): v0.7 adds flavour news:** one news item a day,
  the world going on, with no effect on the game whatsoever. Owner's
  ruling. Now in: [roadmap](../docs/roadmap.md) v0.7; [lexicon](../docs/lexicon.md).
- **D335 (2026-12-10): flavour news's shape:** text-only entries of
  their own kind in the shared library (D320), so no effect is
  possible by construction; one a day at a random moment, from their
  own seeded stream, so they never shift another draw; the scenario's
  opt-in may switch them off; D332's quiet periods drop them too (the
  stream untouched); worded by the player character's rules, never
  about the player's company, placeholders from D333's list. The feed
  then carries about 10 items a week; telling flavour from news that
  matters is left to ux-writer's v0.7 design. Call in the owner's
  stead (W33). Now in: [roadmap](../docs/roadmap.md) v0.7.
- **D336 (2026-12-10): wave 1's catalogue calls confirmed (chunks 1a,
  1b):** kind fields required and whole where counted, clocks' hours
  1–720, presets each optional (one at least), durations in days,
  `sources` or `assumption` per model, `id` the file name; best effort
  `{business, 27}`. Chunk 1b's "missing `hardware/` an I/O error" is
  superseded by D338. Call W35. Now in: MS §6.3, §7.3, §9.3.
- **D337 (2026-12-10): wave 1's launch objective calls confirmed
  (chunk 4):** the push's end, its "announced" moments, its run left
  out, the view's names, its own state section, an offer adding it,
  and the A7 and idle-run warnings as built. Call W35. Now in: MS §5,
  §12.3 item 19, §15.1.
- **D338 (2026-12-10): wave 1's loading and resolution calls confirmed
  (chunk 2):** a missing `hardware/` an empty catalogue, an invalid
  file left out with a warning, the live server re-reading it, an
  override replacing a field whole, the omitted-at-default list, the
  stage-3 codes. Call W35. Now in: MS §5, §7.2, §7.4, §14.
- **D339 (2026-12-10): site ids join the namespace of boxes, segments
  and parts,** not one of their own as chunk 2 built: an action names
  its target by id alone and `install_part` takes a box or a site, so
  a shared id would be ambiguous. Fix in chunk 9 (stage 3's
  `duplicate_id`, one fixture). Rejected: a target kind in the action
  body (an API change for nothing). Call W35. Now in: MS §6.3; build
  plan chunk 9.
- **D340 (2026-12-10): a model's `shop: shown` is not written in
  canonical JSON,** being its default (MS §5's rule); chunk 2 writes
  it when given, so the same scenario could hash two ways. A size's
  mark stays written when given (an unmarked size is not `shown`).
  Fix in chunk 7. Call W35. Now in: MS §5; build plan chunk 7.
- **D341 (2026-12-10): plan v5:** `archgm bench` and the playtest
  launcher load the catalogue (chunk 2 left them with none, so chunks
  16, 23, 24 could not run a hardware scenario), in chunk 14, the
  earliest chunk before them that loads scenarios; the generated
  schema's and UI types' growth (~1,300 and ~1,500 lines) watched at
  M3. Wave driver's request. Now in: build plan chunk 14, M3.
- **D342 (2026-12-10): the shop's state lives inside the hardware
  section** (W2-b corrected), present with the `hardware` block; a
  size's mark is scenario data, not state. The plan's own section "or a
  marked size" was plan v1's wording, not an owner ruling, and
  contradicted MS §5's one section. Wave 2 preflight correction 1.
  Call W36. Now in: MS §5; build plan Read first, chunk 7.
- **D343 (2026-12-10): S1, a `hidden` size is unlocked by
  `unlock_sizes`:** a marked size starts out of every resize list; an
  accepted `unlock_sizes` adds a `hidden` one for its box, a `more` one
  never (MS §12.3 item 10). The existing size unlock, so no new effect.
  Rejected: `hidden` permanent for sizes. Call W36. Now in: MS §11;
  build plan chunk 7.
- **D344 (2026-12-10): S2, service fees count in the billing notice's
  `expenses`;** booked with the recurring expenses (MS §13), so the
  notice still tallies its batch. Rejected: a `service_fees` field (an
  API, design and wording change for a split the ledger already shows).
  Call W36. Now in: MS §13; build plan chunk 8.
- **D345 (2026-12-10): wave 2 preflight's 17 readings confirmed as
  read** (part list order, generation 0, 365-day year, the cause's
  precedence, the UPS and overlaps, drawn durations, `shown` read as no
  mark, `catalogue_change` always with effect, site boxes never
  metered, service fees' order and subject, totals absent without
  hardware). Call W36. Now in: MS §5, §8.2, §8.4, §11, §12.3, §13, §14.
- **D346 (2026-12-10): chunk 8's service fees read the game's part
  list** (an in-wave edge 5 → 8 under W2-a), so chunk 9's installed
  lines bill with no change to chunk 8; split rule 8a (kinds, bookings,
  no hosting for site boxes) / 8b (service fees, G6), so 8a can run
  while G6 is open and chunk 9 needs 8a only. Rejected: reading the
  scenario and switching in chunk 9. Now in: build plan chunks 8, 9, G6.
- **D347 (2026-12-10): wave 2 preflight corrections 2–5 and 7, and the
  Atoms lines:** part and site targets in `semantics.go` with their
  fixtures (5, 6), the duration-range parameter type (6), M4 on chunk
  5's `first-server-hardware` (the reference comes in wave 6),
  `unlock_models` in `effects.go` (7), chunk 8's `Config` files,
  chunks 13–14's later Revisions. Now in: build plan chunks 5–8, 13, 14, M4.
- **D348 (2026-12-10): wave 2's Revisions R5.1–R8.8 (with wave 1's
  carry-overs R5.7, R5.8, R5.10) written into chunks 5–8.** All are
  additive enumeration updates covered by the owner's go for v0.4,
  except two that change a STABLE business atom's meaning: R7.10
  (`rule_resize_action`, D343) and R8.8 (`rule_notice_kinds`, D344);
  those wait for the owner at the wave sync. Now in: build plan chunks 5–8, G14.
- **D349 (2026-12-10): O36 ruled, the rent covers the landlord's
  line:** a line on a `shared` site books no `service_fee`, has no
  upcoming or Costs row, its `monthly` null; a GM who wants it paid
  sets a recurring expense. Owner's ruling, the recommended option
  taken ("i'll bow to your recomendations for now, if needed we will
  alter these revisions afterward"), open to revision. Closes O36 (ux
  Q66, ux-writer's), G6. Now in: MS §12.3 items 1, 11, §13; build plan chunks 8, 13.
- **D350 (2026-12-10): G14 signed off:** R7.10 (`rule_resize_action`:
  sizes marked in the shop kept off the resize list) and R8.8
  (`rule_notice_kinds`: billing's `expenses` include the service fees)
  apply at wave 2's sync. Owner's ruling, same words as D349. Now in:
  build plan G14, chunks 7, 8.
- **D351 (2026-12-10): chunk 8 runs whole;** its 8a/8b split (D346)
  existed only to run around G6, cleared by D349, and the chunk is
  sized as one. D346's in-wave edge 5 → 8 stays. Now in: build plan
  chunks 8, 9, waves table.
- **D353 (2026-12-10): wave 2's chunk owners' calls confirmed as
  built (chunks 5, 6a, 6b, 7, 8):** `InstallPart(id, place, at, model)`,
  parts installed in play in a sub-list; mark bytes; `catalogue_change`'s
  fields on any kind; the battery set on a cut from mains; boots only
  where the site was off; a UPS replaced in a cut acting at power's
  return; equal ends a plain duration; a switchless site internal;
  every caller must reach. Call W37. Now in: MS §5, §8.4, §8.5, §11.
- **D354 (2026-12-10): a part `install_part` adds is `part-<n>`,** `n`
  the smallest from 1 free in the shared namespace (MS §10 named none;
  chunk 5 takes the id as given). Deterministic, a valid identifier,
  short enough for an observable's name. Rejected: `<place>-<kind>-<n>`
  (over 40 characters, kinds hold `_`). Call W37. Now in: MS §10;
  build plan chunk 9.
- **D355 (2026-12-10): a box's reach checks the callee's site only;
  a cloud box always serves when up.** Chunk 6b also checked the
  caller's site, so a cloud box called from a site cut off stopped
  serving every journey, with no cause. Such a request never exists
  (its site's first box is unreached). Fix in chunk 12. Call W37. Now
  in: MS §8.5; build plan chunk 12.
- **D356 (2026-12-10): host metrics count an up box that does not
  serve, as idle;** the player's reach, not serving, gives "no data".
  Chunk 6b's code blanked a box behind a dead line even for a player
  on site, and showed one only its own site calls from afar. Apdex and
  error rate unchanged. Fix in chunk 12. Call W37. Now in: MS §8.5;
  build plan chunk 12.
- **D357 (2026-12-10): a fee is the price when subscribed** (chunk 8
  read the scenario's, so a line installed in play after a
  `catalogue_change` would pay the old price); a line's fee label names
  its site too, a contract's its box. Fix in chunk 9. Call W37. Now
  in: MS §10, §12.3 item 1, §13; build plan chunks 9, 13.
- **D358 (2026-12-10): a size's `shop: shown` reads as no mark and is
  not written,** as a model's (D340): chunk 7 made it act unmarked, so
  writing it gave one scenario two hashes. Corrects D340's size half.
  Fix in chunk 9. Call W37. Now in: MS §5, §11; build plan chunk 9.
- **D359 (2026-12-10): the player's words:** `unlock_models`' offer
  text names models by label (chunk 7 gave ids); a `hidden` size is in
  the shop only once in a box's list (chunk 13); the validation report
  drops "on" for a targetless event (chunk 14). Call W37. Now in: MS
  §11, §12.3 item 10; build plan chunks 13, 14.
- **D360 (2026-12-10): a line subscribed in play pays from the first
  1st after the ISP installs it** (wave 3 preflight S1), at the price
  of the day subscribed (D357); the upcoming 30 days show it from that
  1st. ISPs bill from activation, and chunk 8 already bills the lines
  in the part list. Rejected: paying from the next 1st after
  subscribing, for a line not yet working. Call W38. Now in: MS §10,
  §13; build plan chunk 9.
- **D361 (2026-12-10): `by: self` while travelling** (S2) is offered
  only for a part at the trip's destination, joining its `then`, delay
  the travel left, cost 0.00; never for a part elsewhere (a trip is not
  redirected). A swap or install with no doer available is not offered.
  Call W38. Now in: MS §9.2; build plan chunk 9.
- **D362 (2026-12-10): a ticket's clock counts its part's site's
  business hours;** a supplier's view gives the hours of each site it
  covers when its clock counts them (S3), not one figure for a
  supplier spanning sites. Call W38. Now in: MS §9.3, §12.2; build
  plan chunks 11, 13.
- **D363 (2026-12-10): MS §12.2's notice list names `ticket_updated`**
  (S4), as §12 and §12.3 items 15–16 already did. Wording only. Now
  in: MS §12.2.
- **D364 (2026-12-10): wave 3's capture choices ratified (W3-a, W3-b,
  42aa5cc), none corrected:** supplier ids `<kind>:<id>`, tickets
  `ticket-<n>` (neither a target, so outside the shared namespace);
  `by` optional, defaulting to the listing's first doer; the listing's
  order boxes, sites, parts, offers; `max_count` per model for
  `order_part`; `hardware_rev` kept in the state (a count of history,
  not derivable); an order's price and lead time read when placed.
  Call W38. Now in: MS §9.2, §10, §12.2, §12.3 item 6.
- **D365 (2026-12-10): wave 3's preflight corrections written into
  chunks 9–12** (R9.1–R12.3). R9.3, R9.5, R12.1 and R12.3 revise
  STABLE atoms; they are forced at the wave sync under the owner's go
  for the full v0.4, as D348/D350 did, and listed for the end review
  (G8); R12.1 only words D356. Contract stays 0.2.0. Call W38. Now in:
  build plan chunks 9–13.
- **D366 (2026-12-10): `hardware_health` is granted site by site,**
  by a site's optional `sensors` trait (`sensors: [hardware_health]`,
  none by default; canonical JSON after `spares`, left out when empty,
  so no hash moves); stage 3 refuses a non-hardware sensor and a
  repeat. An addition to format 1; the Contract does not move. Reason:
  coverage is per site in the spec and the code, and one scenario can
  teach a watched office beside an unwatched rack. Rejected: one
  block-wide `hardware.sensors`. Call W39. Now in: MS §6.2, §7.4, §12;
  scenario-format.md §5, §9; build plan chunks 12, 13, 15.
- **D367 (2026-12-10): the validator reads the real values** (chunk
  12: `ablation.go` on `OmniscientValue()`); it measures the scenario,
  not the player's sight. The omniscient view and stream switch too
  (chunk 13). Call W39. Now in: build plan chunks 12–14.
- **D368 (2026-12-10): the boot after the player's swap shows whoever
  swaps** (a contractor too): a per-site-box flag in the hardware
  state, set by the swap, cleared when the boot ends or power is lost
  (chunk 12; saves disposable before v1.0). Rejected: showing it only
  where the site is known, against MS §12.3 item 3. Call W39. Now in:
  MS §12.3 item 3; build plan chunk 12 (R12.8, R12.9).
- **D369 (2026-12-10): no hardware observable for a part installed in
  play, in v0.4:** the list stays fixed at the start; such a part's
  status still shows in the inventory where known, its box's array and
  its site's power stay watched. Growing the list in play is O45.
  Call W39. Now in: MS §12; build plan chunk 12 (R12.4).
- **D371 (2026-12-10): wave 3's chunk owners' calls confirmed as
  built (chunks 9a, 9b, 10, 11, 12),** but for D374–D376: a trip under
  way once accepted; an arrival stops a batch, not the speed; a
  rebuild reads the first in-sync members and lasts the longest sync;
  a reinstall announced by `action_started`, a rebuild by
  `rebuild_started` (`box`, `ends`); spares and places held; `cost_note`
  kept; `about`'s values `{id}`; a known incident counts as open; a
  ticket keeps its supplier (no line changes model in v0.4); an
  uncovered site has no hardware observable, even omniscient. Call W40.
  Now in: MS §5, §8.3, §9.1, §10, §12, §12.2, §12.3, §13; build plan
  chunks 13, 17.
- **D372 (2026-12-10): the availability section encodes an action by
  its name,** as the state encodes every other kind; a size keeps its
  index in the scenario's catalogue. The registry index moved the
  `offers` golden's hashes with every new action (three re-records in
  wave 3). Rejected: a fixed id per action (a second numbering to
  keep). Chunk 14, re-recording `offers` alone, hashes only. Call W40.
  Now in: MS §5; build plan chunk 14.
- **D373 (2026-12-10): `rebuild_failed` on a known site: the array
  shows lost at once, the notice comes at the scheduled end** (chunk
  12's reading, confirmed): the notice always ends the player's work,
  and the listing never moves early. Call W40. Now in: MS §8.3.
- **D374 (2026-12-10): `by` with a line's model is refused
  `invalid_params` on any site;** chunk 9b dropped it where another
  model listed `by` and refused it where none did, so one request had
  two answers. The design sends a line `{model}` only. Fix in chunk 13.
  Call W40. Now in: MS §10; build plan chunk 13.
- **D375 (2026-12-10): only the ISP's and the landlord's tickets become
  known incidents;** a vendor's ticket on a working part closes
  `no_fault_found`, outage or not (chunk 11 took any part, reading MS
  §10 literally): a disk's vendor knows nothing of a network outage.
  Fix in chunk 13. Call W40. Now in: MS §10, §12.3 item 15; build plan
  chunk 13.
- **D376 (2026-12-10): a part's listing entries carry the part's
  label** ("Swap_part Disk d1 of App server"), not its id (chunk 9a),
  as its notices do. Fix in chunk 13. Call W40. Now in: MS §10; build
  plan chunk 13.
- **D377 (2026-12-10): wave 4's preflight corrections written into
  chunks 13–15;** G3 done (ATD e46bb88). `req_player_view`,
  `rule_scenarios_listing` and `rule_player_view_costs_block` forced
  STABLE at the preflight, `req_headless_tools` and the ARCH atoms at
  the sync, under the owner's go for v0.4 (as D365), listed for G8. No
  chunk's work or wave 4's order changes. Call W41. Now in: build plan
  chunks 13–15, gates.
- **D378 (2026-12-10): W4-a's own calls ratified:** a boot's
  `started_tick` is the tick the box began restarting; `costs.service_fees`
  is present only with a hardware block (a hardware-free game unchanged
  byte for byte); the omniscient view shows whether a rebuild's URE draw
  hit (MS §12: the omniscient view adds every draw). Call W41. Now in:
  atom `specification_v04_view_documents`; build plan chunk 13 (R13.5).
- **D379 (2026-12-10): MS §12.3 items 4, 6 and 11 worded as built and
  designed:** `then` holds every action waiting for arrival, only a swap
  marking `pending`; `hardware_rev` moves on anything of the hardware
  the view shows (the projection, open-ended); the total monthly cost
  counts the service fees (the design's reading). Call W41. Now in: MS
  §12.3.
- **D380 (2026-12-10): the contract stays 0.2.0** for `req_player_view`'s
  narrowed Hidden clause. 0.2.x is the v0.4 set, unreleased; the
  clause opens only on a site box, which exists only under 0.2.x, so
  every guarantee a 0.1.x client relied on holds word for word, and
  nothing released under 0.2.0 promised otherwise (as D365). Rejected:
  PATCH 0.2.1 (marks no released boundary); a MINOR (nothing breaks).
  Call W41, for G8. Now in: atom `contract_arch_gm` (unchanged).
- **D381 (2026-12-10): wave 4's chunk owners' calls confirmed as
  built (chunks 13a, 13b, 14, 15a, 15b),** but for D382–D385: the
  validator's (warning codes, `hardware` after `renewals`, what counts
  as unrepairable, retirement strictly before the start, unlocks,
  cuts, the launcher); the views' (a part's `price` and `monthly`,
  contracts as fee rows, `orders[]`, `failure_curve`, progress in whole
  percent, clocks in words, `omniscient.hardware`, the omniscient shop
  listing hidden models, open strings, optional keys, `about` null);
  no CLI command for the scenarios listing in v0.4 (`game state` names
  the sites from `game new`; the playtester has its brief);
  `decodeTickets` left lenient (saves disposable, D302); the player
  reference's new wording; the skills' layout. Call W42. Now in: MS
  §12, §12.3, §14, §15.2.
- **D382 (2026-12-10): the runway at zero customers counts what the
  start really charges each month:** cloud boxes' hosting at their
  starting sizes, the recurring expenses and the service fees (the
  costs block's monthly total); never a site box's size price, which is
  never charged (chunk 14 counted it; `hw_priced_size` stays, a
  warning on the GM's data). Fix in chunk 16, before chunk 24 writes
  its reports; it revises STABLE `module_validate` and
  `rule_validator_report_contents`, forced at that sync under the
  owner's go (as D377), for G8. Call W42. Now in: MS §14; build plan
  chunks 16, 24.
- **D383 (2026-12-10): the CLI's actions text prints what the listing
  carries:** each option's figures (a size's, a model's price, lead
  time and most, a doer's delay and cost) and `open_ticket`'s
  supplier, expected-by and cost; it printed ids only. The playtester
  reads that text, and the player reference promises it (MS §12.1
  item 1 binds every client). Fix in chunk 16, before chunk 24's
  playtests. Call W42. Now in: MS §12; build plan chunks 16, 24.
- **D384 (2026-12-10): `ui-hardware`'s office gains remote hands;**
  the colo keeps a contractor only and stays unwatched (chunk 13a's
  reason), the office is watched by its sensor anyway. Without it the
  UI chunks never meet the `remote_hands` doer chunks 19 and 20 must
  show. Fix in chunk 17. Call W42. Now in: build plan chunk 17.
- **D385 (2026-12-10): `scenario-writing`'s YAML files kept valid by a
  Go test** (`template.yaml`, `example-v03.yaml`, `example-v04.yaml`
  pass `archgm validate`, as `hardware-catalogue`'s template already
  does), in chunk 16; `tuning-money.md`'s "section Capacity above"
  points at `tuning-capacity.md`, in chunk 23. The gate checked the
  files by hand only. Call W42. Now in: build plan chunks 16, 23.
- **D386 (2026-12-11): wave 5's preflight corrections written into
  chunks 17–22** (ATD 1eab768): each chunk's governing atoms and W5-a's
  two captures named, R17.1–R17.4, R18.1, R22.1–R22.4, chunk 17's Go
  tests moved by D384. Six STABLE atoms are revised, all additive,
  forced at the sync under the owner's go (as D377); the contract
  stays 0.2.0. Call W43. Now in: build plan chunks 17–22, G8.
- **D387 (2026-12-11): the "Support tickets" words are chunk 17's,
  whole:** the Counts noun, the notice, the glossary, the Customers
  tab's and the alert rule form's words, with the tests reading them;
  the map's segment names no ticket count. One string file and one
  noun feed every screen, so one chunk keeps them consistent. Call
  W43. Now in: build plan chunks 17, 18, 22.
- **D388 (2026-12-11): `ui-hardware`'s office stays attended (D384
  kept):** remote hands attend their site at all times (W23), so the
  office is known even offline with the player away. The UI still
  meets an unknown site in the colo (no hands, no sensor) and "no
  data" readings on the offline office; the sensor-but-unreachable
  case stays in Go tests, without the hands. Call W43. Now in: build
  plan chunk 17.
- **D389 (2026-12-11): a connection's first frame with a
  `hardware_rev` past the opening read's cut-off calls for a state and
  listing read;** later frames compare with the latest one received
  (W5-a). The state document carries none; one read per connection
  beats an API change in a UI wave. The game handoff's "Hardware
  re-read" follows (ux-writer). Call W43. Now in: build plan chunk 17
  (R17.3).
- **D390 (2026-12-11): wave 5's chunk owners' calls confirmed** where
  they touch the spec: unknown statuses, kinds and doers shown as sent
  (open strings, W1); `failure_curve` the only disclosure; the shop
  lists five kinds (a support contract is placed by the scenario
  only); an order's count bounded by the listing's `max_count`; the
  result's hardware totals only with a site and `hardware_costs`; the
  UI's hand-copied test views kept (the E2E reads the server). The UI's
  design calls are ux D188–D206. R17.4's fallback corrected to ux D191.
  Call W44. Now in: build plan chunk 17 (R17.4).
- **D391 (2026-12-11): a reinstall's `action_started` carries kind
  `reinstall`,** the work started, as the box's `action` kind does;
  the server sent the action, `rebuild_array`, and its text
  "Rebuild_array of …". Fix in chunk 16, before its golden cases
  record it. Call W44. Now in: MS §12; build plan chunk 16.
- **D392 (2026-12-11): a listing entry's `label` is words, never an
  action's id** ("Rebuild array of App server", "Swap Disk d1 of App
  server", "Accept offer: …"; ux D198), offers' included though they
  date from v0.2: the labels reach the CLI and every client, and no
  replay records them. Fix in chunk 16. Call W44. Now in: MS §10;
  build plan Read first, chunk 16.
- **D393 (2026-12-11): an objective names its push by the push's
  segment and its account by `account_label`** (ux Q67; 22b's account
  not held showed its id too). Rejected: a GM-written push `label` (a
  format field, a stage-3 rule and the skills, for a name the segment
  already gives, as the push's notices do). Two pushes on one segment
  differ by their dates once announced. Words: ux-writer, G15. Build
  in chunk 25. Call W44. Now in: MS §12.3 item 20, §15.1; build plan
  chunk 25, G15.
- **D394 (2026-12-11): `marketing_push_announced` and
  `marketing_push_started` call for a state read:** they change the
  push objective's mode, and nothing else re-reads it in time. Chunk
  25. Call W44. Now in: MS §12.3 item 21; build plan chunk 25.
- **D395 (2026-12-11): the repair ticket form reads the listing when
  it opens:** `expected_by` is computed from the time of asking, so a
  listing read on the last event can be minutes old; durations need
  no read. The state while it reads is ux-writer's (G15). Chunk 25.
  Call W44. Now in: MS §12.1 item 7; build plan chunk 25, G15.
- **D396 (2026-12-11): the Site tab's entries owe the parity spec too;
  19's site.spec does not cover them** (it checks swap doers, not the
  site's offer against the listing; install on a site and its models
  untested). Chunk 25 adds them to `parity.spec`. Call W44. Now in: MS
  §16; build plan chunk 25.
- **D397 (2026-12-11): wave 5's UI carry-overs make chunk 25, in wave
  6,** not part of chunk 16: 16 is the Go chunk the playtests wait on,
  and 25 waits on wave 5 and a design gate 16 must not. 25 needs a
  peek before it starts. Call W44. Now in: build plan chunk 25, waves.
- **D398 (2026-12-11): a hardware notice names parts, suppliers and
  models from its own label fields, as built** (R17.4 corrected): a
  part by its inventory label, else `part_label`; a supplier and a
  model by `supplier_label`, `model_label` (MS §12.3 item 8 sends them
  for that). Only an unknown site or box id falls back to the
  server's text; a part, supplier or ticket id never needs to. Call
  W44. Now in: build plan chunk 17 (R17.4).
- **D399 (2026-12-11): the push objective's period reads "from {from}
  to {to}" once announced, "over the launch" before** (ux D205, as
  built); "over {push}" in MS §15.1 and R22.4 was the mode's name, not
  its words. Call W44. Now in: MS §15.1; build plan chunk 22 (R22.4).
- **D400 (2026-12-11): an unknown doer in a notice falls back to the
  server's text, as built** (`part_swapped`, `part_installed`): the
  notices' fallback rule, words either way. D390's "doers shown as
  sent" holds for the part row and the repair form (ux D194) only. No
  fix. Call W44. Now in: build plan chunk 17 (R17.4).
- **D401 (2026-12-11): the scenarios listing's objectives carry
  `segment` and `account_label` too,** through one struct the state's
  `Objective` and the listing's `ObjectiveSpec` both embed (as `Mode`),
  since the briefing page reads the listing before a game (ux-writer,
  clearing G15). Chunk 25. Call W44. Now in: MS §12.3 item 20; build
  plan chunk 25.
- **D402 (2026-12-11): G7's game master brief written** (audit rows
  A8–A13): the scenarios' text by the `game-master` agent; the skill
  files (which its stance bars it from) applied by chunk 23's owner as
  given; example-v04's briefing and the push tuning note follow too;
  first-server's idle whole-game case and the UI's briefing test follow
  A8. Call W45. Now in: [gm-brief-player-character.md](versions/v0.4/gm-brief-player-character.md); build plan chunk 23, G7.
- **D404 (2026-12-11): launch-week judged by the push's lost prospects
  (`at_most` 5) and by shops lost unhappy (15),** the latter carrying
  "stay sized for those it brings", which the 75 carried; no new
  playtest. Rejected: a `customer_count` floor (the sized-back-down
  line ends above 50). Call W45. Now in: the brief, A2, Part C.
- **D413 (2026-12-11): chunk 24's game master requests logged, none for
  v0.4:** O51–O55. `tuning-hardware.md`'s advice to script a
  `part_failure` on a worn UPS is corrected now (it also fails a UPS
  swapped in before it fires; use the model's draw with a use-level
  failure override, or script it only before any replacement can
  arrive). The shop mark of a support model waits for O51. Call W46.
  Now in: [open-questions.md](open-questions.md) O51–O55.
