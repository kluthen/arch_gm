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
D176 and D533 were never issued (D533 reserved, then unused).
D259–D309 (v0.3's partial archive, then v0.4's preparation: the
owner's rulings and the calls the owner reviewed, W1–W25) in
[archive/v0.4-built/decisions-D259-D309.md](archive/v0.4-built/decisions-D259-D309.md);
where each now lives: [archive/v0.4-built/README.md](archive/v0.4-built/README.md).
D415–D481 (v0.5's preparation: the owner's rulings and direction, the
calls the owner confirmed with the master spec, the lexicon's terms) in
[archive/v0.5-built/decisions-D415-D481.md](archive/v0.5-built/decisions-D415-D481.md);
where each now lives: [archive/v0.5-built/README.md](archive/v0.5-built/README.md).

From D310 the entries are v0.4's, after its preparation: the owner's
rulings and, marked "Call W…", calls made in the owner's stead, kept
live for the owner's end review (v0.4's plan gate G8, its
[review register](versions/v0.4/review.md)); D318–D320, D322 and
D327–D335 are the roadmap's v0.7, D405–D412 its v0.8 (taken on branch
`roadmap-v0.8-architecture`, merged after v0.4 was built), all kept
live for those versions. In them, "MS v0.4" (or "MS" in an
entry about v0.4) is the [v0.4 master spec](versions/v0.4/master-spec.md).
From D482 the entries are v0.5's after its preparation: D482 is the
roadmap's v0.6, kept live for it; D483 onwards are the owner's rulings
and the calls made in the owner's stead while v0.5 was built, kept
live for the owner's end review (the
[wave log](versions/v0.5/wave-log.md)'s owner end-review lists). In
them, "MS v0.5" is the [v0.5 master spec](versions/v0.5/master-spec.md).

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
  priority queues; a `writes` share on steps; more boxes (v0.7; moved
  to v0.5 by D415). Calls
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
- **D405 (2026-12-11): a milestone joins the roadmap at v0.8, the
  service's architecture:** the software (modules, each with its
  workload and load profile) apart from the hardware, linked by
  placement; workloads per request, per active customer, on a schedule
  or fed by another module; the player splits, places and connects
  them; the starting shape the game master's; partial failure for
  customers; a second map view. Named by D411. Owner's ruling.
  Now in: [roadmap](../docs/roadmap.md) v0.8; [extension-points.md](extension-points.md) v0.8 row.
- **D406 (2026-12-11): the versions after v0.7 move up by one again**
  (scaling out v0.9 … security v0.15), as D319 did; the roadmap's
  table gains a column per date. Owner's ruling. Now in:
  [roadmap](../docs/roadmap.md), "Inserted at v0.7 and v0.8".
- **D407 (2026-12-11): v0.5, v0.6 and v0.7 prepare for v0.8** without
  building any of it: each names what it acts on by kind and id, never
  "the box" where it means the data or the software. Owner's ruling;
  the items per version are spec-writer's, from it. Now in:
  [roadmap](../docs/roadmap.md) v0.5–v0.7 "Prepares for v0.8",
  cross-cutting tracks.
- **D408 (2026-12-11): from v0.8 the player character has a say in the
  service's architecture,** how it is built; D303 stays (what the
  service does and its price are the company's). Owner's ruling. Now
  in: [player-character.md](player-character.md) §3 (a forward note),
  §8; [roadmap](../docs/roadmap.md) v0.8.
- **D409 (2026-12-11): O49 ruled: network and data traffic is part of
  v0.8:** traffic attributed to the module that sends it on a line,
  and several notification channels to one recipient; it complements
  v0.6; its overlap with third parties (v0.14) kept as a note, not
  merged. Owner's ruling (amending a first "candidate milestone,
  unscheduled" the same day). Now in: [roadmap](../docs/roadmap.md) v0.8.
- **D410 (2026-12-11): v0.8's working terms** in the lexicon: logical
  and physical view, placement, workload, load profile, monolith,
  scheduled and batch job, message queue, network hop, noisy
  neighbour, shared fate, partial failure, deployable unit, traffic
  attribution, notification channel;
  *recipient* or *provider* for the owner's *partner*; *module* and
  *deployable unit* by D411. Spec-writer's, by the lexicon rule. Now
  in: [lexicon](../docs/lexicon.md), "The service's architecture".
- **D411 (2026-12-11): O50 ruled: a unit of the service's software is
  a *module*,** modules deployed together a *deployable unit*; v0.8 is
  "The service's architecture: modules and where they run". *The
  service* stays what the company sells, *component* a box's kind.
  Owner's ruling, on spec-writer's proposal. Now in:
  [roadmap](../docs/roadmap.md) v0.8; [lexicon](../docs/lexicon.md).
- **D412 (2026-12-11): D327 revised: network delay arrives at v0.8,**
  with the hop between machines, a cost of splitting modules across
  machines; modules on one machine call each other without it, and
  only without the network delay: the call's own work and the called
  module's failure still count (owner, same day).
  Latency from distance, regions and the internet exchange point event
  stay with going global (v0.12) and the eras. Owner's ruling. Now in:
  [roadmap](../docs/roadmap.md) v0.7, v0.8, v0.12, eras;
  [extension-points.md](extension-points.md) v0.8 and v0.12 rows;
  [lexicon](../docs/lexicon.md) *network delay*.
- **D413 (2026-12-11): chunk 24's game master requests logged, none for
  v0.4:** O51–O55. `tuning-hardware.md`'s advice to script a
  `part_failure` on a worn UPS is corrected now (it also fails a UPS
  swapped in before it fires; use the model's draw with a use-level
  failure override, or script it only before any replacement can
  arrive). The shop mark of a support model waits for O51. Call W46.
  Now in: [open-questions.md](open-questions.md) O51–O55.
- **D414 (2026-12-11): v0.4 is built, its release gate under way;
  what is closed is archived, the rest stays live for the owner's
  items** (G8–G11): D259–D309 (v0.3's partial archive; v0.4's
  preparation, every entry the owner's ruling or a call the owner
  reviewed, W1–W25) and O24–O28, O31–O36, verbatim. From D310, v0.4's
  entries, its review register and every v0.4 document stay live for
  G8; v0.7's entries (D318–D320, D322, D327–D335, O37–O42) stay live
  for v0.7. Now in: [archive/v0.4-built/README.md](archive/v0.4-built/README.md).
- **D482 (2026-12-14): an overview of every backup policy and copy,
  the 3-2-1 rule at a glance, is v0.6's, not v0.5's.** Closes ux Q81.
  Owner's ruling. Now in: [../docs/roadmap.md](../docs/roadmap.md)
  v0.6; [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §31.
- **D483 (2026-12-14): an unsaved policy's estimate is a read-only
  `POST /v1/games/{id}/policies/estimate`** with `set_policy`'s
  parameters, answering the estimate's lines, no time moving; the UI
  sends it after a pause in editing. Answers ux Q78 (its default).
  Call for the owner's review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D484 (2026-12-14): the restore offer** (the listing's `restore`
  entry per box) lists the copies with their facts and state, the
  restorable windows, the modes that apply (`partial` only for a loss
  the player was told of), the test boxes, and an image restore or the
  reinstall on a box down for a lost array or encryption. Answers ux
  Q79. Call for the owner's review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D485 (2026-12-14): the durability notice kinds and fields** (ux
  Q80's list, plus `region_outage`); a deleted policy's copies are kept
  until their retention and locks end. Answers ux Q80 (its default).
  Call for the owner's review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3,
  §21.4.
- **D486 (2026-12-14): the player view marks an encrypted box**
  (`encrypted: true`, from the ransom note, which already tells the
  player) **and gives a run's progress share** (the tool's own report,
  as a restore's; a line share and rate stay hidden). `cause` stays
  omniscient. Answers ux Q82 (its default), checked against the
  visibility rules. Call for the owner's review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.1.
- **D487 (2026-12-14): the durability refusal codes** `policy_exists`
  (`id`), `too_many_policies` (`id`), `box_down` (`box`), `no_room`
  (`box` or `into`), `restore_running` (`box`, also refusing
  `rebuild_array`), `hardware_work` (`box`), as ux-writer proposed,
  with their paths. Call for the owner's review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D488 (2026-12-14): the owner approves v0.5's UI specimens, the
  backups set included** ("agreed with ux"): G3 passed. G4 checked
  done: ux D474–D477 and D491 (merged b37acaa) bring the handoffs in
  line with D475, D477 and D480 and close ux Q68–Q72. Owner's ruling.
  Now in: [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md)
  (Gates).
- **D489 (2026-12-14): a NAS's hardware model is a part of a new kind,
  `enclosure`** (field `bays`, 1 to 24): one per object-storage box on
  a site, installed at the box; its array holds at most `bays` disks;
  price at order and lead time, no life and no failure in v0.5 (its
  disks and power supplies fail). Answers wave 1's preflight (MS §20
  names a NAS as a catalogue model; v0.4's part kinds have none). Call for the
  owner's review. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 3, 6.
- **D490 (2026-12-14): cloud object storage's offer** is a size
  `for: object_storage` with `iops` (5,500), `mb_s` (1,000) and
  `price_gb_month` (0.023), no vCPUs, memory, disk or monthly price;
  `latency_ms` is the box's parameter, 20 by default, 1 on a site, so
  a NAS's size carries no rate. The format is chunk 1's, the billing
  chunk 6's. Call for the owner's review. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 1.
- **D491 (2026-12-14): the hardware catalogue's intent is revised, not
  added to:** `req_hardware_catalogue` (the rates, kinds `removable_disk`
  and `enclosure`) and `req_starting_hardware_catalogue` (thirteen
  models) list every field and model, so a new rule beside them would
  leave them false. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 3.
