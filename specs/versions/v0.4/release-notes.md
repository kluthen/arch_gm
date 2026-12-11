# arch_gm v0.4: release notes

v0.4 puts the game's boxes on sites and makes them out of parts that
wear out and fail. A box now stands in the office or on shared premises
(an incubator or coworking space). Each box holds disks, alone or in a
RAID 1 or RAID 5 array, and one or two power supplies. Each site holds
its switches, its internet lines and perhaps a UPS. Parts fail by a
draw at install, on the game master's failure-rate preset (`modern` or
`harsh`). Power cuts and network outages are events on a site. The
player is somewhere: on site, or travelling to it. Repairs are made by
the player, by remote hands, by a contractor or by a supplier: go on
site, swap a part (from the spares, an order, or the vendor under a
support contract), rebuild an array, or open a repair ticket with the
landlord, the ISP or the vendor in one place, the supplier interface.
The hardware catalogue is data the game master owns, and the player
has an asset inventory and a shop. v0.4 also writes down the player
character, the technical co-founder, and words the objectives by it.
The UI, the CLI and the API show all of it. The scenario format, `api`
and the save format stay at version 1: everything v0.4 adds is an
addition (master spec §5).

The release gate ran on 2026-12-11 on `v0.4-rg`, cut from `main` at
5dac27c after wave 6 merged, under the owner's go for the whole of
v0.4. Still to come, all the owner's: the end review (G8), the earlier
versions' items (G9), and CI on GitHub once `main` is pushed (G10). See
"Not done" below. The owner asked for `main` to be pushed after this
gate. The merge of `v0.4-rg` into `main` is the driver's.

## How to play

As in v0.3 (Go 1.27.5 and Node 26 on the host, or the development
container; `make check-env` says what is missing):

```sh
make build                 # the UI, then bin/archgm with it inside
bin/archgm serve           # prints the address to open
```

The scenarios folder now holds seven. v0.4 adds three:

- `office-server`: an ageing mirrored pair in the office, whose first
  disk failure is silent to a player who does not watch.
- `power-cut`: the office's power, and what a UPS buys.
- `coworking-space`: the landlord's network outage, a repair ticket,
  and a second site.

The four earlier scenarios are still there. `first-server`,
`launch-week` and `big-deal` are reworded for the player character;
`launch-week` is now judged by the prospects its marketing push loses
and by the shops lost unhappy (D402, D404). `two-time-zones` is unchanged. The game image
(`docker build -t arch_gm .`) is run as in v0.3; it ships the seven
scenarios and the hardware catalogue (`hardware/`).

## What v0.4 adds

- **Sites** (MS §6): `office` and `shared`, with their local time,
  business hours, travel time and cost, remote hands and a contractor.
  On shared premises the network is the landlord's: the player may not
  swap it and can only ticket it, and the rent covers its line (D349).
- **The hardware catalogue** (MS §7): ten starting models under
  `hardware/`, one file each, checked by `archgm hardware check`. A
  scenario's canonical JSON writes the models it uses fully resolved.
  The `modern` and `harsh` failure-rate presets.
- **Parts and failures** (MS §8): one failure draw per part at install,
  walked over the model's failure curve; arrays that degrade and rebuild
  (with the chance of an unrecoverable read error during a rebuild);
  power cuts with and without a UPS; network outages; whether a box can
  be reached, from power, switch, line and site. A lost array is an
  outage only; data loss is priced in v0.5.
- **The player's location and who acts** (MS §9): the player on site
  acts at once; otherwise remote hands act at once; otherwise the player
  travels first. Each doer applies at its own instant.
- **Six actions** (MS §10): `go_on_site`, `order_part`, `swap_part`,
  `install_part`, `rebuild` and `open_ticket`. Protection is bought
  during play from the spares: a second power supply, a UPS, a second
  switch or line.
- **The shop** (MS §11): models and sizes marked `shown`, `more` (with a
  reason) or `hidden`; offers that unlock models (`unlock_models`); a
  shortage event (`catalogue_change`).
- **The player view, API, CLI and stream** (MS §12), grown by addition:
  sites, the player's location, the asset inventory, the shop,
  suppliers and their tickets, service fees among the upcoming payments,
  the hardware observables (`hardware_health`, granted site by site),
  and an omniscient hardware block. A box's state and an upcoming
  payment's kind are open strings.
- **The supplier interface** (MS §12.2): repair tickets with the
  landlord, the ISP or a support vendor, each on its own clock across
  weekends, closing as resolved or "no fault found". A ticket opened
  during a landlord's known outage is closed with it.
- **Money** (MS §13): hardware paid for at order, service fees on the
  1st, travel and contractor costs.
- **The validator** (MS §14): models resolved and the preset covered, a
  refusal for each misplaced part or site, and new teaching warnings:
  a part past its retirement, cuts with no UPS, an unrepairable part, a
  hidden model, a customer count asked above the start, a push
  objective met in the idle run.
