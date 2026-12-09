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