- **D492 (2026-12-14): a step's `from` naming the step just before it,
  and an `id` equal to its box id, are read and written as absent**
  (documentalist's call confirmed): they are MS §7.1's defaults, and a
  file that writes a default hashes as one that leaves it out. Now in:
  `specification_scenario_canonical_v05_defaults`.
- **D493 (2026-12-14): the owner approves the calls D489 (the NAS's
  `enclosure` part kind) and D490 (object storage's offer shape)**
  ("decisions agreed"): they are owner's rulings now and no longer
  wait on the end review. Owner's ruling. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 1,
  3, 6.
- **D494 (2026-12-14): a hardware model is resolved in full, its rates
  included; the v0.4 replays naming one are re-recorded** (chunk 3's
  option (c)). The owner, 2026-12-14: "saved replays aren't blocking
  to be removed (if that's part of our testing framework we will redo
  the recording, should it becomes necessary)". On merit: one
  resolution rule as in v0.4, no use-detection shared by chunks 6 and
  10, and the shop can show a disk's rates. Rejected: (a) rates kept
  only where used (a second rule to keep the bytes), (b) defaults per
  medium (catalogue tied to engine defaults). Call for the owner's
  review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §5; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) Read first, chunk 3.
- **D495 (2026-12-14): chunk 3's values and limits.** Sourced: hdd-4tb-nas
  180 MB/s (HW-08, ST4000VN008); hdd-4tb-pro 220 MB/s (Seagate IronWolf
  Pro sheet DS1914.12, seagate.com/www-content/datasheets/pdfs/ironwolf-pro-16tb-DS1914-12-2004US-en_CA.pdf);
  ssd-1tb 88,000 IOPS, 530 MB/s, the lower of read and write (Samsung
  870 EVO sheet Rev1.1, download.semiconductor.samsung.com); isp-consumer
  500, isp-pro 800, isp-enterprise 1,000 Mbit/s upload (Orange Livebox
  fibre entry tier; OVHcloud FTTH pro; OVHcloud FTTO); switch-8p 1,000
  (TP-Link TL-SG108 sheet). Stated assumptions: HDD IOPS 60 (5,900 rpm)
  and 75 (7,200 rpm), from rotation and seek (no datasheet gives it),
  and the builder's calls: removable disk 120 MB/s, no life or curve,
  8 per box; lead times 3 d and 5 d. An enclosure goes only in a site
  object-storage box, a removable disk only in a site box. Call for
  the owner's review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §14.3; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 3, 6, 10.
- **D496 (2026-12-14): the owner approves D494, and states the rule
  behind it: golden replays evolve with the engine.** The owner: "ok:
  indeed i expect the engine to evolve with version, so it stand to
  reason that replays will get to evolve as time goes on as well." A
  version re-records a replay when its change needs it, saying why,
  each re-recording logged; byte-identity stays the proof where nothing
  calls for a change. D494 is an owner's ruling now; D495 still waits
  on the review. Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §5;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) Read first.
- **D497 (2026-12-14): golden replays guard drift within a version;
  old ones are re-recorded, not discarded (refines D496).** The owner:
  "golden replays are here to validate drift within a known version.
  Note though: we should still be somewhat smart about trashing old
  replays." A replay that still exercises something is re-recorded;
  one is dropped only when what it covers is gone or covered by
  another case, said and logged. Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §5;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) Read first.
- **D498 (2026-12-14): committed scenarios evolve with the engine too;
  an old one is upgraded, not the engine bent (refines D496, D497).**
  The owner: "on the same principle: old test scenario may need to be
  upgraded as the engine evolve". Changed, re-validated, its replays
  re-recorded, reason logged; untouched where nothing calls for it.
  Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §5, §29;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) Read first.
