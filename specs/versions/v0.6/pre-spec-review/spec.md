# v0.6 pre-spec review: the product and spec part

2026-12-23, `main` at 4ee5aff7, engine 0.5.2. A review, not the spec: it
settles nothing and edits nothing else. Findings are S1 to S28.

## Summary

1. **The theme stands; the material is not ready to consolidate.** Its
   texts disagree on what v0.6 contains (S1).
2. **Part is already built:** hidden until monitored, player alert rules,
   the drop to x1, metrics that die with their box.
3. **Every scenario was won on free monitoring.** v0.6 must say what the
   paid part shows that the free part cannot (S2).
4. **Four assumed mechanics do not exist:** a monthly service the player
   starts and stops (S4), a figure appearing during a game (S3), a place for
   monitoring to run (S5), the company answering an estimate (S7).
5. **Logs meet a stable rule:** causes are explained after the game (S6).
6. **It is more than one version.** Move out logs, traces, forecasts and
   the capacity estimate (see "Scope").
7. **The owner has ten questions,** scope and free alerts first.

**How each claim was checked.** [run]: I ran engine 0.5.2 (`archgm author`
on `api-gateway`, `archgm bench`). [code]: read in the source. [record]: a
committed playtest or validation report. [doc]: documents only. [inferred]:
my reasoning.

## Findings that block the spec

**S1. The texts disagree on what v0.6 contains.** [doc]

| Item | Says it is in v0.6 | Silent |
|---|---|---|
| Golden signals, logs, traces, costs | `docs/roadmap.md:412-416` | `extension-points.md:26` has no logs or traces |
| Alert policies, timed silences | `extension-points.md:26`, `api.md:204`, `:248`, lexicon | the roadmap entry |
| Forecasts | `extension-points.md:26`, lexicon | the roadmap entry, `api.md` |
| Alerts on backups | `data-durability.md:612` | the roadmap, `extension-points.md` |
| Overview of every backup policy | `roadmap.md:427` (D482) | `extension-points.md:26` |
| Lane figures, `<box>.io` | O64, D420, D429 | the roadmap entry |
| Buying the hardware sensor | O52 ("likely") | the roadmap entry |
| Changing the map | `roadmap.md:524` (S8) | everything else |

