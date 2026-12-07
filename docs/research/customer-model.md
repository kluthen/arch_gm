# Customer model: how customers react to the service (research for arch_gm)

Research note on modelling customer behaviour reactively: what customers
experience, how that experience turns into satisfaction, churn, word of mouth
and revenue, and which signals a player without monitoring would see. Notes are
research, not decisions. §7 is a **proposal** for the spec work to accept or
reject.

Related notes, cited by id rather than repeated: Apdex and latency percentiles
(simulation-models §3, [SIM-09], [SIM-10]); diurnal and time-zone traffic and
Bass diffusion (simulation-models §5, [SIM-18], [SIM-19]); churn benchmarks,
pricing, latency-to-revenue evidence and SLA credits (costs-and-hosting §6,
[COST-17], [COST-49]–[COST-58]); SLI/SLO/error budget (sre-ha-fundamentals §2,
[SRE-02], [SRE-05], [WB-01]); incidents with customer impact
(incidents-catalog, [INC-21], [INC-23]).

## Summary

- SRE practice measures reliability as customers experience it: SLOs start
  from **critical user journeys** (CUJs) ordered by business impact
  [CUS-01][WB-01]. Request-based availability counts failed requests, so an
  outage when nobody sends requests costs nothing in the SLI [SRE-02]. A server
  can be "up" while a journey fails, and the reverse [CUS-02].
- Segments differ in what they value and in how they can leave. Enterprise
  customers have contracts, SLAs and credits and can only leave at renewal.
  Self-serve customers leave any month. Free users bring no revenue but drive
  word of mouth. Monthly churn falls as revenue per account rises: about 6–7%
  under $10 ARPA, 1–2% at $500+ [CUS-27].
- Remembered experience is not the average of experience. Memory is dominated
  by the worst moment and the end (peak-end rule) and largely ignores duration
  [CUS-03][CUS-04]. A 2022 meta-analysis confirms this but finds the plain
  average predicts about as well [CUS-05]. Bad weighs more than good [CUS-07].
  The service recovery paradox is real but rare and small [CUS-09][CUS-10].
- Churn models that a fixed-timestep flow engine can use directly:
  proportional hazard on cumulative satisfaction (Bolton) [CUS-15],
  shifted-beta-geometric renewal for contracts [CUS-16], customer lifetime
  value [CUS-18], Bass diffusion with negative word of mouth
  [SIM-19][CUS-20][CUS-19], and Sterman/Oliva stock-and-flow structures
  [CUS-31][CUS-30]. RollerCoaster Tycoon's open-source reimplementation shows
  a playable, verified version: per-guest happiness slews toward a target, and
  the share of happy guests drives a park rating that drives arrivals
  [CUS-33][CUS-34].
- Without monitoring, the player learns of problems late, from support
  tickets (Netflix: 15–60 min after a disruption [CUS-22]; Atlassian: first
  ticket 8 min after the incident [INC-23]), social media spikes against a
  baseline [CUS-23], then refunds and credit claims (days), then non-renewals
  and pipeline stalls (weeks to months).
- §7 proposes, per segment: a customer count, a satisfaction stock with
  asymmetric memory, a decaying "worst episode" stock, a public reputation
  stock, renewal cohorts for contract segments, and delay lines for the
  signals. Everything is updated per tick from per-journey Apdex weighted by
  the segment's **active traffic**, so exposure-free failures cost nothing.

---

## 1. SRE framing: user journeys, user-perceived availability, per-segment SLOs

**Critical user journeys.** A CUJ "describes a set of interactions a user has
with a service to achieve some end result". Google's step-by-step guide
starts SLO work by listing CUJs "and order them by business impact"; in its
e-commerce example the order is check out, add to cart, browse [CUS-01]. The
Workbook defines a CUJ as "a sequence of tasks that is a core part of a given
user's experience" and says "ultimately SLOs should center on improving the
customer experience" [WB-01]. Google's product-focused reliability paper
warns that "service availability doesn't always result in user happiness",
that successful responses can still be useless (empty results), and that a
2% error rate on one backend can make "100% of 'save email draft' steps" fail
[CUS-02].

**Measure close to the user.** The Workbook's improvement advice: "Instead of
measuring success/latency at the server, measure it at the load balancer or
on the client" [WB-01]. Symptom-based monitoring (what users see) beats cause
monitoring (what machines do) for alerting [SRE-05].

**User-perceived vs server availability.** Google prefers request-based
availability (successful requests / total requests over a rolling window) to
time-based uptime for distributed services [SRE-02]. A consequence that
matters for this game: a crash during a period with no requests adds no
failed requests and burns no error budget. The same chapter notes users
cannot tell 99.99% from 99.999% because their own device and network are
less reliable [SRE-02]. Planned maintenance for the Ads frontend was scheduled
outside business hours and counted as planned downtime [SRE-02].

**Duration vs frequency.** The Workbook notes that "a four-hour outage every
30 days would probably result in fewer unhappy users than four separate
one-hour outages", although an error budget treats them the same, and calls
an error budget "an approximation of user satisfaction" [WB-01]. Error budgets
are a proxy for happiness, not happiness itself.

**SLOs per segment.** "Not all requests are considered equal": the Workbook
buckets requests by tier, e.g. 99.99% for premium and 99.9% for free [WB-01].
Google set a lower target for YouTube than for its enterprise products, whose
customers depend on them for daily work [SRE-02]. Batch customers need other
SLIs: the Workbook's pipeline example uses freshness, coverage and correctness
rather than request latency [WB-01].

