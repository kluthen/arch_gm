# v0.5.1 — owner review register

Status: **closed** (2026-12-22, spec D660). The owner approved rows 1–12
(spec D563); rows 13 and 14 (spec D564–D567), added during the build,
were archived with no recorded review. Opened 2026-12-15 on branch
`v0.5.1-prep`. v0.5.1 was scoped
under the owner's delegation (no questions asked on the way). The
owner's own inputs: the direction for the point releases (spec D548),
ISS-006 folded into this release (spec D549), and the architecture
document v0.5.1 must issue for future build plans (spec D560). Every
other point
below was decided in the owner's stead, each logged in the decisions log
([archived](../../archive/v0.5.1/decisions-D548-D576.md)). Ranked by what the owner
should look at first: the cost of reversing it once built, then how
much it shapes the release.

**Reversal cost:** *low*: a paragraph or a parameter; *medium*: a
module reworked, tests regenerated; *high*: pervasive in the code.

| # | Call | Decision | Why | Where | Reversal cost |
|---|---|---|---|---|---|
| 1 | `sim.Game` split into seven subsystem types **inside** package `sim` (the boxes, the site hardware, durability, the market, the books, the flow plan, monitoring (named the watch until spec D569)), the game left as coordinator; by embedding then un-embedding, so the compiler lists each subsystem's ports. Not sub-packages: durability writes into the flow's input, and sub-packages would need exported fields on both sides and hand-added determinism rules. Effort per the advisor: about 2.5–4 weeks of focused work, well above the review's 3–5 days | spec D550 | principal-advisor's reading of the code | MS §7 | high once built |
| 2 | Only **closed** engine vocabularies become enums (queue entries, routes, restore modes and phases, outcomes, ledger entry kinds, notice kinds…). Registry names — part kinds, component kinds, site kinds — stay strings, resolved once to their entry. This reads "enums for object types" narrowly: a closed Go enum of hardware kinds is what v0.5.2 must avoid (a new kind = one object registered) | spec D554 | the v0.5.2 direction | MS §9 | medium |
| 3 | The coding rules adopted now, with limits chosen in your stead: Go function 200 lines, nesting 5, file 600 (800 a refactor candidate), **40 methods per type, 20 fields per struct**; the UI 200/5/600. Checked ones counted as total excess in the ratchet, so splitting always lowers them. **The section text goes into `CLAUDE.md`** (MS §12) once you approve it | spec D552 | the dev team's rule: a project without the section adopts it at its next version | MS §12; chunk 1 | low (numbers), medium (the checks) |
| 4 | The quality baseline, still v0.3's, **moved to v0.5.0's figures** at chunk 1 (the global review left this to you); wave gates then record improvements | spec D553 | without it the ratchet measures this release against v0.3 | MS §12; plan deltas | low |
| 5 | The tests' ~900 private-field reads **move mechanically** with their fields; none is rewritten through the public surface (an exception to the coding rules' test rule, for this release) | spec D551 | rewriting changes what is tested, and is the costliest part of a split | MS §7.4 | low now; the debt stays |
| 6 | UI scope: the copies, `durability.ts` and `BoxTab.vue` in; the map's `layout.ts` and `MapView.vue` left for v0.5.3 (moving boxes reshapes them); the map's 60-a-second re-render left for v0.5.4 (a cost fix); the store's hand-kept stale lists out (needs a spec call on revision counters) | spec D555 | keep the UI work where the next releases won't redo it | MS §2, §11 | low |
| 7 | Engine items left out: the v0.1/v0.4 byte-compatibility branches (dropping them moves golden bytes), money overflow as a validator finding (new behaviour), fuzz targets, invariant panics turned into errors | spec D555, D557 | each would break the byte-identical gate or add behaviour | MS §2, §6 | low |
| 8 | The gate gains guards: a snapshot/resume sweep over every golden case (the goldens never decode a mid-game state), a same-tick queue order test, `make check-reports` for the eight committed scenarios, `registry` and `scenario` under the determinism rules; the bench within **5 %** of `main`, best of three | spec D556 | the principal-advisor's first risk: a wrongly decoded section passes the goldens | MS §4 | low |
| 9 | Escalation: if durability needs more than ~15 ports or a cycle, it stays embedded for v0.5.1 (known debt, designed before v0.5.3) | spec D558 | the advisor's stop condition | MS §7.2; G4 | low |
| 10 | The plan: 23 chunks, six waves, κ = 2; the alerts fix first (so every later chunk checks against outputs that hold it); owners: seven senior-executor chunks (2, 10, 14, 16, 17, 20, 22), one coding-leader (19, durability's ports), the rest chunk-builders; chunk 23 (`live`/`cli` reach `sim`'s types through `session`) added beyond your list | spec D559 | | build plan | low |
| 11 | The panic fix (ISS-009) recovers at three boundaries; the engine's invariant checks stay panics | spec D557 | the issue's short-term fix | MS §6 | low |
| 14 | `save` may import the new `jsonschema` leaf (its "version and the standard library only" rule widened); `jsonschema` owns no domain type, `view` keeps its notice-kind struct and converts it once | spec D566, D567 | chunk 6's stop on an intent contradiction | plan chunks 6, 8 | low |
| 13 | A live game that panics is held as **failed without a new status or code**: out of the listing, every request on it the existing `500 internal_error`, `DELETE` still works; **a restart reloads its save as today** (the business rule on reloading unchanged; it may fail again, the server stays up). A visible `failed` status would change the API and the schemas, yours to rule; ask for it if you want players told | spec D564, D565 | wave 1's preflight: the gate forbids schema changes | MS §6; plan chunk 3 | low |
| 12 | The architecture document (your ruling, D560) is **written once, at the end, by chunk 22b** (a coding-leader), from the code as built; v0.5.1's chunks each name the section they land in but do not edit it, recording their ports in commits and the wave log instead; "keep it current as you go" starts with v0.5.2's plan. The old `architecture.md` (repository and tooling, still current) is **renamed `repository-and-build.md`**, not archived, links fixed. The release gate checks it statement by statement (M4), by someone other than its writer | spec D561 | a document half-old during a refactor that moves everything would mislead the very chunks reading it | MS §17; plan 22b, M4; specs/README.md | low |

Suggested, outside this repository (not done): the shared
`build-plan-authoring` skill and `build-plan-model.md` could carry
D560's rule for every project — "a plan starts from the project's
architecture document when it has one; each chunk carries an
`Architecture doc:` line; the document is a shared list; the release
gate checks it against the code" — and `chunk-cost plan` /
`doc-get lint plan` could resolve that line's sections. Today the rule
lives in `specs/README.md` only.

Points checked, not calls:

- ISS-008 is still present at 82aebd5 (`paramValue` has no Boolean
  case); an inventory claimed it fixed, the code says otherwise.
- No data preflight: the project has no data register.
- No new atoms expected; four architecture atoms get revisions where
  they list packages and files (build plan, Read first).
- The release gate re-records one thing in the goldens: the saves'
  `engine` field, 0.5.0 → 0.5.1, as v0.5's gate did.
