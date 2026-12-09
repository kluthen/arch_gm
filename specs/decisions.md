# Decisions log

Append-only. Look an entry up by its ID; never read the log whole. New
numbers come from `doc-ids next spec D`. Archived IDs keep their meaning
and are never reused or renumbered.

**Archived:** D1–D167 (v0.1, settled and built) in
[archive/v0.1/decisions-D1-D167.md](archive/v0.1/decisions-D1-D167.md);
where each now lives: [archive/v0.1/README.md](archive/v0.1/README.md).
The entries below are v0.1's last rulings (D168 still to apply in
v0.2). "MS" is the
[v0.1 master spec](versions/v0.1/master-spec.md), which is
authoritative; "plan" is the [v0.1 build plan](versions/v0.1/build-plan.md).
D84–D95, D104–D107 and D132–D133 are v0.2's rulings, taken on branch
`v0.2-prep` before v0.1 closed and merged here on 2026-12-09; they name
the [v0.2 master spec](versions/v0.2/master-spec.md) "MS v0.2".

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
- **D168 (2026-12-09): the launcher records the session's cost in
  v0.2, not v0.1; M5's cost stands as the estimate from Claude Code's
  session record, so stated in the release notes** (wave 9, M5): no
  playtest runs again in v0.1, and a launcher change now would ship
  untried on a real session. Call L118. Now in: MS §22; plan v25,
  release gate.
- **D169 (2026-12-09): a player command after the game's end still
  needs `--game` (D143 kept); the playtester's skills say so** (wave 9,
  M5's playtester tripped on it): "the game last played" is state no
  stateless client holds. A wave fix (skill text) before the gate.
  Call L119. Now in: MS §16.3; plan v25.
- **D170 (2026-12-09): v0.1 moves to Go 1.27.5 before the release gate:
  `toolchain go1.27.5` and both `FROM` lines on the vetted 1.27.5 digest,
  in one change; the golden replays must not move** (wave 9, G8's
  post-change check): 1.27.5 fixes two denial-of-service flaws the
  server reaches (CVE-2026-97048, CVE-2026-97050); fixing beats asking
  the owner to accept a risk. Call L120. Now in: MS §5.3, §5.5–§5.7;
  plan v25 (G8's pins, wave 9's end fix).
- **D171 (2026-12-09): G6 cleared: the owner accepts every delegated
  call (review.md §7, §8: L1–L120) and the rulings D128–D170 as built,**
  D166 (a no-data rule waits for the first minute) and D168 (the
  playtest's cost an estimate in v0.1, recorded by the launcher in v0.2)
  included; kinks go to v0.2. The owner's end review, in their words:
  "globally agreed … v0.1 lay the groundwork, kinks will be worked out
  later". Now in: review.md §8; plan v26, G6.
- **D172 (2026-12-09): the playtester's isolation is by construction and
  trust, not a security boundary; the owner trusts the playtester not to
  try to escape.** `rule_playtester_plays_blind` takes the proposed
  wording (nothing reaches the session beyond what the launcher hands it)
  and says so; `rule_player_only_mode` takes its proposed wording
  (without `ARCHGM_SERVER` a player command is refused, never sent to
  the default address; `forbidden_for_player` is the command line's own
  code). G6. Now in: MS §16.3 ("Playing blind"), §14.5.
- **D173 (2026-12-09): agent, skill, script and Dockerfile files carry no
  ATD links;** `@spec-link` / `@test-link` go in Go code, and the
  business intent those files serve stays in the atoms. The owner, G6.
  A process rule with no spec section: this entry is its home.
- **D174 (2026-12-09): the owner authorises promoting v0.1's atoms to
  STABLE, and `contract_arch_gm` with them** (the documentalist's
  release work). The owner, G6: "you may promote".
- **D175 (2026-12-09): v0.1 is closed; its working record is
  archived:** the review register, the two independent reviews, D1–D167
  and O1–O2, verbatim; the master spec, access model, first scenario,
  release notes, build plan and wave log stay in `versions/v0.1/`. Now
  in: [archive/v0.1/README.md](archive/v0.1/README.md).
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
