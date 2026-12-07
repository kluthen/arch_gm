# SRE and High Availability: Fundamentals for arch_gm

Site Reliability Engineering (SRE) runs production services with software
engineering: reliability is stated as numeric targets (SLOs), the unreliability
users tolerate becomes a budget that pays for change (the error budget), and
manual operations work (toil) is capped and automated away. High availability
(HA) is a property of a system, reached by removing single points of failure
(redundancy), detecting failure fast (observability), recovering fast
(failover, rollback, restores) and stopping failures from spreading (timeouts,
backoff, circuit breakers, bulkheads, load shedding). This document gives the
vocabulary, formulas and typical numbers arch_gm can reuse; each topic ends with
a "Game relevance" line. Citations are inline ([SRE-01] etc.), sources at the
end; statements with no single authoritative source are marked *(industry usage)*.

---

## 1. Roles and vocabulary

### 1.1 Who does what

| Role | What it is | Key idea |
|---|---|---|
| **SRE (Site Reliability Engineer)** | "What happens when you ask a software engineer to design an operations team" [SRE-01]. SREs are software engineers who build systems to replace manual operations. | Operational work is capped at **50%** of each SRE's time; the rest goes to engineering that reduces future toil [SRE-01][SRE-04]. Reliability is managed through SLOs and error budgets. |
| **DevOps** | A philosophy and culture, not a single job: no more silos, accidents are normal, change should be gradual, tooling and culture are interrelated, measurement is crucial [WB-05]. | Google frames it as **"class SRE implements interface DevOps"**: DevOps is the interface (principles), SRE one concrete implementation (role + practices) [WB-05]. A "DevOps engineer" title is vaguer. |
| **Platform engineer** | Builds and runs an internal platform: "an integrated collection of capabilities defined and presented according to the needs of the platform's users" (the users are product teams) [CNCF-01]. | "An essential goal of a platform is to reduce the cognitive load on product teams" [CNCF-01]. Platform teams own the interfaces to and experience of those capabilities. |
| **Solutions architect** | *(industry usage)* Designs a system for a business need: picks components, cloud services, data stores, integration patterns, and the trade-offs between cost, performance and reliability. Usually design-time, often customer- or project-facing. | Decides *what* to build; SRE/platform teams keep it running. |
| **Infrastructure architect** | *(industry usage)* Designs the underlying compute, network, storage, regions and connectivity that applications run on. | Narrower scope than a solutions architect, deeper on hardware/network/cloud topology. |

**High availability is a property, not a role**: a system is "available for
use" a high share of the time [AWS-02], relative to a stated target; every role
above contributes to it.

### 1.2 Toil

Toil is "the kind of work tied to running a production service that tends to
be manual, repetitive, automatable, tactical, devoid of enduring value, and
that scales linearly as a service grows" [SRE-04]. All six traits matter:
manual, repetitive, automatable, tactical (interrupt-driven), no enduring
value (the service is in the same state afterwards), and grows with traffic or
user count. Google targets toil below 50% of each SRE's time [SRE-04].
Examples: restarting a crashed server by hand, manually rotating logs,
manually provisioning a server for each new customer. Not toil: writing the
automation that does it, or a one-off design review.

**Game relevance.** Model the player's "ops time" as a finite weekly budget.
Each manual action (restart, restore, scale by hand) costs ops time that grows
with customer count; buying automation (autoscaling, auto-failover, runbook
automation) converts recurring toil into a one-time cost. A "toil > 50%"
warning can slow the player's ability to build new features.

---

## 2. SLI, SLO, SLA and error budgets

### 2.1 Definitions

- **SLI (Service Level Indicator)**: "a carefully defined quantitative measure
  of some aspect of the level of service that is provided" [SRE-03]. Best
  expressed as a ratio: **SLI = good events / valid events** (0% = nothing
  works, 100% = nothing broken) [WB-01].
- **SLO (Service Level Objective)**: "a target value or range of values for a
  service level that is measured by an SLI" [SRE-03]. Example: "99.9% of
  requests succeed over a rolling 28 days".
- **SLA (Service Level Agreement)**: "an explicit or implicit contract with
  your users that includes consequences of meeting (or missing) the SLOs they
  contain" [SRE-03]. Test: if missing the target has no explicit consequence
  (refund, credit, penalty), it is an SLO, not an SLA [SRE-03]. SLAs are
  normally looser than internal SLOs so the team reacts before money is owed.

An SLI has a **specification** (what matters to users, e.g. "home page loads
in < 100 ms") and one or more **implementations** (how it is measured: server
logs, synthetic probers, in-browser JavaScript), each trading quality,
coverage and cost [WB-01].

### 2.2 Good SLIs (the SLI menu) [WB-01][SRE-03]

| System type | SLI | Definition |
|---|---|---|
| Request-driven (API, web) | **Availability** | share of valid requests served successfully |
| | **Latency** | share of requests faster than a threshold (e.g. 90% < 450 ms, 99% < 900 ms) |
| | **Quality** | share of responses served undegraded (for services that degrade gracefully) |
| Pipeline / batch | **Freshness** | share of data updated more recently than a time threshold |
| | **Correctness** | share of input records producing correct output |
| | **Coverage** | share of data/records processed (in a time window for streams) |
| Storage | **Durability** | share of written records that can later be read |

Latency should be expressed as **percentiles**, not averages: computing
latency distributions are skewed, "we cannot assume that the mean and the
median are the same—or even close to each other" [SRE-03]; a high percentile
(p99, p99.9) shows "a plausible worst-case value" [SRE-03]. Worked example from
the Workbook: an API measured over four weeks at 97.123% success, p90 = 432 ms,
p99 = 891 ms led to proposed SLOs of 97% availability, 90% < 450 ms,
99% < 900 ms [WB-01]. Different SLOs per customer tier are common (e.g.
99.99% premium, 99.9% free) [WB-01].

