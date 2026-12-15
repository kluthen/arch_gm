# arch_gm v0.5: release notes

v0.5 does two things, in this order. First it opens the map: a game is
no longer one server and one database, but any number of boxes and
lines, up to caps. A customer's request now follows a call tree
through them (the gateway calls the login, the login calls the user
database), so a box that goes down fails the journeys that reach it
and only those. Some journeys require another (nothing works without
logging in), and a box can be loaded by traffic that is not the
customers': a nightly batch job, a partner's webhooks, a backup. Each
box is loaded on its CPU, its memory, its disk's reads and writes and
its disk space, and a new kind of box, object storage, holds files and
backups.

Second it makes data something that can be lost. Data grows, and an
operator's mistake, ransomware, a cloud region's outage, a lost disk
array or a backup that quietly stopped working can take it. The player
protects it with backup policies, each showing its price before it is
saved, and gets it back with a restore. Restores can be tested, copies
can be carried off site on a removable disk, a continuous backup lets
the player go back to a point in time, and a service tier says how much
loss (RPO) and how long a wait (RTO) the company can bear. The
customers feel a loss and its restore, and the money counts storage,
transfers and couriers. The scenario format, `api` and the save format
stay at version 1: everything v0.5 adds is an addition (master spec
§5).

The release gate ran on 2026-12-15 on `v0.5-rg`, cut from `main` at
7bf43ef after wave 6 merged, under the owner's go for the whole of
v0.5. Still to come, all the owner's: the end review and the held
atom texts, and the push of `main`. H1 (the keyboard-only pass) ran
after the gate and passes (below). See "Not done" below. The merge of
`v0.5-rg` into `main` is the driver's.

## How to play

As in v0.4 (Go 1.27.5 and Node 26 on the host, or the development
container; `make check-env` says what is missing):

```sh
make build                 # the UI, then bin/archgm with it inside
bin/archgm serve           # prints the address to open
```

The scenarios folder now holds eight. v0.5 adds one:

- `api-gateway`: the owner's example, six boxes behind a gateway (a
  login that other journeys require, a service and databases) and a
  backups box. 150 GB of main data under a tier of 24 h and 4 h; one
  day an operator deletes 30% of it. The player chooses a policy,
  notices the loss, and restores. An idle player loses (the tier
  fails and five customers leave); an image and a partial restore, or
  a full restore, win (the game master's brief says how each line of
  play ends).

The seven earlier scenarios are still there, upgraded where the engine
changed (D498). The game image (`docker build -t arch_gm .`) is run as
in v0.4; it ships the eight scenarios and the hardware catalogue.

## What v0.5 adds

Part one, more boxes (master spec §6–§11):

- **The map** (§6): any number of boxes and lines up to the caps (64
  boxes, 16 segments of 6 journeys of 12 steps, 32 workloads, 16 third
  parties, 16 policies of three targets), measured against the
  performance budget and lowered once from the first guess (D546).
- **Journeys as call trees** (§7): each step calls a box along a line;
  the order of the boxes and a class index keep the flow cheap; a call
  reaches or does not, per call.
- **Circular dependencies** (§8): a cycle runs in one pass, its back
  edge lagged one tick; a box used twice is its load twice.
- **Journeys of different weight** (§9): `requires`, with blocked
  requests and gates that stop a request at the door.
