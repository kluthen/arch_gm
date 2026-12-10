# v0.4 — owner review register

Status: opened 2026-12-10 on branch `v0.4-prep` with the
[master spec](master-spec.md) draft. **Answered by the owner on
2026-12-10:** every call W1–W23 agreed, O24–O28 ruled (D296–D300),
saves owe nothing to the past until v1.0 (D302); O31, O32, O34 ruled
(D303–D305), O33 and O35 (D306, D307); W24–W25 ratified as they stand
(D309). W26–W29 (the design set's spec questions, D310–D313) were
answered afterwards under the same delegation, for your review; none
changes the game. W31 (the roadmap's renumbering after the new v0.7,
and its working terms) W32 (v0.7's points you left to me) and W33 (flavour news's shape) are calls made in your stead on the same day,
as is W34 (three points from wave 1's preflight, D324–D326), W35
(wave 1's chunk owners' calls where the spec was silent, D336–D340),
and W36 (wave 2's preflight: the shop's state, two spec gaps and 17
readings, D342–D345; its two Revisions signed off on 2026-12-10, G14,
D350), and W37 (wave 2's chunk owners' calls, D353–D359), and W38
(wave 3's preflight: four spec gaps, the captures' choices and the
STABLE revisions forced at the sync, D360–D365), W39 (chunk 12's stop,
D366–D369), W40 (wave 3's chunk owners' calls, D371–D376) and W41
(wave 4's preflight: forced STABLE revisions, the capture's calls, the
spec's wording and the contract's version, D377–D380).

You gave eight rulings on 2026-12-10 (spec D260–D267) and asked for the
rest to be decided autonomously: "take the recommended option on
anything not ruled, log each such call". This page lists every such
call, ranked by how much it matters and how costly it is to undo once
code exists, then the questions that stay yours.

**How to answer.** For each item: *agree*, *change to …*, or *discuss*.
Each item names its decision (`spec D#` in
[../../decisions.md](../../decisions.md)) and where the master spec
(MS) states it.

**Reversal cost** — *low*: a parameter or a paragraph; *medium*: a
module or a screen reworked, tests regenerated; *high*: pervasive in
the code, expensive after the first build waves.

## 1. Your rulings, as recorded

| Ruling | Decision | MS |
|---|---|---|
| Lean scope, built roomy; a GM skill for hardware entries | D260 | §2, §7, §15 |
| A lost disk without RAID is an outage only | D261 | §8.3 |
| Preset `modern` by default, `harsh` available; the cost table easy to tweak per scenario | D262 | §7.4, §7.5 |
| The player's time is free; location tracked; remote hands per site; who acts, in order | D263 | §9 |
| Install and retirement dates on demand; the hardware catalogue and the asset inventory | D264 | §7, §8.1, §12 |
| Unsourced rates as marked tuning assumptions | D265 | §7.6 |
| O22: the richest models in v0.4's reference; plumbing mine | D266 | §17.1 |
| O23: the narrow reading, a "more" control | D267 | §11 |
| O30: the player character is part of v0.4, a versioned document cited from both trees; a board meeting milestone on the roadmap, candidate and unscheduled | D293, D294 | §2, §3, §20, §21 |
| Reworded scenarios: committed saves carrying the old words are re-recorded, not preserved | D295 | §2, §20 |
| O24: the shop's three marks, as proposed | D296 | §11 |
| O25: `install_part` kept; RAID level the GM's | D297 | §2, §10 |
| O26: shared premises lean, plus a supplier interface (repair tickets to the landlord, ISPs, vendor), the first form of the cloud's support cases | D298 | §2, §12.2, §16 |
| O27: the canonical-JSON atom's corrected wording; the code stays | D299 | §5 |
| O28: the 31 STABLE revisions, contract 0.1.4 a PATCH; every proposal W1–W23 agreed | D300 | header, §5 |
| Saves owe nothing to the past until v1.0 (W1 and W17 kept on merit; a model's numbers may be corrected in place) | D302 | §5, §7.2, §17.1, §20 |
| O35: contract 0.2.0, a save replays under the version that recorded it | D306 | §5 |
| O33: objective kind `push_prospects_lost_at_most`; launch-week's target marketing's | D307 | §15.1 |
| The player character's atoms with the build plan, before any rewording | D308 | §20 item 13 |
| W24 (the player character) and W25 (rule OW) ratified as they stand | D309 | §3 |
| O31, O32, O34: pricing not the player's nor consulted on; every offer binds; the capacity estimate (a slider) with v0.6's monitoring; the board meeting for consultation | D303–D305 | §3, §21 |

## 2. Calls made in your stead, ranked

| # | Call | Rejected | Reversal | Ref |
|---|---|---|---|---|
| W1 | **Everything is an addition:** format 1, `api` 1, saves 1, golden replays unchanged (v0.4's state in one optional section); the API's box `state` and upcoming `kind` become open strings, as the extension points asked; engine 0.4.0. v0.4 does not wait for v0.3's open items | a format 2; new box states | high | D268, MS §5 |
| W4 | **Network gear is part of a site, not boxes on the map;** an unreachable box is one that does not serve, so the flow model does not change, and it shows the player **no data**, like a crashed box: from afar you cannot tell a dead server from a dead switch | switches and lines as boxes (widens the topology and the flow) | high | D271, MS §8 |
| W3 | **The hardware catalogue is data on disk,** one file per model under `hardware/`, read at load (a GM needs no rebuild); a scenario's canonical JSON writes the models it uses in full, so saves never depend on the catalogue; a published model never changes meaning (new id instead) | embedding it in the binary; scenarios naming models without copying them into the save | high | D270, MS §7.2 |
| W2 | **Sites:** `office` and `shared`; one travel time and cost per site, from anywhere; remote hands and a contractor per site, each with a cost or absent. **A box with no site stays a rented cloud box**; a site box is owned: no hosting charge, capacity from its size, no resize in v0.4 | a travel matrix between sites | medium | D269, MS §6 |
| W9 | **A part's status is known only on an attended site** (you there, or remote hands) **or through a hardware sensor** the GM grants (the RAID controller's and UPS's own alerts), never shown as "working" when not known. Install and retirement dates always in the data, behind "more info" in the UI | statuses always shown | medium | D276, MS §12 |
| W8 | **Six actions:** go on site, order a part (into the site's spares), swap a part (from the spares), install a part (O25), rebuild an array, open a repair ticket (ISP, landlord, or the vendor under a support contract); a `by` parameter names who acts, the server giving each option's delay and cost; repair clocks in business or all hours. A remote restart of an unreachable box fails with a notice; a restart does not fix a dead part | a `diagnose` action; swapping straight from an order | medium | D275, MS §9–§10 |
| W5 | **One failure draw per part, at install,** walked over the model's failure rate by age band; a swap draws anew on its own stream; nothing redraws in v0.4; a GM may also script a failure | a draw every tick; integer hazard tables | medium | D272, MS §8.2 |
| W6 | **Rebuilds are yours to start** (remotely possible); they last capacity ÷ rate (a 4 TB disk ≈ 7.4 h); one draw for an unreadable sector at the start (4 TB read once ≈ 27% at the NAS class; a 4-disk RAID 5 ≈ 62%); a lost array needs its disks swapped then a reinstall (4 h by default); a degraded array is not slower | automatic rebuilds; no URE | medium | D273, MS §8.3 |
| W7 | **Power cuts and network outages are events on a site** (fixed or drawn duration; the background timing gives the rate); everything on the site runs through its UPS; boxes boot when power returns | a site power profile | low | D274, MS §8.4 |
| W10 | **The shop's marks** `shown` / `more` + reason / `hidden`, for models and sizes; an offer effect unlocking models, an event changing a model's price, lead time or mark (a shortage) | — | low | D277, MS §11 (O24) |
| W11 | **Shared premises, lean:** the landlord's network repaired only by ticket; landlord outages as events; carrier-grade NAT, static IP, contended bandwidth and blocklisting deferred | carrying them now | low | D278, MS §2, §6.1 (O26) |
| W12 | **Money:** hardware paid in full at order, no depreciation; travel and interventions when taken; lines and support contracts monthly on the 1st | depreciation over 60 months (no P&L view yet) | low | D279, MS §13 |
| W13 | **Validator:** models resolved, preset covered; the healthy run without hardware failures; every failure the idle run draws listed in the report; warnings (an unrepairable failure, an uncharged size price, a part past retirement, a never-unlocked model, power cuts with no UPS) | — | low | D280, MS §14 |
| W14 | **The GM skill `hardware-catalogue`** with generated `models.md` and `kinds.md`, a template and `archgm hardware check`; the game master may write `hardware/` | — | low | D281, MS §15 |
| W15 | **The starting catalogue:** ten models (three disks, a PSU, a switch, a UPS, three internet lines, a support contract), numbers from the research, unsourced rates marked | — | low | D282, MS §7.6 |
| W16 | **O22's plumbing:** the canonical-JSON fuzz is seeded against the real registry; the stand-ins stay for unit tests | growing the stand-ins | low | D283, MS §17.1 |
| W17 | **The canonical-JSON drift:** the code is right (fields added after v0.1 written only away from their default, so old hashes hold, as the parent rule atom says); the specification atom's sentence is corrected (O27) | changing the code (every committed save would fail its hash) | low | D284, MS §5 |
| W18 | **`flow.Minute` removed** (dead code); its two intent links move to the sim's minute sums | — | low | D285, MS §5 |
| W19 | **Budget and scenarios:** a v0.4 reference within 5 µs a tick; three new scenarios (the office server, the power cut, the coworking space) | — | low | D286, MS §15, §17.3 |
| W20 | **Personas unchanged,** one tension added (a disk failing by a draw); **v0.2's access model stands** | — | low | D287, MS §3, §18 |
| W21 | **The UI's v0.4 additions,** designed by ux-writer before any build chunk | — | low | D288, MS §16 |
| W22 | **The independent review's fixes** (REJECT on two gaps, two rule breaks, all fixed): an internet line's failures counted in outages a year; every repair, including a resolved ticket, draws anew; a rebuild counts as running to its scheduled end, so the listing never reveals a loss; **a remote restart of a box that cannot answer says "could not reach" whatever the reason**, keeping dead and unreachable alike; the order of hardware events within a tick; on shared premises the network is the landlord's and a UPS the player's | a restart telling a dead box from an unreachable one | low | D289, MS §6.1, §7.3, §8.2–§8.4, §10 |
| W26 | **What the player view gives the design:** each part's model facts; a UPS's `battery_ends`; work in progress on a box (rebuild, reinstall, boots: a boot you did not start only where known); a swap waiting for your arrival; no "go back elsewhere"; a `hardware_rev` counter so the UI re-reads only on changes you can know; where you started; segments' customers at start for "keep 8 of your 10" | the UI deriving any of them | low | D310, MS §12.3 |
| W27 | **Actions, notices, the shop:** a rebuild or reinstall from afar needs the box reachable and powered, else "could not reach"; notice fields (a rebuild's failure cause, model, supplier, part); "no data" rules on hardware observables; one shop per game with each model's sites; `more` sizes in the shop, not the resize listing | refusing in the listing (would leak reachability) | low | D311, MS §12.3 |
| W28 | **Costs and suppliers:** an owned box shows as `owned` in costs; service fees as monthly rows; four result totals; tickets free (`included`); `about` an optional choice; suppliers and tickets kept all game; a known incident set at the clock's end, closed when the outage ends | — | low | D312, MS §12.3 |
| W29 | **Three more design questions:** the briefing shows each site's travel, remote hands and contractor (from the scenarios listing); a ticket's expected time on opening; a known incident's final status stays "known incident"; the UI re-reads the state whenever a visible boot ends | — | low | D313, MS §12.3 |
| W30 | **Three points from the player character's ingestion (G2):** OW3 is the exception to OW2: a customer count above the start is set only when an offer can bring it (an added objective, a named deal), as A7 already says; A3's guidance follows. An offer's added objective is worded "keep at least" or "reach at least" by whether its count is above the segment's start (new audit row A14; the objective's `floor` field). `mrr_at_least`'s intent reads "keep a level of recurring revenue, or reach one through a deal" | A3 as first written ("never above the start", which would forbid the deal objectives offers already add) | low | D315–D317, MS §12.3 item 19; [player-character.md](../../player-character.md) §6, §7 |
| W31 | **The roadmap after the new v0.7** (random events, competitors, the news feed: your ruling D318): the versions after v0.6 move up by one, scaling out v0.8 to security v0.14; older records keep their numbers, read through the roadmap's table. Working terms: *random event*, *minor incident* (the trade's word for your *mishap*), *minor offer* (not *business opportunity*), *competitor*, *news feed*, *publicity* and *press coverage* | a fractional number (v0.6.5); *mishap* as the term | low | D319, D322; [roadmap](../../../docs/roadmap.md) "Inserted at v0.7"; [lexicon](../../../docs/lexicon.md) |
| W32 | **v0.7's three delegated points** (your rulings D328–D330: the name, the d6, a roll every 2 to 3 days): a competitor's incident is **news only**, its customers looking elsewhere a later lever; **quiet periods:** no random event within 48 h of an event the GM declares felt, nor in a quiet window the scenario sets, the roll dropped whole (news included), not moved; a scenario may lengthen the gaps, never shorten them; **placeholders** from a closed list (competitor, part, amount, site, segment), filled when the event lands | competitors' customers moving to you in v0.7; moving a dropped roll; one whole text per variant | low | D331–D333; [roadmap](../../../docs/roadmap.md) v0.7 |
| W33 | **Flavour news's shape** (your ruling D334: one a day, no effect): text-only entries of their own kind in the shared library, so no effect is possible; their own seeded stream, never shifting another draw; switchable per scenario; dropped in quiet periods like random events; never about the player's company; whether the feed marks them apart is left to the v0.7 design | flavour news running through quiet periods | low | D335; [roadmap](../../../docs/roadmap.md) v0.7 |
| W34 | **Three points from wave 1's preflight:** the four hardware registries' entries get a static implementation from the start (the data the spec states for each kind), so the registry's completeness rule stays as it is; the launch objective's view fields (`of`, `floor`, starting customers, the push mode) are built in wave 1, before their view atoms (G3), the sync reporting that gap as expected; resolved models written inline in canonical JSON, and the game image's command naming `/game/hardware` | relaxing the completeness rule; ingesting the view's item 19 alone ahead of G3 | low | D324–D326; [build-plan.md](build-plan.md) chunks 1, 2, 4 |
| W35 | **Wave 1's chunk owners' calls where the spec was silent**, confirmed into the spec: a model file's fields (every kind field required, whole numbers where counted, clocks of 1–720 hours, durations in days, either preset alone, "source or assumption" per model), best effort read as three business days; a missing `hardware/` an empty catalogue, a bad model file left out with a warning, an override replacing a field whole; the launch objective's end, when its period is "announced" (never, for a push not announced: "over the launch"), an offer may add one, the A7 warning silent when an offer can add customers. **Two corrected:** site ids share one namespace with boxes, segments and parts (chunk 9), since an action names its target by id alone; a model's default `shop: shown` is not written into canonical JSON (chunk 7) | a site namespace of its own; a target kind in the action body | low | D336–D340; MS §5, §6.3, §7.2–§7.4, §9.3, §14, §15.1; [build-plan.md](build-plan.md) chunks 7, 9 |
| W36 | **Wave 2's preflight, confirmed into the spec:** the shop's state inside the one hardware section (as MS §5 says; the plan had given it its own); a size marked `hidden` joins a box's resize list when an accepted `unlock_sizes` names it, a `more` one never; service fees counted in the billing notice's `expenses`; and 17 points the spec left silent: the part list's order, a generation counting from 0, a 365-day year, which `cause` a down box shows first, the UPS full at each cut, overlapping cuts keeping the later end, a crashed box booting when power returns, drawn durations in whole seconds, `catalogue_change` always firing, site boxes never metered, the service fees' order and subject, the result's hardware totals absent without hardware. **Signed off 2026-12-10 (G14, D350):** the resize rule and the billing notice's wording take the two changes above | a shop section of its own; a separate `service_fees` field on the billing notice; `hidden` sizes never unlockable | low | D342–D345, D348; MS §5, §8.2, §8.4, §11, §12.3, §13, §14; [build-plan.md](build-plan.md) chunks 5–8, G14 |
| W37 | **Wave 2's chunk owners' calls where the spec was silent.** Confirmed: a battery full only for a cut from mains; boxes boot on power's return only where the site was off (on battery they never lost power); a UPS replaced during a cut acts from power's return; a site with no switch counts as internally connected; a site box serves only if every caller reaches it; a price, lead time or reason changeable on any model. A part the player installs is named `part-1`, `part-2`… **Changed:** **a cloud box no longer stops when a box calling it sits on a site cut off** (such a request never exists, since the site's first box already fails it): only the callee's site is checked (chunk 12); **an unreachable box that is up reads idle, not "no data", to a player who can reach it** (on its site, behind a dead line), "no data" coming from the player's reach alone; customers' Apdex and error rate unchanged (chunk 12); a line's fee is its price when subscribed, so a line installed after a price change pays the new price, and its fee names its site (chunk 9); a size marked `shown` is the same as no mark and not written, as for models (chunk 9); an offer unlocking models names them by label; a `hidden` size stays out of the shop until unlocked (chunk 13) | a cloud box stopping for an unreachable caller; "no data" whenever a box does not serve; fees always at the scenario's price | low | D353–D359; MS §5, §8.4, §8.5, §10, §11, §12.3, §13; [build-plan.md](build-plan.md) chunks 9, 12, 13, 14 |
| W38 | **Wave 3's preflight.** A line subscribed in play **pays from the first 1st after the ISP installs it**, not before (ISPs bill from activation). While travelling, the player can still do a swap **on the site they are heading to** (it applies on arrival, at no extra cost), never on another; a swap no one can do is not offered. A ticket's clock runs on **its part's site's office hours**, and a supplier shows each covered site's hours. Ids: suppliers `isp:isp-pro`, `landlord:office`…, tickets `ticket-1`…; an action with no `by` takes the default doer; orders keep the price and delay of the day placed. **Four intent revisions forced at the sync under your go for v0.4** (as in wave 2): site and part ids in the shared namespace and a size's `shown` mark not hashed (Contract 1), `hardware_rev` on the stream frame (Contract 7), and the "no data" rule worded as D356 already ruled (a box the player cannot reach reads no data for every minute that ends while unreachable) | fees from subscription; redirecting a trip; one set of hours per supplier | low | D360–D365; MS §9.2, §9.3, §10, §12.2, §12.3, §13; [build-plan.md](build-plan.md) chunks 9–13 |
| W39 | **Chunk 12's stop.** The hardware sensor is granted **site by site**, a site's `sensors: [hardware_health]`, so a scenario can watch its office and leave a rack unwatched; an addition to format 1, no scenario's hash moves. The validator judges a scenario on the real values, not on what the player can see; the omniscient view too. **The boot after your swap shows even when a contractor did it** (a flag in the box's state). A part you install during play gets no `status` to alert on in v0.4 (its box's array and its site's power stay watched; open question O45 for later). **Six intent revisions at the sync, two of them STABLE atoms forced under your go for v0.4** (the scenario value and its canonical JSON gain the site's `sensors`), none in the Contract | one block-wide `hardware.sensors`; the boot shown only where the site is known | low | D366–D369, O45; MS §6.2, §7.4, §12, §12.3; [build-plan.md](build-plan.md) chunks 12–15 |
| W40 | **Wave 3's chunk owners' calls where the spec was silent.** Confirmed: a trip is under way once accepted (one a tick); an arrival stops a batch of ticks, never the speed; a rebuild reads the first healthy disks and, with several new disks, lasts the longest one's copy; a reinstall shows as a box action ("started", with its end), a rebuild by its own notice; a spare or a place promised to a waiting swap is not offered twice; a ticket's cost reads "included"; a "known incident" ticket still counts as open; a site with no hardware sensor has no hardware alert values, even in the omniscient view (the author's); **if a disk dies during a rebuild on a site you can see, the array shows lost at once, but the "rebuild failed" notice still comes at the rebuild's planned end** (so the action list never moves early). **Changed:** the state records an available action by its name, so adding an action no longer changes saved games' fingerprints (one last re-record of the `offers` test game, chunk 14); an install of an internet line with a doer named is refused on every site, not just some (chunk 13); **only the ISP's and the landlord's tickets turn into "known incident" during a network outage**, a hardware vendor's ticket on a working disk closes "no fault found" (chunk 13); action list entries for a part read "Disk d1 of App server", not "d1" (chunk 13) | the notice at once on a watched site; a fixed number per action; a vendor's "known incident" | low | D371–D376; MS §5, §8.3, §9.1, §10, §12, §12.2, §12.3, §13; [build-plan.md](build-plan.md) chunks 13, 14, 17 |
| W41 | **Wave 4's preflight.** The view's v0.4 fields are now declared intent (G3 done). **Four STABLE atoms forced under your go for v0.4:** the player view may now show, on a site box, a rebuild, reinstall or boot under way (before, only your own action), and gives each segment's customers at the start; the scenarios listing gives the sites and where you start; the costs block shows site boxes as owned and a row per service fee, the monthly total counting them; `archgm bench` takes `--hardware`. Five internal (ARCH) atoms follow at the sync. The capture's own calls stand: a boot's start is when the box began restarting; the service fees row only with hardware; the author's view shows whether a rebuild's unreadable-sector draw hit. The spec now says what the build does: everything waiting for your arrival (swaps and installs) shows on your trip, only a swap marks its part; anything you can know of the hardware refreshes the screen. **The contract stays 0.2.0:** the view's widened "hidden" rule only touches site boxes, which only v0.4 has, and v0.4 is not released (a strict reading would make it 0.2.1) | contract 0.2.1; the capture's calls the other way | low | D377–D380; MS §12, §12.3; [build-plan.md](build-plan.md) chunks 13–15, G3, G8 |
| W23 | **Five points from the declared-intent ingestion:** remote hands attend their site all the time, free, and charge per swap or install; only swaps and installs need hands; a ticket on a part that has not failed closes "no fault found"; service fees skip the start's month, like recurring expenses; a call crosses only the caller's and the callee's sites | remote hands charged for attending | low | D290, MS §6.1, §8.5, §9.2, §13 |
| W24 | **The player character** (your request after the big-deal playtest): the technical co-founder of a small software company; runs the platform, pays for it, **approves every offer** (a founder-shareholder's agreement, as the engine's binding accept/decline already is), may tell the business the platform has headroom; sales, marketing and pricing are not theirs. Term *player character*, not *persona* or *player role* | a hired CTO (no say on deals); the term *player role* | low | D291, MS §3, [player-character.md](../../player-character.md) §1–§5 (O31, O32, O34) |
| W25 | **Objectives worded by rule OW:** only what is the player's; a customer count is a floor ("keep N of your M"); growth only through an offer they approve; others' targets attributed. Audit: 13 mismatches (UI words, catalogue guidance, a validator warning, three scenarios' briefings, the GM's template and skill), proposed rewordings, nothing edited yet | — | low | D292, MS §2, §20, [player-character.md](../../player-character.md) §6–§7 (O33) |

## 3. Where the spec departs from `docs/`

- The roadmap's per-site traits "cooling" and "physical risk", and its
  parts memory, RAID controller and air conditioning, wait (your
  ruling D260); so do theft, fire and correlated failures.
- The research's site `power_profile` is not taken: power cuts are
  events with a background timing (W7).
- The research's `diagnose` and `restore_from_backup` actions are not
  taken (W8; restore is v0.5's); `remote_hands` is a doer, not an
  action.
- The research's integer ppm hazards and fixed-point logarithm are not
  taken (W5).
- The roadmap's shared-premises items beyond the landlord's network
  wait (W11, O26).

## 4. Questions that stay yours

- O24–O28: ruled on 2026-12-10 (D296–D300).
- O31, O32, O34: ruled on 2026-12-10 (D303–D305): pricing not the
  player's nor consulted on; every offer binds; the capacity estimate
  with v0.6's monitoring.
- O35: ruled (D306): contract 0.2.0.
- O33: ruled (D307): objective kind `push_prospects_lost_at_most`.
- The player character's atoms with the build plan (D308).
- **Your sign-off on wave 1's intent revisions** (D323, gate G13):
  twelve changes to settled atoms the wave 1 preflight proposed after
  the plan's approval (P1–P6, P8–P13: the registry count, the game
  image, the canonical JSON, the scenario and state entities, the
  `--hardware` options, the launch objective's mode, warnings and
  status), listed in the plan's chunks 1–4 Revisions lines. The chunks
  go ahead; the sync applies only what you sign off.

- Carried, not v0.4's: O6 (v0.6), O7 (v1.0), O12, O13, O21.
