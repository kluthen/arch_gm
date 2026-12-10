# v0.2 — Wave log

The wave driver's record of v0.2's build: one entry per wave (start,
preflight verdicts, chunks and their figures, the gate, the sync, the
merge). Plan: [build-plan.md](build-plan.md). Authoritative for what
happened; the plan holds what is to be built.

## Wave 1 (started 2026-12-09)

Branch `v0.2-w1`, cut from `main` at the merge of `v0.2-prep`
(v0.2's spec, design and plan v5, merged into `main` and pushed the same
day; CI on the v0.1 release merge passed). Chunks 1–5.

- **κ = 2**, the owner's standing setting from v0.1 (the plan's delta
  still says 1; spec-writer to align it).
- **G7 open:** Node's 2026-12-09 security release is not out
  (nodejs.org lists 26.14.0, 2026-11-30, as newest; the plan excludes
  it). Host: Node 22.23.5, npm 12.2.0; Playwright cache holds chromium
  1228/1234/1243 and firefox 1543, not the pinned 1255/1572. Chunk 1
  (and 2, which depends on it) wait; chunks 3, 4, 5 are Go-only.
- **Dispatched at start, in parallel:** documentalist wave preflight
  (chunks 1–5, captures, G2's D107 wording); codebase-explorer for G5;
  security-advisor for G3's re-run.
- **G5 (codebase-explorer):** v0.1 ships part of MS §8. Shipped:
  - recurring expenses, the overdraft, `utc_offset`;
  - the business observables' history;
  - ledger `description`;
  - `no_such_game`.

  Missing or different:
  - the stream does not resume from `Last-Event-ID`;
  - no `GET /v1/scenarios`;
  - notices carry `text` and a `fields` array;
  - `since` is inclusive;
  - the speed reason is `alert`;
  - a bad run-until instant answers `invalid_params`;
  - a scenario that fails to load answers `internal_error`;
  - `company` has no source in the scenario format.

  Several of the plan's **Files** paths do not exist (`view/player.go`, `httpapi/games.go`, `errors.go`, `history.go`, `join.go`…). The report is handed to spec-writer for the plan revision (O19, `company`, O18, O11, chunks 3 and 4 trimmed, Files fixed, κ = 2).
- **G3 re-run (security-advisor):** every pin is clear, no advisories. Five pins are younger than the 7-day release age and are stepped back:

  | Package | From | To |
  |---|---|---|
  | vue | 3.5.47 | 3.5.46 |
  | vite | 8.4.2 | 8.4.1 |
  | vue-tsc | 3.4.1 | 3.3.14 |
  | typescript-eslint | 8.75.0 | 8.74.0 |
  | prettier | 3.10.2 | 3.10.1 |

  The step-backs are the driver's call on the advisor's recommendation, sent to spec-writer. `@axe-core/playwright` is set at 4.14.1. The Node 26 security patch and its image are not out yet (26.14.0 is treated as affected), so G3 stays open on Node only.
- **Wave preflight (documentalist, 92e17ea).** Verdicts by chunk:

  | Chunk | Verdict |
  |---|---|
  | 1 | PROCEED |
  | 2 | PROCEED |
  | 3 | sign-off pending (G5, O19, W1-b) |
  | 4 | sign-off pending (G5, O19, W1-c) |
  | 5 | PROCEED |

  Captures:
  - recorded as DRAFT: W1-a `module_webui` and W1-d `specification_join_lease`;
  - held until the trim of chunks 3 and 4: W1-b and W1-c, additive revisions to STABLE architecture atoms.

  **G2 closed:** D107's wording is applied to `rule_ui_rereads_journals_on_connect`, and the other two points were already applied.

  Sent to spec-writer:
  - the plan fixes (chunk 1's capture line, which names tooling atoms that don't exist; Revisions for `api_http_server`, `module_live_driver` and `module_internal_packages`; the atoms missing from chunks 3 and 4);
  - two more v0.1 changes for O19: the creation codes `no_such_scenario` and `invalid_scenario`, and the non-`/v1/` 404 that becomes the UI page.
- **Driver's call, logged for G11:** the plan's approval covers additive revisions to STABLE architecture atoms (W1-b, W1-c and the chunk Revisions). Atom statuses stay the owner's.
- **Plan v6 (spec-writer, a36031e).**
  - Rulings:
    - spec D177 (O19): additive throughout; v0.1's names and codes stay, `api` 1, the contract only grows.
    - spec D178: no `company` in v0.2.
    - spec D179 (O18): new chunk 18 in wave 1, the launcher's cost record, Go only.
    - spec D180 (O11): G5's answers; no stream resume in v0.2.
    - spec D181: G3's five step-backs.
  - All of them are logged in review.md for G11.
  - Chunks 3 and 4 are trimmed, each with a split rule, and every Files line is corrected.
  - G2 and G5 are done.
  - New G12: ux-writer aligns the design set with D177 and D178 before G6 (it blocks wave 2).
  - Wave 1 is now chunks 1–5 and 18; κ = 2.
- **Captures W1-b and W1-c and the D177/D178 realignment (documentalist, 98e20d6).**
  - Chunks 3 and 4: PROCEED.
  - Chunk 18: PROCEED, sign-off pending. A new DRAFT atom, `rule_playtest_records_its_cost`, records the cost. One owner question: STABLE `rule_playtest_summary_from_saves` needs a reworded clause to allow `cost_usd`.
  - Plan fixes sent to spec-writer: `specification_playtest_launch` added to chunk 18, and MS §8's "UTC" changed to match v0.1's "any offset".
  - Business atoms that describe v0.1 again (`rule_run_until_bound`, `rule_api_errors_have_stable_codes`, `req_alert_rules`) stay DRAFT. Re-promoting them is the owner's call after chunk 4's sync.
- **Chunks dispatched (κ = 2):**
  - chunk 5, the join lease;
  - chunk 3, the view and stream fields.
- **G12 dispatched to ux-writer** (the design set aligned with D177/D178).
- **Plan v7 (spec-writer, cae9233):** chunk 18's Atoms and Revisions completed, the owner question in review §4; MS §8's run-until instant takes any UTC offset (D177, no new ruling).
- **G12 cleared (ux-writer, ffc45ab).** ux-critic returned ALIGNED on round 2; round 1's two low findings were fixed.
  - Refusals are worded by `path`.
  - `alert` and `ended` are added to the reason table.
  - The run-until hint now names the end.
  - A Notice Wording section covers v0.1's nine kinds, falling back to `text`.
  - The company line is gone.
  - Recorded as ux D79–D81; ux Q18 is closed and the ux open questions are empty.
- **Dispatched next:**
  - spec-writer, to fix MS §7.3's leftover "before the game's end";
  - ux-writer, for G6, the freeze into `ui_ux/versions/v0.2/`.
- **Chunk 5 merged** (493b8a2; 5a e5be1c0, 5b 8e1a1dd). All of its Done when items are evidenced by live tests on a fake clock and the HTTP lease test. `make golden` and `make generate` are clean.
  - Calls made within the chunk:
    - `no_such_lease` answers 404;
    - the join's body is optional, so v0.1's CLI join without a body still works;
    - the game's end does not end the lease.
  - Left for the sync: the `module_live_driver` and `api_http_server` revisions.
  - Merges still to come: chunk 4 conflicts on the listing's field count (`httpapi_test.go`), `GameEntry` and `Info`. Chunk 3 adds `alert_released` beside `lease_expired`.
  - Figures: 1 agent, 53 tool calls, 5.5M tokens in / 37k out, max context 148k, $2.52.
- **Spec fix (spec-writer, 131c55a):** MS §7.3 run-until matches §8 and D177. The rest of the spec and the access model were swept clean. The agent's report gave the wrong hash.
- **G6 cleared (ux-writer, a623cd2):** the design is frozen in `ui_ux/versions/v0.2/` (ux D82), the specimens moved there, and their notices redrawn to the Notice Wording. Chunks cite `versions/v0.2/` and keep importing the root `ui_common.css`. A design fix during the build goes to both, with a decision entry. G6 and G12 are set to done in the plan.
- **Chunk 4 merged** (99c5c45; 4539ca4). Every Done when item is evidenced:
  - the scenarios listing leaks nothing omniscient;
  - the journals' `n` is exact across a lost connection (a deliberately broken offset made the test fail);
  - `created` and the alerts listing's 9 fields;
  - an unknown body field is named in `path`;
  - the pinning tests for v0.1's history, run until and create codes;
  - golden files unchanged.

  Readings it made where the spec is silent, for spec-writer at the gate:
  - `created` for a game reloaded at server start is the reload's time, because the save doesn't keep it;
  - the alerts listing's `since` and `observed`.

  Figures: 1 agents, 72 tool calls, 9.2M tokens in / 50k out, max context 208k, $3.75 at API prices.
- **Chunk 3 merged** (fdda405; 66486be). Every Done when item is evidenced. Golden checkpoints are identical. The short set is re-recorded, and a test shows it equals v0.1's files once the added fields are removed.
  - The field names it chose are in the plan's Record, and go to the sync for `entity_state_document` and `specification_state_stream`.
  - It did not run `make golden`: that target also re-records the whole-game set, which is planned for the release gate. `TestWholeGame` (`-tags wholegame`) is expected to fail on the added fields until then.
  - Risk: during a resize cut short by a crash, the cost price shows the old size until the box recovers.
  - Figures: 1 agents, 97 tool calls, 18.1M tokens in / 72k out, max context 258k, $6.21 at API prices.
- **Chunk 18 merged** (88d31d0; 603e894). Every Done when item is evidenced with stub sessions: a record, a record without the figure, no record, and a cut by the time limit. The command line differs from v0.1's only by `--output-format json`.
  - One edit outside the Files line: `probe_test.go`, to avoid a second format flag.
  - The new DRAFT `rule_playtest_records_its_cost` has no code link. Tooling carries no new tags, but `tools/playtest` already has v0.1 tags. The sync decides.
  - Figures: 1 agents, 24 tool calls, 1.7M tokens in / 14k out, max context 90k, $0.97 at API prices.
- **Wave gate note:** `make golden` runs `-update-golden` with `-tags wholegame`, so it re-records the whole-game set, which the plan keeps for the release gate. At this gate the golden check runs in check mode (`go test ./internal/save -run '^TestGolden$'`) and the whole-game files are left alone. Plan delta to correct at the next revision.
- **Wave 1 state:** chunks 3, 4, 5 and 18 are merged. Chunks 1 and 2 are blocked on G7/G3: the Node 26 security release was still unpublished at 07:06 UTC.
- **Interim Go check on the merged wave branch** (after 88d31d0, armenelos): `make lint test` passes, and `TestGolden` in check mode passes.
- **Owner ruling (2026-12-09), on Node.** The owner wrote: "i allow you to work on the currently installed version of node. I understand the risks but it's only a security patch…", then "if need be install node 26".
  - The host only had Node 22.23.5, a different major from the plan's 26, so the driver installed Node 26.14.0 user-local in `~/.local/opt/node-v26.14.0-linux-x64`. The tarball's checksum was verified against nodejs.org's SHASUMS256. A symlink in `~/.local/bin` puts it ahead of `/usr/bin`. The global npm in `~/.npm-global` was upgraded to 12.2.3.
  - The move to the security patch, once it is published, is a follow-up.
  - spec-writer is recording the ruling and revising G3, G7 and the follow-up. Chunk 1 is dispatched on 26.14.0.
- **Spec D183 and plan v8 (spec-writer, 63a92a6).**
  - The ruling: Node 26.14.0 until the patch, with the image pinned by digest.
  - G3 is done. G7's Node part is done; its browsers part is still open for chunk 8.
  - G8 records the accepted risk in `.tech`.
  - New gate G13: the move to the Node 26 security patch. It is one small change with a security-advisor check before and after, and it blocks the release gate.
  - Spec D182 is unused on every branch; `doc-ids next` skipped it, and the gap is harmless.
- **The owner asked that the dev container carry the right tools.** The bar sent to chunk 1:
  - Node 26.14.0 and npm 12.2.3, copied from the pinned image;
  - Playwright's Chromium 1255 and Firefox 1572, with their system packages, at a fixed `PLAYWRIGHT_BROWSERS_PATH`;
  - Go unchanged;
  - shown on the host's Docker: the image builds, `make check-env` and `make build` pass inside it, and a headless browser launches.
- **Chunk 1 stopped on a spec conflict.** WIP 08aa22d on `v0.2-c1-web-toolchain`; the worktree is kept.
  - Everything else is met and evidenced.
  - The dev container meets the owner's bar: the image builds in about 65 s and is 2.71 GB, of which 1.0 GB is browsers. Inside it, `make check-env` and `make build` pass, the content hashes are identical to the host build, and Chromium 159 and Firefox 159 launch headless.
  - M1 = 32,663 bytes gzip (limit 1 MiB).
  - The conflict: MS §11.2's lockfile check refuses any entry marked with install scripts, and vite 8.4.1's darwin-only optional `fsevents` 2.3.3 is one.
  - Also found: `js-yaml` 4.3.2 under `@apidevtools/json-schema-ref-parser` 11.9.3, beside G3's 5.5.0.
  - Both went to security-advisor for vetting, then to spec-writer for the ruling.
- **Vetting by security-advisor** (read-only, on chunk 1's lockfile):
  - `fsevents` 2.3.3 is clear and should be admitted by name, version and `sha512`.
  - `js-yaml` 4.3.2 is clear; it is the 4.x line's fix.
  - `cve-watch check` found 4 medium findings the chunk brought in: glob 13.0.7 and minimatch 10.2.6, via `@vue/test-utils` → `js-beautify`, reached only from js-beautify's command line and dev-only. They are fixed by two scoped overrides (glob 14.0.7, minimatch 11.0.10).
- **Driver's ruling under the delegation, logged for G11:** an install-script exemption list (exact name, version and integrity, still optional and not on linux), the two overrides, and the js-yaml note reworded.
  - spec-writer is amending MS §11.2 and G3.
  - A fresh coding-leader is resuming chunk 1 from 08aa22d with this settlement and will merge it.
- **Spec D184 and plan v9 (spec-writer, 19ec185):** MS §11.2 gains the install-script exemption list (`fsevents` 2.3.3) and the rule on scoped overrides. G3's pins are updated. Logged as B9 for G11.
- **Chunk 1 merged** (26c232c; bb73b41), resumed from the WIP with D184.
  - `check-lockfile`: 287 packages pass. Fixtures: the exempted one passes; the other version, the other integrity, not-optional and on-linux all fail.
  - The overrides apply: glob 14.0.7, minimatch 11.0.10 throughout, path-scurry 3.0.3 new. `cve-watch check` reports 0.
  - The dev container was rebuilt with them and `make build` passes inside it.
  - On the wave branch, `make build` and `make test` pass.
  - M1 is 32,663 bytes gzip.
  - Figures (both owners): 3 agents, 104 tool calls, 8.1M tokens in / 82k out, max context 139k, $4.44 at API prices.
- **Chunk 2 merged** (c410c15; a8fbef9). Every Done when item is evidenced by tests and by curl against the built binary: the headers, a foreign Host or Origin refused, the playtest 404, non-GET refused, the address printed.
  - Choices where the spec is silent:
    - HEAD is served alongside GET;
    - `/v1` stays the API's;
    - a missing hashed asset gets the page;
    - the wording of the printed line.
  - First server-side timing (curl, not M4): the page in 0.4–0.65 ms.
  - Figures: 1 agents, 38 tool calls, 3.2M tokens in / 29k out, max context 111k, $1.67 at API prices.
- **Every wave-1 chunk is merged** (1, 2, 3, 4, 5, 18). The wave gate starts.
- **Wave gate (coding-executor, at e2b5ddc, armenelos idle).** Every step passes; no fix commits.

  | Step | Result |
  |---|---|
  | `make lint test` | exit 0 |
  | `make generate` | no diff |
  | `TestGolden`, check mode, `-count=1` | 7 passed |
  | `make check-lockfile` | 287 packages; the fixtures behave as required |
  | `make e2e` | a stub until chunk 8: it builds, then passes |

  - **M1:** 32,663 bytes gzip, 3.1% of the 1 MiB limit, unchanged since chunk 1.
  - **M4,** first load of `/` from the local server with cold caches, 5 runs each:

    | Browser | Median | Max |
    |---|---|---|
    | Chromium 159.0.8154.6 (headless shell 1255) | 27.9 ms | 47 ms |
    | Firefox 159.0 (1572) | 142 ms | 149 ms |

    Limit 2 s. Machine: Ryzen 5 PRO 8640HS. The browsers ran in the dev container image with host networking; Node 26.14.0 and Playwright 1.65.2 there. M4 measures today's minimal UI shell, so it is worth re-taking as the bundle grows.
- **G8 cleared (security-advisor, f9b670d): CLEAR.**
  - The resolved tree matches G3's pins exactly. The overrides and the `fsevents` exemption hold.
  - The bundle ships only Vue: `@vue/reactivity`, `runtime-core`, `runtime-dom` and `shared`.
  - `.tech` now carries the lockfile, Node 26.14.0 as a platform, the node image, setup-node, and the web tooling.
  - The 17 CVEs of Node's 2026-12-09 release are ignored under D183, approved by the owner, until 2026-12-16.
  - `cve-watch check` exits 0.
  - The two Debian image entries stay without a CPE. A CPE would only produce false positives; the reason is written into `.tech`.
- **Node 26.15.0 is published** (security release, 17 CVEs). G13 can start once `node:26.15.0-trixie-slim` is on Docker Hub; it was not there at about 09:00 UTC.
- **Pending for the owner (G11):**
  - Playwright browsers. Proposed default: test-only, loopback only, not watched by cve-watch, re-checked at each Playwright bump.
  - The Node risk's review date, 2026-12-16.
  - Optional: SBOMs for the Debian images.
- **For spec-writer:** G3 calls `sha256:0266f6c9…` "the linux/amd64 digest", but it is the multi-arch index's digest. The amd64 manifest is `sha256:978934d8…`.
- **Wave sync (documentalist, 1515735 and bddb084).** Every chunk Revision is applied, with statuses unchanged.
  - Tags were placed for `rule_playtest_records_its_cost` (in `tools/playtest`) and `rule_state_carries_scenario_text`. The latter has no test yet.
  - Broken `tags:` lines in three wave-1 captures are repaired.
  - Two additive architecture revisions are applied under the plan's approval, the driver's call, logged for G11:
    - `specification_server_data_directory` gains the live-log reasons `lease_expired` and `alert_released`;
    - `specification_package_dependencies` places `webui`.
  - `atd lint` is clean, and `atd check --full` shows 266 atoms. The UI rules are still NO_IMPL.
  - Open for the owner at G11:
    - the wording of `rule_playtest_summary_from_saves` (`cost_usd` comes from the session's closing record);
    - optionally, "billed size during a resize" in `rule_player_view_costs_block`;
    - the DRAFT atoms to re-promote once v0.2 ships, among them the contract's `req_http_api`, `req_state_stream`, `req_player_view`, `req_alert_rules`, `rule_api_errors_have_stable_codes` and `rule_run_until_bound`.
- **After the sync:** `make lint test` and `TestGolden` (`-count=1`) pass. `doc-ids compare main v0.2-w1` shows 0 collisions.

### Wave 1 report (2026-12-09)

**Chunks merged:**

| Chunk | What it built | Merge |
|---|---|---|
| 1 | the web toolchain, build and dev container | 26c232c |
| 2 | serving the UI | c410c15 |
| 3 | the view and stream fields | fdda405 |
| 4 | listings, journals and codes | 99c5c45 |
| 5 | the join lease | 493b8a2 |
| 18 | the playtest's cost | 88d31d0 |

No chunk was moved.

**Gates cleared:** G2, G3 (under D183/D184), G5, G6, G7's Node part, G8 and G12.

**Gates still open:**

| Gate | What remains | Who holds it |
|---|---|---|
| G7 | the Playwright browsers on the host, before chunk 8 | owner |
| G9 | CI with the UI jobs, which runs on this push | owner/CI |
| G10 | a first-time player, after wave 4 | owner |
| G11 | the end review | owner |
| G13 | Node 26.15.0, waiting for its Docker image | wave driver, with security-advisor |

**Rulings of the wave:** spec D177–D181, D183 and D184; ux D79–D82.

**Owner questions for G11:**
- the wording of `rule_playtest_summary_from_saves`;
- the Playwright browsers' watching default;
- the Node risk's review date, 2026-12-16;
- the wording of the costs block during a resize;
- which atoms to re-promote at release.

**Figures:**
- M1: 32,663 bytes gzip.
- M4: Chromium 27.9 ms and Firefox 142 ms (medians, armenelos).
- Cost: 25 agents, about 990 tool calls, 102M tokens in and 658k out, max context 258k (chunk 3's owner, under the 300k mark), $47.65 at API prices, 2h33.
- 59% of the cost fell outside chunks: preflight, captures, three plan revisions, the G12 and G6 design work, G3, G8 and the sync. A first wave carries those.

#### v0.2 wave 1

- Time: 2026-12-09 07:37 → 2026-12-09 10:10 (2h33)
- Agents: 25 · tool calls: 988 · model turns: 957
- Tokens in: 102.7M (fresh 2k, cache write 2.7M, cache read 99.9M) · out: 659k
- Max context: 258k (coding-leader: v0.2 w1 chunk 3 view and stream fields)
- Cost: $47.76 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)

#### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| coding-leader | 7 | 369 | 45.1M | 270k | $18.83 | 39% | 258k |
| documentalist | 3 | 157 | 15.9M | 103k | $7.24 | 15% | 171k |
| driver (top level) | 1 | 77 | 15.2M | 68k | $6.99 | 15% | 248k |
| spec-writer | 5 | 118 | 10.0M | 83k | $5.43 | 11% | 166k |
| ux-writer | 2 | 85 | 7.3M | 46k | $3.37 | 7% | 131k |
| security-advisor | 3 | 85 | 4.3M | 50k | $2.84 | 6% | 86k |
| codebase-explorer | 1 | 49 | 3.0M | 18k | $1.51 | 3% | 115k |
| ux-critic | 2 | 31 | 1.3M | 15k | $1.09 | 2% | 78k |
| coding-executor | 1 | 17 | 581k | 7k | $0.45 | 1% | 41k |

#### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 | 3 | 104 | 8.1M | 82k | $4.44 | 9% | 139k |
| 2 | 1 | 38 | 3.2M | 29k | $1.67 | 3% | 111k |
| 3 | 1 | 97 | 18.1M | 72k | $6.21 | 13% | 258k |
| 4 | 1 | 72 | 9.2M | 50k | $3.75 | 8% | 208k |
| 5 | 1 | 53 | 5.5M | 37k | $2.52 | 5% | 148k |
| 18 | 1 | 24 | 1.7M | 14k | $0.97 | 2% | 90k |
| outside chunks |  |  |  |  | $28.19 | 59% |  |

#### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 25 | 3% |  | 23k |
| doc-get | 24 | 2% |  | 75k |
| plan | 79 | 8% | 24 | 239k |
| spec | 65 | 7% | 2 | 215k |
| design | 18 | 2% | 2 | 83k |
| intent | 70 | 7% | 10 | 289k |
| other docs | 106 | 11% | 8 | 356k |
| source | 49 | 5% | 10 | 56k |
| checks | 41 | 4% |  | 37k |
| git | 90 | 9% |  | 327k |
| shell other | 334 | 34% | 27 | 856k |
| skills | 12 | 1% |  | 402 |
| other files | 42 | 4% | 9 | 270k |
| other tools | 33 | 3% |  | 11k |

#### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| coding-leader | v0.2 w1 chunk 3 view and stream fields | 97 | 258k | $6.21 |
| driver (top level) | driver session 467038b8 | 77 | 248k | $6.99 |
| coding-leader | v0.2 w1 chunk 4 listings journals codes | 72 | 208k | $3.75 |
| documentalist | v0.2 wave 1 documentalist sync | 71 | 171k | $3.34 |
| spec-writer | v0.2 w1 plan revision after G5 | 62 | 166k | $3.27 |
- **CI on the merge** (run 48268384830, 940fe78): devcontainer, lint, test, web and generated all succeeded. This is the first run with the UI jobs (G9's wave-1 note).

## Wave 2 (started 2026-12-09)

Branch `v0.2-w2`, cut from `main` at 006ce1c (wave 1 merged and pushed,
its CI run green). Chunks 6, 7, 8, 9, 10. κ = 2.

- **G13 still open:** at 09:18 UTC Docker Hub has no
  `node:26.15.0-trixie-slim`; Node 26.14.0's accepted risk runs to
  2026-12-16.
- **G7 cleared (browsers), by the driver with the owner's permission:**
  `npm ci` in the wave worktree, then `npx playwright install chromium
  firefox` (user-local): Chromium rev 1255 (159.0.8154.6) and Firefox rev
  1572 (159.0), both launch headless on the host. `install-deps
  --dry-run` lists 23 "missing" packages, but they are installed
  (`dpkg`: `libfreetype6` amd64 and i386): a false positive, so no
  system package is needed. Playwright's install pruned the old 1234/1243
  and 1543 revisions from the cache.
- **Wave preflight (documentalist, 244fa17):** PROCEED for 6, 7, 8, 9,
  10; no revisions; the only STABLE atom in reach is
  `rule_new_game_waits_for_its_player` (chunk 10 reads it).
  W2-a recorded as seven DRAFT ARCHITECTURE atoms:
  `module_ui_api_client`, `module_ui_stream_reader`,
  `entity_ui_game_store`, `specification_ui_connection_reads`,
  `entity_ui_home_store`, `ui_app_routes`, `module_ui_words`. The E2E
  fixture's interface was not captured (tooling stays out of ATD).
- **Plan v10 (spec-writer, bc2e604, spec D185):** the six plan
  corrections:
  - the missing atoms and files on chunks 6, 7, 8 and 10;
  - `make generate` is no longer Go-only;
  - chunk 8's fixture interface is fixed in the plan, and the UI
    scenarios get their own root, `testdata/scenarios/ui/`;
  - design links cite the G6 freeze.

  G7 is marked done there, and the wave is in progress. D185 is logged
  as call B10 for G11.
- **Design corrections (ux-writer, c9cd0ad, ux D83–D85):**
  - `since` is now inclusive in `flows/connection`;
  - words for `shutting_down`; `view_forbidden`, `author_only` and
    `playtest_limit` take the unknown-code words (the UI never meets
    them);
  - Game Left's failed re-read;
  - a "Page not found" state for unmatched paths (`flows/home-to-game`).

  ux-critic returned DRIFT with one low finding (the Game Left clause).
  It was fixed in the same commit, with no second round.
- **For the owner's end review (G11):** the frozen design still marks
  items `(proposed)`. Chunks 6–10 build these:
  - the 5-second stall;
  - the duplicated-tab acceptance;
  - "Return to the game" (home's line and row);
  - briefing's Back `aria-disabled` while the game starts;
  - briefing with no skeleton when opened from home.
- **Chunk 7 merged** (630f07c; 7a fcf43db, 7b 82faac1): every Done when
  item met (glossary check on the real lexicon, 24 codes worded from
  the design including D84, tip and drawer by pointer and keyboard); 96
  web tests and lint pass; bundle 30.3 kB JS + 8.5 kB CSS gzip. It built
  Page not found (D85) itself. Left for the gate: the shell's CSP and
  axe checks (through chunk 10), real-browser keyboard checks of the tip
  and drawer. Design gap for ux-writer: "capital first letter" makes
  "vCPU" "VCPU"; open details the chunk settled: the drawer's "Terms
  list" label on a `role="group"`, no document title on Wrong address.
  Figures: 1 agent, 67 tool calls, 7.3M tokens in / 67k out, max context
  167k, $3.57.
- **Chunk 8 dispatched** after chunk 7.
- **Chunk 6 merged** (79b8ad6; 6a e4a0c1c, 6b 0634139; fix baae18e
  merged b0782fc, its money lint rule exempting chunk 7's `tokens.ts`):
  every Done when item met (six golden streams, cut-and-re-read equal,
  with mutation checks; generated types clean; ESLint forbids number
  parsing outside `format.ts`). 141 web tests pass on `v0.2-w2`.
  `make generate` now needs Node: CI's `generated` job gains setup-node
  (not yet run on CI). For the screen chunks (10, 11): the state
  document has no live status, so a watched stopped game's status is
  unknown until a frame or `speed` message; leaving must forget the
  lease before it leaves. `make golden` rewrote the whole-game set's
  outputs (wave 1's added fields only); the chunk restored them, to be
  re-recorded at the release gate.
  Figures: 1 agent, 95 tool calls, 14.1M tokens in / 96k out, max
  context 218k, $5.78.
- **Chunk 9 dispatched** after chunk 6.
- **Chunk 8 merged** (ca8fcf9; 56ebc41): `make e2e` green on Chromium
  and Firefox (12 passed, 6 Firefox copies of browser-free checks
  skipped, 20.7 s), nothing left behind; an injected inline style and an
  unlabelled button both fail it on both browsers; the four
  `testdata/scenarios/ui/` scenarios validate (expected warnings only).
  Done when item 3 partly: the empty root answers `[]`, and the browser
  check of home's "no scenarios" state moves to chunk 10's home spec.
  New CI `e2e` job (Chromium, `--with-deps`), not yet run on CI; no
  failed-run artifact upload (it would need a vetted action).
  Figures: 1 agent, 44 tool calls, 4.2M tokens in / 37k out, max
  context 130k, $2.10.
- **Chunk 10 dispatched** after chunk 8.
- **Chunk 9 merged** (390cf14; 9a 21a7f0a, 9b 2dc1f84): Done when 1
  and 3 met (no data never reads as 0, every component named; ShareBar
  `aria-hidden` per the design); item 2's gap met, a 25-minute gap kept
  at ≥ 1 px in a 14-day chart; M3 sanity-checked only under happy-dom
  (mount under 1 s), the real figure at the gate. It added `getHistory`
  to the client (no chunk owned it) and `decimalPosition` and
  `wholeNumber` to `format.ts`. Its unique hatch id per chart departs
  from the CSS comment's single `#hatch` (not a token change). Risk:
  the chart's geometry has not been seen in a real browser before wave
  3. Wave 3 binds `read`, `clock`, `start`, `stale` and `reconnecting`
  from the store.
  Figures: $F.
- **Chunk 10 built, not merged** (7cff850 on `v0.2-c10-home-briefing`,
  worktree kept; `merge-tree` clean against 2216560). Its owner stopped
  on a design deviation: screens/home's Delete Dialog "Still deletable
  check" reads `GET /v1/games/{id}`, whose `status` (running|ended)
  can't tell a waiting game from one being played; it built the check on
  the games listing (`confirmDelete` in `HomeView.vue`). Every Done
  when item passes, except that the drawers' E2E has no opener before
  chunk 11. 168 web tests pass, and `home.spec.ts` passes 12 tests on
  Chromium. Wrong address is reached in E2E by answering `/v1/` with
  `forbidden_origin`.
  Figures: 1 agents, 100 tool calls, 13.0M tokens in / 83k out, max context 226k, $5.26 at API prices.
- **Sent:** to ux-writer, the delete-check ruling (blocking the merge),
  plus the wave's other design points: the "Game X deleted." message
  lost with the last game; "vCPU" capitalised; Wrong address's title;
  chunk 9's per-chart hatch ids; and the choices chunks 9 and 10 made
  where the design was silent. To spec-writer, the drawers' E2E check
  moves from chunk 10 to chunk 11, and the deltas' `make golden`
  becomes the check mode `go test ./internal/save -run '^TestGolden$'`
  (`make golden` rewrites the whole-game set, which every chunk had to
  revert).
- **Plan v11** (spec-writer, 70f1ac6): the drawers' E2E check moves to
  chunk 11, and the golden replays run in check mode in chunks and wave
  gates (`make golden` only at the release gate).
- **Design rulings** (ux-writer, ac05d31 and 37bbd5b, ux D86–D91; ux-critic
  DRIFT then ALIGNED):
  - D86: the delete check reads the games listing, as chunk 10 built it.
  - D87: the last game's deletion message keeps the games section, with
    no table.
  - D88: the capital first letter is raised only when the second
    character is not upper case ("vCPU" stays).
  - D89: Wrong address's title is "Wrong address · arch_gm".
  - D90: per-chart hatch ids are accepted.
  - D91: chunks 9's and 10's silent-design choices are confirmed.
- **Chunk 10 merged** by the driver (f843538) after D86.
- **Follow-up** (D87 in `HomeView.vue`, D88 in chunk 7's capitalising
  helper, D89 in the Wrong address page) dispatched to a coding-executor
  on `v0.2-w2`, before the gate.
- **Follow-ups merged** (0aa7090, coding-executor): D87, D88 and D89, each
  with tests; 221 web tests pass, and `home.spec.ts` passes 13 tests on
  Chromium. Two small points the design leaves open, for wave 3's design
  pass:
  - with no games and no errors, home has no action that clears a kept
    deletion message;
  - how a kept deletion message and Refresh failed combine.

### Wave 2 gate (2026-12-09, armenelos, AMD Ryzen 5 PRO 8640HS, 12 threads)

- `make lint test` passes (Go, and web with 221 tests in 14 files).
- `make generate` leaves `git diff --exit-code` clean.
- The golden replays pass in check mode
  (`go test ./internal/save -run '^TestGolden$'`).
- `make check-lockfile`: 287 packages, the fixtures refused as required.
- `make e2e` (Chromium and Firefox): first run 35 passed, 6 skipped, 3
  failed, all on Firefox (`home.spec.ts` :180, :192 and :283, "Page
  crashed" in the axe scan).
  - Cause: a Firefox 159 segfault when Playwright's utility world and
    axe-core both read an element's `ariaLabelledByElements`; the app is
    not at fault.
  - Fix 27fd1d8, harness only: on Firefox, `expectAccessible` nulls the
    element-reference getters for the scan's length. The results are
    unchanged rule by rule.
  - Tracked as ISS-001 (5e4475f), to remove once Firefox is fixed.
  - Rerun: 38 passed, 6 skipped.
- **M1 = 52,132 bytes gzip** (4.97% of 1 MiB; wave 1 32,663, +19,469),
  the sum of `gzip -9 -c` over `internal/webui/dist`'s files, the method
  that reproduces wave 1's figure. HistoryChart is not placed on a
  screen yet, so it is probably not in the bundle.
- **M3:** a 14-day history (20,161 samples) drawn by `HistoryChart.vue`,
  median of 7 runs from mount to `d` set: Chromium 159.0.8154.6 36.0 ms,
  Firefox 159.0 42.0 ms (to the next frame: 41.8 ms and 50.0 ms). This
  used a temporary production-mode Vite harness, since deleted.
- Dependencies: none changed (chunk 6 and chunk 8 changed CI jobs only,
  with already-pinned actions), so no security-advisor post-change check.
- The documentalist's wave sync was dispatched after the tests.
- **Wave sync** (documentalist, ba23f81): no drift. No revisions were
  due. W2-a atoms:
  - to REVIEW: `module_ui_api_client`, `entity_ui_game_store`,
    `specification_ui_connection_reads` and `module_ui_words`;
  - still DRAFT: `entity_ui_home_store` and `module_ui_stream_reader`
    (they rest on `(proposed)` items for G11), and `ui_app_routes` (the
    game and result routes have no view before wave 3).

  Tags were added to seven UI files, placed inside the script block (in
  `.vue` files, `atd update` puts them above it, which breaks Prettier).
  D85's route and D91's refresh pause went into the atoms as settled
  design.
- **Numbering:** `doc-ids compare main v0.2-w2`: 0 collisions.

### Wave 2 report (2026-12-09)

- **Merged:** chunks 6, 7, 8, 9 and 10, plus the D87–D89 follow-ups and
  the gate fix. No chunk was moved. Chunk 10 waited about 5 minutes on
  ux D86.
- **Gate:** green after one fix: Firefox's crash in the axe scan, a
  harness workaround, ISS-001. M1 = 52,132 B gzip; M3 = 36 ms (Chromium)
  and 42 ms (Firefox).
- **Rulings during the wave:**
  - spec D185 (plan v10) and plan v11;
  - ux D83–D91.
- **For the owner, at G11:**
  - the `(proposed)` design items this wave built;
  - the four atoms at REVIEW, ready to go STABLE;
  - spec D185 (review call B10).
- **Open gates:**
  - G9: CI's first run of the new `e2e` job and of the `generated` job
    with Node, at this wave's push.
  - G10, G11 (owner).
  - G13: no `node:26.15.0` image at 09:18 UTC; the accepted risk runs to
    2026-12-16.
- **Branches left:** `v0.2-c6-api-client-store`, `v0.2-c7-app-shell`,
  `v0.2-c8-e2e-harness`, `v0.2-c9-data-components` and
  `v0.2-c10-home-briefing` (all merged), removed at the wave's merge.
- **Next:** wave 3 (chunks 11–14) in a fresh session. Chunk 11 takes the
  drawers' E2E check (plan v11). Wave 3's design pass takes the two open
  D87 points (in the follow-ups entry above).

#### v0.2 wave 2

- Time: 2026-12-09 10:18 → 2026-12-09 11:35 (1h16)
- Agents: 17 · tool calls: 810 · model turns: 788
- Tokens in: 82.8M (fresh 2k, cache write 1.9M, cache read 80.9M) · out: 611k
- Max context: 226k (coding-leader: v0.2 w2 chunk 10)
- Cost: $38.20 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)

#### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| coding-leader | 5 | 384 | 47.9M | 365k | $21.01 | 55% | 226k |
| documentalist | 2 | 100 | 9.9M | 67k | $4.79 | 13% | 162k |
| coding-executor | 2 | 128 | 8.5M | 62k | $3.80 | 10% | 118k |
| ux-writer | 2 | 81 | 6.3M | 39k | $3.00 | 8% | 100k |
| driver (top level) | 1 | 49 | 7.2M | 39k | $2.99 | 8% | 179k |
| ux-critic | 3 | 37 | 1.3M | 21k | $1.31 | 3% | 57k |
| spec-writer | 2 | 31 | 1.8M | 17k | $1.29 | 3% | 78k |

#### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 6 | 1 | 95 | 14.1M | 96k | $5.78 | 15% | 218k |
| 7 | 1 | 67 | 7.3M | 67k | $3.57 | 9% | 167k |
| 8 | 1 | 44 | 4.2M | 37k | $2.10 | 5% | 130k |
| 9 | 1 | 78 | 9.2M | 82k | $4.30 | 11% | 188k |
| 10 | 1 | 100 | 13.0M | 83k | $5.26 | 14% | 226k |
| outside chunks |  |  |  |  | $17.18 | 45% |  |

#### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 15 | 2% |  | 15k |
| doc-get | 13 | 2% |  | 33k |
| plan | 47 | 6% | 6 | 180k |
| spec | 17 | 2% |  | 53k |
| design | 101 | 12% | 6 | 322k |
| intent | 27 | 3% | 1 | 90k |
| other docs | 72 | 9% | 8 | 282k |
| source | 193 | 24% | 63 | 395k |
| checks | 148 | 18% |  | 121k |
| git | 62 | 8% |  | 139k |
| shell other | 82 | 10% | 4 | 163k |
| skills | 8 | 1% |  | 256 |
| other files | 8 | 1% | 1 | 119k |
| other tools | 17 | 2% |  | 2k |

#### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| coding-leader | v0.2 w2 chunk 10 | 100 | 226k | $5.26 |
| coding-leader | v0.2 w2 chunk 6 | 95 | 218k | $5.78 |
| coding-leader | v0.2 w2 chunk 9 | 78 | 188k | $4.30 |
| driver (top level) | driver session ab84ffce | 49 | 179k | $2.99 |
| coding-leader | v0.2 w2 chunk 7 | 67 | 167k | $3.57 |

- **Merged into `main`** at the owner's word (dadc592) and pushed. The
  owner removes the wave's worktrees and branches.
- **CI on the merge** (run 48284891302, dadc592): devcontainer, lint,
  test, web, generated and e2e all succeeded. This was the first run of
  the `e2e` job (Chromium, `--with-deps` on ubuntu-24.04) and of
  `generated` with Node (G9's wave-2 note).

## Wave 3 (started 2026-12-09)

Branch `v0.2-w3`, cut from `main` at f2f277a (wave 2 merged). Chunks 11,
12, 13, 14; chain 11 → 12, 13, 14 (W3-a). κ = 2. This run is under the
owner's delegation (owner away): the driver takes the recommended option
at each decision point, records it in `specs/decisions.md` as a delegated
call, and merges the wave itself once its gate passes. Wave 2's worktree
and merged branches removed.

- **Wave preflight (documentalist, c2e6d09):** PROCEED for 11, 12, 13,
  14; no conflicts; the four STABLE atoms in reach are only read. W3-a
  recorded as two DRAFT atoms: `ui_game_screen_regions` and
  `specification_game_screen_modes` (four modes; waiting, game left,
  unreachable and loading folded into watching or reconnecting, per the
  design's "Controls by Mode"). Promotion past DRAFT waits for the wave
  sync.
- **Plan v12 (spec-writer, df612d2):** the preflight's Atoms-line
  corrections on chunks 11–14; chunk 11 names its rail-tab stubs.
- **Design pass (ux-writer):** wave 2's two open home points (a kept
  deletion message with no games; with "Refresh failed") sent to
  ux-writer on `v0.2-w3`.
- **Design pass done (ux-writer, 8d41e73, ux D92–D93, delegated calls for
  G11; ux-critic ALIGNED at round 4):** with no game, a kept games message
  stays until home is left (no dismiss, no time-out); the kept message and
  Refresh failed share the games message's one line, each clearing by its
  own rule; a failed refresh with no game shows the section; hidden
  row-error words clear with their row; the unreachable row error clears
  when the server answers again.
- **Home follow-up merged (coding-executor, 10791a5, merge 595b6a2):** the
  four D92–D93 points in `HomeView.vue`, tests first; plus a found bug: on
  reconnection the listings' status watch re-took the page down on the
  games listing's stale failure (now reacts only to a fresh failure).
  Lint clean; 8/8 unit; `home.spec.ts` 17/17 on Chromium.
- **Chunk 11 merged** (coding-leader, 3d638d5 11a, 6e38156 11b, merge
  04fbe98): every Done when holds (speed.spec, lease-watch.spec with one
  `lease_expired` line, connection.spec, the top bar's fit at 1280×720
  both modes, the drawers with axe and CSP); 248 web tests. Deviations:
  - the store reads the games listing for the live status ("stopped" is
    in no state document): against `entity_ui_game_store`, accepted by
    the driver (delegated), for the wave sync to revise the atom;
  - the store re-reads the state on each firing alert (no speed message
    for a hold at x1), not in the design's Stream to Screen: to ux-writer;
  - the clock is 54.6 px against `--topbar-h` 52 px at 1920 px and over
    in the default display: to ux-writer (the fit test keeps 1280×720);
  - `no_such_lease` while another client plays falls back to watching;
    the held explanation shows the raw condition (its words are chunk
    15's); the move to the result at a live end is chunk 16's.
  - Figures: 2 agents, 282 tool calls, 57.5M tokens in / 300k out, max
    context 365k (over 300k: the two-half chunk ran in one owner with
    three E2E specs and a proxy harness), $27.20.
- **Chunks 12 and 13 dispatched** (κ = 2); 14 follows the first to merge.
- **Design corrections (ux-writer, 4479677, ux D94–D95, delegated, ux-critic
  ALIGNED round 2):** the top bar is taller at wide (`--topbar-h` 60 px,
  72 px in Projection) and the clock's "+n" is `.btn.clock-more`; the
  state re-read on every firing alert recorded as what v0.2 ships.
- **Clock fix merged (coding-executor, 8bb557d, merge 600fd6a):** "+n" on
  `clock-more`; the top bar's fit check back at 1920×1080, the clock inside
  `--topbar-h` in all six cases; `speed.spec.ts` 9/9 on Chromium.
- **Chunk 12 merged** (coding-leader, 2558e28, merge 1c13cd9): every Done
  when holds but M2, left for the gate (layout.test 13, notices.test 14,
  map.spec on Chromium with axe and CSP, and on Firefox once). Deviations:
  - a box's (and segment's) words, gauges and progress sit in an
    `aria-hidden` sibling of the `role=button` group, to pass axe's
    label-in-name with the design's names: to ux-writer to record;
  - a new test scenario `testdata/scenarios/ui/ui-crash/` (ui-quiet with
    a manual crash at 00:02) and the harness's listing at five: to
    spec-writer to note in the plan;
  - values filled from tokens and the specimen (arrow size, grid dots,
    map key padding).
  - Selection contract passed to chunk 13 (BoxTab reads
    `model.selectedBox`).
  - Figures: 2 agents, 287 tool calls, 51.7M tokens in / 239k out, max
    context 348k (over 300k: two E2E browsers, five components), $23.23.
- **Chunk 14 dispatched** (κ = 2, beside 13).
- **Plan v13 (spec-writer, f3582b1):** `ui-crash` written into chunks 8
  and 12.
- **Chunk 13 merged** (coding-leader, 791acc8 rebased on chunk 12, merge
  886b731): every Done when holds (parity.spec and act.spec, 20 passed on
  Chromium and Firefox; 289 web tests); the selection contract applied.
  Outside its Files line: `postAction`, the listing re-read on action
  notices, `dialog:modal { margin: auto }` (also fixes home's Delete
  dialog). Deviations:
  - the resize dialog's alert slot shows the raw condition: its words are
    chunk 15's `condition.ts` (carried into chunk 15's brief, with chunk
    11's held explanation);
  - a refusal whose control the re-read listing removed shows under the
    Actions head: to ux-writer (added to the map pass).
  - Figures: 2 agents, 189 tool calls, 31.0M tokens in / 150k out, max
    context 260k, $16.19.
- **Design corrections (ux-writer, c3d3c6c, ux D97–D98, delegated,
  ux-critic ALIGNED round 2):** the map's node words beside the button,
  as chunk 12 built; a refusal whose control left the listing shows under
  the Actions head, with a focus rule (focus to the words, back to the
  control if it returns). No ux D96 (number taken by a parallel
  reservation). BoxTab focus fix dispatched to a coding-executor.
- **Chunk 14 merged** (coding-leader, 1a80ee2, merge 7b86955): every Done
  when holds (panels.spec 4/4 on Chromium, comparing every amount to the
  server's; no "satisf" anywhere; the tabs' states in unit tests, 49/49).
  No deviation; markup choices where the design is open (panel heads
  `h2.panel-head`, the ledger's time as the notices strip's). Risk:
  `business.ts` duplicates a few lines of BoxTab's history and threshold
  code.
  - Figures: 2 agents, 139 tool calls, 16.7M tokens in / 98k out, max context 195k, $9.65 at API prices.
- **BoxTab fix merged (coding-executor, b470d91, merge f7c4105):** ux D98's
  focus rule; the live region announces the refusal once; 6 unit cases
  and one E2E case, act.spec 7/7 on Chromium.
- **Wave gate dispatched** (coding-executor, verification level: wave gate).

### Wave 3 gate (2026-12-09, armenelos, AMD Ryzen 5 PRO 8640HS, 12 threads)

From c9e8004 (coding-executor):
- `make lint test`: pass (Go 23 packages; web 302 tests in 20 files; a
  non-failing Vue warning, `<figcaption>` in a `<div>` in
  `HistoryChart.vue`, from wave 2).
- `make generate` clean; golden replays (check mode) 6/6; lockfile check
  pass (287 packages).
- `make e2e` (Chromium and Firefox): 109 passed, 7 failed at first;
  fixed, tests only: 4faa263 (`home.spec` counts five scenarios), af5c3ee
  (`home.spec`'s Back now checks the leave-on-Back rule chunk 11 built),
  9ae9461 (`speed.spec`'s flaky clock instant). Then 114 passed, 6
  skipped (Chromium-only harness tests), 2 failed: `map.spec.ts:77` on
  both browsers, a design conflict (focus after a segment opens the
  Customers tab: `customers-and-cash` says to the segment's `h3`, the
  game's map keys say focus stays on the map). Sent to ux-writer.
- **M1 = 95,950 B gzip** (JS 86,990, CSS 8,687, HTML 273), wave 2 52,132,
  +43,818; 9.15% of 1 MiB.
- **M2** (9fbb4b4, opt-in spec `web/tests/measure/`, Node 26.14.0,
  Playwright 1.65.2, headless 1440×900, `ui-quiet`): 5 minutes at
  x10,000, about 2.95M game s, achieved x10,005 (Chromium 159.0.8154.6)
  and x10,008 (Firefox 159.0); lag 27–1,034 game s, never growing (no
  frame backlog); one stream opened, none ended, no reconnecting banner;
  no long task ≥ 50 ms (Chromium); longest gap between frames 16.8 ms
  and 17.5 ms.
- **Gate fixes after the first run:** ux D99 (segment focus) and its code,
  3a042c6; the chart's `figcaption` as the figure's child, 3ab1c58, and
  ux D100 (748050c). Full `make e2e` re-run: 116 passed, 6 skipped
  (Chromium-only), 0 failed.
- **Wave sync (documentalist, 901a51e, then 0b4145a):** under the
  delegation, `entity_ui_game_store` revised (status from the games
  listing beside each state read, re-read on a firing alert);
  `ui_game_screen_regions` revised (the Customers request's activation,
  GameView's full role, `GameBanners.vue`) and DRAFT → REVIEW;
  `specification_ui_connection_reads` revised (the added re-reads);
  `specification_game_screen_modes` stays DRAFT until chunk 15. Tags on
  the M2 spec and `panels.test.ts`. Drift 1 (rail tabs deriving liveness
  themselves) fixed in code, b9bb86e (`screen.live`, `chartWaits`), and
  the store's rules unit-tested, 47bb0f3 (316 web tests; panels, act and
  connection specs on Chromium).
- **Delegated calls logged** (spec-writer, 024b3ec): spec D186 (the
  driver merges each wave), D187 (four modes), D188 (the store's reads),
  D189 (wave 3's design calls ux D92–D100); review register B11–B13 and
  X16; plan v14 aligns the deltas with D186. The sync's revisions are
  spec D190, written with wave 4's calls.
- **No dependency changed:** no security-advisor check.

### Wave 3 report (2026-12-09)

- **Merged:** chunks 11, 12, 13 and 14, with follow-ups (home ux D92–D93,
  the clock ux D94, BoxTab's refusal focus ux D98, the gate's fixes, the
  sync's liveness fix). No chunk moved.
- **Gate:** green after test-only fixes and the D99 conflict; M1 = 95,950
  B gzip (+43,818); M2 holds at x10,000 on both browsers.
- **Carried to wave 4** (its design pass and preflight):
  - the ledger's "Reconnecting…" hint now shows whenever the connection
    is not live (connecting, game left, ended), where the word is wrong:
    ux-writer;
  - an ended game's charts keep Try again enabled (they still read),
    which `specification_game_screen_modes`' "in every mode" does not
    say: documentalist;
  - chunk 15 fills the condition's words in chunk 11's held explanation
    and chunk 13's resize dialog alert slot (both show the raw condition).
- **For the owner, at G11:** D186–D190, X16 (ux D92–D100), the atoms at
  REVIEW.
- **Open gates:** G9, G10, G11, G13 (owner; out of this run's scope).
- **Numbering:** `doc-ids compare main v0.2-w3`: 0 collisions.
- **Cost:** 48 agents, 2,484 tool calls, 372.1M tokens in / 2.3M out, max
  context 367k, $230.70 at API prices (`agent-stats wave 3`, which counts
  every agent tagged wave 3 since the wave began). **These figures are not this wave's alone:** `agent-stats` also counts agents of other sessions on this machine that use the same project paths and task names (it lists a "v0.3 master spec" spec-writer and a second "chunk 11" builder that this driver never started), and it has no session filter. The chunk lines above carry the same mixing (each says 2 agents where this wave ran one owner). Read them as an upper bound.
- **Merged into `main` by the driver** (spec D186); worktrees and merged
  branches removed.

### v0.2 wave 3

- Time: 2026-12-09 12:37 → 2026-12-09 20:10 (7h32)
- Agents: 48 · tool calls: 2,484 · model turns: 2,317
- Tokens in: 372.1M (fresh 5k, cache write 8.6M, cache read 363.5M) · out: 2.3M
- Max context: 367k (driver (top level): driver session 5e544e01)
- Cost: $230.70 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Counted, but their brief names no wave: general-purpose: Build v0.3 UI; ux-critic: v0.2 built screens critique; ux-writer: v0.3 design set; documentalist: v0.3 spec ingestion; spec-writer: v0.3 master spec and plan
- Not counted: other top-level sessions active in the window, with no agent of this wave: f0d87e27

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| driver (top level) | 3 | 649 | 130.7M | 671k | $85.61 | 37% | 367k |
| general-purpose | 5 | 489 | 81.7M | 470k | $53.34 | 23% | 363k |
| coding-leader | 4 | 501 | 94.5M | 407k | $33.60 | 15% | 365k |
| ux-writer | 6 | 184 | 21.3M | 197k | $15.58 | 7% | 308k |
| ux-critic | 15 | 215 | 8.7M | 127k | $12.55 | 5% | 140k |
| spec-writer | 4 | 81 | 11.6M | 149k | $12.34 | 5% | 366k |
| documentalist | 5 | 130 | 9.4M | 127k | $10.30 | 4% | 208k |
| coding-executor | 6 | 235 | 14.2M | 117k | $7.38 | 3% | 105k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 11 | 2 | 282 | 57.5M | 300k | $27.20 | 12% | 365k |
| 12 | 2 | 287 | 51.7M | 239k | $23.23 | 10% | 348k |
| 13 | 2 | 189 | 31.0M | 150k | $16.19 | 7% | 260k |
| 14 | 2 | 139 | 16.7M | 98k | $9.65 | 4% | 195k |
| outside chunks |  |  |  |  | $154.43 | 67% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 55 | 2% |  | 51k |
| doc-get | 33 | 1% |  | 95k |
| plan | 93 | 4% | 20 | 447k |
| spec | 86 | 3% | 6 | 655k |
| design | 292 | 12% | 25 | 1.4M |
| intent | 54 | 2% | 6 | 179k |
| other docs | 137 | 6% | 22 | 548k |
| source | 800 | 32% | 223 | 2.2M |
| checks | 252 | 10% |  | 365k |
| git | 158 | 6% |  | 395k |
| shell other | 366 | 15% | 44 | 1.1M |
| skills | 27 | 1% |  | 846 |
| other files | 81 | 3% | 6 | 1.5M |
| other tools | 50 | 2% |  | 3k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| ! driver (top level) | driver session 5e544e01 | 335 | 367k | $41.46 |
| ! driver (top level) | driver session 715740b2 | 254 | 367k | $40.27 |
| ! spec-writer | v0.3 master spec and plan | 53 | 366k | $11.11 |
| ! coding-leader | v0.2 w3 chunk 11 | 175 | 365k | $12.57 |
| ! general-purpose | Build v0.2 chunk 11 | 107 | 363k | $14.63 |
(! = over 300k tokens of context)

## Wave 4 (started 2026-12-09)

Branch `v0.2-w4`, cut from `main` at d642130 (wave 3 merged by the
driver, spec D186). Chunks 15, 16, 17; 15 → 17 and 16 → 17 (W4-a). κ = 2.
Under the owner's delegation (owner away).

- **Wave preflight (documentalist, 7bd5e14):** PROCEED for 15 and 16;
  PROCEED-WITH-SIGNOFF-PENDING for 17 (two STABLE atoms change:
  `rule_whole_game_checks_by_hand` gains v0.2's UI step,
  `specification_game_image` the web stage); approved under the
  delegation as chunk 17's Revisions (spec D191). W4-a recorded as
  `specification_whole_game_ui_step` (DRAFT), with the hooks chunks 15
  and 16 keep stable. `specification_game_screen_modes` revised: an ended
  game's charts keep reading (spec D190). Findings: the image build is
  very likely broken at HEAD (the golang stage runs `make build`, which
  now needs Node), chunk 17 fixes it; first-server crashes twice.
- **Plan v15 and spec D190–D191 (spec-writer, c057536):** the
  preflight's Atoms and Files corrections on 15, 16, 17; chunk 15 also
  fills the condition's words in the held explanation and the resize
  dialog; review register B14–B15.
- **Design pass (ux-writer):** the ledger's hint outside reconnecting.
- **Chunks 15 and 16 dispatched** (κ = 2).
- **Atom per ux D101 (documentalist, b3d3128):** `specification_game_screen_modes`
  states D101's rule; it leads the code until the D101 follow-up (spec D192).
- **Chunk 16 merged** (coding-leader, 35d3030, merge 17b5b2b): both Done
  when hold (end.spec on Chromium: the live end gives way to the result,
  the table matches `archgm game result --json`, the final screen
  read-only, review from the list identical; 104 unit tests; lease-watch,
  connection and home 23 passed). No deviation; W4-a's hooks kept.
  Figures (upper bound, see wave 3's note): 2 agents, 153 tool calls, 17.2M tokens in / 95k out, max context 191k, $8.86 at API prices.
- **Chunk 15 merged** (coding-leader, 334b4de 15a, dbd32e1 15b, merge
  2184cfd): every Done when holds (condition.test 20, every form accepted
  by the real server; alerts.spec 5 on Chromium: set, fire at x1, held,
  strip, title count, acknowledge, delete, resolve; three attention cycles,
  none under reduced motion). D101 followed in the Alerts tab with a
  local helper. Short of the design: no "Not sent" on a lost Acknowledge
  in the strip and the held explanation; a "+n more firing" row can
  animate on coming into view. Both go to the D101 follow-up.
  Figures (upper bound): 2 agents, 243 tool calls, 45.6M tokens in / 221k out, max context 336k, $20.51 at API prices.
- **Chunk 17 dispatched**, and beside it the **D101 follow-up**
  (coding-executor: the shared Try-again rule in `gameScreen.ts`, the
  store's `reread` with no connection, the hints, and chunk 15's two gaps).
- **D101 follow-up merged** (coding-leader, 26fe2e2, 96a8932, 580dee5,
  merge 204da5e): `tryAgainWait` in `gameScreen.ts` is the one rule
  (Connecting… / Reconnecting…, else enabled); the store's `reread` reads
  with no connection in Game left and Ended; every part's hint is a
  visible `.field-hint`; "Not sent: the connection dropped. Try again." on
  a lost Acknowledge in the strip and the held explanation (`lostAck.ts`);
  no attention for "+n more firing" rows; `.vitest/` ignored. 384 web
  tests; six specs, 27 on Chromium. Left: the resize dialog's Acknowledge
  shows the generic unreachable words on a lost request (to the gate);
  the atom's "code lags" caveat (to the sync).
- **Chunk 17 merged** (coding-leader, 12b7034 17a, 55ab7d6 17b, merge
  8652581): the image builds again (a pinned `web` stage, `build-go`)
  and serves the UI with v0.1's command; `make image-check` passed with
  the UI step on Chromium and Firefox (5.7 min each), and again on
  Chromium after the D101 follow-up's merge. Image 17,575,166 B (v0.1
  16.9 MB; +355,376 B of UI in the binary). README's "Play in the
  browser"; CLAUDE.md's by-hand targets. `whole-game.yml` gains Node and
  the browsers (not run on CI: G9). Figures (upper bound): 1 agents, 76 tool calls, 8.8M tokens in / 43k out, max context 152k, $3.27 at API prices.

### Wave 4 gate (2026-12-09, armenelos, AMD Ryzen 5 PRO 8640HS, 12 threads)

From 2921d7a (coding-executor), after one fix: the resize dialog's lost
Acknowledge as the strip's (`useLostAck`), 2921d7a, unit and E2E.
- `make lint test`: pass (Go 23 packages; web 386 tests in 22 files).
- `make generate` clean; golden replays 6/6; lockfile check pass (287).
- `make e2e` (Chromium and Firefox, 11 spec files): 135 passed, 7 skipped
  (browser-independent tests run on Chromium only), 0 failed, none flaky;
  `whole-game.spec.ts` stays out of it.
- **M1 = 108,972 B gzip** (JS 100,002, CSS 8,699, HTML 271), wave 3
  95,950, +13,022; 10.4% of 1 MiB.
- No dependency changed (chunk 17 pins the existing Node image in the
  Dockerfile's new stage, G3's digest): no security-advisor check.
- **Delegated calls logged** (spec-writer, c8969e8): spec D192 (ux D101
  taken), D193 (chunk 15's gaps fixed in the wave; the UI step restarts
  at both firings); review register B16, X17.
- **Wave sync (documentalist, 0de52cc):** D191's two STABLE revisions
  applied (`rule_whole_game_checks_by_hand` gains the UI step;
  `specification_game_image` the web stage, `build-go`, 17.6 MB, the UI
  step in `image-check`), both stay STABLE pending the owner's
  ratification at G11; `specification_game_screen_modes`' caveat removed
  (the code follows D101); `specification_whole_game_ui_step` worded for
  the restart at both firings. Tags in `alertsTab.ts` and
  `tools/whole-game.sh`. Found: `tools/whole-game.sh:141` did not parse
  (an apostrophe in a parameter default), so `make whole-game` would stop
  at step 7: fixed by the driver, c412202 (`bash -n` passes). Left: the
  UI step drives more names than W4-a's hook list (the briefing link,
  Leave game, the Alerts tab, New rule, the Run until dialog's Run, the map's
  App server button), for the release gate's critique; atd does not scan
  the Dockerfile or `.sh` files (as in v0.1).

### Wave 4 report (2026-12-09)

- **Merged:** chunks 15, 16, 17, the D101 follow-up, the resize dialog's
  lost Acknowledge and the whole-game.sh fix. No chunk moved.
- **Gate:** green (135 E2E passed on both browsers, 386 web tests, Go
  suite, golden 6/6, lockfile); M1 = 108,972 B gzip (+13,022). The image
  check with the UI step passed on Chromium and Firefox (chunk 17).
- **For the owner, at G11:** spec D190–D193, review B14–B16 and X17, the
  two STABLE revisions under D191, and the atoms ready for STABLE.
- **Open gates:** G9, G10, G11, G13 (owner; outside this run).
- **Numbering:** checked before the merge.
- **Cost (upper bound, see wave 3's note):** 21 agents, 1,085 tool calls, 159.8M tokens in / 770k out, max context 347k, $73.94 at API prices.
- **Merged into `main` by the driver** (spec D186); then the release
  gate on `v0.2-rg`.

### v0.2 wave 4

- Time: 2026-12-09 13:52 → 2026-12-09 21:16 (7h24)
- Agents: 21 · tool calls: 1,085 · model turns: 1,035
- Tokens in: 159.8M (fresh 2k, cache write 2.8M, cache read 157.0M) · out: 770k
- Max context: 347k (driver (top level): driver session 715740b2)
- Cost: $73.94 at API list prices (checked 2026-11-12)
- Ends: at its last tagged agent (not merged yet)
- Counted, but their brief names no wave: general-purpose: Build v0.3 UI
- Not counted: other top-level sessions active in the window, with no agent of this wave: f0d87e27, 5e544e01

### By role
| role | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| general-purpose | 3 | 293 | 47.6M | 257k | $27.88 | 38% | 339k |
| coding-leader | 4 | 379 | 58.2M | 257k | $20.64 | 28% | 298k |
| driver (top level) | 2 | 167 | 38.2M | 108k | $15.53 | 21% | 347k |
| documentalist | 3 | 88 | 6.0M | 49k | $3.36 | 5% | 109k |
| ux-writer | 1 | 52 | 5.4M | 37k | $2.46 | 3% | 133k |
| ux-critic | 5 | 57 | 2.2M | 39k | $2.34 | 3% | 59k |
| spec-writer | 2 | 17 | 801k | 11k | $0.88 | 1% | 59k |
| coding-executor | 1 | 32 | 1.5M | 12k | $0.85 | 1% | 62k |

### By chunk
| chunk | agents | calls | tokens in | out | cost | share | max ctx |
|---|---:|---:|---:|---:|---:|---:|---:|
| 15 | 2 | 243 | 45.6M | 221k | $20.51 | 28% | 336k |
| 16 | 2 | 153 | 17.2M | 95k | $8.86 | 12% | 191k |
| 17 | 1 | 76 | 8.8M | 43k | $3.27 | 4% | 152k |
| outside chunks |  |  |  |  | $41.29 | 56% |  |

### By activity (tool calls)
| activity | calls | share | writes | results |
|---|---:|---:|---:|---:|
| dispatch | 42 | 4% |  | 42k |
| doc-get | 12 | 1% |  | 25k |
| plan | 37 | 3% | 19 | 119k |
| spec | 13 | 1% | 2 | 80k |
| design | 67 | 6% | 1 | 301k |
| intent | 30 | 3% | 4 | 103k |
| other docs | 101 | 9% | 12 | 351k |
| source | 398 | 37% | 110 | 1.3M |
| checks | 123 | 11% |  | 196k |
| git | 71 | 7% |  | 198k |
| shell other | 146 | 13% | 20 | 261k |
| skills | 10 | 1% |  | 314 |
| other files | 13 | 1% |  | 318k |
| other tools | 22 | 2% |  | 1k |

### Largest contexts
| agent | task | calls | max ctx | cost |
|---|---:|---:|---:|---:|
| ! driver (top level) | driver session 715740b2 | 81 | 347k | $9.39 |
| ! general-purpose | Build v0.3 UI | 93 | 339k | $10.67 |
| ! general-purpose | Build v0.2 chunk 15 | 119 | 336k | $12.10 |
| coding-leader | v0.2 w4 chunk 15 | 124 | 298k | $8.41 |
| driver (top level) | driver session eec4e9f0 | 86 | 247k | $6.14 |
(! = over 300k tokens of context)

## Release gate (started 2026-12-09)

Branch `v0.2-rg`, cut from `main` at dac4d2d (wave 4 merged). Under the
owner's delegation; out of scope and not done: G9, G10, G11, G13, H1, H2.

- **Item 8, the UI critique (ux-critic):** one critical (Projection mode
  below wide: the map and notices strip ran under the rail), one serious
  (Wrong address unreachable in a real browser), two moderate (Game not
  found drew a fake game; achieved x1/x2 flicker), four minor.
- **Fixes, round 1 (coding-leader, merge 22f185b):** the stage's column
  (eb6d678), the achieved-speed measurement in `internal/live/pacing.go`
  (13c4cba), the condition line's spacing and the briefing's refused-start
  line (11d2f06), the result table's heads (0105464).
- **Spec D194 (spec-writer, ecddf15):** the accepted origins follow the
  accepted hosts (`http://localhost:<port>` too); the UI's files served at
  any address on GET/HEAD outside `/v1/`. Reviewer OKAY. Atoms revised by
  documentalist (32590ab: STABLE `rule_host_and_origin_checked`,
  `api_http_server`, `req_browser_ui`), `contract_arch_gm` 0.1.1 → 0.1.2
  (a98ca02, PATCH: v0.1 already refused a multi-valued Origin).
- **Design (ux-writer):** ux D102 bare frame without a game, D103 soft
  wraps in briefings, D104 "last known" kept (9de9089); D105 `th.num` and
  the stage's column in `ui_common.css` (e6b7578).
- **Fixes, round 2 (coding-leader, merge 6c707ed):** D194 (a19e20f, Go
  tests and `addresses.spec.ts` against a real server), D102 (c239eaf),
  D103 (b84f96e).
- **Delegated calls logged (spec-writer, 60863d5):** spec D195 (ux
  D102–D105), D196 (achieved's artefact fixed; its lag of up to a second
  after a change a known limit), D197 (the contract's PATCH bump).
- **The automated release gate (coding-leader):** D105's code (ac84c81);
  the glossary's *firing* lists the three releases (1553797); a flaky axe
  scan in `map.spec` fixed (17bd12f); the whole-game golden set
  re-recorded, result and stream files only, no checkpoint changed, the
  stripped-fields check now also on that set (e1cd710); M3 and M4
  harnesses opt-in (1f9919d); release notes (e123037).
  - `make lint test` pass (Go 23 packages, web 396 tests); generate clean;
    golden short 6/6; lockfile pass; `make e2e` 155 passed, 7 skipped, 0
    failed on Chromium and Firefox; items 1, 2, 9 (dev container builds,
    check-env inside it), 12 pass; item 11 partly met (lexicon gaps, sent
    to spec-writer).
  - `make whole-game`: every step passed, the UI step to "Won" on
    Chromium (5.7 min) and Firefox (5.8 min); bench 177.8 ns/tick; image
    17 MB.
  - Figures (armenelos, Ryzen 5 PRO 8640HS; Chromium 159.0.8154.6, Firefox
    159.0; 2026-12-09 21:18–21:29 UTC): M1 109,267 B gzip (10.4% of 1 MiB);
    M2 no backlog, no drop, longest frame gap 16.8/17.5 ms; M3 median 34.6
    ms (Chromium), 50 ms (Firefox); M4 median 47.3 ms, 63 ms.
- **Next:** the lexicon (spec-writer) and the design frozen as built
  (ux-writer), the glossary synced, the documentalist's release sync, the
  archives, the merge into `main`.
- **Item 11 settled:** the lexicon's gaps (spec-writer, 730901d, spec
  D198: 18 terms, Run until's instant, one recurring expense, "More
  actions locked", "watch" as a verb, gaps); the UI's words and the
  glossary (coding-executor, 71a7710: 396 web tests; parity and alerts
  specs on both browsers).
- **Design frozen as built** (ux-writer, ab013ac, ux D106–D108, ux-critic
  ALIGNED round 3).
- **Release sync** (documentalist, efa831c): the gate's code matches the
  record; five delegated wording revisions (`req_browser_ui`,
  `module_webui`, `module_live_driver` STABLE, `ui_game_screen_regions`,
  `rule_ui_offers_exactly_the_listing`); three tags; 76 of 79 non-STABLE
  atoms ready for STABLE at G11 (with the contract's MINOR bump to
  0.2.0). The documentalist declined to force the one-word fix of STABLE
  `rule_unavailable_actions_absent` ("More actions locked") on the
  driver's word: it waits for the owner at G11.
- **Archives:** ux-writer 34cb959 (ux D1–D82, Q18; D83–D108 live for G11);
  spec-writer 30b960c (`specs/archive/v0.2-built/`: D168–D175, O11, O18,
  O19; D199) and 4bbe1d5 (plan v17: chunk 11's design reference made
  unambiguous; the READMEs' state).

### Release gate report (2026-12-09)

- **Automated items passed:** §14 items 1–9, 11, 12 (item 8 after the
  critique's fixes; item 11 after D198). `make whole-game` passed, its UI
  step included.
- **Not done, the owner's:** G9 (CI on GitHub: nothing pushed), G10 (item
  10, a first-time player), G11 (the owner's end review: spec D186–D199,
  review B11–B16, V19–V22, X16–X18; ux D83–D108; the STABLE promotions
  and the contract's MINOR bump; the `rule_unavailable_actions_absent`
  wording), G13 (Node 26.14.0's accepted risk, D183, to 2026-12-16), H1
  (projected), H2 (keyboard and screen reader by hand).
- **G11's atom promotions applied on the owner's sign-off, 2026-12-10**
  ("promote the atoms"; documentalist, branch `owner-atom-promotions`):
  76 of the 79 atoms promoted to STABLE (held: `rule_state_carries_scenario_text`,
  no test linked; `entity_ui_home_store` and `module_ui_stream_reader`,
  resting on `(proposed)` design items of G11's review); the
  `rule_unavailable_actions_absent` wording ("More actions locked") and
  the `rule_playtest_summary_from_saves` wording applied; the delegated
  STABLE revisions (D191's two, the release sync's) ratified as they
  stand; `contract_arch_gm` 0.1.3 (a PATCH, not the proposed 0.2.0:
  nothing breaks), the API additions in, the UI's behaviour out. The
  rest of G11, the review of the delegated calls and the `(proposed)`
  design items, is not done.
- **Merged into `main` by the driver** (spec D186): v0.2 is built and
  merged, not released until the owner's items close; no `v0.2` tag.