**S2. What is free today leaves little to sell, and O6 is no longer an
open choice in practice.** Free on every box: `cpu`, `mem`, `disk`, 14 days
of history, 32 alert rules, "no data" alerts [code, run]. Making them paid
would contradict:
- three stable atoms: `rule_host_metrics_basic_sensor` ("free and not
  removable"), `rule_alert_actions_are_player_actions` ("always
  available"), `req_alert_rules` ("free basic host metrics") [doc];
- the contract's area 5, which holds the alert condition forms [doc];
- `launch-week`'s briefing, which says the metrics are free; all eight
  playtests open by setting free alert rules [record].

The free set does have a real gap, which is what v0.6 can sell. In
`coworking-space` the internet line failed while the player was on site:
both boxes still reported, CPU at 0, no alert fired, and a ticket alert
caught it about 35 minutes late (`playtest/report.md:25`) [record].

**S3. O45 must be answered in v0.6, not "with v0.8 at the latest"**
(`open-questions.md:62`). The list of figures is built once, from the
scenario (`internal/sim/observables.go`, `buildObservables`) [code]. A
sensor bought during a game adds figures. A sensor cancelled removes some,
and nothing says what happens to an alert rule watching one.

**S4. Nothing lets a player start, change or stop a monthly service.**
[code] The offer effect `add_expense` adds a line for good; no effect or
action ends one. The shop sells site hardware only. `resize` changes a box.
"Bought as catalogue entries with costs" (`extension-points.md:26`) names a
mechanic that does not exist. O51 (support contracts) needs the same one.

**S5. "Where monitoring runs matters" has no place to run.** The roadmap
(`:420`) says it can fail with the box. The basic metrics already teach
that [run, code]. Missing:
- whether a bought tool is a service from a provider, software on one of
  the player's boxes, or both;
- a box for it: none can be added during a game, and v0.7.1 keeps it so
  (`roadmap.md:523`);
- what a cloud outage does to it. The game has one implied cloud region,
  so `region_outage` takes every cloud box at once. Whether a provider's
  tool goes too is the AWS S3 2017 lesson the roadmap cites.

**S6. Logs and traces have no content, and logs meet a stable rule.**
`domain_what_the_player_learns.atom.md:21`: "a hidden cause is explained
after the game, never during it". A log's use is to show a cause during the
incident. The `crash` event also carries no cause to show, only how it
recovers (`internal/content/crash.go`) [code].

**S7. The capacity estimate does not depend on bought monitoring, and half
of it has no mechanism** (D305, `roadmap.md:422`).
- Free CPU is enough to estimate capacity: `big-deal`'s player did it from
  "56% of the app's 2 vCPUs" (`playtest/report.md:26`) [record].
- "The company proposes pushes on it" needs offers generated during play.
  Today the game master scripts each offer, and a conditional trigger
  fires at most once (`internal/content/timings.go`) [code]. v0.7 brings a
  library of generated offers.
- Undefined: customers of which segment, served how well, and what happens
  when the estimate changes.
- It would give the player a lever on growth, which rule OW3
  (`player-character.md:136`) grants only through an offer.

**S8. A sentence may put map editing in v0.6.** `roadmap.md:524`:
"altering the graph, alerts and sensors come with the monitoring version".
It dates from D548, when moving boxes came before v0.6. No v0.6 text
mentions altering the graph, and v0.8 claims architecture editing. I could
not tell from the record what the owner meant.

## Findings to correct before the spec

**S9. A loss the player is told about still wakes nobody, and the question
was never logged.** I set 14 alert rules on `api-gateway`; `data_lost` came
at 2027-01-13 14:50:19 and no alert fired in the next 12 hours [run]. `wait`
has no such reason either (`internal/live/wait.go`) [code]. The blind
playtest lost this way, 6 h 13 min late [record]. The question sits in
v0.5's wave log and the global review, with no O number.

**S10. A slow-tail figure would teach nothing with today's model.** The
research note asks for average and p99 (the time 99% of requests beat). The
flow treats response time as exponential around its mean
(`flow-model.md:98`), so p99 is always about 4.6 times the mean
[doc]. It carries no information of its own [inferred].

**S11. An alert rule cannot name a journey's figure.**
`bakeries.browse.rate>1` is refused `invalid_condition`: the form takes one
dot. A hidden two-part name is refused `unknown_observable` instead [run].
The form is published contract, so extending it is a deliberate addition.

**S12. The disk's busy share is not where the spec says.**
`topology-and-call-trees.md:474` and `:677` put it in the omniscient view.
The author's state document has no such field [run]; the flow computes it
and only the validator reads it (`internal/sim/result_reads.go:240`) [code].

**S13. "At a finer resolution"** (`visibility-and-availability.md:90`) does
not fit: samples, history and alert evaluation all work by the minute, and
at x10,000 a game minute lasts 6 ms.

**S14. 32 rules are too few for the larger maps.** A game may hold 64 boxes
(`internal/scenario/types.go:213`), and the advice is one "no data" rule per
box. The `api-gateway` playtest set 21 rules for six boxes [code, record].

**S15. The 3-2-1 view needs definitions.** The rule is three copies, two
kinds of media, one off site. Undefined: whether the live data counts as a
copy, what a "kind of media" is here, and whether cloud storage beside a
cloud database is "off site". With `data_lost`, one region outage destroys
both, so an all-cloud map could never pass on a strict reading.

**S16. Real price shapes need scaling.** At $15 to $18 per host a month
(research note, Datadog), `api-gateway`'s six boxes cost $90 to $108 to
watch against $200 of hosting: a real decision. Per GB, 22 customers would
produce only a dollar or two of logs a month, so that price teaches nothing
until traffic is far larger [inferred, rough].

**S17. The alert conditions are documented as v0.1 left them.**
`api.md:212-217` lists `cpu`, `mem`, customers and money; the engine also
accepts `disk`, tickets, mentions, a segment's MRR and the hardware figures
[code]. In the UI, `<box>.disk` falls under "other" and is not offered "has
no data", which the engine accepts (`web/src/condition.ts:119`, `:135`)
[code; the engine's side run].

**S18. The hardware sensor is described as paid and is free.** Its atom says
"a choice the business pays for"; `office-server` and `power-cut` grant it
with no charge, and a site has no price for it [code].

**S19. Nothing can check that monitoring is worth buying.** The validator's
idle player buys nothing, and the playtest asks only whether a game can be
won. A v0.6 scenario needs two lines of play: without the tool it hurts,
with it the benefit exceeds the price.

**S20. The tick-cost version comes after the version that adds tick cost.**
Request figures need new sums per box or lane every tick. The scenario at
every cap last measured 75.6 to 78.1 µs of its 100 µs budget [record];
`api-gateway` runs at 1.7 µs [run]. Fine for real scenarios, tight at the
caps: v0.6 needs its own budget line.

**S21. `extension-points.md:102-105` contradicts its own v0.8 row** (`:28`):
"version 1 through v1.0" against scenario format 2 (D501). Reported by the
global review on 2026-12-15 and still there.

## Minor findings

- **S22.** `roadmap.md:617`, "today traffic comes as a single line", is
  outdated: v0.5 draws one lane per traffic source.
- **S23.** `visibility-and-availability.md:74-85` describes one sensor on
  boxes; there are two, one granted by site. "The view code does not
  change" (`:90`) no longer holds.
- **S24.** The lexicon lacks: golden signals, log, trace, outside check
  (probe), percentile, error rate, host metrics, status page.
- **S25.** No v0.6 text traces to a persona goal. The natural ones are
  U1.G1 (see why a service fails) and U1.G2 (trade-offs).
- **S26.** `roadmap.md:48` still promises "replication is not a backup" at
  v0.5; replicas are v0.9's.
- **S27.** `docs/overview.md:53` says the game does not slow down without
  monitoring; free alert rules have changed that since v0.1 (D43).
- **S28.** `growth.md` §6 and `docs/adding-a-subsystem.md` use a log
  collector as their example. It is an illustration, not a decision.

## Verdict on each v0.6 statement

| Statement | Where | Verdict |
|---|---|---|
| Seeing costs money | roadmap `:51` | stands; needs S2 answered |
| Golden signals (delay, traffic, errors, fullness) | `:413` | stands; the flow computes them, hidden |
| Per-endpoint figures | `:414` | stands; an endpoint is a journey here |
| Logs and traces | `:414` | ambiguous (S6) |
| Cost per host and per GB | `:416` | ambiguous (S16); no log volume exists |
| Not monitored is not shown | `:417` | already built (v0.1; lanes in v0.5) |
| The player defines alert rules; x1 on firing | `:418` | already built (D43) |
| Monitoring on the same box fails with it | `:420` | built for basic metrics; open for bought tools (S5) |
| Capacity estimate | `:422`, D305 | ruling stands; its link to bought monitoring is outdated (S7) |
| Overview of backup policies | `:427`, D482 | stands; needs definitions (S15), not monitoring |
| AWS S3 2017, Facebook 2021 | `:431` | stands; the S3 case needs S5 |
| Metrics name what they watch by kind and id | `:433`, D407 | ambiguous: names hold an id, no kind |
| Monitoring is software that runs somewhere | `:436` | stands (S5) |
| O6, basic alerts free? | `open-questions.md:36` | open; one answer is now costly (S2) |
| O45, figures for parts installed in play | `:62` | open; its deadline is outdated (S3) |
| O52, buying the hardware sensor | `:80` | open; belongs in v0.6 |
| O64, which sensor shows what | `:122` | open; the core of the session |
| New sensors plug in, the view unchanged | `visibility…:87-91` | outdated (S3, S13, S23) |
| Policies, silences, forecasts | `extension-points.md:26` | stands, but absent from the roadmap (S1) |
| Error sums "already there" | same | stands for journeys [code]; no per-box sum of errors or delay |
| Bought as catalogue entries | same | outdated (S4) |
| Never show a figure without a sensor; no alert on hidden state | same | stands, enforced [run] |
| Alerting on backups | `data-durability.md:612` | stands; no figure to watch exists [run] |
| `<box>.io` is v0.6's | D429 | stands (S12) |
| Without monitoring a lane only exists | D420 | already built; lanes read "not monitored" [run] |
| v0.6.1 the tick cost, after v0.6 | `roadmap.md:440` | stands; see S20 |
| v0.7 follows v0.6 | `:447` on | stands; its offers may suit the estimate better |
| v0.7.1: graph, alerts, sensors in the monitoring version | `:524` | ambiguous (S8) |
| v0.7.2: no hard-coded kinds in the UI | `:530` on | stands; v0.6 needs part of it for new figures |
| v0.8: new figures for v0.6's sensors | `extension-points.md:28` | stands |
| D369, fixed list "in v0.4" | `decisions.md:1151` | stands as history; superseded once O45 is answered |

## Gaps: what a master spec needs and nothing says

1. **The lesson as a scenario:** what goes wrong, what the free view shows,
   what the paid view shows, what that saves. Two ready candidates: the
   line that fails while every box looks healthy, and the slow service with
   a calm CPU (a busy disk).
2. **The products:** names, what each shows, on what, at what price.
3. **Buying:** action or offer, delay before the first reading, whether
   history starts at purchase, billing date, cancelling, unpaid bills.
4. **What the game master controls:** which tools exist, their prices, what
   is owned at the start; defaults that leave old scenarios unchanged.
5. **The tool's own failure:** what "no data" means when the tool is down
   rather than the box, and whether the player can tell.
6. **Alerts on backups:** which figures (age of the last good copy, last
   run failed), and whether these are free, being the tool's own reports.
7. **Rules on figures that disappear** (S3).
8. **What stays hidden even when paid for:** satisfaction, `requires`,
   `weight`, whether an untested copy is usable. The leanings on record
   are "never by a sensor" for weight, "the briefing's" for `requires`.
9. **Validator and playtester:** a warning when a tool shows nothing new,
   the two lines of play (S19), the playtest's advice revised.
10. **The game master's catalogue:** new entries in a file already 133 KB.
11. **Retention:** 14 days for all, or longer when paid.

## Scope

**Not one version's worth.** Taken together, the texts hold about twelve
subjects. v0.5 grew the same way when "more boxes" joined it, and most of
its lessons reached no scenario.

| Cut | Contents |
|---|---|
| **Core** | request figures per box and per journey; `<box>.io`; an outside check; buying and cancelling; where the tool runs and how it fails; figures appearing and disappearing in play (O45); the hardware sensor for sale (O52); alerts on backups; two scenarios |
| **Small, separable, keep if the owner wants them** | the backup overview (D482); a told loss wakes the player (S9); "keep the speed" and silences |
| **Move out** | logs and traces (to v0.8, when a request crosses modules); forecasts; the capacity estimate (after v0.7, or with the board meeting); altering the map (v0.8) |

**The line:** everything above it changes what the player can see and needs
the same new mechanics. Everything below needs a mechanic of its own.
Moving the capacity estimate amends D305, so only the owner can do it.

## The global review's proposals

| Proposal | State |
|---|---|
| Alerts listing leaks hidden values (bug 1) | done (D549) [code] |
| Boolean parameter crash (bug 3) | done [code] |
| A panic stops the server (bug 4) | done (D557) [code] |
| Shop cannot order two part kinds (bug 2) | deferred to v0.7.2 (ISS-007, owner) |
| Basic authentication on the VPS | dormant until deployment reopens (ISS-004, owner) |
| Split durability and `sim.Game` | done; `Game` on a lease until v0.8 (D650) |
| Trim the flow's cost per tick | partly: queue and checks only (D651); the flow waits for v0.6.1 |
| Quality baseline moved | done (D553) |
| A told loss wakes the wait | **never ruled, not logged** (S9) |
| Two or three human players first | **pending;** no record of one (G10) |
| Triage of the backlog, v0.2 to v0.4 declared released | **pending** (`versions/README.md:9-11`) |
| A debrief after the game, in v0.6 | **never ruled;** still v1.0's |
| A "naive" playtest without the advice | **never ruled;** not in the playtest skill |
| Sensors per box, bought and installed | pending: the core of v0.6 |
| The server describes kinds and groups to the UI | pending; v0.7.2 covers kinds, v0.6 needs it for figures |
| Revision counters for the UI's store | pending; only `hardware_rev` exists |
| The map redraws whole while dots move | pending (`MapView.vue:748`) [code] |
| Two small v0.5 scenarios | not done; still eight scenarios |
| Validator warning: no box to test a copy on | not done [code] |
| Replication lesson moved to v0.9 | not done (S26) |
| Stale format paragraph | not done (S21) |
| Caps text (12 journeys against 6), v0.5 lessons atom | not done |
| Split `catalog.md` | not done |

## Agenda for the owner's session

In this order: each answer narrows the next. "Reversal" is the cost of
changing the answer once built.

**Q1. What is v0.6 for, and what leaves it?**
- a) The core only.
- b) The core plus the three small items.
- c) Everything the texts list.