- **D499 (2026-12-14): an upgraded scenario's earlier playtest record
  or replay may be kept for a while, then pruned (refines D497,
  D498).** The owner: "old records/replay may be kept to ensure
  comparison and checks (should it prove necessary). We won't keep
  them forever." Kept beside the new one, marked with its version;
  pruned at the latest when the upgrading version is archived (that
  timing is spec-writer's default). Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §5;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) Read first.
- **D500 (2026-12-14): the owner approves D495 (chunk 3's rate values
  and the removable disk's and enclosure's limits)** ("agreed for ...
  d495"): an owner's ruling now, no longer waiting on the end review.
  Owner's ruling. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §14.3;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 3, 6, 10.
- **D501 (2026-12-14): the scenario contract stays as it is for v0.5;
  the software layer brings a contract MAJOR, scenario format 2 and an
  upgrade path for old scenarios** (the driver's proposal, owner:
  "agreed for the contract"). A format-1 scenario keeps loading under
  the same MINOR: D498's upgrades concern play, not loading; the owner
  expects upgrades "especially ... when we add the software layer".
  Owner's ruling. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §5; [extension-points.md](extension-points.md) v0.8 row; [README.md](README.md) v0.8 snapshot.
- **D502 (2026-12-14): a journey's `.blocked` is a minute integral held
  in the gates section; the gates' push copies have a fixed length**
  (wave 2 preflight C1). `Σ β_j` of the current minute is new state, and
  section 5 may not change; a push not running holds 1, as a gate with
  no arrivals. Spec-writer's call on state layout, no behaviour change.
  Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 4.
- **D503 (2026-12-14): a `workloads` state section, between back edges
  and I/O backlog** (wave 2 preflight C2, C3): each workload's arrivals
  and successes, each third party's lost events, summed in the current
  minute, so a mid-minute save replays them. Present when a workload or
  a third party exists (both new in v0.5). Spec-writer's call on state
  layout. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 5, 6.
- **D504 (2026-12-14): the I/O backlog section covers backups' I/O
  boxes** (wave 2 preflight C4): a run's 1 MB reads and writes queue at
  a database or object storage box with no `io_ops` step. Present also
  when a backup can run, then for every box whose kind has I/O; chunk 6
  builds the `io_ops` half, chunk 10 the backup half. Spec-writer's call
  on state layout. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 6, 10.
- **D505 (2026-12-14): the running pushes' copies in the gates and back
  edges sections are one per running push, in the running list's order
  behind its count** (chunk 4's stop; supersedes D502's per-push-event
  slots): those left an offer's push and overlapping occurrences no
  slot, so a resumed save could differ. Spec-writer's call on state
  layout. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 4.
- **D506 (2026-12-14): chunk 5's calls ratified as built: a workload's
  back edges in `back_edges`, after the running pushes' part, per
  workload then step, fixed length; `workload` a reserved identifier;
  the workloads' success, figures, first step and drivers as built**
  (chunk 5's report). The section already holds back-edge load; no
  committed byte moves. A reserved name, as `social` in v0.3, under D501's
  MINOR: no committed scenario takes it. Spec-writer's call.
  Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §10, §21.5, §22; [scenario-format.md](scenario-format.md) §3;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 5.
- **D507 (2026-12-14): chunk 6's points ruled: object storage holds
  only copies in v0.5, so `writes_kb` is refused where no `data` is
  declared and `io_ops` required at object storage (chunk 7); a NAS
  names a size priced 0, warned otherwise; refusal paths `params.<name>`;
  chunk 6's other calls ratified, the disk gauge widened to every
  database when a backup can run and the data cap never shrinking
  (chunk 10)** (chunk 6's report). Rejected: a stored-size slot for
  object storage (a new mechanic for uploads nobody asked of v0.5) and
  dropping a NAS's size mid-wave (chunk 1's format, chunk 8's fixture).
  Spec-writer's call. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §11.2–§11.5, §20, §21.1, §21.3, §22, §23;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 6, 7, 8, 10, 18.
- **D508 (2026-12-14): `set_policy`'s shape: the target is the policy's
  id (new creates, existing changes, settings replaced whole); a delete
  is `params: {delete: true}` alone; `policy_exists` and
  `too_many_policies` take path `target`, amending D487's `id`** (wave 3
  preflight): as the backups design sends it; a path names the request's
  field, as `already_pending`'s `target` does on the same action. Call
  for the owner's end review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §21.3; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 9.
- **D509 (2026-12-14): wave 3's preflight corrections: `method` in the
  policy's example; a lane's `internal` kind is a workload with no
  `source`, `third_party` one sourced by a third party, the workload in
  the journey's place; chunk 8's owner names the JSON keys; the
  durability section's presence built per chunk as its fields land**
  (wave 3 preflight). Spec-writer's call. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §13, §21.5; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 8–11, 13.
- **D510 (2026-12-14): `set_policy` creates only with `create: true`;
  `policy_exists` (path `target`) refuses a creation on an id that has
  a policy; without `create`, an unknown id is `invalid_params`
  (`target`)** (follow-up to D508, which left `policy_exists` no case):
  a new policy must never overwrite another silently, as the design's
  Name refusal expects. Rejected: dropping the code (an overwrite risk).
  Call for the owner's end review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §21.3; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 9.
- **D511 (2026-12-14): chunk 7's validator calls ratified as built:**
  one cycle warning per strongly connected group (its boxes, journeys
  and workloads); heavy hitters judged on the healthy run as built; the
  report's per-run `map` and top-level `loads` blocks; an I/O box one a
  step with `io_ops` reaches, widened, with the unused check counting
  policies, by chunk 15 (chunk 7's report). Spec-writer's call. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §8,
  §11.6, §23; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 15.
- **D512 (2026-12-14): chunk 8's calls ratified as built:** the player
  view's lanes on every map, the omniscient `lanes` block only on a map
  using v0.5, each frame the last whole minute's means (null before);
  its key names; the resize mark from the gauge's whole percent; a
  box's `.calls`, `.admitted_calls`, `.response` counting workloads'
  classes (chunk 8's report). Spec-writer's call. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §10,
  §21.3, §21.5.
- **D513 (2026-12-14): a data gains an optional `label`, its id when
  absent, shown as `boxes[].data[].label`; built in chunk 13 beside
  `targets`** (chunk 8's gap): MS §21.1 and the box-details design name
  a label the format lacked. Rejected: dropping it (the design reads
  "Orders · data.orders"). Call for the owner's end review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §11.3,
  §21.5; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 13.
- **D514 (2026-12-14): chunk 9's calls ratified as built:** starting
  copies `copies: [{at, target, gb}]`, fulls, own chains, ≤ 400 per
  policy, `policies` after `architecture`; `set_policy` listed once
  (target `""`, kind `policy`); policy actions outside `more_locked`
  without the durability section; a copy's `what` and expiry
  (recomputed on a change, kept on a delete), chain ids; the settings'
  pairing rules; the estimate's assumptions (chunk 9's report). Call for
  the owner's end review (the expiry recomputed on a change). Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §13,
  §13.1, §13.2, §21.3, §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 10, 11.
- **D515 (2026-12-14): an incremental run may extend a starting copy's
  chain, as a run's full; the egress price is one constant the ledger
  and the estimate share** (chunk 9's report left both to chunk 10):
  a starting full is a full; two prices would drift. Spec-writer's
  call. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §13; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 10.
- **D516 (2026-12-14): run reports are state: each policy keeps its
  last 32 (start, end, size, `succeeded`, `failed` with reason and
  target, `skipped`, `stopped`) in the durability section's policies
  group; a change stops the run in progress and reports it `stopped`;
  chunk 10b builds them, chunk 14 shows them** (chunk 10a's gap): MS
  §21.1 grants run reports and the design's Runs table reads them;
  notices and copies hold neither skips nor failures' ends. Call for
  the owner's end review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §14.1, §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 10.
- **D517 (2026-12-14): chunk 10a's calls ratified as built:** the
  schedule from the Unix epoch; an incremental's size and chain; CPU
  at a database target; the unqueued ends; the backup button's
  refusals; egress booking; the failure order and later legs; the
  durability groups 4 and 9; the lines' identity; an unthrottled run
  taking customers' I/O, the intended lesson (chunk 10a's report). Call
  for the owner's end review (the Thursday weeks, CPU at the target,
  the unthrottled default). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §13.1, §14.1, §14.4, §20.
- **D518 (2026-12-14): chunk 10b's calls ratified as built:** a
  finished transfer ending in the next tick's run phase; the scenario's
  `removable_disks`; rotation (a blank disk first, else the oldest
  copy's) and the courier bringing one back, rotation needing two
  disks; the log kept per UTC day; the window's start computed; a
  delete dropping the log; shipping stopped on any way failure; the
  smaller report rules (chunk 10b's report). Call for the owner's end
  review (player-visible: rotation, single disk, a delete dropping the
  log). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §14.1–§14.3, §21.3.
- **D519 (2026-12-14): three corrections to chunk 10b, built in chunk
  11:** a continuous policy has one target (refused otherwise, not
  silently shipped to the first); a change keeps its log unless `what`
  or the target changes, so the broken-backup re-save keeps the
  window; the courier leaves at the run's end, so no later target
  reads a disk on its way. Call for the owner's end review
  (player-visible). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §13.1, §14.2, §14.3; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 11.
- **D520 (2026-12-14): wave 4's preflight corrections** (documentalist,
  32ed73d): `restore` kept out of `more_locked` in `avail.go`, and
  `act.go` for its refusal on the target (chunk 11); `durability.go`
  for the recovery group and groups 5 and 8 (chunks 12, 13); D513's
  `label` files (chunk 13); the atoms lines from the preflight; the
  revisions already done by G2 reworded (chunks 13, 19). Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 11–13, 19.
- **D521 (2026-12-14): chunk 13 runs after chunk 12 in wave 4,** both
  writing `internal/sim/durability.go` and 13's ransomware setting the
  `encrypted` flag of 12's per-box recovery record, a real dependency a
  shared list would not cover (the section's groups are order-bound).
  The chain 11 → 12 → 13 exceeds the model's two: accepted, since
  wave 4's one preflight captured all three interfaces (W4-a, W4-c)
  and a chunk can't leave a wave whose preflight ran. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) (Waves), chunk 13.
- **D523 (2026-12-14): a settled data loss reaches customers in a
  minute without traffic** ("Spec wins"): MS §19 holds;
  `rule_no_traffic_no_satisfaction_change` gains an exception for a
  settled loss, `b` read even with no traffic. Resolves O78; G8 done.
  Owner's ruling. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §19; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 13.
- **D524 (2026-12-14): the restore button's refusals on its box carry
  the path `target`** (`box_down`, `no_room`'s box, `restore_running`,
  `hardware_work`), as `set_policy`'s on its target. Resolves O79.
  Owner's ruling ("target"). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §21.3; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 11, 12.
- **D525 (2026-12-14): the restore's parameters:** a copy named by
  `policy`, `at` and `from` (as the scenario's starting copies name
  theirs, `from` apart from the action's target); a point-in-time
  restore's full copy the latest at `from`; a reinstall naming no copy;
  `copy_gone`. Spec-silent, chunk 11's reading; chunks 12, 14 read it.
  Call for the owner's end review (player-visible API). Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3.
- **D526 (2026-12-14): three restore readings:** the achieved RPO's GB
  is the share × the data's size at the start (MS §19's `share`); an
  untested copy divides a dump's cap too; `restore_paused`'s reasons
  are `line_down` and `unreachable`, as a run's. Spec readings for
  chunk 11. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §15.2, §15.3, §21.4.
- **D527 (2026-12-14): chunk 11's plan before its start:** `partial`
  refused in play until chunk 13 fills its loss read; a crash leaves a
  `restoring` box alone (MS §15.5, by power only); an interim
  `power_lost` guard until chunk 12; `reach.go`, `segments.go`,
  `tick.go` and `Refusal.Path` added to its files. Not split:
  214.5k projected, three files created (under the model's rule; its
  halves would share three files, a four-chunk chain). Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 11–13.
- **D528 (2026-12-14): chunk 11's calls ratified as built, four
  corrected in chunk 13 (13a):** ratified: the restore listed per box
  holding data, `mode` optional (`full`), `at` an instant, a chain's
  size, the courier at the start's end, room checked at the start,
  copies proved or failed, outcomes (last 64) in group 4, a data
  restore's box up in host metrics. Corrected: a test's box refusals
  on `params.into`; a point-in-time restore's size gains its replay;
  the log spread over the hours each day covers; an image restore's
  box "no data". Outcomes into the result (chunk 14), the report (15).
  Call for the owner's end review (player-visible: the paths, the
  metrics, the log approximation). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §15.1–§15.3, §21.1, §21.3, §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 13–15.
- **D529 (2026-12-14): object storage has no `<box>.cpu` or
  `<box>.mem` observable,** cloud or NAS, as it has no gauge (MS §11.5;
  ux D501): an alert rule or a history request naming one is refused
  `unknown_observable`, a scenario's conditional event refused by the
  validator at stage 3 with the same code. The box's internal readings
  stay (the DISK gauge's "no data" reads them). Placed in chunk 14
  (wave 5, the player surface's chunk), not chunk 13 (wave 4 under way,
  already split-sized). Call for the owner's end review (player-visible
  API). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §21.1, §23; [api.md](api.md) Rules; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 14.
- **D530 (2026-12-14): chunk 21 names the Box tab's disk gauges in
  full:** the DISK gauge with its capacity range line, a NAS's DISK
  alone, cloud object storage's "not monitored" line (ux box-details,
  Gauges); the built Box tab has cpu/mem only, so a NAS's panel is
  empty until then. A plan correction, no new behaviour. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 21.
- **D531 (2026-12-14): chunk 12's calls ratified as built, two
  corrected in chunk 13 (13b):** ratified: an image restore or a
  reinstall on a box not down for a lost array or encryption refused
  `invalid_params` on `what`, `array_ok` if that changes before it
  applies; a failed member left fails it `no_replacement` at apply; a
  reinstall makes no outcome; the recovery record's fields; its before
  state always down. Corrected: from afar, a site box's image restore
  or reinstall needs its console, as `rebuild_array` (else
  `unreachable`), so the two ways to reinstall keep v0.4's rule;
  `action_failed` names the restore and its reason, not "Rebuild of…"
  or "Could not reach". The offer's choices placed in chunk 14. Call
  for the owner's end review (player-visible: the console, the
  reasons). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §15.3–§15.5, §21.4, §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 12–14.
- **D532 (2026-12-14): ransomware during a restore fails it,** reason
  `ransomware`, a test, an image restore and a reinstall included, the
  box left down and encrypted, not in its earlier state: MS §15.5 was
  silent, and chunk 12's box states panic on a `restoring` box
  changed. The attacker is still in; the player starts again. Call for
  the owner's end review (player-visible reason). Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §15.5, §21.4;
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 13 (13a).
- **D534 (2026-12-14): chunk 13a's calls ratified as built, three
  corrected in chunk 15:** ratified: the region outage's end saved
  after the broken backups, the section present for any
  `region_outage`; the per-data losses group keeping settled losses
  not yet put back, the settling record and the failed flags; the
  events' targets and defaults; the tier objectives' mode and judging
  points; `settle_after` top-level; a reveal by any unusable copy of
  the target; "no data" for a region outage through reach alone.
  Corrected (the code never breaks or loses a shipped log): ransomware
  and a region outage with `data_lost` lose the shipped and waiting
  log, a lock sparing its tail; a broken backup breaks a continuous
  policy's log segments; the reported window hides them. Call for the
  owner's end review (player-visible: the reveal, the locked log's
  tail). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §14.2, §17–§19, §22; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 15.
  Note (wave 5 preflight): the window the tool reports (`Window`) runs
  over broken ranges; what can be restored stops at one (a restore or
  test crossing it fails `copy_unusable`, reveals); its fit with
  `rule_continuous_backup` is for the owner's end review.
- **D535 (2026-12-14): chunk 13b's calls ratified as built, one
  corrected in chunk 15:** ratified: "shares add up, capped at 1" is
  the share a restore puts back, not `b`; tickets `n·b·tickets_per_hour`
  one ticket delay later, no mentions; shocks in loss order; an
  inactive segment feels none. Corrected (MS §19: `share` is the
  achieved RPO's): a restore gives one shock, its share 1 for `full`
  and `point_in_time`, the settled losses' shares capped at 1 for
  `partial`; built, each loss's own share. Call for the owner's end
  review (player-visible size). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §19; [data-durability.md](data-durability.md) §11; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 15.
- **D536 (2026-12-14): chunk 14's calls ratified as built, none
  corrected:** the player view's `durability` block (`policies`,
  `copies`, `restores`, `restore_outcomes`, `disks`, `egress`), its
  omniscient twin and the offer in `ListedAction.restore`; the
  estimate request's body `{target?, params}`, an unknown target read
  as a new policy, `action_unavailable` while `set_policy` is not
  listed; the omniscient figures a block, not observables (the spec
  gave them no condition use); a `durability` block on every frame of
  a game with the section, none otherwise; the egress counter beside
  an unchanged bill. Accepted as a known limit, not corrected: the
  omniscient `moved_rate_mb_s` reads 0 on the first view after a load
  (only the view reads it, no UI shows it, the next tick sets it).
  Chunks 21–23 need no change. Call for the owner's end review
  (player-visible API names). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §21.3, §21.5, §31.
- **D537 (2026-12-14): chunk 15's calls ratified as built, none
  corrected:** ransomware under a lock keeps the log from
  `attack − lock`, each day's KB cut pro rata (the replay's even
  spread; the 1-day lock of the test, for game length, is a test's
  choice); broken ranges per shipped segment, `[close − 59, close]`,
  joined when touching; a region outage with `data_lost` empties a
  cloud target's log (restarting it then) and a cloud source's waiting
  log; a partial restore's share sums the losses it newly settles,
  capped at 1, no new loss no shock; `tier_unmet` needs one policy
  meeting both targets, `data_no_policy` first, `estimate_over_free_space`
  bounded targets only; a policy's source, targets and lines used;
  I/O boxes widened when a policy exists or `backup`/`set_policy` is
  offered; `idle.durability` (the run's remaining losses, tiers,
  restores and tests); `v05-backups`'s and `gateway-six-boxes`'s
  `validation.json` re-recorded under D498. Accepted as a known limit:
  the window spans the hole a lost waiting log leaves (no per-segment
  record; at most the backlog at the loss). `carry_to_not_site` kept
  as a defence stage 3 pre-empts; drop it, keep it, or redefine it
  (for instance a `carry_to` naming the disk's own site: offline but
  not off-site) is for the owner's end review, as is the hole. Chunks
  16, 17, 22, 23 need no change. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §17,
  §19, §23, §31; [data-durability.md](data-durability.md) §11, §14.
- **D538 (2026-12-15): G6 cleared: the v0.5 reference scenario's
  brief.** Its calls, for the owner's end review: a durability lesson
  on an unprotected `main` (tier 24 h / 4 h, image met, dump missed)
  with no topology event; a seventh box, `backups-1`; one partial
  `data_deleted`, week 2. Now in:
  [versions/v0.5/gm-brief-api-gateway.md](versions/v0.5/gm-brief-api-gateway.md).
- **D539 (2026-12-15): ux Q83 ruled, all three in, engine work in
  chunk 16:** an unusable test copy and every failed restore are
  critical notices; `restore_started` gains `test`; the state's and the
  frame's restore carry an expected end worked out on each read (the
  frame its `test` too). The moment a broken backup is revealed must
  be told, and MS §15.4 already shows a restore's expected end. In
  chunk 16 so chunk 17's goldens record it. Call for the owner's end
  review (player-visible). Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §15.4, §21.1, §21.4, §21.5; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunks 16, 23, G9.
- **D540 (2026-12-15): wave 6's preflight calls:** the policies cap
  joins `caps()` in chunk 17 (`limit_exceeded` at `policies[16]`,
  scenario's `MaxPolicies` the registry's one value), so
  `specification_scenario_caps` holds as written; `make bench` lists
  `scenarios/api-gateway/scenario.yaml` itself and the cap scenario.
  Now in: [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 17.
- **D541 (2026-12-15): chunk 16's calls ratified (transit, RFC 3339,
  first tick); corrected: a restore with no rate on a phase still to
  run has no expected end** (it read 1 s early), and the generated
  reference's host metrics name `<box>.disk`; both fixed before wave
  6's gate. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §15.4,
  §21.4; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 23.
- **D542 (2026-12-15): chunk 22's gap ruled an engine addition: the
  listing's `set_policy` entry carries the policy offer** (its whats
  with kinds, methods, targets, test boxes and source rate; sites;
  the cap and `limit_reached`) and its params' bounds and presets;
  the design stands. The STABLE `rule_ui_offers_exactly_the_listing`
  and `rule_ui_holds_no_rule` forbid the editor's own choices and
  bounds. Call for the owner's end review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3,
  §21.5; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) chunk 24, G10.