- **Traffic beyond customers** (§10): workloads (a nightly batch, a
  third party's inbound events) and third parties, each source's
  traffic kept apart along its own lane.
- **Resources per box kind** (§11): the kind gives the resources, the
  step gives the costs; disk I/O and throughput, disk space, line
  rates; **object storage** (hosted, or a NAS on a site); heavy
  hitters, the quiet call that is nearly all of a disk's use.
- **Data named apart from its box** (§12) and growing by writes.

Part two, data durability (§12–§20):

- **Backups of every box kind**: a database's data, object storage's
  files, a server's or database's image.
- **Policies and their estimate** (§13): what, kind, method, schedule,
  targets, retention, object lock, throttle, testing and carrying; the
  cost and the worst-case RPO and RTO shown live before saving, as a
  read-only request that changes nothing.
- **Runs and transfers** (§14), tick by tick; **continuous backup** and
  point-in-time recovery; **removable disks and couriers**; the
  **backup button**.
- **The restore button** (§15): full, partial and point in time;
  phases and their time; image restores and reinstalls; the new box
  state `restoring` and the encrypted box, which fit the engine's
  states (§15.5); a restore that pauses and resumes.
- **Restore tests** (§16) and **the broken backup** (§17): a copy that
  fails silently until a restore or a test finds it.
- **Data-loss events** (§17): a deletion, ransomware (which spares
  locked copies and carried disks), a region outage, a lost array.
- **RPO, RTO and service tiers** (§18): outcomes before they are
  targets; objectives judged on what a restore gave back.
- **What customers feel** (§19): a loss shocks the customers and a
  restore settles it with its RPO's shock.
- **Money** (§20): storage, egress and couriers.
- **The player view, API, CLI and stream** (§21), grown by addition:
  the new observables, actions and notices, the resize offer that
  annotates disk sizes (and `disk_too_small`, which refuses a disk
  too small to hold the data), the omniscient lanes and durability
  blocks.
- **State and saves** (§22): each new section present only when it
  applies, so older saves load as they were; a save resumes
  identically with every durability item in flight.
- **The validator** (§23): `circular_dependency`, unused box and
  line, `heavy_hitter`, `data_no_policy`, `tier_unmet`,
  `estimate_over_free_space`, `carry_to_not_site`, and refusals for a
  broken call tree, a cost the kind lacks, a `requires` cycle or the
  caps; a `durability` block in the report.
- **The game master and the playtester** (§24): `scenario-writing`
  gains `example-v05.yaml` and `tuning-data.md`; the catalogue, the
  player reference and the hardware references regenerated; the
  hardware catalogue gains the removable disk, the enclosure and
  three models (13 in all).
- **The UI** (§25), from ux-writer's design set (more boxes, then
  backups): the map for any boxes, lanes and monitoring, a Box tab with
  disk and data by name, the backups place, the policy editor with its
  estimate, backing up and restoring from the Box tab, the restore
  offer, copies, notices and the bill.
- **Tests:** nine new short golden cases (`gateway-tree-gate`,
  `gateway-workloads`, `gateway-cycle`, `backup-at-peak`,
  `restore-full`, `restore-partial`, `restore-point-in-time`,
  `ransomware-recovery`, `broken-backup`); validator fixtures for
  every finding; the cap scenario
  `testdata/scenarios/valid/caps/` with its benchmark.
- **The engine reports 0.5.0** (dc3263e): `archgm version`, and the
  `engine` field of new saves and validation reports. The contract's
  version is for the owner at the end review.

## Measured figures

Machine: armenelos, AMD Ryzen 5 PRO 8640HS. Go 1.27.5 (linux/amd64,
`GOAMD64=v1`). 2026-12-15, at the release gate, on `v0.5-rg`. Load
before M3 and M4 was 0.9 to 1.2 (a desktop session; nothing else
heavy). Targets come from the build plan's measurements and master
spec §26.

| What | Target | Figure |
|---|---|---|
| M1. `first-server`, two runs; `v04-reference`, one run | ≤ 2 µs (ceiling 10 µs); ≤ 5 µs | 502.4 / 504.4 ns; 1,222.6 ns (taken just after the browsers' tests, load 8.7 falling) |
| M3. The cap scenario (`testdata/scenarios/valid/caps`), 14 days, one run | ≤ 100 µs mean, ceiling 250 µs | 75,555.0 ns (flow 74,948.8; 3 min); wave 6's gate: 78,110 ns |
| M4. The reference `api-gateway`, two runs | ≤ 10 µs mean, ceiling 30 µs | 1,765.8 / 1,789.3 ns (flow 1,527.9 / 1,550.0); wave 6's gate: 1,871.4 / 1,856.5 ns |
| M4. The reference's full validation | | 13.7 s (`time bin/archgm validate scenarios/api-gateway/scenario.yaml`) |
| M5. Four policies running against the same map idle (wave 3) | no threshold | 2.85 times the idle tick (1,128 against 396 ns), no pathology |
| M6. The UI's bundle, gzipped (wave 6's gate) | against v0.4's and the 1 MiB ceiling | 211.9 kB (v0.4: 164.5 kB; +47.4 kB) |

The caps were lowered once, from the cap scenario's first measure
(steps per tree 16 to 12, journeys per segment 12 to 6: 228 µs a tick
to 75.8 µs), and the ceiling was not measured (D546). M1's figures
read higher than wave 5's (343 and 1,050 ns); `main`'s build measured
side by side gave the same, so it is the machine's state that day, not
the code. M2 (a chain map against the same map before the class
index) failed at wave 2's first gate (about 308 to 405 ns) and was
fixed without a behaviour change (+13 ns, about 4%, accepted as
within noise). The wave-by-wave figures are in the
[wave log](wave-log.md).