**Why an unnoticed crash is not an incident for the customer.** Everything
above follows from the definition: an SLI counts good events among valid
events *that users generated*. No traffic means no bad events. Two caveats:
(a) a crash at 3 a.m. can still hurt a segment whose active hours are 3 a.m.
(another time zone, or a nightly batch whose deadline is 6 a.m.); (b) a crash
can destroy data, which users notice later (§2).

**Game relevance:** customer impact = Σ over journeys and segments of
(requests that segment actually sent in the tick × bad fraction), never
"minutes the server was down". The player's architecture view can show uptime,
but the scoring uses traffic-weighted SLIs per journey and per segment.

## 2. Customer segmentation for a SaaS

**What differs between segments** (sources per row; values marked as
assumptions are not from a source):

| Segment | Revenue / contract | Primary journeys | Values most | How they leave |
|---|---|---|---|---|
| Enterprise B2B (SLA) | Annual contract, high ACV; SLA with credits | Business-hours interactive, API integrations | Availability in business hours, data safety, support response, SLA paperwork | Only at renewal; non-renewal decided months before [CUS-16] *(timing: assumption)* |
| Self-serve SMB (paying) | Monthly card billing, low ARPA | Interactive web | Price, latency, "it works when I need it" | Any month; 6–7% monthly churn under $10 ARPA [CUS-27] |
| Free users | None; cost money to serve | Interactive, lighter use | Free access; tolerate some slowness *(assumption)* | Silently stop using; matter for word of mouth and conversion |
| Batch / integration customers | Usually B2B | Nightly export, sync, API polling | Job done by deadline, correctness | As per contract; complain about missed deadlines |
| Other time zones | Any of the above | Same journeys, shifted active hours | Same | Same, but hit by "off-peak" maintenance |

**Revenue per account changes churn.** ChartMogul: businesses under $10 ARPA
"typically see 6–7% monthly churn"; $500+ ARPA "typically see 1–2% monthly
churn" [CUS-27]. SaaS Capital finds net revenue retention rising with ACV
[COST-57]. Recurly's network churn is about 3% per period, with the period
ambiguous [COST-58].

**Contractual SLA vs implicit expectations.** Enterprise SLAs pay credits, not
damages. Slack's 2019 SLA change cut credits from "100 times" to "10 times"
what each customer paid during downtime, and stopped paying "every customer
regardless of whether they were affected", after $8.2 million in credits in
one quarter [CUS-29]. Slack's current public SLA page states only "commercially
reasonable efforts" plus exclusions for announced planned downtime
[CUS-29]. Cloud providers' own SLA credits are tiered at 10/30/100%
of the affected service's bill [COST-17][COST-18]. Self-serve and free users
have no contract: their "SLA" is the zone of tolerance (§3).

**Data safety is a separate dimension.** Losing data is perceived differently
from slowness: GitLab lost about 6 hours of database data in 2017 [INC-21];
Atlassian stressed that "no customer lost more than five minutes of data"
during a 14-day outage [INC-23]. No source quantifies the churn effect of data
loss for SaaS; treat it as a large, one-off satisfaction shock *(assumption)*.

**Freemium conversion.** A 2–5% free-to-paid conversion rate is widely quoted
and attributed to Kumar's HBR article (2014), but the attribution could not
be verified; treat it as *(industry usage, unverified)*.

**Game relevance:** a scenario defines 2–4 segments, each with its own
journeys, active hours, price, contract type and tolerances. Enterprise
segments are few, large, discrete accounts with renewal dates and SLA credits;
self-serve and free segments are continuous populations. Teach that the same
outage can be free (nobody active), cheap (free users), or expensive (an
enterprise account at quarter-end).

## 3. Satisfaction dynamics

**Peak-end and duration neglect.** In the cold-water experiment, 22 of 32
subjects (69%) chose to repeat the *longer* trial (60 s at 14 °C plus 30 s
slightly warmer) over the shorter one, "apparently preferring more pain over
less". Retrospective evaluations "are often dominated by the discomfort at the
worst and at the final moments" [CUS-03]. In a randomized trial of 682
colonoscopy patients, adding a milder ending lowered remembered unpleasantness
(4.4 vs 4.9 on a 10 cm scale), and those patients were slightly more likely to
return for a repeat procedure (odds ratio 1.41) [CUS-04]. A meta-analysis of
174 effect sizes found a large peak-end effect (r = 0.581), essentially
unaffected by duration, but **comparable to the overall average** [CUS-05].
In call-centre service encounters, average performance mattered and peak
experiences added to it [CUS-06].

**Asymmetry.** "Bad is stronger than good" across emotions, feedback,
impressions and information processing; bad impressions form faster and
resist disconfirmation [CUS-07]. In a continuous service (cellular), Bolton
found that cumulative satisfaction acts as an anchor updated by new
experiences, that perceived losses from failures are weighed against prior
satisfaction, and that experienced customers weigh prior satisfaction more
[CUS-15].

