# v0.5.2 — Methodology review

Status: **closed, not applied here** (the owner, 2026-12-22, spec D659).
The dev team's shared method is being upgraded with these
recommendations, outside this repository.

A reviewer's audit of how v0.5.2 was run (2026-12-22, at the owner's
request: "learn from this version, see what could have been better
formulated so that execution goes more smoothly, with less back and
forth"). Read-only; the figures are the reviewer's, from the wave log,
the build plan's history (v4–v42), `specs/decisions.md` and
`agent-stats`. Not checked: agent transcripts, plan v1–v3, the v0.5.1
record.

**Fit: good at protecting behaviour, weak at projecting the end state.
Most of the late churn was knowable from the map.**

## The three highest-leverage changes

1. **Make the plan prove its end state with a count before approval.**
   [map.md](map.md) §3 already broke down `Game`'s 485 methods. About
   139 of them belonged to no subsystem: coordination 60, hardware
   hand-offs and joins 40, joins 11, notices 10, validator reads 10,
   encoding 7, result 1. That is against a limit of 40, and MS §10.4
   gave them no clear destination. Gap B, chunk 30 and G8 were visible
   on day one; `Game` ended at 58.
2. **Settle each package's outside surface in the design, and land its
   check before the first package.** Left undecided, this caused 8 of
   the 38 plan revisions.
3. **Batch the corrections, and form waves by cut.** Seven of the
   eleven waves held two planned chunks, and each paid for a full
   preflight, gate, review and sync.

## 1. Where the back and forth came from

There were 38 revisions (v5–v42). Each is given one primary cause; the
classification is the reviewer's.

| Root cause | Count | Revisions |
|---|---:|---|
| Structural or spec assumption contradicted by the code | 18 | v8, 11, 13, 16, 18, 19, 22, 24–26, 29, 32–34, 36, 37, 39, 41 |
| File or atom lists wrong | 9 | v10, 15, 17, 20, 23, 31, 35, 38, 40 |
| Acceptance criterion wrong | 5 | too strict: v5, 7, 9; too weak: v27, 28 |
| Owner scope or grant | 5 | v6, 14, 21, 30, 42 |
| Planned probe result | 1 | v12 |

- **API shape recurs most.** v19, 32, 33, 34, 36, 37, 39 and 41 all
  ask who may call a package's inner types, and how reads leave it.
  The market got a front-only API (D629); the site got the opposite
  (D631).
- **Wrong lists recur most regularly.** Preflight corrections came in
  8 of the 11 waves.
- **The weak "Done when" is already fixed.** Since the 2026-12-17
  change to the model and the skills, none of v29–v42 has that cause.
  Nothing more is needed there.
- **The estimate error is a missing rule in the method.** `Game` stood
  at 246, 245 and 244 after waves 8, 9 and 10. The results table
  showed the stall, but no target stood beside it. G6 was ruled
  without a projection, and a reviewer raised it only at wave 11.

Inserted chunks:

- **28:** an exception line said "removed by cut 3", but no chunk
  did it (D626).
- **29:** reshaping the market's API outgrew chunk 22 (D637).
- **30:** the joins had no home (D644).

**Rulings in the owner's stead:** the reviewer confirmed all of
D619–D641 and reversed none, so asking the owner about each one would
have bought nothing. One went too far: D621 reworded an acceptance item
the owner had approved (MS §4 item 9).

## 2. What was missing up front

| Event | The missing sentence or check | Where |
|---|---|---|
| Gap B (D644), G8 | "Every method group of a type being dissolved has a named destination; the residual is counted against the limit." | design §7.3, MS §10.4 |
| Gap A (D643) | Any ruling that changes how reads leave a package is rechecked against MS §10.3 ("embedded in `Game`"). D630 and D636 returned views from methods, which Go does not promote. | the architect's ruling step |
| D622 | A planted fault for the evasion "an owner's logic still on `Game`, in the owner's file": MS §13.2 tested only private-field access. Chunk 19's Changes also omitted chunk 18's new files. | MS §13.2, chunk 1 |
| D629, D636 | "Outside callers reach a package by its front only, or by named inner types", with a count of commands and reads per package. MS §9 names a front but not who may bypass it. | MS §9, chunk 21's capture |
| D612, D638 | The view check was scheduled for chunk 26, in the last wave, yet views were built from wave 4. D613 banned pointers there, and waves 9 and 10 both found violations. | MS §14.1 (cut 0) |
| D611 | How tests force state once a type moves. Design §13 counted the 66 cases without reading them, and the first move hit the problem. | a probe in cut 0 |

**The bench limit sits at its noise floor.** M0's own three
first-server runs spread from 343.9 to 359.5 ns (4.5 %), against a 5 %
limit. That caused re-measuring in waves 2, 7, 10 and 11, and a
mismatched binary in wave 7. The limit still caught real regressions
(11b, 16). First-server ends at +9.9 %, unresolved.

## 3. The driver's loop

Before chunk 26, wave 11 ran eight support dispatches costing about
$5.60. Chunk 26 itself cost $2.86.