## The whole-game checks

`make whole-game` passed on its second run:

- validate: 8 scenarios;
- replay: 20 saves (the reference solutions and playtest games);
- the whole-game golden set: 8 cases;
- fuzz: 3 targets, 1 minute each; bench: 8 scenarios;
- the game image, which ships `hardware/`;
- `first-server` played to its end in the browser on the image:
  Chromium in 5.7 min, Firefox in 5.7 min.

The first run failed at the replay step, on eleven saves that the gate
had not replayed since they were recorded (the wave gates do not run the
sweep): the four `api-gateway` playtest saves, recorded before D545's
fix changed what a restore's outcome holds (`main` at 7bf43ef fails
the same way), and the seven playtest saves of `coworking-space`,
`office-server` and `power-cut`, whose embedded scenarios lack the
rates chunk 3 (D494) made required of a model. Neither is a change of
behaviour. The first four were re-recorded with `archgm replay
--rerecord` (engine line and checkpoint hashes only, f909d99); the seven
had the current scenario's document spliced in, every recorded state
hash unchanged (4b03c87). The rest of that first run passed, as the second
did.

Every re-recording of the build is logged in the wave log with its
reason: D494 (wave 1, the hardware replays), D498 (waves 5 and 6), and
the two above.

The final runs: `make e2e` 250 passed, 0 failed, 8 skipped, on
Chromium and Firefox; vitest 978 tests; `make lint test` green.

## H1

**H1, the keyboard-only pass:** passes on every screen and state named
(the lanes view and panel, the Box tab's disk and data, the resize
offer, the policy editor, the restore dialog, the backups part), after
one focus correction: Open on a held copy's source box moves focus to
the rail's tab panel, as the box-details handoff says (152fd3f). The
pass is kept as a test: `web/tests/e2e/keyboard-v05.spec.ts`, 21
keyboard-only tests, green on Chromium and Firefox (da3e8b0). Final run
after it: vitest 979, e2e 294 passed, 8 skipped, 0 failed; quality at
baseline.

Not automated: the restore dialog's "Refused" focus (no fixture reaches
a refusal) and "Show all 14 copies" (covered by a unit test).

Three design gaps, for ux-writer and the owner's end review:

1. The policy editor's Name is prefilled and focus does not select it:
   a keyboard user's typing appends to the prefill. Proposal: focus on
   a prefilled Name selects its text.
2. The policy editor and the restore dialog say only "focus stays in
   the dialog"; as native modals, Tab past the last control passes
   through the browser's own controls before coming back (the page
   behind stays unreachable). Resize and delete cycle. Proposal: say
   which is meant.
3. A policy row's "Back up now" pulls focus back to the policy's name
   when the re-read lands (about 200 ms), even if the player has tabbed
   on. Proposal: the condition "Refused control gone" already uses —
   if the player has moved focus elsewhere, it stays there.

## The definition of done (master spec §29)

Checked on `v0.5-rg` on 2026-12-15 (the commits below).

