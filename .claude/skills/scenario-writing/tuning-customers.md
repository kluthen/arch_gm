# Tuning notes: customers

What customers feel, remember and say, and what brings or keeps them. One of the
tuning notes: `tuning.md` is their index, and says where the figures
and formulas come from.

## What outages cost

With the default customer model (master spec section 8): satisfaction
falls fast on bad service (`fall_time` 1 h) and climbs back slowly
(`rise_time` 72 h), both in active time only; a minute nobody uses the
service changes nothing. Customers start leaving below the churn
threshold (0.70), and word of mouth stops below the acquisition
threshold (0.70).

**The cost of one outage.** Ten customers, four sign-ups a month, a
server crash on a Wednesday at 11:00 local time, fixed after the given
outage (the restart included), six weeks in all:

| Outage | Customers at the end | Lost, unhappy | Lost, other reasons | Won | Not won |
|---|---|---|---|---|---|
| none | 14 | 0 | 1 | 5 | 0.2 |
| 4 minutes (noticed in 3) | 14 | 0 | 1 | 5 | 0.5 |
| 30 minutes | 13 | 0 | 1 | 4 | 1.8 |
| 1 hour | 11 | 2 | 0 | 3 | 2.3 |
| 2 hours | 10 | 3 | 0 | 3 | 2.6 |
| 4 hours | 9 | 4 | 0 | 3 | 2.7 |
| until 09:00 the next morning | 8 | 5 | 0 | 3 | 2.8 |
| never fixed | 1 | 11 | 0 | 2 | 3.4 |

The figures move by a customer with the crash time. What they show: a
short outage costs more growth than churn (30 minutes loses no customer
but almost two not won), and customers are a lagging indicator (the
first cancellation comes days after a one-hour outage). One hour of
total failure in business hours takes satisfaction from about 0.98 to
about 0.36, and climbing back to 0.70 takes about six business days.

**Where satisfaction settles under a repeated pattern.** When every
active day brings `h_b` hours at Apdex `X_b` and `h_g` hours at `X_g`,
satisfaction settles near:

```
S* ≈ (h_b × X_b / fall_time + h_g × X_g / rise_time) / (h_b / fall_time + h_g / rise_time)
```

One slow lunchtime hour a day at Apdex 0.4 and eight good hours give
`S* ≈ 0.46`, under the churn threshold: a daily slow hour loses customers
steadily, far more than its average Apdex suggests. The validation report
gives the healthy run's settle level (the mean of its last seven days).

**Felt and unnoticed.** A crash at night that ends before anyone is
active is unnoticed: satisfaction, customers and the ledger stay
bit-identical to a run without it. Put an `unnoticed` event where the
activity table is 0 for its whole duration (a manual crash at night
stays down into the morning and is felt). A `felt` event must move
satisfaction by at least 0.01 or change the customer count; a crash in
the minutes when activity is just starting may do neither and is
rejected as ambiguous: move it.

**Objectives.** Set `customer_count`'s `at_least` from the table: a
little below the starting customers, so that the idle run (the felt
event never fixed) loses and a player who reacts in time wins. The
validator warns when the idle run is already won.

## Memory, word of mouth and reputation

v0.1's customers feel each minute. v0.3's full model remembers:

- **`peak_end`** satisfaction adds a fading worst episode
  (`worst_weight` 0.3, halving every `worst_half_life` 7d) and
  grievances past a `patience` of 2 incidents (each costing
  `grievance_penalty` 0.1, halving every 30d). One bad hour costs more
  than the average says, and the fifth short outage of a month more than
  the first.
- **`remembered_hazard`** churn and **`bass`** acquisition read the
  remembered satisfaction; with `peak_end` and only v0.1's churn and
  acquisition models, the memories change nothing but the signals (the
  validator warns: `peak_end_with_simplest_models`).
- **`bass`** brings prospects by word of mouth while the remembered
  satisfaction is above one half and turns them away for good below it;
  a social spike dents the company's reputation, which scales how many
  come. `market_size` is required: a few times the initial customers.

Tune it on the author path: `<segment>.remembered`, `<segment>.worst`,
`<segment>.grievances` and `reputation` are omniscient observables.

## Signals