- **The player character** (MS §3, [player-character.md](../../player-character.md)),
  with the objective wording rule OW applied. The UI words objectives as
  floors and attributes targets that are not the player's. The
  catalogue's guidance to the game master follows OW, and a validator
  warning catches a customer count asked above the start. The new
  objective kind `push_prospects_lost_at_most` judges launch-week.
- **The UI** (MS §16, the design set frozen in `ui_ux/versions/v0.4/`):
  the Site tab, a box's hardware with its parts and repairs, the repair
  ticket form, the Suppliers drawer, the shop's order form, the hardware
  notices and money, sites on the map.
- **The game master and the playtester** (MS §15): the skill
  `hardware-catalogue` with its generated `kinds.md` and `models.md`;
  `scenario-writing`'s tuning notes split by topic, with
  `tuning-hardware.md` and a v0.4 example; the player reference and
  catalogue regenerated. The three scenarios above were each playtested
  viable and won on the first game.
- **Tests:** nine new short golden cases (`hw-doers`, `hw-line-ticket`,
  `hw-order`, `hw-power-cut`, `hw-power-cut-ups`, `hw-rebuild`,
  `hw-rebuild-ure`, `hw-shortage`, `hw-switch`). A v0.4 reference
  scenario (`v04-reference`) with v0.3's richest customer models
  (`bass`, `remembered_hazard`, anniversary billing, an offer with
  requirements) on sites and hardware. The canonical-JSON fuzz is now
  seeded against the real registry.
- **Carry-overs:** `flow.Minute` is removed and its intent links moved;
  the canonical-JSON atom's wording is corrected.
- **The engine reports 0.4.0** (01fc500): `archgm version`, and the
  `engine` field of new saves and validation reports. The contract
  stays at 0.2.0 (spec D380), for the owner to confirm at G8.

## Measured figures

Machine: armenelos, AMD Ryzen 5 PRO 8640HS. Go 1.27.5 (linux/amd64,
`GOAMD64=v1`). 2026-12-11. Targets come from master spec §17.3 and the
build plan's measurements.

| What | Target | Figure |
|---|---|---|
| M1. `first-server`: a tick's mean, and the six-week idle run | v0.1's budget: ≤ 2 µs (ceiling 10 µs); ≤ 10 s | 211.4–214.8 ns per tick; 0.767–0.780 s |
| M2. `v04-reference`: a tick's mean, the eight-week idle run, its full validation | ≤ 5 µs; ≤ 30 s; ≤ 3 min | 1,193.0–1,214.5 ns per tick; 5.77–5.88 s; 24.4 s |
| M3. The UI's bundle (the build's report) | against v0.2's 1 MiB, compressed | JS 498.06 kB (153.67 kB gzipped), CSS 55.75 kB (10.87 kB gzipped); v0.3: 342.34 kB (109.73 kB gzipped) |

For comparison, v0.3 measured M1 at 218.7 ns and M2 (`v03-reference`) at
1,241.5 ns per tick. The wave-by-wave figures are in the
[wave log](wave-log.md).

## The whole-game checks

`make whole-game` passed:

- validate: 7 scenarios;
- replay: 16 saves;
- the whole-game golden set: 8 cases;
- fuzz and bench;
- the game image, which ships `hardware/`;
- `first-server` played to its end in the browser on the image:
  Chromium in 5.7 min, Firefox in 5.8 min.

No re-recording was needed at this gate. Every re-recording during the
build is logged in the wave log with its reason: actions encoded by
name (D372, wave 3), and chunk 23's rewordings under D302 (wave 6).

The final runs: `make e2e` 196 passed, 0 failed, 8 skipped, on Chromium
and Firefox; vitest 722 tests; Go 1,778 tests.

## H1 and H2

**H1, the keyboard-only pass:** passes on the Site tab, the repair
ticket form, the Suppliers drawer and the shop's order form. It passed
after three focus corrections made at this gate:

- a notice's "Open site" or "Open box" moves focus to the tab's heading
  (0ad181a);
- Escape in the Site or Box tab returns focus to the map (ux D210);
- joining a game focuses x1 (ux D211).

ux D210 and D211 were built in d1be4d8.

**H2:** a box that cannot be reached and a box that is down read alike,
as designed: pass.

## The definition of done (master spec §20)

