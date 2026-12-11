# v0.4 — Build plan

Status: v15 (2026-12-11): wave 5's chunk owners' calls confirmed and
its spec points ruled (spec D390–D397): chunk 16 sends a reinstall's
`action_started` as `reinstall` and words every listing label (D391,
D392); a new chunk 25 in wave 6 carries wave 5's UI carry-overs (the
objectives' push segment and account label, the push notices' state
read, the ticket form's listing read, the Site tab's parity; D393–D397)
behind design gate G15; R17.4 and R22.4 corrected to what was built
(D390, D398–D400); chunk 25's listing objectives too, G15 cleared
(D401).
v14 (2026-12-11): wave 5's preflight corrections written into
chunks 17–22 (spec D386): each chunk's atoms and W5-a's two captures
named, R17.1–R17.4, R18.1, R22.1–R22.4 (six STABLE, forced under the
owner's go, G8), chunk 17's Go tests moved by D384; the "Support
tickets" words in chunk 17 (D387); `ui-hardware`'s office known even
offline, kept (D388); a connection's first frame with a
`hardware_rev` calls for a read, no server change (D389). No chunk's
work moves between chunks; wave 5's order is unchanged.
v13 (2026-12-10): wave 4's chunk owners' calls confirmed or
corrected (spec D381–D385): chunk 16 carries the runway, the CLI's
actions text and a test of `scenario-writing`'s YAML files, and chunk
24 waits for it (in-wave edge 16 → 24); chunk 17 gives `ui-hardware`'s
office remote hands; chunk 23 fixes a tuning file's cross-reference.
v12 (2026-12-10): wave 4's preflight corrections written into
chunks 13–15 (spec D377): chunk 13's atoms named (G3's and W4-a's)
with R13.1–R13.5 and a tag for chunk 4's `customers_start`; chunk
14's validator, report, bench and launcher wordings; chunk 15's
generated references; G3 done (ATD e46bb88); W4-a's own calls ratified
(spec D378). No chunk's work or wave 4's order changes. v11: wave 3's chunk owners' calls confirmed or
corrected (spec D371–D376): the availability section encodes actions
by name (chunk 14, `offers` re-recorded once); chunk 13 labels a
part's entries by the part's label, refuses `by` with a line's model
on every site, makes only the ISP's and the landlord's tickets known
incidents, and lists every new notice's fields; chunk 17 words every
new notice kind. v10: chunk 12's stop settled (spec D366–D369): a
site's `sensors` trait grants `hardware_health` (chunk 12, R12.4–R12.7;
chunk 13's fixture, chunk 15's skill), the validator reads the real
values (chunk 12) and the omniscient view and stream too (chunk 13),
the boot after the player's swap marked in the state (chunk 12,
R12.8–R12.9), no observable for a part installed in play (O45). v9:
wave 3's preflight corrections written into
chunks 9–12 (R9.1–R12.3, the captures' atoms) and a note for chunk
13's; its spec gaps settled (spec D360–D365): a line subscribed in
play pays from the first 1st after its installation, `self` while
travelling only toward the destination, a ticket's clock in its
part's site's hours, the captures' choices ratified; under 9's split,
11 waits on 9a and 12 on 9b. v8: wave 2's chunk owners' calls confirmed or
corrected (spec D353–D359): chunk 9 names installed parts, prices a
line at subscription, labels fees by site and drops a size's `shown`;
chunk 12 fixes the reach to the callee's site and the host metrics'
"no data"; chunks 13, 14 the player's words. v7: G6 cleared, O36 ruled by the owner (spec
D349: the rent covers the landlord's line, no service fee); chunk 8
runs whole, its split rule dropped (D351); G14 signed off (D350). v6:
wave 2's preflight corrections and Revisions,
D342–D348 (the shop's state inside the hardware section; S1, S2 and
the 17 readings confirmed into the master spec; chunk 8's service fees
read the part list and split around G6; chunks 5–8's Revisions, two
of them for the owner's sign-off, G14). v5: wave 1's calls confirmed (D336–D338); D339
(chunk 9: site ids join the shared namespace), D340 (chunk 7: a
model's `shown` mark not written), D341 (chunk 14: the bench and the
playtest launcher load the catalogue; the generated files' growth
watched at M3). v4: approved by the owner as v1 (spec D314);
writes in D315–D317 (chunk 4 gains audit row A14 and the objective's
`floor`; chunk 22 waits on the design's "reach" words, G12), D321
(chunk 15 splits `scenario-writing`'s tuning notes by topic; agreed
by the owner, no re-approval asked) and wave 1's preflight
corrections, D323–D326 (chunks 1–4's Revisions and Atoms, the four
hardware registries' static implementations, chunk 4's view fields
ahead of G3, gate G13). Wave 1's preflight has run; no chunk has
started.

Written from: [master-spec.md](master-spec.md) as approved by the owner
(spec D300) and settled with the design set (spec D310–D313), the
standing [personas](../../personas.md), the
[player character](../../player-character.md), v0.2's
[access model](../v0.2/access-model.md) (unchanged for v0.4), and the
UI/UX design set at the root of [`ui_ux/`](../../../ui_ux/README.md) as
validated by ux-critic (ALIGNED after the §12.3 fold-in) and its
specimens approved by the owner (ux D185), its v0.4 changes marked
`[v0.4 new]` and `[v0.4 changed]`.

The model this plan follows is `~/.local/share/dev_team/references/build-plan-model.md`;
this page states only its deltas. "Items" in a chunk are those of the
master spec's [definition of done](master-spec.md#20-definition-of-done).
v0.3's plan ([../v0.3/build-plan.md](../v0.3/build-plan.md)) sets the
conventions this one keeps (branches, chunk checks, the reference
machine `armenelos`).

## Read first

- **v0.4 does not wait for v0.3's or v0.2's owner items** (MS §2):
  both are merged on `main` and not released; their open owner items
  stay theirs (G9). A reversal there becomes a ruling and a revision of
  this plan then. Wave 1 is cut from `main` once `v0.4-prep` (the spec,
  the design set, this plan) has merged into it (G5). No chunk edits
  `specs/versions/v0.1/` to `v0.3/`, `ui_ux/versions/` or any
  `archive/`.
- **Additions only, on merit** ([MS §5](master-spec.md#5-what-v04-builds-on-and-what-stays-identical)):
  scenario format 1, `api` 1, save format 1. Every v0.4 state lives in
  optional state sections (v0.3's `optionalSections` in
  `internal/sim/encode.go`), present only when the scenario has a
  `hardware` block (or, for chunk 4's, an objective judged over a
  push, the scenario's or one its offers may add); later hardware
  state (power, the shop, wave 3's) is appended inside the hardware
  section, not in sections of its own (W2-a; a size's shop mark is
  scenario data, never state); **the box section
  and its closed state code stay as they are** (v0.4 adds no box state;
  the why is a separate `cause`). So **v0.1's to v0.3's golden replays
  are expected to keep their checkpoints, `result.json` and
  `stream.ndjson` through every chunk**. Saves owe nothing to the past
  until v1.0 (spec D302): a chunk that finds keeping one costly may
  re-record it, says why in its report, and the driver logs it in the
  wave log; never silently, never with `make golden`.
- **The engine says 0.3.0 until the release gate**, as v0.3 did (its
  spec D228): saves and validation reports carry it and the golden and
  fixture tests compare them byte for byte. The release gate sets
  0.4.0.
- **A scenario with no `hardware` block plays exactly as before,** its
  notices, listing and validation report included. Chunk 4's objective
  kind and warnings are the one v0.4 change a hardware-free scenario
  can meet, and only when it uses them (A7's warning: a
  `customer_count` above the start); and, from chunk 16, an offer's
  listing label in words ("Accept offer: …", spec D392), a display
  string no replay records.
- **Hardware data from disk, saves from the canonical JSON.** The
  catalogue under `hardware/` is read at load; a scenario's canonical
  JSON writes every model it uses resolved, so a save never reads
  `hardware/` to replay (MS §7.2). A chunk that finds replay reading
  the catalogue stops.
- **The player character's rewordings wait for its atoms** (spec D308,
  G2): chunk 4, chunk 22's objective words and chunk 23 do not start
  before the player character document is declared intent.
- **Rewording `first-server` moves its validation report** (chunk 23):
  until chunk 23 merges, every Go chunk checks it unchanged (Workflow
  deltas); chunk 23 rewrites it, and from its merge the committed one
  is the reference.
- **The UI holds no rule** (MS §12.1, §16): every date, delay, cost,
  status and estimate comes from the server; a UI chunk that finds
  itself computing one stops and asks spec-writer for a field.
  **Unreachable and down stay alike** to the player (MS §16 item 7):
  no chunk adds a hint telling them apart.
- **Design is cited, not restated;** a gap goes to ux-writer (a design
  gate), never to a guess. A call the owner changes at G8 becomes a
  correction.
- **The word "part".** The UI store already names its stream read
  parts `Part` and `PARTS` (`web/src/stores/game.ts`); chunk 17 names
  hardware parts `HardwarePart` (or renames the store's to `ReadPart`)
  so the two never mix.
- **Tests stay to the point** (v0.1's rule): no chunk and no wave gate
  plays a whole scenario; the whole-game checks run at the release
  gate. Chunks 23 and 24's playtests are the scenarios' own acceptance.
- **No data preflight.** The project has no data register, and v0.4
  adds no personal data (MS §18).
- **No new dependency is expected** (MS §16): the catalogue files are
  YAML, read with `go.yaml.in/yaml/v4`, already the scenario loader's;
  the UI keeps its stack. The `Dockerfile` gains a `COPY hardware/`
  line (chunk 1), no base image change. A chunk that needs a package
  or a version change stops for a dependency check (skill
  `dependency-gating-protocol`).

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | **This plan's approval.** The owner reads and approves it (recorded in `decisions.md`). | owner | wave 1 | done (2026-12-10, spec D314) |
| G2 | **The player character as declared intent** (spec D308): `documentalist` ingests [player-character.md](../../player-character.md) as atoms, rule OW and the audit's engine rows among them, before any rewording is built. Best done before wave 1's preflight, which then reads it. | documentalist | chunks 4, 22, 23 | done (2026-12-10, f45139e) |
| G3 | **Intent refined over §12.1–§12.3** (spec D310–D313: the view's fields settled with the design set, ingested after the master spec): the player view's, the listing's, the notices' and the frames' fields as atoms, chunk 4's (§12.3 item 19, the push mode; built in wave 1, spec D325) among them. At the latest in wave 4's preflight. | documentalist | chunk 13; wave 5 | done (2026-12-10, ATD e46bb88, documentalist, wave 4's preflight; spec D377) |
| G4 | **The design set validated and its specimens approved:** ux-critic ALIGNED after the §12.3 fold-in; the owner approved v0.4's specimens with no change (ux D185, 032be88). The build cites the root documents; the freeze into `ui_ux/versions/v0.4/` is ux-writer's at the release gate. | ux-writer, ux-critic, owner | wave 5 | done (2026-12-10, ux D185) |
| G5 | **`v0.4-prep` merged into `main`** (the spec, the design set, this plan), after G1; wave 1 is cut from that `main`. | wave driver | wave 1 | done (2026-12-10, 493a054) |
| G6 | **O36 (ux Q66): is the landlord's internet line billed on shared premises?** Ruled no: the rent covers it; no `service_fee`, no Costs row, its `monthly` null (spec D349). | owner | chunk 8; chunk 13 (a line's `monthly`) | done (2026-12-10, spec D349, the owner: "i'll bow to your recomendations for now, if needed we will alter these revisions afterward") |
| G7 | **The game master's brief for the audit's rewordings** ([player-character.md §7](../../player-character.md), rows A8–A13; launch-week with `push_prospects_lost_at_most`, spec D307): the four scenarios' briefings, offers and objectives, the template and `scenario-writing`'s step 4, written for the `game-master` agent. Written: [gm-brief-player-character.md](gm-brief-player-character.md) (spec D402, D404). | spec-writer | chunk 23 | done (2026-12-11, spec D402) |
| G8 | **The owner's end review of v0.4's delegated calls:** ux D144–D183 and spec W26–W36 ([review.md](review.md)). A call the owner changes becomes a ruling and a correction to the design or the plan; no wave waits on it. Also W37–W41, wave 3's forced STABLE revisions (R9.3, R9.5, R12.1, R12.3, spec D365) and wave 4's (`req_player_view`, `rule_scenarios_listing`, `rule_player_view_costs_block` at the preflight; `req_headless_tools` and the ARCH atoms of chunks 13–15's Revisions at the sync; spec D377) among them, and the contract's version (spec D380). W42, wave 4's chunk owners' calls, with chunk 16's forced STABLE revisions (`module_validate`, `rule_validator_report_contents`, the runway, spec D382). W43, wave 5's preflight: its forced STABLE revisions (R17.1–R17.3, R18.1, R22.1, R22.2, spec D386), the support tickets' words in one chunk (D387), the office known even offline (D388), the first frame's read (D389). W44, wave 5's chunk owners' calls and spec points (spec D390–D401): the reinstall's kind, the listing's labels in words, objectives named by segment and account, the push's read, the ticket form's read, the Site tab's parity, chunk 25; with ux D188–D206. W45, G7's game master brief (spec D402, D404): launch-week's two objectives, the skill files by the chunk owner. W46, chunk 24's game master requests (spec D413, O51–O55). And wave 6's preflight (documentalist d0a3eb7): `specification_ui_connection_reads` (STABLE ARCH) forced, and `rule_ui_offers_exactly_the_listing` (STABLE BUSINESS) says "for the selected box" only, a possible widening to sites for the owner. | owner | the release gate (recorded) | open |
| G9 | **Earlier versions' owner items:** v0.3's G6–G9 and H2, v0.2's G9–G13, H1 and H2. Not v0.4's to clear; the release gate records their state. | owner | nothing in v0.4's waves | open |
| G10 | **CI on GitHub** for v0.4's merges, once the owner pushes `main`. | owner | the release gate (recorded) | open |
| G12 | **The objectives' "reach" words** (spec D316): ux-writer adds to the design's customer-count words (briefing, rail, result) the case `floor` false, "Reach at least 8 customers in Bakeries…", and an offer's added objective as the server words it (row A14). | ux-writer | chunk 22 | done (2026-12-10, ux D187, 53b1fd6) |
| G13 | **The owner's sign-off on wave 1's revisions** (spec D323): the wave 1 preflight's P1–P6 and P8–P13, written into chunks 1–4's Revisions lines after the plan's approval. P7 needs none (approved with D300). No chunk waits; the wave 1 sync applies only those signed off and reports the rest as pending. | owner | wave 1's sync (those revisions) | done (2026-12-10, the owner: "i agree with current plan, you may proceed for the full v0.4") |
| G14 | **The owner's sign-off on wave 2's two meaning changes** (spec D348): of chunks 5–8's Revisions, the two that change a STABLE business atom's meaning: R7.10 (`rule_resize_action`: a size marked `more` or `hidden` not offered, spec D343) and R8.8 (`rule_notice_kinds`: billing's `expenses` include the service fees, spec D344). Every other wave 2 Revision is an additive enumeration update, covered by the owner's go for the whole of v0.4. No chunk waits; the wave 2 sync applies those two only once signed off and reports them as pending otherwise. | owner | wave 2's sync (R7.10, R8.8) | done (2026-12-10, spec D350, the owner: "i'll bow to your recomendations for now, if needed we will alter these revisions afterward") |
| G15 | **Wave 5's carry-overs' design** (spec D393, D395): ux-writer words a push objective by its segment and an account objective by `account_label` (ux D205 and the account words revised; ux Q67 closed), and the repair ticket form's state while its listing read is under way. | ux-writer | chunk 25 | done (2026-12-11, ux D207–D209, 1b87911) |
| G11 | **The design set's two small follow-ups** ([ui_ux/todo.md](../../../ui_ux/todo.md)): the View menu and run-until popover under a firing alert's strip (a v0.2 layering), and the map specimen's scaling (review page only). Neither is v0.4's design; a change to the layering becomes a correction. | ux-writer | nothing in v0.4's waves | done (2026-12-11, ux D212, D213, 1c22f2a: menus, popovers and tips draw over the alert strip, as built; the frozen map specimen's scaling a known flaw of review material) |

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 3, 4 | G1, G5; chunk 4: G2 | merged |
| 2 | 5, 6, 7, 8 | wave 1 | merged |
| 3 | 9, 10, 11, 12 | wave 2 | merged |
| 4 | 13, 14, 15 | wave 3, G3 | merged |
| 5 | 17, 18, 19, 20, 21, 22 | wave 4, G3, G4; chunk 22: G2, G12 | merged |
| 6 | 16, 23, 24, 25 | wave 4 (chunk 23: G7; chunk 25: wave 5, G15) | merged |

Wave 6 depends on wave 4 only, but for chunk 25 (wave 5's UI
carry-overs, spec D397); it runs after wave 5 so that the
playtests meet the finished game. Chunk 16 sits in wave 6 by the filling rule (numbers never imply
order): its golden cases need chunk 13's stream, and wave 4 would
otherwise chain it behind chunks 13 and 14.

In-wave edges, each a chain of two whose interface a capture fixes in
the wave preflight:

- wave 1: 1 → 2 (W1-a: the part model, the kind registries, where
  `hardware/` is found, and the resolution into canonical JSON);
- wave 2: 5 → 6, 5 → 7 and 5 → 8 (W2-a: the hardware state section,
  the hardware instants' queue and order, a part's generation and
  draw, a box's `cause`, the part list chunk 8's service fees read;
  W2-b: the shop's state inside that section);
- wave 3: 9 → 11 and 9 → 12 (W3-a: the player's location in the
  state, the listing's target kinds `site` and `part`, the `by`
  options with the server's delay and cost, a hardware action's
  application path; W3-b: the known-state projection); if chunk 9
  splits, 9a → 11 and 9b → 12, the halves one chunk for the edge rule;
- wave 4: none;
- wave 5: 17 → 18, 19, 20, 21, 22 (W5-a: the game store's v0.4
  slices, the re-read on `hardware_rev`, the rail's tab list with a
  Site stub, the Suppliers drawer's stub and its top bar button, and
  the Part Row and Repair Form both the Site tab and the Box tab use);
- wave 6: 23 → 24 (the reworded `scenario-writing` skill chunk 24's
  game master reads; no capture: tooling stays out of the intent
  record, spec D83) and 16 → 24 (the validator's runway in chunk 24's
  reports, the CLI's actions text its playtests read; no capture: the
  master spec fixes both, §12 and §14, spec D382, D383).

```
w1   1 catalogue: kinds, models, hardware/, check ──→ 2 scenario's hardware block, resolution, stage 3 ← 1
     3 carry-overs: flow.Minute, fuzz on the real registry, open strings
     4 push_prospects_lost_at_most, the audit's engine rows ← G2
w2   5 hardware state, failure draws, arrays, PSUs ← 2 ──→ 6 power cuts, outages, UPS, reachability ← 5
                                                   ├──→ 7 the shop: marks, unlock_models, catalogue_change ← 2
                                                   └──→ 8 money: ledger kinds, service fees, owned boxes ← 2, 5
w3   9 location, travel, doers, orders, swap, install ← 5,6,7,8 ──→ 11 suppliers, clocks, tickets ← 5,6
                                                           └──→ 12 the hardware sensor, what is known, hardware_rev ← 5,6
     10 rebuilds, reinstalls, restart on a site box ← 5,6
w4   13 view, API, stream, CLI ← 3,4,5–12, G3
     14 validator ← 4,5–11
     15 skills and generated references ← 1,2,9–12
w5   17 UI data layer, notices, glossary, part row, repair form ← 13, G3 ──→ 18 sites on the map, location
                                                                      ├─→ 19 the Site tab
                                                                      ├─→ 20 the Box tab's hardware, repairs
                                                                      ├─→ 21 the Suppliers drawer
                                                                      └─→ 22 money, briefing, result, rules, objective words ← G2, G12
w6   16 golden cases, v0.4 reference, budget, wave 4's carry-overs ← 13,14 ──→ 24
     23 the audit's rewordings (game master) ← 4,14,15, G7 ──→ 24 the three new scenarios ← 14,15,16,23
     25 wave 5's UI carry-overs: objectives' names, push read, ticket form read, Site tab parity ← w5, G15
release gate ← every wave, G8–G10 recorded
```

**Critical path:** G1 → 1 → 2 → 5 → 6 → 9 → 11 → 13 → 17 → 19 →
release gate.

## Workflow deltas

- **κ = 2** (the owner's standing setting, kept from v0.1 to v0.3).
- **Branches and worktrees:** waves are `v0.4-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.4-w<n>`, cut from `main` (wave 1
  once G5 has merged `v0.4-prep`); chunks are `v0.4-c<id>-<slug>` in
  `/home/bastien/work/arch_gm-wt/v0.4-c<id>-<slug>`; the release gate
  is `v0.4-rg`. Never the main checkout. **Each gated wave merges into
  `main` on the owner's word**; v0.3's delegation to merge (spec D186,
  kept for v0.3) does not carry over unless the owner renews it.
  **Nobody pushes:** the owner pushes `main` (G10).
- **Shared lists**, under the model's in-wave rule: `Makefile`'s
  targets; `internal/content/register.go`'s registrations;
  `internal/content/notice_kinds.go` and
  `internal/content/ledger_entry_kinds.go`; `internal/registry/registry.go`'s
  `Set` and `internal/registry/engine.go`'s interfaces (each chunk adds
  its own registry, method or target kind); the scenario types and
  rules in `internal/scenario/types.go`, `internal/scenario/decode.go`
  and `internal/scenario/semantics.go` (each mechanic adds its fields
  and stage-3 rules); the presence flags of `optionalSections` in
  `internal/sim/encode.go` and `decode.go` (chunk 4's and chunk 5's
  sections, appended; later chunks append their state inside the
  hardware section, in W2-a's order); the hardware instants' kinds table in
  `internal/sim/hardware.go` (chunk 5 creates it with the order of MS
  §8.2, W2-a; chunks 6, 9, 10, 11 add their own kinds); the phase calls
  in `internal/sim/tick.go`; the observables table in
  `internal/sim/observables.go`; `internal/sim/notices.go`'s kinds (a
  chunk's notices are emitted from its own file through the existing
  `notify`); `internal/sim/result.go`'s checks and totals;
  `internal/ledger/billing.go`'s booking functions and
  `internal/ledger/journal.go`'s entry kinds; `internal/avail/avail.go`'s
  target kinds and parameter choices; the warning codes and their
  checks in `internal/validate/warnings.go`; the `docs` and `overrides`
  maps of `internal/httpapi/schema.go`; the invalid fixtures under
  `testdata/scenarios/invalid/` (one per new stage-3 rule, each chunk
  its own); the UI test scenarios under `testdata/scenarios/ui/`; the
  generated `schema/*.schema.json`,
  `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`, chunk 15's
  `.claude/skills/hardware-catalogue/models.md` and `kinds.md`,
  `web/src/api/types.gen.ts` and `web/tests/golden/` (regenerated with
  `make generate` at each merge, never merged by hand);
  `web/src/stores/game.ts`'s slices, `web/src/messages.ts`,
  `web/src/glossary.json`, `web/src/notices.ts`'s wording table,
  `web/src/gameScreen.ts`'s `TABS` and `web/src/components/Rail.vue`;
  `docs/lexicon.md`.
- **Chunk checks**, in addition to the model's and to v0.3's (which
  stay: `make check-env`, `make lint` or its half, `go test` on the
  packages touched, `make generate` then `git diff --exit-code`,
  `doc-ids lint spec` and `doc-get lint plan` when `specs/` is touched;
  a `web/` change: `npm --prefix web run lint` and its unit tests; a
  screen built or changed: its own E2E spec on Chromium,
  `make e2e E2E_SPEC=<spec>`):
  - **every chunk:** the golden replays in check mode
    (`go test ./internal/save -run '^TestGolden$'`) pass with their
    checkpoints, `result.json` and `stream.ndjson` unchanged (or a
    re-recording reported, Read first). **Never `make golden`** in a
    chunk or a wave, except where this plan rules a chunk adds cases:
    chunk 16 records its new cases only, and the existing files come
    out byte-identical.
  - **every Go chunk before chunk 23's merge:** `first-server`'s
    validation report unchanged (item 1): `make build`, copy
    `scenarios/first-server/` to `<scratch>/first-server/`, run
    `bin/archgm validate --write` on it, and `diff` its
    `validation.json` with the committed one; no difference.
  - **every chunk that adds a model file or a kind:** `archgm hardware
    check` passes (from chunk 1).
  - a new registry entry: the registry's documentation test passes.
- **Wave gate (the full quality command):** `make lint test`, then
  `make generate` and `git diff --exit-code`, the golden replays in
  check mode, `doc-ids lint spec`, the first-server validation diff
  above (until chunk 23), `archgm hardware check`, `make quality`
  against the committed baseline (a worse figure is a defect, traced
  to its chunk; moving the baseline is a logged decision); from wave 5,
  `make e2e` (every spec, Chromium and Firefox), the lockfile check
  and the bundle size against the previous wave; M1 at every wave; the
  measurements this plan assigns to the wave; then the documentalist
  sync, after the tests. Never the whole-game checks.
- **The sweep** is the whole-game check (`make whole-game`, which runs
  `make golden` and the image check): at the release gate only.
- **Performance figures** on the reference machine (`armenelos`), with
  the processor and versions recorded; a virtual machine's or CI's
  figure never gates.
- **Design tokens and components:** every interface chunk builds with
  the `ui_common.css` blocks its design pieces name, the v0.4 blocks
  marked in its comments, never with values of its own.
- **Design changes during the build** go to ux-writer on the wave
  branch (a design gate for the chunk waiting on it).
- **Game master and playtester** (chunks 23, 24): the chunk owner
  starts the `game-master` agent with each brief and the `bin/playtest`
  launcher (built by `make build`) for each playtest; it never writes a
  scenario or plays one itself.

## Measurements and hand checks

| Measurement or check | Who runs it | Records |
|---|---|---|
| M1. `first-server`: a tick's mean (≤ 2 µs, ceiling 10 µs) and a six-week idle run (≤ 10 s), `archgm bench` | every wave gate | figures, machine |
| M2. The v0.4 reference scenario: a tick's mean (≤ 5 µs, ceiling 20 µs), an eight-week idle run (≤ 30 s), its full validation (≤ 3 min) | chunk 16, at wave 6's gate; again at the release gate | figures, machine |
| M3. The UI's bundle size, compressed, against v0.3's figure and the 1 MiB ceiling. Watch: chunk 2 grew the generated `schema/scenario-v1.schema.json` by about 1,300 lines and `web/src/api/types.gen.ts` by about 1,500 (each model entry repeats every part kind's fields in an `allOf`); types compile away, but a schema bundled or a type pulled into runtime code would show here (spec D341) | every wave gate from wave 5 | bytes |
| M4. A quiet tick's cost with hardware: chunk 5's test scenario `first-server-hardware` (first-server with a `hardware` block, `testdata/scenarios/valid/`), its tick with no hardware instant due, against `first-server` without the block (MS §17.3: one comparison); the v0.4 reference (chunk 16) is M2's | chunk 5 (a benchmark), at wave 2's gate | figures, machine |
| H1. A keyboard-only pass of v0.4's new screens and states (the Site tab, the repair form, the Suppliers drawer, the shop's order form) | the release gate's driver | pass or fail per screen |
| H2. Unreachable and down alike: on one site box made unreachable (a switch failed) and one dead (its PSU failed), the map, the Box tab and the gauges show the same "no data" and the same controls | chunk 20 (an E2E assertion), again by hand at the release gate | pass or fail |

## Chunks

### Chunk 1 — The hardware catalogue: kinds, models and their check

Status: merged (w1, 93f57c3 + 9b7cda0)
Record: 1a 93f57c3, merge 3b312b2; 1b 9b7cda0, merge 11a9fe9; gate fix 9a4b23c. Calls confirmed by spec D336; the reader passed in (module_hardware_catalogue, 766a95e).
Wave: 1
Depends on: G1, G5
Architecture capture: W1-a: the part model (`internal/hardware`'s
`Model`, its kind fields, its curves per preset), the registries of
part kinds, array levels, site kinds and supplier kinds and what an
entry provides, and where `hardware/` is found: a `--hardware <dir>`
option on `serve`, `validate` and `author new`, default `hardware`
(as `--scenarios` defaults to `scenarios`), `/game/hardware` in the
image. Atoms: `rule_hardware_models_resolved_into_scenario`,
`req_hardware_catalogue`. Captured (0b283d7):
`module_hardware_catalogue`, `specification_hardware_kind_registries`,
`specification_hardware_directory`.

- Goal: the GM-owned catalogue exists and is checked: the kinds as
  registries, the ten starting models as files, a loader and
  `archgm hardware check`.
- Scope: in: registries `PartKinds`, `ArrayLevels`, `SiteKinds`,
  `SupplierKinds`, their entries' documentation and data; their
  behaviour comes with chunks 5–11. **Each entry's implementation is a
  static value of its kind's own type, never nil** (spec D324), so
  `module_registry`'s completeness check holds as written: its
  registry's interface starts with the data the master spec states
  for the kind and chunks 1–2 read (a part kind's fields, units,
  ranges and where it is installed, §7.3, §8.1; an array level's disk
  counts, §6.3; a site kind's network ownership, §6.1), and a kind
  with nothing read yet (the supplier kinds) gets a value of its type
  behind an interface its later chunk fills; `CheckComplete` checks the
  four registries like the others, no clause relaxed. The package
  `internal/hardware` (the model type, reading `hardware/` with the
  limits of MS §7.2, checking a model
  against its kind's fields and ranges of MS §7.3, the curve's bands);
  the ten models of MS §7.6 with their sources and assumptions;
  `archgm hardware check` (every file valid; for each model, the
  scenarios under `scenarios/` that use it, read through the reader's
  node tree, so no scenario semantics); the image carries `hardware/`.
  Out: a scenario's `hardware` block (chunk 2); failure draws
  (chunk 5); the GM's skill and generated references (chunk 15).
- Creates: `internal/hardware/model.go`,
  `internal/hardware/catalogue.go`, `internal/hardware/check.go`,
  `internal/hardware/hardware_test.go`; `internal/content/part_kinds.go`,
  `internal/content/array_levels.go`, `internal/content/site_kinds.go`,
  `internal/content/supplier_kinds.go`; `internal/cli/hardware.go`,
  `internal/cli/hardware_test.go`; `hardware/hdd-4tb-nas.yaml`,
  `hardware/hdd-4tb-pro.yaml`, `hardware/ssd-1tb.yaml`,
  `hardware/psu-550w.yaml`, `hardware/switch-8p.yaml`,
  `hardware/ups-1500va.yaml`, `hardware/isp-consumer.yaml`,
  `hardware/isp-pro.yaml`, `hardware/isp-enterprise.yaml`,
  `hardware/support-nbd.yaml`; `internal/hardware/testdata/` (invalid
  model files, one per check).
- Changes: `internal/cli/commands.go`, `Dockerfile` (`COPY hardware/
  /game/hardware/`, and its `CMD` gains `--hardware /game/hardware` as
  it names `--scenarios /game/scenarios`: the image runs with no
  working directory holding `hardware/`, spec D326),
  `tools/image-check.sh` (the hardware folder beside a bind-mounted
  scenarios folder), `.dockerignore` if it needs it.
- Shared: `internal/registry/registry.go`, `internal/registry/engine.go`,
  `internal/content/register.go`, `Makefile`, `docs/lexicon.md`.
- Interfaces: `registry.Set`, `NewSet` — `internal/registry/registry.go`;
  `command`, `classHeadless` — `internal/cli/cli.go`; `scenario.Read`
  (node tree) — `internal/scenario/reader.go`; the
  research note behind MS §7.6 — `docs/research/on-prem-hardware.md`.
- Spec sections: [7.1](master-spec.md#71-what-it-is),
  [7.2](master-spec.md#72-where-it-lives),
  [7.3](master-spec.md#73-a-models-fields),
  [7.6](master-spec.md#76-the-starting-catalogue),
  [8.1](master-spec.md#81-part-kinds-and-the-asset-inventory),
  [19](master-spec.md#19-architectural-decisions-and-their-reasoning);
  item 3.
- Atoms: `req_hardware_catalogue`, `req_sites` (the parent of
  `SiteKinds`), `req_starting_hardware_catalogue`,
  `rule_published_model_never_changes_meaning`,
  `rule_failure_rate_presets`, `rule_supplier_kinds`,
  `rule_array_levels_and_states`,
  `user_story_game_master_adds_a_hardware_model`.
- Revisions (added after the plan's approval; the sync applies them
  once the owner signs off, G13, spec D323): `module_registry`:
  "Eleven registries" becomes fifteen, with `PartKinds`, `ArrayLevels`,
  `SiteKinds`, `SupplierKinds` (P1; its objective-mode clause is
  chunk 4's); `specification_game_image`: `/game/hardware/` in the
  layout, the default command's `--hardware /game/hardware`, the image
  check's hardware folder, its size figures (P2).
- Done when: every entry of the four registries passes `CheckComplete`
  with a non-nil implementation; the ten files load and pass the
  check; each invalid fixture fails with its own message; `archgm hardware check` lists,
  per model, the scenarios using it (none yet); `make build` then a
  local image build carries `/game/hardware/` and its default command
  names it.
- Verification: chunk checks.
- Split rule: 1a the registries and their entries; 1b the package
  `internal/hardware`, the model files, the check and the image.

### Chunk 2 — A scenario's hardware block, resolved into its canonical JSON

Status: merged (w1, c44c2c4)
Record: c44c2c4, merge 754954f; gate fixes 5be44e7, 3a5deee, e290e8a. Calls confirmed by spec D338; two corrected: site ids join the shared namespace (D339, chunk 9), a model's `shop: shown` left out of canonical JSON (D340, chunk 7).
Wave: 1
Depends on: G1, G5, chunk 1 (in-wave, W1-a)
Architecture capture: W1-a (above): the resolution of `use` and its
overrides into the full model written in canonical JSON, and every
v0.4 field written only when it departs from its default. Captured
(0b283d7): `specification_scenario_hardware_resolution`,
`specification_hardware_directory`.

- Goal: a scenario can declare its preset, disclosure, the player's
  start, its models, sites and site boxes, and its canonical JSON
  carries every model it uses resolved, so its hash names that
  hardware.
- Scope: in: the `hardware` block of MS §7.4 (preset, `disclose`,
  `player_at`, `models` with `use` and overrides or inline, `sites`
  with the traits of MS §6.2, the landlord's default); a box's `site`
  and `hardware` (array, PSUs, support, `reinstall_time`, MS §6.3);
  sizes' optional `shop` and `reason` (the field, its behaviour in
  chunk 7); reading the catalogue through the `--hardware` option on
  `serve`, `validate`, `author new` and the live driver's scenario
  listing; canonical JSON with each resolved model written in full as
  an inline model, with no `use`, so the canonical text loads with no
  catalogue (MS §7.2; spec D326) (a test that a scenario's hash moves
  only with a model it uses); stage 3's
  additions of MS §14 (models resolved and covering the preset;
  references; unique part ids; kinds in their places; counts and
  levels; no network gear on a `shared` site's player side; a site
  box's sizes; a segment reaching a site box on a site with no line);
  the limits of MS §17.2; the scenario schema. Out: any behaviour of
  the hardware in play (wave 2); the validator's runs (chunk 14).
- Creates: `internal/scenario/hardware.go` (types and decoding of the
  block), `internal/scenario/hardware_semantics.go`,
  `internal/scenario/hardware_test.go`,
  `internal/scenario/canonical_hardware_test.go`;
  `testdata/scenarios/valid/hardware-minimal/scenario.yaml` (an office,
  a RAID 1 server, a line, a switch).
- Changes: `internal/scenario/canonical.go`,
  `internal/scenario/schema.go`, `internal/scenario/decode.go`
  (`LoadFile`'s catalogue argument), `internal/cli/serve.go`,
  `internal/cli/validate.go`, `internal/cli/author_new.go`,
  `internal/cli/registries.go` if the catalogue travels with it,
  `internal/live/driver.go`, `internal/validate/validate.go` (`File`'s
  catalogue argument); `schema/scenario-v1.schema.json` (generated).
- Shared: `internal/scenario/types.go`, `internal/scenario/semantics.go`,
  `testdata/scenarios/invalid/` (one fixture per new rule).
- Interfaces: `hardware.Model`, `hardware.Catalogue` — chunk 1;
  `scenario.Load`, `LoadFile` — `internal/scenario/decode.go`;
  `checkSemantics` — `internal/scenario/semantics.go`; the canonical rule
  for fields added later — `internal/scenario/canonical.go` (`due`,
  `active`).
- Spec sections: [5](master-spec.md#5-what-v04-builds-on-and-what-stays-identical),
  [6.2](master-spec.md#62-traits), [6.3](master-spec.md#63-boxes-on-sites),
  [7.2](master-spec.md#72-where-it-lives),
  [7.4](master-spec.md#74-in-a-scenario),
  [14](master-spec.md#14-validator),
  [17.2](master-spec.md#172-limits-input); items 1, 3, 6.
- Atoms: `rule_hardware_models_resolved_into_scenario`,
  `rule_scenario_hardware_models`, `rule_scenario_canonical_json`,
  `rule_boxes_on_sites`, `req_sites`,
  `rule_shared_premises_network_is_the_landlords`,
  `rule_site_box_never_resized`, `rule_scenario_size_limits`,
  `rule_validator_hardware_checks`, `rule_old_scenarios_play_unchanged`.
- Revisions (added after the plan's approval; the sync applies them
  once the owner signs off, G13, spec D323):
  `specification_scenario_canonical_json`: v0.4's hardware fields join
  the omitted-at-default list, and resolved models are written whole
  and inline (P3); `entity_scenario`: the `hardware` block, a box's
  `site` and `hardware`, a size's `shop` and `reason` (P4; its push
  mode is chunk 4's); `api_http_server`: `serve`'s `--hardware`, and
  `req_http_api`'s `serve` synopsis if it lists the options (P5);
  `api_author_commands`: `author new … [--hardware <dir>]` (P6).
- Done when: `hardware-minimal` loads; its canonical JSON holds its
  models resolved, inline with no `use`, and loads back to the same
  value with no catalogue; changing a model it does not use leaves its
  hash unchanged and one it uses moves it; every invalid fixture fails with
  its own finding; every existing scenario's canonical JSON and hash
  are unchanged.
- Verification: chunk checks.
- Split rule: 2a the block's types, decoding, resolution, canonical
  JSON and the `--hardware` option; 2b stage 3, the limits and the
  invalid fixtures.

### Chunk 3 — Carry-overs: the dead minute type, the fuzz on the real registry, two open strings

Status: merged (w1, cef0adf)
Record: cef0adf, merge 6f675c6. No deviation.
Wave: 1
Depends on: G1, G5
Architecture capture: none (the link moves are named in MS §5).

- Goal: v0.3's three carry-overs and v0.4's two widened enumerations,
  before the mechanics build on them.
- Scope: in: `flow.Minute` and its methods removed (keep
  `flow.BoxMinute`, which the simulation uses), its tests moved or
  dropped, the links of `entity_flow_minute_integrals` and
  `rule_slow_layers_read_minute_integrals` moved to the simulation's
  minute sums (`internal/sim/tick.go`'s `addMinute`,
  `internal/sim/segments.go`'s `journeyMinute`); the canonical-JSON
  fuzz seeded against the real registry (`content.Register`) beside
  the stand-ins, which stay for the unit tests; the box `state` and
  the upcoming `kind` as strings whose known values the schema's
  description lists, in the API and stream schemas and the UI's types
  (MS §5). Out: any new value of either.
- Creates: none.
- Changes: `internal/flow/integrals.go`, `internal/flow/flow_test.go`,
  `internal/sim/tick.go` (link tags only), `internal/sim/segments.go`
  (link tags only), `internal/scenario/canonical_test.go`,
  `internal/stream/schema.go` if the stream carries either enum;
  `schema/api-v1.schema.json`, `schema/stream-v1.schema.json`,
  `web/src/api/types.gen.ts` (generated); `web/src/components/rail/BoxTab.vue`
  and `web/src/messages.ts` only if their use of the closed unions no
  longer type-checks.
- Shared: `internal/httpapi/schema.go` (`overrides`: `view.BoxStatus.state`,
  `view.Upcoming.kind`).
- Interfaces: `standIns` — `internal/scenario/standins_test.go`;
  `content.Register` — `internal/content/register.go`.
- Spec sections: [5](master-spec.md#5-what-v04-builds-on-and-what-stays-identical),
  [17.1](master-spec.md#171-tests); items 5, 10.
- Atoms: `rule_open_box_state_and_upcoming_kind`,
  `entity_flow_minute_integrals`,
  `rule_slow_layers_read_minute_integrals`,
  `rule_scenario_canonical_json`.
- Revisions: `entity_state_document`: a box's `state` an open string
  (P8's chunk 3 part; added after the plan's approval, applied once
  the owner signs off, G13, spec D323). `entity_flow_minute_integrals`
  (P7): its code link moves from
  `internal/flow/integrals.go` to the simulation's minute sums (MS §5,
  signed off with D300's revisions).
- Done when: `deadcode` (in `make quality`) no longer reports the
  minute type; `atd` finds no dangling link; the fuzz runs a seed
  corpus from the real registry for its time box; the two schemas
  describe the fields as strings with their known values listed.
- Verification: chunk checks; `make quality`'s deadcode figure is this
  chunk's point.

### Chunk 4 — The launch's objective kind and the audit's engine rows

Status: merged (w1, d84edba)
Record: d84edba, merge 53be92a; gate fix e290e8a (tests). Calls confirmed by spec D337.
Wave: 1
Depends on: G1, G2, G5
Architecture capture: W1-b: a push's prospects not won, counted per
push, in its own optional state section present only when a scenario
has a `push_prospects_lost_at_most` objective (so `pushesSection` and
every existing save stay as they are); the counting objective's
`since` generalised from its hard-coded kind. Atom:
`rule_objective_push_prospects_lost_at_most`. Captured (0b283d7):
`specification_push_prospects_lost_count`.
**The view fields it adds come before G3's atoms** (spec D325): `of`,
`floor`, each segment's starting customers and the push mode with its
start and end are built here, in wave 1, while G3 ingests the view's
fields by wave 4. The wave 1 sync reports them as code with no
ARCHITECTURE atom yet, an expected gap that G3 closes, not drift; the
state document's side is revision P8 below.

- Goal: the objective kind of MS §15.1 and the player character
  audit's engine rows: the catalogue's guidance (A3–A6) and the
  validator's teaching warning (A7).
- Scope: in: objective kind `push_prospects_lost_at_most` (`push`,
  `at_most`), failed, met, pending, unresolved as MS §15.1 says,
  refusing `on`/`during` and a background or conditional push
  (`push_objective_timing`); the per-push count; the player view's
  mode "over {push}" with the push's start and end once announced
  (the view field, the UI words in chunk 22); a customer-count
  objective's `of` and `floor` and every segment's customers at the
  start, in the listing and the state (MS §12.3 item 19); the
  `WhenToUse` texts of `customer_count`, `mrr_at_least`, `opportunity`
  and `marketing_push` (rows A3–A6, A3 as D315 corrected it); the
  offer effect `add_objective`'s text with its verb, "keep at least"
  or "reach at least" (row A14); the warnings: a `customer_count`
  above the segment's starting customers with no offer to add them
  (A7), and the new kind met by the idle run. Out: the UI's words
  (chunk 22); launch-week's rewording (chunk 23).
- Creates: `internal/content/push_prospects_lost_at_most.go`,
  `internal/sim/push_objective.go` (the section and the count),
  `internal/sim/push_objective_test.go`;
  `testdata/scenarios/invalid/push-objective-timing/scenario.yaml`.
- Changes: `internal/sim/objectives.go` (`counting`, `sinceSection`'s
  presence), `internal/sim/push.go` (the count's hook in
  `conversionStage`), `internal/scenario/objectives.go`,
  `internal/content/customer_count.go`, `internal/content/mrr_at_least.go`,
  `internal/content/opportunity.go`, `internal/content/marketing_push.go`,
  `internal/content/effects.go` (`objectiveWords`),
  `internal/content/effects_test.go`,
  `internal/view/view.go`, `internal/view/scenario.go`,
  `internal/view/view_test.go`; `.claude/skills/scenario-catalog/catalog.md`,
  `schema/api-v1.schema.json`, `schema/validation-report-v1.schema.json`,
  `web/src/api/types.gen.ts` (generated).
- Shared: `internal/content/register.go`, `internal/scenario/semantics.go`,
  `internal/sim/encode.go`, `internal/sim/result.go`,
  `internal/validate/warnings.go`, `internal/httpapi/schema.go`,
  `internal/registry/engine.go` (`ObjectiveModes`' fixed push mode),
  `internal/registry/registry.go` (`checkObjectiveModes`).
- Interfaces: `registry.ObjectiveCounter`, `ObjectiveInputs` —
  `internal/registry/engine.go`; `push` (acc, e, xe), `conversionStage`
  — `internal/sim/push.go`; `customers_lost_at_most` as the model of a
  counting kind — `internal/content/customers_lost_at_most.go`.
- Spec sections: [15.1](master-spec.md#151-objective-kind-push_prospects_lost_at_most-owners-ruling),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set),
  [3](master-spec.md#3-personas-and-goals-served); items 11, 12, 13.
- Atoms: `rule_objective_push_prospects_lost_at_most`,
  `rule_customer_count_objective_is_a_floor`,
  `rule_objective_mrr_at_least`, `rule_objectives_added_by_offers`;
  from G2: `req_objective_wording` (rule OW),
  `rule_guidance_customer_count_is_a_floor` (A3),
  `rule_guidance_mrr_at_least_floor_unless_offer` (A4),
  `rule_guidance_offers_say_who_brings_them` (A5),
  `rule_guidance_pushes_are_marketings` (A6),
  `rule_validator_warns_customer_count_above_start` (A7),
  `rule_offer_added_objective_words` (A14).
- Revisions (added after the plan's approval; the sync applies them
  once the owner signs off, G13, spec D323): `module_registry`: its
  completeness check's objective-mode clause accepts the fixed push
  mode (P1's chunk 4 part); `entity_scenario`: the fixed push mode
  (P4's chunk 4 part); `entity_state_document`: each segment's
  starting customers, an objective's `of` and `floor`, the push mode
  with its start and end (P8); `req_winning_and_losing`: "survive and
  account_renews take neither" adds `push_prospects_lost_at_most` (P9);
  `rule_validator_warnings`: its last sentence extends to the warnings
  an objective kind's own rules state (A7, MS §15.1's idle-run
  warning) (P10); `specification_objective_mode`: the new fixed mode,
  and the counts-since section's presence read from counting kinds
  (P11); `rule_objective_status`: the push objective among the
  unresolved examples (P12, optional);
  `api_registry_entry_interfaces`: `ObjectiveModes` gains the fixed
  push mode (P13).
- Done when: a unit test counts a fixed push's prospects not won by
  hand and judges each outcome; a background push refuses; the four
  `WhenToUse` texts say what rows A3–A6 propose; an offer's added
  objective of 8 customers in a segment that starts with none reads
  "A new objective: reach at least 8 customers in Bakeries…", and one
  at or below the start "keep at least"; a scenario asking 75 of 50
  warns, one asking 8 of 10 does not; every existing scenario's
  validation report is unchanged (first-server's checked; launch-week's
  gains A7's warning, expected until chunk 23).
- Verification: chunk checks.

### Chunk 5 — Hardware state, failure draws, arrays and power supplies

Status: merged (w2, 1c05fb9)
Record: 1c05fb9, merge 149f5c7; gate fix cfbe26f. Calls confirmed by D353; `InstallPart(id, place, at, model)`; part ids in play D354 (chunk 9).
Wave: 2
Depends on: chunk 2
Architecture capture: W2-a (captured in the wave 2 preflight:
`specification_hardware_state_section`,
`specification_hardware_instants_queue`,
`specification_part_failure_draw`, `specification_box_cause`,
`api_hardware_game_surface`,
`specification_run_without_drawn_failures`): the one optional section
`hardware` (the part list, each part's model, generation, install
instant, failed flag and pending failure instant, encoded; an array's
state and a box's `cause` derived from the section, never encoded;
later state appended inside it: power, then the shop, then wave 3's);
the hardware instants' queue: one comparison per quiet tick against
the earliest pending instant, the kinds table in the order of MS
§8.2 with ties in the scenario's order; a part's draw on
`part:<id>:<generation>` by the curve walk; the `Game` surface events
and actions use to fail, replace and install a part; the
`sim.Options` switch that leaves background failures out (the
validator's healthy run). Atoms:
`rule_part_failure_drawn_once_at_install`,
`rule_hardware_instants_order_in_a_tick`.

- Goal: parts fail when their draw says, arrays degrade and are lost,
  power supplies take a box down, deterministically and at the cost of
  one comparison on a quiet tick.
- Scope: in: the state section; the curve walk (`E = −ln(1 − u)`,
  bands' hazards, the preset, the part's age at install; a line's
  `per_year` as the hazard) under the engine's determinism rules; a
  new generation and draw on every replacement (the surface for chunks
  9–11); arrays `ok`, `degraded`, `lost` and their tolerances (the
  `rebuilding` state is chunk 10's); a box down when every PSU has
  failed or its array is lost, with its `cause` (`part`,
  `array_lost`), `crash` for v0.1's; event kind `part_failure` (target
  a part, felt or unnoticed); target kind `part` for events; M4.
  Out: power and reachability (chunk 6); every action (wave 3); what
  the player knows (chunk 12).
- Creates: `internal/hardware/curve.go`, `internal/hardware/curve_test.go`
  (the walk against hand-worked instants), `internal/sim/hardware.go`,
  `internal/sim/hardware_test.go`, `internal/content/part_failure.go`;
  `testdata/scenarios/valid/first-server-hardware/scenario.yaml`
  (first-server with a `hardware` block: one office, the box on it,
  a RAID 1, one PSU, a line; M4's and the tests' scenario);
  `testdata/scenarios/invalid/unknown-reference-event-target-part.yaml`.
- Changes: `internal/sim/state.go` (the section's place and the
  initial state), `internal/sim/boxes.go` (down for a part, the
  `cause`), `internal/sim/queue.go` if the instants ride a queue class,
  `internal/sim/bench_test.go` (M4's benchmark).
- Shared: `internal/sim/encode.go`, `internal/sim/decode.go`,
  `internal/sim/tick.go`, `internal/registry/engine.go`,
  `internal/content/register.go`, `internal/scenario/semantics.go` (a
  part target resolved among the part ids),
  `testdata/scenarios/invalid/`.
- Interfaces: `optionalSection` — `internal/sim/encode.go`; `rng.New`
  — `internal/rng/rng.go`; `backgroundTiming.Ticks` as the precedent
  for the arithmetic — `internal/content/timings.go`; `Change`,
  `BoxState` — `internal/registry/engine.go`; the scenario's hardware
  types — chunk 2.
- Spec sections: [8.1](master-spec.md#81-part-kinds-and-the-asset-inventory),
  [8.2](master-spec.md#82-failure-draws),
  [8.3](master-spec.md#83-arrays-rebuilds-and-lost-arrays),
  [17.3](master-spec.md#173-performance-budget); item 2.
- Atoms: `req_parts_and_failures`, `rule_part_failure_drawn_once_at_install`,
  `rule_hardware_instants_order_in_a_tick`, `rule_part_failure_event`,
  `rule_array_levels_and_states`, `rule_lost_array_is_an_outage_only`,
  `rule_site_box_states`, `rule_omniscient_box_cause`,
  `rule_state_encoded_only_when_present`, `req_deterministic_simulation`,
  `rule_event_target_and_expect_by_kind`, `rule_seeded_random_streams`,
  `rule_validator_runs_with_hardware` (the `Options` switch),
  `req_performance_budget_sites_and_hardware` (M4),
  `rule_box_changes_unannounced`.
- Revisions (wave 2's preflight; spec D348: additive, covered by the
  owner's go for v0.4): `api_registry_entry_interfaces`: target kind
  `TargetPart`, a part's index in the game's part list, and
  `part_failure`'s Fire (R5.1); `api_entry_state_access`: `FailPart`,
  `ReplacePart`, `RestorePart`, `InstallPart`, a part by its index
  (R5.2); `specification_event_target_kind`: target kind `part`,
  resolved among the part ids (R5.3); `entity_scenario`: a part's id
  as an event target (R5.4); `module_simulation`: the hardware state
  and first draws in `sim.New`, `Options.WithoutFailureDraws`, the
  hardware instants in class 2, `BoxCause`, stream
  `part:<id>:<generation>`, `hardware.go` (R5.5); `module_rng`: stream
  `part:<part-id>:<generation>` (R5.6);
  `specification_state_encoding`: sections `push_prospects_lost`
  (carried from wave 1) and `hardware`, and what is derived, not
  encoded (R5.7); `module_content`: `part_failure`, and wave 1's part
  kinds, array levels, site kinds, supplier kinds and
  `push_prospects_lost_at_most` (R5.8);
  `rule_event_declares_felt_or_unnoticed`: felt or unnoticed for a
  `part_failure` (R5.9; chunks 6 and 7 extend the same sentence);
  `entity_scenario_finding`: wave 1's stage 3 codes and
  `duplicate_id`'s and `reserved_id`'s glosses for sites, carried from
  wave 1 (R5.10).
- Done when: the curve walk matches hand-worked instants for a disk
  aged across two bands and for a line; a swap's new generation leaves
  every other part's instant unchanged; a RAID 1 of two degrades on one
  failure and is lost on two; a lone disk's failure loses its array; a
  box with its only PSU failed is down with cause `part`; a scripted
  `part_failure` on a failed part fires without effect; a box down
  for both a lost array and a failed PSU gives cause `array_lost` (MS
  §5's precedence); a snapshot round-trips the section; an event
  naming an unknown part fails with its own finding; M4 within one
  comparison's cost on `first-server-hardware`.
- Verification: chunk checks; M4 at wave 2's gate.

### Chunk 6 — Power cuts, network outages, the UPS and reachability

Status: merged (w2, 35bdd07 + 6e8f3ee)
Record: 6a 35bdd07, merge 163fb9f; 6b 6e8f3ee, merge 8e10884; gate fixes b146fb8, cfbe26f. Calls confirmed by D353; 6b's reach corrected by D355, D356 (chunk 12).
Wave: 2
Depends on: chunk 2, chunk 5 (in-wave, W2-a)
Architecture capture: W2-a (above), plus a site's power state
(`specification_site_power_state`) and reachability as a function
of the hardware state (`specification_site_reachability`:
`internal(S)`, `online(S)`), read by the flow input's `Serves` and by
chunk 12's player reach.

- Goal: sites lose power and network, a UPS covers what its runtime
  allows, and a site box serves only when its callers reach it.
- Scope: in: event kinds `power_cut` and `network_outage` (target a
  site; fixed or drawn duration on `power:<event id>:<n>`; background
  rates through the existing timings); the UPS's runtime and
  `battery_ends`; an office's UPS covering everything, a shared site's
  the player's boxes only; power returning: gear at once, boxes boot
  (`restarting`, their boot time) and go back down if a part they need
  has failed; a box's `cause` `power` and `unreachable`; reachability
  of MS §8.5 for segments, boxes on the same site, other sites and the
  cloud, feeding the flow's `Serves` (the flow code unchanged); the
  player's reach as a function for chunk 12; target kind `site` for
  events. Out: the switch's and line's own failures' repairs (wave 3).
- Creates: `internal/sim/power.go`, `internal/sim/reach.go`,
  `internal/sim/reach_test.go` (every combination of power, switch,
  line, outage and site), `internal/sim/power_test.go`,
  `internal/content/power_cut.go`, `internal/content/network_outage.go`;
  `testdata/scenarios/invalid/unknown-reference-event-target-site.yaml`,
  `testdata/scenarios/invalid/window-reversed-duration.yaml`.
- Changes: `internal/sim/boxes.go` (boots on power's return),
  `internal/sim/hardware.go` (its instants: power returning, outages
  ending, the UPS running out).
- Shared: `internal/sim/tick.go` (the flow input's `Serves`),
  `internal/sim/encode.go`, `internal/registry/engine.go`,
  `internal/content/register.go`, `internal/scenario/semantics.go`
  (a site target resolved among the site ids),
  `internal/registry/params.go` (a new parameter type, a duration or
  `{from, to}`), `schema/scenario-v1.schema.json` (regenerated),
  `testdata/scenarios/invalid/`.
- Interfaces: the hardware state and instants — chunk 5;
  `flow.Input` (`Serves`) — `internal/flow/flow.go`; event timings —
  `internal/content/timings.go`.
- Spec sections: [8.4](master-spec.md#84-power-cuts-and-network-outages),
  [8.5](master-spec.md#85-reachability),
  [5](master-spec.md#5-what-v04-builds-on-and-what-stays-identical); item 2.
- Atoms: `rule_power_cut_event`, `rule_network_outage_event`,
  `rule_site_power_and_ups`, `rule_site_box_serves_when_reachable`,
  `rule_player_reaches_site_box`, `rule_site_box_states`,
  `rule_omniscient_box_cause`, `req_sites`, `req_flow_model`,
  `rule_down_box_fails_every_request`, `rule_seeded_random_streams`,
  `rule_box_changes_unannounced`.
- Revisions (wave 2's preflight; spec D348: additive, covered by the
  owner's go for v0.4): `api_registry_entry_interfaces`: target kind
  `TargetSite`, `power_cut`'s and `network_outage`'s Fire, value type
  `DurationRange` (R6.1); `api_entry_state_access`: `CutPower`,
  `StartOutage`, a site by its index in `hardware.sites` (R6.2);
  `specification_event_target_kind`: target kind `site` (R6.3);
  `entity_scenario`: a site's id as an event target (R6.4);
  `entity_parameter_specification`: the duration-range type, under the
  name the chunk gives it (R6.5); `api_flow_step`: a box serves when up
  and reached by its callers (R6.6); `module_simulation`: `Serves` from
  the serve flags, stream `power:<event-id>:<n>`, `power.go`,
  `reach.go` (R6.7); `module_rng`: stream `power:<event-id>:<n>`
  (R6.8); `module_content`: `power_cut`, `network_outage`, and the
  drawn duration's cross-parameter check (R6.9);
  `entity_scenario_finding`: `window_reversed` for a drawn duration
  (R6.10); `rule_event_declares_felt_or_unnoticed`: `power_cut` and
  `network_outage` (R6.11).
- Done when: the reachability table's every row has a test; a cut
  shorter than the runtime leaves an office up, a longer one takes it
  down at start + runtime; on shared premises the landlord's line is
  off for the whole cut while the player's boxes stay on battery; a
  site with no line fails every request of a segment reaching it, the
  flow package untouched (`git diff --exit-code internal/flow/flow.go`);
  a cut during a cut moves the end only when later, the UPS full again
  at each new cut; a crashed site box boots when power returns; a
  drawn duration stays within `{from, to}` in whole seconds and a
  reversed one fails with `window_reversed`; an event naming an
  unknown site fails with its own finding.
- Verification: chunk checks.
- Split rule: 6a power cuts, the UPS and power's return; 6b network
  outages and reachability.

### Chunk 7 — The shop: marks, `unlock_models`, `catalogue_change`

Status: merged (w2, 8869e8a)
Record: 8869e8a, merge 74ae7fe. Calls confirmed by D353; a size's `shown` D358 (chunk 9); offer words D359 (chunks 13, 14).
Wave: 2
Depends on: chunk 2, chunk 5 (in-wave, W2-a)
Architecture capture: W2-b (`specification_shop_state`, captured in
the wave 2 preflight): the shop's state, each model's price, lead
time, mark and reason during play, encoded inside the hardware
section (W2-a's order), so present with the `hardware` block (MS §5,
spec D342); a size's mark is scenario data, never state;
`EffectGame.UnlockModels`, `Game.ChangeModel` with `ModelChange`.

- Goal: what the player may buy now, as the GM marks it, changing
  with offers and events.
- Scope: in: marks `shown`, `more` with its reason, `hidden` for
  models and sizes (MS §11); offer effect `unlock_models`; event kind
  `catalogue_change` (`unnoticed`, its parameters; orders already
  placed keep their price and delivery; it always fires with effect;
  one setting none of its four fields is refused, `missing_field`);
  each model's `sites` where it
  may be ordered or installed (never network gear on shared premises);
  the resize listing keeping only orderable sizes, an unmarked size
  behaving as v0.3's: a size marked `hidden` or `more` starts out of
  every box's resize list whatever `availability.sizes` says, an
  accepted `unlock_sizes` adds a `hidden` one for its box, a `more`
  one never (MS §11, spec D343); a model's explicit `shop: shown`
  normalised to no mark at load and so left out of canonical JSON,
  like an unmarked model (MS §5; spec D340: chunk 2 writes it when
  given), a size's mark still written when given. Out:
  ordering (chunk 9); the shop's view (chunk 13).
- Creates: `internal/sim/shop.go`, `internal/sim/shop_test.go`,
  `internal/content/catalogue_change.go`,
  `testdata/scenarios/invalid/catalogue-change-sets-nothing.yaml`.
- Changes: `internal/scenario/hardware.go` (a model's `shown` mark
  read as no mark), `internal/scenario/canonical.go` (a model's
  `shown` mark), `internal/content/effects.go` (`unlock_models`, with
  v0.3's eight offer effects, `module_content`'s rule),
  `internal/sim/effects.go` (the effect's application; `unlock_sizes`
  never adding a `more` size, and the decode check of the sizes
  following), `internal/sim/offers.go` (the starting resize lists
  leave marked sizes out).
- Shared: `internal/sim/encode.go`, `internal/avail/avail.go`,
  `internal/registry/engine.go`, `internal/content/register.go`,
  `internal/scenario/semantics.go`, `testdata/scenarios/invalid/`,
  `internal/sim/hardware.go` (the shop's initial state, built with
  the hardware state, and its place in the section; the simulation's
  `state.go` stays chunk 5's and chunk 8's in this wave).
- Interfaces: `registry.Effect`, `EffectGame` —
  `internal/registry/engine.go`; v0.3's offer effects —
  `internal/content/effects.go`.
- Spec sections: [11](master-spec.md#11-the-shop-what-the-player-may-buy),
  [7.5](master-spec.md#75-presets-and-parts-shortages),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  item 4.
- Atoms: `rule_shop_lists_what_can_be_bought_now`,
  `rule_unlock_models_offer_effect`, `rule_catalogue_change_event`,
  `req_offer_effects`, `rule_resize_action`,
  `specification_availability_state`,
  `specification_scenario_canonical_json`,
  `rule_event_declares_felt_or_unnoticed`.
- Revisions (wave 2's preflight; spec D348: additive, covered by the
  owner's go for v0.4; R7.10 signed off by the owner, G14, spec
  D350): `specification_offer_effects_registry`:
  `EffectGame.UnlockModels`, `unlock_models`' effect and stage 3
  check, nine entries (R7.1); `api_registry_entry_interfaces`: nine
  effects, `catalogue_change`'s Fire, value type `ModelChange`
  (R7.2); `api_entry_state_access`: `ChangeModel` (R7.3);
  `module_content`: `catalogue_change`, `unlock_models` in
  `effects.go` with the nine, and their cross-parameter checks
  (R7.4); `specification_scenario_canonical_json`: a model's mark
  left out when not given or `shown` (R7.5);
  `specification_scenario_hardware_resolution`: a model's mark kept
  when `more` or `hidden` (R7.6); `entity_scenario`: a model's mark
  empty when `shown` or not given (R7.7); `module_availability`: a
  size marked `more` or `hidden` not in a box's resize list unless an
  accepted `unlock_sizes` added a `hidden` one (R7.8);
  `specification_availability_state`: the starting lists leave marked
  sizes out; `unlock_sizes` adds a `hidden` size, never a `more` one
  (R7.9); `rule_resize_action`: a size in this box's resize list, so
  never one marked `more`, nor one marked `hidden` that no accepted
  offer unlocked for it (R7.10, G14); `entity_scenario_finding`:
  `missing_field` for a `catalogue_change` setting nothing (R7.11);
  `rule_event_declares_felt_or_unnoticed`: unnoticed for a
  `catalogue_change`, judged only to fire (R7.12).
- Done when: a model given `shop: shown` has the same canonical JSON
  and hash as one with no mark;
  a hidden model unlocked by an accepted offer is `shown`;
  a `catalogue_change` raises a price and marks a model `more` at its
  timing and a later one ends the shortage; one setting a field to
  its current value still fires with effect, one setting nothing
  fails `missing_field`; a `more` size never appears in the resize
  listing, an accepted `unlock_sizes` naming it included; a `hidden`
  size listed in `availability.sizes` appears only once an accepted
  `unlock_sizes` names it for that box; v0.3's offers golden case
  unchanged.
- Verification: chunk checks.

### Chunk 8 — Money: hardware's ledger kinds, service fees, owned boxes

Status: merged (w2, 9ee6a3d)
Record: 9ee6a3d, merge b9fe9e5; gate fix 0b0c995. Fee price corrected by D357 (chunks 9, 13).
Wave: 2
Depends on: chunk 2, chunk 5 (in-wave, W2-a: the part list the
service fees read)
Architecture capture: none beyond W2-a (booking functions follow
v0.3's `internal/ledger/billing.go` pattern). The lines in use are
read from the game's part list (W2-a), so a line chunk 9 installs in
play bills from the next 1st with no change here; support contracts
from the scenario's boxes, fixed in v0.4 (spec D346).

- Goal: owned hardware costs what MS §13 says: purchases, travel and
  interventions booked when they happen, lines and contracts monthly,
  a site box never billed hosting.
- Scope: in: ledger kinds `hardware_purchase`, `travel`,
  `remote_hands_fee`, `contractor_fee`, `service_fee`; their booking
  functions, called by chunk 9; service fees on the 1st after the
  recurring expenses, one per line in use in the part list's order,
  then one per support contract in the boxes' order, whether the part
  works or not, subject the
  line's part id or the box's id for a contract, counted in the
  billing notice's `expenses` (the start's month not charged; a line
  subscribed in play from the next 1st; a line on a `shared` site, the
  landlord's, never billed: the rent covers it, so no `service_fee`
  and no upcoming row, spec D349); a site box never metered, booking
  no `hosting_charge` at
  all; the upcoming 30 days' `service_fee` rows; the result's four
  totals (hardware purchases, travel, interventions, service fees),
  absent without a `hardware` block, their field names the chunk's
  call (MS §13, §12.3 item 12; spec D344, D345). Out: the costs
  block's view (chunk 13).
- Creates: `internal/ledger/hardware.go`, `internal/ledger/hardware_test.go`.
- Changes: `internal/ledger/upcoming.go`, `internal/sim/upcoming.go`,
  `internal/ledger/meters.go` if a site box is skipped there,
  `internal/ledger/ledger.go` (its `Config`), `internal/sim/state.go`
  (where the ledger's `Config` is built), `internal/sim/notices.go`
  (billing's `expenses` with the service fees).
- Shared: `internal/ledger/billing.go`, `internal/ledger/journal.go`,
  `internal/content/ledger_entry_kinds.go`, `internal/sim/tick.go`
  (the meters' line), `internal/sim/result.go`.
- Interfaces: `billFirst`, `expenses` — `internal/ledger/billing.go`;
  `Upcoming` — `internal/ledger/upcoming.go`; the scenario's sites and
  models — chunk 2; the part list — chunk 5.
- Spec sections: [13](master-spec.md#13-money),
  [12.1](master-spec.md#121-field-level-additions-the-ui-reads-never-derives),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  items 2, 5.
- Atoms: `rule_hardware_ledger_entry_kinds`,
  `rule_site_box_not_billed_hosting`, `rule_cash_timing_in_view`,
  `req_economy`, `rule_ledger_append_only`, `rule_billing_on_the_first`,
  `rule_end_of_game_result`, `rule_hosting_prorated_to_the_second`.
- Revisions (wave 2's preflight; spec D348: additive, covered by the
  owner's go for v0.4; R8.8 signed off by the owner, G14, spec
  D350): `rule_ledger_append_only`: the kinds
  `hardware_purchase`, `travel`, `remote_hands_fee`, `contractor_fee`,
  `service_fee` (R8.1); `entity_ledger_entry`: the five kinds and
  their subjects (R8.2); `module_ledger`: a box on a site never
  metered, the service fees after the 1st's recurring expenses (lines
  in the part list's order, then contracts in the boxes'), upcoming
  service fees, `hardware.go` (R8.3);
  `rule_billing_on_the_first`: the service fees after the recurring
  expenses, before the cash checks (R8.4);
  `specification_contract_invoices_state`: the 1st's upcoming rows
  with the service fees (R8.5); `rule_end_of_game_result`: with a
  `hardware` block, the four money totals (R8.6); `module_simulation`:
  the meter advanced for every box with no site (R8.7);
  `rule_notice_kinds` and `entity_notice`: billing's `expenses` the
  recurring expenses, payroll and service fees included (R8.8, G14).
- Done when: a site box's month bills no hosting and books no
  `hosting_charge`; an office line's fee is booked on the second 1st
  and not the first, after the recurring expenses, and counted in
  that billing notice's `expenses`; a failed line is still billed; a
  line subscribed mid-month appears in the next 30 days from the next
  1st; the result carries the four totals with a `hardware` block and
  none without (every golden `result.json` byte-identical); a
  `shared` site's line books no `service_fee`, has no upcoming row,
  and leaves the billing notice's `expenses` unchanged.
- Verification: chunk checks.
- Split rule: none; chunk 8 runs whole (spec D351: the split existed
  only to run around G6, now cleared).

### Chunk 9 — The player's location, doers, orders, swaps and installs

Status: merged (w3, 9531fb0 + 474dbe4)
Record: 9a 9531fb0, merge 50df284; 9b 474dbe4, merge 51beaef; `offers` golden re-recorded by each (checkpoint hashes only). Calls for the gate in the wave log.
Wave: 3
Depends on: chunks 5, 6, 7, 8
Architecture capture: W3-a: the player's location in the state
(`site`, travelling to, arriving, `then`); the listing's target kinds
`site` and `part`; each action option's `by` values with the server's `delay`
(seconds) and `cost`, and per `model` its price and lead time; a
hardware action's path from acceptance to its effect (at once, or on
the player's arrival as the trip's `then`). Atoms:
`rule_listing_target_kind`, `rule_who_acts_on_a_repair`. Captured in
the wave 3 preflight (42aa5cc, ratified in spec D364):
`specification_player_location_state`,
`specification_spares_and_orders_state`, `api_hardware_action_entries`,
`api_hardware_listing_options`; and the hardware section's wave 3
encoding order in `specification_hardware_state_section` (location
and trip; spares, orders, lines subscribed; per site box its rebuild
count and work in progress; tickets; `hardware_rev`), which chunks 9,
10, 11 and 12 each append to in that order.

- Goal: the player goes on site and gets parts in place: travelling,
  ordering, swapping, installing, by the doers of MS §9.2.
- Scope: in: the player's location (`player_at`, travelling, arrival;
  staying until another trip, MS §12.3 item 5); `go_on_site`;
  `order_part` (shop `shown`, a part kind, count 1–10, the 20 limit,
  delivery after the lead time); `swap_part` (a spare of the kind, a
  disk at least as large; a new generation; a PSU swap boots a box down
  for want of one; a disk swap leaves the array degraded or lost until
  a rebuild); `install_part` (a PSU into a free bay, a switch, a UPS; a
  line by subscription, installed by the ISP after its lead time); the
  doers and their order, `by`, remote hands attending their site;
  travel then act on arrival; the wait returning on `arrived`;
  bookings through chunk 8's functions; notices `arrived_on_site`,
  `parts_delivered`, `part_swapped`, `part_installed`,
  `line_installed`, with the model and part fields of MS §12.3 item 8.
  Out: rebuilds (chunk 10); tickets (chunk 11); what the player knows
  (chunk 12). Site ids join the namespace of boxes, segments and parts
  (MS §6.3; spec D339): stage 3's `duplicate_id` on a clash, with one
  invalid fixture (`testdata/scenarios/invalid/`), since
  `install_part` names a box or a site by id alone. A part
  `install_part` adds takes the id `part-<n>` (MS §10; spec D354). A
  line's or contract's fee is its price when subscribed, a line
  installed in play paying the shop's price that day, kept with the
  part; a line's fee label names its site (MS §13; spec D357,
  correcting chunk 8's `serviceFees`). A size's `shop: shown` is read
  as no mark and not written in canonical JSON, as a model's (MS §5;
  spec D358, correcting chunk 2's encoding). A line subscribed in play
  pays from the first 1st after the ISP installs it, its upcoming rows
  from that 1st (MS §10, §13; spec D360). While travelling, `by: self`
  is offered only for a part at the trip's destination (joining
  `then`, delay the travel left, cost 0.00); a swap or install with
  no doer available is not offered (MS §9.2; spec D361). `by`
  optional, the listing's first doer by default; the listing's order
  boxes, sites, parts, offers; `max_count` per model for
  `order_part`; an order's price and lead time read when placed (MS
  §9.2, §10; spec D364).
- Creates: `internal/sim/location.go`, `internal/sim/orders.go`,
  `internal/sim/location_test.go`, `internal/sim/orders_test.go`,
  `internal/content/go_on_site.go`, `internal/content/order_part.go`,
  `internal/content/swap_part.go`, `internal/content/install_part.go`.
- Changes: `internal/session/act.go` (targets other than boxes and
  offers), `internal/live/wait.go` (`arrived`),
  `internal/ledger/upcoming.go` (a service fee's first 1st, for a line
  subscribed and not yet installed).
- Shared: `internal/avail/avail.go`, `internal/sim/hardware.go`,
  `internal/sim/notices.go`, `internal/content/notice_kinds.go`,
  `internal/registry/engine.go`, `internal/content/register.go`,
  `internal/sim/encode.go`, `internal/scenario/semantics.go` (`ids()`),
  `internal/scenario/hardware_semantics.go` (`sites`),
  `internal/scenario/decode.go`, `internal/scenario/canonical.go` (a
  size's `shown`), `internal/sim/tick.go` (`serviceFees`),
  `testdata/scenarios/invalid/`.
- Interfaces: the hardware state, a part's replacement — chunk 5;
  reachability — chunk 6; the shop — chunk 7; the booking functions —
  chunk 8; `List`, `ParamChoice` — `internal/avail/avail.go`.
- Spec sections: [9](master-spec.md#9-the-players-location-and-who-acts),
  [10](master-spec.md#10-actions), [13](master-spec.md#13-money),
  [5](master-spec.md#5-what-v04-builds-on-and-what-stays-identical),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  item 2.
- Atoms: `rule_player_location`, `rule_go_on_site_action`,
  `rule_order_part_action`, `rule_swap_part_action`,
  `rule_install_part_action`, `rule_who_acts_on_a_repair`,
  `rule_wait_returns_on_arrival`, `rule_listing_target_kind`,
  `rule_hardware_notice_kinds`, `req_hardware_repairs`,
  `req_scenario_values`, `rule_scenario_canonical_json`,
  `rule_hardware_ledger_entry_kinds`, `specification_site_reachability`,
  and the captures above.
- Revisions (wave 3's preflight; spec D365: R9.3 and R9.5 revise
  STABLE atoms listed in Contract 1, additive, forced at the wave sync
  under the owner's go for v0.4 as D348/D350 did, and listed for the
  end review, G8; Contract stays 0.2.0):
  - R9.1 `rule_hardware_ledger_entry_kinds`: Logic adds "A fee is the
    price when subscribed: the scenario's for a line or a contract
    there at the start, the shop's on the day for a line installed in
    play; a catalogue_change never reprices a running one. A line's fee
    is labelled with its model's label and its site's, a contract's
    with its model's and its box's." Expectation adds "A line installed
    after a catalogue_change of its price pays the new price; one
    installed before keeps the old." (D357)
  - R9.2 `rule_install_part_action`: Logic adds "A part it adds takes
    the id part-<n>, n the smallest from 1 that no box, segment, part
    or site has." "its service_fee is booked from the next 1st" becomes
    "its service_fee, the shop's price on the day it is subscribed, is
    booked from the first 1st after the ISP installs it". (D354, D357,
    D360)
  - R9.3 `req_scenario_values` (STABLE, Contract 1): "boxes and
    segments share one namespace" becomes "boxes, segments and, in a
    hardware block, its parts and sites share one namespace". (D339)
  - R9.4 `entity_scenario_finding`: in `duplicate_id`, "a site id given
    twice" becomes "a site id given twice or clashing with a box's, a
    segment's or a part's". (D339)
  - R9.5 `rule_scenario_canonical_json` (STABLE, Contract 1): "a
    size's or a model's shop mark and reason when given" becomes "a
    size's or a model's shop mark when more or hidden (a mark given as
    shown reads as no mark, so it hashes as one left out) and its
    reason when given". (D358)
  - R9.6 (D358): `specification_scenario_canonical_json`: "a size's
    shop mark and reason when not given" becomes "a size's shop mark
    when not given or given as shown, and its reason when not given";
    `specification_scenario_hardware_resolution`: "a size's shop mark
    and reason when given" becomes "a size's shop mark when more or
    hidden and its reason when given"; `entity_scenario`: a size's
    "the shop's mark and its reason, empty when not given" becomes "the
    shop's mark (empty when not given or given as shown) and its reason
    (empty when not given)".
  - R9.7 `specification_contract_invoices_state`: the upcoming rows'
    service fees are "each at the fee fixed when subscribed and
    labelled as its ledger entry (a line's model and site, a contract's
    model and box)", a line subscribed in play from the first 1st after
    its installation. (D357, D360)
  - R9.8 `specification_site_reachability`: "The player's location is
    the scenario's player_at until wave 3 makes it state." becomes "The
    player's location is state (specification_player_location_state),
    read by PlayerReaches at each call."; the recompute list drops
    "later the player's location" (serve flags never depend on it).
  - R9.9 `rule_player_location`: Logic adds "The player stays on a site
    until they go to another; no action returns them elsewhere." (MS
    §12.3 item 5)
  - R9.10 `rule_hardware_notice_kinds`: Logic adds "Every notice naming
    a model carries model and model_label; one naming a part, part and
    part_label; one naming a supplier, supplier, supplier_kind and
    supplier_label." (MS §12.3 item 8)
  - R9.11 as built, at the sync (STABLE ARCH the captures extend):
    `api_registry_entry_interfaces` (an action entry's target kind,
    Available and Apply on a site or part index);
    `entity_actions_listing` (site and part entries, their order,
    option objects, optional parameters); `module_availability`;
    `api_session` (targets by id, `already_pending` per target,
    optional `by`/`about`); `module_simulation` (location, orders, fees
    kept); `entity_notice` (the new kinds' fields).
  - R9.12 none to `module_ledger` or `rule_ledger_append_only` for
    D357: the ledger books the amounts and labels the simulation hands
    it, and `rule_ledger_append_only` states kinds and timing, not
    amounts.
- Done when: a swap by each doer applies at the instant MS §9.2 gives
  and books its cost; a swap from afar with no remote hands applies on
  arrival and leaves the player on site; an order beyond 20 is not
  offered; a line installed in play appears after its lead time; the
  wait returns on arrival; a site whose id a box, segment or part also
  has is refused, `duplicate_id`; a line installed after a
  `catalogue_change` of its price pays the new price, one installed
  before keeps the old; a line subscribed in play books its first
  `service_fee` on the first 1st after its installation, none before,
  and its upcoming row starts on that 1st; while travelling, `self`
  is offered on the destination's parts (applying at arrival, cost
  0.00) and not on another site's; two scenarios differing only by a
  size's `shop: shown` hash the same.
- Verification: chunk checks.
- Split rule: 9a location, travel, doers, `go_on_site`, the wait and
  the listing's target kinds; 9b orders, deliveries, `swap_part` and
  `install_part`, the fees (D357, D360) and the namespace and `shown`
  fixes (D339, D358). Under the split, chunk 11 waits on 9a (the target
  kind `part` and the action path) and chunk 12 on 9b (its projection
  reads orders delivered); the halves count as one chunk for the edge
  rule.

### Chunk 10 — Rebuilds, reinstalls and a site box's restart

Status: merged (w3, a4dc5cc)
Record: a4dc5cc, merge cc245ee. `offers` golden re-recorded (checkpoint hashes only: actions encode by sorted-name index). Calls for the gate in the wave log.
Wave: 3
Depends on: chunks 5, 6
Architecture capture: none beyond W2-a (the array's `rebuilding`
state and the rebuild's instants join chunk 5's table), and the
wave 3 preflight's revised `specification_hardware_state_section`:
per site box its rebuild count (the `n` of `rebuild:<box>:<n>`) and
its rebuild or reinstall in progress (kind, end tick, URE hit),
encoded after chunk 9's orders and before chunk 11's tickets.

- Goal: the window of risk: rebuilds the player starts, the
  unrecoverable read error, a lost array's reinstall, and a restart
  that never tells a dead box from an unreachable one.
- Scope: in: `rebuild_array` (from afar needs the box reachable and
  powered, MS §12.3 item 7; otherwise accepted and failed
  `unreachable`); the rebuild's duration from the replacement's model;
  the URE draw on `rebuild:<box>:<n>` at its start; a member failing
  during it; `rebuild_failed` at the scheduled end with its `cause`;
  the reinstall then boot of a lost array; the box `action` kinds
  `rebuild`, `reinstall` and `boot` with `up_at`; `restart` on a site
  box (could not reach whatever the reason; on site, a box down for a
  part boots and goes back down); notices `rebuild_started`,
  `rebuild_finished`, `rebuild_failed`, `reinstall_finished`,
  `action_failed` (`unreachable`, `no_replacement`, `array_ok`).
  Out: what the view shows of it (chunk 13).
- Creates: `internal/sim/rebuild.go`, `internal/sim/rebuild_test.go`,
  `internal/content/rebuild_array.go`.
- Changes: `internal/content/restart.go`, `internal/sim/boxes.go`
  (`action` kinds, the restart's reach check).
- Shared: `internal/sim/hardware.go`, `internal/sim/notices.go`,
  `internal/content/notice_kinds.go`, `internal/content/register.go`,
  `internal/sim/encode.go`.
- Interfaces: arrays and members — chunk 5; reachability — chunk 6;
  `BoxAction` — `internal/view/view.go` (read only here).
- Spec sections: [8.3](master-spec.md#83-arrays-rebuilds-and-lost-arrays),
  [10](master-spec.md#10-actions),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  item 2.
- Atoms: `rule_rebuild_array_action`, `rule_rebuild_window`,
  `rule_lost_array_is_an_outage_only`, `rule_restart_on_a_site_box`,
  `rule_hardware_notice_kinds`, `rule_array_levels_and_states`,
  `rule_restart_action` (STABLE, Contract 2; aligned, no revision).
- Revisions (wave 3's preflight, spec D365):
  - R10.1 `rule_rebuild_array_action`: "it is possible from afar when
    the box is reachable from the player, or with the player on site"
    becomes "with the player on site, or from afar when the box is
    reachable from the player and powered (its console, not its
    system), a lost array's reinstall included; otherwise it is
    accepted and fails with action_failed, reason unreachable. The
    listing never depends on it." (MS §12.3 item 7)
  - R10.2 `rule_hardware_notice_kinds`: "rebuild_failed (the array
    lost to an unreadable sector)" becomes "rebuild_failed, with its
    cause: unreadable_sector or member_failed" (MS §12.3 item 8; the
    old text contradicted `rule_rebuild_window`).
- Done when: a 4 TB class-14 rebuild's URE probability is about 27%
  and a 4-disk RAID 5's about 62% (the formula's test); a URE loses the
  array at the rebuild's end with `unreadable_sector`; a second member
  failing mid-rebuild is heard of only at the scheduled end; a remote
  restart of a box with a dead PSU and of one behind a dead switch give
  the same notice.
- Verification: chunk checks.

### Chunk 11 — Suppliers, repair clocks and repair tickets

Status: merged (w3, 0a4c686)
Record: 0a4c686, merge c4870c3. `offers` golden re-recorded (checkpoint hashes only). Calls for the gate in the wave log.
Wave: 3
Depends on: chunks 5, 6, chunk 9 (in-wave, W3-a)
Architecture capture: W3-a (above), plus the suppliers derived from
the scenario (kind, id, label, what each covers, its clock) and the
ticket's state: `specification_suppliers_and_tickets_state` (42aa5cc;
supplier ids `<kind>:<id>`, tickets `ticket-<n>`, ratified in spec
D364; tickets encoded after chunk 10's rebuilds). Atom:
`rule_supplier_kinds`.

- Goal: the supplier interface's first form: the landlord, the ISPs
  and the vendor, tickets opened on a part and resolved on their
  clocks.
- Scope: in: suppliers derived per MS §12.2; repair clocks `business`
  (the site's hours, Monday to Friday) and `always`; `open_ticket`
  (`about` optional enum, recorded; cost `0.00` `included`); a ticket's
  resolution: the ISP restores the line, the landlord their gear, the
  vendor replaces the part (new generation, a disk leaving the array
  degraded); "no fault found"; `known_incident` at the clock's end
  during a network outage, closed when it ends; tickets and suppliers
  kept all game; notices `ticket_opened` (with `expected_by`),
  `ticket_updated`, `ticket_resolved`, with the fields of MS §12.3
  item 16. A ticket's clock counts its part's site's business hours
  and offset (MS §9.3; spec D362); supplier ids `<kind>:<id>`, ticket
  ids `ticket-<n>` from 1 in opening order (MS §12.2; spec D364). Out:
  the drawer (chunk 21); a supplier's per-site hours in the view
  (chunk 13).
- Creates: `internal/hardware/clock.go`, `internal/hardware/clock_test.go`
  (clocks across weekends), `internal/sim/tickets.go`,
  `internal/sim/tickets_test.go`, `internal/content/open_ticket.go`.
- Changes: none outside the shared lists.
- Shared: `internal/sim/hardware.go`, `internal/sim/notices.go`,
  `internal/content/notice_kinds.go`, `internal/content/register.go`,
  `internal/avail/avail.go`, `internal/sim/encode.go`.
- Interfaces: target kind `part`, the action path — chunk 9 (W3-a);
  a part's replacement — chunk 5; outages — chunk 6.
- Spec sections: [12.2](master-spec.md#122-the-supplier-interface),
  [9.3](master-spec.md#93-repair-clocks),
  [6.1](master-spec.md#61-kinds),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  item 2.
- Atoms: `req_supplier_interface`, `rule_supplier_kinds`,
  `rule_open_ticket_action`, `rule_repair_ticket_statuses`,
  `rule_repair_clocks`, `rule_shared_premises_network_is_the_landlords`,
  `rule_hardware_notice_kinds` (the chunk emits the ticket notices),
  `specification_suppliers_and_tickets_state`.
- Revisions (wave 3's preflight, spec D365):
  - R11.1 `rule_hardware_notice_kinds`: the list adds `ticket_updated`
    (a known incident), and: "The ticket notices (ticket_opened,
    ticket_updated, ticket_resolved) carry ticket, the supplier's three
    fields, part, part_label and status; ticket_opened also carries
    expected_by. A known incident's ticket_resolved keeps status
    known_incident." (MS §12, §12.3 items 15–16)
  - R11.2 `rule_repair_ticket_statuses`: "makes it known_incident, and
    it closes when the outage ends" becomes "makes it known_incident,
    with known_incident_at, the instant it became one (notice
    ticket_updated); it closes when the outage ends, with
    ticket_resolved, its final status staying known_incident". (MS
    §12.3 items 15–16)
  - R11.3 `req_supplier_interface`: `tickets[]` gains
    `known_incident_at`; notices gain `ticket_updated`; adds "A
    supplier is never removed." (MS §12.3 items 14–15)
  - R11.4 `rule_open_ticket_action`: adds "The listing gives its cost
    as 0.00, noted included: the line's and the contract's fees, and
    the landlord's rent, cover tickets; it declares about as an
    optional enum." (MS §12.3 item 13)
- Done when: a ticket opened Friday 17:00 local on a `{business, 9}`
  clock with hours 09:00–18:00 is expected by Monday 17:00 local, and
  an `always` clock counts the weekend (the clock tests, worked by
  hand); tickets with each final status; a known incident during a
  landlord's outage closes when the outage ends.
- Verification: chunk checks.

### Chunk 12 — The hardware sensor, what is known, and `hardware_rev`

Status: merged (w3, a22c458)
Record: WIP 718880c, wave merge 0bb5892, a22c458, merge 51b6c2f. Stopped once on the sensor's grant (D366–D369). Calls for the gate in the wave log.
Wave: 3
Depends on: chunks 5, 6, chunk 9 (in-wave, W3-a)
Architecture capture: W3-b: the known-state projection (a site
attended, or sensed and reached) computed after any hardware instant,
event or action, and `hardware_rev` moving only when that projection
or a box `action` the view shows changes; so no other chunk calls a
hook. Captured in the wave 3 preflight (42aa5cc):
`specification_known_hardware_projection` (`internal/sim/known.go`;
`hardware_rev` encoded last in the hardware section, kept in the
state, spec D364; the projection derived again at restore), and its
parent `rule_hardware_rev_moves_on_known_change` (MS §12.3 item 6).

- Goal: statuses are known only where someone looks, and the frame
  tells the UI when what it can know has moved.
- Scope: in: sensor `hardware_health` (observables `<part>.status`,
  `<box>.array`, `<site>.power`, no data while unreachable), granted
  site by site by **a site's `sensors` trait** (spec D366; MS §6.2,
  §7.4, §12): `sensors: [hardware_health]`, none by default; stage 3
  refuses a name that is not a hardware sensor (unknown, or
  `host_metrics_basic`) and a repeat, checked against the sensor
  registry's hardware sensors as an event's kind is against its
  registry; the schema's enum generated from them; canonical JSON
  `"sensors":["hardware_health"]` after `spares`, in file order, left
  out when empty; `buildKnown` fills `hw.known.sensed` from it; the
  sensor's `WhenToUse` names the trait; the hardware observables on
  the scenario's own parts, site boxes and sites only (spec D369);
  alert rules on them and on their "no data"; "known"
  per MS §12; `disclose: [failure_curve]`; the omniscient view's
  failure instants, URE draws and next failures (fields, read by
  chunk 13); `hardware_rev`. Reach fixes (spec D355, D356; MS §8.5):
  a box's reach checks only the callee's site, so a cloud box always
  serves when up (chunk 6's `updateReach` also checked the caller's);
  the box minute meters count an up box whether or not it serves, one
  not serving reading idle (CPU 0, memory at its base; chunk 6's
  `addMinute` skipped it); the player's box readings and alert rules
  get no data for a minute ending while the player cannot reach the
  box, the omniscient view keeping them. The validator reads
  `OmniscientValue()`, the real values, wherever `ablation.go` read
  `Value()` (spec D367). The boot after a swap the player made shows
  whoever does it: a site box's boot started by the player's swap is
  marked as the player's in the box's hardware state until it ends or
  a power loss cuts it, encoded in the per-site-box row of the
  hardware section (spec D368); `ShownAction` shows it wherever the
  site. Out: the view's shape and its switch to `OmniscientValue()`
  (chunk 13).
- Creates: `internal/content/hardware_health.go`,
  `internal/sim/known.go`, `internal/sim/known_test.go`.
- Changes: `internal/sim/alerts.go` if "no data" needs a case (the
  sensor samples from its own file, never from the sim's boxes file,
  which chunk 10 changes in the same wave); `internal/sim/reach.go`,
  `internal/sim/reach_test.go`, `internal/sim/tick.go` (`addMinute`);
  the site's `sensors` (spec D366): `internal/scenario/hardware.go`,
  `internal/scenario/hardware_semantics.go`,
  `internal/scenario/canonical.go`, `internal/scenario/schema.go` if
  the enum is built there, `internal/scenario/hardware_test.go`,
  `internal/scenario/canonical_hardware_test.go`,
  `schema/scenario-v1.schema.json` and
  `.claude/skills/scenario-catalog/catalog.md` (generated);
  `internal/validate/ablation.go` (`OmniscientValue()`, spec D367);
  the player's boot (spec D368): `internal/sim/rebuild.go`
  (`endBoot`), the swap's apply in `internal/sim/orders.go`,
  `internal/sim/hardware.go` (its encoding).
- Shared: `internal/sim/observables.go`, `internal/registry/engine.go`
  (`Sensor`), `internal/content/register.go`.
- Interfaces: the hardware state — chunk 5; the player's reach —
  chunk 6; the player's location — chunk 9 (W3-a); `Sensor` —
  `internal/registry/engine.go`.
- Spec sections: [12](master-spec.md#12-the-player-view-observables-and-the-api),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set),
  [8.5](master-spec.md#85-reachability),
  [6.2](master-spec.md#62-traits), [7.4](master-spec.md#74-in-a-scenario);
  items 2, 5.
- Atoms: `rule_hardware_health_sensor`, `req_sites`,
  `entity_scenario`, `specification_scenario_canonical_json`,
  `specification_hardware_state_section`,
  `rule_hardware_status_known_only_where_someone_looks`,
  `rule_failure_curve_disclosure`, `rule_observables_granted_by_sensors`,
  `req_hardware_player_view`, `rule_two_views`,
  `rule_site_box_serves_when_reachable`, `rule_player_reaches_site_box`,
  `specification_site_reachability`, `entity_flow_minute_integrals`,
  `rule_hardware_rev_moves_on_known_change`, `rule_absent_data_is_data`,
  `req_state_stream`, `specification_known_hardware_projection`.
  `rule_omniscient_box_cause` stays without implementation: this chunk
  produces the omniscient fields, chunk 13 shows them.
- Revisions (wave 3's preflight; spec D365: R12.1 and R12.3 revise
  STABLE atoms, R12.3 listed in Contract 7; forced at the wave sync
  under the owner's go for v0.4 as D348/D350 did, and listed for the
  end review, G8; R12.1 only words D356, a call already logged):
  - D355, D356: none; already recorded in
    `rule_site_box_serves_when_reachable`,
    `specification_site_reachability` and `entity_flow_minute_integrals`
    (wave 2 sync, 576ce88); the chunk brings `internal/sim/reach.go`
    (`updateReach`) and `internal/sim/tick.go` (`addMinute`) to them.
  - R12.1 `rule_absent_data_is_data` (STABLE, not Contract-listed): "A
    box that crashed, or that the player cannot reach, shows no data
    from the first full minute it is down or unreachable." becomes "A
    box that crashed shows no data from the first full minute it is
    down; a box the player cannot reach shows no data for every minute
    that ends while the player cannot reach it." (MS §8.5, D356)
  - R12.2 `rule_hardware_health_sensor`: "Alert rules may watch them."
    becomes "Alert rules may watch them and their no data." (MS §12.3
    item 9)
  - R12.3 `req_state_stream` (STABLE, Contract 7): the frame adds
    "with a hardware block, hardware_rev
    (rule_hardware_rev_moves_on_known_change)". Additive
    (`rule_api_grows_by_addition`).
  - From the chunk's stop (spec D366–D369, call W39): R12.6 and R12.7
    revise STABLE atoms outside the Contract's lists, forced at the
    wave sync under the owner's go for v0.4 as R12.1 is, and listed
    for the end review (G8); the Contract stays 0.2.0 and the format
    1 (Contract 1: a new optional field is an addition).
  - R12.4 `rule_hardware_health_sensor` (DRAFT; spec D366, D369):
    "The sensor hardware_health, granted by the game master per
    scenario, gives the observables" becomes "The sensor
    hardware_health, granted by the game master site by site (a
    site's sensors), gives, on each site it covers, the observables";
    after "with no data while the player cannot reach them." add "They
    cover the scenario's own parts, site boxes and sites: a part
    installed in play has no <part>.status." EXPECTATION adds: "On a
    site its scenario does not grant the sensor, no part, box or site
    has a hardware observable." Read with R12.2.
  - R12.5 `req_sites` (DRAFT; spec D366): the traits list adds, after
    spares, "sensors (the hardware sensors that cover the site:
    hardware_health in v0.4, each at most once; default none)"; the
    interface's `spares}` becomes `spares, sensors[]}`; EXPECTATION
    adds "A site naming an unknown sensor, host_metrics_basic, or one
    sensor twice is refused."
  - R12.6 `entity_scenario` (STABLE, not Contract-listed; spec D366):
    "and its spares (per model, a count, in model id order)." becomes
    "its spares (per model, a count, in model id order) and its
    sensors (the hardware sensors' registry names, in file order;
    none by default)."
  - R12.7 `specification_scenario_canonical_json` (STABLE, not
    Contract-listed; spec D366): in the list of fields left out at
    their default, "a site's business hours and landlord" becomes "a
    site's business hours and landlord, a site's sensors when none
    are given or the list is empty". Additive: format 1 and every
    earlier scenario's hash unchanged (Contract 1: a new optional
    field).
  - R12.8 `specification_hardware_state_section` (REVIEW; spec D368):
    "its rebuild or reinstall in progress (none, rebuild or
    reinstall; when one is, its end tick and, for a rebuild, whether
    its unrecoverable-read-error draw hit)" gains "; then whether its
    boot in progress is the player's (started by the player's swap)".
  - R12.9 `specification_known_hardware_projection` (DRAFT; spec
    D368): "the boot after a swap the player made" becomes "the boot
    after a swap the player made, whoever did it, held as the
    player's in the box's state until it ends or a power loss cuts
    it".
  - As built, at the sync: `specification_state_stream`,
    `specification_observable_names` (the hardware observables).
- Done when: a site's `sensors: [hardware_health]` gives the hardware
  observables on that site's parts, boxes and power only, and a
  scenario's other site none; `sensors` naming an unknown sensor,
  `host_metrics_basic` or `hardware_health` twice each give one
  stage-3 finding; every committed scenario's canonical JSON and hash
  are unchanged (none writes `sensors`) and one with it round-trips;
  a contractor's swap on an unattended, unsensed site shows the box's
  `boot` until `up_at` and moves `hardware_rev` at its start and end,
  where power returning there shows no boot; every committed
  `validation.json` is unchanged; a failure on an unattended, unsensed site moves nothing
  the player can know and leaves `hardware_rev` still; the same with
  the sensor and the site reachable moves it; an alert rule on
  `<box>.array` fires on degradation; the observable shows no data
  while the site is offline; a cloud box called by a box on a site cut
  off keeps serving its other journeys; a box behind a dead line reads
  idle to a player on its site and no data to one elsewhere; a box
  only its own site calls shows no data from afar when the site is
  offline.
- Verification: chunk checks.

### Chunk 13 — The view, the API, the stream and the CLI for v0.4

Status: merged (w4, c5e4538 + 2ce29c4)
Record: 13a c5e4538, merge 52873b2; 13b 2ce29c4, merge ffd308b. Calls for the gate in the wave log.
Wave: 4
Depends on: chunks 3, 4, 5–12, G3
Architecture capture: W4-a: the player view's v0.4 fields as §12–§12.3
name them (sites, player, inventory, shop, suppliers, tickets, the
box `action` kinds, the costs rows, the result totals), the listing's
fields, the scenarios listing's sites, and `hardware_rev` in frames:
the names the UI and the golden streams use. Captured at wave 4's
preflight as `specification_v04_view_documents` (ATD e46bb88).

- Goal: everything the player may know of v0.4 reaches the API, the
  stream and the CLI, in the names the design set reads.
- Scope: in: the player view's sites, the player (`site`,
  travelling, arriving, `then`, `started_at`), the asset inventory per
  site (parts with model facts, `status`, `pending`, arrays, power,
  `battery_ends`, spares, orders), the shop (models with `sites`,
  `more` with reasons, sizes), suppliers (a clock counting business
  hours giving each covered site's, spec D362) and tickets, the box
  `action` kinds; the omniscient view's `cause`, failure instants and
  draws; the costs block (`owned`, service fee rows) and the upcoming
  rows; the result's four totals; the listing's per-`by` delay and
  cost, per-model price and lead time, `open_ticket`'s `included` and
  `about`; the scenarios listing's sites and `player_at`;
  `hardware_rev` in frames; every new notice's fields in the schema;
  the CLI's state output; a `hidden` size out of the player's shop
  until it is in a box's resize list (chunk 7 left it shown); a line's
  or contract's `monthly` the fee it pays; `unlock_models`' offer text
  naming models by label (chunk 7 gave ids) (MS §11, §12.3 items 1,
  10; spec D357, D359); **the omniscient view and the omniscient
  stream read `OmniscientValue()`** wherever they read `Value()`
  (`internal/view/view.go`, the stream's frames), since chunk 12 made
  `Value()` the player's reading (spec D367); **the omniscient view
  gives every site's part statuses, arrays and power from the hardware
  state, never from the observables**: a site the sensor does not
  cover has no hardware observable in either view nor in either
  stream (spec D371). The listing's `open_ticket` keeps chunk 11's
  `cost_note` (`included`) and `about`'s values as `{id}` (D371). Wave
  3's corrections: **a part's listing entries carry its label**
  (`label` from 11's `partLabel`, exported: "Swap_part Disk d1 of App
  server"), not its id (spec D376); **`install_part` naming a line's
  model with a `by` is refused `invalid_params` on every site**, where
  9b dropped it on a site whose other models list `by` (spec D374);
  **only the ISP's and the landlord's tickets become known
  incidents**, a vendor's ticket on a working part closing
  `no_fault_found` during an outage too (`internal/sim/tickets.go`,
  spec D375). Every new notice kind's fields in the schema:
  `arrived_on_site`, `parts_delivered`, `part_swapped`,
  `part_installed`, `line_installed`, `rebuild_started`,
  `rebuild_finished`, `rebuild_failed`, `reinstall_finished`,
  `action_failed`, `ticket_opened`, `ticket_updated`,
  `ticket_resolved`, and `action_started`'s action `reinstall` with
  `up_at`. Out: the UI (wave 5).
- Creates: `internal/view/hardware.go`, `internal/view/v04_test.go`,
  `internal/stream/hardware_test.go`;
  `testdata/scenarios/ui/ui-hardware/scenario.yaml` (an office and a
  shared site, a RAID 1 server and a database, a line, a switch, a UPS,
  a spare, a `more` model, a support contract, the sensor in the
  office's `sensors` and not the shared site's, so the UI meets a
  watched and an unwatched site; the UI chunks' fixture).
- Changes: `internal/view/view.go`, `internal/view/scenario.go`,
  `internal/view/notices.go`, `internal/httpapi/scenarios.go`,
  `internal/stream/messages.go`, `internal/stream/frames.go`,
  `internal/stream/schema.go`, `internal/cli/game.go`,
  `internal/cli/author_state.go`, `internal/sim/tickets.go` and its
  test (D375), `internal/session/act.go` and
  `internal/content/install_part.go` (D374); `schema/api-v1.schema.json`,
  `schema/stream-v1.schema.json`, `web/src/api/types.gen.ts`,
  `.claude/skills/player-cli/reference.md` (generated).
- Shared: `internal/httpapi/schema.go`, `internal/avail/avail.go`
  (D376's labels), `internal/content/effects.go` (`unlock_models`'
  text).
- Interfaces: every chunk of waves 2 and 3's state; `State()` —
  `internal/view/view.go`; `Frame` — `internal/stream/messages.go`.
- Spec sections: [12](master-spec.md#12-the-player-view-observables-and-the-api),
  [12.1](master-spec.md#121-field-level-additions-the-ui-reads-never-derives),
  [12.2](master-spec.md#122-the-supplier-interface),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  item 5.
- Atoms: `req_hardware_player_view`, `rule_two_views`,
  `rule_omniscient_box_cause`, `rule_listing_target_kind`,
  `rule_open_box_state_and_upcoming_kind`, `req_engine_api`,
  `rule_api_grows_by_addition`; G3's: `rule_part_shows_its_model_facts`,
  `rule_battery_ends_shown`, `rule_hardware_work_shown_on_box`,
  `rule_pending_swap_shown`, `rule_segment_customers_at_start_shown`,
  `rule_shop_lists_what_can_be_bought_now`, `rule_player_location`,
  `req_supplier_interface`, `req_player_view`, `rule_scenarios_listing`,
  `rule_player_view_costs_block`, `rule_hardware_rev_moves_on_known_change`,
  `req_hardware_player_view`; W4-a: `specification_v04_view_documents`.
- Revisions: applied at wave 4's preflight (G3, ATD e46bb88):
  `rule_player_view_costs_block`, `req_player_view`,
  `rule_scenarios_listing` (STABLE, forced under the owner's go, G8),
  and the DRAFT atoms named above. From wave 3's calls (spec
  D374–D376, DRAFT atoms, revised at wave 3's sync):
  `rule_repair_ticket_statuses` (a known incident only for the ISP's
  and the landlord's tickets), `api_hardware_listing_options` (`by`
  refused with a line's model; a part entry's label),
  `api_hardware_action_entries` (the same refusal). At the sync:
  - R13.1 `entity_state_document` (STABLE): boxes' `action` is "null,
    or the action in progress the view shows: the player's own, or on
    a site box the rebuild, reinstall or boot
    (`rule_hardware_work_shown_on_box`), its `started_tick` the work's
    start". The costs block adds `owned` on a site box's row and
    `service_fees` (with a hardware block); `total_per_month` counts
    them; "it changes only on a resize, at a billing batch, as the
    unbilled hosting grows, and when a line or a support contract
    starts being paid for". The v0.4 fields bullet adds "with a
    hardware block, the hardware fields
    `specification_v04_view_documents` names".
  - R13.2 `module_view` (STABLE): builds v0.4's parts
    (`specification_v04_view_documents`); the omniscient view reads
    `Game.OmniscientValue` and every site's hardware from the hardware
    state, never from the observables (spec D367, D371).
  - R13.3 `specification_state_stream` (STABLE): frames of a game with
    a hardware block carry `hardware_rev`, the same in both views;
    omniscient frames read `Game.OmniscientValue`. Drop "no frame
    carries hardware_rev yet" and the sentence on `Game.Value` in
    omniscient frames.
  - R13.4 `specification_known_hardware_projection` (DRAFT): its last
    bullet becomes "The frame carries `hardware_rev` …; the omniscient
    view and stream read `Game.OmniscientValue`."
  - R13.5 `specification_v04_view_documents` (W4-a): revised as built;
    its three own calls stand (spec D378).
  - Tags: `internal/view/scenario.go` and `internal/view/view.go`'s
    `customers_start` code (built in chunk 4) tagged
    `rule_segment_customers_at_start_shown`.
- Done when: `ui-hardware`'s view carries every field of §12.3 items
  1–19, a `shared` site's line with `monthly` null and no cost row;
  a hardware-free scenario's view, listing and frames are
  unchanged byte for byte (the golden streams); the omniscient view
  shows a dead box's `cause`, the player view nothing; with the player
  away and a site offline, the omniscient view and stream keep a site
  box's readings where the player view has no data; `ui-hardware`'s
  shared site has no `hardware_health` observable in the omniscient
  frames, its parts' statuses still in the omniscient view; a part's
  `swap_part` entry is labelled with its part label; `install_part` of
  a line with `by: self` is refused `invalid_params` on a site with
  lines only and on one with a spare too, and accepted without `by` on
  both; during a network outage at its site, an ISP's ticket on a
  working line turns `known_incident` at the clock's end and a
  vendor's ticket on a working disk closes `no_fault_found`; each of
  the 13 new notice kinds has its fields in the schema.
- Verification: chunk checks.
- Split rule: 13a the player and omniscient views, costs, result and
  the CLI; 13b the listing (its labels and `install_part`'s `by`
  check), the scenarios listing, suppliers and tickets (the known
  incident's fix), notices' fields and `hardware_rev` in frames.

### Chunk 14 — The validator for v0.4

Status: merged (w4, 4f8e402)
Record: 4f8e402, merge c5740c2. Actions encoded by name (D372); `offers` golden re-recorded once (checkpoint hashes only). Calls for the gate in the wave log.
Wave: 4
Depends on: chunks 4, 5–11
Architecture capture: none beyond W2-a (the healthy run's switch).

- Goal: the validator judges hardware scenarios as MS §14 says.
- Scope: in: the healthy run with no background failure, cut or
  outage; the idle run's drawn failures listed in the report
  (instant, part, effect); felt or unnoticed by ablation for
  `part_failure`, `power_cut`, `network_outage`; `catalogue_change`
  judged only to fire; the warnings: an unrepairable failure in the
  idle run, a site box's charged size price, a part past retirement at
  the start, a `hidden` model nothing unlocks, background cuts with no
  UPS; the report's schema. **The two loaders chunk 2 left without a
  catalogue** (spec D341; chunks 16, 23 and 24 need them): `archgm
  bench` gains `--hardware` (default `hardware`) and loads with it;
  the playtest launcher (`tools/playtest`) reads the briefing's
  scenario with the catalogue and starts `archgm serve` with
  `--hardware`, as it passes `--scenarios`. The report's line for a
  targetless event (`catalogue_change`, opportunities) without "on"
  (spec D359). **The availability section encodes each action by its
  name** (the encoder's `string`), not its index among the action
  registry's sorted names; sizes keep their index in the scenario's
  catalogue; decoding refuses a name the registry lacks and, as now,
  an availability other than the one the offers rebuilt (spec D372,
  MS §5). Out: chunk 4's warnings (already there).
- Creates: `internal/validate/hardware.go`,
  `internal/validate/hardware_test.go`; one fixture per warning under
  `testdata/scenarios/valid/` (`hw-unrepairable`, `hw-priced-size`,
  `hw-past-retirement`, `hw-hidden-model`, `hw-cuts-no-ups`), each with
  its `validation.json`.
- Changes: `internal/validate/validate.go`, `internal/validate/ablation.go`,
  `internal/validate/report.go`, `internal/validate/schema.go`;
  `schema/validation-report-v1.schema.json` (generated);
  `internal/cli/bench.go`, `internal/cli/bench_test.go`,
  `tools/playtest/launch.go`, `tools/playtest/main.go` (the hardware
  directory beside `o.Scenarios`, from the repository root),
  `tools/playtest/launch_test.go`; `internal/sim/effects.go`
  (`availabilitySection`), `internal/sim/effects_test.go`,
  `testdata/golden/offers/game.save.json` (re-recorded, D372).
- Shared: `internal/validate/warnings.go`.
- Interfaces: `sim.Options` (the healthy run's switch) — chunk 5;
  `ablations`, `ablate` — `internal/validate/ablation.go`, reading
  `OmniscientValue()` since chunk 12 (spec D367): a new reading here
  does too, never `Value()`, the player's.
- Spec sections: [14](master-spec.md#14-validator); item 6.
- Atoms: `rule_validator_hardware_checks`,
  `rule_validator_hardware_warnings`, `rule_validator_runs_with_hardware`,
  `rule_event_declares_felt_or_unnoticed`, `req_validator`.
- Revisions: `specification_availability_state` (REVIEW): its encoding
  line, each action by name (spec D372). At the sync, as wave 4's
  preflight worded them:
  - `module_validate` (STABLE ARCH): stage 4's healthy run sets
    `Options.WithoutFailureDraws` beside `Options.Without` listing
    every event, so it has no drawn failure, cut or outage. The idle
    run keeps them, and the report lists each failure it drew
    (instant, part, effect). Stage 6's ablation runs are per event as
    before, `part_failure`, `power_cut` and `network_outage` among
    them.
  - `entity_validation_report` (STABLE ARCH): the report adds, with a
    hardware block, the idle run's drawn failures (time, part, effect),
    and the hardware warnings' codes. An event line for a targetless
    event (`catalogue_change`, offers) has no "on" (spec D359).
  - `req_headless_tools` (STABLE BUSINESS, Contract 6; additive,
    forced under the owner's go, G8): "archgm bench <scenario.yaml>
    [--days <n>] [--hardware <dir>]".
  - `specification_hardware_directory` (DRAFT): `archgm bench` takes
    `--hardware` (default `hardware`). The playtest launcher passes
    `--hardware hardware` (from the repository root) to `archgm serve`
    and reads the briefing's scenario with the catalogue.
  - `specification_playtest_launch` (STABLE ARCH): the server line
    becomes "archgm serve --playtest <id> … --scenarios scenarios
    --hardware hardware --addr …"; the launcher reads the scenario with
    the catalogue.
  - `specification_run_without_drawn_failures`: DRAFT → REVIEW once
    the healthy run sets it and a test shows it.
- Recording (D372): the `offers` case alone, never `make golden`:
  `go test ./internal/save -run '^TestGolden$/^offers$' -update-golden`;
  `git diff` then shows only `testdata/golden/offers/game.save.json`'s
  checkpoint `state` hashes moved (its `result.json` and
  `stream.ndjson` unchanged) and every other case under
  `testdata/golden/` byte-identical; the commit message says it is
  D372's re-encoding. The whole-game set's `big-deal-solution` and
  big-deal's playtest saves (stale since wave 3's new actions) are
  re-recorded by chunk 23, which rewords big-deal anyway.
- Done when: each fixture gives its one warning; a scenario's idle run
  lists its drawn failures; a power cut covered by a UPS is unnoticed
  and one beyond its runtime felt; first-server's report unchanged;
  `archgm bench` runs `hardware-minimal` and the launcher's test
  starts a server on a hardware scenario; a game with the availability
  section encodes the same bytes against the registry and against the
  registry with one stand-in action added (the test that stops the
  re-records), and `offers` replays in check mode after its one
  re-record.
- Verification: chunk checks.

### Chunk 15 — The game master's and the playtester's skills, and the generated references

Status: merged (w4, 28f8a12 + 8b6a4be)
Record: 15a 28f8a12, merge e8884e8; 15b 8b6a4be, merge 5684f3f. Calls for the gate in the wave log.
Wave: 4
Depends on: chunks 1, 2, 9–12
Architecture capture: none (tooling, spec D83).

- Goal: the game master can grow the catalogue and write hardware
  scenarios, and the playtester knows "no data" may mean unreachable;
  `scenario-writing`'s tuning notes are read one topic at a time.
- Scope: in: `archgm catalog --audience hardware` writing `models.md`
  (every model by kind, its numbers) and `kinds.md` (every kind's
  fields, units, ranges); the skill `hardware-catalogue` (`SKILL.md`,
  `template.yaml`, the two generated files); `scenario-writing`'s
  hardware block (a site's `sensors` among its traits, with when to
  grant it: spec D366), tuning presets, travel and repair delays, and a v0.4
  example; `scenario-catalog` regenerated with the new registries; the
  player reference's actions, observables and notices; the playtest
  skill and the playtester's note; the game master allowed to write
  `hardware/`; `make generate` and CLAUDE.md's list of generated
  files; **the tuning notes split by topic** (spec D321), the notes'
  text moved as it is: `tuning-capacity.md` (Capacity, The Apdex
  threshold, Segments and time zones, A heavy journey),
  `tuning-money.md` (The reference P&L, Ending after a 1st, Cash
  timing), `tuning-customers.md` (What outages cost; Memory, word of
  mouth and reputation; Signals; Contracts and the renewal draw;
  Marketing pushes; Offers) and `tuning-hardware.md` (v0.4's presets,
  travel and repair delays, written there); `tuning.md` keeps its
  opening and "Tuning on the author path" and becomes the index naming
  each section's file, so the pointers in `scenarios/` still resolve;
  the skill's and the game master's own pointers name the topic file.
  Out: the audit's A13 change to `scenario-writing` (chunk 23, by the
  game master); the pointers inside `scenarios/` (they resolve through
  the index).
- Creates: `.claude/skills/hardware-catalogue/SKILL.md`,
  `.claude/skills/hardware-catalogue/template.yaml`,
  `.claude/skills/hardware-catalogue/models.md`,
  `.claude/skills/hardware-catalogue/kinds.md` (generated),
  `.claude/skills/scenario-writing/example-v04.yaml`,
  `.claude/skills/scenario-writing/tuning-capacity.md`,
  `.claude/skills/scenario-writing/tuning-money.md`,
  `.claude/skills/scenario-writing/tuning-customers.md`,
  `.claude/skills/scenario-writing/tuning-hardware.md`.
- Changes: `internal/cli/catalog.go`, `internal/registry/catalog.go`
  if the hardware audience reads from it, `internal/cli/cli_test.go`;
  `.claude/skills/scenario-writing/SKILL.md`,
  `.claude/skills/scenario-writing/tuning.md` (the index),
  `.claude/skills/scenario-writing/template.yaml` and
  `.claude/skills/scenario-writing/example-v03.yaml` (their tuning
  pointers only; chunk 23 rewords the template later),
  `.claude/skills/player-cli/SKILL.md`, `.claude/skills/playtest/SKILL.md`,
  `.claude/agents/game-master.md`, `.claude/agents/playtester.md`,
  `CLAUDE.md` (the generated files' list), `Dockerfile` (the build
  stage's references, if it regenerates them).
- Shared: `Makefile` (`generate`), `.claude/skills/scenario-catalog/catalog.md`,
  `.claude/skills/player-cli/reference.md`.
- Interfaces: `hardware.Catalogue` — chunk 1; `registry.Set.Catalog` —
  `internal/registry/catalog.go`.
- Spec sections: [15.2](master-spec.md#152-skills-and-scenarios);
  item 7.
- Atoms: `req_hardware_scenarios`, `req_hardware_catalogue`,
  `user_story_game_master_adds_a_hardware_model`,
  `req_generated_references`, `rule_game_master_never_edits_engine`.
- Revisions: none to `rule_game_master_never_edits_engine`: it already
  lets the game master write hardware models. At the sync:
  `specification_generated_references_layout` (STABLE ARCH): `make
  generate` also writes the hardware references (`models.md` and
  `kinds.md` in the `hardware-catalogue` skill, by `archgm catalog
  --audience hardware`); "Both files" becomes the list of four; its
  TECHNICAL INTERFACE names `--audience gm|player|hardware`.
- Done when: `make generate` writes the two new files and `git diff
  --exit-code` holds; the skill's procedure walks a new model from a
  need to `archgm hardware check`; the template validates; every
  section of the old `tuning.md` is in exactly one topic file, word for
  word, and the index names it.
- Verification: chunk checks.
- Split rule: 15a the hardware audience, the `hardware-catalogue`
  skill, `scenario-catalog` and the player reference regenerated, the
  player's and the playtester's skills, `make generate` and CLAUDE.md;
  15b `scenario-writing`: the tuning split, `tuning-hardware.md`, the
  hardware block, `example-v04.yaml`, the pointers, the game master's
  note. The four tuning files are moved text, not new writing; the
  projection (about 260k with the split, spec D321) is just over the
  threshold.

### Chunk 16 — Golden cases, the v0.4 reference scenario and the budget

Status: merged (w6, 3cebd7a + e9b574e; merges ba719ff, 9e5ab77)
Wave: 6
Depends on: chunks 13, 14
Architecture capture: none.

- Goal: golden cases for v0.4's mechanics, the v0.4 reference
  scenario, and the budget measured.
- Scope: in: new golden cases (a degraded array and its rebuild, with
  and without a URE; a power cut with and without a UPS; a switch
  failure; an internet line's ticket; travel and each doer; an order's
  delivery; a shortage event), recorded for the new cases only; the
  fixture `testdata/scenarios/valid/v04-reference` (`bass`,
  `remembered_hazard`, anniversary billing, an offer with
  `requirements`, plus sites and hardware); `make bench` over it; M2.
  Wave 4's carry-overs (spec D382, D383, D385): the runway at zero
  customers counts the cloud boxes' hosting, the recurring expenses
  and the service fees, never a site box's size price (MS §14); the
  CLI's actions text prints each option's figures and `open_ticket`'s
  supplier, expected-by and cost (MS §12); a Go test that
  `scenario-writing`'s `template.yaml`, `example-v03.yaml` and
  `example-v04.yaml` pass `archgm validate`. Wave 5's server fixes
  (spec D391, D392): a reinstall's `action_started` carries kind
  `reinstall`, the work, not the action `rebuild_array` (MS §12); every
  listing entry's `label` in the words of MS §10 ("Rebuild array of App
  server", "Swap Disk d1 of App server", "Accept offer: …"), the
  action's words kept with its registry entry, no underscore in any
  label. Before the new golden cases are recorded, so they record the
  fixed words. Out: the whole-game set (release gate); the UI's
  hand-copied test labels (chunk 25).
- Creates: `testdata/golden/hw-rebuild/`, `testdata/golden/hw-rebuild-ure/`,
  `testdata/golden/hw-power-cut/`, `testdata/golden/hw-power-cut-ups/`,
  `testdata/golden/hw-switch/`, `testdata/golden/hw-line-ticket/`,
  `testdata/golden/hw-doers/`, `testdata/golden/hw-order/`,
  `testdata/golden/hw-shortage/` (each `scenario.yaml`,
  `actions.json`, then the recorded files);
  `testdata/scenarios/valid/v04-reference/scenario.yaml`,
  `testdata/scenarios/valid/v04-reference/validation.json`;
  `web/tests/golden/` (generated).
- Changes: `internal/sim/bench_test.go` (the file already carries
  `@test-link [[req_performance_budget_sites_and_hardware]]`: the tag
  goes on the new v0.4 bench only, never twice in the file),
  `Makefile` (`BENCH_SCENARIOS`); `internal/validate/warnings.go`,
  `internal/validate/warnings_test.go`; the hardware fixtures' reports
  where the runway moves, rewritten with the report test's `-update`,
  each listed: `testdata/scenarios/valid/hardware-minimal/validation.json`,
  `testdata/scenarios/valid/first-server-hardware/validation.json`,
  `testdata/scenarios/valid/hw-cuts-no-ups/validation.json`,
  `testdata/scenarios/valid/hw-hidden-model/validation.json`,
  `testdata/scenarios/valid/hw-past-retirement/validation.json`,
  `testdata/scenarios/valid/hw-priced-size/validation.json`,
  `testdata/scenarios/valid/hw-unrepairable/validation.json`;
  `internal/cli/author_actions.go`,
  `internal/cli/game_test.go`, `internal/cli/cli_test.go` (the skill's
  YAML test); `internal/sim/rebuild.go`, `internal/sim/rebuild_test.go`
  (the reinstall's kind); `internal/avail/avail.go`,
  `internal/avail/avail_test.go`, `internal/session/offers_test.go`
  (the labels); the action entries' words in
  `internal/content/go_on_site.go`, `internal/content/order_part.go`,
  `internal/content/install_part.go`, `internal/content/swap_part.go`,
  `internal/content/rebuild_array.go`, `internal/content/open_ticket.go`,
  `internal/content/accept_offer.go`, `internal/content/decline_offer.go`,
  `internal/content/restart.go`, `internal/content/resize.go` and
  `internal/registry/registry.go` (the entry's field), with the
  registry documentation test; `.claude/skills/player-cli/reference.md`
  (generated, where it quotes a label).
- Interfaces: `TestGolden` (globs `testdata/golden/*`) —
  `internal/save/golden_test.go`; the listing's `Option` and
  `ListedAction` — `internal/avail/avail.go`; the costs block's
  monthly total — `internal/view/view.go`.
- Spec sections: [17.1](master-spec.md#171-tests),
  [17.3](master-spec.md#173-performance-budget),
  [14](master-spec.md#14-validator),
  [12](master-spec.md#12-the-player-view-observables-and-the-api),
  [15.2](master-spec.md#152-skills-and-scenarios),
  [10](master-spec.md#10-actions); items 1, 2, 9.
- Atoms: `rule_golden_replays`, `req_performance_budget_sites_and_hardware`,
  `req_performance_budget`, `specification_golden_layout`,
  `module_validate`, `rule_validator_report_contents`,
  `req_player_cli`, `user_story_game_master_writes_a_scenario`,
  `rule_notice_kinds`, `rule_hardware_notice_kinds`,
  `rule_rebuild_array_action` (the reinstall's kind);
  `entity_actions_listing`, `specification_offer_answer_actions`,
  `module_availability`, `api_hardware_listing_options` (the labels).
- Revisions: `module_validate` and `rule_validator_report_contents`
  (STABLE, forced at the sync under the owner's go, G8): the runway's
  monthly costs read "the cloud boxes' hosting at their starting
  sizes, the recurring expenses and the service fees; a site box's
  size price is never counted" (spec D382). The labels in words (MS
  §10, spec D392), at the sync, forced under the owner's go and listed
  for G8 (W44): `module_availability` (STABLE ARCH) its label line;
  `entity_actions_listing` (STABLE ARCH) the offer answers' label;
  `specification_offer_answer_actions` (REVIEW) the label's wording;
  `api_hardware_listing_options` (REVIEW) the site and part entries'
  labels; and, if documentalist finds it needed at the sync, a line in
  `module_registry` or `api_registry_entry_interfaces` for the
  registry entry's new words field.
- Recording: the new cases only, never `make golden`:
  `go test ./internal/save -run '^TestGolden$/^(<new cases>)$' -update-golden`,
  then `git diff --exit-code testdata/golden/` on the existing cases'
  folders and `testdata/wholegame/`.
- Done when: the new cases replay in check mode; the existing cases'
  files are byte-identical; M2 within budget, or the figures and the
  hot spot reported to spec-writer; `hw-priced-size`'s runway leaves
  its size price out and a site with a line counts its fee; every
  `scenarios/*/validation.json` unchanged; `archgm game actions`'
  text shows a `swap_part` doer's delay and cost, an `order_part`
  model's price and lead time, and `open_ticket`'s supplier and
  expected-by; the skill's three YAML files validate in `go test`; a
  lost array's `rebuild_array` gives `action_started` with kind
  `reinstall` and the text "Reinstall of App server started; …"; no
  listing label of any UI scenario or golden case's start holds an
  underscore, and the CLI's actions text shows "Rebuild array of App
  server".
- Verification: chunk checks; M2 is this chunk's point.
- Split rule: 16a wave 5's server fixes, then the golden cases; 16b
  the reference scenario, the bench, M2 and wave 4's carry-overs
  (chunk 24 waits for the whole chunk). Its created files are test
  data, not source.

### Chunk 17 — The UI's data layer, notices and glossary for v0.4

Status: merged (w5, a2b9f90 + db52ff8)
Record: 17a a2b9f90, merge 5510d31; 17b db52ff8, merge 3e36650. Calls for the gate in the wave log.
Wave: 5
Depends on: chunk 13, G3, G4
Architecture capture: W5-a (captured in the wave 5 preflight, ATD
1eab768): `specification_ui_v04_store_slices` (the game store's v0.4
slices: sites, the player, the inventory, the shop, suppliers,
tickets; the selection, a box or a site; their re-reads, among them
when `hardware_rev` moves) and `specification_ui_v04_screen_slots`
(the rail's first tab, Box or Site, with a Site tab stub; the
Suppliers drawer's stub, its top bar button and View menu item; the
Part Row and the Repair Form as components with their props and
events, opening the drawer at a part's new ticket among them, which
chunks 19 and 20 place).

- Goal: the UI holds v0.4's state, words every new notice and term,
  builds the Part Row and the Repair Form the Site tab and the Box tab
  share, and gives the screen chunks their slots.
- Scope: in: the store's slices and the re-read; every new notice
  worded from its fields in `web/src/notices.ts` (chunks 9–11 left it
  for here): `arrived_on_site`, `parts_delivered`, `part_swapped`,
  `part_installed`, `line_installed`, `rebuild_started`,
  `rebuild_finished`, `rebuild_failed` (both causes),
  `reinstall_finished`, `action_failed` (`unreachable`,
  `no_replacement`, `array_ok`), `ticket_opened`, `ticket_updated`,
  `ticket_resolved` (each final status), and `action_started` for the
  action `reinstall` with its `up_at` (spec D371); the new ledger
  kinds' words; the glossary's
  sites and hardware entries and forms, from the lexicon; the Site tab
  stub in the rail; the Suppliers drawer stub opened from the top bar
  and the View menu; hardware parts named apart from the store's read
  parts (Read first); the Part Row (name, model, status with "not
  known", repair ticket line, more info, disclosed data, actions,
  pending swap, row refusal) and the Repair Form (replacement, doers
  with the server's delay and cost, summary, confirm, refusal, the
  listing's re-read, a line's subscription), unit-tested on
  `ui-hardware`'s state. **The first `hardware_rev` read** (spec
  D389): the first frame of a connection that carries a
  `hardware_rev` and passes the opening state read's cut-off calls
  for one read of the state and of the listing, whatever its
  `hardware_rev`; after it, a frame whose `hardware_rev` differs from
  the latest one the connection received calls for one (W5-a). The
  state document carries no `hardware_rev`; no server change.
  **"Support tickets"** (spec D387): every word of a segment's
  tickets becomes "support ticket(s)", never a bare "ticket(s)", on
  every screen: the Counts noun ("1 support ticket", "3 support
  tickets"), the `support_tickets` notice, the glossary's support
  ticket entry and its forms (the bare "ticket" and "tickets"
  dropped, the repair ticket told apart), the Customers tab's row,
  figure, unknown value and chart caption, and the alert rule form's
  option, unit, hint, "Now" and condition words; the map's segment
  names no ticket count and stays as it is. The tests reading those
  words follow. Out: every screen's content (chunks 18–22).
- Creates: `web/src/hardware.ts` (the slices' selectors),
  `web/src/components/rail/PartRow.vue`,
  `web/src/components/rail/RepairForm.vue`,
  `web/tests/hardware-store.test.ts`, `web/tests/part-row.test.ts`.
- Stubs: `web/src/components/rail/SiteTab.vue` — filled by chunk 19;
  `web/src/components/SuppliersDrawer.vue` — filled by chunk 21.
- Changes: `web/src/components/TopBar.vue`, `web/src/views/GameView.vue`,
  `web/tests/notices.test.ts`, `web/tests/glossary.test.ts`,
  `web/tests/game-store.test.ts`;
  `web/tests/format.test.ts`, `web/tests/panels.test.ts`,
  `web/tests/condition.test.ts`, `web/tests/e2e/alerts.spec.ts`,
  `web/tests/e2e/panels.spec.ts` (the support tickets' words, D387);
  `testdata/scenarios/ui/ui-hardware/scenario.yaml` (the office gains
  `remote_hands` with a cost; the colo keeps its contractor only and
  stays unwatched, spec D384) and the Go tests it moves (spec D388):
  `internal/httpapi/listings_test.go`, which pins its sites;
  `internal/view/v04_test.go` (`TestUIHardwarePlayerView`'s
  `wantSites`; `TestOfflineSiteInBothViews` keeps its premise, the
  office not known while offline with the player away, by loading the
  fixture without `remote_hands` through `loadUIHardware`'s edit pair,
  and a case with them asserts the office known offline, its power
  and statuses given, its box readings no data);
  `internal/cli/author_test.go` (the office's line gains ", remote
  hands <cost>"); `internal/stream/hardware_test.go`'s offline case,
  checked and changed only if remote hands move it.
- Shared: `web/src/stores/game.ts`, `web/src/notices.ts`,
  `web/src/messages.ts`, `web/src/glossary.json`, `web/src/gameScreen.ts`,
  `web/src/components/Rail.vue`.
- Interfaces: `types.gen.ts` — `web/src/api/types.gen.ts`; the store's
  reads — `web/src/stores/game.ts`.
- Spec sections: [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer),
  [12.1](master-spec.md#121-field-level-additions-the-ui-reads-never-derives);
  item 8. Design docs: [game](../../../ui_ux/screens/game/handoff.md)
  (Stream to Screen; Rail; Tab Switching; suppliers button; suppliers
  item; Notices Strip);
  [glossary](../../../ui_ux/screens/glossary/handoff.md) (Glossary
  Entries; Where Terms Are Marked);
  [site](../../../ui_ux/screens/site/handoff.md) (Part Row; Repair
  Form). The support tickets' words: [game](../../../ui_ux/screens/game/handoff.md)
  (Formats: Counts; Notice Wording: support_tickets; Map: Segment
  accessible name); [customers and cash](../../../ui_ux/screens/customers-and-cash/handoff.md)
  (Components and Content: Tickets);
  [alert rules](../../../ui_ux/screens/alert-rules/handoff.md)
  (Components and Content: Value field; Composing the Condition:
  Observable words, Condition in words);
  [glossary](../../../ui_ux/screens/glossary/handoff.md) (Glossary
  Entries: Support ticket forms; Per Screen and Region: Customers
  tab).
- Atoms: `req_ui_sites_and_hardware`, `rule_hardware_notice_kinds`,
  `req_browser_ui`, `rule_hardware_rev_moves_on_known_change`,
  `rule_part_shows_its_model_facts`, `rule_pending_swap_shown`,
  `rule_who_acts_on_a_repair`,
  `rule_hardware_status_known_only_where_someone_looks`; ARCH:
  `entity_ui_game_store`, `ui_game_screen_regions`,
  `specification_ui_connection_reads`, `specification_ui_notice_wording`;
  W5-a: `specification_ui_v04_store_slices`,
  `specification_ui_v04_screen_slots`.
- Revisions: at the sync (spec D386; the three STABLE ones forced
  under the owner's go, listed for G8; all additive):
  - R17.1 `ui_game_screen_regions` (STABLE): the rail's first tab is
    "Site", showing `rail/SiteTab.vue` on the selected site, while a
    site is selected, and "Box" otherwise, the same tab with the same
    stored value; the screen passes the Site tab the selected site;
    the top bar adds Suppliers (only while the view gives a supplier;
    the View menu's Suppliers item while folded); the drawers are
    briefing, glossary and, in a game with a supplier, suppliers
    (`web/src/components/SuppliersDrawer.vue`), one at a time over the
    stage.
  - R17.2 `entity_ui_game_store` (STABLE): "the selected box" becomes
    "the selection: a box or a site, or nothing".
  - R17.3 `specification_ui_connection_reads` (STABLE): the reads a
    message calls for add the state and the actions listing on the
    notices `arrived_on_site`, `parts_delivered`, `part_swapped`,
    `part_installed`, `line_installed`, `rebuild_started`,
    `rebuild_finished`, `rebuild_failed`, `reinstall_finished`,
    `action_failed`, `ticket_opened`, `ticket_updated` and
    `ticket_resolved`; the state on a `go_on_site` action message; the
    state and the actions listing on the connection's first frame
    carrying a `hardware_rev` that the opening state read's cut-off
    lets through, and then when a frame's `hardware_rev` differs from
    the latest one the connection received (D389).
  - R17.4 `specification_ui_notice_wording` (REVIEW): the table
    covers `rule_hardware_notice_kinds`' kinds too; a part is named by
    its label in the inventory, else the notice's `part_label`; a
    supplier and a model by the notice's `supplier_label` and
    `model_label`; sites and boxes by their labels from the state;
    `ticket_opened`, `ticket_updated` and `ticket_resolved` add the
    Open in Suppliers link, which asks the screen for the suppliers
    drawer at the notice's ticket; the fallback (the server's text)
    covers an `action_failed` reason, a doer (`by`) the UI does not
    know, and the site and box ids the state does not hold (spec
    D398); an unknown `rebuild_failed` cause adds
    nothing and an unknown ticket status shows as sent (ux D191, spec
    D390); the `support_tickets` notice says "support tickets" (D387).
  - W5-a's `specification_ui_v04_store_slices` gains the first frame's
    read (D389), as built.
- Done when: a moved `hardware_rev` triggers one state read and a
  still one none, and a connection's first frame with a
  `hardware_rev` triggers one whatever its value; each of the 13 new
  notice kinds, the three `action_failed` reasons and
  `action_started`'s `reinstall` has words and a test; the glossary's
  lexicon test passes with the new terms; no screen says a bare
  "ticket" or "tickets" for a customer's support ticket;
  `ui-hardware`'s office offers the three doers (self, remote hands,
  contractor) and is known with the player away, even offline; the
  colo offers self and its contractor, its parts' status still not
  known from afar; `make test-go` passes with the fixture changed.
- Verification: chunk checks.
- Split rule: 17a the store, the re-read, notices, glossary, the
  support tickets' words, the stubs, the fixture and its Go tests;
  17b the Part Row and the Repair Form.

### Chunk 18 — Sites on the map and the player's location

Status: merged (w5, ea62cce)
Record: WIP 1912980 squashed into ea62cce, merge a8372a4. Stopped once on a design gate (ux D193). Calls for the gate in the wave log.
Wave: 5
Depends on: chunk 17 (in-wave, W5-a)
Architecture capture: none beyond W5-a (`specification_ui_v04_store_slices`,
`specification_ui_v04_screen_slots`).

- Goal: boxes grouped by site and the cloud, each site's network gear
  and power, and where the player is.
- Scope: in: site frames and the cloud frame, a site with no box,
  the frame head (kind, local time, power when known), network gear as
  part of the site, lines across frames, a site box's accessible name,
  the location chip and a trip in progress. The segment's accessible
  name names no ticket count: nothing to reword (spec D387). Out: the
  Site tab (chunk 19).
- Creates: `web/src/components/map/SiteFrame.vue`,
  `web/src/components/map/LocationChip.vue`, `web/tests/e2e/sites.spec.ts`.
- Changes: `web/src/components/map/MapView.vue`,
  `web/src/components/map/layout.ts`, `web/src/components/map/Box.vue`,
  `web/src/components/map/Line.vue`, `web/src/components/map/MapKey.vue`,
  `web/tests/layout.test.ts`.
- Interfaces: the store's slices — chunk 17; `columnsOf`, `layOut` —
  `web/src/components/map/layout.ts`.
- Spec sections: [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer);
  item 8. Design docs: [game](../../../ui_ux/screens/game/handoff.md)
  (Map).
- Atoms: `req_ui_sites_and_hardware`, `rule_player_location`,
  `rule_battery_ends_shown`, `rule_pending_swap_shown` (a trip's
  "then"), `rule_map_laid_out_from_architecture`; W5-a.
- Revisions: at the sync (spec D386; STABLE, forced under the
  owner's go, G8; additive):
  - R18.1 `rule_map_laid_out_from_architecture` (STABLE, BUSINESS):
    "The layout depends only on the architecture and, in a game with
    sites, on which site each box is on: each site, and the cloud, is
    a frame around its boxes' columns, which keep the journey's order;
    a site with no box is a frame of its own. Scenarios carry no map
    positions." Expectation: "The same architecture on the same sites
    always gives the same layout."
- Done when: the E2E spec shows `ui-hardware`'s two site frames and
  the cloud, the network gear inside them and the player's location
  moving on a trip.
- Verification: chunk checks.

### Chunk 19 — The Site tab: inventory, power, network, spares, orders, shop

Status: merged (w5, b77d8c7)
Record: b77d8c7, merge e88ac90. Calls for the gate in the wave log.
Wave: 5
Depends on: chunk 17 (in-wave, W5-a)
Architecture capture: none beyond W5-a (`specification_ui_v04_store_slices`,
`specification_ui_v04_screen_slots`).

- Goal: the asset inventory of a site and what can be done there:
  going on site, the parts and their status, power, network, the
  boxes' arrays, spares, orders, repair tickets' rows and the shop.
- Scope: in: the Site tab's head, Where You Are, Help on This Site,
  Power, Network, Boxes on This Site, Spares and Orders, Repair
  Tickets (rows opening the drawer), chunk 17's Part Row and Repair
  Form placed for the site's parts and free places, the Shop and its
  order form, the tab's states. Out: the Suppliers drawer itself
  (chunk 21); the Box tab (chunk 20).
- Creates: `web/src/components/rail/ShopSection.vue`,
  `web/tests/site-tab.test.ts`, `web/tests/e2e/site.spec.ts`.
- Changes: `web/src/components/rail/SiteTab.vue` (chunk 17's stub),
  `web/src/actions.ts`.
- Interfaces: the store's slices, the drawer's opening — chunk 17;
  `web/src/components/rail/PartRow.vue`,
  `web/src/components/rail/RepairForm.vue` — chunk 17; the listing's
  options — `web/src/actions.ts`.
- Spec sections: [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set);
  item 8. Design docs: [site](../../../ui_ux/screens/site/handoff.md)
  (Layout Tree; Components and Content; Part Row; Repair Form; Shop;
  Focus and Keyboard; States);
  [repair hardware](../../../ui_ux/flows/repair-hardware/handoff.md)
  (Going on Site; Getting a Part; Swapping; Installing).
- Atoms: `req_ui_sites_and_hardware`,
  `rule_hardware_status_known_only_where_someone_looks`,
  `rule_shop_lists_what_can_be_bought_now`,
  `rule_part_shows_its_model_facts`, `rule_battery_ends_shown`,
  `rule_who_acts_on_a_repair`, `rule_go_on_site_action`,
  `rule_order_part_action`, `rule_swap_part_action`,
  `rule_install_part_action`, `rule_failure_curve_disclosure`; W5-a.
- Revisions: none known.
- Done when: the E2E spec goes on site, orders a spare, swaps a disk
  by each offered doer with the server's delay and cost shown, and
  sees "not known" on an unattended part.
- Verification: chunk checks.
- Split rule: 19a the tab's head, location, power, network, boxes and
  their parts; 19b spares, orders, repair tickets' rows, the shop and
  the order form.

### Chunk 20 — The Box tab's hardware and the repairs from a box

Status: merged (w5, 9acd5b1)
Record: 9acd5b1, merge aa0c898. Calls for the gate in the wave log.
Wave: 5
Depends on: chunk 17 (in-wave, W5-a)
Architecture capture: none beyond W5-a (`specification_ui_v04_store_slices`,
`specification_ui_v04_screen_slots`).

- Goal: a site box's hardware in the Box tab, its rebuild and
  reinstall, its restart from afar, and the E2E parity of the new
  actions and their doers.
- Scope: in: the Box tab's hardware block (site line, array summary,
  rebuild progress, reinstall, parts, install a part, rebuild array);
  the restart and resize entries for a site box; the box's `owned`
  size and price; the rebuild flow's notices; H2's assertion; the
  parity spec extended to `rebuild_array`, `swap_part`,
  `install_part`, `open_ticket` and their `by` values; chunk 17's Part
  Row and Repair Form placed for the box's parts and free bay. Out:
  the Site tab (chunk 19).
- Creates: `web/tests/e2e/hardware-box.spec.ts`.
- Changes: `web/src/components/rail/BoxTab.vue`,
  `web/tests/box-tab.test.ts`, `web/tests/e2e/parity.spec.ts`.
- Interfaces: the store's slices — chunk 17;
  `web/src/components/rail/PartRow.vue`,
  `web/src/components/rail/RepairForm.vue` — chunk 17.
- Spec sections: [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer),
  [10](master-spec.md#10-actions); item 8. Design docs:
  [box details](../../../ui_ux/screens/box-details/handoff.md)
  (Components and Content; Layout Tree);
  [act on a box](../../../ui_ux/flows/act-on-a-box/handoff.md)
  (Restarting; Resizing; Progress and Completion);
  [repair hardware](../../../ui_ux/flows/repair-hardware/handoff.md)
  (Seeing the Cause; Rebuilding).
- Atoms: `req_ui_sites_and_hardware`, `rule_restart_on_a_site_box`,
  `rule_rebuild_array_action`, `rule_site_box_never_resized`,
  `rule_hardware_work_shown_on_box`, `rule_array_levels_and_states`,
  `rule_swap_part_action`, `rule_install_part_action`; W5-a.
- Revisions: none known.
- Done when: the parity spec covers every v0.4 action and doer; H2's
  assertion passes; a rebuild shows its progress and end from the
  server.
- Verification: chunk checks; H2's assertion is this chunk's point.

### Chunk 21 — The Suppliers drawer and repair tickets

Status: merged (w5, 22b1e1a)
Record: 22b1e1a, merge 6179a68. Calls for the gate in the wave log.
Wave: 5
Depends on: chunk 17 (in-wave, W5-a)
Architecture capture: none beyond W5-a (`specification_ui_v04_store_slices`,
`specification_ui_v04_screen_slots`).

- Goal: the supplier interface on screen: each supplier, what it
  covers and its clock in the server's words, opening a repair ticket
  and following it.
- Scope: in: the drawer, supplier cards, repair tickets with their
  statuses and thread, the new repair ticket form (`about`,
  expected by, `included`), opening the drawer from a row, a part, a
  notice; its states. Out: the Site tab's rows (chunk 19).
- Creates: `web/src/components/SupplierCard.vue`,
  `web/src/components/RepairTicket.vue`, `web/tests/suppliers.test.ts`,
  `web/tests/e2e/suppliers.spec.ts`.
- Changes: `web/src/components/SuppliersDrawer.vue` (chunk 17's stub).
- Interfaces: the store's suppliers and tickets — chunk 17.
- Spec sections: [12.2](master-spec.md#122-the-supplier-interface),
  [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer); item 8.
  Design docs: [suppliers](../../../ui_ux/screens/suppliers/handoff.md)
  (Layout Tree; Components and Content; Opening the Drawer; Focus and
  Keyboard; States);
  [repair hardware](../../../ui_ux/flows/repair-hardware/handoff.md)
  (Repair Tickets).
- Atoms: `req_supplier_interface`, `rule_repair_ticket_statuses`,
  `req_ui_sites_and_hardware`, `rule_open_ticket_action`,
  `rule_supplier_kinds`, `rule_repair_clocks`; W5-a.
- Revisions: none known.
- Done when: the E2E spec opens a ticket on the landlord's line and
  sees it open, then closed, with every instant from the server; never
  worded as a customer's support ticket.
- Verification: chunk checks.

### Chunk 22 — Money, the briefing, the result, alert rules and the objectives' words

Status: merged (w5, 2a7fac6 + 4460f86 + 846c08c)
Record: 22a 2a7fac6, merge 7508470; 22b 4460f86, merge b48e912; follow-up 846c08c on the wave branch (ux D205, D206; with the Box tab's ux D198, D201). Calls for the gate in the wave log.
Wave: 5
Depends on: chunk 17 (in-wave, W5-a), G2
Architecture capture: none beyond W5-a (`specification_ui_v04_store_slices`,
`specification_ui_v04_screen_slots`).

- Goal: v0.4's business screens and the player character's words on
  screen.
- Scope: in: the costs tab's owned boxes and service fees table and
  the new ledger kinds; the next 30 days' service fees; the result's
  owned hardware totals; the briefing's sites part (before a game,
  from the scenarios listing); the alert rule form's hardware
  observables; the objectives' words: A1 ("Keep at least … of your
  …", or "Reach at least …" when `floor` is false, G12), A2, and
  `push_prospects_lost_at_most`'s words and mode "over {push}". The
  support tickets' words come from chunk 17 (spec D387). Out: the
  briefings' texts (chunk 23).
- Creates: `web/tests/e2e/hardware-money.spec.ts`.
- Changes: `web/src/components/rail/CostsTab.vue`,
  `web/src/components/rail/CustomersTab.vue`,
  `web/src/components/rail/business.ts`, `web/src/views/ResultView.vue`,
  `web/src/outcome.ts`, `web/src/views/BriefingView.vue`,
  `web/src/components/BriefingBody.vue`, `web/src/components/RuleForm.vue`,
  `web/src/condition.ts`, `web/src/objectives.ts`,
  `web/tests/panels.test.ts`, `web/tests/result.test.ts`,
  `web/tests/briefing.test.ts`, `web/tests/objectives.test.ts`,
  `web/tests/condition.test.ts`.
- Interfaces: the store's slices — chunk 17; the scenarios listing —
  `web/src/api/types.gen.ts`.
- Spec sections: [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer),
  [13](master-spec.md#13-money),
  [15.1](master-spec.md#151-objective-kind-push_prospects_lost_at_most-owners-ruling);
  items 8, 11, 12. Design docs:
  [costs](../../../ui_ux/screens/costs/handoff.md) (Components and
  Content; States); [customers and cash](../../../ui_ux/screens/customers-and-cash/handoff.md)
  (Components and Content);
  [result](../../../ui_ux/screens/result/handoff.md) (Money;
  Objectives); [briefing](../../../ui_ux/screens/briefing/handoff.md)
  (The Sites Part); [alert rules](../../../ui_ux/screens/alert-rules/handoff.md)
  (Composing the Condition); [game](../../../ui_ux/screens/game/handoff.md)
  (Rail).
- Atoms: `rule_hardware_ledger_entry_kinds`, `rule_cash_timing_in_view`,
  `rule_hardware_health_sensor`,
  `rule_objective_push_prospects_lost_at_most`,
  `rule_objective_on_or_during`; G2's (rule OW, rows A1 and A2):
  `req_objective_wording`, `rule_ui_customer_count_words`,
  `rule_ui_account_renews_words`,
  `rule_customer_count_objective_is_a_floor`,
  `rule_segment_customers_at_start_shown`; STABLE: `req_ui_alert_rules`,
  `rule_alert_condition_forms`, `rule_player_view_costs_block`,
  `rule_scenarios_listing`; W5-a.
- Revisions: at the sync (spec D386; R22.1 and R22.2 STABLE, forced
  under the owner's go, G8; all additive):
  - R22.1 `req_ui_alert_rules` (STABLE, BUSINESS): "limited to those
    of the boxes, segments, parts and sites the game's state holds";
    "no data" for a box metric or a hardware observable.
  - R22.2 `rule_alert_condition_forms` (STABLE, BUSINESS): a sixth
    form, hardware: `<part>.status`, `<box>.array` or `<site>.power`,
    an operator, an integer code (`rule_hardware_health_sensor`'s),
    and its no data (`=nodata`). The engine accepts these already
    (waves 2–3), so this also closes the atom's drift from
    `internal/sim/conditions.go`.
  - R22.3 `specification_ui_v03_store_slices` (REVIEW, ARCH): the
    alert rule form "offers only those of boxes, segments, parts and
    sites the state holds".
  - R22.4 `rule_objective_on_or_during` (DRAFT): "push_prospects_lost_at_most
    states it is judged over its push: with the push's start and end
    once the push is announced, without them before." And
    `rule_objective_push_prospects_lost_at_most` (DRAFT): "Its period
    is worded 'from {from} to {to}', the push's start and end from the
    server, once the push is announced, and 'over the launch' before,
    never a period the UI computes." (MS §15.1, which no atom carried;
    ux D205; spec D399.)
- Done when: the E2E spec shows the costs tab's owned box and a line's
  fee, the briefing's sites before a game, and an objective worded
  "Keep at least 8 of your 10"; a rule on `<box>.array` composes.
- Verification: chunk checks.
- Split rule: 22a costs, the next 30 days, the result and the
  briefing; 22b the rule form and the objectives' words.

### Chunk 23 — The player character audit's rewordings, by the game master

Status: merged (w6, 323f33c, merge 1ac6644)
Wave: 6
Depends on: chunks 4, 14, 15, G2, G7
Architecture capture: none.

- Goal: the four scenarios, the template and `scenario-writing` worded
  for the player character, from G7's brief,
  [gm-brief-player-character.md](gm-brief-player-character.md): its
  Part A (the scenarios) by the `game-master` agent, Part B (the skill
  files, which the agent may not write) and Part C by the chunk owner,
  as given (spec D402); launch-week judged by its launch's service and
  the shops it loses (spec D404).
- Scope: in: rows A8–A13 (first-server, launch-week with
  `push_prospects_lost_at_most` and marketing's 75 named as theirs,
  big-deal, big-deal's and kestrel's requirement text, the template,
  `scenario-writing`'s step 4); each scenario validated again
  (`archgm validate --write`); every committed save carrying a
  reworded scenario re-recorded or replaced (the playtest games and
  the reference solutions under `testdata/wholegame/`), logged; the
  first-server validation report the new reference (Read first). Out:
  any engine change (back to spec-writer).
- Creates: none.
- Changes: `scenarios/first-server/scenario.yaml`,
  `scenarios/first-server/brief.md`,
  `scenarios/first-server/validation.json`,
  `scenarios/launch-week/scenario.yaml`,
  `scenarios/launch-week/brief.md`,
  `scenarios/launch-week/validation.json`,
  `scenarios/big-deal/scenario.yaml`, `scenarios/big-deal/brief.md`,
  `scenarios/big-deal/validation.json`; `scenarios/two-time-zones/scenario.yaml`
  only if the brief finds a row there; the reworded scenarios' saves,
  re-recorded or replaced: `scenarios/first-server/playtest/solution.save.json`,
  `scenarios/launch-week/playtest/solution.save.json`,
  `scenarios/big-deal/playtest/solution.save.json` (and the games in
  each playtest folder), the reference solutions
  `testdata/wholegame/first-server-solution/game.save.json`,
  `testdata/wholegame/launch-week-solution/game.save.json`,
  `testdata/wholegame/big-deal-solution/game.save.json` with their
  result and stream files; the idle case
  `testdata/wholegame/first-server/` (its `scenario.yaml`, a copy of
  the scenario, and its save, result and stream);
  `web/tests/briefing-text.test.ts` (first-server's last paragraph);
  `.claude/skills/scenario-writing/template.yaml`,
  `.claude/skills/scenario-writing/example-v04.yaml`,
  `.claude/skills/scenario-writing/tuning-customers.md` ("Marketing
  pushes"),
  `.claude/skills/scenario-writing/SKILL.md`,
  `.claude/skills/scenario-writing/tuning-money.md` (its "section
  Capacity above" points at the capacity tuning file, where Capacity
  now is; spec D385);
  `specs/player-character.md` §7 (the fixed rows leave it, by
  spec-writer on the chunk's report).
- Interfaces: the `game-master` agent — `.claude/agents/game-master.md`;
  the playtest launcher — `tools/playtest/main.go` (built by `make build`).
- Spec sections: [2](master-spec.md#2-scope),
  [15.1](master-spec.md#151-objective-kind-push_prospects_lost_at_most-owners-ruling);
  items 11, 12.
- Atoms: G2's atoms (rule OW, rows A8–A13): `req_objective_wording`,
  `rule_scenarios_worded_for_the_player_character`,
  `rule_game_master_writes_for_the_player_character`,
  `rule_objectives_judge_only_what_is_theirs`,
  `rule_customer_count_objective_is_a_floor`,
  `rule_growth_objectives_need_a_held_lever`,
  `rule_others_targets_attributed`,
  `rule_objectives_use_the_players_verbs`,
  `rule_briefing_never_makes_player_someone_else`,
  `rule_offers_name_who_brings_them`;
  `rule_objective_push_prospects_lost_at_most`,
  `rule_game_master_never_edits_engine`, `rule_golden_replays`.
- Revisions: `rule_scenarios_worded_for_the_player_character` (DRAFT):
  launch-week judged by the push's lost prospects and the shops lost
  unhappy (spec D404), applied at the preflight.
- Recording: each reworded scenario's whole-game case only, never
  `make golden`: `go test -tags wholegame ./internal/save -run
  '^TestWholeGame$/^(first-server|first-server-solution|launch-week-solution|big-deal-solution)$'
  -update-golden`.
- Done when: each scenario validates with its warnings understood
  (launch-week's A7 warning gone); launch-week's objective is the new
  kind, its author path's lines ending as the brief's A2 table says; every re-recording is listed with its reason in the wave log;
  no tuning file names a section another file holds.
- Verification: chunk checks; the validations are this chunk's point.

### Chunk 24 — The three v0.4 scenarios

Status: merged (w6, 62c0d57, merge 27a1ca6)
Wave: 6
Depends on: chunks 14, 15, chunks 16 and 23 (in-wave; 16: the runway
and the CLI's actions text, spec D382, D383)
Architecture capture: none.

- Goal: the three scenarios of MS §15.2, written by the `game-master`
  agent from briefs, valid, and playtested viable.
- Scope: in: three briefs from MS §15.2 (*the office server*, *the
  power cut*, *the coworking space*), each handed to the
  `game-master` agent; `archgm validate --write` passing; `bin/playtest
  <id>` (3–5 games) each, viable when one game is won; each
  scenario's reference solution in the whole-game set. Out: changing
  an engine default (a ruling); a model or mechanic the game master
  asks for (a model by the `hardware-catalogue` skill is the game
  master's; a mechanic goes back to spec-writer).
- Creates: `scenarios/office-server/`, `scenarios/power-cut/`,
  `scenarios/coworking-space/` (each with its scenario, brief,
  validation report and playtest folder);
  `testdata/wholegame/office-server-solution/`,
  `testdata/wholegame/power-cut-solution/`,
  `testdata/wholegame/coworking-space-solution/`; a model file under
  `hardware/` only if the game master adds one through its skill.
- Interfaces: the `game-master` agent — `.claude/agents/game-master.md`;
  the playtest launcher — `tools/playtest/main.go`; the `hardware-catalogue`
  skill — chunk 15.
- Spec sections: [15.2](master-spec.md#152-skills-and-scenarios);
  item 9.
- Atoms: `req_hardware_scenarios`, `req_playtest`,
  `rule_playtest_verdict`, `rule_reference_solution_choice`,
  `rule_game_master_never_edits_engine`, `domain_hardware_lessons`.
- Revisions: none known.
- Recording: as chunk 23, the new whole-game cases only.
- Done when: each scenario validates with its warnings understood in
  its brief; each playtest is viable; the reports say what the
  failures cost.
- Verification: chunk checks; the playtests are this chunk's point.
- Split rule: 24a two scenarios; 24b the third and the whole-game
  references. Its created files are scenario data, not source: the
  five-file threshold does not apply.

### Chunk 25 — Wave 5's UI carry-overs: objectives' names, the push's read, the ticket form's read, the Site tab's parity

Status: merged (w6, 4233aae + f95636a; merges f491ca7, 394dd41)
Wave: 6
Depends on: wave 5; G15 (done, 1b87911)
Architecture capture: none (view fields fixed by MS §12.3 items 20, 21
and §12.1 item 7).

- Goal: what wave 5's gate left between the server and the screens: no
  objective shows an id, a push objective's dates appear when the
  push is announced, the ticket form's expected-by is the server's as
  of its opening, and the Site tab's entries are held to the listing.
- Scope: in: the state's objectives gain `segment` (a push
  objective's push's target) and `account_label` (an `account_renews`
  objective's account, from the scenario, held or not; spec D393), in
  both views, and so do the scenarios listing's objectives the briefing
  page reads (`ObjectiveSpec`), through one struct both embed, as
  `Mode` is (spec D401), with their schema docs; the objectives' words from them
  per G15 (briefing, rail, result); `marketing_push_announced` and
  `marketing_push_started` join `STATE_REREADS` (spec D394); the
  repair ticket form reads the listing when it opens and shows that
  read's `expected_by`, in G15's state while it reads (spec D395);
  `parity.spec` gains the Site tab: on `ui-repair`, its entries
  (`go_on_site`, `order_part` with its models and `max_count`,
  `install_part` on the site with its models and doers, a site part's
  `swap_part` and `open_ticket`) against the listing (spec D396); the
  UI tests' hand-copied labels follow MS §10's words (chunk 16).
  Out: the server's labels and the reinstall's kind (chunk 16).
- Creates: none, unless no UI scenario has a push announced `ahead`
  with its objective: then `testdata/scenarios/ui/ui-push/scenario.yaml`.
- Changes: `internal/view/view.go`, `internal/view/scenario.go`
  (`ObjectiveSpec`, `ScenarioObjectives`), `internal/view/v04_test.go`,
  `internal/httpapi/schema.go` (`docs`); `web/src/objectives.ts`,
  `web/src/messages.ts`, `web/src/stores/game.ts`,
  `web/src/components/SupplierCard.vue`; `web/tests/objectives.test.ts`,
  `web/tests/game-store.test.ts`, `web/tests/suppliers.test.ts`,
  `web/tests/box-tab.test.ts`, `web/tests/part-row.test.ts`,
  `web/tests/site-tab.test.ts`; `web/tests/e2e/parity.spec.ts`,
  `web/tests/e2e/suppliers.spec.ts` (its expected-by compared with the
  form's own read); `schema/api-v1.schema.json`,
  `web/src/api/types.gen.ts` (generated); with `ui-push`,
  `web/tests/e2e/home.spec.ts` and `web/tests/e2e/harness.spec.ts`'
  scenario lists.
- Interfaces: `Objective` and `Mode` — `internal/view/view.go`; the
  scenarios listing's objectives — `ScenarioObjectives`; the
  push of an objective — `Game.ObjectivePush`; the store's `reread` —
  `web/src/stores/game.ts`; the listing's `open_ticket` — `web/src/actions.ts`.
- Spec sections: [12.1](master-spec.md#121-field-level-additions-the-ui-reads-never-derives),
  [12.3](master-spec.md#123-what-the-view-gives-the-design-settled-with-the-design-set),
  [15.1](master-spec.md#151-objective-kind-push_prospects_lost_at_most-owners-ruling),
  [16](master-spec.md#16-the-ui-what-v04-adds-for-ux-writer); item 8.
  Design docs: [briefing](../../../ui_ux/screens/briefing/handoff.md)
  (Objective Wording);
  [suppliers](../../../ui_ux/screens/suppliers/handoff.md) (Supplier
  Card; States); [site](../../../ui_ux/screens/site/handoff.md)
  (Components and Content).
- Atoms: `rule_objective_push_prospects_lost_at_most`,
  `rule_objective_account_renews`, `rule_ui_account_renews_words`,
  `req_objective_wording`, `specification_v04_view_documents`,
  `specification_ui_v04_store_slices`,
  `specification_ui_connection_reads`, `rule_push_announcement`,
  `rule_open_ticket_action`, `rule_ui_offers_exactly_the_listing`,
  `req_ui_sites_and_hardware`.
- Revisions, applied at the preflight: `specification_ui_connection_reads`
  (STABLE ARCH, forced under the owner's go, G8) gains the push's two
  notices; `specification_v04_view_documents` (in place of
  `specification_objective_mode`) gains `segment` and `account_label`;
  `rule_objective_push_prospects_lost_at_most` and
  `rule_ui_account_renews_words` the objectives' names (spec D393);
  `specification_ui_v04_store_slices` the listing's objectives.
- Done when: no objective's words in the briefing page (before a game,
  from the scenarios listing), the briefing drawer, the rail or the
  result show a push's or an account's id; on a game whose push is announced
  `ahead`, the push objective shows the push's dates once the notice
  arrives, with no other read; the ticket form's expected-by equals
  that of a listing read made as it opened; the parity spec covers the
  Site tab's every entry and doer; the golden replays unchanged (the
  stream's objectives carry index and status only).
- Verification: chunk checks; the parity spec is this chunk's point.
- Split rule: 25a the objectives' two fields, their words and the
  push's read (G15's words); 25b the ticket form's read, the Site tab's
  parity and the hand-copied labels.

## Release gate

On branch `v0.4-rg`, cut from `main` after the last wave's merge:

1. The engine's version: `internal/version/version.go`'s
   `EngineVersion` set to 0.4.0; the `engine` field rewritten in the
   committed saves and validation reports, and nothing else (`git diff
   --word-diff`); `archgm version` says 0.4.0; the golden check mode,
   `go test ./...` and the first-server validation diff pass.
2. Every item of the [definition of done](master-spec.md#20-definition-of-done)
   checked on the merged code; G8, G9 and G10 recorded with their
   state.
3. `make whole-game` (the sweep, with `make golden`'s re-record of the
   whole-game set: the reworded and new scenarios' cases, each
   re-recording logged) and the image check, with `hardware/` in the
   image.
4. M1 and M2 again; H1; H2 by hand.
5. ux-writer freezes the design set into `ui_ux/versions/v0.4/`, the
   `-v04` specimen pages with it (ux D185); spec-writer archives what
   is closed (skill `milestone-archive`), keeping v0.4's review
   register live for G8.
6. The release notes (`release-notes.md`): what v0.4 does, its
   figures, what is not done yet.