With `signals: {model: delayed_signals}` (a contract segment's default),
customers make bad service heard, late. Per minute of fully bad service
while fully active, a segment of `n` customers (users, for a contract)
writes `n × tickets_per_hour / 60` tickets, arriving `ticket_delay`
later, and posts `n × mentions_per_hour / 60` mentions, `social_delay`
later; the baseline adds `n × baseline_mentions_per_hour / 60` whatever
the service. The player sees `<segment>.tickets` and `social` (the
last 60 minutes) and may set alert rules on them.

- The example's bakeries (40, the model's defaults): 20 tickets an hour
  of full outage, half an hour late; 4 mentions an hour, 5 minutes late.
  Its firms (260 users, the contract kind's defaults): 13 tickets an
  hour, 10 minutes late, no mentions.
- A `social_spike` needs at least 3 mentions in 15 minutes and three
  times the baseline: 40 customers fully down for 15 minutes post one.
  A spike needs a larger segment, a higher `mentions_per_hour`, or a
  longer outage.
- Refunds (`refund_share` of the customers lost unhappy, after
  `refund_delay`, one month's price each) are self-serve only.
- A scenario whose lesson is "tickets are the only signal" makes the
  tickets arrive well before customers leave and sets the objectives so
  that acting on the first tickets wins. The validator warns when a felt
  event raises no ticket and no mention (`felt_event_unheard`).

## Contracts and the renewal draw

A contract account never leaves during its term. At its renewal it
renews with a probability that rises with its remembered satisfaction
over the term and at its end (`logistic_renewal`: about 0.86 at 0.85,
0.45 at 0.70, 0.05 at 0.50, with `renew_base` 0.95), drawn once from the
account's own random stream. The player's service changes the odds, not
the draw: the same seed draws the same number, and the validation
report gives each renewal's drawn value and probability in the healthy
and idle runs.

- Place the renewal in the game's second half, after the events that
  should weigh on it, and give it an `account_renews` objective when it
  is the stake. The example's Ledger Lane renews on 12 April; the idle
  run loses it, the line that restarts the server in time keeps it.
- `renewal_upcoming` gives the account manager's outlook `notice_ahead`
  (30d) before: the player's one hint.
- The validator warns when an account does not renew in the healthy run
  (`account_not_renewed_in_healthy_run`): a renewal lost with nothing
  going wrong teaches nothing. Lower `renew_base` only for a market
  where accounts leave for budgets and mergers, and say so.

## Marketing pushes

A `marketing_push` is a flash crowd: `prospects` arrive evenly over
`duration`, each visiting for `visit_length` at full activity on the
segment's journeys, whatever the hour. Visitors at a time are about
`prospects / duration × visit_length`: the example's 1,200 over 3 hours
with 10-minute visits is about 70 at a time, more than the 40 bakeries,
on a server sized for the bakeries.

- Each minute's arrivals sign up at `conversion × q`, `q` rising from 0
  at `min_apdex` to 1 at the segment's `adequacy`: a launch on a
  saturated server wins nobody. **Those won are customers at once,** and
  their own traffic adds to the crowd's for the rest of the push: size
  the push with them. On the author path the example's push, on vm-1,
  won 2 and lost 3 unhappy; on vm-2, won 25 and lost none.
- `announce: ahead` with `ahead` (2d) lets the player prepare; `none`
  makes the crowd a surprise met through load and sign-ups.
- The validator warns when a push converts nobody in the idle run
  (`push_converts_nobody`); a push started by an offer is not judged.
- The launch's objective is the player's part in it,
  `push_prospects_lost_at_most`, `at_most` about a tenth of what the
  push converts with the service holding (`prospects × conversion`);
  marketing's own target goes in the briefing as theirs. A customer
  count reached through the push is never an objective (rule OW3).

## Offers

An `opportunity` event opens an offer: terms in words, requirements in
words, effects applied in order on acceptance, and `answer_within`.
List `accept_offer` and `decline_offer` in `availability.actions`.

- Opening an offer drops a live game's speed to x1 once, and wakes the
  player's wait. Its deadline is game time: `answer_within` 1d to 3d
  gives a player time at x1 to read, check and decide; at x10,000 a
  day passes in under ten seconds.
- The requirements are words: bind them with an `add_objective` effect
  (an `account_renews`, a `customer_count` or `mrr_at_least` with
  `on: "+30d"`), or nothing holds the player to them.
- A deal's cost is what it loads and what it delays: an account's users
  add to the server's load from the next 00:00 UTC, its invoices pay
  `payment_terms_days` later (`tuning-money.md` "Cash timing").
- The validator plays an accept run (the idle run with the offer
  accepted when it opens) and reports its outcome beside the idle run's;
  it warns when the accept run is lost while the idle run is not
  (`offer_accept_run_lost`). That is right for a trap offer, and wrong
  for one meant to be taken: say which in `gm_notes`.