**Tolerance thresholds.** The zone of tolerance is the range between
"adequate" and "desired" service; the quality–outcome relationship is
non-linear, with performance below "adequate" hurting loyalty and
improvements above it paying off more than pursuing "delight" [CUS-13].
Mittal and Kamakura found that groups with different characteristics have
different thresholds: at the same rated satisfaction, repurchase rates differ
systematically [CUS-14]. Apdex already encodes a threshold (T and 4T) per
interaction [SIM-09].

**Service recovery paradox.** The claim: a customer whose failure was
recovered well ends up more satisfied than one who never had a failure.
Evidence: a meta-analysis (de Matos et al. 2007) reportedly finds a positive
effect on satisfaction but no consistent effect on repurchase intention, word
of mouth or image (summary via [CUS-10]; full text not opened [CUS-08]). A
study of more than 11,000 bank-customer interviews concluded the paradox is "a
rare event" with small mean differences, and that failing then recovering is
not a viable strategy [CUS-09]. Other work reportedly limits it to mild
failures outside the firm's control [CUS-10].

**Communication during incidents.** Salesforce executives "realized that a lack
of information during the outage had frustrated customers as much as the
outage itself", and made system status public: "that really helped build
trust" [CUS-12]. Atlassian's post-incident review admits it "should have
implemented broader communications much earlier" and been transparent about
what it did and did not know [INC-23]. Counter-evidence: in five experiments
including a field study, apologising for a minor failure the customer had not
noticed *lowered* return rate and spend, because the apology made people
aware of the failure [CUS-11]. No peer-reviewed study was found that
quantifies the effect of status pages on churn; vendor claims (ticket
deflection) are not used here.

**Game relevance:** satisfaction should be a **stock with memory**, not the
current Apdex: fast to fall, slow to recover, with a separate "worst recent
episode" term (peak) that decays over weeks. Recovery actions (credits,
apology, postmortem) should restore some satisfaction but never above the
pre-incident level (no paradox by default). Communication should cut the
reputation and ticket damage for *affected* segments and hurt slightly when
sent to unaffected ones.

## 4. Churn and acquisition

**Hazard and survival models.** Bolton estimated a proportional hazards model:
satisfaction measured before the stay/leave decision is positively related to
relationship duration [CUS-15]. For contracts with discrete renewals, Fader and
Hardie's shifted-beta-geometric (sBG) model gives each customer a constant
churn probability θ drawn from Beta(α, β):
`P(T = t) = B(α + 1, β + t − 1) / B(α, β)`,
`S(t) = B(α, β + t) / B(α, β)`, and retention at renewal t
`r_t = (β + t − 1) / (α + β + t − 1)` [CUS-16]. Aggregate retention rises
with tenure "simply due to heterogeneity" (high-churn customers leave first),
not because individuals become more loyal. Fitted examples (annual renewals):
High End α = 0.688, β = 3.806; Regular α = 0.704, β = 1.182 [CUS-16]. A later
extension adds duration dependence (beta-discrete-Weibull) [CUS-17].
A logistic link from satisfaction to churn probability is the usual
simplification *(industry usage)*; Mittal and Kamakura's per-group thresholds
argue for a per-segment intercept [CUS-14].

**Lock-in and renewal.** A contract customer cannot churn mid-term; the
decision happens at renewal (sBG periods) [CUS-16].

**Voluntary vs involuntary.** Involuntary churn (failed payments) accounts for
"an estimated 20% - 40% of total churn across subscription businesses";
90% of recovered payments occur within 10 days of the failure [CUS-28].
Recurly's split: about 2.2% voluntary and 1.1% involuntary [COST-58].
Involuntary churn does not depend on service quality.

**Typical rates by segment.** 6–7% monthly under $10 ARPA, 1–2% at $500+
ARPA [CUS-27]; NRR rises with ACV [COST-57]. Reuse the latency/outage
evidence and reliability ratings in costs-and-hosting §6.3 [COST-49]–[COST-56].

**Value of retention.** Customer lifetime value with margin m, retention r,
discount i: `LV = Σ_{t≥0} m·r^t/(1+i)^t` (= `m(1+i)/(1+i−r)` for constant
m, r) [CUS-18]. Gupta, Lehmann and Stuart estimate a retention elasticity of
firm value of 3–7, margin elasticity about 1, acquisition elasticity
0.02–0.3 [CUS-18].

**Word of mouth and reputation.** Bass diffusion splits acquisition into
innovation p and imitation q [SIM-19]; Sterman's Business Dynamics models it
as potential adopters → adopters stocks with an advertising flow and a
word-of-mouth reinforcing loop [CUS-31][CUS-32]. A lost customer costs more
than its revenue because it removes future word-of-mouth acquisitions
[CUS-19]. Negative word of mouth reduces firm value substantially "even when
the initial number of dissatisfied customers is relatively small", and weak
ties spread bad news [CUS-20].

**NPS and its criticism.** NPS = % promoters (9–10) − % detractors (0–6) on
"How likely are you to recommend us to a friend or colleague?" [CUS-25];
Reichheld presented it as "the one number you need to grow" [CUS-24].
Keiningham et al. failed to replicate its claimed superiority over other
satisfaction measures in the industries Reichheld cited [CUS-26]. Mittal and
Kamakura found a group in which rated satisfaction was uncorrelated (r = 0)
with actual repurchase [CUS-14]: surveys are noisy proxies.