- **D543 (2026-12-15): the view's policy carries `shipping`
  (continuous) and `broken` (once revealed, until ended); the design
  trims to them.** The "since" of "Shipping stopped" and the
  test-or-restore wording of the broken line need saved state the
  engine lacks; the notices carry both. Call for the owner's end
  review. Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §21.1, §21.5; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) G10.
- **D544 (2026-12-15): where D542 and D543 land.** One coding-executor
  fix builds the Go side before chunk 24 (as D541's); a new chunk 24,
  after chunk 23 in wave 6, makes the UI read it; chunk 23 is
  unchanged and not split. Keeps chunk 23 near its measured 223k and
  startable on D541's fix alone. Now in:
  [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) waves, chunk 24.
- **D545 (2026-12-15): chunk 23's gaps ruled engine additions.** The
  API's error codes gain `box_down`, `no_room`, `restore_running`,
  `hardware_work` (a build gap: §21.3 already refuses with them); the
  state's restore, the outcome and `restore_failed` carry the copy's
  `policy`, `from`, `at`; the offer carries `reinstall_seconds`. W6-b
  forbids the UI deriving them from the notice journal. Copy time and
  reinstall time: call for the owner's end review. Now in:
  [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md) §21.3, §21.4, §21.5.
- **D546 (2026-12-15): the caps measured, two lowered: steps per call
  tree 16 → 12, journeys per segment 12 → 6;** 64 boxes, 16 segments,
  32 workloads, 16 third parties, 16 policies stand. M3 at the old caps
  gave 228 µs a tick; at these, 75.8 µs (`archgm bench`, the 14-day
  cap scenario, one run; reference machine, go1.27.5, 2026-12-15).
  Restores on the 16 data boxes only (an image restore needs its own
  policy and an encrypted box), the ceiling not measured (bench gives
  a mean, as in every version): both accepted, flow cost being flat
  per tick and linear in classes. Call for the owner's end review.
  Now in: [versions/v0.5/master-spec.md](versions/v0.5/master-spec.md)
  §6, §26; [topology-and-call-trees.md](topology-and-call-trees.md)
  §3, §12; [versions/v0.5/build-plan.md](versions/v0.5/build-plan.md) M3.
- **D547 (2026-12-15): v0.5 is built and its release gate merged;
  what is closed is archived, the rest stays live for the owner's end
  review:** D415–D481 (v0.5's preparation, ruled or confirmed by the
  owner) and O56, O58–O63, O65, O67–O76, O78, O79, verbatim. D482
  (v0.6), D483 onwards and every v0.5 document stay live. Now in:
  [archive/v0.5-built/README.md](archive/v0.5-built/README.md).
- **D548 (2026-12-15): four point releases before v0.6,** after the
  global review: v0.5.1 code quality (a refactor; a senior agent owns
  its design), v0.5.2 expandability (a kind is one object, registered
  centrally; the UI alike), v0.5.3 moving boxes during a game, the
  paths following (no adding or removing), v0.5.4 the tick cost (a
  senior executor). Then v0.6, monitoring, after the owner's spec
  session. Each scoped in a fresh session; no spec written yet.
  Owner's direction. Now in: [roadmap](../docs/roadmap.md) overview,
  "v0.5.1 to v0.5.4".
- **D549 (2026-12-15): ISS-006 (the alerts listing reads omniscient
  values) is folded into v0.5.1,** as its own marked chunk, the only
  one whose expected outputs may change, regenerated and said in its
  commit. Owner's ruling. Now in:
  [versions/v0.5.1/master-spec.md](versions/v0.5.1/master-spec.md) §5;
  [build plan](versions/v0.5.1/build-plan.md) chunk 4.
- **D550 (2026-12-15): `sim.Game` split into seven subsystem types
  inside `sim`, not sub-packages;** fields grouped into embedded
  structs first, then each un-embedded so the compiler lists its
  ports; the game stays the coordinator, cross-subsystem effects in
  today's order. From a principal-advisor review of the code.
  Rejected: sub-packages now (woven code, determinism rules listed by
  hand). Call for the owner's review. Now in: v0.5.1 MS §7.
- **D551 (2026-12-15): the tests' private-field reads move with their
  fields, mechanically;** none is rewritten through the public surface
  in v0.5.1 (that changes what is tested). Call for the owner's review.
  Now in: v0.5.1 MS §7.4.
- **D552 (2026-12-15): the coding rules adopted in v0.5.1,** with
  limits for Go and the UI, the checked ones as total-excess figures
  in the quality ratchet, the section text in `CLAUDE.md` once
  approved (chunk 1). Call for the owner's review. Now in: v0.5.1
  MS §12.
- **D553 (2026-12-15): the quality baseline moved from v0.3's figures
  to v0.5.0's at chunk 1;** after that each wave gate records an
  improved figure. Call for the owner's review. Now in: v0.5.1 MS §12;
  [build plan](versions/v0.5.1/build-plan.md) workflow deltas.
- **D554 (2026-12-15): only closed engine vocabularies become enums;
  registry names (part, component, site kinds…) stay strings as
  identities,** no longer switched on where a resolved property
  exists. A closed Go enum of part kinds would undo v0.5.2. Call for
  the owner's review. Now in: v0.5.1 MS §9.
- **D555 (2026-12-15): v0.5.1's edges:** the UI's copies,
  `durability.ts` and `BoxTab.vue` in; the map's layout and `MapView`
  to v0.5.3, the map's re-render to v0.5.4; the compatibility branches,
  money overflow as a finding, fuzz targets and test rewrites out. Call
  for the owner's review. Now in: v0.5.1 MS §2.
- **D556 (2026-12-15): "behaviour unchanged" gated by new guards**
  (a snapshot sweep over every golden case, a same-tick order test, a
  committed reports' check, `registry` and `scenario` under the
  determinism rules) and the bench within 5 % of `main`, best of
  three. Call for the owner's review. Now in: v0.5.1 MS §4.
- **D557 (2026-12-15): the panic fix recovers at three boundaries**
  (a live game, a validator run, a request); the engine's invariant
  checks stay panics. Call for the owner's review. Now in: v0.5.1
  MS §6.
- **D558 (2026-12-15): if durability needs more than about fifteen
  ports, or a cycle, it stays embedded for v0.5.1** and its ports are
  designed before v0.5.3 (gate G4). Call for the owner's review. Now
  in: v0.5.1 MS §7.2; build plan chunk 19.
- **D559 (2026-12-15): v0.5.1's build plan:** 23 chunks in six waves,
  κ = 2, the alerts fix first, each chunk marked for a chunk-builder,
  a senior executor or a coding leader; chunk 23 (the `sim` types
  reached through `session`) added beyond the owner's list. Call for
  the owner's review. Now in:
  [versions/v0.5.1/build-plan.md](versions/v0.5.1/build-plan.md).
- **D560 (2026-12-15): v0.5.1 ends by issuing a short architecture
  document, `specs/architecture.md`, standing in the spec tree; every
  build plan starts from it,** each chunk names the sections it
  touches, and a chunk that changes the structure updates it. Owner's
  ruling. Now in: v0.5.1 MS §17;
  [README](README.md) "How build plans use the architecture document";
  [build plan](versions/v0.5.1/build-plan.md) chunk 22b, M4.
- **D561 (2026-12-15): the old `architecture.md` draft (repository and
  tooling) renamed `repository-and-build.md`,** links fixed, its
  content still current so not archived; the new document written
  once, by chunk 22b (a leader), from the code as built, its sections
  fixed in MS §17 so each v0.5.1 chunk names its own; chunks before
  22b record their ports in commits and the wave log instead of
  editing a document that does not exist yet. Rejected: rewriting in
  place now (a half-current document during the build). Call for the
  owner's review. Now in: v0.5.1 MS §17; build plan Read first.
- **D563 (2026-12-15): v0.5.1 approved by the owner:** its master
  spec (the §12 coding rules text included), its build plan v2 and
  every call of its review register (D550–D559, D561), as written;
  G1 cleared, and the owner's "you may start" clears G2 (`v0.5.1-prep`
  merged into `main`, not pushed). Owner's ruling. Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) header, gates G1, G2.