*Recommended: b,* dropping "keep the speed" and silences first if it grows.
Also confirm S8: does v0.6 change the map? I recommend no.
Blocks everything. Reversal: low now, high once planned.

**Q2. Do today's metrics and alert rules stay free (O6)?**
- a) Yes, all of them; v0.6 sells only new figures.
- b) Free, with fewer rules unless you pay.
- c) They become paid.

*Recommended: a.* The others break stable rules and existing briefings, and
c makes fast play unsafe. The limit of 32 rules should then rise for large
maps (S14). Blocks Q3 and Q4. Reversal: high.

**Q3. What does each paid tool show (O64)?** Proposed as three products:
- *request metrics,* per box and per journey: how many requests, how many
  fail, how long they take (the trade's "golden signals", with the CPU);
- *disk metrics:* how busy a disk is, not only how full;
- *an outside check* (a "probe"): a test request from outside, which sees
  what customers see even when every box looks healthy.

Options: a) three separate products; b) one bundle; c) levels, each
including the last. *Recommended: a,* since choosing what to watch is the
lesson. Blocks scenarios and screens. Reversal: medium.

**Q4. How is a tool bought?**
- a) A subscription the player starts and stops at any time, per box and
  month, billed on the 1st.
- b) Only through offers the game master writes.
- c) Fixed by the scenario, never bought in play.

