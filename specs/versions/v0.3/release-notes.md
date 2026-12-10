# arch_gm v0.3: release notes

v0.3 takes the game's customers and business in depth. A scenario now
holds several customer segments with their own hours, journeys, price
and patience, sharing one server and one database; customers remember
the worst hour and the repeated incident; business accounts decide only
at renewal; word of mouth and a reputation drive growth; support
tickets, social mentions and refunds arrive late; cash moves at billing
dates, invoice due dates and payroll; and the game master can schedule
offers and marketing pushes that the player accepts, declines or
weathers. The UI, the CLI and the API show all of it. Scenario format,
`api` and save format stay at version 1: everything v0.3 adds is an
addition, and v0.1's and v0.2's golden replays still hold (master spec
§5, spec V2).

Release gate run on 2026-12-10, on `v0.3-rg` cut from `main` at a9c08e6
after wave 6 merged, under the owner's delegation of this run (the owner
was unavailable). The owner's end review (G6), the specimen review (G7),
v0.2's owner items (G8), CI on GitHub (G9) and the projected check H2 are
still to come: see "Not done" below. G10's calibration record is the
driver's delegated reading, for the owner's review. The merge of
`v0.3-rg` into `main` is the driver's.

## How to play

As in v0.2 (Go 1.27.5 and Node 26.14.0 on the host, or the development
container; `make check-env` says what is missing):

```sh
make build                 # the UI, then bin/archgm with it inside
bin/archgm serve           # prints the address to open
```