Checked on `v0.4-rg` (35ec0e3) on 2026-12-11. All 13 items are met.

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Format, `api`, saves at 1; earlier golden replays unchanged or re-recordings logged | **met** | the version constants at 1; the 12 pre-v0.4 golden cases changed only in their saves' `engine` line and `offers`' four checkpoint hashes, each re-recording logged (waves 3 and 6) |
| 2 | Sites, parts, arrays, power, outages, reachability, location, doers, repair clocks, the six actions, the supplier interface | **met** | the nine `hw-*` golden cases; the unit tests in `internal/{hardware,sim,view,avail}` |
| 3 | The ten starting models; the check; canonical JSON resolved | **met** | `archgm hardware check`: 10 models valid; the canonical-hardware tests |
| 4 | The shop's marks, `unlock_models`, `catalogue_change` | **met** | the sim, content, avail, view and validate tests; `hw-shortage` |
| 5 | Section 12's fields in the view, the stream and the schema; open strings | **met** | `archgm schema` byte-identical to `schema/*.json` |
| 6 | The validator's additions, with a fixture per finding | **met** | a refusal fixture per stage-3 code; a valid fixture with its report per warning |
| 7 | The skill `hardware-catalogue`, its generated references, the skills updated; CI covers them | **met** | the generated files identical to `archgm catalog`'s output; CI's `generated` job runs `make generate` |
| 8 | The UI's additions from the design, specimens reviewed by the owner, E2E parity extended | **met** | chunks 17–22 and 25; specimens approved (ux D185); `parity.spec.ts` covers a site box's repairs and the Site tab |
| 9 | The three scenarios validated and playtested; the reference within budget | **met** | each validates with its committed report; each playtest viable, first game won; M2 above |
| 10 | The canonical-JSON intent corrected; `flow.Minute` removed | **met** | the corrected atom; only `flow.BoxMinute` remains; `atd check` on the moved links passes |
| 11 | The player character's audit applied; reworded saves re-recorded | **met** | chunks 4, 22, 23, 25; the four scenarios validate; every committed save carries its scenario's current hash |
| 12 | `push_prospects_lost_at_most` built with its words; launch-week uses it | **met** | chunk 4; the UI's words (ux D207); `scenarios/launch-week/scenario.yaml` |
| 13 | The player character ingested as declared intent before any rewording | **met** | f45139e (21 DRAFT business atoms), an ancestor of chunks 4 and 23 |

## Not done

These items wait on the owner. None was done here.

| Item | What it needs | Held by |
|---|---|---|
| G8, the owner's end review | the delegated calls: spec W26–W46 in [review.md](review.md), ux D144–D213; the forced STABLE revisions; the DRAFT business atoms to promote; the contract's version (0.2.0, D380); whether `rule_ui_offers_exactly_the_listing` widens to sites | owner |
| G9, earlier versions' items | v0.3's G6–G9 and H2; v0.2's G9–G13, H1 and H2 | owner |
| G10, CI on GitHub | the owner pushes `main` (asked for after this gate); CI then runs v0.4's merges | owner |
| O45 | observables for parts installed in play | owner, with v0.8 at the latest |
| O51–O55 | the game master's requests from chunk 24: a support contract taken out in play; the hardware sensor added in play; a scripted failure of the original part only; a UPS battery that ages; a landlord's ticket covering its whole network | owner, later versions |
| ISS-001, ISS-004, ISS-005 | Firefox's axe crash (worked around in the E2E specs); no access control on a server exposed beyond loopback; an https origin refused behind a TLS proxy (worked around in the Caddy site file) ([issues/](../../../issues/)) | open |

## Known limits

From master spec §21, and found while building:

- **Not in v0.4:** cooling and heat, correlated failures, theft and
  fire; memory, RAID controllers and the machine as failing parts; RAID
  6 and 10, and changing an array's level; slower degraded arrays; data
  loss (v0.5); other sites and moving between them (v0.11); a travel
  matrix, and travel at night or at weekends; the player's time as a
  cost; depreciation and a P&L.
- **On shared premises:** no carrier-grade NAT or static IP add-on, no
  contended bandwidth, no blocklisted shared IP.
- **In the supplier interface:** no messages, priorities or
  escalation.
- **Observables:** the observable list is fixed at the start, so a part
  installed in play has no status to alert on (D369, O45).
- **Support contracts:** a support contract comes from the scenario
  only (D390). The author's view marks a support model `shown` with its
  price, though nothing in the game buys it (O51).
- v0.3's and v0.2's limits hold.

## Cost of the build

At API list prices, from the wave log's figures:

| Wave | Cost |
|---|---:|
| 1 | $48.14 |
| 2 | $45.39 |
| 3 | $53.87 |
| 4 | $39.74 |
| 5 | $74.67 |
| 6 | $41.34 |
| **Total** | **$303.15** |

The preparation and this gate are not counted.

## The release gate's commits

On `v0.4-rg`, after `main` at 5dac27c:

- 01fc500: the engine at 0.4.0.
- 502c6fe: the spec archive of what was closed (spec D414).
- 35ec0e3: the design frozen in `ui_ux/versions/v0.4/`.
- H1's focus corrections:
  - 0ad181a: "Open site" and "Open box" focus the tab's heading;
  - ac26486: the design's corrections, ux D210 and D211;
  - d1be4d8: ux D210 and D211 built.
- 1c22f2a and 857a823: G11's two follow-ups (ux D212, D213).
- These notes.