**Online outrage.** An online firestorm is a "sudden discharge of large
quantities of messages containing negative word-of-mouth and complaint
behavior" in social networks [CUS-21]. Downdetector flags a service when user
reports are significantly above that service's own baseline; Ookla calls it "a
mirror of consumer perception", and AWS says it "routinely shows false
positives" because reports rise for unaffected services during another
provider's outage [CUS-23].

**Game relevance:** churn = involuntary base (quality-independent) + voluntary
hazard rising as remembered satisfaction falls below the segment's threshold;
contract segments churn only at renewal events. Acquisition = Bass-style flow
whose imitation term is scaled by net word of mouth (can go negative) and by a
public reputation stock hit by visible incidents. NPS can be a lagged,
sampled, noisy readout of the satisfaction stock, not a driver.

## 5. Observable signals without monitoring

A player without monitoring learns about problems from customers, with delays
that grow with the cost of the signal:

| Signal | Who emits it | Typical delay after impact | Source |
|---|---|---|---|
| Support tickets / calls | Active, affected users; enterprise first | 15–60 min to frustration plus triage at Netflix; first Atlassian ticket 8 min after incident start | [CUS-22], [INC-23] |
| Social media / Downdetector spike | Mass B2C and free users; needs many affected at once | Minutes; SPOONS detects within about 2 min of tweets, catching over 87% of outages at about 50% precision | [CUS-22], [CUS-23] |
| Status page subscribers' questions | Customers who check status | During incident | *(assumption)* |
| Refund requests, SLA credit claims | Self-serve (refund), enterprise (credit) | Days; AWS credits must be claimed by end of second billing cycle | [COST-17] *(self-serve delay: assumption)* |
| Survey / NPS dip | Sampled customers | Next survey cycle (weeks–quarter) | *(assumption)* |
| Sales pipeline stalls, lost deals | Prospects reading about outages | Weeks | *(assumption)* |
| Non-renewal notice | Enterprise account | Months; at renewal | [CUS-16] *(notice lead time: assumption)* |
| Silent churn | Self-serve and free | Next billing cycle / usage drop | *(assumption: many leave without complaining)* |

Netflix built SPOONS because internal monitoring "shares a common
infrastructure with the streaming service" and failed with it, synthetic
monitoring covers only designated transactions, and customer-service calls
are "too slow" [CUS-22]. Signals are biased: Downdetector reflects perception,
including spillover from other providers [CUS-23]; tickets
over-represent segments that have a support channel (Atlassian's affected
customers could not file high-priority tickets because the form required a
valid site URL [INC-23]). RollerCoaster Tycoon uses guest "thoughts" as the
player's diagnostic channel (e.g. "go home" when leaving) [CUS-33].

**Game relevance:** signals are the no-monitoring UI. Each is a delay line
fed by per-segment badness, with a threshold (social media needs many users
at once; tickets need only a few enterprise users) and a noise/bias term
(false positives, missing segments). Buying monitoring shortens the delay and
removes the bias; it does not change what customers feel.

## 6. Reusable quantitative models and game mechanics

**Management science / marketing.**
- Proportional hazard on cumulative satisfaction, anchor-and-update [CUS-15].
- sBG renewal model (closed form, spreadsheet-sized) [CUS-16][CUS-17].
- Customer lifetime value / customer equity: cohorts `n0·r^t`, LV sum
  [CUS-18]; lost-customer value including word of mouth [CUS-19].
- Bass diffusion [SIM-19] and its agent-based negative-WOM extension [CUS-20].
- Zone of tolerance (two thresholds, non-linear response) [CUS-13].

**System dynamics.**
- Sterman's Business Dynamics: S-shaped growth from a reinforcing
  word-of-mouth loop handing over to a balancing saturation loop, as stocks
  of potential adopters and adopters [CUS-31][CUS-32].
- Oliva and Sterman's service-quality erosion: temporary demand–capacity
  imbalances, through decision rules on effort, overtime and quality
  standards, "yield permanent erosion of the service standards and loss of
  revenue" [CUS-30]. Maps to support/ops capacity in the game: a backlog makes
  staff cut corners, quality drops, more tickets arrive.

**Tycoon mechanics (OpenRCT2, source-verified).**
- Each guest has `happiness` and `happinessTarget` (0–255). Events move the
  target; the displayed happiness moves toward the target by at most 4 per
  update; an idle guest's target drifts toward 127 ("50%"); tiredness, hunger,
  thirst and toilet needs push the target down by 1–2 per update [CUS-33].
- Park rating counts guests with happiness > 128: up to +500 for the happy
  share, minus penalties for lost guests; it also adds average ride uptime
  (`100 − downtime`) and penalises poor excitement/intensity [CUS-34].
- Guest arrival probability = `50 + clamp(rating − 200, 0, 650)`, divided by
  4 above a suggested maximum guest count, and divided by 4 (or 16) when the
  entrance fee exceeds the park's value [CUS-34]. Satisfaction → rating →
  acquisition is a closed loop, and price relative to value is explicit.
- Guests leaving set a flag and emit a "go home" thought [CUS-33].

**Game relevance:** OpenRCT2's two-level happiness (target driven by events,
display slewed at a bounded rate) is a deterministic, integer-friendly
version of an asymmetric smoothed stock; its rating → arrivals loop is a
discrete Bass/reputation loop. Customer equity gives the score that matters
for cash flow: retention moves value 3–7× more than the same relative change
in acquisition [CUS-18].

## 7. Proposed model sketch (PROPOSAL, not a decision)