- **D564 (2026-12-15): a live game whose loop panics is held as
  failed with no new status, field or code:** out of the games
  listing, every request on it answering the existing `500
  internal_error` (logged with the stack), nothing written after the
  panic, `DELETE` still removing it; a handler's panic the same 500,
  a validator run's the existing `engine_error` finding. Keeps the
  schemas and the state document's `status` ("running or ended")
  byte-identical, as the release's gate requires. Rejected: a `failed`
  status (an API change, the owner's). Wave 1's preflight. Call for the
  owner's review. Now in: v0.5.1 build plan chunk 3.
- **D565 (2026-12-15): on a restart, a failed game's save is reloaded
  as today,** so `rule_server_reloads_unfinished_games` is unchanged;
  if it panics again it fails again, the server staying up. Not
  reloading it would change a business rule (the owner's). Call for
  the owner's review. Now in: v0.5.1 build plan chunk 3.
- **D566 (2026-12-15): `save` may import `jsonschema`,** a leaf that
  imports only the standard library: `module_save`'s rule and its test
  read "version, jsonschema and the standard library". The rule's
  point (save never reaches the engine) holds; keeping a sixth copy
  would fail v0.5.1's "one implementation". Chunk 6's revision. Call
  for the owner's review. Now in: v0.5.1 build plan chunk 6.
- **D567 (2026-12-15): `jsonschema` owns no domain type:** the notice
  kinds' alternatives take a neutral `jsonschema.Alternative`;
  `view.NoticeKind` stays `view`'s own struct (no alias), converted by
  one `view.NoticeAlternatives`, so chunk 8 can derive `view`'s list
  from the registry without touching `jsonschema`. Redirects chunk 6's
  alias. Call for the owner's review. Now in: v0.5.1 build plan
  chunks 6, 8.
- **D568 (2026-12-15): v0.5.1's wave gate lightened, the full checks
  at the release gate only;** the methods-per-type and
  fields-per-struct figures may be worse at a wave gate (QUALITY_ALLOW),
  held at the release gate. Owner's ruling: wave 1's gate took about
  33 min (`make test` 10.5, the bench three times 12, e2e 6.2, `make
  quality` 4 re-running every Go test, the golden step 0.8, already in
  the tests). Now in: v0.5.1 [build plan](versions/v0.5.1/build-plan.md)
  Workflow deltas "Wave gate", M1, Release gate; MS §4 items 7, 8.
- **D569 (2026-12-15): the subsystem MS §7.1 named the watch (the
  observables and their lookup, the alert rules and their outbox) is
  named `monitoring`.** Owner's ruling: the lexicon lists "watch" to
  avoid for an alert rule, and monitoring is the trade's term. Now in:
  v0.5.1 [master spec](versions/v0.5.1/master-spec.md) §7.1, §7.2,
  §17; [build plan](versions/v0.5.1/build-plan.md) chunks 11, 21;
  [lexicon](../docs/lexicon.md) "monitoring".
- **D571 (2026-12-15): chunk 24 "Guards tightened" (ISS-010–012) built
  before wave 4** on branch `v0.5.1-guards`, gated at wave-gate depth
  for its suites, merged on the owner's word ("shouldn't they be fixed
  early?"); chunk 16 depends on it. **ISS-010:** reports stay compared
  byte for byte; the release gate's bump rewrites their `engine` field
  with the saves' (as v0.5's did, dc3263e6). Masking it while requiring
  it to equal the engine version is the same test, so a bump fails
  either way; masking alone passes stale reports. The script names an
  engine-only difference. Now in: v0.5.1 MS §4 items 1–4;
  [build plan](versions/v0.5.1/build-plan.md) chunks 16, 24, Waves.
- **D572 (2026-12-15): G4 met, durability stays embedded in v0.5.1**
  as known debt, its ports designed before v0.5.3 (MS §7.2's trigger,
  D558). Chunk 19 counted 22 distinct ports and a cycle (the hardware
  reads durability through `hwPorts.encrypted` and `arrayLostData`,
  durability calls the hardware back); continuous shipping
  (`internal/sim/continuous.go`), which no chunk moved, is part of the
  debt. Chunks 19 and 20 dropped; the slots move to 22a; the owner's
  partial-move fallback not taken (beyond MS §7.2: O87). Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) v13 (chunks 19, 20, 22a,
  22b, Waves, G5); the port list in its wave log, wave 5.
- **D573 (2026-12-15): the point releases after v0.5.1 renumbered and
  moved after later milestones; amends D548** (which stays as written).
  v0.5.4 the tick cost becomes **v0.6.1**, after v0.6 (observability
  and alerting); v0.5.3 moving boxes during a game becomes **v0.7.1**,
  after v0.7 and before v0.8, because v0.8 decides where modules run
  and a placement that can change during a game is its groundwork;
  v0.5.2 expandability (ISS-007 with it) becomes **v0.8.1**, after v0.8
  and before v0.9. v0.5.1 unchanged; v0.6 still starts with the owner's
  spec session. For the owner: v0.8 adds its kinds before the
  expandability lands, so it adds them the current way or pulls part of
  v0.8.1 forward; ISS-007 (the shop cannot order removable disks or NAS
  enclosures) waits until v0.8.1 unless fixed on its own earlier; D572's
  durability ports are now due before v0.7.1. Owner's ruling. Now in:
  [roadmap](../docs/roadmap.md) overview, "Renumbered after v0.5.1",
  "v0.6.1", "v0.7.1", "v0.8.1".
- **D574 (2026-12-15): expandability moves from v0.8.1 to v0.7.2,
  after moving boxes; amends D573,** so v0.8 adds its kinds on it.
  ISS-007 waits until v0.7.2 unless fixed earlier. Owner's ruling. Now
  in: [roadmap](../docs/roadmap.md) "Renumbered after v0.5.1", "v0.7.2".
- **D575 (2026-12-15): chunk 22a stopped, not built in wave 6; 22b
  proceeds now.** Owner's ruling: "stop current chunk and discard its
  changes if any. work on the architecture.md document." 22a had
  committed nothing; its edits, worktree and branch were discarded, so
  the flow plan stays the embedded struct `flowPlan` in
  `internal/sim/subsystems.go`, beside durability's, without the slots.
  22b writes the architecture document from the wave branch's code as
  it stands and states that as current state. 22a's fate is O88 (gate
  G6). Now in: v0.5.1 [build plan](versions/v0.5.1/build-plan.md) v14
  (chunks 22a, 22b, Gates, Waves).
- **D576 (2026-12-15): chunk 22a dropped, not moved; v0.5.1 is done
  once chunk 22b merges, no further chunk; answers O88.** Owner's
  ruling: "drop 22a entirely. and once 22b is finished, v0.5.1 will be
  considered done." The flow plan stays the embedded `flowPlan` in
  `sim.Game`, beside durability, without slots: definition of done
  item 1 is met in its embedded form, both left embedded. MS §13's flow
  seams (its v0.5.4 item, now v0.6.1, the tick cost, by D573) go
  unbuilt and unscheduled until v0.6.1's spec session takes them up.
  22a's share of methods stays on `Game` for O87 (G5). Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) v15 (chunk 22a, Gates, Waves).
- **D577 (2026-12-15): a new v0.5.2, the engine reorganized, next
  after v0.5.1 and before v0.6; amends D572, D573 and D576.** Owner's
  ruling: "0.5.2 as newly defined have the hefty tasks to break our
  conundrum. engine is still too tighly coupled". It takes v0.5.1's
  structural debt: durability's ports designed (due "before v0.7.1" by
  D572, D573) and durability extracted, cycle and continuous shipping
  included; the flow plan extracted with its slots and MS §13's flow
  seams (unscheduled by D576); the rest of `sim.Game`'s coupling. Not
  specified yet: its scope comes from its own session. The number was
  free since D573; older records' "v0.5.2" is expandability (v0.7.2).
  Now in: [roadmap](../docs/roadmap.md) "v0.5.2", [versions](versions/README.md).
- **D578 (2026-12-15): v0.5.2's design approved, its §1
  recommendations ruled as proposed.** One package per subsystem,
  reached through types split inside `sim` first; `boxlife` owns a
  box's state by one guarded route; the flow's working values all in
  `traffic`, `backRef.val` an index; durability one package of nine
  types with a front and a view, the disks and recovery records out;
  site and market split along their groups after durability; the
  tests converted in two steps, never in a code move's commit; limits
  per type with named exceptions and no total; read-only views per
  package embedded in `Game`, the limit counting declared methods, each
  view held to it. Owner's ruling. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §5–§13.
- **D579 (2026-12-15): the coordinator routes facts by a fixed table
  and reads no state; amends design §3.1.** Every box fact goes to
  `boxlife`, which returns "a restoring box changed" for durability and
  "the swap booted the box" for `site`. Owner's ruling (condition A).
  Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §5.1,
  §6.1.
- **D580 (2026-12-15): the flow's values moving to `traffic` are probed
  before their cut.** Owner's ruling (condition B: a probe opening cut
  2 or in cut 0). Placed in cut 0 (chunk 6, wave 2), spec-writer's
  choice of the two: risk first. It also probes the transfers, since
  design §12 and §4 name the cuts differently. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §14.2;
  [build plan](versions/v0.5.2/build-plan.md) chunk 6, G4.
- **D581 (2026-12-15): a stop after cut 3, reported to the owner
  before cut 4.** If the budget runs short, cuts 4–6 become their own
  version with nothing half done. Owner's ruling (condition C). Now
  in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §14.3, §17;
  [build plan](versions/v0.5.2/build-plan.md) G6.
- **D582 (2026-12-15): `specs/growth.md`, seeded from design §8 and
  §10.** What the structure absorbs, and what it does not (a new reason
  for a box not to run). Owner's ruling (condition D). Now in:
  [growth.md](growth.md).
- **D583 (2026-12-15): the coordinator hands on what a fact's receiver
  returns before it takes the next fact.** Else an array lost during a
  restore would announce "data lost" before "restore failed", today's
  order reversed; a consequence of D579 and the order invariant,
  raised at the hand-over from the code. Spec-writer's. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §6.1.
- **D585 (2026-12-15): the architect's review of v0.5.2's plan:
  chunk 10's routing function takes only the fact.** It has no access
  to `Game` or any subsystem's state and is named for the wave gate's
  review (`routeFact`, a name spec-writer chose); chunk 3's restore case
  pins the hand-on rule; §7 and §6 of the architecture document added
  to chunks 10, 8 and 9. Owner's ruling (items 1, 5). Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) chunks 8, 9, 10.
- **D586 (2026-12-15): every owner bound by the ownership table.** The
  chunks that split or move an owner (12, 13, 17, 19, 20, 22, 23, 24)
  say in Done when that it is marked split or done there; chunk 26
  extends the ownership test so a view writes no field and assigns
  through no pointer, shown to fail on a planted fault. Owner's ruling
  (items 2, 3). Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md).
- **D587 (2026-12-15): a new source changes no existing package.**
  `sim` registers the flow's groups at build in today's order;
  `traffic` holds no list of sources. Settles the open point of
  [growth.md](growth.md) §4 (that document is the architect's to
  rewrite). Owner's ruling (item 4). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §7.2;
  [build plan](versions/v0.5.2/build-plan.md) chunk 14.
- **D588 (2026-12-15): [growth.md](growth.md) signed off (729a8343),
  with one rule added.** The engine's growth rules, as the architect
  rewrote them, are the owner's. Its open point (§8) becomes a rule in
  §7: a new transition of an owned state adds one row to the owner's
  table of transitions, behind its one guarded route, and nothing else;
  §8 is dropped. Owner's ruling.
