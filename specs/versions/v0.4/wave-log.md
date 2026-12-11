# v0.4 — Wave log

The wave driver's record of v0.4's build: one entry per wave (start,
preflight verdicts, chunks and their figures, the gate, the sync, the
merge). Plan: [build-plan.md](build-plan.md). Authoritative for what
happened; the plan holds what is to be built.

Unlike v0.3, the owner did not renew the per-wave merge delegation
(spec D186; spec D314): each gated wave merges into `main` on the
owner's word. Nothing is pushed.

## Preparation (2026-12-10)

- **Design set:** the owner approved v0.4's specimens, no change asked
  (ux D185, 032be88); the pages move into `ui_ux/versions/v0.4/` at the
  freeze. The delegated calls ux D144–D183 still wait for the owner's
  end review (G8).
- **Build plan** (spec-writer): v1 afcbc92; the owner approved it
  ("it's approved", spec D314, G1); v2 1bdd2fa settles the player
  character's OW2/OW3 tension (D315: OW3 is OW2's exception), adds
  audit row A14 with an objective's `floor` field (D316, chunks 4 and
  22, new gate G12 for ux-writer) and rewords `mrr_at_least`'s intent
  (D317); call W30 for the owner's end review. Open owner question:
  O36 (ux Q66, G6), blocking chunk 8 and chunk 13's line `monthly`.
- **Intent** (documentalist): the player character ingested as 21
  DRAFT business atoms (f45139e), clearing G2; no STABLE revision
  needed.
- **G5:** `v0.4-prep` merged into `main` (493a054); `v0.4-w1` cut from
  it in `/home/bastien/work/arch_gm-wt/v0.4-w1`.

Left for others: ux-writer's G12 (before wave 5) and the stale
"draft" line about the master spec in `ui_ux/README.md`.

## Wave 1 (chunks 1, 2, 3, 4)

Started 2026-12-10 from `main` 493a054.

**Preflight** (documentalist, 0b283d7): no halt. Chunks 1, 2, 3, 4:
PROCEED WITH NOTES. Captures (DRAFT, ARCHITECTURE): W1-a
`module_hardware_catalogue`, `specification_hardware_kind_registries`,
`specification_hardware_directory`,
`specification_scenario_hardware_resolution`; W1-b
`specification_push_prospects_lost_count`. D315–D317 applied to the
DRAFT atoms; A14 is `rule_offer_added_objective_words` (new).

Readings in the captures, for the chunk owners to confirm: resolved
models written inline without `use`; the image's default command
passes `--hardware /game/hardware`; documentation-only registry
entries against `module_registry`'s completeness check.

Proposed revisions P1–P13 of STABLE and REVIEW atoms (registry count,
game image, canonical JSON, scenario and state entities, serve and
author flags, `flow.Minute`, objective modes, validator warnings):
only P7 is already an approved Revision (chunk 3); the rest wait for
the owner's sign-off before the wave sync applies them.

Sent to spec-writer before any chunk: the Revisions lines of chunks
1–4, chunk 4's and chunk 1's Atoms lines, the registry completeness
reading, and chunk 4's view fields ahead of G3.

**Plan v3** (spec-writer, 530a235), before any chunk: D323 puts P1–P13
in the chunks' Revisions lines, all but P7 waiting for the owner's
sign-off (new gate G13; the sync applies only what is signed off);
D324 gives each new registry entry a minimal static implementation so
`module_registry`'s check stands; D325 builds chunk 4's view fields
ahead of G3, an expected gap at the sync, not drift; D326 confirms the
captures' two readings (inline resolved models; the image's `CMD`
passes `--hardware /game/hardware`). D324–D326 are call W34 (G8; numbered W31 on the wave branch, renumbered when main's W31–W33 merged in).
Chunk 1 projects ~286k: its split rule (1a, 1b) applies.

**The owner's go** (2026-12-10): "i've added some work for v0.7, but
otherwise i agree with current plan, you may proceed for the full
v0.4". Read as: G13 signed off (P1–P6, P8–P13 apply at the wave sync),
and the whole of v0.4 to be run through the release gate, each gated
wave merged into `main` by the driver (as D186 did for v0.3). Nothing
is pushed. The owner's v0.7 work (`v0.4-prep`, D318–D322, D327–D335,
W31–W33, plan D321 splitting chunk 15) merged into `main` (9ab4615)
and into `v0.4-w1` (9e44e03, plan v4, the wave's call renumbered
W34).

**Dispatch** (κ = 2): 1a and 3 first; then 1b, 4; then 2.

- **1a** merged (93f57c3, merge 3b312b2): the four kind registries,
  static entries, `CheckComplete` covers them. Calls where the spec is
  silent, for spec-writer at the gate: a part kind's own fields are
  the entry's `Params`; a repair clock's `hours` a whole number 1–720;
  `ure_class` 14–15; `runtime` 1 min–24 h; a support contract
  `PlaceNone`. 1 agent, 36 tool calls, 2.5M tokens in / 29k out, max
  context 103k, $1.59.

- **3** merged (cef0adf, merge 6f675c6): `flow.Minute` removed, links
  moved, the fuzz on the real registry (`FuzzCanonicalRoundTripRegistered`),
  box state and upcoming kind open strings. For the gate: `make
  quality`'s duplication 1.30 → 1.31 % only because dead code left the
  denominator (clones unchanged); M2a's flow-step benchmark no longer
  includes the minute sum. To check at the gate: the UI's fallback on
  an unknown box state or upcoming kind. 1 agents, 67 tool calls, 4.2M tokens in / 30k out, max context 97k, $1.92 at API prices.

- **1b** merged (9b7cda0, merge 11a9fe9): `internal/hardware`, the ten
  models, `archgm hardware check`, the image's `/game/hardware`. The
  image's server cannot start until chunk 2 gives `serve` its
  `--hardware` (no image check before then). Uncaptured detail settled
  by the driver and sent to documentalist: `hardware` takes the reader
  as an argument (`scenario.ReadRaw`, passed by `cli`'s
  `loadCatalogue`), so `scenario` may import `hardware`. Calls for
  spec-writer at the gate: presets each optional (one required), lives
  in days (1 y = 365d, 1 month = 30d), "source or assumption" per model,
  a missing `hardware/` an I/O error. 1 agents, 56 tool calls, 5.1M tokens in / 54k out, max context 139k, $2.74 at API prices.

- **4** merged (d84edba, merge 53be92a): `push_prospects_lost_at_most`
  with its own state section `push_prospects_lost`, A3–A6 guidance,
  A7 warning `customer_count_above_start`, A14's keep/reach verb, the
  idle-run warning `push_objective_met_in_idle_run`, view fields `of`,
  `floor`, `customers_start`, `judged: "push"` with `over`.
  `launch-week` gains one A7 warning until chunk 23 (report left).
  Two test fixtures' reports re-recorded for A7. `mrr_at_least`'s
  typical value now below the start (A4). Calls for spec-writer at the
  gate: the push's end = start + duration; a push left out of a run is
  met at its planned end; when the period is "announced"; added-objective
  words for a push; an offer may add a push objective. Fragile test:
  `TestPushObjectiveRestores` assumes the push section is last. 1 agents, 144 tool calls, 22.0M tokens in / 90k out, max context 248k, $7.37 at API prices.

- **2** merged (c44c2c4, merge 754954f; one conflict in the shared
  `fixtures_test.go`, both sides kept): the `hardware` block, its
  stage-2 and stage-3 rules (18 invalid fixtures), models resolved in
  stage 3 and written inline in canonical JSON, `--hardware` on
  `serve`, `validate`, `author new`; every existing hash unchanged.
  A missing `hardware/` reads as no catalogue (`scenario.ReadCatalogue`).
  Risks: `tools/playtest/launch.go` and `archgm bench` load with no
  catalogue (chunks 23–24 need it); generated schemas grew by ~1,300
  (scenario) and ~1,500 (`types.gen.ts`) lines, each model repeating
  every part kind's fields (bundle from wave 5). 1 agents, 109 tool calls, 18.7M tokens in / 100k out, max context 252k, $6.92 at API prices.

**Gate** (2026-12-10, `armenelos`, AMD Ryzen 5 PRO 8640HS, go1.27.5,
GOAMD64=v1): passed on e290e8a. `make quality` first failed on chunk
2's complexity (5 functions), two unchecked errors (1b, 2) and
`internal/scenario` coverage 90.5 < 91.1; fixed in 9a4b23c, 5be44e7,
3a5deee, e290e8a, no stated behaviour changed. Then every figure at or
better than the baseline (duplication 1.28 %, staticcheck 6, Go
coverage 86.7); within the margin: `internal/registry` 81.7 (82.0),
`internal/sim` 87.9 (88.2); two new clones from 1b. Baseline not moved.
M1: a tick 0.21 µs (≤ 2), six-week idle run 0.77 s (≤ 10).

**Calls** (spec-writer, 894e121, plan v5): D336–D338 confirm the
chunks' calls into the master spec; D339 (site ids share the
namespace; fix in chunk 9) and D340 (`shop: shown` left out of
canonical JSON; fix in chunk 7) correct two; D341 puts the bench and
playtest launcher's catalogue in chunk 14; M3 notes the generated
growth. Call W35 (G8).

**Sync** (documentalist, 7c934d9): P1–P13 applied (four STABLE
business atoms forced on G13's sign-off; contract left 0.2.0: a new
`serve` option widens no guarantee, the owner may say otherwise);
three captures to REVIEW; tags for the hardware directory and the
push count. Expected gap (D325): chunk 4's view fields await G3.
Pending the owner's sign-off, not blocking: `api_strict_yaml_reader`
listing `ReadRaw`; the stage-3 codes in `entity_scenario_finding`, the
warning codes in `module_validate`, the kind interfaces and push
inputs in `api_registry_entry_interfaces`, `Names.StartingCustomers`
in `specification_offer_effects_registry` (STABLE/REVIEW enumerations
the code has outgrown). `specification_game_image`'s size figures wait
for a hand-run `make image-check`.

**Figures:** 16 agents, 946 tool calls, 112.4M tokens in / 670k out,
max context 255k (chunks 2 and 4, each near the split threshold),
$48.14.

**Merge:** into `main` by the driver, under the owner's go for the
full v0.4.

## Wave 2 (chunks 5, 6, 7, 8)