*Recommended: a,* with the game master setting which tools exist and their
prices. Per GB waits for logs. Blocks the money rules. Reversal: high.

**Q5. Where does a bought tool run?**
- a) Always at an outside provider: it survives the player's failures.
- b) On a box the player chooses: cheaper, but it uses that box's capacity
  and dies with it.
- c) Both, at different prices.

*Recommended: c, if a run on an existing box is enough;* otherwise a, with
b at v0.8 when software gets a placement. Also rule whether a cloud outage
takes the provider's tool down. Blocks the "fails with what it watches"
lesson. Reversal: high.

**Q6. May a paid tool show a cause during the game?** Today's rule says
causes are explained only afterwards.
- a) Keep the rule: tools show figures, never causes; logs move out.
- b) Allow it for logs, and amend the rule.

*Recommended: a.* Reversal: medium.

**Q7. Does the game explain itself afterwards, starting now?** A short
computed debrief: what happened, why, what each incident cost.
- a) Leave it at v1.0.
- b) A minimal one in v0.6.
- c) Its own point release.

*Recommended: c, soon.* It serves all eight scenarios and answers Q6's
frustration, but it is not monitoring. Reversal: low.

**Q8. The capacity estimate (your ruling D305): when?**
- a) In v0.6 as ruled.
- b) After v0.7, whose generated offers it can use.
- c) With the board meeting.