**100% is the wrong target.** Users cannot perceive the gap between very high
levels because less reliable components (their phone, their ISP, whose
background error rate is 0.01% to 1%) dominate their experience, and each extra
nine costs more money and slower delivery [SRE-02]. Example: for a service
earning $1M, going from 99.9% to 99.99% is worth about $900; spending more than
that on the extra nine does not pay [SRE-02]. Google even deliberately took its
Chubby lock service down when it ran too far above its SLO, so that other teams
would not build unjustified hard dependencies on it [SRE-03].

### 2.3 Availability formulas

- **Time-based**: availability = uptime / (uptime + downtime), equivalently
  "available for use time / total time" [AWS-02][SRE-02].
- **Request-based (aggregate)**: availability = successful requests / valid
  requests [SRE-02][AWS-02]. Preferred when a system is rarely fully down but
  often partially degraded [SRE-02]. AWS measures it over 1- or 5-minute
  periods and counts a period with no requests as 100% [AWS-02].

### 2.4 Error budget

**Error budget = 1 − SLO** [SRE-01][WB-01]. A 99.9% SLO over 3 million
requests allows 3,000 failures [WB-01]; over 30 days it allows 43.2 minutes of
full downtime [SRE-10]. With 2.5M requests/day and a 99.99% daily target, 250
errors are allowed [SRE-02]. The budget is jointly owned by product and SRE:
while budget remains, releases proceed; when it is spent, releases slow or
stop until reliability recovers [SRE-02]. It turns "dev wants speed, ops wants
stability" into a shared, measurable quantity.

### 2.5 Error budget policy (Google Workbook example) [WB-03]

- Within SLO: release normally.
- Budget exceeded over the preceding **4-week** window: "halt all changes and
  releases other than P0 issues or security fixes" until back within SLO.
- Any single incident consuming **> 20%** of the 4-week budget requires a
  postmortem with at least one P0 action item.
- A single class of outage consuming > 20% of a quarter's budget gets a P0 item
  in next quarter's planning.
- Exemptions: causes outside the team's control (company-wide network event,
  load testers consuming budget).
- Disagreement escalates to the CTO.
- Stated goal: protect customers from repeated misses; explicitly **not** a
  punishment.

### 2.6 Burn rate and multiwindow alerting [WB-02]

**Burn rate** = "how fast, relative to the SLO, the service consumes the error
budget". Burn rate 1 spends exactly the whole budget by the end of the SLO
window; burn rate 14.4 on a 30-day window exhausts it in about 50 hours
(720 h / 14.4).

Formula: budget consumed = burn rate × alert window / SLO window. Recommended
starting parameters for a 99.9% SLO, 30-day window:

| Severity | Long window | Short window | Burn rate | Budget consumed |
|---|---|---|---|---|
| Page | 1 h | 5 min | 14.4 | 2% |
| Page | 6 h | 30 min | 6 | 5% |
| Ticket | 3 days | 6 h | 1 | 10% |

**Multiwindow**: an alert fires only if *both* the long window and the short
window exceed the burn rate. The long window ensures enough budget was really
burned (precision); the short window ensures the problem is still happening,
so the alert resets quickly after a fix. Guideline: short window = **1/12** of
the long window [WB-02]. The Workbook walks through six approaches, from naive
"error rate ≥ SLO threshold" up to "multiwindow, multi-burn-rate alerts", the
recommended one [WB-02].