- **D589 (2026-12-15): the per-type exceptions list opens with every
  type over a limit, each at its count as a ceiling that only falls;
  closes O89.** The engine's lines name the cut that removes them, the
  others say "outside v0.5.2"; the aim is for them to go down. The list
  is re-evaluated with the owner at v0.5.2's close, whichever cut it
  closes on. Owner's ruling (option a). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §13.1, §17 item 14;
  [build plan](versions/v0.5.2/build-plan.md) G2, G9, chunk 1.
- **D590 (2026-12-15): the ownership line also on chunks 7, 8, 11, 18
  and 21; extends D586.** Each says in Done when that its owners are
  marked split or done in the ownership table, so the guard binds every
  owner. Owner's ruling. Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) chunks 7, 8, 11, 18, 21.
- **D591 (2026-12-15): v0.5.2 approved, ready to build.** The
  [master spec](versions/v0.5.2/master-spec.md), [growth.md](growth.md)
  (signed off, D588) and the [build plan](versions/v0.5.2/build-plan.md)
  v4, as amended by D585–D587, D589 and D590; gate G1 cleared. Owner's
  ruling.
- **D592 (2026-12-16): an order proven to commute counts as met; it
  gets no order test.** The proof: the state each side reads and writes
  named, the two sets shown disjoint, the swap shown passing the suites;
  a claim without it is still a stop. Holds for every later order test.
  Owner's ruling on wave 1's stop. Now in: v0.5.2 [map](versions/v0.5.2/map.md)
  §6 rows 1 and 3; [master spec](versions/v0.5.2/master-spec.md) §14.1,
  §17 item 2; [build plan](versions/v0.5.2/build-plan.md) Read first, chunks 3–5.
- **D593 (2026-12-16): a stop on one chunk holds only that chunk and its
  dependents; the wave's independent chunks go on.** A driving rule for
  v0.5.2. Owner's ruling. Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) workflow deltas.
- **D594 (2026-12-16): ISS-014 is a bug, fixed after v0.5.2 with
  ISS-013.** A lost array loses its data whatever lost it. Owner's
  ruling. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md)
  §2 (out of scope).
- **D595 (2026-12-16): `Game`'s method count is the per-type check's,
  485.** The shape tool's count is the measure; MS §13.1 said 497.
  Owner's ruling. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §13.1.
- **D597 (2026-12-16): goldens may change in v0.5.2; a rule of the game
  may not.** Owner's ruling 5, stated in full in MS §4; ISS-013 and
  ISS-014 may be fixed under it, no chunk planned (amends D594).
  Spec-writer's reading: other tests' pinned values move with the
  goldens, an order test's does not (O92). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §2–§4, §12, §14, §16–§18;
  [build plan](versions/v0.5.2/build-plan.md) Read first, workflow deltas, G4, M2, chunk 6.
- **D598 (2026-12-16): a cut may write its package fresh from
  `design.md` instead of moving the old code, as long as its Done when
  holds.** Owner's ruling 6. It lifts nothing of MS §12 (spec-writer's
  reading): the tests are converted first against the old code, and a
  test rewrite is never in the same commit as a code move or a fresh
  package replacing the old code. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §2, §12, §14.3;
  [build plan](versions/v0.5.2/build-plan.md) Read first.
- **D599 (2026-12-16): each wave's log entry opens with a results
  table:** subsystems done as packages, `Game`'s methods, cycles among
  subsystems, types over the limit, bench vs M0. Owner's ruling 7. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) workflow deltas
  (the figures' sources).
- **D600 (2026-12-16): chunk 5 narrowed: of map rows 9–14, only an order
  that decides a rule of the game (an outcome, what is lost, what is
  charged) is pinned; WIP 2c4ed725's pins kept; `chargeEgress` against
  `finishTransfers` gets a surgery test; every other order is listed
  as accidental, left to the goldens (D597), no pin, no proof.** A builder
  resumes if it can finish that. Owner's ruling on chunk 5 only (chunk 4: O93).
  Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunk 5, Read first;
  [map](versions/v0.5.2/map.md) §6; [master spec](versions/v0.5.2/master-spec.md) §14.1, §17.
- **D601 (2026-12-16): the architect's wave 1 findings ruled as
  proposed** ("ok agreed with the architect"): chunk 8 marks only
  `boxlife` split, `boxes` at chunk 11, each mark with its owner's
  `files` records; chunk 9 moves `dataState`'s loss fields to
  durability; only `sim` imports its nested packages (aliases); the
  table gaps; imports widened by creating chunks; the cycles count. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) v8.
- **D602 (2026-12-16): D600's narrowing reaches chunk 4 (map rows
  5–8).** Of those rows, only an order that decides a rule of the game
  is pinned; the rest are listed as accidental, no proof needed. The
  same reasoning as chunk 5's. Owner's ruling, resolves O93 (option a).
  Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunk 4,
  Read first; [map](versions/v0.5.2/map.md) §6; [master spec](versions/v0.5.2/master-spec.md) §14.1, §17.
- **D603 (2026-12-16): a cut may not change an order an order test
  pins; a changed order test stays a stop.** Those orders are what a
  cut, or a package written fresh (D598), is checked against. Owner's
  ruling, resolves O92 (option b). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §4 item 4, §18;
  [build plan](versions/v0.5.2/build-plan.md) Read first, the golden procedure; [map](versions/v0.5.2/map.md) §6.
- **D604 (2026-12-16): a box's completion is allowed from down
  (auto-recovery), restarting and resizing, when due.** A crash with
  auto-recovery leaves the box down with its completion scheduled
  (`req_box_states`); the table's old row would make it panic, a rule
  of the game changed (D597). Owner's ruling on chunk 8 ("fix the
  spec"). Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §6.2;
  [design](versions/v0.5.2/design.md) §3.2; [build plan](versions/v0.5.2/build-plan.md) chunk 8.
- **D605 (2026-12-16): `boxlife`'s field stays inside the embedded
  `durability` struct (`internal/sim/subsystems.go`, reached as
  `g.boxlife`), not a field of `Game`,** whose 25 fields stay at their
  ceiling with no G8 raise; it leaves `durability` when `boxlife`
  becomes a package (chunk 13). Owner's ruling on chunk 8 ("keep it in
  durability"). Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunks 8, 13.
- **D606 (2026-12-16): inside a flow group, trees follow their source's
  order; the transfers', durability's visiting order.** Precision
  implied by MS §4 item 2: a reload sorts the transfers, so the add
  order (the probe's D-a) breaks snapshot and resume. Spec-writer, no
  new rule. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §7.2;
  [design](versions/v0.5.2/design.md) §4.2; [build plan](versions/v0.5.2/build-plan.md) chunks 14, 16.
- **D607 (2026-12-16): the Go tick benchmarks' drift at wave 2 is
  accepted; every wave gate records them from now on.** Wave 2's
  scenarios passed M1 (worst +2.9 %), but `BenchmarkTick` ran +6.6 %
  over M0 and `BenchmarkTickHardware` +6.0 %, likely chunk 7's leaf
  packages changing what inlines. M1 still gates on the scenarios' means
  only. Owner's ruling ("accept, watch it"). Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) M1, workflow deltas (the results table).
- **D608 (2026-12-16): no `Game` ceiling is raised for the subsystems'
  moves; their fields stay grouped in one embedded struct until cut 6.**
  `boxlife`'s and `disk`'s fields leaving `durability` at chunk 13
  (D605) would take `Game` to 26–27 fields over its 25. `Game` stays
  at most 25 fields; G8 stays standing for other cases. Owner's ruling
  ("keep them grouped"). Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) chunks 13, 20, 27.
- **D609 (2026-12-16): no fact kind for "the entry an action resolves
  to"; `entryFor` is gone.** The arrival fact carries the waiting
  actions, the coordinator applies each through the player's entry; a
  line installs inside `site` (`installPart`), its reach replanned.
  Chunk 10 built it so; the architect judged it design §3.1's intent.
  Spec-writer, under delegation; no rule of the game changes. Now in:
  v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §6.1;
  [design](versions/v0.5.2/design.md) §3.1.
- **D610 (2026-12-16): `boxlife.settle` returns its own result type,
  one row per value in `sim`'s table, at chunk 12 (12b).** So `site`
  never exports kinds only `boxlife` produces, and its API is captured
  once; at chunk 13 the type just moves with `boxlife`. Architect's
  recommendation, landing chosen by spec-writer under delegation. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunks 12, 13.
- **D611 (2026-12-16): the tests that force a box's or the books'
  state keep doing so through a test seam in `boxes` and `books`.**
  Exported `Force…` assignments, one file per package, the generation
  untouched as before; a guard test fails on any call outside test
  files, so `SetState` stays the game's one state write. `SetState`
  would bump the generation, and playing to the state cannot reach the
  impossible states the decode tests force: either changes what a test
  checks (MS §12, G7). Spec-writer, under delegation; for the owner's
  end review. Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunk 11.
- **D612 (2026-12-16): chunk 23 shares the whole of the site's surface
  among its inner types, not only `Hardware`'s 132 methods.** `Reads`,
  `Views` and the free functions over `*Hardware` become methods of the
  inner type owning their state (`ChangeModel`, `UnlockModels` the
  shop's); `Reads` and `Views` merge into the one `site.View`, built by
  chunk 23 and extended by chunk 26; `Forces` splits the same way, one
  entry kept, in `force.go` (D611). Wave 4's structural review: else cut
  5's limits pass with every read on one type wrapping the site.
  Spec-writer, under delegation; for the owner's end review. Now in:
  v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunks 23, 26.
- **D613 (2026-12-16): a view returns no pointer into its package's
  state.** `site.View`'s `Observable(at)` returns `HwObservable` by value
  (four small fields; its callers only read), from chunk 23; chunk 26's
  ownership test refuses a view method with a pointer result. A pointer
  let a caller write past the view's no-write rule, which checks bodies
  only. Spec-writer, under delegation; for the owner's end review. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunks 23, 26.
- **D614 (2026-12-16): wave 4's gate re-keys two baseline entries and
  changes how Go coverage is measured; no figure is accepted worse.**
  (1) `go.complexity_over_15`: `(*Game).buildObservables` (27) and
  `(*Game).value` (31) become `(*monitoring).buildObservables` and
  `(*monitoring).value`, the same functions after an earlier chunk's
  receiver change; complexity unchanged, a rename, not an acceptance.
  (2) `go.coverage_total` read 81.2 against 88 at the wave 4 gate: the
  Go coverage counted a package by its own tests, and chunks 11 and 12
  moved code from `internal/sim` into `boxes`, `books` and `site`,
  which package `sim`'s tests exercise. The engine's packages are now
  counted by every test of the run (`-coverpkg=./internal/sim/...`). By
  both methods `main` (ba17708b) reads 88.2; the wave reads 81.2 by the
  old method and 88.2 by the new; the baseline's 88 does not move. For
  the owner's end review. Now in: v0.5.2 wave 4 gate,
  [quality](../docs/quality.md).
- **D615 (2026-12-16): the save's bytes may change; the goldens still
  move only by the golden procedure.** Owner: "there are no saved games
  (or existing ones don't matter anyway)"; slight changes against the
  goldens are fine when documented and acceptable. No save compatibility
  is owed (saves disposable until v1.0); the round trip, determinism,
  the order tests (D603) and the rules of the game still hold. Owner
  ruling, during chunk 14. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md)
  §2, §4, §8, §11.2, §16; [build plan](versions/v0.5.2/build-plan.md) v21.
- **D616 (2026-12-16): the spec follows chunks 13 and 14 where they
  differed.** `Ask` returns the blocked demand; `flowPlan`'s groups and
  metering order stay the coordinator's (`lostMarked` to `traffic` at
  chunk 15, `segByID` to `workloads` at 17); `gates` and `back_edges`
  are four parts each; `disks`' saved parts are free functions, `Gauge`
  a percent and a flag, `Holder` declared at chunk 18. No byte or rule
  changes. Spec-writer, under delegation; for the owner's end review.
  Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §5.2,
  §7.2, §11.2; [build plan](versions/v0.5.2/build-plan.md) v22, chunks
  15–18, 21, 22, 24.