Started 2026-12-10 from `main` 026b22a (wave 1 merged; its branches
removed).

**Preflight** (documentalist, 3f39e91): chunks 5, 6, 7 PROCEED WITH
NOTES; chunk 8 HALT on G6 only (O36). Captures (DRAFT): W2-a
`specification_hardware_state_section`,
`specification_hardware_instants_queue`,
`specification_part_failure_draw`, `specification_box_cause`,
`api_hardware_game_surface`, `specification_run_without_drawn_failures`,
`specification_site_power_state`, `specification_site_reachability`;
W2-b `specification_shop_state` (the shop inside the hardware section,
per MS §5, against the plan's own-section wording). 17 readings, the
Revisions R5.1–R8.8 (wave 1's stale enumerations carried), 7 plan
corrections and spec gaps S1 (unlocking a `hidden` size) and S2 (the
billing notice's service fees) sent to spec-writer before any chunk
(full report kept at the driver's scratchpad, w2-preflight.md).

**Plan v6** (spec-writer, 8683bcf), before any chunk: D342 the shop
inside the hardware section (the plan's own-section wording was v1's,
not a ruling); D343 (S1) a `hidden` or `more` size starts off every
resize list, `unlock_sizes` adds a `hidden` one; D344 (S2) service fees
count in the billing notice's `expenses`; D345 the 17 readings
confirmed into the master spec; D346 chunk 8 reads the lines in use
from the part list (5 → 8 in-wave); D347 corrections, M4 on chunk 5's
own test scenario; D348 the Revisions, all additive except R7.10
(`rule_resize_action`) and R8.8 (`rule_notice_kinds`), which wait for
the owner (new gate G14, blocking no chunk). Call W36. Chunk 8 split
8a (ledger kinds, booking, totals) / 8b (service fees, waits on G6).

**Dispatch:** 5 alone (6, 7, 8a depend on it in-wave); then 6 and 7;
then 8a; 8b when G6 clears, else it moves to wave 3.

- **5** merged (1c05fb9, merge 149f5c7): hardware state section,
  curve walk, arrays, PSUs, `part_failure`, `BoxCause`; M4 by the
  chunk: 216–221 ns/tick with hardware vs 216–218 without (noise), 0
  allocations. Deviation: `InstallPart(id, place, at, model)` instead
  of the captured `InstallPart(place, model)` (a place enum can't name
  the box or site; a new part needs an id for its stream); parts
  installed in play encoded in a sub-list. Correct
  `api_hardware_game_surface` at the sync, before wave 3. Added
  `ArrayLevel.Tolerates`. Risk until chunk 14: the validator's healthy
  run doesn't set `WithoutFailureDraws`. 1 agents, 110 tool calls, 13.9M tokens in / 76k out, max context 197k, $5.24 at API prices.

**The owner's answers** (2026-12-10): "i'll bow to your recomendations
for now, if needed we will alter these revisions afterward". Recorded
by spec-writer (c740ed5, plan v7): D349 rules O36 as recommended (the
rent covers the landlord's line: no `service_fee`, no Costs or
upcoming row, `monthly` null), G6 done; D350 signs off G14 (R7.10,
R8.8); D351 chunk 8 runs whole (the split existed only for G6). Both
open to revision by the owner. ux-writer dispatched for ux Q66, G12
and the README's stale line.

- **7** merged (8869e8a, merge 74ae7fe): the shop inside the hardware
  section (`internal/sim/shop.go`), `unlock_models`, `catalogue_change`,
  marked sizes off the lists, D340's `shown` fix. Calls for the gate:
  mark bytes shown 0 / more 1 / hidden 2; a size's `shop: shown` acts
  unmarked; `catalogue_change` takes `lead_time` and `reason` on any
  kind; `unlock_models` text names model ids. For chunk 13: the
  player's catalogue still shows a hidden size no offer names.
  Report wording "catalogue_change on , at tick …" for targetless
  events (also opportunities; pre-existing). 1 agents, 107 tool calls, 13.7M tokens in / 56k out, max context 203k, $4.81 at API prices.

- **ux** (ux-writer, 53b1fd6): ux D186 closes ux Q66 against D349; ux
  D187 clears G12 (the "Reach at least" words); the README's stale
  line fixed.
- **6a** merged (35bdd07, merge 163fb9f; conflicts with 7 in shared
  lists only, generated files regenerated): `power_cut`, the UPS,
  power's return and boots, `registry.DurationRange` with the parameter
  type `DurationOrRange` ("duration_range", for R6.5), the reversed-range
  check in stage 3 for any such parameter. Calls for the gate: the
  battery's tick set at every cut's start; boxes boot on power's return
  only if the site was off; a UPS replaced during a cut acts at power's
  return; equal ends written as a plain duration. 1 agents, 113 tool calls, 14.4M tokens in / 69k out, max context 197k, $5.18 at API prices.

- **8** merged (9ee6a3d, merge b9fe9e5): the five ledger kinds, booking
  functions for chunk 9 (`Purchase`, `Travel`, `Intervention`, each
  running the cash checks), service fees after the recurring expenses
  (a shared site's lines exempt), site boxes never metered (`Config.Owned`),
  the result's `hardware_costs` (absent without hardware). Calls for
  the gate: a fee's amount is the scenario's resolved price, not the
  shop's (a `catalogue_change` doesn't reprice a running line); fee
  labels; a mid-month start bills the first 1st as expenses do. To
  check at the gate: `TestSchemaScenarioIsTheCommittedFile` (cli)
  reported failing on the branch before 6a's merge, which says it
  fixed it. 1 agents, 81 tool calls, 7.8M tokens in / 49k out, max context 142k, $3.19 at API prices.

- **6b** merged (6e8f3ee, merge 8e10884): `network_outage`,
  `StartOutage`, `reach.go` (`internal`, `online`, reach flags per box,
  `PlayerReaches`), `Serves` from the reach flags, `BoxCause`
  `unreachable`; flow untouched. Calls for the gate: a cloud box called
  from an offline site stops serving with no cause; an unreachable up
  box no longer counts as up in its minute meters (chunk 12's "no data"
  to confirm); a site with no switch counts as `internal` even
  unpowered; a box serves only if every caller reaches it. 1 agents, 47 tool calls, 3.4M tokens in / 39k out, max context 106k, $1.94 at API prices.

**Gate** (2026-12-10, `armenelos`, AMD Ryzen 5 PRO 8640HS, go1.27.5,
GOAMD64=v1): passed on cfbe26f. `make lint test` (517 web tests),
`make generate` clean, the 13 golden replays, `doc-ids lint` and
`doc-get lint plan` clean, the first-server validation diff identical,
`archgm hardware check` (10 models). `make quality` first failed on
the dead `ledger.NewMeters` (8) and three functions over complexity 15
(6a's canonical `value`, 5/6a's `buildHardware`/`decodeHardware`);
fixed in 0b0c995, b146fb8, cfbe26f, no stated behaviour changed;
then duplication 1.25 %, staticcheck 6, Go coverage 87. Baseline not
moved. M1: a tick 230.5–231.0 ns (≤ 2 µs), six-week idle run 0.837 s
(≤ 10). M4: a quiet tick with hardware 224.6–226.9 ns against
225.9–227.1 without, 0 allocations.

**Calls** (spec-writer, 5709362, plan v8): D353 confirms 5's
`InstallPart(id, place, at, model)`, 7's mark bytes and
`catalogue_change` fields, 6a's UPS and boot rules, 6b's switchless
site, 8's mid-month start; D354 names parts installed in play
`part-<n>` (chunk 9). Corrected, each carried by a later chunk: D355
(reach checks only the callee's site; a cloud box always serves when
up; chunk 12), D356 (host metrics count an up box; "no data" only from
the player's reach; chunk 12), D357 (a fee is the price at
subscription, its label names the site; chunks 9, 13), D358 (a size's
`shop: shown` read as no mark and not written; chunk 9), D359 (offer
text names models by label, a hidden size out of the shop, the
report's targetless "on"; chunks 13, 14). Call W37 (G8). Relayed to
the sync: D355, D356 and the `InstallPart` correction.

**Sync** (documentalist, 576ce88): R5.1–R8.8 applied (six STABLE
business rules forced under D348 and G14), wave 1's pending
enumerations applied under the same go, the captures corrected as
built (`InstallPart`, the sub-list, `Tolerates`, D343, D353), seven
captures DRAFT → REVIEW; D355 and D356 recorded now, the code drift
(`reach.go` `updateReach`, `tick.go`'s minute `Up`) carried by chunk
12, whose Revisions line the wave 3 preflight words by pointing at
those atoms. Left DRAFT: `specification_site_reachability` (until 12),
`specification_run_without_drawn_failures` (until 14 sets
`Options.WithoutFailureDraws`). D354 and D357 recorded with chunk 9.
For the owner's end review (G8): the six forced rules; the contract
left 0.2.0 (a MINOR bump to 0.3.0 for `hardware_costs` and the
narrowed resize is the owner's call).

**Figures:** 13 agents, 923 tool calls, 115.7M tokens in / 610k out,
max context 276k, $45.39.

**Merge:** into `main` by the driver, under the owner's go for the
full v0.4.

## Wave 3 (chunks 9, 10, 11, 12)

Branch `v0.4-w3`, worktree `/home/bastien/work/arch_gm-wt/v0.4-w3`, cut
from main eada696 (wave 2's merge), 2026-12-10. In-wave edges 9 → 11,
9 → 12.

**Preflight** (documentalist, 42aa5cc): no chunk halted. 9
PROCEED-WITH-SIGNOFF-PENDING (R9.3, R9.5 add to STABLE Contract atoms),
10 PROCEED, 11 PROCEED, 12 PROCEED-WITH-SIGNOFF-PENDING (R12.1 words
D356 into a STABLE rule; R12.3 adds `hardware_rev` to
`req_state_stream`). Captures, DRAFT: W3-a
(`specification_player_location_state`,
`specification_spares_and_orders_state`, `api_hardware_action_entries`,
`api_hardware_listing_options`, `specification_suppliers_and_tickets_state`),
W3-b (`specification_known_hardware_projection`); new BUSINESS DRAFT
`rule_hardware_rev_moves_on_known_change` (MS §12.3 item 6);
`specification_hardware_state_section` revised with wave 3's append
order. The full report: scratchpad `w3-preflight.md`. Sent to
spec-writer: R9.1–R12.3 and the Atoms lines, spec gaps S1–S4, the id
forms and the capture's unsettled choices. Driver's reading: the
STABLE revisions (R9.3, R9.5, R12.1, R12.3) are forced at the sync under
the owner's go for the full v0.4 (D348/D350 precedent) and listed for
G8; contract stays 0.2.0.

**Plan v9** (spec-writer, 5a804c8): R9.1–R12.3 and the Atoms lines
written in; D360 (a line bought in play pays from the first 1st after
it is installed, at the subscribing day's price), D361 (`by: self`
while travelling only toward the trip's destination), D362 (a ticket's
clock in its part's site's hours; the view gives a supplier's hours
per site, chunk 13), D363 (wording), D364 (the captures' choices
ratified), D365 (the driver's reading on the forced STABLE revisions);
W38 for G8. Chunk 9 runs split: 9a (location, doers, `go_on_site`, the
wait, target kinds), then 9b (orders, swaps, installs, fees, D339,
D358); 11 waits on 9a, 12 on 9b. Possibly for ux-writer at chunk 13: a
supplier covering several sites in the Suppliers drawer.

**Dispatched:** 9a and 10 side by side (κ=2).

- **10** merged (a4dc5cc, merge cc245ee): `rebuild_array` (URE draw on
  `rebuild:<box>:<n>`, the loss at the rebuild's scheduled end with
  `unreadable_sector` or `member_failed`), reinstall then boot, a site
  box's remote restart failing `unreachable` alike for a dead PSU and a
  dead switch; `ArrayLevel.Reads`, the `ArrayAction` marker, five
  notice kinds in the view's list. Re-recorded the `offers` golden's
  four checkpoint hashes only (result and stream unchanged) with the
  single-case `-update-golden`, not `make golden`: the availability
  section encodes an action as its index among sorted names, so every
  new action sorting before `resize` moves them (9a will again). Calls
  for the gate: no array action counted locked without a `hardware`
  block (`more_locked` false in v0.1 scenarios); a reinstall announced
  by `action_started` with `up_at`; `rebuild_started` fields `box`,
  `ends`; a rebuild reads the first in-sync members and lasts the
  longest member's sync; "powered" from afar is the site's power and
  a working PSU; a reinstall ending on a box that can't run stays
  down; an on-site restart during a reinstall boots then drops. For
  spec-writer: encode actions by a stable order (would stop the
  re-records); `rebuild_failed` on an attended or sensed site (chunk
  12). `web/src/notices.ts` wording for the new kinds is chunk 13's.
  1 agents, 93 tool calls, 11.1M tokens in / 73k out, max context 196k, $4.62 at API prices.

- **9a** merged (9531fb0, merge 50df284; rebased its work onto 10's
  merge before committing): `internal/sim/location.go` (location,
  trip, its `then`, the last arrival; encoded after the shop and before
  10's rebuilds), the arrivals instant and `arrived_on_site`, `Doers`
  in the owner's order, `HardwareAction`/`TripAction`, `go_on_site`,
  the listing's `site` and `part` target kinds and `Option` values,
  the optional `by`, `already_pending` per target id, the wait's
  `arrived` (with `StopOn.Arrival` so a live batch stops there).
  `offers` golden re-recorded again (checkpoint hashes only). Swaps by
  each doer tested with a stand-in action; the real swap is 9b's.
  Calls for the gate: an accepted trip counts as under way at once (no
  two trips a tick); no `action_started` for hardware actions; an
  arrival stops the batch but not the speed; part entries labelled by
  the part id ("Hands d1"); `target_kind` a plain string in the schema.
  For 9b: `decodeThen` reads Integer, Identifier, Enum and Text
  parameters only. R9.8 already true in code. 1 agents, 143 tool calls, 22.6M tokens in / 92k out, max context 253k, $7.58 at API prices.

**Dispatched:** 9b and 11 side by side (κ=2). Both add actions, so the
one merging second re-records `offers` after merging the wave branch.

- **11** merged (0a4c686, merge c4870c3): suppliers derived at each
  restore (landlord, isp, vendor), the repair clock in the part's
  site's business hours (`internal/hardware/clock.go`), `open_ticket`
  and the `TicketAction` marker, tickets resolving at their clock's end
  (`resolved` by restore or a vendor's new disk, `no_fault_found`,
  `known_incident` then closing with the outage), three info notices;
  tickets encoded after the rebuilds. `offers` golden re-recorded
  (checkpoint hashes only). `Game.Suppliers()`, `Tickets()`,
  `TicketTerms(part)` exported for chunk 13. Calls for the gate:
  `part_label` ("Internet line line1 at The office", "Disk d1 of App
  server"; passed to 9b to reuse); listing fields `supplier`,
  `expected_by`, `cost`, `cost_note` (chunk 13 may rename the last);
  non-`by` enum values listed as `{id}`; a known-incident ticket counts
  as open; any working part on a site under an outage becomes a known
  incident; an outage ending on the clock's end tick closes the ticket
  `no_fault_found`; a ticket keeps its supplier if its line changes
  model meanwhile (decode doesn't check). For the gate: `make quality`
  on the new functions; `already_pending` for `swap_part` with
  `open_ticket` on one part (asked of 9b). 1 agents, 106 tool calls, 13.3M tokens in / 69k out, max context 196k, $4.96 at API prices.

- **9b** merged (474dbe4, merge 51beaef; rebased onto 11's merge):
  `order_part` (max 20 a model, count 1–10), deliveries after the
  shop's lead time, `swap_part` and `install_part` by every doer, lines
  subscribed in play installed through `InstallPart` as `part-<n>`
  (D354) and feeding 11's ISP list, the fee fixed at subscription and
  carried by the part (D357), first `service_fee` on the first 1st
  after installation (D360), site ids in the shared namespace (D339,
  fixture `duplicate-id-site.yaml`), a size's `shown` not written
  (D358). `already_pending` for `swap_part` with `open_ticket` on one
  part tested. `offers` golden re-recorded (checkpoint hashes only).
  Calls for the gate: the `ModelAction` interface and the registry's
  new view and game methods; `by` on `install_part` listed only when a
  model needs hands, dropped for a line (a client sending it there gets
  `invalid_params`); spares and places held by actions accepted or
  waiting for arrival; a pending line's upcoming row has the site as
  subject, rows ordered lines in use, lines pending, contracts; notice
  fields for `parts_delivered`, `part_swapped`, `part_installed`,
  `line_installed` (part labels by 11's `partLabel`, fee labels model
  then site); one instant applies a tick's deliveries, orders then
  lines; the limits 20 and 10 in content and sim both. 1 agents, 140 tool calls, 23.3M tokens in / 102k out, max context 267k, $7.96 at API prices.
  Chunk 9 whole: 2 agents, 283 tool calls, $15.54.

- **12** stopped (WIP 718880c on `v0.4-c12-known`, worktree kept):
  nothing in the scenario format grants `hardware_health` (the spec
  says "granted by the GM per scenario"; §7.4 and §6.2 have no field).
  Built and tested meanwhile: D355 in `updateReach`, D356 in
  `addMinute`, `Value()` now the player's reading with
  `OmniscientValue()` the real one, the `hardware_health` sensor and
  its observables, `internal/sim/known.go` (the projection,
  `hardware_rev` encoded last). Routed to spec-writer: the grant's
  shape (a block-wide `hardware.sensors` or a per-site trait), plus the
  validator reading `Value()`, the omniscient view's switch (chunk 13),
  a contractor's boot always showing, observables for parts installed
  in play. Then documentalist records it and a fresh owner resumes.

**Chunk 12's gap settled:** spec-writer b6054c4 (plan v10): D366 the
sensor granted per site, an optional trait `sensors: [hardware_health]`
(format stays 1, contract 0.2.0: Contract 1 counts a new optional field
as an addition); D367 the validator reads the real values (12), the
omniscient view and stream switch (13); D368 a per-site-box flag for a
boot from the player's swap, whoever did it (12); D369 no observables
for parts installed in play in v0.4 (O45 open); W39 for G8. Captures
(documentalist f96621e): R12.8, R12.9, and the trait in
`specification_scenario_hardware_resolution`; R12.4–R12.7 left for the
sync. A fresh owner resumes chunk 12 from 718880c.

- **12** merged (WIP 718880c, wave merge 0bb5892, a22c458, merge
  51b6c2f): D355 in `updateReach`, D356 in `addMinute`; `Value()` the
  player's reading, `OmniscientValue()` the real one (the validator
  reads it, D367); the `hardware_health` sensor granted by a site's
  `sensors` (D366; stage-3 codes `not_hardware_sensor`,
  `sensor_given_twice`; canonical after `spares`, left out when empty;
  hashes unchanged), its observables only on covered sites;
  `internal/sim/known.go` and `hardware_rev` encoded last; the
  player's-boot flag (D368) in `rebuild.go`'s work row. Calls for the
  gate: the first owner's six (projection compared after the flow phase
  on a tick with a queue entry or an OOM kill; what it holds; only
  rebuild, reinstall and boot move the rev; hardware observables live;
  the no-data flag rebuilt at restore; a member failing mid-rebuild
  shows the array lost at once on a known site); an uncovered site has
  no hardware observable even for the omniscient view (chunk 13 reads
  the state for that view); a site part's swap (line, UPS) marks no
  box's boot. For the gate: `scenarios/launch-week/validation.json` is
  stale on the wave branch (regenerating adds chunk 4's
  `customer_count_above_start` warning; not from 12). 2 agents, 195 tool calls, 20.3M tokens in / 110k out, max context 194k, $7.82 at API prices.

**Gate** (2026-12-10, `armenelos`, AMD Ryzen 5 PRO 8640HS, go1.27.5,
GOAMD64=v1): passed on dcc80db. `make lint test` (517 web tests),
`make generate` clean, the 13 golden replays, `doc-ids lint` spec/ux
and `doc-get lint plan` clean, the first-server validation diff
identical, `archgm hardware check` (10 models). `make quality` first
failed: ten functions over complexity 15 (9a, 9b, 10, 12) and
`internal/avail` coverage 76.8 < 97.8 (9b); fixed in b3205dc, 69f7f2f,
e717763, 2fa8010, 7981649, 9dc26bf, 58a29e9, 2f47e22, dcc80db (splits
and `TestModelEntries`), no stated behaviour changed; then complexity
51, avail 98.6, Go coverage 87.2, staticcheck 6, duplication 1.18.
Baseline not moved. `launch-week`'s `validation.json` regenerated
(4db7aea: chunk 4's `customer_count_above_start` warning only; the other
scenarios identical). M1: a tick 230.2–230.4 ns, six-week idle run
0.835–0.836 s (unchanged from wave 2).

**Calls** (spec-writer, 6c6fabc, plan v11): D371 and D373 confirm the
chunks' calls (9a, 9b, 10, 11, 12) into the master spec; `rebuild_failed`'s
notice at the scheduled end everywhere, the state at once on a known
site (MS §8.3 reworded). Corrected in chunk 13: D374 (`by` with a
line's model refused on every site), D375 (only ISP and landlord
tickets become `known_incident`), D376 (part entries labelled by the
part's label); chunk 13 lists the 13 new notice kinds' fields, chunk 17
their wording. D372: actions encoded by name in the availability
section, in chunk 14, with one lone re-record of `offers`; the
whole-game `big-deal-solution` and big-deal's playtest saves are
already stale (chunk 23 re-records them; checked only at the release
gate). Call W40 (G8). Relayed to the sync: D372–D376.

**Sync** (documentalist, 9a4b805): R9.1–R12.9 applied (R9.1 also
brought to D360), D373–D376 recorded, D372 left for chunk 14's
Revisions. STABLE forced, for G8: BUSINESS `req_scenario_values`,
`rule_scenario_canonical_json`, `rule_absent_data_is_data`,
`req_state_stream`; ARCHITECTURE `entity_scenario`,
`specification_scenario_canonical_json`, `entity_scenario_finding` and
eight as-built extensions; all additions, contract 0.2.0, format 1.
Captures: `specification_player_location_state` and
`specification_spares_and_orders_state` DRAFT → REVIEW; the action
entries, listing options, suppliers and tickets, and known-hardware
captures corrected as built and kept DRAFT until chunk 13 fixes their
drift (D374, D375, D376, the frames' `hardware_rev`, the omniscient
view's `OmniscientValue()`). No drift outside a planned chunk. For the
wave 4 preflight: `rule_hardware_rev_moves_on_known_change` lists only
deliveries and ticket statuses, while the projection moves on anything
the player sees change (orders placed, trips, swaps, spares, lines).

**Figures:** 14 agents, 1,142 tool calls, 139.1M tokens in / 747k out, max context 267k, $53.87.

**Merge:** into `main` by the driver, under the owner's go for the
full v0.4.

## Wave 4 (chunks 13, 14, 15)

Branch `v0.4-w4`, worktree `/home/bastien/work/arch_gm-wt/v0.4-w4`, cut
from main b38517a (wave 3's merge), 2026-12-10. No in-wave edges.

**G3 and preflight** (documentalist, e46bb88): G3 cleared, every MS
§12.3 item in an atom (five new DRAFT rules; `rule_hardware_rev_moves_on_known_change`
open-ended as built). STABLE forced for G8: `req_player_view` (Hidden
clause allows actions the view shows on a site box; `customers_start`),
`rule_scenarios_listing`, `rule_player_view_costs_block` (all additive;
the contract 0.2.0 or a PATCH 0.2.1 for the Hidden clause is the
owner's). Verdicts: 13 and 14 PROCEED-WITH-SIGNOFF-PENDING (forced
revisions at the sync), 15 PROCEED. Capture W4-a
`specification_v04_view_documents` (DRAFT). The full report: scratchpad
`w4-preflight.md`. Sent to spec-writer: R13.1–R13.5, chunk 14's and
15's Revisions, G3's row, the capture's three calls, three optional MS
wordings, the contract question.

**Plan v12** (spec-writer, 326ac0d): R13.1–R13.5 and chunks 14's and
15's Revisions written in; G3 done in the gates table; D377–D380 (the
capture's three calls ratified; MS §12.3 items 4, 6, 11 reworded; the
contract stays 0.2.0, W41 for G8). `chunk-cost` flags all three
(listed > 8; 15 also new > 5; peaks 220k–245k): 13 and 15 run in their
split halves (13a views, costs, result, CLI; 13b listing, scenarios
listing, suppliers and tickets, notices, frames; 15a references and
skills; 15b `scenario-writing`), 14 whole (no split rule).

**Dispatched:** 13a and 14 side by side (κ=2).

- **14** merged (4f8e402, merge c5740c2): five hardware warnings
  (`hw_unrepairable`, `hw_priced_size`, `hw_past_retirement`,
  `hw_hidden_model`, `hw_cuts_no_ups`) with their fixtures, the healthy
  run without drawn failures, the report's `hardware.failures` (time,
  part, effect) from the idle run, the UPS cases by ablation, bench and
  launcher with `--hardware`, actions encoded by name (D372; `offers`
  re-recorded once, checkpoint hashes only). `Game.DrawnFailures()`
  added in sim (never encoded). Calls for the gate: the warning codes
  and effect values; `hardware` after `renewals` in the report, absent
  without hardware; what counts as unrepairable (spare, shop model,
  ticket; actions' availability not checked); past retirement strictly
  before the start; a hidden model unlocked by an offer or a
  `catalogue_change`; cuts with no UPS on a background `power_cut`;
  `catalogue_change` measured unnoticed without ablation; the launcher
  leaves out a faulty model file as `serve` does. Risk: `RunwayMonths`
  still counts a site box's size price (`hw-priced-size` flags it, the
  runway isn't adjusted). `specification_run_without_drawn_failures`
  ready for REVIEW at the sync. 1 agents, 113 tool calls, 15.9M tokens in / 62k out, max context 215k, $5.45 at API prices.

**Dispatched:** 15a beside 13a.

- **13a** merged (c5e4538, merge 52873b2): the player and omniscient
  views' v0.4 fields (§12.3 items 1–4, 10–12, 18, 19), costs with owned
  rows and service fees, the result, the CLI's state text; the omniscient
  view and stream read `OmniscientValue()`; a dead box's cause only in
  the omniscient view; read accessors in `internal/sim/hardware_view.go`
  (`PartLabel` exported for 13b); `Names.Model(id)`. Calls for the
  gate: a part's `price` only for a part bought once (shop price now),
  `monthly` only for a line, `null` on a shared site; support contracts
  not inventory parts (fee rows; the shop model gives `provider`,
  `response`); `orders[]` includes lines pending, after parts orders;
  `failure_curve` {unit, bands}; rebuild `progress` a whole percent;
  supplier clocks in words; omniscient additions under
  `omniscient.hardware` (frames' `boxes` unchanged); the omniscient shop
  lists hidden models; open strings for part status, power, array state,
  site kind, box action kind; the schema's shared-name list gains
  `parts`, `status`, `box`, `target`, `cause`. Left: a
  `rebuild_array` action message carries no `up_at` (frames match by
  kind, `rebuild_array` ≠ `rebuild`); `ui-hardware`'s colo has a
  contractor, not remote hands (keeps it unwatched). 1 agents, 125 tool calls, 23.0M tokens in / 95k out, max context 285k, $7.87 at API prices.

- **15a** merged (28f8a12, merge e8884e8): `archgm catalog --audience
  hardware --out <dir>` writing `models.md` and `kinds.md` into
  `.claude/skills/hardware-catalogue/` (with `SKILL.md` and a valid
  `template.yaml`), the GM catalogue's four kind sections, the player
  reference's actions on a box, site or part, no data meaning possibly
  unreachable, and the "hardware code" alert condition; the player's
  and playtester's skills; `make generate`, the Dockerfile and
  `CLAUDE.md`. Also changed: `tools/image-check.sh` compares the two
  files from the image (not run: hand-run, Docker). Calls for the gate:
  `--out <dir>` for the two-file audience; one table per kind in
  `models.md` (sources in JSON only); an "Installed" line per kind; the
  player reference's new fixed text is the owner's wording to review.
  For the sync: `specification_generated_references_layout` gains the
  four GM sections, the sixth alert form and the new wording. Until 15b
  merges, `.claude/agents/game-master.md` says "scenario files only"
  while the skill has it write `hardware/`. 1 agents, 82 tool calls, 7.6M tokens in / 50k out, max context 143k, $3.18 at API prices.

- **13b** merged (2ce29c4, merge ffd308b): suppliers and tickets in both
  views and the CLI, the scenarios listing's `sites` and `player_at`,
  `hardware_rev` in every frame (via `Session.HardwareRev()`), part
  entries labelled (D376), `install_part` of a line with `by` refused in
  the session on every site (D374), the known-incident fix (D375), the
  13 notice kinds' fields guarded by a schema test; `rebuild_array`'s
  action message carries `up_at` (13a's leftover). Calls for the gate:
  optional keys (`suppliers`, `tickets` present with hardware, absent
  without; `player_at` present and possibly null with hardware;
  `hardware_rev` omitted without hardware); `Ticket.about` null when
  none; `business_hours` left out for an "always" clock; the CLI's
  supplier and ticket lines; the sim still drops a `by` with a
  hands-free model (the session refuses it first); `sim.Supplier.Model`.
  Left: no CLI command shows the scenarios listing (HTTP only); the CLI's
  actions text prints option ids, not `open_ticket`'s supplier and
  expected-by; `decodeTickets` accepts an old vendor `known_incident`. 1 agents, 112 tool calls, 14.5M tokens in / 52k out, max context 196k, $4.86 at API prices.
  Chunk 13 whole: 2 agents, 237 tool calls, 37.5M tokens in / 147k out, max context 285k, $12.73 at API prices.

- **15b** merged (8b6a4be, merge 5684f3f): `tuning.md` split word for
  word into `tuning-capacity.md`, `tuning-money.md`,
  `tuning-customers.md` with an index, `tuning-hardware.md` (seven
  sections), `SKILL.md`'s hardware steps, lessons and block (when to
  grant `sensors`), `example-v04.yaml` (a watched office, an unwatched
  shared rack; idle lost, healthy won, the author path won with 54
  customers; one explained warning), pointers in the template and the
  v0.3 example (comments only), `game-master.md` agreeing with
  `hardware-catalogue`. Calls for the gate: a three-line header on each
  topic file; the example's database on the shared site; `d1-fails`
  declared felt (the validator rejected unnoticed). Left: `tuning-money.md`
  says "section Capacity above" (now in another file; chunk 23 may
  reword); no Go test keeps the skill's YAML files validating. 1 agents, 57 tool calls, 4.3M tokens in / 41k out, max context 112k, $2.18 at API prices.
  Chunk 15 whole: 2 agents, 139 tool calls, 11.9M tokens in / 91k out, max context 143k, $5.36 at API prices.

**Gate** (2026-12-10, `armenelos`, AMD Ryzen 5 PRO 8640HS, go1.27.5,
GOAMD64=v1): passed on 4f96982. `make lint test` (517 web tests), `make
generate` clean, the golden replays, `doc-ids lint` spec/ux and `doc-get
lint plan` clean; every `scenarios/*/validation.json` identical; the
skill's `template.yaml`, `example-v03.yaml`, `example-v04.yaml` valid;
`archgm hardware check` (10 models; only `example-v04.yaml` uses the
catalogue). `make quality` first failed: complexity 56 > 51 (15a's
`modelsMarkdown`, 14's `hardwareWarnings`, `repairable`, `Schema`, 13a's
`inventory`), `internal/session` coverage 86.6 < 87.3 (13a, 13b),
errcheck 40 > 39 (14); fixed in 4137068, fa44ef2, 422242e, 37e57c4,
8449072, 4f96982, no stated behaviour changed; then complexity 51,
session 88.0, Go coverage 87.3, duplication 1.14 %, staticcheck 6.
Baseline not moved. M1: a tick 213.7–217.5 ns, six-week idle run
0.775–0.789 s (a little faster than wave 3).

**Calls** (spec-writer, c244f92, plan v13): D381 confirms 14's, 13a's,
13b's, 15a's (the player reference's wording, W42 for the owner) and
15b's calls into MS §12, §12.3, §14, §15.2; no CLI scenarios listing in
v0.4; `decodeTickets` stays lenient (D302). Corrected: D382 (chunk 16b:
the runway at zero customers counts cloud hosting, recurring expenses
and service fees, never a site box's size price; the seven hardware
fixtures' reports rewritten, every `scenarios/*/validation.json`
unchanged; `module_validate` and `rule_validator_report_contents`
forced at 16's sync), D383 (chunk 16: the CLI's actions text prints
each option's figures and `open_ticket`'s supplier, expected-by, cost),
D384 (chunk 17: `ui-hardware`'s office gains remote hands), D385 (16: a
Go test that the skill's three YAML files validate; 23: the tuning
files' cross-reference). New in-wave edge 16 → 24 (wave 6). Call W42
(G8).

**Sync** (documentalist, ca150b1): R13.1–R13.5, chunk 14's and 15's
Revisions applied; W4-a, the action entries, the listing options, the
suppliers and tickets, and the known-hardware projection DRAFT →
REVIEW as built; `specification_run_without_drawn_failures` REVIEW; tags
for `customers_start`, the box's shown work, the costs block, the
failure curve, the validator's hardware warnings. STABLE forced or
revised, for G8: `entity_state_document`, `module_view`,
`specification_state_stream`, `module_validate`,
`entity_validation_report`, `specification_playtest_launch`,
`specification_generated_references_layout`, `req_headless_tools`
(BUSINESS); two beyond the named Revisions: `req_headless_tools`'s
catalog line (`--audience gm|player|hardware … --out`) and
`entity_state_document`'s hidden sizes. Drift reported: the runway
(already ruled by D382, chunk 16) and `decodeTickets`' leniency (ruled
by D381, D302). Contract 0.2.0, format 1.

**Figures:** 11 agents, 842 tool calls, 106.2M tokens in / 508k out, max context 285k, $39.74.

**Merge:** into `main` by the driver, under the owner's go for the
full v0.4.

## Wave 5 (chunks 17, 18, 19, 20, 21, 22)

Branch `v0.4-w5`, worktree `/home/bastien/work/arch_gm-wt/v0.4-w5`, cut
from main 41beaaa (wave 4's merge), 2026-12-11. In-wave edges 17 → 18,
19, 20, 21, 22 (W5-a). Gates G3, G4, G2, G12 all done. Wave 4's
worktree and branches removed after its sync's audits ended.

**Preflight** (documentalist, 1eab768): no chunk halted. 17, 18, 22
PROCEED-WITH-SIGNOFF-PENDING (R17.1–R17.4, R18.1, R22.1–R22.4 widen
STABLE atoms for sites and hardware: forced under the owner's go, G8);
19, 20, 21 PROCEED. Captures W5-a, DRAFT:
`specification_ui_v04_store_slices`, `specification_ui_v04_screen_slots`.
Sent to spec-writer: the Revisions and Atoms lines; chunk 17's Changes
missing the tests D384 breaks; the "Support tickets" rewording in no
chunk; D384 making the office always known (attended); how the
`hardware_rev` re-read starts (the state document carries none). The
full report: scratchpad `w5-preflight.md`.

**Plan v14** (spec-writer, a92b560): R17.1–R22.4, the Atoms and capture
lines written in; D386 (corrections), D387 ("Support tickets" wholly in
chunk 17), D388 (the office kept always known: remote hands attend it;
the colo stays unknown; `TestOfflineSiteInBothViews` loads the fixture
without remote hands), D389 (the first frame of a connection after the
opening read always calls for a re-read); W43 for G8. ux-writer bcb1655
(ux D188: the handoff's "Hardware re-read" wording), documentalist
2be2960 (`specification_ui_v04_store_slices` gains D389). `chunk-cost`
flags 17 and 22 (listed > 8, intake > 120k): both run in their halves;
18 flagged listed > 8 only, runs whole.

**Dispatched:** 17a alone (every other chunk builds on it).

- **17a** merged (a2b9f90, merge 5510d31): the store's v0.4 slices
  (`selectedSite` beside `selectedBox`, `HardwarePart` in
  `web/src/hardware.ts`), the D389 re-read and the 13 notices' re-reads
  (`HARDWARE_REREADS`), a `go_on_site` message re-reading the state,
  the notices' words and row links ("Open site", "Open box", "Open in
  Suppliers", in `NoticesStrip.vue`), 45 glossary entries, "Support
  tickets" everywhere (D387), the Suppliers drawer and Site tab stubs,
  `openSuppliers()`, the fixture's office remote hands at 60.00 and its
  Go tests; `web/tests/ui-hardware.ts` a hand-copied player view for
  17b (can drift). Design gaps, sent to ux-writer: (1) the reinstall's
  start has no words (worded "Reinstall of App server started. It is
  due up at …"; the server sends `action_started` with kind
  `rebuild_array`, MS §11 says `reinstall`: for spec-writer at the
  gate); (2) the Customers tab handoff's "Tickets in the last hour"
  (built "Support tickets …"); (3) `rebuild_failed` with an unknown
  cause: handoff "adds nothing" vs R17.4's fallback (built per the
  handoff); (4) `ticket_updated` for a known incident falls back to the
  server's text when the inventory lacks the part. 1 agents, 143 tool calls, 25.4M tokens in / 86k out, max context 282k, $8.16 at API prices.

- **ux** (ux-writer, 173e757): 17a's four gaps settled, built wording
  stands in each: ux D189 (the reinstall's start words; Action kinds maps
  `rebuild_array` and `reinstall` to "Reinstall"), D190 (the Customers
  tab's "Support tickets in the last hour: not yet known"), D191 (an
  unknown `rebuild_failed` cause adds nothing; R17.4's fallback wording
  is wrong on the cause and on ticket statuses (shown as sent): for the
  sync), D192 (a known-incident `ticket_updated` falls back to the
  server's text when the inventory lacks the part). Added to the owner's
  end review.

**Dispatched:** 17b and 18 side by side.

- **17b** merged (db52ff8, merge 3e36650): `PartRow.vue` and
  `RepairForm.vue` (not yet placed: 19, 20 place them), their words in
  `web/src/partRow.ts`, formatters `span`, `leadTime`, `wait`,
  `distance`; unit-tested on `ui-hardware`'s state (doers in the
  listing's order with the server's delay and cost; not known never
  working). Calls for the gate: the panel holds the open form
  (`v-model:form`), `markKind`/`markMore` props, `sent(words)`; the
  form also emits `refused(words)` (W5-a lists sent and cancelled);
  `FreePlace = {site, box?}`; only `failure_curve` rendered from
  `disclose`; a one-band curve shows its rate alone; date distances in
  game days; a disk's option shows capacity only; "an" before 8, 11,
  18; a line's data line "$70.00 a month · installed in 10 days";
  unknown statuses, kinds and doers shown as sent. Risk: the test
  listing is hand-copied from `author actions --json` on an edited
  scratch `ui-hardware`. 1 agents, 93 tool calls, 9.2M tokens in / 72k out, max context 170k, $4.06 at API prices.
  Chunk 17 whole: 2 agents, 236 tool calls, 34.6M tokens in / 158k out, max context 282k, $12.22 at API prices.

**Dispatched:** 19 beside 18.

- **18** stopped (WIP 1912980 on `v0.4-c18-map`, worktree kept): every
  assertion passes, but the axe scan fails `label-content-name-mismatch`
  (WCAG 2.5.3) on the frame head (its words inside the button, as the
  handoff says) and the location chip (name "You are at …" vs visible
  "You: at …"). Routed to ux-writer (design gate). Built meanwhile: the
  site frames, the cloud frame, network gear in the heads, the chip and
  "◉ YOU ARE HERE", the map's array and reinstall rows, `clockTime`, a
  new UI scenario `ui-sites` (ui-hardware with the database in the
  cloud and `go_on_site` offered), `web/tests/e2e/fixtures.ts` serving
  `--hardware` (told to 19). 1 agents, 118 tool calls, 17.1M tokens in / 84k out, max context 232k, $6.19 at API prices.

**Dispatched:** 20 beside 19 (18 blocked doesn't count against κ).

- **ux** (ux-writer, b504e18): ux D193 clears 18's design gate: the
  frame head's words in a sibling group after the button (shapes only
  inside it, as the box), the stale rule `.map-site-hit[data-stale="true"]
  ~ g …` in ui_common.css 5.4; the chip's names start with its visible
  words ("You: at The office. Opens the Site tab.", ", last known"
  after the words when not current); the specimen `map-v04.html`
  updated. Added to the owner's end review (ux D188–D193). 18 resumes
  when a slot frees.

- **19** merged (b77d8c7, merge e88ac90): the Site tab (head, location,
  go on site, power, network, boxes and parts, spares, orders, tickets'
  rows, the shop and the order form), `site.spec.ts` on Chromium (go on
  site, order, swap by each doer against `game actions --json`, not
  known on the colo) with axe; a new UI scenario `ui-repair`
  (ui-hardware with every hardware action, 1-minute trips, 3 spare
  disks); `fixtures.ts` serves `--hardware` (same line as 18's);
  PartRow's `aria-controls` names the drawer only while it is open (axe
  critical otherwise). Calls for the gate: the E2E reaches the Site tab
  through arrival notices' "Open site" (18 not merged); Deselect focus
  targets 18's selector with a fallback; the count `min="1"`, `max` the
  listing's `max_count`; the shop lists five kinds (no support
  contracts); a 0 spare not shelved; the free place under Power when
  every model is a UPS; "Open box" focuses the tab panel; array level
  words. Gap: the plan gives 19 no edge on 18, so no E2E selects a site
  on the map (for the gate or 18). 1 agents, 119 tool calls, 19.8M tokens in / 97k out, max context 262k, $7.14 at API prices.

**Dispatched:** 18 resumed beside 20.

- **18** merged (ea62cce, the WIP squashed; merge a8372a4): site frames
  per D193 (words in a sibling group; the web imports ui_common.css
  directly, so its rules apply as they are), the chip's names, the
  cloud frame on `ui-sites`, the gear in the heads, the trip; sites.spec.ts
  on Chromium and Firefox with axe; a frame head's click opens its Site
  tab (19's gap closed). Calls for the gate: frames follow box columns,
  head-only frames take their own column, the chip's padding by style
  binding, a hidden text measures the head's words, a trip's `then` not
  on the map, `frames: []` in the layout snapshot. Risks: word cuts
  depend on fonts; the click-through check clicks a screen point. 2 agents, 151 tool calls, 18.5M tokens in / 98k out, max context 232k, $7.01 at API prices.

**Dispatched:** 21 beside 20.

- **20** merged (9acd5b1, merge aa0c898): the Box tab's hardware part,
  rebuilds and repairs from a box; parity.spec on `ui-rebuild` (every
  box action and doer against the listing; a site box never offered a
  resize), H2 on `ui-no-data` (a box behind a failed switch and one
  with a failed PSU look the same, names aside), a rebuild's progress
  and end from the server; two new UI scenarios `ui-rebuild`,
  `ui-no-data`. Fixed on the wave: `home.spec.ts` and `harness.spec.ts`
  scenario lists (18 and 19 had broken them; all 14 listed now).
  Calls for the gate: a visually-hidden `role="status"` in the Hardware
  part announces an accepted swap or install (ux-writer to confirm); the
  free bay row shows while `install_part` is offered, even watching;
  disk count from the box's parts; parts ordered disks then PSUs. For
  spec-writer/ux-writer: the server's entry labels read
  "Rebuild_array App server", "Install_part App server" (D376 as built),
  the design shows "Rebuild array". Parity of site-tab actions
  (`go_on_site`, `order_part`, `install_part` on a site) rests on 19's
  site.spec. Risk: the rebuild test relies on seed 2020 not hitting a
  URE. 1 agents, 138 tool calls, 21.8M tokens in / 84k out, max context 251k, $7.22 at API prices.

**Dispatched:** 22a beside 21.

- **21** merged (22b1e1a, merge 6179a68): the Suppliers drawer (cards,
  the repair ticket form, open and closed tickets with their threads,
  Show all), `web/src/suppliers.ts`, focus to the Suppliers button when
  the drawer closes with its opener gone (`GameView.vue`); suppliers.spec
  on Chromium (a landlord's repair ticket opened, seen open, closed
  "NO FAULT FOUND" at x1000, times against the server's); a UI scenario
  `ui-suppliers` (a 1-hour landlord clock). Calls for the gate (for
  ux-writer): a multi-site supplier's hours joined per site with "; ";
  the form's summary for a box part "… Disk d1 in App server"; the stale
  chip's hidden "Last known: " giving "Last known: OPEN"; the wait and
  expected-by times with seconds (`format.wait`); focus to the card's
  heading when the listing drops the form's last part. Risk: the E2E
  relies on seed 4343 not failing the colo's line in the first hour. 1 agents, 89 tool calls, 9.3M tokens in / 69k out, max context 169k, $4.03 at API prices.

- **22a** merged (2a7fac6, merge 7508470): the Costs tab's owned rows
  and service fees table, the next 30 days' fees, the Travel ledger row,
  the result's four hardware totals, the briefing page's Sites part;
  hardware-money.spec on Chromium. Calls for the gate: travel times by
  `span()` read "2 h 0 min" where the design shows "1 d 4 h" (sent to
  ux-writer); fee segments keyed `fee-<i>`; the result's totals need a
  site in the state and `hardware_costs`. Left: the briefing drawer's
  Sites part (`BriefingDrawer.vue`, in no chunk's list): given to 22b. 1 agents, 76 tool calls, 7.0M tokens in / 35k out, max context 137k, $2.74 at API prices.

**Dispatched:** 22b (with the briefing drawer's Sites part).

- **ux** (ux-writer, b93503c): the design calls of 17b, 18, 19, 20, 21,
  22a confirmed into the design set (ux D194–D203; `refused(words)`,
  `hardware-status`, the curve, date distances in game days, "an",
  head-only frames, a multi-site supplier's hours, "Last known: OPEN",
  waits with seconds, `span()`'s "2 h 0 min" kept). Corrected, for the
  gate to fix in `web/src/components/rail/BoxTab.vue`: the Rebuild
  array button reads the fixed words "Rebuild array" (aria-label
  "Rebuild array of {box}") instead of the entry's label; `openSite()`
  moves focus to the rail's tab panel. For spec-writer and a Go fix
  (ux D198): the server's labels leak ids ("Rebuild_array App server",
  D376 as built); suggested "Rebuild array of App server", "Install a
  part in App server", "Swap Disk d1 of App server". D194–D203 on the
  owner's end review.

- **22b** merged (4460f86, merge b48e912): the alert form's Hardware
  group (`<part>.status`, `<box>.array`, `<site>.power`, "has no data",
  value words "1, degraded", `valueHint`), the objectives' words ("Keep
  at least 8 of your 10 …", "Reach at least …", an account's renewal),
  the briefing drawer's Sites part (from `player.started_at`);
  `ui-sites` gains a customer_count objective; `home.spec`/`harness.spec`
  list `ui-suppliers` (21's miss). Not built: `push_prospects_lost_at_most`'s
  words (no design entry; what names the push, the mode once announced)
  and the part option repeating its box ("Disk d1 of App server status
  (App server)"): both to ux-writer (a design gate), then a follow-up
  commit. Calls for the gate: "Keep at least 1 of your 3 customers"; an
  account not held reads "Keep `northwind` (…) at its renewal"; a
  non-decimal threshold "(no value)"; `<box>.array` hardware for any
  box; `typedThreshold` in format.ts. 1 agents, 103 tool calls, 12.4M tokens in / 48k out, max context 179k, $4.27 at API prices.

- **ux** (ux-writer, ed6baa6): 22b's gate cleared: ux D205 (the push
  objective: "Lose at most {N} of `{push id}`'s prospects to poor
  service over the launch", then "from {from} to {to}" once `over` is
  sent; "Lose none …" for 0; the push by its id, ux Q67 asks spec-writer
  for a push label or segment), ux D206 (a part's Watch option "{part
  label} status", the label whole). A follow-up commit on the wave
  branch (coding-executor) builds D205, D206 and the Box tab's D198
  (UI half) and D201.

- **follow-up** (coding-executor, 846c08c, on the wave branch): the push
  objective's words (D205), the part's Watch option (D206), the Box
  tab's "Rebuild array" words with its aria-label (D198's UI half),
  `openSite()`'s focus (D201); 693 unit tests, four E2E specs on
  Chromium. Gap for spec-writer/ux-writer: `marketing_push_announced` is
  not in `STATE_REREADS`, so the push objective may keep "over the
  launch" until the next re-read. Chunk 22 whole: 2 agents, 179 tool calls, 19.4M tokens in / 83k out, max context 179k, $7.02 at API prices.

### Wave 5 gate (2026-12-11, armenelos, coding-executor; gated at b64c71e)

Passed, after six fixes (no behaviour or design change, baseline not
moved): 26b4584 (22b: hardware-money.spec's page-world `evaluateAll`
under a named form crashed Firefox, ISS-001; reads the selects by
`data-part` now), c53c0ca (21: suppliers.spec compared the form's
expected-by with a later CLI read, a second ahead at x1; compares with
the page's own last listing now), 08613ed (18: `layOut` complexity 57
split into helpers, `Box.vue`'s `arrayRow`, `SiteFrame.vue`'s head
words; `GEAR_KINDS` unexported), e3e07d5 (17b: `modelFigures` split;
`curveRate` unexported), c43b5b8 (17a: one component fewer in
game-screen.test.ts), b64c71e (21: the suppliers test's body under 15).
- `make lint test`: pass (693/693 UI unit tests). `make generate`: no
  diff. Golden replays: 13 pass. `doc-ids lint spec|ux`, `doc-get lint
  plan|ui`: clean (one older warning on the glossary handoff, 0558a52).
- first-server validation diff: none. All 15 UI scenarios valid.
  `archgm hardware check`: 10 models valid.
- `make e2e`, Chromium and Firefox: 191 passed, 0 failed, 7 skipped
  (the Chromium-only tests, by design); the two fixed specs 24/24 at
  `--repeat-each=3`.
- `make check-lockfile`: pass (368 packages). `make quality`: no figure
  worse than the baseline (first run: complexity 22/15, dead exports
  21/20, one-component-per-file 8/7; all fixed).
- **M3** (bundle): JS 496.87 kB (153.30 kB gzipped), CSS 55.75 kB
  (10.87 kB gzipped); main 41beaaa 371.68 kB (117.90 kB); v0.3 342.34 kB
  (109.73 kB). +125 kB JS (+35 kB gzipped) for the wave's new drawers,
  tabs and forms; ceiling 1 MiB.
- **M1** (AMD Ryzen 5 PRO 8640HS, go1.27.5, GOAMD64=v1): 215.5–215.9 ns
  per tick, six-week idle run 0.782–0.784 s (wave 4: 213.7–217.5 ns,
  0.775–0.789 s).
- For the sync's calls: the ticket form shows the expected-by of the
  page's last listing, re-read only on events, so on a running game it
  can lag the server's by seconds to minutes (as 21 built it; design
  question for ux-writer).

- **spec** (spec-writer, 74734db, plan v15): D390 the chunk owners'
  spec-level calls confirmed, R17.4 corrected per ux D191; D391 the
  reinstall's `action_started` kind is `reinstall` (server wrong; chunk
  16a); D392 listing labels are words, never ids, offers included
  ("Rebuild array of App server", "Accept offer: {title}"; chunk 16a);
  D393 a push objective gains `segment`, `account_renews` gains
  `account_label` (ux Q67; words under new gate G15, ux-writer); D394
  `marketing_push_announced`/`_started` re-read the state; D395 a form
  showing a listing-computed instant re-reads the listing on open (the
  ticket form); D396 parity covers the Site tab; D397 plan v15: chunk
  16's split rule "16a the server fixes, then the golden cases"; new
  chunk 25 in wave 6 (25a the objectives' fields, words and push read;
  25b the ticket form's read, Site tab parity, the tests' labels),
  needs G15 and an intent peek before it starts. W44 added to G8.

- **sync** (documentalist, e6ac6e7): R17.1–R17.3, R18.1, R22.1, R22.2
  applied, STABLE, forced under the owner's go (D386), for G8 (W43);
  R17.4 in its v15 form (REVIEW); R22.3, R22.4 applied; W5-a captures
  brought to what was built, DRAFT → REVIEW; tags placed in GameView.vue
  and game-screen.test.ts. Contract stays 0.2.0. Flagged: the reinstall
  kind (D391, chunk 16; the notice-wording atom's caveat comes out
  then); R17.4's and R22.4's text vs the build, and notices' unknown
  doers (sent back to spec-writer); bloat flags on six atoms (the 7B
  check, nothing split); ~33 DRAFT BUSINESS atoms now built and tested,
  promotion the owner's call (G8).

- **spec** (spec-writer, 6bc0512): the sync's three points ruled as
  built, no code change: D398 R17.4 reworded to the build (notices carry
  their own labels; only unknown site and box ids fall back); D399
  R22.4's words "over the launch" / "from {from} to {to}"; D400 an
  unknown doer in a notice falls back to the server's text. W44 covers
  D390–D400.

- **ux** (ux-writer, 1b87911): G15 cleared, ux D207 (the push named by
  its segment: "Lose at most {N} of the {segment} marketing push's
  prospects to poor service{when}"; revises D205, closes Q67), D208 (an
  account by `account_label`), D209 (the ticket form reads the listing
  on open: "Loading…" late, Send held; a failed read in words, Send
  works). Its report gives chunk 25's code per file (objectives.ts,
  messages.ts, stores/game.ts `readListing()`, SupplierCard.vue); the
  design holds it all (briefing, suppliers, repair-hardware handoffs).
- **spec** (spec-writer, 3726db1): D401, the scenarios listing's
  objectives carry `segment` and `account_label` too (one embedded
  struct, as `Mode`); chunk 25 lists `internal/view/scenario.go`.

### Wave 5 closed (2026-12-11)

Merged into main by the driver under the owner's go for the full v0.4
(never pushed). Figures: 23 agents, 1,535 tool calls, 196.1M tokens in /
947k out, max context 366k (the driver's own session, running since
wave 1, marked over 300k; a fresh session for wave 6), $74.67 at API
prices. Gate: e2e 191/0/7 on both browsers, M3 496.87 kB (153.30 kB
gzipped), M1 215.5–215.9 ns per tick. `doc-ids compare`: 0 collisions;
`main..v0.4-prep`: empty.

**For wave 6's driver.** Chunks 16, 23, 24, 25; 16 → 24 in-wave edge.
- 16 runs in halves (plan v15 split rule: 16a the server fixes, D391
  the reinstall's kind, D392 labels in words, offers included, plus
  D382, D383, D385; then 16b the golden cases).
- 23 waits on **G7** (the GM brief, the owner's): not yet given.
- 24 after 16 (D385's cross-reference).
- 25 is an inserted chunk: an intent peek before it starts (documentalist),
  G15 cleared; halves 25a (objectives' fields, words, the push read),
  25b (the ticket form's read, Site tab parity, tests' labels).
- Open gates: G7 (owner), G8 (owner's end review, W26–W44, ux
  D144–D209, ~33 DRAFT BUSINESS atoms to confirm), G9–G11 (release).
- The wave preflight covers 16, 24, 25 (and 23 once G7 lands).
- Then the release gate on the last wave's branch, archives, H1/H2.

## Wave 6 (2026-12-11)

Started by the driver under the owner's go (2026-12-11: "you may work on
the last wave and solve the last issues. push when the last wave has
concluded"): wave 6, the release gate, then one push of `main`. Branch
`v0.4-w6` from `main` 68f4fd9, worktree `arch_gm-wt/v0.4-w6`.

Correction to the wave 5 handoff: G7 is spec-writer's, not the owner's
(gates table). Spec-writer wrote it: 5a66add, the brief
`gm-brief-player-character.md`, D402 (Parts B and C to the chunk owner,
the game master writing scenario files only), D404 (launch-week bounds
the shops lost unhappy, 15), W45 for G8. G7 done.

**Preflight** (documentalist, d0a3eb7, chunk 25's files in a full D2
pass): 16 PROCEED-WITH-SIGNOFF-PENDING (the runway revisions, and the
label revisions D2 found, forced at the sync, G8); 23 PROCEED; 24
PROCEED; 25 PROCEED-WITH-SIGNOFF-PENDING (`specification_ui_connection_reads`
STABLE ARCH, forced now, G8). Captures: none. Atoms revised at the
preflight: specification_ui_connection_reads, specification_v04_view_documents,
rule_objective_push_prospects_lost_at_most, rule_ui_account_renews_words,
specification_ui_v04_store_slices, rule_scenarios_worded_for_the_player_character.
Five plan corrections sent to spec-writer before any chunk starts.
For the owner: the contract stays 0.2.0 by D380's reasoning (owner's
call, with W42); `rule_ui_offers_exactly_the_listing` says "for the
selected box" only (widening to sites is the owner's call).

Chunk 23 needs the `game-master` agent (Part A): dispatched to a
`coding-leader`, not a chunk-builder.

**Chunk 16a** merged (3cebd7a, merge ba719ff): D382 (the runway leaves a
size price out and counts the start's fees: `ServiceFees()` on the
validator's game, seven valid cases' validation.json re-written, the
`scenarios/` four unchanged), D383 (the actions text's figures), D385,
D391 (the reinstall's kind `reinstall`, text names the box's label),
D392 (labels in words: registry `Entry.Words`, `CheckComplete` refuses
an action without words). Goldens 13/13 unchanged. Risk for chunk 25:
the UI's `actionWord(kind)` must word `reinstall`. 1 agents, 105 tool
calls, 8.4M tokens in / 39k out, max context 124k, $3.05.

**Chunk 23** merged (323f33c, merge 1ac6644; a coding-leader, Part A by
the game-master agent). Launch-week at D404's starting values (at_most
5, count 15); the seven author-path lines end as A2's table says
(resized by about 09:45 wins; 10:40 loses; sized back down the night
after loses by the 53 shops lost; idle loses); any at_most 2–6 and count
11–23 give the same table. Reference solution still wins (106
customers). Validation: first-server and big-deal only their hash;
launch-week loses A7's `customer_count_above_start`, keeps
`runway_longer_than_game`. Re-recorded (saves owe no compatibility,
D302): whole-game cases first-server (idle), first-server-solution,
big-deal-solution, launch-week-solution, with `-update-golden`; playtest
saves of first-server, launch-week and big-deal with `replay --rerecord`
(all six still won). Outside its lists: `internal/save/wholegame_test.go`'s
two v0.1 stream hashes (the reworded briefing sentence only, word-diffed);
`tuning-customers.md`'s "Cash timing" pointer. Game master's note: the
1 h 40-late line is lost at 10:20, before the 10:40 resize (still lost,
as A2 requires). 2 agents, 73 tool calls, 5.3M tokens in / 41k out, max context 108k, $2.73 at API prices.

**Spec 8531240**: rows A8–A13 out of player-character.md §7; the 1 h
40-late line losing at 10:20 is as specified (MS §15.1), no ruling.

**Chunk 25a** merged (4233aae, merge f491ca7): `view.Names` (segment,
account_label) embedded in Objective and ObjectiveSpec; objectiveWords
names the push by segment and the account by label; the push's two
notices re-read the state; new UI scenario `ui-push` (in home and
harness lists; its idle-run warnings accepted for a fixture). vitest
697/697. Found: `FuzzCanonicalRoundTrip` (internal/scenario) fails on
v0.4-w6 since 16a: the fuzz stand-ins' accept_offer/decline_offer have
no words (D392); sent to a fix. Slip: one python replace in
objectives.test.ts (checked). 1 agents, 82 tool calls, 6.7M tokens in / 39k out, max context 125k, $2.70 at API prices.

**Chunk 16b** merged (e9b574e, merge 9e5ab77): nine golden cases hw-*
(recorded alone with -update-golden; URE case on seed 4249), the
v04-reference scenario, the v0.4 benches. Earlier goldens byte-identical.
M2 on armenelos (Ryzen 5 PRO 8640HS, go1.27.5, GOAMD64=v1):
`archgm bench` v04-reference 1264 ns a tick (flow 1186 ns), 8 weeks in
6.1 s; BenchmarkTickV04Reference 1265 ns/op, 7 allocs; full validate
24 s (27.5 s with --write); budget 5 µs and 3 min. Outside its lists:
golden_test.go reads ../../hardware; report_test.go skips v04-reference;
canonical_test.go `beyondStandIns`; standins_test.go given words (16a's
break; the separate fix told to drop if nothing remains); two web
tests reading every golden. v04-reference's accepted warnings:
idle_run_won, apdex_t_below_five_response_times, two
felt_event_after_last_billing. 1 agents, 98 tool calls, 10.3M tokens in / 57k out, max context 163k, $3.96 at API prices.

Fix for the stand-ins: nothing needed (16b had fixed them); `go test
./...` passes on 28e9369.

**Chunk 25b** merged (f95636a, merge 394dd41): `readListing()` in the
store; the ticket form reads on open ("Loading…", Send held, a failed
read's words, ux D209); parity.spec covers the Site tab (6/6); twelve
hand-copied labels in MS §10's words; messages.ts's reinstall comment,
the `rebuild_array: "Reinstall"` word dropped. vitest 720. Chromium only
for the new e2e: Firefox at the gate. 1 agents, 88 tool calls, 7.5M tokens in / 42k out, max context 149k, $3.04 at API prices.

**Chunk 24** merged (62c0d57, merge 27a1ca6; a coding-leader, the
game-master agent and `bin/playtest`): office-server, power-cut,
coworking-space; each validates (warnings explained in brief.md), each
playtest viable, game 1 blind and won, the reference solution;
whole-game cases `*-solution` recorded alone with -update-golden. Outside
its lists: `internal/cli/hardware_test.go` (the catalogue now has users).
coworking-space re-briefed: no move between sites in v0.4 (MS §2, v0.10);
the second site is the setting. Game masters' requests (none blocks),
sent to spec-writer to log: (1) no taking out or cancelling a support
contract in play, the shop shows `support-nbd` "shown, 25.00" with no
way to buy it; (2) no adding a `hardware_health` sensor in play; (3) a
scripted `part_failure` strikes the replacement too (same slot id;
tuning-hardware.md's advice flawed; power-cut uses seed 4438 and a
use-level override instead); (4) a UPS's battery doesn't age; (5) a
ticket names one part (the landlord checks only it); office-server
sensitive to seed 20270302. 5 agents, 216 tool calls, 19.8M tokens in / 152k out, max context 162k, $11.89 at API prices.

**Spec 532a281**: chunk 24's game-master requests triaged (D413, W46):
O51 support contract in play (the server's shop mark "shown" for an
unsold support model, no UI screen shows it), O52 sensor in play, O53 a
failure striking only the original part (tuning-hardware.md corrected),
O54 a UPS battery as a part, O55 a landlord ticket covering its whole
network; none is v0.4 work.

**Gate** (coding-executor, 2026-12-11, armenelos) passed at a3fc808:
`make lint test` (Go 1778 tests, vitest 720), generate no drift,
goldens 21 cases, doc-ids lint spec/ux clean, doc-get lint plan (25
chunks) and ui (1 non-failing warning), first-server validation diff
identical, hardware check, `make quality` (baseline untouched), lockfile
(368 packages). e2e: first run 194/1/7 (Chromium offers.spec.ts:189 axe
contrast during the speed control's background fade after a reload, a
v0.3 spec's race under load); fixed by 2d42701 (test-only: wait for x1
pressed and for animations); re-run 195/0/7 (Chromium 101/0/0, Firefox
94/0/7 by design). a3fc808: testdata/wholegame/README.md's dated line.
M3: JS 498.06 kB (153.67 kB gzipped), CSS 55.75 kB (10.87 kB). M1
first-server 211.6–214.6 ns a tick, six-week run 0.768–0.779 s. M2
v04-reference 1198.8–1205.7 ns a tick, eight-week run 5.80–5.83 s, full
validation 26.7 s. go1.27.5, GOAMD64=v1.

**Sync** (documentalist, 4607392): forced STABLE for G8 (W44):
rule_validator_report_contents (--force), module_validate,
module_availability, entity_actions_listing, module_registry (the
registry's Words line, judged needed). Revised: specification_offer_answer_actions,
api_hardware_listing_options, specification_ui_notice_wording (the
rebuild_array caveat out, D391), req_performance_budget_sites_and_hardware
(its interface; figures in the commit). Chunks 23–25's preflight
revisions match the code. Tags: view.go, warnings.go. No drift. New
promotion candidates: req_performance_budget_sites_and_hardware,
req_hardware_scenarios, domain_hardware_lessons, the G2 wording rules,
rule_objective_push_prospects_lost_at_most, rule_objective_account_renews,
rule_ui_account_renews_words, req_objective_wording. Contract stays 0.2.0
(the owner's call, G8). No dependency changed: no security check.

### Wave 6 closed (2026-12-11)

Merged into main by the driver under the owner's go; the owner asked for
`main` to be pushed once the last wave concludes, after the release
gate. `doc-ids compare`: 0 collisions; `main..v0.4-prep`: empty.
Figures (agent-stats wave 6):

### v0.4 wave 6

- Time: 2026-12-11 07:31 → 2026-12-11 10:25 (2h53)
- Agents: 17 · tool calls: 965 · model turns: 959
- Tokens in: 86.1M (fresh 2k, cache write 2.7M, cache read 83.4M) · out: 521k
- Max context: 164k (spec-writer: Write G7 GM brief)
- Cost: $41.34 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Not counted: other top-level sessions active in the window, with no agent of this wave: 3a2d3574

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| chunk-builder | 4 | 373 | 32.9M | 177k | $12.75 | 31% | 163k |
| game-master | 5 | 200 | 17.0M | 150k | $9.17 | 22% | 162k |
| coding-leader | 2 | 89 | 8.2M | 44k | $5.46 | 13% | 114k |
| spec-writer | 1 | 86 | 9.7M | 50k | $5.04 | 12% | 164k |
| documentalist | 2 | 116 | 10.7M | 55k | $4.51 | 11% | 134k |
| driver (top level) | 1 | 31 | 4.4M | 24k | $2.80 | 7% | 145k |
| coding-executor | 2 | 70 | 3.2M | 22k | $1.62 | 4% | 77k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 16a | 1 | 105 | 8.4M | 39k | $3.05 | 7% | 124k |
| 16b | 1 | 98 | 10.3M | 57k | $3.96 | 10% | 163k |
| 23 | 2 | 73 | 5.3M | 41k | $2.73 | 7% | 108k |
| 24 | 5 | 216 | 19.8M | 152k | $11.89 | 29% | 162k |
| 25a | 1 | 82 | 6.7M | 39k | $2.70 | 7% | 125k |
| 25b | 1 | 88 | 7.5M | 42k | $3.04 | 7% | 149k |
| outside chunks |  |  |  |  | $13.97 | 34% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 19 | 2% |  | 16k |
| doc-get | 11 | 1% |  | 40k |
| plan | 28 | 3% | 4 | 74k |
| spec | 65 | 7% | 7 | 203k |
| design | 7 | 1% |  | 22k |
| intent | 51 | 5% | 6 | 162k |
| other docs | 107 | 11% | 6 | 663k |
| source | 193 | 20% | 22 | 375k |
| checks | 35 | 4% |  | 25k |
| git | 76 | 8% |  | 155k |
| shell other | 332 | 34% | 31 | 622k |
| skills | 6 | 1% |  | 197 |
| other files | 15 | 2% | 6 | 142k |
| other tools | 20 | 2% |  | 1k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| spec-writer | Write G7 GM brief | 86 | 164k | $5.04 |
| chunk-builder | Chunk 16b golden cases | 98 | 163k | $3.96 |
| game-master | GM: coworking-space scenario v2 | 51 | 162k | $2.77 |
| chunk-builder | Chunk 25b UI carry-overs | 88 | 149k | $3.04 |
| driver (top level) | driver session ed3c107a | 31 | 145k | $2.80 |

## Release gate (2026-12-11)

Branch `v0.4-rg` from main 5dac27c. Step 1, engine 0.4.0 (01fc500: 66
data files' engine field and two tests, nothing else; playtest records
keep their engine). Step 2, the definition of done: all 13 items of MS
§20 met (coding-executor, checklist in the driver's scratchpad); G8,
G9, G10 open (the owner's), G11 done (ux D212, D213, 1c22f2a, 857a823).
Step 3, `make whole-game` green after `make golden` (no re-recording
needed): 7 scenarios validate, 16 saves replay, 8 whole-game cases,
fuzz, bench, image with `hardware/`, first-server to its end in
Chromium and Firefox. Step 4: M1 first-server 211.4–214.8 ns a tick,
0.767–0.780 s; M2 v04-reference 1193.0–1214.5 ns a tick, 5.77–5.88 s,
full validation 24.4 s (armenelos, go1.27.5, idle). H1 passes on the
four screens after 0ad181a (a notice's Open site / Open box focuses the
tab's heading) and ux D210/D211 (ac26486, built d1be4d8: Escape in the
Site/Box tab returns focus to the map; an accepted join focuses x1);
H2 passes. Final e2e 196/0/8, vitest 722, quality at baseline. Step 5:
ux-writer froze the design set into ui_ux/versions/v0.4/ (35ec0e3);
spec-writer archived D259–D309 and O24–O36 (502c6fe, D414). Step 6:
release notes b46bcc0 (build cost of the six waves $303.15). Intent
sync ac104f3: no atom changed, one tag; documentalist's proposal of a
DRAFT focus atom (`specification_ui_game_screen_focus`) not applied:
UI focus detail lives in the design set (ATD holds business intent),
left to the owner at G8.

Merged into main and `main` pushed to origin, as the owner asked
("push when the last wave has concluded").

## After the release (2026-12-11)

- CI on the pushed main (run 48761857756): `web` failed once on an npm
  registry fetch error (a re-run passed); `test` hit Go's 10-minute
  timeout in `internal/cli` (`TestScenarioWritingFilesValidate`, 9m18s
  under race). Fixed in 0e076cb (merge c3bf0d2): the full validations
  move to `internal/validate`, run without race; `internal/cli` 364s to
  97s locally. Next at risk as golden cases grow: `internal/save`
  `TestGolden` (about 115 s under race locally).
- The owner asked to merge `roadmap-v0.8-architecture` (roadmap v0.8
  inserted, spec D405-D412): merged as 41c29c5, conflicts resolved by
  spec-writer (specs), ux-writer (ui_ux, ux D215) and the game master
  (coworking-space brief). For G8: O45's rewording, ux D215's marks.
- The owner asked to push main and redeploy the VPS once both were in.
