# v0.6 — Probes of cut 0

What the [design](design.md) rests on and had never tried, tried by
[the plan](build-plan.md)'s chunk 3 on 2026-12-24, before anything is
built on it. The code is thrown away: it is on the branch
`v0.6-c3-scratch`, never merged, and is no model for the chunks.

## 1. Results

| Probe | Result | §  |
|---|---|---|
| Resident memory given to a box | works | 3.1 |
| The compact history | works, within the limits of M5 | 3.2 |
| The growing list | works, for one part | 3.3 |
| Averages over a period | works, if the reading is kept at the minute's end alone | 3.4 |
| Moving `meterBox` | works, no golden moved | 3.5 |
| The engine-side hold | works, same answer as today's test | 3.6 |
| The told data loss | works | 3.7 |
| A provider's outage as a scenario event | works | 3.8 |
| Reload after cancelling a tool an alert uses | old check: snapshot refused; new check: loads and goes on identically | 3.9 |
| A tool across sites, one cut off | works by the design's rule, **which the master spec contradicts in one case** (§2, first point) | 3.10 |
| The outside check across sites | works | 3.10 |
| The pause of writing the largest snapshot | 0.29 to 0.31 s on a quiet machine, against 0.21 s today | 3.11 |

## 2. For the owner (G10)

**Ruled on 2026-12-24, way out A for both:** spec D702 for the first,
D703 for the second. The third is D705. The text below is as it was asked.

No mechanism failed. Two places where the documents disagree came out;
each needs an answer before the chunks named.

1. **A tool on a box of the site that is cut off.** It still reaches its
   own box and its site's, so by master spec §6 and design §3.2 their
   figures go on arriving. Master spec §5.4 says the figures of the site's
   boxes "stop at the same time". Measured, tool on the database, its site
   cut, the player elsewhere: the database's CPU (free) shows no data while
   its bought requests figure goes on, and a "has no data" rule on it stays
   quiet.
   - Blocks: chunk 12 (which readings arrive), and chunk 22 where it tests
     a site cut off. Nothing before them.
   - Way out A, recommended: a bought tool's readings also need the network
     to let the player reach the host, as the free figures do. Tried: one
     condition more, and everything the tool watches stops. It then depends
     on where the player is, as the free figures already do.
   - Way out B: keep the design's rule, and have §5.4 speak only of a
     service and of tools on other sites.
2. **A sold figure nobody watches has no value, for anyone.** Design §2.1
   says no sum is kept for it; design §3.1 and master spec §14 say that
   scenario events and the author's view read every figure, monitored or
   not. Measured: a conditional event on a box's requests never fired in a
   game without monitoring, and fired once the player had bought a tool. So
   buying monitoring would change what happens in the scenario. The
   author's view was not tried; it reads the same value.
   - Blocks: chunk 11 ("with nothing watched, no sum is kept"), then
     chunk 12.
   - Way out A, recommended: a scenario condition on a sold figure watches
     it from the start, for the engine alone; the author's view says "not
     monitored", and §14 is corrected.
   - Way out B: the validator refuses a sold figure in a scenario's
     condition; §14 corrected as well.

A third point was open already (spec O107): with a warning and a data loss
on one tick, the prototype's `wait` answers `alert`, because today's wait
looks at alerts first. The recommended order there needs one change in
`live/wait.go`; chunk 20.

## 3. The probes