*Recommended: b.* Reversal: low if moved now, high if built early.

**Q9. Should a data loss you are told about wake you?**
- a) Yes: it drops the speed to x1 and ends the wait, as an offer does.
- b) Only through an alert rule the player sets.
- c) No, as today.

*Recommended: a* for told losses; silent ones stay silent, and backup
figures can carry alert rules. Can be built before v0.6. Reversal: low.

**Q10. Before building, do two or three people play?**
- a) Yes, on `first-server` and one later scenario.
- b) Not now.

*Recommended: a.* No person's play is on record, and v0.6 is about what a
player fails to see. Blocks nothing. Costs nothing to reverse.

**Defaults to confirm together, not to discuss:** one-minute readings and 14
days of history for all tools; a tool's history starts when it is bought; a
rule on a cancelled figure is kept and reads "no data"; `requires` and
`weight` never shown; the hardware sensor sold like the others and still
granted by scenarios that grant it; the backup overview free; existing
scenarios unchanged; averages only, no p99 (S10).

## Proposed corrections

None applied. The first group can be made now; the second follows the
session.

**Now**

| File and line | Correction |
|---|---|
| `docs/roadmap.md:48` | move "replication is not a backup" to v0.9 |
| `docs/roadmap.md:417-419` | mark both bullets as built in v0.1 |
| `docs/roadmap.md:617` | traffic shows as one lane per source since v0.5 |
| `specs/extension-points.md:102-105` | format 1 until v0.8, which brings format 2 (D501) |
| `specs/api.md:212-217` | the condition table as the engine accepts it, or a link to the generated player reference |
| `specs/visibility-and-availability.md:74-91` | two sensors, `disk`, signals; drop "finer resolution" and "the view code does not change" |
| `specs/topology-and-call-trees.md:474`, `:677` | the I/O busy share is the validator's only, or an engine fix |
| `specs/open-questions.md:62` | O45's deadline: v0.6 |
| `specs/open-questions.md` | a new question for S9 |

