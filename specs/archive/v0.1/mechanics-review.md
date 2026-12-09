# v0.1 — business mechanics review

> **Archived 2026-12-09.** v0.1 is released: its release gate passed and the owner's end review (G6) cleared every call (spec D171). Live summary: [the v0.1 master spec](../../versions/v0.1/master-spec.md). Relative links were written from `specs/versions/v0.1/`.

Status: for the owner, 2026-12-08; applied in the spec revision of
2026-12-08 ([review.md](review.md) §7)

Five independent reviewers each took one business mechanic of the v0.1
spec, re-ran its equations in a script (minute by minute, with the first
scenario's parameters), and checked it for consistency, plausibility,
teaching value, exploits, gaps and room to extend. Their scripts are not
kept in the repository; the numbers below are theirs.

The rulings of 2026-12-08 ([review.md](review.md) §6: live play, x1
minimum, alerts) were taken into account.

**Verdict, all five: sound enough to build.** None of the five found a
design flaw. What they found is a damaged master spec (repaired), figures
in the spec that are off, a few undefined cases, and teaching gaps: the
first scenario does not show some of the lessons it is meant to.

## 1. Already fixed

**The master spec had lost text in three places** (found by three
reviewers). The link rewriting during consolidation deleted everything
between a `[` inside code (an interval such as `[0, 1)`) and the next
link: the seed range and the heading and introduction of §6.5
(arithmetic rules); the `F_churn` and `F_acq` rows of §8.1 and the
heading of §8.2 (satisfaction); half of the validator's stage 3 row in
§12.1. All three are restored from the topic drafts; a check of every
bracketed interval in the drafts found no other loss.

## 2. Decisions for the owner

Each has a recommendation. Silence means the recommendation is taken.
**Answered by the owner on 2026-12-08** ([review.md](review.md) §6):
M1, M2 and M5 agreed; M3 changed (a smaller share, revival is for ad
campaigns); M4 not changed; M6 changed (solvable within the allowed
games, not on the first try).

| # | Question | Recommendation | Raised by |
|---|---|---|---|
| M1 | **Bankruptcy cannot happen in the first scenario.** $80 a month of costs against $490 of revenue and $800 of cash: even with zero customers the balance stays positive, and only one billing day falls in the game. Accept, or make cash bite? | **Accept for the first scenario** and say so in its notes; the first scenario teaches customers, not cash. Tell the GM to compute a reference P&L, and to add a recurring "founder salary" expense when a scenario is meant to teach cost. Have the validator report the lowest balance and the runway at zero customers. | cash, revenue |
| M2 | **Churn runs around the clock, recovery only in business hours.** After a 1-hour outage, customers keep cancelling through nights and weekends: the same outage costs 67% more on a Friday afternoon than on a Monday morning, and customers cancel at 02:00 on Saturday. | **Let dissatisfaction build up only in active time**, like satisfaction does; base churn stays on the calendar. | churn |
| M3 | **A dead service stays dead or regrows from nobody.** With no customers there is no traffic, so satisfaction freezes: below 0.7, sign-ups stop forever; above, they continue at full rate. | **Keep a share of sign-ups independent of satisfaction** (people find the service on their own, about 20%), so a fixed service can slowly regrow. It also prepares v0.3's word-of-mouth model. | acquisition, satisfaction, churn |
| M4 | **The first scenario's win is too wide.** "At least 8 customers at the end" is still won by a player who reacts 2–4 hours late, because about 5 new customers arrive in six weeks and hide the losses. It is also judged only at the end: falling to 7 and recovering still wins. | **Add a "keep at least N customers" objective, checked every minute,** and set the first scenario's bar from the no-crash path (15 customers), e.g. keep at least 9, which needs a reaction within about an hour. Recheck after calibration (O5). | cash, satisfaction, churn |
| M5 | **Growth never outgrows the server in v0.1.** Sign-ups slow down as quality drops, so the count levels off at about 45 customers on the small server, with mediocre service, instead of breaking it. "Growth breaks your system" needs v0.3's marketing pushes. | **Accept.** It is a valid "limits to growth" lesson; the capacity lesson proper comes with v0.3. | acquisition |
| M6 | **Which playtest game proves a scenario can be won.** From the second game on, the agent knows when the crash comes and can restart the server at that exact second, dodging it. | **Viability requires a win in the first, blind game,** and the reference solution comes from a blind game. | cash |

## 3. Corrections the spec-writer applies (no decision needed)

**Figures in the spec that are off.** Measured customers lost to churn
alone (of 10): 3 min 0; 30 min about 0.15 (spec: 0.4); 1 h 1–2 (spec:
two to three); 2 h about 3; 4 h 4–5; down until next morning about 4
(spec: "most of them"); never fixed, ends with 1. With acquisition on,
the no-crash run ends with 15, not 14, and a 3-minute restart with 14 or
15 depending on the crash time; satisfaction before the crash is about
0.98, not 0.95. The spec's paragraphs are replaced by these tables, and
no test pins an exact final count without pinning the crash time.

**Undefined cases.**
- Accumulator starting values are not stated (0 gives 14 customers, 0.5
  gives 15). Start both at 0.5, so expected losses round to the nearest
  customer instead of down.
- When every box on the path is down, the Apdex formula divides by zero
  and the engine aborts on its own error check. When no request gets
  through: Apdex 0, error rate 1.
- Billing boundaries: no billing at tick 0 when a game starts on a 1st;
  usage seconds are metered in the flow phase at the size in force;
  zero-amount ledger entries are either skipped or kept (pick one);
  hosting before the start is outside the game.
- Several failures on one tick: bankruptcy first, then objectives in
  file order, all listed in the result. Add an `unresolved` objective
  status for a game that ends before an objective is judged.
- Money parameters need ranges (overflow above about $3.4M a month for
  one size); currencies with other than two decimals are excluded from
  v0.1 or take their decimals from ISO 4217.

**Splitting churn by cause.** Two accumulators, "base" and
"dissatisfied", so the result and the `customers_lost` notice can say
why customers left ("unhappy with the service" or "other reasons").
A business owner learns cancellation reasons; the tag does not reveal
the satisfaction stock.

## 4. Teaching gaps

These do not change the design; they make the lessons visible.

- **Outages cost more growth than churn, and the player never sees
  it.** A 30-minute outage loses about 1.6 future customers to slower
  growth and about 0.15 to churn. Add **"customers not won"** and
  **MRR** (monthly recurring revenue) at the start and the end to the
  result, so the debrief can show both.
- **Late churn looks free.** Customers pay in advance and the first
  scenario ends on 15 February, so customers lost after the 1st cost no
  cash. MRR in the result fixes this too; the GM is told to end
  scenarios on or after a 1st, or to place events early.
- **Customers are a lagging indicator** (the first cancellation comes
  about 2 days after a 1-hour outage, 19 hours after an unfixed one).
  The customer count should be an observable that alert rules can
  watch, and the player reference must teach alerting on **no data**
  (missing metrics) without naming any scenario. With such an alert, an
  outage lasts 3–5 minutes and costs no customer; without one, at x1000,
  it costs the worst case. The lesson "set an alert" comes through
  strongly.
- **Repeated mild slowness is punished hard.** Falling takes 1 hour,
  recovering 72, so a daily lunchtime overload hour at Apdex 0.4 loses
  more than half the customers in a month. The direction is right
  (peaks and repeated incidents matter more than averages); the scale
  goes to calibration (O5). The spec states where satisfaction settles
  under a daily pattern, so a scenario writer can see it coming, and
  the validator reports it for the healthy run.
- **The Apdex threshold decides the healthy level.** With the threshold
  T at 100 ms, a healthy 63 ms service already scores 0.90 and loses
  customers at 75% CPU. The GM is told to set T at least five times the
  healthy response time; the validator warns when healthy Apdex is
  below `adequacy`.
- **Satisfaction starts at 0.90, below the healthy level of about
  1.0,** so the first two weeks are a warm-up the player did not cause.
  Default `initial` to 0.95.

## 5. Room to extend

All five found the extension room adequate. Notes for later versions:

- v0.3 per-customer billing dates need customers held as groups by
  billing day; ledger code must not assume one count per segment.
- v0.3 marketing pushes need newcomers to have their own satisfaction
  for a while (a group per arrival wave), and churned customers to go to
  a pool rather than straight back to the market.
- v0.3 several journeys: weight each journey, so a chatty one does not
  drown out a critical one.
- v0.6 and v0.11 need error and latency sums in the minute totals:
  add an error-weighted sum now.
- The felt/unnoticed check compares one satisfaction number; generalise
  it to each segment's whole customer state before v0.3.
- Objectives: a shared `during {from, to}` parameter gives every
  objective both judging modes (at an instant, over a period).

## 6. Fine as is

- Determinism: every mechanic is deterministic, with no money drift
  (amounts rounded down per line, under one micro-unit a month).
- Prices match the research (server ≈ AWS t3.small, database ≈
  db.t4g.small with storage, $49 a seat).
- "No traffic, no effect" holds exactly: a night crash leaves the game
  bit-identical.
- Linear churn instead of the research's form is the right call (review
  item 5): with the research's form, even a service never fixed loses
  only 2 customers.
- Bankruptcy below minus the overdraft, zero surviving (review item 16).
- No exploits found around billing day, resizing or timing. The one
  pattern worth noting, downsizing every night for about $10 a month,
  is real scheduled scaling and acceptable.