Per segment s, per tick Δt (fixed step, e.g. 1 game-minute). All functions
are closed-form or table lookups; randomness only where noted, from the seeded
PRNG.

### 7.1 State per segment

| Variable | Meaning | Range |
|---|---|---|
| `N_s` | Customers (real-valued for large segments; list of accounts for enterprise) | ≥ 0 |
| `S_s` | Satisfaction stock (smoothed experience) | 0–1 |
| `P_s` | Worst-episode stock (peak badness, decays) | 0–1 |
| `G_s` | Grievance count: incidents remembered in the window (patience used) | ≥ 0 |
| `F_s` | Fractional-churn accumulator (to remove whole customers deterministically) | ≥ 0 |
| per account a (contract segments) | `renewal_at`, `S_a` (or segment S), `credits_owed` | — |
| global `Rep` | Public reputation | 0–1 |
| global `Pipe` | Enterprise sales pipeline stock (leads in negotiation) | ≥ 0 |

### 7.2 Inputs per tick

From the flow engine, per journey j: request rate actually generated by
segment s, `λ_{s,j}(t) = N_s · u_{s,j} · A_s(local hour, weekday)`, where
`A_s` is the segment's 24-point active-hours table [SIM-18], and the share of
those requests that were good (`Apdex_{T_{s,j}}` with errors and timeouts as
frustrated [SIM-09]). Batch journeys report at their deadline: 1 if done and
correct, 0 otherwise [WB-01 freshness SLI].

```
exposure_s = Σ_j w_{s,j} · λ_{s,j}            # weighted active traffic
x_s        = Σ_j w_{s,j} · λ_{s,j} · Q_{s,j} / exposure_s   (if exposure_s > ε)
```

If `exposure_s ≤ ε`, the tick has **no effect** on S, P or G (nobody
noticed); only slow drift applies.

### 7.3 Update rules

```
# 1. Satisfaction stock: asymmetric exponential smoothing (bad is faster)
τ   = (x_s < S_s) ? τ_down_s : τ_up_s
k   = 1 − exp(−Δt_active / τ)          # Δt_active = Δt · min(1, exposure_s / exposure_ref_s)
S_s = S_s + k · (x_s − S_s)
#    idle drift toward baseline S0_s with τ_idle (OpenRCT2-style) when exposure ≤ ε

# 2. Peak (worst episode) stock, decays
b   = max(0, a_s − x_s) / a_s            # badness below the adequacy threshold a_s
P_s = max(P_s · exp(−Δt / τ_peak), b · min(1, exposure_s / exposure_ref_s))

# 3. Grievances: an incident is a contiguous run with x_s < a_s
on incident end: G_s += 1;  G_s decays by exp(−Δt / τ_griev)
data loss event: S_s −= δ_data_s, P_s = 1   (one-off shock)

# 4. Remembered satisfaction (peak-end approximation, §3)
R_s = clamp( (1 − ω) · S_s + ω · (1 − P_s) − γ · max(0, G_s − patience_s), 0, 1 )
```

Recovery actions modify the stocks once, then normal rules apply:
`status_update_within(m minutes)` → damage to `Rep` and ticket volume for
affected segments scaled by `c_comm` (< 1); `apology_to_unaffected` → small
negative `S` (§3, [CUS-11]); `credit_or_refund` → `S_s += ρ · (S_pre − S_s)`,
never above `S_pre` (no recovery paradox by default [CUS-09]).

### 7.4 Outputs per tick

```
# Churn, continuous segments (self-serve, free)
h_s   = h0_vol_s · exp(β_s · max(0, θ_s − R_s)) + h0_inv_s      # per day
F_s  += N_s · h_s · Δt_days
remove floor(F_s) customers; F_s −= floor(F_s)                  # deterministic

# Churn, contract segments: only at renewal_at of each account
p_renew_a = r_base_s · L(κ_s · (R̄_a − θ_s))                    # L = logistic
R̄_a       = mean of R_s over the term, blended with worst episode (peak-end)
draw once from seeded PRNG at renewal (or threshold if fully deterministic)

# Acquisition (Bass with signed word of mouth and reputation)
nwom_s  = clamp(2·R_s − 1, −1, 1)              # net promoters proxy, signed
U_s     = M_s − N_s − Lost_s                   # prospects not yet reached
adopt_s = (p_s + q_s · max(0, nwom_s) · N_s / M_s) · U_s · Rep^η       # Bass [SIM-19]
lost_s  = q_neg_s · max(0, −nwom_s) · N_s / M_s · U_s                  # bad WOM removes prospects [CUS-20]
Rep    += −Σ visible_incident_damage + (Rep0 − Rep) · Δt / τ_rep
Pipe   : inflow ∝ Rep;  close rate ∝ Rep;  visible incident → deals in Pipe slip by d_slip

# Conversion free → paid: conv_s = c_base · L(κ_c (R_free − θ_c)) per month

# Revenue
revenue = Σ_s N_s · price_s · Δt/month − credits
credits : per SLA account, at period end, if measured SLI (contract window,
          e.g. business hours, quarterly) < target → tier % of fee [COST-17][CUS-29]
```

Note the deliberate gap: SLA credits use the **contractual** measurement
(window, exclusions such as announced maintenance), while churn uses the
**perceived** `R`. A player can pay no credits and still lose the account, or
pay credits for an outage nobody minded.