The scenarios folder now holds four: `first-server` (v0.1's), and v0.3's
`two-time-zones` (a renewal decided by a night outage in another time
zone), `launch-week` (a marketing push that is a flash crowd) and
`big-deal` (an offer that nearly triples the MRR and can still bankrupt
the company). The game image (`docker build -t arch_gm .`) is run as in
v0.2 and ships the four.

## What v0.3 adds

- **Segments and journeys** (MS §6): up to 8 segments and 6 journeys
  each, on the one server and database; several call classes at a box,
  one FIFO queue at their mean service time (the traffic mix); journey
  model `journey_mix`.
- **The full customer model** (MS §7): satisfaction `peak_end` (a
  remembered worst episode and grievances past a patience), churn
  `remembered_hazard`, segment kind `contract` (accounts that decide at
  renewal by a logistic draw, with the account manager's outlook 30
  days ahead), acquisition `bass` (signed word of mouth and a hidden
  reputation), signals `delayed_signals` (support tickets, social
  mentions and spikes, refund requests, each delayed).
- **Offers, marketing pushes, timings** (MS §8): event kind
  `opportunity` (business and tech offers with terms, requirements, a
  deadline and effects: a segment, an account, an objective, an unlocked
  size or action, money, a push); an offer opening drops the speed to x1
  and wakes the wait; `marketing_push`, announced or not; `background`
  and `when` timings.
- **Cash at realistic times** (MS §9): a daily batch at 00:00 UTC;
  billing `anniversary` and `contract_invoice` (net terms, receivables);
  payroll on the last working day; the next 30 days' movements in the
  player view.
- **Objectives over a period** (MS §10): every kind `on` or `during`;
  new kinds `mrr_at_least`, `customers_lost_at_most`, `account_renews`.
- **The player view, API, CLI and stream** (MS §11) grown by addition:
  segments, accounts, offers, signals, receivables, `upcoming`, the
  result per segment and per account; new observables (a segment's MRR
  and tickets, `social`; omniscient: remembered satisfaction, worst,
  grievances, reputation); the alert rules on them.
- **The validator** (MS §12): felt or unnoticed judged on each segment's
  whole customer state, one accept run per offer, the report per
  segment, new teaching warnings, its runs in parallel.
- **The UI** (MS §14, the design set at `ui_ux/`): the Offers tab and its
  confirmations, several segments on the map, a contract segment's
  accounts with their outlook and the Lost part, the signals, the
  receivables and the next 30 days, objectives with their periods, the
  result per segment and per account, unlocked sizes and actions.
- **The game master and the playtester** (MS §13): the scenario
  catalogue and player reference regenerated with every v0.3 entry, the
  skills updated (the template, a v0.3 example, tuning notes by billing
  model, the playtester answering offers), and the three scenarios
  above, each playtested viable and won blind.
- **Tests:** six new short golden cases (12 in all), a v0.3 reference
  scenario (`testdata/scenarios/valid/v03-reference`) with its budget,
  the flow's single-class reduction to v0.1, an invalid fixture per new
  validator rule, three whole-game references (one per new scenario).
- **The engine reports 0.3.0** (spec D228): `archgm version`, and the
  `engine` field of new saves and validation reports.

## Measured figures

Machine: armenelos, AMD Ryzen 5 PRO 8640HS (12 threads, 11 GiB), Debian
13, Linux 6.12.117. Go 1.27.5 (linux/amd64, `GOAMD64=v1`), Node 26.14.0,
npm 12.2.3, Playwright 1.65.2 with its Chromium 159.0.8154.6 and
Firefox 159.0, headless at 1440×900. 2026-12-10, 09:47–10:05 UTC, the
machine idle (load average under 2; an outside job had loaded it to 10
just before, and the first M1/M2 run, taken then, was discarded).
Targets from master spec §15.3 and the build plan's measurements.

| What | Target | Figure |
|---|---|---|
| M1. `first-server`: a tick's mean, and the six-week idle run (`archgm bench`) | ≤ 2 µs (ceiling 10 µs); ≤ 10 s | 218.7 ns per tick, 0.793 s; `BenchmarkTick` 218.2 ns/op, 0 allocations |
| M2. `v03-reference`: a tick's mean, the eight-week idle run, its full validation | ≤ 5 µs (ceiling 20 µs); ≤ 30 s; ≤ 3 min | 1,241.5 ns per tick, 6.007 s; `BenchmarkTickV03Reference` 1,280 ns/op, 7 allocations (113 B); `archgm validate` 22.9 s wall, stages 1 to 7 passed |
| M3. The UI's size in the binary, compressed (the sum of `gzip -9 -c` over `internal/webui/dist`) | against v0.2's 1 MiB | 125,895 B (JS 116,442, CSS 9,182, HTML 271): 12.0% of 1 MiB; v0.2 released 109,267 B, wave 6's gate 125,840 B |
| M4. A live stream followed at x10,000 for 5 minutes on `v03-reference`, the game screen open | no backlog, the subscriber never dropped | **met.** Chromium 159.0.8154.6: about 2.95M game seconds in 301 s, achieved x10,000 at the end; lag 27–993 game s (about 0.1 s of real time), first minute's mean 567, last minute's 482: not growing; 1 stream opened, none ended, no reconnecting banner; no long task; longest gap between frames 16.8 ms. Firefox 159.0: about 2.96M game seconds; lag 55–1,031 game s, means 386 then 466; 1 stream, none ended, no banner; longest gap between frames 17.3 ms (no Long Tasks API). In both, the reference scenario's two offers dropped the speed to x1 (at 126 s and 185 s of the run) and the run raised it back at once, as a player would |

The three new scenarios' `archgm bench`, from `make whole-game` (09:27
UTC, load not controlled): `big-deal` 264.4 ns per tick, ten weeks in
1.553 s; `launch-week` 514.6 ns, six weeks in 1.867 s; `two-time-zones`
575.0 ns, 1.490 s (its idle run ends at the renewal, tick 2,592,001 of
3,024,000). Wave by wave, M1 on armenelos: 240 ns (wave 1), 547.9 then
233.4 after the fix (wave 2), 232.6, 224.9, 227.4, 233.3 (waves 3 to 6);
M2 1,315.6 ns (chunk 21), 1,291.9 ns (wave 6's gate); M3 from wave 5:
125,871 B, 125,840 B. M4 at wave 5 ran on `ui-accounts` as a stand-in
(the driver's call; the reference scenario came with chunk 21): x10,000
held, no backlog, one stream, longest frame gap 16.8 ms (Chromium) and
17.3 ms (Firefox).

Commands, from the repository after `make build`, the machine otherwise
idle:

```sh
make bench                                      # M1 and M2's ticks
bin/archgm validate testdata/scenarios/valid/v03-reference/scenario.yaml
bin/archgm serve --addr 127.0.0.1:18931 --data <tmp> --scenarios testdata/scenarios/valid &
cd web && ARCHGM_E2E_URL=http://127.0.0.1:18931 M2_SCENARIO=v03-reference \
  ARCHGM_BIN=../bin/archgm npx playwright test --config tests/measure/playwright.config.ts m2-stream
```

## The whole-game checks

`make whole-game`, the only whole-game run of the build (2026-12-10,
ending by 09:40 UTC), after `make golden` had re-recorded the whole-game
set: validate passed (4 scenarios; `first-server` with v0.1's two
warnings, `two-time-zones` and `launch-week` with
`runway_longer_than_game` each, explained in their briefs, `big-deal`
with none); replay `--verify` passed (9 saves: 4 reference solutions and
5 playtest games); the whole-game golden set passed (5 cases); fuzz
passed (2 targets, 1 minute each); bench passed (4 scenarios); the game
image built (19 MB; v0.2: 17 MB), served a game to the client,
restarted on its volume and kept it; its UI step played `first-server`
to "Won" on Chromium (5.7 min) and Firefox (5.8 min).

**The re-record** (owner-ruled for this gate): `make golden` rewrote
only `first-server`'s two whole-game cases' `result.json` and
`stream.ndjson`. Their saves (the checkpoints), the 12 short cases and
the three new `-solution` cases came out byte-identical. A leaf-by-leaf
comparison of every message showed no value changed or removed (the
same end, the same notices, 1,028 and 1,042 stream lines); added: the
result's `segments[].kind`, `won_acquisition`, `won_push`, `won_offer`,
`omniscient.reputation`, `omniscient.segments[].remembered`; each
frame's `practices.mrr`, `practices.tickets`, `social` and four
omniscient observables; `hello`'s observables 42 → 49, appended. The
set's check mode, with `gainsOnlyTheAddedFields` against v0.1's hashes,
passes; its allowed-field list already held v0.3's fields. These files
had failed in check mode since chunk 15 (wave 4), unseen because the
wave gates never run the whole-game set.

## H1, the keyboard-only pass

Driven by Playwright with the keyboard only after the first page load
(Tab, Shift+Tab, Enter, Space, Escape, the arrow keys, Home), on the UI
fixtures, Chromium and Firefox, both passing. The script is kept as an
opt-in check beside the measurements:
`web/tests/measure/h1-keyboard.spec.ts`.

| Screen or state | Fixture | Result | Reached by keyboard |
|---|---|---|---|
| The Offers tab and its confirmations | `ui-offers` | **pass** | the game started from the briefing's "Start the game"; the speed control (arrows, Enter) to x10,000; the offer's arrival dropping to x1; the notice's "Read the offer" (Tab), opening the Offers tab on the offer's title; Accept (Tab) opening the confirmation on "Keep deciding"; Escape closing it, focus back on Accept; "Keep deciding" by Enter, the same; the confirmation's Accept (one Shift+Tab: the design places it before "Keep deciding") by Space; the answered card's Details toggle focused, toggled by Enter and Space; the second offer declined the same way (Decline, Shift+Tab, Enter); the tab bar's Alerts and Offers by Home and the arrows |
| Accounts | `ui-accounts` | **pass** | the Customers tab by the tab bar's arrows; Acme & Co's "at risk" outlook shown; every tab stop of the panel in order (terms, each chart's range toolbar and plot, the accounts' terms, the cash terms); the map's contract segment by Home and ArrowDown, Enter opening the Customers tab |
| The next 30 days | `ui-accounts` | **pass** | "Show all 13 movements" reached by Tab; Enter shows all, Space shows fewer, focus staying on the button |
| A lost account, then the result | `ui-renewal` | **pass** | the Lost part during play ("Oakwood Partners, Lost Tue 2027-01-05 · for other reasons"); the panel's tab stops; the result after the end, every term and both links reached by Tab, the lost account listed with its cause |

Nothing was unreachable. Two things seen, both as designed: the
confirmation's Accept and Decline come before "Keep deciding" in tab
order, so they are one Shift+Tab from where focus lands (a forward Tab
leaves the card); a chart with no data yet shows its message in place of
the plot, so the plot is no tab stop until a sample comes. A person's
pass with a screen reader is not part of v0.3's H1.

## The definition of done (master spec §18)

Run on `v0.3-rg`, on armenelos, on 2026-12-10, after this gate's commits.

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Every mechanic of §6–10 built as specified; each new registry entry with its four parts | **met** | chunks 1 to 12 merged (wave log, waves 1 to 4); `go test ./...` 1,108 tests in 24 packages pass, among them `TestRegisterCompleteCatalogue` (every entry's name, parameters, implementation and documentation) and the catalogue's section tests; the generated catalogue (`.claude/skills/scenario-catalog/catalog.md`) lists every v0.3 kind and model |
| 2 | Scenario format 1, `api` 1, save format 1; the engine reports 0.3.0; generated files regenerated and committed | **met** | the four scenarios say `version: 1`; `internal/version` `APIVersion = "1"`; `internal/save` `Version = 1`; `bin/archgm version` prints "engine 0.3.0 / api 1" (962268e); `make generate` then `git diff --exit-code`: clean |
| 3 | v0.1's and v0.2's golden replays and whole-game saves replay to their committed checkpoints, unchanged; `first-server` validates with the same report | **met** | `TestGolden` 12/12 in check mode, checkpoints unchanged; `TestGoldenFilesGainOnlyTheAddedFields` passes against v0.1's hashes; the whole-game saves untouched but their `engine` field, `TestWholeGame` 5/5 with the same check on `first-server`'s two; `archgm replay --verify` on the 9 scenario saves; `first-server`'s `validation.json` rebuilt and diffed: identical |
| 4 | The new golden cases pass; the flow's single-class reduction test passes; every new validator rule has its invalid fixture | **met** | the six new cases (`anniversary-invoices`, `background-event`, `marketing-push`, `offers`, `renewals`, `segments-journeys`) in `TestGolden`; `TestSingleClassReducesToV01` (`internal/flow`); `TestInvalidFixtures` (94 fixtures, each refused with its expected finding). Its "every code is met" list lacked 14 of v0.3's codes (`account_not_in_term`, `limit_exceeded`, `offer_answers_not_available`, `refund_on_contract` and ten more), each of which has its fixture: added to the list at this gate (test code), so the check now covers all 67 codes |
| 5 | The validator implements §12; its runs may be parallel and its determinism stage still passes | **met** | `TestValidFixtureReports`, `TestInvalidReports`, `TestRunsInParallel` (`internal/validate`); `TestDeterminismRules`; `make whole-game`'s validate step (4 scenarios, stages 1 to 7); `v03-reference` validated in 22.9 s |
| 6 | The player view, listing, API, CLI, stream and alert rules carry §11's additions; an offer opening drops the speed to x1 and wakes the wait | **met** | the API and stream tests in `make test`; the schemas regenerated, clean; `TestOfferDropsTheSpeedAndWakesTheWait` and `TestAlertOnAnOffersTick` (`internal/live`); `TestGameActAnswersAnOffer` (`internal/cli`); the CLI follows `req_player_cli`'s one request per command (713d38c) |
| 7 | The UI implements the v0.3 design set; E2E parity covers offers; the axe scan has no serious or critical finding | **met, but the owner's specimen review** (G7, not done in this run) | `make e2e` on Chromium and Firefox, 169 passed, 7 skipped, 0 failed; `offers.spec.ts` checks the Offers tab offers exactly the listing's answers in each state; every E2E screen passes the axe scan; H1 above |
| 8 | The three new scenarios exist, pass the validator, are playtested viable; the catalogue and player reference carry every v0.3 entry; the skills updated | **met** | `scenarios/{two-time-zones,launch-week,big-deal}` with `validation.json` and `playtest/report.md`, each "viable", won blind in game 1; `make whole-game` validate and replay; chunk 22's tests (the player reference names every v0.3 action, observable and notice) in `make test`; `make generate` clean |
| 9 | The playtests say what outages and incidents cost in customers and cash; the owner's stand-in records whether the customer defaults look plausible | **met, as the driver's delegated reading** (for the owner's review) | "G10, the calibration record" below |
| 10 | The performance budget of §15.3 | **met** | "Measured figures" above: M1, M2, M4 |
| 11 | The lexicon holds every term v0.3 shows; the glossary matches | **met, as far as the tests and the waves' reviews go** | the glossary test (every glossary key a lexicon term, the marks agreeing) in `make test`; v0.3's terms in `docs/lexicon.md` (*self-serve*, *outlook*, *estimate*, *receivable*, *committed-use discount*, among others); wave 5's rewording of *recurring expense* and the money-timing terms (ux D140, ux D141). This gate did not reread every UI string against the lexicon, as v0.2's did |
| 12 | The declared intent covers v0.3's business rules | **met** | documentalist's ingestion of the master spec (25ad00c, 72 DRAFT atoms) and its refinement (2da5912); every wave's sync (wave log); STABLE revisions wait on v0.2's G11 (G8) |

`make lint test`, `make e2e`, `make check-lockfile`, and `make generate`
then `git diff --exit-code`, run once at the end of this gate (after
f5cf766): all pass. `make lint test`: ESLint, Prettier, `vue-tsc`,
gofmt, vet; Go 23 packages ok (1,108 tests), web 517 tests in 25 files.
`make e2e` on Chromium and Firefox: 169 passed, 7 skipped (the
browser-independent fixture tests, Chromium only), 0 failed, 2.8 min.
`make check-lockfile`: 287 packages, the refusal fixtures refused.
`make generate`: no difference.

## G10, the calibration record

**The wave driver's delegated reading, for the owner's review.**
Changing a default is a ruling; none is proposed here. Sources: chunk
23's playtest reports (`scenarios/<id>/playtest/report.md`), the
game master's briefs (`scenarios/<id>/brief.md`, their lines of play on
the author path) and the wave 6 entry of the wave log.

**What outages and incidents cost.**

| Scenario | Incident | Customers | Cash in the game |
|---|---|---|---|
| `two-time-zones` | a night crash of the app server in Europe, in Sydney's office hours (a contract segment) | none mid-term: a contract account does not leave during an outage. The renewal draw's probability falls with the outage's length: 0.938 healthy, 0.895 restarted within 2 minutes, 0.716 at 45 minutes, 0.646 at an hour (lost), 0.328 left alone (lost) | none: 7,755.00 EUR at the end in every line. A lost renewal costs next term's 16,800.00 of invoices, never issued inside the game, and MRR 4,750.00 → 3,350.00 |
| `launch-week` | a marketing push (a flash crowd) on a server sized for normal days | left on `vm-1`: 60 fewer customers than the good line (46 against 106), 36 prospects not won, 24 shops lost unhappy, 12 refunds; resized 35 min late: 14 fewer; 1 h 40 late: 32 fewer (the game lost) | left on `vm-1`: 1,646.53 GBP less, MRR 1,334.00 against 3,074.00; 35 min late: 376.74 less; 1 h 40 late: 753.72 less |
| `big-deal` | saturation from a big account's users when the server is not resized in time | half an hour saturated in the shops' busy hours: 6 shops lost unhappy; an hour: 13; never resized: 56 to 62 | each shop lost costs 49 USD a month from its next billing date; with the cash this tight, half an hour of saturation means bankruptcy on 1 May at −432.62, two days before the 18,000 net-60 invoice pays |

Remembered satisfaction makes saturation cost more than its hours
suggest: on a saturated server it falls from 0.99 to 0.31 within the
first hour and 0.07 by the afternoon (`launch-week`), and customers keep
leaving for days after the service is back. A resize's own minute of
downtime costs 15 bad-service customer-minutes and no customer.

**Whether the customer defaults look plausible.**

- **Self-serve losses: plausible.** Customers lost scale with how long
  the service is bad, and a whole working day saturated losing about
  half of a push's gains matches what the lesson needs to show. Nothing
  in the three playtests argues for changing v0.1's defaults (spec D216,
  V18) or v0.3's.
- **A contract outage is felt only through the renewal draw:** nothing
  in cash inside the game, no customer mid-term. That is the model as
  specified (MS §7.3) and what `two-time-zones` teaches; the cost shows
  only in the account's outcome and the next term's invoices. A
  scenario that wants a contract outage felt in cash has to end after
  the renewal's invoice would have been paid.
- **Word of mouth at the defaults is slow:** `bass` at its defaults
  brings 4 to 6 organic sign-ups in `launch-week`'s six weeks, in every
  line played. Plausible for a small business, but a scenario shorter
  than a quarter shows word of mouth mainly through the not-won
  prospects and the reputation (down to 0.8 after social spikes in the
  line sized back down), not through growth. Kept, with the note for
  game masters: a scenario about growth by reputation needs a longer
  game or a stronger imitation parameter, set in the scenario, not in
  the defaults.

The playtests are three blind games by one playtester, each won at the
first try; the costs above come from the game master's lines of play,
not from players. A first-time player (v0.2's G10, in G8) would test
the same figures from the other side.

## Not done

These items wait on the owner (or come after this run); none was done
here.

| Item | What it needs | Held by |
|---|---|---|
| G6, the owner's end review | the delegated calls: spec V1–V29 in [review.md](review.md), ux D110–D143, the plan's calls, the release gate's calls below, the atoms' STABLE promotions | owner |
| G7, the specimen review (§18 item 7's follow-up) | the owner reviews v0.3's component specimens (`ui_ux/specimens/`); a change becomes a correction | owner |
| G8, v0.2's owner items | v0.2's G9 (CI on GitHub), G10 (a first-time player), G11 (its end review, which holds the STABLE atoms' revisions: 24 at the plan's writing, more proposed at each wave sync), G13 (the Node patch), H1, H2 | owner |
| G9, CI on GitHub | the owner pushes `main`; CI then runs v0.3's merges | owner |
| H2, the projected check of v0.3's figures | the game screen projected, v0.3's new figures read from the back of a room | owner |
| The G11 proposals | each wave sync's STABLE BUSINESS proposals (waves 1 to 6 of the wave log), several on the Contract's surface and folded into `contract_arch_gm` PATCH 0.1.3, applied once v0.2's G11 has been held | owner, then documentalist |
| O22 | the v0.3 reference scenario's model set: it avoids `bass`, `remembered_hazard`, anniversary billing and offer `requirements` because every valid fixture seeds the scenario package's fuzz test against a stand-in registry that lacks them (D256) | spec-writer, v0.4 |
| O23 | which sizes the player view's catalogue lists: v0.3 reads it narrowly (D257), the broader reading lists only sizes some box can reach now | owner |
| ISS-001 | Firefox's page crashes when axe and Playwright both read ARIA element references; the E2E specs work around it ([issues/](../../../issues/)) | open, Medium |

The design set's freeze (ux-writer), the spec archive (spec-writer), the
intent release sync (documentalist) and the merge into `main` (the
driver) follow this gate.

## Known limits

Master spec §19's, and found while building:

- One server and one database; one queue per box, no priorities; a
  push's converts join the segment's satisfaction at once; one
  company-wide reputation; a renewal is one draw, with no negotiation
  and no late payer; signals with fixed delays and no noise; the
  upcoming payments are estimates for self-serve revenue and hosting;
  an offer opening drops the speed to x1 even when the player would let
  it lapse.
- A tech offer's commitment is in its words only: the engine has no
  term that keeps a committed size billed after a resize away from it
  (`big-deal`'s brief).
- The playtest records (`scenarios/<id>/playtest/*.save.json`) keep the
  engine that played them, 0.1.0: they are records, not references, and
  `archgm replay --verify` passes on each.
- `flow.Minute` (`internal/flow/integrals.go`) has had no caller in the
  simulation since chunk 4 (wave 2's leftover): kept, since it carries
  two atoms' links; its removal is a small change for v0.4 with the
  documentalist.
- v0.2's limits hold (no omniscient view in the UI, no UI on a playtest
  server, the lease as an identifier, x86-64 Linux only).

## Calls taken at this gate

Under the owner's delegation, for the driver to record:

- The playtest records under `scenarios/<id>/playtest/` keep `engine`
  0.1.0; item 1's list (short golden saves, whole-game saves, the
  validation reports) is followed to the letter.
- Two tests that spell the engine version (`archgm version`'s output,
  the scenario format refusal's words) follow it to 0.3.0.
- M4 reruns on `v03-reference` through a server started by hand on
  `testdata/scenarios/valid`: the opt-in `m2-stream.spec.ts` gains
  `M2_SCENARIO` and the fixtures' external-address mode (test code
  only).
- H1 run by a Playwright script driving only the keyboard, kept as an
  opt-in check (`web/tests/measure/h1-keyboard.spec.ts`).
- `flow.Minute` kept (above).
- `TestInvalidFixtures`' list of codes completed with v0.3's 14 missing
  ones (test code; every one already had its fixture).
- G10's reading above, no default changed.

## The release gate's commits

On `v0.3-rg`, after `main` at a9c08e6: the engine at 0.3.0 (962268e);
the whole-game set re-recorded for v0.3's fields (6bfbb85); M4 on the
reference scenario, the H1 script and the fixture list (f5cf766); these
notes.