**Game relevance.** SLOs are the natural scoring backbone: each customer
segment has an SLO (availability, p99 latency, later freshness for analytics
features), customer happiness falls when the rolling SLI drops below it, and
SLA breaches trigger cash refunds. Show an **error budget gauge**; let the
player "spend" budget on risky deploys or migrations. Implement burn-rate
alerts as an unlockable observability upgrade: without them the player only
learns of problems when customers complain (late, noisy); with them, alerts
arrive early. An error budget policy can be a player choice ("freeze features
when budget is spent") with visible trade-offs.

---

## 3. Availability math

### 3.1 The nines [SRE-10]

| Availability | Per year | Per month (30 d) | Per week | Per day |
|---|---|---|---|---|
| 90% | 36.5 days | 3 days | 16.8 h | 2.4 h |
| 95% | 18.25 days | 1.5 days | 8.4 h | 1.2 h |
| 99% ("two nines") | 3.65 days | 7.2 h | 1.68 h | 14.4 min |
| 99.5% | 1.83 days | 3.6 h | 50.4 min | 7.2 min |
| 99.9% ("three nines") | 8.76 h | 43.2 min | 10.1 min | 1.44 min |
| 99.95% | 4.38 h | 21.6 min | 5.04 min | 43.2 s |
| 99.99% ("four nines") | 52.6 min | 4.32 min | 60.5 s | 8.64 s |
| 99.999% ("five nines") | 5.26 min | 25.9 s | 6.05 s | 0.87 s |

Typical targets by application category (AWS) [AWS-02]: 99% batch/ETL jobs;
99.9% internal tools; 99.95% online commerce, point of sale; 99.99% video
delivery, broadcast; 99.999% ATM transactions, telecom. AWS advises against
excluding planned maintenance from the calculation, since users want the
service then too [AWS-02].

### 3.2 Composition

- **Series (hard dependencies)**: if a request needs A *and* B *and* C, then
  A_total = A × B × C [AWS-02]. Example from AWS: a 99.99% service with two
  99.99% hard dependencies reaches at most ~99.97% [AWS-02]. Arch_gm's starting
  app, if client edge 99.99%, server 99.9% and database 99.9%:
  0.9999 × 0.999 × 0.999 ≈ **99.79%**, about **18.4 h** of downtime per year.
  **A system is never more available than its least available hard
  dependency**; every added hard dependency lowers the ceiling.
- **Parallel (redundancy)**: with n independent redundant components each of
  availability A, A_total = 1 − (1 − A)^n [AWS-02]. Two independent 99.9%
  replicas give 1 − 0.001² = **99.9999%** [AWS-02]. Shortcut: redundant
  components with all-nine availabilities add their nines (3 + 3 = 6) [AWS-02].
- **Caveats** *(follow from the formulas' assumptions)*: parallel math assumes
  independent failures and instant failover; a shared zone, the same bad
  deploy, or a load balancer that is itself a single point of failure make the
  real gain much smaller. A **soft dependency** (failure compensated by the
  app) does not multiply into the total [AWS-02].

### 3.3 MTBF, MTTR, MTTD

- **MTBF** (mean time between failures): average uptime between failures.
- **MTTR** (mean time to recover/repair/restore; the R is ambiguous, define it
  locally): average time from failure to restored service.
- **MTTD** (mean time to detect) *(industry usage)*: average time from failure
  start to someone/something noticing. It is the first slice of MTTR:
  MTTR ≈ time to detect + time to diagnose + time to mitigate.
- **Estimate**: availability ≈ MTBF / (MTBF + MTTR) [AWS-02]. Example: MTBF
  150 days, MTTR 1 h gives ≈ 99.97% [AWS-02].
- **RTO vs MTTR**: MTTR is an average over many events; RTO is a target
  maximum for a single event [AWS-03].

**Why MTTR matters.** Halving MTTR improves availability as much as doubling
MTBF, and it is usually far cheaper: you cannot stop hardware, networks and
deploys from failing, but you can detect faster (alerting), act faster
(playbooks, automation) and roll back faster. Google reports that playbooks
improve MTTR roughly **3x** compared with improvising [SRE-01]. DevOps'
"accidents are normal" maps to SRE's "move fast by reducing the cost of
failure", which focuses on time to repair [WB-05]. Caution: Google's report
*Incident Metrics in SRE* [SRE-11] argues that MTTx averages over small numbers
of skewed incident durations are statistically noisy and a poor basis for
judging whether a process change helped.

**Game relevance.** The simulation can compute availability directly from the
topology graph (series and parallel rules) and display a "theoretical ceiling"
next to measured availability. Each component gets an MTBF (failure event
rate) and the player's tooling sets MTTD and MTTR: no monitoring means
detection only through customer complaints; alerting cuts MTTD; runbooks and
automation cut repair time. Correlated-failure events (zone outage, bad
deploy) teach why naive parallel math overestimates.

---

## 4. Resilience patterns

### 4.1 Redundancy models

| Model | Meaning |
|---|---|
| **N+1** | Capacity for peak load (N units) plus one spare, survives one failure. *(industry usage)* |
| **N+2** | Peak capacity plus two spares, survives one failure during planned maintenance of another. Google example: clusters that break at 5,000 QPS with 19,000 QPS peak need 4 clusters for load, so **6** for N+2 [SRE-06]. |
| **Active-passive** | One site/replica serves; the passive one takes over only after failover [AWS-04]. |
| **Active-active** | All sites serve traffic simultaneously; losing one shifts load to the others, so "there is no such thing as failover" in the classic sense, but survivors must absorb the extra load [AWS-04]. |
| **Hot standby** | DR sense: a full-capacity passive copy ready to take traffic (statically stable) [AWS-04]. Database sense (PostgreSQL): a standby that accepts read-only queries [PG-01]. |
| **Warm standby** | DR sense: a scaled-down but fully functional copy that can serve immediately at reduced capacity, then scales up [AWS-04]. Database sense: a standby that cannot be connected to until promoted [PG-01]. |
| **Cold standby** | *(industry usage)* Infrastructure not running; recovered by provisioning and restoring from backups. Closest AWS strategies: backup and restore, or pilot light (data replicated, core infra provisioned, app servers "switched off") [AWS-04]. |

AWS orders its four DR strategies by increasing cost and complexity and
decreasing recovery time: **backup and restore → pilot light → warm standby →
multi-site active/active** [AWS-04]. Even active/active needs backups: data
corruption replicates, so recovery point for corruption is always before the
corruption was discovered [AWS-04].

### 4.2 Failover and health checks

**Failover** moves traffic from a failed primary to a standby (automatic or
manual). AWS cautions that automatic failover on health checks should be used
carefully: a false alarm triggers real losses of availability and data, so
"manually initiated" failover with fully automated steps (one-button) is
common [AWS-04]. Promoting a non-Aurora RDS read replica "takes a few minutes";
Aurora global database can promote a secondary region in < 1 minute [AWS-04].

Health check types [AWS-08]:
- **Liveness**: is the process there (TCP accept, HTTP 200)?
- **Local**: can this server do its job (disk writable, critical processes up)?
  Failures are server-specific, so unlikely fleet-wide.
- **Dependency** ("deep"): can it reach its database, fresh config, valid
  credentials? Catches real local issues but gives **false positives when the
  shared dependency itself fails**, which can make automation remove every
  server at once.
- **Anomaly detection**: compare servers to the fleet to find outliers.

Mitigation: **fail open**, i.e. if all servers fail checks, the load balancer
sends traffic to all of them rather than none [AWS-08]. Without fail-open, a
health check on a soft dependency turns it into a hard dependency [AWS-08].

### 4.3 Timeouts

Every remote call needs a timeout [AWS-05]. Method: pick an acceptable false
timeout rate (e.g. 0.1%) and set the timeout at the matching downstream latency
percentile (p99.9) [AWS-05]. Too long: blocked threads and connections pile up
(resource exhaustion). Too short: expensive requests fail consistently
[SRE-06]. **Deadline propagation**: pass the absolute deadline down the call
chain (30 s deadline, 7 s used → 23 s left for the next call) so downstream
services stop work nobody will wait for [SRE-06].

### 4.4 Retries, exponential backoff and jitter

- Retries are "selfish": they spend more server time to raise one client's
  success chance. Fine for rare transient errors, harmful in overload [AWS-05].
- **Amplification**: retrying at every layer multiplies load. Five layers × 3
  attempts each = 3⁵ = **243x** load on the database [AWS-05]; 3 retries (4
  attempts) at 3 layers = 4³ = **64** attempts per user action [SRE-06]. Retry
  at one layer only.
- **Retry budgets**: limit retries per request and per server (e.g. 60 retries
  per minute, then fail) [SRE-06]; AWS SDKs use a local token bucket [AWS-05].
- **Exponential backoff**: wait base × 2^attempt between attempts, capped
  [AWS-06][AWS-05].
- **Jitter**: randomize the wait so clients don't retry in synchronized waves.
  "Full Jitter" (sleep = random(0, min(cap, base × 2^attempt))) used the least
  work in Brooker's simulation; un-jittered backoff was "the clear loser"
  [AWS-06]. Jittered backoff "should be considered a standard approach for
  remote clients" [AWS-06].
- **Idempotency**: only retry operations that are safe to repeat (reads, or
  writes carrying an idempotency token) [AWS-05]. Don't retry permanent errors
  (malformed requests) [SRE-06].

### 4.5 Circuit breaker [AZ-01]

A proxy around a remote call that stops calling a dependency that is likely
failing. States:
- **Closed**: calls pass; failures counted in a time window; above a threshold
  → Open.
- **Open**: calls fail immediately (or return a cached/default value); after a
  timeout → Half-Open.
- **Half-Open**: a few trial calls pass; success → Closed, any failure → Open.

Retry assumes the fault is transient; a circuit breaker assumes it is not and
protects both the caller (threads, connections) and the struggling dependency
(no retry storm) [AZ-01]. Combined use: retries go through the breaker and stop
when it is open [AZ-01].

### 4.6 Bulkhead [AZ-02]

Named after a ship hull's watertight partitions: isolate resources (connection
pools, thread pools, instances, queues) per dependency or per consumer, so one
failing dependency or one noisy client exhausts only its own partition. Azure
notes the pattern is also called **cell-based architecture** [AZ-02].
Example: separate connection pools for Service A, B, C; if A hangs, calls to B
and C continue [AZ-02]. Cost: less efficient resource use [AZ-02].

### 4.7 Load shedding, graceful degradation, rate limiting

- **Load shedding**: near overload, reject excess requests early (e.g. HTTP
  503) so the accepted ones stay fast [AWS-07][SRE-06]. Distinguish
  **throughput** (all requests) from **goodput** (requests answered correctly
  and in time to be useful) [AWS-07]. Without shedding, latency climbs past the
  client timeout and the server does work nobody receives: if median latency
  equals the client timeout, about half of requests time out [AWS-07].
  Prioritize: load balancer health pings first, humans over crawlers, later
  pages over first pages [AWS-07]. Pitfall: shedding keeps CPU low and can
  prevent CPU-based autoscaling from triggering [AWS-07].
- **Cascading failure**: failure that grows by positive feedback; e.g. cluster
  B dies, cluster A goes from 1,000 to 1,200 QPS, runs out of resources, and its
  successful throughput drops *below* 1,000 QPS [SRE-06]. Recovery may need load
  far below normal (a service that failed at 11,000 QPS may not recover at
  9,000) [SRE-06].
- **Graceful degradation**: do less work per request under stress (smaller
  cache subset, cheaper algorithm, hide optional features) and exercise the
  degraded path regularly since unused paths rot [SRE-06].
- **Rate limiting**: cap the load a client or caller may send in a time period
  (e.g. API quotas), protecting availability against spikes, DDoS or
  misconfigured clients, and capping cost [GCP-01]. Common algorithms
  *(industry usage)*: token bucket, leaky bucket, fixed and sliding window.
  Differs from shedding: rate limiting is per-client and policy-based; load
  shedding is server-side and capacity-based.

**Game relevance.** Each pattern is a purchasable upgrade with a cost and a
specific failure it neutralizes: redundancy (N+1, N+2) against node crashes;
standby tiers trade monthly cost against recovery time; health checks with
fail-open against "bad health check config empties the pool" events; timeouts
and circuit breakers against "slow dependency" events (without them, a slow DB
exhausts app threads and everything fails); jittered backoff against "retry
storm" events after a brief outage; bulkheads against "one big customer floods
the system"; load shedding and rate limiting against traffic spikes and bots.
Plot goodput vs offered load so the player sees the collapse curve.

---

## 5. Data durability

### 5.1 Backups vs replication

- **Replication** keeps live copies in sync for availability and read
  scaling. It is **not a backup**: replicated datastores copy a corrupt row or
  an accidental delete to every replica [SRE-07]. Continuous replication "may
  not protect against disaster events such as data corruption or malicious
  attack" as well as point-in-time backups [AWS-04].
- **Backup** is a point-in-time copy kept separate from the live system so you
  can go back before the damage. "No one really wants to make backups; what
  people really want are restores" [SRE-07].
- Google's defense in depth: (1) soft deletion (undo window), (2) backups and
  restores in tiers, (3) early detection through continuous data validation;
  replication supports all three but is not the recovery plan [SRE-07].
- Data loss causes: user action, operator error, application bugs,
  infrastructure defects, faulty hardware, site disasters; losses differ in
  scope (wide/narrow) and rate (sudden/creeping) [SRE-07].

### 5.2 The 3-2-1 rule [CISA-01]

Keep **3** copies of any important file (1 primary + 2 backups), on **2**
different media types, with **1** copy offsite. Cloud equivalent
*(interpretation)*: different storage service/account, different region; AWS
recommends cross-account and cross-region backup copies to survive account
compromise and regional disasters [AWS-04].

### 5.3 RPO and RTO [AWS-03]

- **RPO (Recovery Point Objective)**: "maximum acceptable amount of time since
  the last data recovery point" = how much data (in time) you may lose. Backup
  every 24 h → worst-case RPO ≈ 24 h.
- **RTO (Recovery Time Objective)**: "maximum acceptable delay between the
  interruption of service and restoration of service".
- Both are set by the business, per event, not averaged. DR objectives cover
  one-time disasters; availability measures mean resiliency over time [AWS-03].

### 5.4 Point-in-time recovery (PITR)

Restore data to any chosen moment (typically a base backup plus replayed
transaction logs). Valuable for low-grade corruption found weeks later, but
hard to provide across many datastores; Google recommends using it where
available within a tiered strategy [SRE-07]. Many managed databases offer it
(RDS, DynamoDB, Aurora) [AWS-04].

### 5.5 Restore testing

"You only know that you can recover your recent state if you actually do so"
[SRE-07]: automate end-to-end restore tests. In 2011 Gmail lost mail and Google
restored it from offline tape (GTape); because the restore had been rehearsed,
the team estimated the duration accurately and recovered over 99% of data before
the estimate [SRE-07]. AWS: "Your backup strategy must include testing your
backups" [AWS-04].

### 5.6 Synchronous vs asynchronous replication [PG-01]

| | Synchronous | Asynchronous |
|---|---|---|
| Commit | Not committed until all (or the designated) replicas commit | Primary commits, replicas follow with a delay |
| Data loss on failover | None (RPO = 0) | Recent transactions can be lost (RPO = replication lag) |
| Reads from replicas | Consistent | May be slightly stale |
| Cost | Write latency; over a slow network can "cut performance by more than half" | Minimal performance impact |

Cross-region replication is usually asynchronous; Aurora global database
typically lags under a second [AWS-04]. Multi-region writes require a
strategy: write global (one writer region), write local (conflicts resolved,
e.g. last writer wins), or write partitioned (by key) [AWS-04].

**Game relevance.** Separate events for "server dies" (replica saves you),
"bad migration corrupts data" / "operator drops a table" / "ransomware"
(only an untouched backup saves you; replicas faithfully copy the damage).
Track RPO (data lost = time since last good backup, translated into angry
customers) and RTO (time to restore). Backups that were never restore-tested
can fail at the worst moment (deterministic: a "restore drill" flag). Sync vs
async replication is a slider: latency cost vs data loss on failover.

---

## 6. Observability

### 6.1 Monitoring vs observability

- **Monitoring**: "collecting, processing, aggregating, and displaying
  real-time quantitative data about a system" [SRE-05]. **Black-box**: test
  behavior as a user sees it (probes). **White-box**: metrics exposed by the
  system's internals [SRE-05].
- **Observability**: "lets you understand a system from the outside", by
  asking questions about it without knowing its inner workings in advance
  [OTEL-01]. Monitoring answers questions you predicted; observability lets you
  investigate ones you did not.
- Monitoring output should be one of three things: **alerts** (human must act
  now), **tickets** (human must act, not urgently), **logging** (for later
  diagnosis) [SRE-01].

### 6.2 Telemetry signals [OTEL-01]

- **Metrics**: "aggregations over a period of time of numeric data" (cheap,
  good for dashboards and alerts, lose per-request detail).
- **Logs**: "a timestamped message emitted by services or other components"
  (detailed, expensive at volume).
- **Traces**: record "the path taken by a single request ... as it propagates"
  through services; made of **spans** (one unit of work each). Essential once a
  request crosses several services.

### 6.3 Methods

- **Four golden signals** (for user-facing systems) [SRE-05]:
  **Latency** (track successful and failed separately; a fast error is not
  good latency), **Traffic** (demand, e.g. requests/s), **Errors** (explicit
  5xx, implicit wrong content, or by policy e.g. slower than 1 s),
  **Saturation** (how "full" the most constrained resource is; many systems
  degrade before 100%).
- **USE method** (Brendan Gregg, for resources): "For every resource, check
  utilization, saturation, and errors" [GREGG-01]. Utilization = share of time
  busy; saturation = extra work it can't service, often queued; errors = error
  event count [GREGG-01].
- **RED method** (Tom Wilkie, for request-driven services): **Rate** (requests
  per second), **Errors** (failing requests), **Duration** (time taken)
  [RED-01]. Wilkie: USE fits hardware, RED fits services; use both as "two
  different views on the same system"; the golden signals are "basically the
  same as the RED Method, but includes saturation" [RED-01].

### 6.4 Alert on symptoms, not causes

Monitoring answers "what is broken" (symptom: users get HTTP 500s) and "why"
(cause: DB refuses connections) [SRE-05]. Page on symptoms users feel (SLO
burn, section 2.6); use cause metrics (CPU, disk, replica lag) for dashboards,
tickets and diagnosis. Cause-based paging produces noise (high CPU that hurts
no one) and misses unanticipated causes.

### 6.5 Percentiles vs averages

Averages hide the tail: a service averaging 100 ms at 1,000 req/s can still
have 1% of requests taking 5 s [SRE-05]. Collect latency as histogram buckets
(roughly exponential boundaries, e.g. 0–10, 10–30, 30–100 ms) and report
p50/p99/p99.9 [SRE-05]. Percentiles cannot be averaged across servers or time
windows *(statistical fact)*; aggregate the histograms, then compute.

**Game relevance.** Observability is the player's *fog of war*: with no
monitoring, the player sees only customer complaints, late and vague. Buying
metrics reveals golden-signal dashboards per component; logs reveal error
messages during incidents; tracing reveals which hop is slow in a multi-service
chain. Show both average and p99 latency so the player learns the average lies.
Alert quality (symptom-based, burn-rate) reduces MTTD and avoids "alert
fatigue" events where noisy pages slow response.

---

## 7. Change and incident management

### 7.1 Why change management

Roughly **70% of outages are due to changes in a live system** [SRE-01].
Mitigations: progressive rollouts, quick and accurate problem detection, and
safe rollback [SRE-01]. DevOps' "change should be gradual": small, frequent,
automated, with reliable rollback [WB-05].

### 7.2 Progressive rollouts [WB-04]

- **Canary**: "a partial and time-limited deployment of a change in a service
  and its evaluation"; canary population vs control population, compared like
  an A/B test. Keep it small (e.g. 5% of traffic): a 20% error rate in a 5%
  canary costs only ~1% overall errors. Compare canary vs control metrics
  separately (aggregates hide the canary), use at most about a dozen metrics,
  and run one canary at a time. Example duration in the Workbook: 30 minutes.
- **Blue/green**: two full environments; one serves, the other gets the new
  version, and a router switch cuts over with no downtime; rollback = switch
  back. Cost: double resources. A pure cutover is a risky before/after
  comparison unless traffic is shifted gradually.
- **Feature flags**: decouple feature launch from binary release; enable
  features one by one via configuration and disable a misbehaving one without
  a new build.
- **Rollback** returns to the last known good version; it should be fast,
  rehearsed and safe. *(industry usage)* "Roll forward" (shipping a fix) is
  slower and riskier during an incident.

### 7.3 Incident response [SRE-08]

Declare an incident if any is true: a second team is needed, the outage is
customer-visible, or it is unsolved after one hour of focused analysis.
Declare early; closing a false alarm is cheap. Roles:
- **Incident Commander (IC)**: holds the overall state, assigns work, owns
  everything not delegated.
- **Operations lead**: the only person/group changing the system.
- **Communications lead**: periodic updates to stakeholders/customers.
- **Planning lead**: longer-term support work (bugs, handoffs, tracking
  temporary changes to revert).

Keep a live shared incident document; hand off command explicitly ("You're now
the incident commander, okay?") [SRE-08].

### 7.4 Blameless postmortems [SRE-09]

A postmortem is "a written record of an incident, its impact, the actions taken
to mitigate or resolve it, the root cause(s), and the follow-up actions".
Triggers (set in advance): user-visible downtime over a threshold, **any data
loss**, on-call intervention (rollback, rerouting), resolution time over a
threshold, monitoring failure (incident found manually). Blameless: "focus on
identifying the contributing causes of the incident without indicting any
individual or team", assuming people acted in good faith on the information
they had. "Writing a postmortem is not punishment."

### 7.5 DORA metrics [DORA-01][DORA-02]

| Metric | Measures | Group |
|---|---|---|
| **Change lead time** | commit → running in production | Throughput |
| **Deployment frequency** | how often deployments happen | Throughput |
| **Failed deployment recovery time** | time to recover from a deployment that needed immediate intervention | Throughput |
| **Change fail rate** | share of deployments needing immediate intervention (rollback, hotfix) | Instability |
| **Deployment rework rate** | share of deployments that are unplanned, triggered by a production incident | Instability |

History: the four original metrics date from DORA's 2014–2015 research;
"time to restore service" (MTTR) was renamed and narrowed to *failed deployment
recovery time* in 2023 (only change-caused failures, not e.g. a data center
outage); rework rate was added as a fifth metric in 2024 [DORA-02].

**Game relevance.** Deploys are the main source of self-inflicted events: each
release carries a deterministic defect probability seeded by the GM. Without
canaries, a bad deploy hits 100% of customers; with a 5% canary plus
automated comparison, it hits 5% briefly and is rolled back. Blue/green doubles
cost during deploys but makes rollback instant; feature flags let the player
disable one broken feature instead of the whole release. Incidents can be a
mini-game where assigning an IC shortens resolution; postmortems produce
"action items" that permanently reduce a class of events. DORA metrics make a
good end-of-season report card.

---

## 8. Capacity planning basics

- **Organic growth**: natural product adoption. **Inorganic growth**:
  launches, marketing campaigns, business events [SRE-01].
- Three requirements [SRE-01]: an accurate organic forecast extending beyond
  the lead time to acquire capacity; inorganic demand incorporated into the
  forecast; regular load testing to map raw capacity (servers, disks) to
  service capacity (requests/s).
- **Headroom** *(industry usage)*: spare capacity above expected peak, to
  absorb spikes, forecast errors and the loss of components (the N+1/N+2 spare
  units are headroom for failures). Since performance degrades before 100%
  utilization [SRE-05], targets sit well below full.
- **Little's law** *(queueing theory)*: concurrent work = arrival rate ×
  time in system. Google example: 1,000 QPS at 100 ms ≈ 100 busy threads
  [SRE-06]. Queues: a queue 10x the thread count at 100 ms per request adds
  ~1 s of wait; keep queues ≤ 50% of the thread pool for steady traffic
  [SRE-06].
- **Load testing** to and beyond the breaking point: untested services "will
  fail in the least desirable way possible"; ideally goodput plateaus near full
  utilization instead of collapsing [AWS-07].
- Capacity must survive failure: when one of two active-active regions fails,
  the other must take 100% of traffic, so each needs ≥ 2x its normal load
  *(follows from active-active, [AWS-04])*. Check provider quotas in the DR
  region too [AWS-04].

**Game relevance.** The GM schedules both organic growth (smooth customer
curve) and inorganic events (marketing campaign, press mention, holiday sale)
announced with a lead time shorter or longer than provisioning time, so
planning ahead matters. Capacity costs money every tick; too little headroom
causes saturation and latency, too much wastes budget. A "load test" action
reveals each component's breaking point, otherwise hidden.

---

## 9. Glossary of commonly confused terms

| Term pair | Distinction |
|---|---|
| **Network partition vs high latency** | A partition: nodes stay up but messages between some of them are lost; high latency: messages arrive, slowly. The network model allows both delay and loss [KLEP-01], and a node waiting on a timeout cannot tell which is happening (*inference*). CAP "says nothing about latency": a CAP-"available" system may be arbitrarily slow [KLEP-01]. |
| **Proxy vs reverse proxy vs load balancer** | A (forward) proxy acts for clients and can hide their identity; a reverse proxy acts for servers and can hide theirs, used for load balancing, auth, decryption, caching [MDN-01]. A load balancer distributes requests across servers; it is often implemented as a reverse proxy (L7) but can also work at the connection level (L4) *(industry usage)*. |
| **Replication vs backup** | Replication = live synchronized copies for availability; backup = point-in-time copy for recovery. Replicas copy deletes and corruption [SRE-07][AWS-04]. |
| **Scaling up vs scaling out** | Up (vertical): bigger machine; simple, hard ceiling, still one failure point. Out (horizontal): more machines behind a load balancer; adds redundancy, needs stateless design or partitioning *(industry usage)*. |
| **Availability vs reliability vs durability** | Availability: share of time/requests the service is usable [AWS-02]. Reliability: performing its intended function correctly and consistently when expected [AWS-01] ("is the service doing what users expect?" [OTEL-01]); resilience, the ability to recover from disruptions, is its primary factor [AWS-01]. Durability: written data can later be read, i.e. not lost [WB-01]. A system can be down (unavailable) yet durable. |
| **Monitoring vs observability** | Monitoring: collect/display known quantitative data [SRE-05]; observability: understand the system from outside, including unforeseen questions [OTEL-01]. |
| **SLI vs SLO vs SLA** | SLI: the measurement; SLO: the internal target; SLA: the contract with consequences [SRE-03]. |
| **Error rate vs error budget** | Error rate: current share of failures; error budget: allowed failures over the SLO window (1 − SLO) [WB-01]. Burn rate links them [WB-02]. |
| **MTTR vs RTO** | MTTR: average over many incidents; RTO: maximum target for one event [AWS-03]. |
| **RPO vs RTO** | RPO: how much data (time) you may lose; RTO: how long you may be down [AWS-03]. |
| **High availability vs disaster recovery** | HA: mean resilience to component failures, load spikes, bugs; DR: one-time recovery from disasters (region loss, attack, major error) [AWS-03]. |
| **Active-active vs active-passive** | Both/all sites serve vs one serves and another waits for failover [AWS-04]. |
| **Hot / warm / cold standby** | Two meanings, see 4.1: DR sense (full / scaled-down / not running) [AWS-04] vs database sense (read-only queries / not connectable until promoted) [PG-01]. |
| **Failover vs failback** | Failover moves traffic to the standby; failback returns it to the repaired primary afterward *(industry usage)*. |
| **Throughput vs goodput** | All requests handled vs those answered correctly and in time to be useful [AWS-07]. |
| **Rate limiting vs load shedding vs circuit breaking** | Per-client policy cap [GCP-01] vs server dropping excess at capacity [AWS-07] vs caller stopping calls to a failing dependency [AZ-01]. |
| **Retry vs circuit breaker** | Retry expects transient faults; circuit breaker assumes persistent ones and fails fast [AZ-01]. |
| **Liveness vs dependency health check** | Process-is-up vs can-reach-dependencies; deep checks risk fleet-wide false positives [AWS-08]. |
| **Mean vs median vs percentile** | Mean is dragged by outliers and can differ widely from the median [SRE-03]; p99 shows the tail [SRE-03][SRE-05]. |
| **Canary vs blue/green vs feature flag** | Partial deploy compared to control vs full parallel environment with switch vs runtime toggle of a feature independent of deploy [WB-04]. |
| **SRE vs DevOps** | DevOps is the philosophy; SRE a concrete implementation ("class SRE implements interface DevOps") [WB-05]. |
| **Hard vs soft dependency** | Hard: its failure is your failure (multiplies availability); soft: failure compensated by the app [AWS-02]. |

---

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| SRE-01 | Site Reliability Engineering, ch. 1 "Introduction" | Ben Treynor Sloss / Google | https://sre.google/sre-book/introduction/ | 2026-12-07 | SRE definition, 50% ops cap, error budget = 1 − target, alerts/tickets/logging, playbooks ~3x MTTR, ~70% outages from changes, organic/inorganic growth, load testing |
| SRE-02 | SRE book, ch. 3 "Embracing Risk" | Marc Alvidrez / Google | https://sre.google/sre-book/embracing-risk/ | 2026-12-07 | Time-based vs aggregate availability, 100% wrong target, ISP error rates, $1M/99.99% example, 2.5M req/250 errors, error budget mechanics |
| SRE-03 | SRE book, ch. 4 "Service Level Objectives" | Chris Jones, John Wilkes, Niall Murphy, Cody Smith / Google | https://sre.google/sre-book/service-level-objectives/ | 2026-12-07 | SLI/SLO/SLA definitions, SLIs by system type, percentiles vs mean, Chubby planned outages |
| SRE-04 | SRE book, ch. 5 "Eliminating Toil" | Vivek Rau / Google | https://sre.google/sre-book/eliminating-toil/ | 2026-12-07 | Toil definition and traits, 50% target |
| SRE-05 | SRE book, ch. 6 "Monitoring Distributed Systems" | Rob Ewaschuk / Google | https://sre.google/sre-book/monitoring-distributed-systems/ | 2026-12-07 | Monitoring, white/black-box, symptoms vs causes, four golden signals, tail latency and histograms |
| SRE-06 | SRE book, ch. 22 "Addressing Cascading Failures" | Mike Ulrich / Google | https://sre.google/sre-book/addressing-cascading-failures/ | 2026-12-07 | Cascading failure, load shedding, graceful degradation, retry budgets, 4³=64 amplification, deadlines and propagation, N+2 example, queue sizing, threads example |
| SRE-07 | SRE book, ch. 26 "Data Integrity: What You Read Is What You Wrote" | Raymond Blum, Rhandeev Singh / Google | https://sre.google/sre-book/data-integrity/ | 2026-12-07 | Restores over backups, replication is not recoverability, defense in depth, loss causes, Gmail 2011 tape restore, restore testing, PITR |
| SRE-08 | SRE book, ch. 14 "Managing Incidents" | Andrew Stribblehill / Google | https://sre.google/sre-book/managing-incidents/ | 2026-12-07 | Incident roles, when to declare, live document, handoff |
| SRE-09 | SRE book, ch. 15 "Postmortem Culture: Learning from Failure" | John Lunney, Sue Lueder / Google | https://sre.google/sre-book/postmortem-culture/ | 2026-12-07 | Postmortem definition, triggers, blamelessness |
| SRE-10 | SRE book, Appendix A "Availability Table" | Google | https://sre.google/sre-book/availability-table/ | 2026-12-07 | Nines downtime table |
| SRE-11 | Incident Metrics in SRE (report) | Štěpán Davidovič / Google | https://sre.google/resources/practices-and-processes/incident-metrics-in-sre/ | 2026-12-07 | Caution on MTTx averages (title/author verified; conclusions via secondary summaries) |
| WB-01 | The Site Reliability Workbook, ch. 2 "Implementing SLOs" | Steven Thurgood, David Ferguson et al. / Google | https://sre.google/workbook/implementing-slos/ | 2026-12-07 | SLI = good/valid, SLI menu (freshness, correctness, coverage, durability), spec vs implementation, worked SLO numbers |
| WB-02 | SRE Workbook, ch. 5 "Alerting on SLOs" | Steven Thurgood et al. / Google | https://sre.google/workbook/alerting-on-slos/ | 2026-12-07 | Burn rate, 14.4/6/1 table, 1/12 short window, six approaches |
| WB-03 | SRE Workbook, "Example Error Budget Policy" | Steven Thurgood / Google | https://sre.google/workbook/error-budget-policy/ | 2026-12-07 | Release freeze, 20% postmortem threshold, CTO escalation |
| WB-04 | SRE Workbook, ch. 16 "Canarying Releases" | Alec Warner, Štěpán Davidovič / Google | https://sre.google/workbook/canarying-releases/ | 2026-12-07 | Canary definition and sizing, blue/green, feature flags |
| WB-05 | SRE Workbook, ch. 1 "How SRE Relates to DevOps" | Niall Murphy et al. / Google | https://sre.google/workbook/how-sre-relates/ | 2026-12-07 | DevOps pillars, "class SRE implements interface DevOps" |
| AWS-01 | Reliability Pillar, AWS Well-Architected Framework (introduction) | Amazon Web Services | https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/welcome.html | 2026-12-07 | Definitions of reliability and resilience |
| AWS-02 | Reliability Pillar, "Availability" | Amazon Web Services | https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/availability.html | 2026-12-07 | Availability formulas, targets by category, series/parallel math, MTBF/MTTR estimate, hard vs soft dependencies |
| AWS-03 | Reliability Pillar, "Disaster Recovery (DR) objectives" | Amazon Web Services | https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/disaster-recovery-dr-objectives.html | 2026-12-07 | RTO, RPO, RTO vs MTTR, DR vs availability |
| AWS-04 | Disaster Recovery of Workloads on AWS, "Disaster recovery options in the cloud" | Amazon Web Services | https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html | 2026-12-07 | Backup/restore, pilot light, warm standby, hot standby, active/active, failover caution, async replication, write strategies, backup testing |
| AWS-05 | Timeouts, retries, and backoff with jitter (Amazon Builders' Library) | Marc Brooker / AWS | https://builder.aws.com/content/3EumjoZascWd1oZiEgL8ORlv3qE/timeouts-retries-and-backoff-with-jitter | 2026-12-07 | Timeout selection (p99.9), selfish retries, 243x amplification, token bucket, idempotency |
| AWS-06 | Exponential Backoff and Jitter (AWS Architecture Blog, 2015) | Marc Brooker / AWS | https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/ | 2026-12-07 | Full/Equal/Decorrelated jitter comparison, jitter as standard practice |
| AWS-07 | Using load shedding to avoid overload (Amazon Builders' Library) | David Yanacek / AWS | https://builder.aws.com/content/3Eun1EEyX6p2e3VYNyRLSJzLuMV/using-load-shedding-to-avoid-overload | 2026-12-07 | Load shedding, goodput vs throughput, prioritization, load test to breaking point, autoscaling pitfall |
| AWS-08 | Implementing health checks (Amazon Builders' Library) | David Yanacek / AWS | https://builder.aws.com/content/3Ev53O39izHCtWLzp4XU6t8PC1O/implementing-health-checks | 2026-12-07 | Liveness/local/dependency checks, anomaly detection, fail open |
| AZ-01 | Circuit Breaker pattern (Azure Architecture Center) | Microsoft | https://learn.microsoft.com/en-us/azure/architecture/patterns/circuit-breaker | 2026-12-07 | Closed/Open/Half-Open states, retry vs breaker |
| AZ-02 | Bulkhead pattern (Azure Architecture Center) | Microsoft | https://learn.microsoft.com/en-us/azure/architecture/patterns/bulkhead | 2026-12-07 | Bulkhead definition, origin, connection-pool example, cell-based architecture |
| GCP-01 | Rate-limiting strategies and techniques | Google Cloud | https://docs.cloud.google.com/architecture/rate-limiting-strategies-techniques | 2026-12-07 | Rate limiting purpose (availability, cost control), quotas |
| GREGG-01 | The USE Method | Brendan Gregg | https://www.brendangregg.com/usemethod.html | 2026-12-07 | USE definitions |
| RED-01 | The RED Method: How to instrument your services | Tom Wilkie / Grafana Labs | https://grafana.com/blog/the-red-method-how-to-instrument-your-services/ | 2026-12-07 | RED definitions, RED vs USE vs golden signals |
| DORA-01 | DORA's software delivery performance metrics | DORA (Google Cloud) | https://dora.dev/guides/dora-metrics/ | 2026-12-07 | Five current metrics, throughput vs instability |
| DORA-02 | A history of DORA's software delivery metrics | DORA (Google Cloud) | https://dora.dev/insights/dora-metrics-history/ | 2026-12-07 | 2014–2015 origin, 2023 rename, 2024 rework rate |
| OTEL-01 | Observability primer | OpenTelemetry (CNCF) | https://opentelemetry.io/docs/concepts/observability-primer/ | 2026-12-07 | Observability, telemetry, reliability, metrics, logs, spans, traces |
| CNCF-01 | CNCF Platforms White Paper | CNCF TAG App Delivery | https://tag-app-delivery.cncf.io/whitepapers/platforms/ | 2026-12-07 | Platform definition, platform teams, cognitive load goal |
| PG-01 | PostgreSQL documentation, "High Availability, Load Balancing, and Replication" | PostgreSQL Global Development Group | https://www.postgresql.org/docs/current/high-availability.html | 2026-12-07 | Warm vs hot standby (DB sense), sync vs async replication trade-offs |
| CISA-01 | Data Backup Options | Paul Ruggiero / US-CERT (CISA), 2012 | https://www.cisa.gov/sites/default/files/publications/data_backup_options.pdf | 2026-12-07 | 3-2-1 backup rule |
| MDN-01 | Proxy servers and tunneling | MDN Web Docs / Mozilla | https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Proxy_servers_and_tunneling | 2026-12-07 | Forward vs reverse proxy, reverse proxy uses |
| KLEP-01 | Please stop calling databases CP or AP | Martin Kleppmann | https://martin.kleppmann.com/2015/05/11/please-stop-calling-databases-cp-or-ap.html | 2026-12-07 | Network partition, CAP and latency |