- **Move into plan writing:** the end count, the API table, and the
  atoms for every chunk.
- **Merge:** run the preflight and an architect's look-ahead in
  parallel at the wave's start. Send one batch to a reviewer if
  rulings are needed, then make one plan revision (wave 11 made three,
  v38–v40).
- **Drop:** the spec-writer dispatches that only fixed atom and file
  lists (nine, about $5). Let `documentalist` commit those lines
  itself.
- **"To the architect before the next chunk" is worth keeping, but
  narrower.** Its five checks cost about $3.70, plus about $4.35 of
  plan revisions. The check of 22a stopped 22b from building a front
  of about 75 methods, and the check after 27 corrected chunk 30. The
  check of 21a only allowed what was built, and the check of 21b
  concerned the next wave. Trigger it only when the next chunk to
  start depends on the item; otherwise hold the item for the gate.

## 4. Cost

The total is about $270, of which about $130 (48 %) went outside the
chunks. Wave 11 is counted at its gate.

| Wave | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Outside chunks, $ | 15.1 | 9.0 | 7.8 | 12.2 | 9.8 | 10.6 | 10.0 | 12.4 | 12.1 | 12.8 | 18.1 |
| Share, % | 54 | 42 | 50 | 59 | 47 | 37 | 42 | 32 | 48 | 59 | 72 |

- **The share overstates the trend.** Late chunks went to cheaper
  builders: wave 11's three cost $7.16, against $18.07 for wave 6's
  two. In dollars, the cost outside chunks was flat at $10–13 from
  wave 4 to wave 10, then jumped.
- **Largest support costs:** the driver about $49, the spec-writer
  $32, the architect $30 (of which gate reviews $23). Preflights and
  syncs total only about $11, so they are not the target.
- **Ratio:** at its gate, wave 11 had 3 chunk owners to 16 other
  agents.
- **The plan tripled,** from 7,405 to 22,148 words; chunk 26 alone
  went from 186 to 1,543. Plan reading in wave 11 was 541k tokens,
  against 205k in wave 10.

## 5. What to keep

- **Goldens, reports and order tests:** no golden was re-recorded in
  eleven waves. It also means the re-record procedure (D597) and
  "write fresh" (D598) went unused, so keep them to a few lines.
- **The probe (chunk 6, $6):** it caught the transfer-order trap that
  no existing test would have. It did not cover the box-fill cost
  that stopped chunk 16.
- **Per-type ceilings and guards with planted faults:** these made
  drift visible.
- **The architect's gate review:** it found DRIFT in waves 1, 4, 7, 9
  and 10.
- **The split rule:** no agent passed 350k of context.
- **κ = 2, for disjoint chunks only:** parallel chunks spoiled the
  bench readings in waves 2 and 10, so judge the bench at the gate.
- **Batching rulings to a reviewer:** about $0.85 for two dispatches.

## 6. Recommendations, by expected saving

The savings are the reviewer's estimates. "Method" means the dev
team's shared files; "project" means this repository.

| # | Change | Target | Kind |
|---|---|---|---|
| 1 | **An end-state ledger:** each dissolved type's method groups, their destination and count, with the expected count after each cut. The gate compares actual to expected, and a miss goes to the architect. It would have avoided v39–v41's late redesign. | `structural-design` (phase 2, items 5 and 9); `architect.md` (plan review); the results table in `wave-execution` | method |
| 2 | **A surface table per package:** who may call what, commands and reads counted against the limits, and how tests force state. It targets the 8 API revisions. | `structural-design`; the spec template | method |
| 3 | **Waves by cut:** allow a chain of 3–5 chunks when one owner's files run through it, with a narrow architect check inside. About six waves instead of eleven, roughly $20–25 saved. The risk: drift found later, and a larger context for the driver. | `build-plan-model.md` (in-wave edges); `build-plan-authoring` | method |
| 4 | **One correction batch at each wave's start;** `documentalist` edits the Atoms and Revisions lines itself. A file changed only to follow a rename needs no listing, unless a parallel chunk shares it. | `wave-execution`; the model ("Roles", the chunk template) | method |
| 5 | **A guard lands before the first code it governs,** with a planted fault for the cheapest way to satisfy it wrongly. | `structural-design` item 9; `build-plan-authoring` | method |
| 6 | **A trace check at approval:** every "removed by cut N" line and every cut condition names its chunk. | `build-plan-authoring` step 9 | method |
| 7 | **Shrink merged chunks** to Status, Record and Done when; git keeps the rest. | the model ("What a plan holds") | method |
| 8 | **Measure the bench's noise first,** set the limit well above it, and script the interleaved comparison with its revision checks. | `Makefile`, `docs/quality.md` | project |
| 9 | **Delegated rulings may not touch acceptance items.** Also say whether an internal package's API is the owner's call: `architect.md` reserves public interfaces and state ownership to the owner, yet D628–D631 and D636 ran with "no owner gate". | `architect.md`, `wave-execution` | method |