All 11 items are met, except item 11's second half, which waits on
the owner's end review (said in its row).

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Formats at 1; earlier golden replays pass unchanged, or each re-recording and each upgraded scenario is logged with its reason | **met** | `archgm version`: `api 1`; `archgm schema` is byte-identical to `schema/{api,scenario,save,stream,validation-report}-v1.schema.json` (and `make generate` leaves no diff). Against the commit before v0.5's spec, the only golden files changed are the nine `hw-*` saves and three whole-game saves (`coworking-space`, `office-server`, `power-cut`), re-recorded once under D494 (rates and derived hashes only, wave 1), plus, inside v0.5, the five restore cases (new in wave 6) re-recorded under D498 when D545 added two fields to a restore's outcome, and `v05-backups`'s validation report (wave 5), each logged in the [wave log](wave-log.md); this gate rewrote only the `engine` line (dc3263e). No v0.1–v0.4 stream, result or web golden changed. `go test ./internal/...` goldens: 33 passed |
| 2 | Any map up to the caps, each behaving as §6–§11 say, covered by a golden case or a unit test | **met** | goldens `gateway-tree-gate`, `gateway-workloads`, `gateway-cycle`, `backup-at-peak`; unit tests `TestCaps` (scenario), `TestCycles` (validate), `TestACycleRunsInOnePass`, `TestAGateBlocksTheTickAfter` (sim/gates), `TestNightlyWorkloadLoadsTheDatabaseInItsWindow` (sim/workloads), `TestObjectStorage` (flow, sim, view), `TestHeavyHitterOwnPeak`; the cap scenario `caps` runs at M3 |
| 3 | Backups for every box kind, policies with their estimate, runs and transfers, continuous backup, removable media and couriers, the buttons, image restores and reinstalls, restore tests, the data-loss events, the broken backup, tiers, the shock, the money | **met** | goldens `restore-full`, `restore-partial`, `restore-point-in-time`, `ransomware-recovery`, `broken-backup`; `TestPolicyEstimateChangesNothing`, `TestContinuousWindowStopsAndPilesUp`, `TestCourierLeavesAtTheRunsEnd`, `TestRemovableDiskAndEnclosureModels`, `TestImageRestoreOnALostArrayEndsWithTheArrayInSync`, `TestReinstallOfACloudBox`, `TestBrokenBackupFailsSilently`, `TestRansomwareSparesLockedCopiesAndCarriedDisks`, `TestTierObjectivesHold`, `TestLossShocksTheStock`, `TestARestoredDeletionSettlesWithItsRPOsShock`; all in the Go suite, which passes |
| 4 | The box state `restoring` and the encrypted box fit the engine's states; the decode check refuses an inconsistent save | **met** | `TestRestoringBoxServesOnlyTheRestoreAndSavesResume`, `TestEncryptedSiteBoxStaysDownUntilARestoreEnds`, `TestRestartAndResizeAreNotOfferedOnARestoringBox`, `TestDecodeRefusesAnInconsistentRecovery` |
| 5 | The view, stream, API schema and UI's types carry §21's fields; actions and notices work; the resize offer annotates sizes; `disk_too_small` refuses | **met** | the schemas identical to the engine's (item 1) and `web/src/api/types.gen.ts` regenerated clean; `internal/session/disk_test.go` (`disk_too_small` and the annotated sizes), `internal/view/v05_test.go`; `restores`, `box-v05` and `policies` E2E specs on both browsers |
| 6 | Each new state section present exactly when §22 says; a save resumes identically with every durability item in flight | **met** | `TestNoOptionalSectionByDefault`, `TestAbsentSectionsEncodeAsBefore`, `TestPresentSectionsFollowSectionTenInOrder`, `TestPresentSectionRoundTrips` (sim/sections_test.go); `TestSaveWithAContinuousBacklogResumesIdentically`, `TestACycleResumesAcrossASave`, `TestRestartResumesExactly` |
| 7 | The validator's additions, each with a fixture | **met** | valid fixtures with their reports: `circular-dependency`, `unused-box`, `unused-line`, `heavy-hitter`, `data-no-policy`, `tier-unmet`, `estimate-over-free-space`, `v05-backups`, `gateway-six-boxes`; refusals: `requires-cycle`, `requires-across-segments`, `from-unknown`, `from-not-earlier`, `duplicate-step-id`, `call-from-leaf`, `call-without-line-segment`, `cost-not-for-kind-writes`, `writes-without-data`, `conditional-nas-cpu` (`unknown_observable`), `limit-exceeded-steps`; `carry_to_not_site` is a defence only (stage 3 refuses first), covered by `internal/validate/durability_test.go`; the fixtures' report test passes in `make test` (`caps` is skipped there: 5 min of validation, no report) |
| 8 | The reference and the cap scenario within budget; the caps set from it | **met** | M4 1,765.8 / 1,789.3 ns (≤ 10 µs); M3 75,555.0 ns (≤ 100 µs); caps lowered once from M3 (D546) |
| 9 | The game master's skills, tuning notes and the hardware catalogue updated; the references regenerated; the reference validated and playtested | **met** | `make generate` leaves no diff (catalogue, player reference, `kinds.md`, `models.md`); `example-v05.yaml`, `tuning-data.md`; `archgm hardware check`: 13 models, every file valid; `scenarios/api-gateway/validation.json` current; the playtest `scenarios/api-gateway/playtest/` (d19884a): viable, reference solution game 2 |
| 10 | The UI's additions built from the design set for both parts, specimens reviewed by the owner, E2E parity extended | **met** | waves 4 to 6's UI chunks; the specimens `ui_ux/specimens/box-v05.html` and `backups-v05.html` approved (ux D473, D492; the owner glances at the backups specimen again, see the wave log); `parity.spec.ts` covers the restore button and each policy's back up now; `make e2e`: 250 passed, 8 skipped, 0 failed on Chromium and Firefox; vitest 978 passed |
| 11 | The lexicon holds every new term; the recorded intent brought in line with this document after the owner's review | **met for the lexicon; the intent waits** | `docs/lexicon.md` holds the new terms; five rows (API gateway, IOPS, disk throughput, resource profile, bandwidth) still said "(later)" and lost it at this gate (7b6709c). `atd lint`: all atoms pass structural validation. The held atom texts wait on the owner's end review (see "Not done") |