### 7.5 Signals emitted (delay lines)

```
tickets_s(t + d_ticket_s)  += N_s · A_s · max(0, a_s − x_s) · k_ticket_s     # only active users
social(t + d_social)       += Σ_s N_s · A_s · b · k_social_s   if above baseline·(1 + spike_threshold)
refunds_s(t + d_refund)    += churned_s · k_refund_s · (P_s > p_refund)
nps(survey dates)           = 100·(share R>0.8 − share R<0.6) + noise(seeded)
renewal_warning_a(renewal_at − d_notice) if p_renew_a < 0.5
```

### 7.6 Suggested defaults

| Parameter | Default | Basis | Set by |
|---|---|---|---|
| `h0_vol + h0_inv`, self-serve low ARPA | 6–7%/month total | [CUS-27] | scenario |
| `h0_vol + h0_inv`, high ARPA / SMB+ | 1–2%/month | [CUS-27] | scenario |
| `h0_inv / (h0_vol + h0_inv)` | 0.2–0.4 | [CUS-28] | engine constant |
| Contract renewal heterogeneity | sBG α ≈ 0.7, β ≈ 1.2–3.8 (annual) | [CUS-16] | scenario |
| Enterprise SLA | 99.9% per quarter, business hours; credit tiers 10/30/100% | [SRE-02], [COST-17] *(window: assumption)* | GM / contract |
| Apdex T per journey | 100 ms API, 1 s page; 4T frustrated | [SIM-09] *(values: assumption)* | scenario |
| Adequacy threshold `a_s`, `θ_s` | 0.85 / 0.70 (Apdex "Good"/"Fair" bands) | [SIM-10] *(mapping: assumption)* | scenario per segment |
| `τ_down`, `τ_up` | 1 active hour / 3 active days | *(assumption; ratio from [CUS-07])* | engine |
| `τ_peak` (worst episode half-life) | 30 days | *(assumption)* | engine |
| `ω` peak weight | 0.5 | *(assumption; [CUS-03], [CUS-05])* | engine |
| `patience_s` | 2 incidents / 30 days (enterprise 1) | *(assumption)* | scenario |
| `β_s` churn sensitivity | doubles hazard at `θ − R = 0.2` | *(assumption)* | engine |
| Bass `p`, `q` per year | 0.03, 0.38 (compressed to game time) | [SIM-19] | scenario |
| Ticket delay `d_ticket` | 15–60 min (B2C), ≈10 min (enterprise) | [CUS-22], [INC-23] | engine |
| Social delay `d_social` | 2–10 min, only above baseline | [CUS-22], [CUS-23] *(threshold: assumption)* | engine |
| Refund/credit claim delay | 1–30 days | [COST-17] *(range: assumption)* | engine |
| Recovery fraction `ρ` | 0.3–0.5, never above pre-incident | [CUS-09] *(value: assumption)* | engine |
| Free → paid conversion | 2–5% of free users over their lifetime | *(industry usage, unverified)* | scenario |
| `c_comm` (comms damage factor) | 0.5 if update within 30 min | *(assumption; direction from [CUS-12], [INC-23])* | engine |

**GM / scenario sets:** segment list, sizes, prices, contract type and renewal
dates, active-hours tables and time zones, journey weights and T, thresholds,
patience, SLA terms, Bass p/q and market size, reputation shocks (press
article, competitor outage, viral post), data-loss severity. **Engine
constants:** smoothing time constants, peak decay, signal delays and noise,
all per-tick formulas.

**Determinism:** all updates are pure functions of state, tick inputs and
constants; fractional churn uses accumulators; the only random draws (renewal
decisions, NPS noise, social-media noise) come from the seeded PRNG in a fixed
order (segments sorted by id, accounts by id). At x1000 speed the cost per
tick is O(segments × journeys + accounts at renewal).

**Game relevance:** this gives cash-flow loss through three channels the
player can learn to read: quick revenue loss (self-serve churn after bad
weeks), delayed cliffs (enterprise non-renewal months later, credits at
period end), and slowed growth (reputation and pipeline). Failures in idle
hours cost nothing, failures during a segment's active hours cost that
segment, and the player sees them first through tickets and social spikes
unless they buy monitoring.

## Open points / not verified

- Status-page effect on churn or trust: no peer-reviewed quantification
  found; only case evidence [CUS-12], [INC-23].
- de Matos et al. (2007) [CUS-08] read only through a summary [CUS-10].
- Keaveney (1995) switching-reasons shares not verified; not used.
- Freemium conversion 2–5% is commonly attributed to HBR (Kumar 2014); the
  HBR page does not show it.