**How.** A prototype of the gate, `figures`, `tools`, averages, the hold,
the told loss and the compact history, driven by tests through
`session` and `live`. Unless said otherwise the game is a six-box cloud
scenario with the setup shortened to two hours, prices and fees left out.
"**Goes on identically**" means: saved at each game midnight, through the
files as the live server does, loaded, and played on beside the game never
reloaded; at each comparison the state's hash and the player's documents
(state, actions, alerts, holding rules, averages, alert log, notices, every
figure's history) are equal. Between midnights there is no snapshot, so the
engine's state alone was saved and restored at chosen ticks, then stepped
400 times beside the original, comparing the state and the last tick's
results.

**What none of them proves:** the cost per tick with tools running (M2),
prices and fees, the real scenario block, the API and the screens.

### 3.1 Resident memory

- **Tried:** a tool on the gateway (2 GB) watching six boxes, with the
  master spec's load (512 MB, and 64 per box), then with 400 per box;
  cancelled four hours later. Then a host on a site cut off, seen by a
  player who is there.
- **Seen:** at the setup's end the box goes from 512 to 1408 MB, its free
  gauge from 25 to 69 %; cancelled, it is back at 25 %. With 400 per box it
  asks 3424 MB: the box restarted without end, down 14 400 s of 14 400, the
  tool never read anything, and cancelling brought it back within 3
  minutes. State restored in setup, at its end and out of memory goes on
  identically.
- **For chunks 5 and 12:** the memory gauge of a host cut off drops from 14
  to 6 % unless `figures` takes the resident memory from the flow's input;
  a tool's calls must be inserted at the tool's rank and not added when
  ready: with two setups ending in the other order, a restored game's
  results differed two hours later (its saved state did not).
- **Does not prove:** that these loads are a good choice for the player.

### 3.2 The compact history

- **Tried:** a value and a state byte, 5 bytes for a sold figure and 9 for
  the others, a ring only once monitored, matched by name; the largest
  scenario (`caps`, 183 figures), alone and with 807 made-up sold figures:
  990, all full over 14 days.
- **Seen:**

  | | Game in memory | Snapshot |
  |---|---|---|
  | today, 183 figures | 105 MiB | 60.1 MiB |
  | compact, 183 figures | 34 MiB | 32.0 MiB |
  | compact, 990 figures | 113 MiB | 109.6 MiB |

  Under 128 MiB, accepted, read in 0.11 s and loaded in 0.07 to 0.08 s. The
  existing history, snapshot and replay tests pass with exact values, once
  adapted to the new storage.
- **Mind:** writing holds the snapshot in memory as well, about 110 MiB
  more for that moment: about 223 MiB in all. M5's "at most 200 MB" holds
  for what the game keeps, not for that peak; chunk 9 should say which it
  measures.
- **Does not prove:** the figure for a large scenario with sites: `caps`
  has none, and a free figure takes 9 bytes. All 990 as free figures would
  not fit.

### 3.3 The growing list

- **Tried:** `v04-reference` without its UPS; one ordered in play and
  installed on day 6, a rule on its status, then the office cut off;
  the same with the UPS replaced by a second one.
- **Seen:** `part-1.status` joins at the list's end at the first minute;
  its history starts there; its rule fires and follows the outage. Eight
  midnights reloaded: goes on identically, compared every 8 hours. Replaced,
  the part keeps its name and its figure, and no new one joins. With the
  growth left out of loading, the snapshots after it are refused and the
  game is replayed whole: slower, not wrong.
- **Not tried:** a site without the sensor (the part must bring no figure);
  two parts in one game; **a part that is gone**, which chunk 26 must hide:
  replacing one does not remove it, and no way to remove one was found; the
  stream and the screens.

### 3.4 Averages

- **Tried:** averages over 5, 15 and 60 minutes, on a sold and on a free
  figure, against the plain mean of the history's readings, over two days
  with a restart, a cancelled tool and one bought again; rules set in the
  middle of a minute.
- **Seen:** 7 499 averages compared, none different; each first judged
  after its full period. Saved in the middle of a period: goes on
  identically.
- **For chunk 19:** rules are also judged when cash moves, in the middle of
  a minute. A reading kept there as well counts a minute twice: 71 averages
  wrong. Keep it at the minute's end alone. A rule set in the middle of a
  minute needs a saved mark that its first minute is partial, or it is
  judged up to a minute early.
- **Does not prove:** the refusals, the decimals and the words.

### 3.5 Moving `meterBox`

- **Tried:** the rule moved into `figures`, feeding the fleet by a command,
  `Fleet.Minute` gone; all of `go test ./...` under `internal/`.
- **Seen:** no golden moved, and none with the rest of the prototype in.
  The tests that failed are those that list what exists: the new actions
  and event in the catalogues, the new packages and type in the ownership table, and
  chunk 2's guard on the order of calls, which must now list the tools'
  group last (chunk 12).
- **Does not prove:** the cost: `make bench` was not run.

### 3.6 The engine-side hold

- **Tried:** the engine lists the rules that hold; the live server used it
  while still working out its own answer, and stopped at any disagreement.
- **Seen:** none, over the tests of `live` and `httpapi`. A critical alert
  drops the speed and holds, still after a restart of the server, and frees
  it once acknowledged, in the same tick; a warning leaves the speed and
  ends a wait.
- **Does not prove:** the real level field: a rule's id stood in for it.

### 3.7 The told data loss

- **Tried,** in the live server: a deletion the player is told about, two
  on one tick, a silent one, with an offer, with a critical alert, with a
  warning; during a run at ×10000 and a "run until"; then, on the engine
  alone, ransomware and a region's outage with and without loss.
- **Seen:** the speed drops to ×1 on the loss's tick, once; it holds
  nothing, and any speed is accepted at once; the "run until" ends; a
  `wait` answers `data_loss`, still after a restart of the server. The
  silent loss changes nothing. A critical alert comes first and holds; the
  loss comes before the offer. Ransomware and the region's loss stop a run
  too, once for two notices; the outage without loss does not.
- **Not tried:** an array lost with its disks; the author's path.

### 3.8 A provider's outage as a scenario event

- **Tried:** the event at a fixed time, in a window, at random in the
  background and on a condition; a shorter outage inside a longer one; one
  over midnight; a region's outage beside it.
- **Seen:** each timing fired. The service's figures and the check stop and
  come back by themselves; what a bought tool also reads goes on. The
  shorter one has no effect. No notice. The region's outage does not reach
  the provider: the check then answers "no answer". Reloaded in the middle
  of an outage: goes on identically.
- **Does not prove:** an outage of one product among several, or a product
  a region's outage reaches: the prototype has one provider.

### 3.9 Reloaded after cancelling a tool an alert uses

- **Tried:** two tools bought, five rules set, both cancelled while rules
  fire, one bought again elsewhere; five days, four midnights, compared
  every hour, with today's check of a loaded rule and with design §3.1's.
- **Seen:**

  | Check on load | Snapshot used at the four midnights | Differences |
  |---|---|---|
  | the figure is monitored (today) | yes, **no, no**, yes | none |
  | the figure exists (design §3.1) | yes, yes, yes, yes | none |

  A refused snapshot does not lose the game: it is replayed whole from its
  actions, slower. After the cancelling, the firing rules stay firing and
  the critical ones go on holding.
- Restored at ten chosen ticks, in setup, mid-minute, dark and cancelled:
  goes on identically.

### 3.10 Across sites

- **Tried:** `v04-reference`: the application at the office, the database
  in a shared rack, the player at the office. The rack's network cut by day
  and at 2:30 at night, the office's network cut, the office's power cut
  for four hours. A tool on either box, or a service.
- **Seen,** with the design's rule (host up, network open between host and
  box, box up):

  | Cut off | Tool on the application | Tool on the database | Service on both | Outside check |
  |---|---|---|---|---|
  | the rack | the database's stop, the application's arrive | the application's stop, **the database's arrive** | the database's stop | no answer |
  | the office's network | the database's stop, **the application's arrive** | the application's stop | the application's stop | no answer |
  | the office's power | all arrive until the UPS is empty, then all stop | the same, but the database's arrive throughout | the application's stop | no answer once dark |

  In bold, §2's first point. All come back by themselves. At 3 a.m., with
  no customer, the check says "no answer" while the journey's error rate
  has nothing to measure. Reloaded with cuts, one over midnight: goes on
  identically.