## Not done

These items wait on the owner. None was done here.

| Item | What it needs | Held by |
|---|---|---|
| The end review | every call taken in the owner's stead and logged in the [wave log](wave-log.md)'s owner end-review lists (wave 6's: spec D538–D546, ux D520 and D529, the lowered caps, the playtest's question on `wait`, `api-gateway`'s sizing), and the earlier waves' | owner |
| The held atom texts | seven proposed texts from wave 6's sync (the lowered caps in `rule_topology_caps_are_performance_limits` and `req_segments_and_journeys`; v0.5's nine golden cases; the durability notices' reads, severities and fields), the earlier waves' held items, and `rule_scenario_size_limits` (DRAFT BUSINESS, still says 8 segments and 6 journeys) | owner, then documentalist |
| H1's design gaps | three focus points for ux-writer (see "H1") | ux-writer, owner |
| The global review | [global-review.md](global-review.md): its proposals, and issues ISS-006 to ISS-009 | owner |
| The contract's version | whether v0.5's additions move it | owner |
| Push | `main` is not pushed; CI on GitHub runs once it is | owner |
| Milestone archive | spec-writer and ux-writer archive v0.5's trees; D499's kept replays pruned at the latest there | after this gate |

## Known limits

From master spec §31, the playtest, and what the gate found:

- **Not in v0.5:** load balancers, instances, replicas, the standby
  (v0.9); modules, placement, soft dependencies, parallel fan-out and
  restoring into another box (v0.8); retries and connection pools
  (v0.9); start-up order and restore drills (v0.10); site loss by fire
  or theft (v0.11); cross-region copies (v0.12); a provider's own
  backup product and its fine print (v0.14); burst credits,
  provisioned IOPS, the RAID parity write penalty; alerting on backups
  and the sensors that would reveal a lane's numbers or a disk's busy
  share (v0.6); an overview of every policy at a glance (v0.6).
- **A continuous log** keeps its shipped KB per UTC day, not per
  segment: segments lost while waiting at the source (ransomware, or a
  region outage with `data_lost` at a cloud source) leave an
  unrecorded hole once shipping resumes. A point before the loss, only
  possible when a backlog was waiting, reads an achieved RPO up to that
  backlog better than the log could give.
- **`moved_rate_mb_s`**, the omniscient rate a transfer moved in the
  last tick, is not saved: it reads 0 on the first view after a load.
  Nothing reads it.
- **The caps** (64 boxes, 6 journeys per segment of 12 steps and the
  rest) are performance limits; the ceiling of the cap scenario was
  not measured.
- **The playtest's finding:** a `data_lost` notice moves no observable,
  no alert rule can fire on it, and `wait` does not return on a
  critical notice, so a blind player learns of a silent loss late
  (game 1 lost on the RTO: the policy was right, the player learned of
  the deletion 6 h late). Whether `wait` should return on a critical
  notice is the owner's. No restore test is possible in `api-gateway`
  (the only test box has a 50 GB disk for a 150 GB ledger), and
  objectives stay `pending` after a missed RTO until the game ends.
- **`api-gateway`'s sizing:** 150 GB at the start with about 100 MB per
  active user a year needs about 20 staff users per customer business
  (`main` grows about 45 GB a year).
- **Golden replays evolve with the engine** (D494, D496–D499): a
  changed replay that still exercises something is re-recorded with its
  reason logged, not frozen. See the next section's item 1.
- v0.4's, v0.3's and v0.2's limits hold.

## Cost of the build

At API list prices, from the wave log's figures:

| Wave | Cost |
|---|---:|
| 1 | $29.20 |
| 2 | $35.58 |
| 3 | $52.73 |
| 4 | $46.42 |
| 5 | $20.97 |
| 6 | $50.55 |
| **Total** | **$235.45** |

The preparation, wave 6's playtest ($1.61) and this gate are not
counted.

## The release gate's commits

On `v0.5-rg`, after `main` at 7bf43ef:

- dc3263e: the engine at 0.5.0.
- 7b6709c: five v0.5 terms in the lexicon lose their (later) mark.
- f909d99: the `api-gateway` playtest saves re-recorded.
- 4b03c87: the three v0.4 scenarios' playtest saves upgraded.
- These notes.
