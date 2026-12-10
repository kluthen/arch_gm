# v0.3 — owner review register

Status: for the owner (G6), opened 2026-12-09 during the delegated
preparation of v0.3, complete through the release gate (2026-12-10:
B3). Stays live until you have reviewed it.

You delegated v0.3's preparation and build ("Build v0.3, 'Customers and
business, in depth' … under my delegation as for v0.2: default every
open question, log it"), while unavailable for the whole run. This page
lists every call made in your stead, ranked by how much it matters and
how costly it is to undo once code exists.

**How to answer.** For each item: *agree*, *change to …*, or *discuss*.
Each item names its decision (`spec D#` in
[../../decisions.md](../../decisions.md)) and where the
[master spec](master-spec.md) (MS) states it.

**Reversal cost** — *low*: a parameter or a paragraph; *medium*: a
module or a screen reworked, tests regenerated; *high*: pervasive in
the code, expensive after the first build waves.

## 1. Spec calls, ranked

| # | Call | Rejected | Reversal | Ref |
|---|---|---|---|---|
| V2 | **Everything v0.3 adds is an addition:** scenario format 1, `api` 1, saves 1; v0.1's models untouched; v0.1's and v0.2's golden replays keep their checkpoints (v0.3's state encoded only when present; the flow reduces bit for bit); engine version 0.3.0. Regenerating them is a ruling if a chunk finds it impossible | a format 2; regenerating the golden replays | high | spec D201, MS §5 |
| V3 | **Several segments (≤ 8) and journeys (≤ 6 each) on one server and one database;** journey model `journey_mix`, each journey weighted by how much it matters | more boxes (v0.7) | high | spec D202, MS §6.1–6.2 |
| V4 | **The traffic mix: one FIFO queue per box at its calls' mean service time;** the read/write ratio written as journeys | per-class priority queues; a `writes` share on steps | medium | spec D202, MS §6.3 |
| V10 | **Offers** (the roadmap's opportunities): an event kind; `accept_offer` / `decline_offer` while open; lapse at the deadline; typed effects from a new registry (cash, expense, activate a segment, add an account, add an objective, unlock actions or sizes, start a push); requirements are words, checked only by attached objectives | preconditions to accept | medium | spec D208, MS §8.1 |
| V7 | **Contract segments:** accounts (one customer, many users, a yearly value, a term) decide only at renewal: logistic probability of the term's mean and ending remembered satisfaction against one draw from the account's own stream; an outlook notice 30 days ahead | a deterministic threshold; per-account satisfaction | medium | spec D205, MS §7.3 |
| V14 | **Cash at realistic times:** a daily batch at 00:00 UTC; anniversary billing (monthly or yearly), customers grouped by billing day; contract invoices at net N; payroll on the last working day; refunds; receivables and the next 30 days in view; **hosting stays on the 1st** | hosting on day 3 (waits for v0.9's rate cards) | medium | spec D212, MS §9 |
| V5 | **Satisfaction `peak_end`:** v0.1's stock plus a fading worst episode and grievances past a patience, giving a remembered satisfaction. Defaults (worst weight 0.3, worst half-life 7 d, patience 2, grievance half-life 30 d, penalty 0.1) from a minute-level script: one outage costs about as in v0.1, eight 3-minute incidents on consecutive days now cost 4 customers of 10 | the research's weight 0.5 and 30-day memory (double an outage's cost) | low | spec D203, MS §7.1 |
| V9 | **Signals without monitoring** (tickets, social mentions, refund requests) with fixed delays (30 min, 5 min, 3 days), as business observables alert rules may watch, notices coalesced (tickets hourly, spikes 6-hourly); off by default for `self_serve` so v0.1's scenarios are unchanged | random delays and noise; signals as notices only | low | spec D207, MS §7.5 |
| V21 | **An offer opening drops the speed to x1,** once, without holding; the wait returns with reason `offer`. A 3-day deadline is 26 real seconds at x10,000 | an alertable count of open offers; holding x1 until answered | low | spec D219, MS §8.1 |
| V11 | **Marketing pushes:** prospects arrive evenly over the push, their trial visits load the service (a flash crowd), and each minute's arrivals convert by the Apdex they meet; converts join the segment's stock | newcomer cohorts with their own satisfaction; a churned-customer pool (kept open as O21) | low | spec D209, MS §8.2 |
| V8 | **Acquisition `bass`:** innovation and imitation, signed word of mouth (prospects lost count as customers not won), a hidden company reputation damaged by social spikes, recovering over 30 days | a sales pipeline stock (offers stand in) | low | spec D206, MS §7.4 |
| V12 | **Timings:** `background` (a Poisson process drawn at load on its own stream) and `when` (once, on any omniscient observable's condition held for a while; a warning, not a finding, if it never fires in the idle run) | conditions on the player view only | low | spec D210, MS §8.3 |
| V13 | **Objectives:** every kind takes `on` or `during`; new kinds `mrr_at_least`, `customers_lost_at_most`, `account_renews` | — | low | spec D211, MS §10 |
| V15 | **Validator:** felt or unnoticed judged on each segment's whole customer state; one accept run per offer; new teaching warnings (a felt event with no signal, an account not renewing in a healthy service, a push converting nobody…); runs in parallel | — | low | spec D213, MS §12 |
| V6 | **Churn `remembered_hazard`:** v0.1's linear form on remembered satisfaction | the research's exponential hazard | low | spec D204, MS §7.2 |
| V16 | **Performance budget:** `first-server` keeps v0.1's; a v0.3 reference scenario ticks in ≤ 5 µs and validates in ≤ 3 minutes | — | low | spec D214, MS §15.3 |
| V17 | **Three new scenarios** from the game master's briefs: two time zones and a renewal; launch week (push, traffic mix); the big deal (offer, cash timing) | — | low | spec D215, MS §13 |
| V1 | **Scope:** the roadmap's whole v0.3 section; deferred: free-to-paid conversion, a sales pipeline, NPS, recovery actions, cohorts, late payers, hosting on day 3, batch journeys. **v0.3 does not wait for v0.2's open items** (G9, G10, G11, G13, H1, H2); a G11 reversal becomes a ruling then | waiting for them | low | spec D200, MS §2 |
| V18 | **O5 closed:** v0.1's customer defaults stay; v0.3's playtests report what outages cost, checked at its release gate. The one playtest so far gave no evidence against them | recalibrating now (no evidence; breaks v0.1's golden replays) | low | spec D216, MS §18 item 9 |
| V19 | **Personas unchanged,** one tension added (a renewal decided by a draw); **v0.2's access model stands** (no new kind of user or permission; answering an offer is a player action) | a new access model | low | spec D217, personas §6, MS §3, §16 |
| V22 | **Contract invoices when the term is not whole periods:** the term's total is `contract_value · term_months / 12`, cut into `ceil(term / period)` invoices, the last taking the remainder. **Refunds self-serve only;** an annual plan's refund is a twelfth of its price. (On the master spec's review) | requiring terms in whole invoicing periods | low | spec D220, MS §7.5, §9.3 |
| V23 | **State encoding:** the next billing keeps meaning the next 1st; the daily batch, availability and every v0.3 state encoded only when the scenario has them; billing-day groups as fixed arrays. (On the review) | — | low | spec D221, MS §5, §9.2 |
| V24 | **A lost renewal counts as *unhappy* when the term went below the threshold, else *other reasons*;** each account shows its latest outlook; push visitors load the service but do not count as customers' experience; background offer ids `<id>:<n>`; the roadmap's "constraint" is an attached objective. (On the review) | always *unhappy*; a validator rule against id collisions | low | spec D222, MS §2, §6.4, §7.3, §7.6, §8.1 |
| V25 | **Day boundaries:** what falls due at the start instant was settled before the game; renewals and their invoices come before the day's batch; an invoice is paid at the first batch at or after its terms. (On the review) | — | low | spec D223, MS §9.1, §9.3 |
| V26 | **Seven points the declared-intent ingestion found vague:** v0.1's `linear_hazard` and `steady_rate` keep reading the stock, not the remembered satisfaction (a warning when a `peak_end` segment uses them); yearly billing dates of customers present at start; the 1st's billing keeps v0.1's order with every first-of-month expense; the social baseline is company-wide; a lost-customers objective counts inside its period, a renewal objective takes no period; a term's mean over minutes someone used the service; an offer adds an account only to a segment already active | v0.1's models reading the remembered satisfaction | low | spec D224, MS §7.1, §7.3, §7.5, §8.1, §9.1, §9.2, §10 |
| V27 | **The fields the v0.3 UI reads** (from the design's questions): the scenarios listing names segments and accounts; segments carry their counters and price fields; each offer effect carries the server's sentence; receivables total and the next 30 days' rows (signed, labelled, estimates marked); objectives carry their mode explicitly; every new notice's fields; an alert outranks an offer on the same tick; the result names accounts. Lexicon: *self-serve*, *outlook*, *estimate*; *customer*, *customers won*, *customers not won*, *result* brought to v0.3. Your specimen review follows the build (ux D124) | the UI deriving any figure or wording | low | spec D225, MS §11.1, §18 item 7 |
| V20 | **The UI's v0.3 additions,** designed by ux-writer before any build chunk, through the same rule-free client | — | low | spec D218, MS §14 |

| V28 | **Three points from the ingestion refinement:** customers not won shown only in the result, as v0.1 (showing them during play is an option for v0.2's G11 review of STABLE intent); `survive` refuses `on` and `during`; alert rules may watch each segment's MRR | not won in the in-play state (reverses a STABLE owner intent) | low | spec D230, MS §10, §11.1 |
| V29 | **Lost contract accounts stay listed in the state to the end** (status `lost`, instant, cause), so every label the UI shows comes from the server; *acquisition* in the lexicon means organic arrival only | the account's label copied into receivables and objectives | low | spec D233, MS §11.1 item 2 |
| V30 | **A yearly plan's customers present at `start` bill first within the year after it** (spread by days, none billed at once); **the billing notice keeps v0.1's names** (`charges` for hosting) and adds `invoice_payments` only with day-level cash | billing the last twelfth at once (a bug of the month spread); renaming `charges` to `hosting` | low | spec D234, MS §9.2, §11.1 item 6 |
| V31 | **The customer minute runs segment by segment** (a spike in one segment reaches the next one's acquisition the same minute); an unreached database reads idle; per-journey observables mean what v0.1's `journey.*` mean | reputation read once at the minute's start | low | spec D235, MS §6.1, §7, §11 |
| V32 | **Chunk 4's choices confirmed:** the findings for limits and an all-inactive game; a shared box's figures summed or calls-weighted; v0.1's single apdex and response figures null beyond one segment with one journey; per-journey figures for `journey_mix` journeys only; a free-text parameter type | giving a `request_response` segment per-journey figures in a multi-segment game | low | spec D236, MS §6.2, §12, §15.2 |
| V33 | **Chunk 5's choices confirmed:** a conditional's trigger checked when the game is built; the background limit counts occurrences drawn; a conditional that never fires is named by a warning, not listed among firings | listing unfired conditionals with no tick | low | spec D237, MS §8.3 |
| V34 | **Wave 3's preflight rulings:** an unresolved objective never costs the win; a result account is pending once its renewal was announced; a background offer may not add an account; thirteen detail rules (file accounts, renewals, refunds, delays, pushes, activation) confirmed | an unresolved objective counting as failed; suffixing a repeated offer's account ids | low | spec D238, MS §7.3–§11.1 |
| V35 | **A segment kind may set its own defaults for a trait's parameters** (contract segments' quieter signals and no refunds); tickets notices count every ticket once | one default per parameter whatever the kind | low | spec D239, MS §7.5 |
| V36 | **Chunk 7's choices confirmed:** a short term's renewal notice at its start; an account's result outcome by precedence (lost, renewed, pending, in term); one refusal code for a file account out of term; an inactive contract segment holds nobody | — | low | spec D241, MS §7.3, §11.1 |
| V37 | **Pushes:** the win notice names its source only in games that have pushes; their refusal codes named; their wins in the segment's total; a push that wins nobody still counts as felt, by the customers it failed to win | exempting pushes from the felt-or-unnoticed check | low | spec D242, MS §8.2, §12 |
| V38 | **Objectives are judged only at minute ends and cash batches** (a loss inside a minute counts at its end); the view's statement of each objective's mode is built with the rest of the view | — | low | spec D243, MS §10 |
| V39 | **The next 30 days, in detail:** calendar billing and hosting per box listed, the window from now to 30 days ahead even past the game's end, no zero rows, the rows' wording; an invoice due between midnight and a mid-day start is still owed | stopping the window at the game's end | low | spec D244, MS §9.3, §9.6 |
| V40 | **Refunds need no daily batch** (booked at their minute); an author's money stop conditions are checked whenever cash moves; one whole-minute rule at two stages | a daily batch for scenarios with refunds only | low | spec D245, MS §9.1 |
| V41 | **Offers in detail:** answerable through their deadline; what they add counts from its term's start; their wins in the segment's total; **alerts on cash still look at each minute's end**, so an offer's payment shows there (yours to change at v0.2's G11: alerts judged at every cash movement) | alerts judged at every cash check now (reverses a STABLE owner intent) | low | spec D246, MS §8.1, §9.1, §11.1 |
| V42 | **Offer effects' details:** no expense id reused; an added renewal objective names a known account; an objective added mid-period counts from the acceptance; a push from an offer is announced at its start; amounts in effect sentences as in notices | — | low | spec D247, D248, MS §8.1 |
| V43 | **The v0.3 documents' shapes** the UI reads (frame keys, effects, dates, objectives' modes in the listing, the omniscient additions, the billing notice's order) | — | low | spec D249, MS §11.1 |
| V44 | **The validator in detail:** old reports unchanged byte for byte; offers judged by their accept run only; the warnings' codes and readings; cash compared at minute ends; an account felt by its outcome | comparing the ledger entry by entry | low | spec D250, D251, MS §12 |
| V45 | **An objective an offer adds is described in the player's words** ("A new objective: Hartley Group in Accounting firms renews."), not by its engine name | showing the raw kind and parameters | low | spec D252, MS §11.1 item 3 |
| V46 | **The UI's v0.3 reading rules:** time left and local time computed for display only; signals "not yet known" until the first figure; a repeated refresh waits for the one in flight and reads once more (v0.2 restarted it) | treating display arithmetic as a rule the UI may not hold | low | spec D253, MS §11.1 |
| V47 | **Notices due at the start are recorded when the game is created,** so a player connecting sees them; upcoming rows of 0.00 dropped; an upcoming invoice payment named by its account | changing the UI's reading rule instead | low | spec D254, MS §9.6, §11 |
| V48 | **The playtester answers offers** as one more reason the wait returns; the tuning notes cover v0.3's cash timing; the player reference lists v0.3's business figures | — | low | spec D255, MS §13 |
| V49 | **The v0.3 reference scenario stands** for the time budget (1.3 µs a tick, within 5 µs) though it does not use every new model; the test coupling that kept them out is a v0.4 question (O22) | growing the test registry now | low | spec D256, MS §15.3 |
| V50 | **The validator's text says "see each segment" where no overall figure exists; a size an offer unlocks stays hidden until accepted** (sizes no box may use stay listed: yours to decide, O23) | hiding every size no box can reach now | low | spec D257, MS §11, §12 |

## 1b. Build plan calls

| # | Call | Rejected | Reversal | Ref |
|---|---|---|---|---|
| B1 | **The build plan v1:** 22 chunks in six waves; the golden-replay compatibility first (the state encoded only when present, the flow's single-class reduction), each mechanic its own chunk, the view and API in one chunk after them, the UI in wave 5 after the design follow-up, the skills and the three scenarios last; κ 2; the wave driver merges each gated wave into `main`, nobody pushes; your items (end review, specimen review, CI, v0.2's items) recorded as not done in this run | the view built inside each mechanic chunk (every chunk on the same view files); the UI per mechanic (UI chunks waiting on single mechanics, thin waves) | low | spec D227, [build-plan.md](build-plan.md) |
| B2 | **The build plan v2, after the review's REJECT:** the engine says 0.3.0 only from the release gate, which rewrites the `engine` field alone in the committed saves and reports; new observables reach the stream only in chunk 15, which re-records the streams once; a runnable first-server check; approved as v3 after the reviewer's OKAY (spec D232); in-wave file overlaps given an edge or a shared list; split rules for the larger chunks | bumping the engine in chunk 1 (every golden save and fixture report rewritten mid-build); re-recording streams in chunks 4, 6, 9 | low | spec D228, D229, D232, [build-plan.md](build-plan.md) |
| B3 | **The release gate's calls:** the nine playtest saves keep `engine` 0.1.0 (records, not references; `replay --verify` passes on them); the two tests spelling the engine version follow it to 0.3.0; M4 rerun on the v0.3 reference scenario (wave 5 used a stand-in), speed raised back after each offer's drop; H1 by a keyboard-only Playwright script kept opt-in (pass everywhere, both browsers); `flow.Minute` kept for two atoms' links, its removal left to v0.4; the invalid-fixture test's code list completed (14 of 67 codes); G10's calibration record is the driver's reading, no default changed | rewriting the playtest saves to 0.3.0; removing `flow.Minute` at the gate; changing a customer default on three blind playtests | low | spec D258, [release-notes.md](release-notes.md) |

## 2. Where the spec departs from `docs/`

- The roadmap's **opportunity** is called an **offer** on screen (the
  sales trade's *opportunity* is a deal still being negotiated);
  `opportunity` stays the event kind's name.
- The research's churn sketch (an exponential hazard), its peak weight
  (0.5) and worst-episode memory (30 days), its sales pipeline, NPS,
  recovery actions and free-to-paid conversion are not taken (V5, V6,
  V8, V1).
- The time model's cloud charge on day 3 is not taken (V14).
- **A contract segment's support tickets arrive after 10 minutes by
  default**, not the roadmap's 15–60 minutes: the research gives about
  10 minutes for business customers, who have a support contract and a
  named contact; self-serve keeps 30 minutes, inside the roadmap's
  range (V9).
- The extension points' newcomer cohorts and churned-customer pool are
  not taken (V11).

## 3. Questions still open

- O21: newcomer cohorts and a churned-customer pool (any later version).
- O22: the reference scenario's model set and the fuzz seeding's test registry (v0.4).
- O23: which sizes the player view's catalogue lists (yours, at v0.2's G11 or v0.4).
- Carried, not in v0.3: O6 (v0.6), O7 (v1.0), O12 (by v1.0), O13.