**After the session**

| File and line | Correction |
|---|---|
| `docs/roadmap.md:410-438`, `specs/extension-points.md:26` | one list of contents, the same in both |
| `docs/roadmap.md:523-525` | S8 as ruled |
| `specs/player-character.md:55-66`, `:112` | the estimate's version, if it moves |
| `docs/lexicon.md` | S24's terms; `observability` and `capacity estimate` as ruled |
| `specs/personas.md` §6, §7 | v0.6's tension and coverage |
| atoms, through `documentalist` | O6's answer, the hardware sensor's price, Q6's rule |

## Notes for the architect

- `boxes.Fleet` holds one sensor list for every box, and the disk figure
  borrows the first sensor's name (`observables.go:188-191`). Per-box,
  bought sensors change both.
- `BoxMinute` holds up time, CPU and memory only; the flow already computes
  admitted calls, response, I/O use and I/O wait.
- An observable's grant is fixed at build; the stream's opening message
  lists them once (S3).
- `sim.Game` can take no new field or method. The v0.5.2 wave log already
  flags `meterBox` for v0.6.
- The condition form takes one dot (S11); the caps budget is tight (S20).

## Notes for the ux-writer

- The backup overview needs a home outside the five rail tabs; its content
  waits on S15.
- `<box>.disk` is misfiled in the alert form (S17), and every new figure
  will be too unless the server describes it.
- `MapView.vue:483` and `:510` split a figure's name on the dot, so names
  in three parts break there.
- `ui_ux/strategy.md:611` already expects three gauges at most per box,
  silences and backup alerts in the Alerts tab.
- "No data" will have a third cause, the tool itself being down.
- New screens to expect: the tools for sale, their cost, cancelling.

## Not checked

- No playtest, browser session, full validation or test suite was run; UI
  claims come from the code.
- The cap scenario's cost is v0.5's record, not measured again.
- Market prices come from the project's research note, not looked up again.
- The log volume in S16 is a rough estimate.
- What the owner meant in S8.