- **D618 (2026-12-16): a tree's path is copied at `Add`, at chunk 15.**
  `traffic.Add` copies the path and marks its back edges on the copy
  from the layout it keeps at `Build`, so the layout writes no source's
  slice; one allocation at build or a push's start, none per tick;
  `pathStep` moves into `traffic` at chunk 17. At 15, not 17a: the
  single layout is built there. The architect's review; spec-writer,
  under delegation; for the owner's end review. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §7.2;
  [build plan](versions/v0.5.2/build-plan.md) chunks 15, 17.
- **D619 (2026-12-16): the spec follows chunk 15's layout and order.**
  In the tick the layout has one site, `layoutStep` at the run phase's
  end; outside it, once at build and once in `Restore` (the outputs are
  the last layout's). The pushes end before that layout, not at the flow's
  start, else removed trees stay in the input (D592 proof: ff42284b's
  message). `site`'s revision moving at each replan only over-marks.
  Spec-writer, under delegation; for the owner's end review. Now in:
  v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §7.1, §7.2, §7.4,
  §11.1; [build plan](versions/v0.5.2/build-plan.md) v24, chunks 15, 16.
- **D620 (2026-12-16): `traffic` fills the boxes' input through concrete pointers.**
  The interface fill cost first-server +17.7 % over M0; this one +1.0 %.
  The architect's design; the driver's call under the owner's hand-over,
  for the owner's end review. Now in: v0.5.2 [design](versions/v0.5.2/design.md)
  §4.3; [build plan](versions/v0.5.2/build-plan.md) v25, chunks 16, 17.
- **D621 (2026-12-17): chunk 19 gives durability's six types their logic, in three thirds.**
  Chunk 18b split the six types by file only; 93 of their `Game` methods
  remain. 19a moves them onto the types (concrete pointers, never
  `*Game`; transfers returns its end or failure outcome to the front);
  19b restores, 19c losses, the front, the view; chunk 20 stays a move,
  in wave 8. Not an 18c (one more wave), not one `Durability` receiver
  (MS §8's god object). M1 interleaves M0's revision with the wave's
  (one build moves ±15 ns by layout). The architect's wave 7 review;
  the driver's call under the owner's hand-over, for the owner's end
  review. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md)
  §4 item 9; [build plan](versions/v0.5.2/build-plan.md) v27, chunks
  19, 20, M1.
- **D622 (2026-12-17): the split guard — "split" is the code's end state, and the check refuses a split by file.**
  Chunk 18b met "marked split, passes the checks" by sorting 93 `Game`
  methods into owner files, which the ownership check attributes to the
  file's owner; and its Done when named the check, not the code. Two
  measures: 19a tightens the check (a split or done owner's `files` may
  name no coordinator type, `Game`, `entryGame`, `effectGame`; it fails
  today on the six durability owners alone); chunks 19–27's Done whens
  state which type holds which logic and what `Game` loses. Cut 3's
  "nothing on `Game`" keeps the exported one-line reads until chunk 26
  (MS §10.3). The driver's call under the owner's hand-over, for the
  owner's end review. Now in: [build plan](versions/v0.5.2/build-plan.md)
  v28, workflow deltas, chunks 19–24, 26, 27.
- **D623 (2026-12-17): chunk 19's last two thirds follow the code after 19a; the coordinator may answer durability's declared asks.**
  The architect's mid-wave check (ON COURSE): 19c keeps today's phase
  order (losses before the has-work test), folds `durabilityState`
  into the front and ends `durAsks` and the restores' interim adapter;
  transfers returns what it shipped (option (a)); 19b gives the
  restores the tests' holder and one asks interface. Site joins left
  as asks stay the coordinator's answer at chunk 20, keeping 20 a move.
  The driver's call under the owner's hand-over, for the owner's end
  review. Now in: [build plan](versions/v0.5.2/build-plan.md) v29,
  chunks 19, 20.
- **D624 (2026-12-17): wave 8's gate re-keys four baseline entries; no
  figure is accepted worse.** `go.complexity_over_15`:
  `(*Game).restoreStart` (18) becomes `(*restores).start` in
  `internal/sim/durability/restore.go`, same complexity, the function
  moved by chunks 19 and 20. `go.shape.file_lines.offenders`:
  `internal/sim/losses.go` (798) and `internal/sim/restore.go` (1350)
  become `internal/sim/durability/losses.go` (637) and
  `internal/sim/durability/restore.go` (1038), the same files moved by
  chunk 20b, their excess lower. Chunk 19a's `(*Table).record` of the
  ownership check (17) was a new entry and is split by record kind, not
  accepted. The per-package coverage of `internal/sim` reads 86.3 against
  88.6 because chunk 20b moved durability's covered code into
  `internal/sim/durability` (91.9); the two together read 88.7 (statements
  covered, deduplicated across runs: 5415 of 6105), the total 88.4 against
  88. Attribution, not lost coverage: the baseline reads `internal/sim`
  at 86.3 and adds `internal/sim/durability` at 91.9 (the driver's call
  under the owner's hand-over, `make quality-baseline` committed with
  this entry; the nested packages' coverage added as measured; four
  figures `make quality-baseline` read lower within their run-to-run
  noise, `avail`, `save`, `session` and the UI's `durability.ts`, kept
  at their committed values; none other worse). For the
  owner's end review. Now in: v0.5.2 wave 8 gate,
  [quality](../docs/quality.md).
- **D625 (2026-12-17): G6: cuts 4–6 are built in v0.5.2.** The owner's
  ruling after wave 8's report: go on to chunks 21–27 in this release;
  the release gate follows wave 11. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v30, G6, the release gate.
- **D626 (2026-12-17): the architect's wave 8 findings are fixed in this
  release.** The owner's ruling on F1 ("fix it"): chunk 28, in wave 9,
  splits a restore's phase, leg and way state off `restoreState` (24
  fields, its exception line said "removed by cut 3" with no chunk to
  do it). F2, `Front` at 40 methods, goes in the same chunk (same package;
  one seam type, as 20a's); F3, `"unlock_actions"` declared three times,
  in chunk 25, which already changes `sim/effects.go`. Chunk 23 changes
  the site's calls in 28's files, so it follows 28 in the wave. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v30, chunks 23, 25, 28.
- **D627 (2026-12-21): wave 9's preflight corrections.** Chunk 23 waits
  for 21 as well as 28 (21 changes `segments.go` and `boxes.go`, where 23
  changes the site's calls); the three chunks take the preflight's atoms;
  chunk 21's open-ended file list is replaced by the files the code names,
  its coordinator methods' homes chosen in the owner's stead (the flow's
  layout to a new `flow_layout.go`, the availability to `effects.go`,
  `consistency` to `decode.go`). Now in:
  [build plan](versions/v0.5.2/build-plan.md) v31, chunks 21, 23, 28.
- **D628 (2026-12-21): the market's types may call each other (the
  architect's ruling, mid-wave 9).** Structural, the architect's call,
  no owner gate: inside the market a type reads and commands its siblings
  through concrete pointers handed at build, changing another's state
  only through that type's methods; `segments` at the bottom, holding no
  market pointer; a pair that would point at each other goes through the
  front. For chunk 22: `market` exports the added-account callback's type,
  keyed by the segment's ID, so `sim` reads no market internals. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v32, chunks 21, 22.
- **D629 (2026-12-21): the front's exported fields go in 22b (the
  architect's mid-wave check on chunk 21).** Structural, no owner gate
  (D622 already settles a front-only API): the 161 coordinator uses of
  the market front's five exported fields become front commands (the
  tick's order, the save parts) and one-line reads in `market_reads.go`,
  the fields unexported, no inner pointers (D613). Now in:
  [build plan](versions/v0.5.2/build-plan.md) v33, chunk 22.
- **D630 (2026-12-21): the site's reads reach read-only callers through
  one value view per inner type (the architect's wave 9 gate, F1).**
  Structural, no owner gate: `site.View` handed out inner-type pointers
  against D612 and D613, so its nine accessors went (cbc30143); outside
  callers use about 45 reads, too many to forward on `View` (40 methods),
  so chunk 26 extends `View` with one read-only value view per inner
  type, no pointer in any result. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v34, chunk 26.
- **D631 (2026-12-21): the site's inner types are its API (the
  architect's wave 9 gate).** Structural, no owner gate: 182 calls
  outside `site` reach an inner type through `hardware.X()`, every write
  through the owning type's method, all pointing down; a front-only API
  as the market's (D629) would put about 95 pass-throughs on `Hardware`,
  which D612 refused. Callers name the type that owns the state; writes
  only through its methods. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v34, chunks 26, 27.
- **D632 (2026-12-21): `Parts` stays at 40 methods (the architect's wave
  9 gate).** Structural, no owner gate: a new read on the parts goes on
  `Inventory` (stateless), never on `Parts`; anything else is an
  exception the owner grants (G8). Now in:
  [build plan](versions/v0.5.2/build-plan.md) v34, chunks 24–27.
- **D633 (2026-12-21): wave 10's preflight corrections.** Chunk 22 takes
  `specification_package_dependencies` with a Revision (`market`'s
  imports outside `sim`, `rng` among them); chunk 24 takes
  `module_internal_packages` (Revision: `monitoring` joins the list) and
  its capture; chunk 25 takes the `Game`/`EffectGame` atoms (no
  Revision) and states that exporting `scenario`'s unexported
  `effectUnlockActions` and removing durability's copy are its work.
  Now in: [build plan](versions/v0.5.2/build-plan.md) v35, chunks 22,
  24, 25.
- **D634 (2026-12-21): `monitoring.Source` names no model or subsystem
  type; adapters in `sim` (decided in the owner's stead).** Keeps
  `specification_package_dependencies` true unchanged ("monitoring
  imports only the leaves") and `monitoring` free of model packages, as
  design §2 has it; `Source` names `monitoring`'s own types, Go's and
  `money`/`registry`/`scenario`'s. The exact signature is the chunk
  owner's, recorded at the capture. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v35, chunk 24, deltas.
- **D636 (2026-12-21): the market's reads go through one value view per
  inner type (the architect's check of 22a's seam, R1).** Structural,
  the architect's call, no owner gate; amends D629's "one front method"
  per read: every read on the front would make it about 75 methods. The
  front keeps the commands, the tick order, build, events and one
  save-parts entry; `Accounts()` and its siblings return read-only
  values hiding the pointer; chunk 26's `market.View` forwards them, as
  D630 for `site`. Now in: [build plan](versions/v0.5.2/build-plan.md)
  v36, chunks 22, 26, 29.
- **D637 (2026-12-21): 22b reshapes the market's API in `sim`; the move
  is chunk 29 (decided in the owner's stead).** The architect's changes
  for 22b (seam out of the front through `SeamOf`, named Force writes,
  no inner pointer by any route, exported kinds, front at most 40) on
  top of the 161 uses of D629 and the move would pass one session; the
  move, nearly mechanical once the API is front-only, is the inserted
  chunk 29, the third part of chunk 22, in wave 10 before 24 and 25.
  Now in: [build plan](versions/v0.5.2/build-plan.md) v36, chunks 22,
  24, 25, 29, gates, waves.
- **D638 (2026-12-21): the market's views change no state and leak no
  pointer by any route; one route to each read (the architect's wave 10
  gate, F1–F3, F5).** Structural, the architect's call, no owner gate;
  applied as chunk 26's changes, no fix chunk: `SettleAnniversary` a
  front command, `HasGroups` and a groups value, `Step(i)` for `Path`,
  the five getters on `market.View`, the ownership test following calls.
  Now in: [build plan](versions/v0.5.2/build-plan.md) v37, chunk 26.
- **D639 (2026-12-21): `Game.Offers()` stays a coordinator read (F4;
  decided in the owner's stead).** It joins the market's offer info with
  the effects registry's texts, which the market doesn't own. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v37, chunk 26.
- **D640 (2026-12-21): chunk 26 narrows the direction table (F7;
  decided in the owner's stead).** `sim/market` loses `sim/boxes`,
  `sim/boxlife`, `sim/disks`, `sim/site`; `sim/monitoring` loses
  `detmath`, `registry`, `notice`: none imported, and an unused
  allowance would let the market reach `site` unreviewed. Code, so a
  chunk's, not the sync's. The three `intText` copies are a one-line
  `strconv` call, not a rule: no chunk. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v37, chunk 26.
- **D641 (2026-12-21): chunk 27's schedule is the market's `EventBook`
  by pointer and owns the duration draw (F6; decided in the owner's
  stead).** The build-time copy of the events' slice header holds only
  while no event is added after build; the draw is a decision, not an
  adapter's. Now in: [build plan](versions/v0.5.2/build-plan.md) v37,
  chunk 27.
- **D642 (2026-12-21): wave 11's preflight corrections.** Chunk 26 lists
  the five getters' callers, `Game`'s read files, the exceptions list and
  the owners table, names its view files (none in `traffic` or
  `workloads`: no `Game` read is theirs alone) and takes the atoms it
  revises; chunk 27 moves the availability into `availability.go`, its
  receivers its own, and takes its atoms. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v38, chunks 26, 27.
- **D643 (2026-12-21): chunk 26 embeds the views, value views included
  (the architect's structural call, before chunk 26).** Go promotes
  methods through embedded fields only, so views returned by methods would
  leave the site's ~32 forwards on `Game`; one embedded struct groups the
  packages' views, and a test proves no two promoted names collide. In the
  owner's stead: `enc` and `optional` share one embedded struct, so
  `Game` stays at 25 fields. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v39, chunk 26.
- **D644 (2026-12-21): two read-only join types take the coordinator's
  joins; amends MS §10.4 (a reviewer's verdict, CONFIRM with conditions,
  accepted in advance by the owner).** About 45 reads join several owners
  and had no home but `Game`; the types never hold `*Game` and are owners
  marked split. Notices go on the outbox, builders into `New`'s functions,
  in inserted chunk 30, where cut 6 (G5) and G8 now end. D639 is
  re-worded, not reversed: `Offers()` stays a coordinator read, on the
  player-facing type. Now in: [MS §10.4](versions/v0.5.2/master-spec.md#104-the-coordinators-own-types),
  [build plan](versions/v0.5.2/build-plan.md) v39, chunks 26, 27, 30.
- **D646 (2026-12-21): the architect's check after chunk 27 (its
  structural call, no owner gate).** The market ↔ schedule reading,
  `site.Hardware.Answers` and `applyEffects`/`deriveOffers` on `Game` are
  accepted: `EventBook` is the market's read-only interface, with no call
  or import cycle. Chunk 27's three types become split owners in chunk 30,
  and the view rule covers types the ownership table names, since a `Reads`
  suffix would catch `validatorReads`, which writes by design. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v41, chunk 30.
- **D647 (2026-12-22): G8 granted for `sim.Game`: its line stays at 58
  methods and 25 fields (the owner, asked directly by the driver).**
  What is left after chunk 30 is the coordinator's own work: methods:
  phases 19, queue handlers 5, commands across subsystems 15, save list
  8, entry points 11; fields: scenario, time and status 7, subsystems 7,
  its own types 3, queue and journal 5, save and reads 3. The ceilings
  only fall; cut 6 (G5) is met under the grant. The overall code review
  after wave 11 may still propose a further split (the 15 commands into
  a type of their own, say) as a fix wave. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v42, G5, G8, G9 and
  Release gate.
- **D648 (2026-12-22): [growth.md](growth.md) signed off as stable, as
  the architect revised it (195cbfee); D582 stands: it changes only with
  the owner's sign-off.** The owner: "you may mark the growth doc as
  stable", said before the revised text was final. So the owner reads
  its two new rules once: §4, the coordinator's size has a ceiling that
  only falls, and systems are held in groups; §6, whoever asks an upward
  question is handed the list of those it asks. §8 is new: the manuals,
  starting with [adding a subsystem](../docs/adding-a-subsystem.md).
- **D650 (2026-12-22): `sim.Game`'s exception is a temporary lease until
  v0.8, not a lasting grant; amends D647 (the owner).** 58 methods is
  still too many for the owner. The lease covers the line as granted, 58
  declared methods and 25 fields. Until it ends `Game` gains no declared
  method: a new one goes on another type. Methods promoted from an
  embedded type are not declared on `Game` and not counted. Before v0.8
  closes, `Game` is within 40 methods and 20 fields, or the owner rules
  again. Now in: [roadmap](../docs/roadmap.md) v0.8,
  [build plan](versions/v0.5.2/build-plan.md) v43, G8, G9.
- **D651 (2026-12-22): the tick cost's cheap fixes go into v0.5.2 as an
  extra fix wave, wave 12 (the owner).** "if the tick cost fixes are that
  cheap, i'll agree to it for this version as extra." Two chunks: the
  queue layer (31) and the checks layer (32). M1 (MS §4 item 9) stays an
  acceptance item, not waived. `gameSegments` stays with v0.6.1: a
  scenario without workloads, such as first-server, never reads through
  it. Now in: [build plan](versions/v0.5.2/build-plan.md) v44, wave 12.
- **D652 (2026-12-22): a disk failure that loses a rebuilding array
  halts the rebuild and says so at once; amends D373 (the owner).** "If
  the disks fails mid rebuild, the data lost should be announced at once.
  (disk failing should halt the rebuild and trigger alerts)."
  `rebuild_failed` (`member_failed`) is sent on that tick, after any
  `data_lost`, wherever the site; an unreadable sector still loses the
  array at the scheduled end. A failure within the tolerance leaves the
  rebuild running: not ruled, an open question for the owner. Now in:
  [sites and hardware](sites-and-hardware.md) §5 and the actions,
  [repair hardware](../ui_ux/flows/repair-hardware/handoff.md).
- **D653 (2026-12-22): Node goes to 26.15.1; D183's accepted risk is
  over (the owner: "upgrade node if it fixes the problem, otherwise we
  will extend").** It does fix it: 26.15.1 clears the 17 CVEs whose
  acceptance lapsed on 2026-12-16, and CVE-2026-143945, which 26.15.0
  still has. Now in: `.node-version`, `web/package.json` and
  `web/package-lock.json`, `Dockerfile`, `.devcontainer/Dockerfile`,
  `.tech`, [the game image atom](../docs/specification_game_image.atom.md).
- **D654 (2026-12-22): v0.5.1's release gate is waived (the owner:
  "release 0.5.1 gate is waived").** The gate has no record of being
  run, and will not be: v0.5.1 closes on its wave gates. The gate's own
  outputs were not made: no release notes, and the engine never
  reported 0.5.1 (still 0.5.0; v0.5.2's version commit sets 0.5.2). Now
  in: v0.5.1 [build plan](versions/v0.5.1/build-plan.md) v16, Release gate.
- **D655 (2026-12-22): O87 closed (the owner: "close O87").** v0.5.1
  left `sim.Game` at 485 methods, so its definition of done item 11,
  the excess methods halved, was not met there. v0.5.2 did it: 58
  methods, an excess over the limit of 40 down from 445 to 18, the rest
  under the lease until v0.8 (D650). Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) v16, G5.
- **D656 (2026-12-22): a rebuild halts when a disk it copies onto fails;
  extends D652 (the owner: "ok for ISS 017").** When that failure does
  not lose the array, `rebuild_failed` (`replacement_failed`, a new
  cause) is sent on that tick, wherever the site: "Rebuild of App
  server's array failed: the replacement disk failed, and the array is
  still degraded." No `data_lost`, the box serves on, `rebuild_array` is
  listed again. A member in sync failing within the tolerance leaves the
  rebuild running, as in D652. Our reading, not the owner's: of two
  replacements copied onto at once (3- and 4-disk raid1 only), either
  one's failure halts it all. Also signed off ("ok for the rule
  addition"): a listing is identical whether a part has failed or not,
  until a failure is announced
  ([atom](../docs/rule_preconditions_depend_on_visible_state.atom.md)).
  Now in: [sites and hardware](sites-and-hardware.md) §5 and the actions,
  [repair hardware](../ui_ux/flows/repair-hardware/handoff.md).