- **For chunk 12:** the flow's own reach asks about the called box's site
  alone; with it, a tool on a site cut off goes on reading the other sites.
  Ask about both ends. The tool's own request must be marked as coming from
  inside, or its site's cut stops it.
- **For chunk 11:** the flow offers a box the calls that cannot reach it.
  Counted, a database cut off shows 72 requests a second; they must be left
  out, and it shows 0.
- **To say in chunk 12 or 18:** with two tools on one box, one stopped and
  one still in its setup, "the best answer wins" does not say which is
  best. The prototype answers "stopped".
- **Does not prove:** a third site, or the same with three or more boxes on
  one.

### 3.11 The pause of the largest snapshot

- **Tried:** the live server on `caps` with 14 full days, five game
  midnights a run at ×1, ×1000, ×10000, ×1000, ×1; the longest time a tick's
  batch took, and the slowest answer to a read of the state, asked
  every 5 ms.
- **Seen,** longest batch per midnight, runs in the order made:

  | Run (local time) | Load, 1 min | Variant | Longest batch |
  |---|---|---|---|
  | 1 (13:03) | 2.6 to 3.4 | today, 183 figures | 204 to 216 ms |
  | 1 (13:04) | 2.4 to 3.1 | compact, 990 figures | 341 to 507 ms |
  | 2 (13:05) | 2.3 to 2.7 | today, 183 figures | 268 to 289 ms |
  | 2 (13:06) | 2.2 to 2.9 | compact, 990 figures | 391 to 434 ms |
  | 3 (13:07) | 1.6 to 2.1 | compact, 990 figures | 290 to 309 ms |
  | 3 (13:08) | 1.4 to 1.7 | compact, 183 figures | 93 to 106 ms |
  | 3 (13:09) | 1.4 to 1.7 | today, 183 figures | 212 to 327 ms |

  Runs 1 and 2 shared the machine with other tests: a rough mark. Run 3 is
  the one to quote. About 80 % of the pause is writing the file and waiting
  for the disk, which the game does while holding its lock: a read of the
  state waits as long as the batch. The speed makes no difference.
- So the largest game that monitors everything pauses about 0.3 s once a
  game day, 0.1 s more than today; one that monitors only the free figures
  pauses half as long as today. At ×10000 a game day lasts 8.6 s, so it
  comes back that often.
- **Way out, if the owner finds it felt:** write the file outside the lock,
  which leaves about 0.06 s. Not tried.
- **Does not prove:** what a person feels, the VPS's disk, nor a game with
  tools running: the 807 figures are made up.
