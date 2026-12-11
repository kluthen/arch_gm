# Decisions log — D259 to D309 (v0.3's archive; v0.4's preparation, ruled or reviewed by the owner)

> **Archived 2026-12-11.** v0.4 is built (six waves merged into `main`, 5dac27c) and its release gate is under way on `v0.4-rg`. These entries are closed: D260–D267, D293, D295–D300, D302–D308 are the owner's rulings, D268–D292 and D301 calls the owner reviewed (W1–W25, all agreed; W24–W25 ratified by D309), and D259 the record of v0.3's partial archive. Each is stated as fact in a live document, or is history. Where each now lives: [README.md](README.md). Relative links were written from `specs/`. "MS v0.4" is the [v0.4 master spec](../../versions/v0.4/master-spec.md).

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