- No source for B2B notice lead time before non-renewal, ticket propensity
  per segment, or the share of silent churners.

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| CUS-01 | Setting SLOs: a step-by-step guide (2020-07-11) | Cindy Quach / Google Cloud | https://cloud.google.com/blog/products/management-tools/practical-guide-to-setting-slos | 2026-12-07 | CUJ definition, CUJs ordered by business impact, e-commerce example |
| CUS-02 | Product-Focused Reliability for SRE | Carl Crous, Parker Roth, Victoria Hurd / Google | https://sre.google/resources/practices-and-processes/product-focused-reliability-for-sre/ | 2026-12-07 | CUJs as goals and steps; availability ≠ user happiness; 2% errors → 100% of a journey failing |
| CUS-03 | When More Pain Is Preferred to Less: Adding a Better End, Psychological Science 4(6) 1993 | Kahneman, Fredrickson, Schreiber, Redelmeier | https://ius.uzh.ch/dam/jcr:5ae9adc9-61ec-4174-b37c-4b752f36c23b/Kahnemann%20et%20al.%20-%20When%20More%20Pain%20is%20Preferred%20to%20Less%20(1993).pdf | 2026-12-07 | Cold-water experiment, 22/32 chose longer trial, peak-end, duration neglect |
| CUS-04 | Memories of colonoscopy: a randomized trial, Pain 104 (2003) | Redelmeier, Katz, Kahneman | https://doi.org/10.1016/S0304-3959(03)00003-4 | 2026-12-07 | n = 682, milder end lowers remembered pain, OR 1.41 for return |
| CUS-05 | All's well that ends (and peaks) well? A meta-analysis of the peak-end rule and duration neglect, OBHDP 170 (2022) | Alaybek et al. | https://ideas.repec.org/a/eee/jobhdp/v170y2022ics0749597822000334.html | 2026-12-07 | 174 effect sizes, r = 0.581, comparable to overall average (abstract only) |
| CUS-06 | Service Encounters as a Sequence of Events: The Importance of Peak Experiences, J. Service Research 7(1) 2004 | Verhoef, Antonides, de Hoog | https://doi.org/10.1177/1094670504266137 | 2026-12-07 | Average and peak experiences drive satisfaction (abstract only) |
| CUS-07 | Bad Is Stronger Than Good, Review of General Psychology 5(4) 2001 | Baumeister, Bratslavsky, Finkenauer, Vohs | https://fbaum.unc.edu/teaching/articles/Baumeister_2001.pdf | 2026-12-07 | Negativity asymmetry (abstract) |
| CUS-08 | Service Recovery Paradox: A Meta-Analysis, J. Service Research 10(1) 2007 | de Matos, Henrique, Rossi | https://doi.org/10.1177/1094670507303012 | not opened (403) | Cited via CUS-10 |
| CUS-09 | The service recovery paradox: true but overrated?, IJSIM 19(4) 2008 | Stefan Michel, Matthew L. Meuter | https://doi.org/10.1108/09564230810891897 | 2026-12-07 | >11,000 interviews, paradox rare and small (abstract) |
| CUS-10 | Service recovery paradox | Wikipedia | https://en.wikipedia.org/wiki/Service_recovery_paradox | 2026-12-07 | Summary of meta-analysis: satisfaction yes, behaviour no; mild/uncontrollable failures |
| CUS-11 | The science of silence: when saying "sorry" backfires (summary of J. Consumer Research article, 2026) | Belk College (UNC Charlotte), on Jenkins, Fombelle, Steffel | https://belkcollege.charlotte.edu/?p=43131 | 2026-12-07 | Apology to unaware customers lowers return and spend; field study |
| CUS-12 | Cloud computing's reliability gap (2008-02-29) | Jon Fortt / Fortune | https://fortune.com/2008/02/29/cloud-computings-reliability-gap/ | 2026-12-07 | Salesforce: lack of information frustrated as much as outage; public status built trust |
| CUS-13 | Zone-of-tolerance moderates the service quality-outcome relationship, J. Services Marketing 21(2) 2007 | Yap, Sweeney | https://doi.org/10.1108/08876040710737895 | 2026-12-07 | Zone of tolerance, non-linear quality-outcome link (abstract and summaries) |
| CUS-14 | Satisfaction, Repurchase Intent, and Repurchase Behavior, JMR 38(1) 2001 | Vikas Mittal, Wagner Kamakura | https://doi.org/10.1509/jmkr.38.1.131.18832 | 2026-12-07 | Segment-specific thresholds; r = 0 in one group (abstract) |
| CUS-15 | A Dynamic Model of the Duration of the Customer's Relationship with a Continuous Service Provider, Marketing Science 17(1) 1998 | Ruth N. Bolton | https://ideas.repec.org/a/inm/ormksc/v17y1998i1p45-65.html | 2026-12-07 | Proportional hazard on satisfaction; anchor-and-update; losses weighed by prior satisfaction |
| CUS-16 | How to Project Customer Retention, J. Interactive Marketing 21(1) 2007 | Peter Fader, Bruce Hardie | https://faculty.wharton.upenn.edu/wp-content/uploads/2012/04/Fader_hardie_jim_07.pdf | 2026-12-07 | sBG equations, sorting effect, fitted α/β |
| CUS-17 | "How to Project Customer Retention" Revisited: The Role of Duration Dependence, JIM 43 (2018) | Fader, Hardie, Liu, Davin, Steenburgh | https://econpapers.repec.org/RePEc:eee:joinma:v:43:y:2018:i:c:p:1-16 | 2026-12-07 | Beta-discrete-Weibull extension |
| CUS-18 | Valuing Customers (JMR 41, 2004; working paper 2003) | Sunil Gupta, Donald Lehmann, Jennifer Ames Stuart | https://business.columbia.edu/sites/default/files-efs/pubfiles/534/Valuing_Customers--JMR_2003.pdf | 2026-12-07 | LV formula, cohorts, retention elasticity 3–7 vs acquisition 0.02–0.3 |
| CUS-19 | What Is the True Value of a Lost Customer?, J. Service Research 5(3) 2003 | Hogan, Lemon, Libai | https://studysites.uk.sagepub.com/clow/study/articles/PDFs/14_Hogan.pdf | 2026-12-07 | Lost customer also removes word-of-mouth acquisitions (abstract) |
| CUS-20 | The NPV of bad news, IJRM 24(3) 2007 | Goldenberg, Libai, Moldovan, Muller | https://doi.org/10.1016/j.ijresmar.2007.02.003 | 2026-12-07 | Negative WOM costly even with few dissatisfied; weak ties spread it (abstract) |
| CUS-21 | Understanding online firestorms, J. Marketing Communications 20(1–2) 2014 | Pfeffer, Zorbach, Carley | https://doi.org/10.1080/13527266.2013.797778 | 2026-12-07 | Firestorm definition (via citing paper) |
| CUS-22 | Outage Detection via Real-Time Social Stream Analysis (WWW 2012 companion) | Augustine, Cushing, Dekhtyar, McEntee, Paterson, Tognetti | https://archives.iw3c2.org/www2012/proceedings/companion/p13.pdf | 2026-12-07 | Customer-service detection 15–60 min; monitoring shares fate; tweets detect within ~2 min, recall >87% at ~50% precision |
| CUS-23 | When Downdetector warns of an outage, some hear it crying wolf (NYT, republished 2026-11-22) | Michael Levenson / The Star | https://www.thestar.com.my/tech/tech-news/2026/11/22/when-downdetector-warns-of-an-outage-some-hear-it-crying-wolf | 2026-12-07 | Baseline-relative spikes; "mirror of consumer perception"; false positives |
| CUS-24 | The One Number You Need to Grow, HBR Dec 2003 | Frederick F. Reichheld | https://hbr.org/2003/12/the-one-number-you-need-to-grow | 2026-12-07 | Origin of NPS claim |
| CUS-25 | Measuring your Net Promoter Score | Bain & Company | https://www.netpromotersystem.com/about/measuring-your-net-promoter-score/ | 2026-12-07 | NPS question, scale, calculation |
| CUS-26 | A Longitudinal Examination of Net Promoter and Firm Revenue Growth, J. Marketing 71 (2007) | Keiningham, Cooil, Andreassen, Aksoy | https://research.hub.ku.edu.tr/entities/publication/6c8605c0-154e-4020-bcd9-2e7e3e1f1550 | 2026-12-07 | Failure to replicate NPS superiority (abstract) |
| CUS-27 | Report: Customer Churn Rate (help centre, updated 2026-11-19) | ChartMogul | https://help.chartmogul.com/hc/en-us/articles/203359321 | 2026-12-07 | 6–7% monthly churn under $10 ARPA, 1–2% at $500+ |
| CUS-28 | Failed payment recovery: a data-based strategy (2026-04-30) | Matthew Calhoun / Recurly | https://recurly.com/blog/failed-payment-recovery-data-based-strategy/ | 2026-12-07 | Involuntary churn 20–40% of total; 90% of recoveries within 10 days |
| CUS-29 | Slack waters down cloud SLA after $8.2 million payout (2019-09-05); Slack SLA page (effective 2024-07-11) | Jonathan Dame / TechTarget; Slack | https://www.techtarget.com/searchunifiedcommunications/news/252470248/Slack-waters-down-cloud-SLA-after-82-million-payout | 2026-12-07 | 100× → 10× credits, affected customers only; current page: effort-based, planned-downtime exclusion (https://slack.com/intl/en-au/terms/service-level-agreement) |
| CUS-30 | Cutting Corners and Working Overtime: Quality Erosion in the Service Industry, Management Science 47(7) 2001 | Rogelio Oliva, John D. Sterman | https://ideas.repec.org/a/inm/ormnsc/v47y2001i7p894-914.html | 2026-12-07 | Capacity imbalance → permanent quality erosion and revenue loss (abstract) |
| CUS-31 | Business Dynamics: Systems Thinking and Modeling for a Complex World (McGraw-Hill 2000) | John D. Sterman | https://mitmgmtfaculty.mit.edu/jsterman/business-dynamics/ | 2026-12-07 | Stock-and-flow method; S-shaped growth (book not opened) |
| CUS-32 | 15.871 Introduction to System Dynamics, Assignment 4 (Fall 2013) | MIT OpenCourseWare | https://ocw.mit.edu/courses/15-871-introduction-to-system-dynamics-fall-2013/660f170f78a6df6cb9008ffd4ebe1e99_MIT15_871F13_ass4.pdf | 2026-12-07 | Ch. 9 structure: potential adopters/adopters, advertising and WOM flows (via search summary) |
| CUS-33 | OpenRCT2 `src/openrct2/entity/Guest.cpp` (develop branch) | OpenRCT2 contributors | https://github.com/OpenRCT2/OpenRCT2/blob/develop/src/openrct2/entity/Guest.cpp | 2026-12-07 | happiness/target slew ±4, idle drift to 127, need penalties, leave flag and "go home" thought |
| CUS-34 | OpenRCT2 `src/openrct2/world/Park.cpp` (develop branch) | OpenRCT2 contributors | https://github.com/OpenRCT2/OpenRCT2/blob/develop/src/openrct2/world/Park.cpp | 2026-12-07 | Park rating from happy share and ride uptime; guest generation probability from rating, crowding and price |
