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
