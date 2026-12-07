# Simulation models for arch_gm

**Summary.** arch_gm needs a simulation that is deterministic, cheap enough to tick in a browser, and "wrong in the right ways": it must reproduce the intuitions an SRE learns the hard way (latency explodes near saturation, adding instances stops helping, retries turn a blip into an outage, the database is the shared bottleneck, the tail is what users feel). Almost all of these intuitions fall out of a small set of well-established models: Little's law and single/multi-server queueing (M/M/1, M/M/c, Kingman) for latency vs load; the Universal Scalability Law for "just add instances"; fan-out tail math and Apdex for user-perceived quality; speed-of-light, handshake round-trips and the Mathis formula for networks; diurnal/time-zone/flash-crowd/logistic-growth curves for traffic; and positive-feedback loops (retries, cold caches, timeouts doing wasted work) for failure dynamics, including metastable failures. This document collects formulas, sourced typical numbers, and for each a **Game relevance** line. Section 8 compares simulation techniques and *recommends* (flagged as a recommendation, not a decision) a fixed-timestep, per-node flow model with analytical queueing and decorative per-request "dots", with an optional per-request discrete-event mode for small topologies. Numbers marked *(assumption)* are game-tuning placeholders without a source; everything else is cited.

---

## 1. Queueing basics

### 1.1 Little's law
`L = λ · W` — mean number in system = arrival rate × mean time in system. Holds for any stationary, ergodic system regardless of arrival distribution, service distribution or service order [SIM-01]. Applies at any boundary: a whole service, one queue, one connection pool.

- 1,000 req/s at 200 ms mean latency ⇒ 200 requests in flight ⇒ at least 200 concurrent threads/connections/sockets somewhere.
- Rearranged as `W = L / λ`: a queue holding 500 waiting requests drained at 1,000 req/s adds 0.5 s.

**Game relevance:** core identity of the engine. Use it to derive in-flight counts (memory, connection-pool occupancy, thread usage) from throughput and latency, and to turn a backlog into added latency (`W_queue = Q / μ`). Exact, no simplification needed; it is also a good tutorial "aha" panel ("200 requests in flight, pool has 50 slots").

### 1.2 Utilization and the M/M/1 queue
Utilization `ρ = λ / μ` (arrival rate over service rate; fraction of time busy). For M/M/1 (Poisson arrivals, exponential service, one server, FCFS) [SIM-02]:

- stable only if `λ < μ` (ρ < 1); otherwise the queue grows without bound;
- mean number in system `N = ρ / (1 − ρ)`;
- mean response time `R = 1 / (μ − λ) = S / (1 − ρ)` where `S = 1/μ`;
- response time is **exponentially distributed** with rate `μ − λ`, so the p-th percentile is `R_p = −ln(1 − p) · R`: **p99 ≈ 4.6 × mean, p99.9 ≈ 6.9 × mean**.

The knee (S = 10 ms):

| ρ | R / S | mean R | p99 (×4.6) |
|---|---|---|---|
| 0.50 | 2 | 20 ms | 92 ms |
| 0.80 | 5 | 50 ms | 230 ms |
| 0.90 | 10 | 100 ms | 460 ms |
| 0.95 | 20 | 200 ms | 921 ms |
| 0.99 | 100 | 1 s | 4.6 s |

Going from 50 % to 90 % utilization multiplies latency by 5; the last 10 % multiplies it by another 10. Brendan Gregg's USE method makes the operational version of this point: "100% utilization is usually a sign of a bottleneck", "high utilization (eg, beyond 70%) can begin to be a problem", and averages hide short bursts at 100 % [SIM-26]. Real fleets sit far below the knee: Google measured average server CPU utilization over 5,000+ servers mostly between 10 % and 50 % [SIM-27].

**Game relevance:** the single most important curve to teach. Use `S/(1−ρ)` (or the M/M/c/Kingman variants below) per node per tick for queueing delay below saturation; above saturation switch to backlog accumulation (§8.3). Acceptable simplification: treat each node as M/M/c with a per-class mean service time; the exponential assumption over-states nothing important at the "intuition" level, and Kingman lets us dial variability.

### 1.3 M/M/c (pooled servers) and Erlang C
With `c` identical servers sharing one queue and offered load `A = λ/μ` erlangs (ρ = A/c), the probability an arrival must wait is Erlang C [SIM-03]:

```
P_wait = [ A^c/c! · c/(c−A) ] / [ Σ_{i=0}^{c−1} A^i/i!  +  A^c/c! · c/(c−A) ]
W_q    = P_wait · S / (c − A)          (standard M/M/c result)
R      = W_q + S
```

Computed for S = 10 ms:

| c | ρ | P_wait | W_q | R |
|---|---|---|---|---|
| 1 | 0.8 | 0.80 | 40 ms | 50 ms |
| 4 | 0.8 | 0.60 | 7.5 ms | 17.5 ms |
| 16 | 0.8 | 0.31 | 0.95 ms | 11 ms |
| 1 | 0.9 | 0.90 | 90 ms | 100 ms |
| 4 | 0.9 | 0.79 | 19.7 ms | 29.7 ms |
| 16 | 0.9 | 0.59 | 3.7 ms | 13.7 ms |

Pooling effect: at the same utilization, more servers behind one queue give much lower waiting. A big machine with 16 cores tolerates 90 % CPU far better than a 1-core VM.

**Game relevance:** model a box with N cores (or a pool of N worker threads / DB connections) as M/M/c. This is what makes "bigger instance" and "more threads" behave differently from "more instances behind a load balancer with per-instance queues" (which is c separate M/M/1 queues if the LB is random, closer to M/M/c if it is least-outstanding-requests [SIM-08 cites power-of-two-choices]). Erlang C costs O(c) per evaluation; cache per (c, ρ-bucket) if needed.

### 1.4 Kingman's formula (G/G/1 heavy-traffic approximation)
[SIM-04]:

```
E[W_q] ≈ ( ρ / (1 − ρ) ) · ( (c_a² + c_s²) / 2 ) · τ
```
`τ` mean service time, `c_a`, `c_s` coefficients of variation of inter-arrival and service times. Three factors: utilization (the knee), variability, and service time. With `c_a = c_s = 1` it reduces to M/M/1. Bursty arrivals or heavy-tailed service (`c_s = 2`) multiply waiting by 2.5× at the same ρ.

**Game relevance:** gives the game a "variability" knob per traffic source and per endpoint (batch jobs, GC pauses, cache misses mixed with hits all raise `c_s`). Use it as the waiting-time formula for single-server nodes; for multi-server nodes multiply the Erlang-C wait by `(c_a² + c_s²)/2` (Allen–Cunneen style correction; flagged as an approximation).

### 1.5 Why the tail explodes
1. Queueing: percentiles scale with the mean, which scales with `1/(1−ρ)` (§1.2).
2. Variability: Kingman's `(c_a²+c_s²)/2` term; real service times are not exponential (GC, compaction, noisy neighbours — Dean & Barroso list shared resources, daemons, maintenance activity, queueing, power limits, GC, energy management [SIM-08]).
3. Fan-out: a request is as slow as its slowest sub-request (§3.2).
4. Full queues: the SRE book example — a queue sized 10× the thread pool turns a 100 ms request into 1.1 s when the queue is full; it recommends queues ≤ 50 % of thread-pool size for steady traffic [SIM-31].

**Game relevance:** the "latency" readout per edge should show p50 and p99 separately, and p99 must react visibly earlier than p50 as load rises.

### 1.6 Open vs closed workload models
- **Open:** new requests arrive independently of completions (rate λ given from outside). Load does not drop when the system slows down. Internet traffic from many independent users.
- **Closed:** a fixed population (multiprogramming level, MPL) each issues a request, waits for the response, "thinks" for Z, repeats. Throughput self-limits: `X = N / (R + Z)` (Little's law on the loop).
- **Partly-open:** sessions arrive open; within a session requests are closed-loop.

Schroeder, Wierman & Harchol-Balter (NSDI 2006) [SIM-05]: *(i)* for a given load, mean response times are significantly lower in closed systems than in open ones; *(ii)* as MPL grows closed systems become open, but slowly; *(vii)* a partly-open system behaves like an open one when the expected number of requests per session is ≤ 5 and like a closed one when ≥ 10 (rules of thumb); *(viii)* in a partly-open system think time has little effect on mean response time.

**Game relevance:** customers of a SaaS are mostly **open** load (people don't stop clicking because your p99 is bad — and retries make it worse). Batch jobs, cron workers, and internal workers draining a queue are **closed** (fixed concurrency). Model external traffic as open arrival rates; model workers/consumers as closed loops with fixed concurrency. Important teaching point: load tests with a fixed number of virtual users (closed) under-state the knee the player will see in production.

---

## 2. Scalability laws

### 2.1 Amdahl's law
Speed-up with N workers when a fraction α of the work is serial: `C(N) = N / (1 + α(N − 1))` ⇒ ceiling `1/α`. Gunther shows Amdahl is the USL with β = 0 [SIM-06].

### 2.2 Universal Scalability Law (Gunther)
[SIM-06]:

```
C(N) = N / ( 1 + α(N − 1) + β·N(N − 1) )            relative capacity, C(N) = X(N)/X(1)
X(N) = γ·N / ( 1 + α(N − 1) + β·N(N − 1) )          absolute throughput, γ = X(1)
N*   = sqrt( (1 − α) / β )                          peak
```
- α (contention): waiting/queueing on shared resources (locks, a single DB, a leader).
- β (coherency): cost of keeping data consistent between nodes (cache invalidation, cross-node coordination, distributed locks); grows with N² pairs. Non-zero β produces **retrograde** scaling — throughput *decreases* as nodes are added [SIM-06].

Illustrative values (α = 0.05, β = 0.0005; computed):

| N | 1 | 2 | 4 | 8 | 16 | 32 | 44 (N*) | 64 | 128 |
|---|---|---|---|---|---|---|---|---|---|
| USL C(N) | 1.0 | 1.9 | 3.5 | 5.8 | 8.6 | 10.5 | 10.7 | 10.4 | 8.3 |
| Amdahl (β=0) | 1.0 | 1.9 | 3.5 | 5.9 | 9.1 | 12.5 | 14.0 | 15.4 | 17.4 |

Implications for "just add instances": (1) stateless app servers have small α, β and scale near-linearly *until* they share something; (2) everything behind them that is shared (a primary DB, a lock, a counter, a cache cluster that must stay coherent) contributes α; (3) anything requiring all-to-all coordination contributes β and makes scaling out eventually counter-productive; (4) sharding removes the shared resource and resets α/β per shard.

**Game relevance:** attach (α, β) to *shared* components and to architectural patterns rather than to app servers. E.g. N app servers writing to one DB primary: app tier α≈0; DB tier gets the full load (it is one M/M/c). Use USL explicitly for components that internally coordinate (a clustered DB, a distributed lock service, a gossip-based cache): effective capacity = `γ·C(N)`. Simplification: hand-pick (α, β) per component type and expose them as "coordination overhead" in the UI; do not fit them.

---

## 3. Latency and user satisfaction

### 3.1 Percentiles
p50 is what a typical request sees; p95/p99/p99.9 are what a heavy user sees across a session (a page load of 100 requests almost surely hits one p99). Averages hide bimodality: the SRE book example where 5 % of requests hang until a 100 s deadline exhausts a 1,000-thread pool and produces an 80.4 % error rate [SIM-31]. Percentiles must be computed from samples or from a distribution model, never averaged across nodes.

### 3.2 The Tail at Scale (Dean & Barroso, CACM 2013) and fan-out amplification
[SIM-08]:
- A server that responds in 10 ms with a p99 of 1 s: if a user request fans out to 100 such servers, **63 %** of user requests take > 1 s. With 1-in-10,000 slow responses and 2,000 servers, almost **1 in 5** user requests take > 1 s.
- General form: `P(user request slow) = 1 − (1 − p)^N` (computed: p = 1 %, N = 10 ⇒ 9.6 %; N = 100 ⇒ 63.4 %; N = 1,000 ⇒ ≈ 100 %).
- Real Google service: p99 for one random leaf, measured at the root, 10 ms; p99 for all leaves 140 ms; p99 for 95 % of leaves 70 ms — waiting for the slowest 5 % is half the total p99.
- Tail-tolerant techniques: **hedged requests** (send a second copy after the p95 expected latency: ~5 % extra load; BigTable benchmark reading 1,000 keys across 100 servers, hedging after 10 ms cut p99.9 from 1,800 ms to 74 ms with 2 % more requests), **tied requests** (enqueue on two servers, cancel the other when one starts), micro-partitioning, selective replication, latency-induced probation, good-enough/partial results, canary requests. Also cited: power-of-two-choices load balancing (Mitzenmacher) exponentially improves over random.

**Game relevance:** any "aggregator" component (API gateway calling N microservices, scatter-gather search) computes its latency as the max of children: sample or use `1 − Π(1 − p_i)` per threshold bucket. Hedging/tied requests are excellent unlockable upgrades: they trade a few % of extra load for a large tail cut, and if enabled during overload they add load at the worst time — a good lesson.

### 3.3 Apdex as "customer happiness"
Apdex Alliance (founded 2004, Peter Sevcik / NetForecast) [SIM-09]:

```
Apdex_T = ( Satisfied + 0.5 · Tolerating + 0 · Frustrated ) / Total
Satisfied: response ≤ T      Tolerating: T < response ≤ 4T      Frustrated: > 4T (and errors)
```
Example: T = 3 s, 60 satisfied, 30 tolerating, 10 frustrated ⇒ 0.75 [SIM-09]. Rating bands as published by vendors implementing the spec (IBM, AlertSite): Excellent 0.94–1.00, Good 0.85–0.93, Fair 0.70–0.84, Poor 0.50–0.69, Unacceptable 0.00–0.49 [SIM-10]. T is chosen per application.

**Game relevance:** strong candidate for the happiness panel: computable per customer segment per tick from the modelled latency distribution (`P(R ≤ T)` and `P(R ≤ 4T)` are closed-form for an exponential), maps errors/timeouts to "frustrated", gives a single 0–1 number with named bands, and different T per endpoint (e.g. T = 100 ms for an API call, 1 s for a page) teaches that SLOs are per interaction. Suggested extension *(assumption)*: churn probability per day as a function of a rolling Apdex, so bad weeks lose customers.

---

## 4. Network

### 4.1 Latency numbers
Norvig's "approximate timing" table [SIM-11]: L1 0.5 ns; branch mispredict 5 ns; L2 7 ns; mutex lock/unlock 25 ns; main memory 100 ns; send 2 KB over 1 Gbps 20 µs; read 1 MB sequentially from memory 250 µs; disk seek 8 ms; read 1 MB sequentially from disk 20 ms; packet US → Europe → US 150 ms. These are order-of-magnitude anchors (2000s hardware); SSDs have since shrunk the disk rows dramatically (EBS gp3: "single-digit millisecond latency" [SIM-25]).

### 4.2 Speed of light in fibre
Group index ≈ 1.47 ⇒ ≈ 204,000 km/s ⇒ **≈ 5 µs per km one way, ≈ 10 ms RTT per 1,000 km** before any equipment [SIM-13]. Real routes are longer than great circles and add FEC/equipment delay. HPBN: New York ↔ London over fibre is ≥ 56 ms RTT minimum [SIM-14].

### 4.3 Typical inter-region RTTs (Azure backbone, p50, page updated 2026-08) [SIM-12]

| Pair | RTT |
|---|---|
| UK South ↔ West Europe (NL) / France Central | 11 ms |
| Germany West Central ↔ West Europe | 11 ms |
| West Europe ↔ East US | 83 ms |
| France Central ↔ East US | 88 ms |
| East US ↔ West US | 67 ms |
| West Europe ↔ West US | 145 ms |
| West Europe ↔ Central India | 139 ms |
| West Europe ↔ Southeast Asia (Singapore) | 169 ms |
| West Europe ↔ Japan East | 234 ms |
| West Europe ↔ Australia East | 264 ms |
| East US ↔ Japan East | 162 ms |
| East US ↔ Southeast Asia | 224 ms |
| East US ↔ Brazil South | 118 ms |

These are backbone-to-backbone; an end user adds last-mile latency (Cloudflare cites mobile latency "as high as 200ms" [SIM-15]).

### 4.4 Handshakes: how many round trips before the first byte
- TCP three-way handshake: one full RTT before any application data [SIM-14].
- TLS 1.2 full handshake: 2 extra RTTs (1 when resuming); TLS 1.3: 1 RTT; TLS 1.3 0-RTT resumption: data in the first flight, "no additional latency cost compared to unencrypted HTTP" [SIM-15].
- TCP slow start: initial congestion window 10 segments (RFC 6928, 2013), roughly doubling per RTT; with 56 ms RTT it takes ~3 RTTs (~168 ms) to open a 64 KB window. A 64 KB fetch took 264 ms on a new connection vs 96 ms on a reused warm one (5 Mbps link) [SIM-14].
- Cold HTTPS request ≈ DNS + 1 (TCP) + 1–2 (TLS) + 1 (request) RTTs ⇒ 3–4 RTTs; EU user → US-East origin (~85 ms RTT) ⇒ ~255–340 ms before the response even starts, versus ~85 ms on a warm connection.

### 4.5 Packet loss: the Mathis formula
Mathis, Semke, Mahdavi, Ott (CCR 1997) [SIM-16]: steady-state TCP Reno throughput under light-to-moderate random loss:

```
BW ≤ (MSS / RTT) · (C / sqrt(p))        C = sqrt(3/2) ≈ 1.22 (periodic loss, every packet ACKed)
```
Computed (MSS 1,460 B, C = 1.22): RTT 20 ms — 0.01 % loss ⇒ 71 Mb/s, 1 % ⇒ 7.1 Mb/s; RTT 100 ms — 0.1 % ⇒ 4.5 Mb/s, 1 % ⇒ 1.4 Mb/s; RTT 250 ms — 1 % ⇒ 0.57 Mb/s. Throughput per connection falls with both RTT and √loss, so far-away users on lossy links feel it twice. Loss also causes head-of-line blocking in TCP (later packets wait for the retransmit) [SIM-14]. Modern congestion control (CUBIC, BBR) changes the constants; the shape (RTT and loss both hurt) is what matters here.

### 4.6 Why CDNs and edge help
Three separable effects: (1) **shorter RTT** for every handshake round trip and every slow-start doubling (moving servers closer "reduces round-trip times and speeds up TCP" [SIM-14]); (2) **TLS/TCP termination at the edge** with warm, reused connections back to origin (avoids repeated cold handshakes over the long path [SIM-14]); (3) **offload**: cache hits never reach origin (origin load = `λ·(1 − h)`, §6.4). Caveat from flash-crowd research: a large set of documents is only requested during the flash event itself, causing cache misses at its start, and some CDNs gave insufficient protection [SIM-17].

**Game relevance (§4 as a whole):** model each edge as `RTT(region_a, region_b)` from a small table (seeded from §4.3), plus per-request round-trip count (`k_RTT`: 1 for warm keep-alive, 3–4 for cold HTTPS), plus a bandwidth term `size / min(link_bw, Mathis(RTT, loss))` only for large payloads. Connection reuse, TLS 1.3, and CDN placement become concrete upgrades with visible effects on the EU/APAC customer panels. Simplification: ignore slow-start dynamics except as an extra RTT or two for cold connections; ignore congestion-control variants.

---

## 5. Traffic modelling

### 5.1 Diurnal and weekly patterns, time zones
Internet traffic follows a daily cycle tied to sleep and waking hours: low overnight, peak in the early evening at a large exchange (AMS-IX); lockdown-era UK traffic showed a "triple peak" [SIM-18]. Hourly traffic is usually lowest around 04:00–04:59 local time [SIM-42]. Weekly cycles are visible in country-level data and their sign depends on the population (Tunisia before Ramadan: weekend use 10–15 % higher than weekdays [SIM-18]; B2B/work traffic would be expected to dip at weekends instead). Global peak instants depend on where users are: Cloudflare's global peak on Cyber Monday 2024 was at 15:33 UTC [SIM-41] (European evening / US morning-midday overlap, by our reading).

A practical model per region r (local time t_r):

```
λ_r(t) = base_r · D(t_r) · W(day_r) · S(date) · G(t) · F(t)
λ(t)   = Σ_r λ_r(t)
```
D = daily shape (e.g. `1 + A·cos(2π(t_r − t_peak)/24h)` or a 24-point table), W = weekday/weekend factor, S = seasonal factor, G = growth (§5.3), F = flash events (§5.2). A B2B SaaS peaks in business hours; a consumer app in the evening. No single authoritative peak-to-trough ratio exists across services; treat amplitude A as a scenario parameter *(assumption: 2–4× peak/trough is a reasonable playable range)*.

**Game relevance:** a single-region customer base has a pronounced daily peak (capacity must cover it; nights are idle — autoscaling lesson). Adding APAC customers "fills the night" and removes the maintenance window; adding US customers to an EU-hosted service adds an evening shoulder plus 80+ ms RTT. Use precomputed 24-point tables per profile (deterministic, no `Math.cos` needed, see §8.5).

### 5.2 Seasonality and flash crowds
- Seasonal: Cyber Monday 2024 global HTTP requests +36 % year-over-year; US Cyber Monday +12 % vs the previous week; e-commerce DNS on Black Friday +18 % at 18:00 ET vs the previous week [SIM-41].
- Flash crowds (slashdot effect): sudden surge of *legitimate* traffic to one site, distinguishable from DoS because many previously seen client clusters appear, and because a large set of documents is accessed only during the event, causing cache misses at the start [SIM-17].
- Model: `F(t) = 1 + M · ((t − t0)/τ_rise clipped to [0,1]) · exp(−(t − t0)/τ_decay)` with multiplier M, short rise, longer decay *(shape is a modelling choice; M, τ are scenario parameters)*. Flash crowds should also shift the request mix toward a few hot endpoints/objects and lower cache hit ratio initially.

**Game relevance:** the LLM game master's main lever. Seasonal events are scheduled multipliers; flash crowds are short, steep, and hit cold content. Deterministic because they are scheduled events with seeded parameters.

### 5.3 Growth curves
- Linear: `N(t) = N0 + k·t` (organic sales-led growth).
- Exponential: `N(t) = N0·e^{rt}` (viral phase; doubling time ln2/r).
- Logistic / S-curve: `N(t) = K / (1 + ((K − N0)/N0)·e^{−rt})` — exponential early, saturating at market size K.
- Bass diffusion (Bass 1969) [SIM-19]: `f(t)/(1 − F(t)) = p + q·F(t)`, closed form `F(t) = (1 − e^{−(p+q)t}) / (1 + (q/p)·e^{−(p+q)t})`; p = innovation (advertising), q = imitation (word of mouth); reported averages p ≈ 0.03 (range 0.01–0.03), q ≈ 0.38 (0.3–0.5), t in years.

**Game relevance:** the campaign arc (10 customers → thousands) is a Bass/logistic curve in game time; marketing events bump p, viral features bump q, bad Apdex lowers q (word of mouth is negative). Compress years into game hours.

### 5.4 Request mix per endpoint
- Reads dominate: Facebook "users consume an order of magnitude more content than they create" [SIM-21]; Facebook memcached traces show a GET:SET ratio of 30:1 [SIM-20], with large variation across pools (one pool was write-dominated) [SIM-20].
- Popularity is skewed: web request popularity is Zipf-like `P(i) ∝ 1/i^α` with α < 1 (proxy traces ≈ 0.57–0.67 in the authors' technical report) [SIM-22]. Skew is what makes caches work, and also what makes hot keys / hot shards.
- Heavy vs light endpoints: per-endpoint service time differs by orders of magnitude (cached GET vs search vs report export vs upload) *(assumption: model 3–6 endpoint classes per scenario, each with its own CPU ms, DB queries, payload size, cacheability)*.

### 5.5 Per-customer usage profiles
Customers are not identical: per-customer request rate should be heavy-tailed (a few "whale" tenants generate a large share of load; this is the noisy-neighbour setup in §7.7) *(assumption: draw each customer's weight from a seeded Zipf or log-normal)*. Each customer has a home region (latency, time zone), a profile (interactive / API integration / batch), and its own Apdex.

**Game relevance (§5.4–5.5):** traffic is a matrix `customers × endpoints`, aggregated per tick into per-endpoint-class arrival rates per entry point. The GM can introduce a whale customer, a new API integration that polls every second, or a report endpoint that scans the DB.

---

## 6. Resource models

### 6.1 CPU time per request
CPU utilization of a node = `Σ_class λ_class · cpu_ms_class / (cores · 1000)`. Service time is CPU time plus blocking time (DB calls, downstream calls). Only CPU time consumes cores; blocking time consumes threads/connections/memory (Little's law). *(assumption: typical teaching values — 1–5 ms CPU for a cached API call, 10–50 ms for a template render, 100 ms+ for heavy endpoints.)* CPU saturation increases in-flight requests and missed deadlines; JVM services can enter a "GC death spiral" where less CPU means more GC means less CPU [SIM-31].

### 6.2 Memory per connection and per request
- Memory = baseline + `in_flight × mem_per_request` + `open_connections × mem_per_connection` + cache size.
- PostgreSQL: with proper configuration (huge pages) per-connection overhead is below 2 MiB; memory is not the main limit — snapshot computation is: one active connection dropped from 33,457 TPS to 14,496 TPS with 10,000 idle connections (and to 6,049 with 10,000 mostly-idle ones) [SIM-24].
- Memory exhaustion is a cascade trigger (OOM kill → restart → cold cache, §7.5) [SIM-31].

### 6.3 Connection pools and the DB as shared bottleneck
- A connection pool is an M/M/c with c = pool size placed *in front of* the DB; requests that cannot get a connection queue in the app.
- PostgreSQL starting point for active connections: `(core_count × 2) + effective_spindle_count`; Oracle demo: pool reduced from 2,048 to 96 connections cut response time from ~100 ms to ~2 ms [SIM-23]. Deadlock-free minimum when a thread holds several connections: `Tn × (Cm − 1) + 1` [SIM-23].
- Adding app servers multiplies total pool size (`instances × pool`) against one DB — a classic way to *create* the DB bottleneck while "scaling".

**Game relevance:** the DB box has (cores, max_connections, IOPS) gauges; total connections from all app instances is shown on the DB edge. Too few connections ⇒ app-side queueing; too many ⇒ DB contention penalty (model as USL α/β on the DB with N = active connections).

### 6.4 Cache hit ratio
Backend load `λ_backend = λ · (1 − h)`. Going from 90 % to 95 % hit ratio halves backend load; from 99 % to 98 % doubles it. Mean latency `= h·t_hit + (1 − h)·(t_hit + t_miss)`. Hit ratio depends on cache size vs working set and on popularity skew (Zipf, §5.4) [SIM-22]. The danger: when the cache provides *capacity*, not just latency, losing it is an outage. The metastable-failure literature's example: a DB handling 300 RPS behind a 90 %-hit cache serves 3,000 RPS; a cache failure overwhelms the DB [SIM-34].

**Game relevance:** caches are the most powerful and most dangerous upgrade. Hit ratio should be a function of (cache size / working set, skew, warmth) and drop on deploy/restart/flash crowds. *(assumption: use `h = min(h_max, f(size/working_set))` with a warm-up time constant.)*

### 6.5 Disk IOPS and storage growth
- AWS EBS gp3: baseline 3,000 IOPS and 125 MiB/s included, up to 80,000 IOPS / 2,000 MiB/s provisioned, single-digit ms latency. gp2: 3 IOPS per GiB (min 100, max 16,000), small volumes burst to 3,000 IOPS on I/O credits (5.4 M credit cap ≈ 30 min of burst) [SIM-25]. Burst credits are a nice delayed-failure mechanic: fine for weeks, then slow at the worst moment.
- Disks queue earlier than CPUs: Gregg notes disks become prone to queueing beyond ~70 % utilization because operations cannot be interrupted [SIM-26].
- Storage grows with writes: `storage(t) = ∫ write_rate · bytes_per_write dt` minus retention/compaction *(assumption)*. Disk full is a hard failure; growing tables also raise per-query cost if indexes are missing (a GM event: "a query without index on a table that just crossed 10 M rows").

**Game relevance:** gauges per box = CPU %, RAM %, disk-used %, IOPS %; each derived from per-class costs × rates, so the player can see which resource saturates first (USE method framing [SIM-26]).

---

## 7. Failure dynamics worth simulating

All of these are **positive feedback loops**: "A cascading failure is a failure that grows over time as a result of positive feedback" [SIM-31]. They need state carried across ticks.

### 7.1 Retry storms
- Layered retries multiply: three layers each making 4 attempts ⇒ 4³ = 64 attempts on the DB per user action [SIM-31]; AWS: five layers with three retries each ⇒ 243× database load, "making it unlikely to ever recover" [SIM-28]. Generic: `amplification = Π_layers (1 + r_layer)` in the worst case.
- Retries keep an overloaded backend overloaded and delay recovery after the trigger is gone [SIM-28, SIM-31].
- Mitigations with numbers: retry at a single layer; exponential backoff with jitter; local token-bucket retry limiting (in the AWS SDK since 2016) [SIM-28]; Google per-request cap of 3 attempts plus a per-client retry budget of 10 %, which cuts worst-case growth from just below 3× to about 1.1× [SIM-32]; client-side adaptive throttling that starts rejecting locally once `requests ≥ K × accepts` over 2 min, K = 2 preferred [SIM-32].

**Game relevance:** offered load per tick = fresh load + retries generated by last tick's failures/timeouts × policy. Policies (retries, backoff, budget, jitter) are player-tunable per edge.

### 7.2 Timeouts and wasted work
Client timeout below server latency ⇒ server finishes work nobody waits for ("a tree falling in the forest"); if median latency equals the timeout, ~half the requests time out [SIM-29]. Timeouts are usually set at a downstream latency percentile matching an acceptable false-timeout rate (AWS example: 0.1 % ⇒ p99.9) [SIM-28]. Deadline propagation lets downstream services drop doomed work [SIM-31].

**Game relevance:** goodput vs throughput is the key metric: `goodput = completions with latency ≤ timeout`. CPU spent on timed-out requests is shown as waste.

### 7.3 Thundering herd
Many clients miss on the same key or retry at the same instant. Facebook leases: for a set of herd-prone keys over a week, peak DB query rate 17K/s without leases vs 1.3K/s with leases [SIM-21]. Synchronized timers/cron jobs and un-jittered backoff produce the same spikes; AWS recommends jitter for timers and periodic jobs too [SIM-28].

**Game relevance:** a cache-expiry event on a hot key, or all clients reconnecting after an LB restart, produces a spike of `N_clients` simultaneous requests in one tick; request coalescing/leases and jitter are upgrades.

### 7.4 Cascading failure and overload
Overload of one cluster shifts its traffic to others: SRE example frontend at 1,000 QPS absorbs a failed cluster's share, reaches 1,200 QPS, and its successful throughput falls well below 1,000 [SIM-31]. Recovery needs a load *well below* capacity: with a 10,000 QPS limit and only 10 % of servers healthy, load must drop to about 1,000 QPS to stabilize [SIM-31]. Resource exhaustion chain: CPU → latency → more in-flight → memory → GC → health checks fail → instance removed → remaining instances more loaded [SIM-31].

### 7.5 Cold caches after restart
New, restarted or returned clusters start with empty caches; JIT warm-up slows early requests; services that depend on a cache for capacity are vulnerable; ramp load slowly [SIM-31]. Facebook's Cold Cluster Warmup (fill from a warm cluster instead of the DB) brings a cold cluster back to full capacity in "a few hours instead of a few days"; Gutter (≈ 1 % of memcached servers) cuts client-visible failures by 99 % and its hit rate exceeds 35 % within 4 minutes of a server failure [SIM-21].

**Game relevance:** every restart, deploy or autoscale-out sets the node's cache warmth to 0 and its JIT/connection warmth low; warmth recovers with a time constant proportional to traffic. Restarting the cache to "fix" a problem is a trap the game should spring.

### 7.6 Metastable failures
Bronson, Aghayev, Charapko, Zhu (HotOS 2021) [SIM-33]: a system can be **stable**, **vulnerable** (running at high load efficiently, often thanks to an optimization such as a cache or retries) or **metastable** (permanent overload with ultra-low goodput). A **trigger** (load spike, bug, cache loss) pushes it from vulnerable to metastable; a **sustaining effect** (work amplification — retries, cache misses, GC from long queues) keeps it there after the trigger is gone. Fixes are usually load shedding, reboots, or policy changes. Huang et al. (OSDI 2022) studied 21 public incidents: retry policy was the most common sustaining effect (> half); ~45 % of triggers were engineer errors and ~35 % load spikes; outages lasted 1.5–73.5 h, most commonly 4–10 h; direct load shedding was used in > 55 % of cases [SIM-34]. Twitter example: queue backlog ⇒ more GC ⇒ slower jobs ⇒ longer queue; success rate stayed below SLO after load was reduced, until restart [SIM-34].

**Game relevance:** the flagship lesson. The engine must have hysteresis: the same offered load must be able to correspond to two different steady states (healthy vs collapsed) depending on history. This emerges for free if retries, cache warmth, timeouts and GC-from-memory-pressure feed back into next tick's load and service rate. Test scenario: 90 %-hit cache in front of a DB sized for 300 RPS, total 2,500 RPS, cache restart at t0.

### 7.7 Overload, load shedding, admission control
Reject excess early so accepted requests stay fast; goodput should plateau near full utilization instead of collapsing; rejections must be cheap; prioritize health checks, human over crawler traffic, in-quota over over-quota, and "finish" requests over "start" requests; spillover (fast fail) beats surge queues; LIFO can help; keep shed requests out of latency metrics (shedding 60 % can make median latency look great); shedding at the same CPU threshold as autoscaling can prevent scale-out [SIM-29]. SRE criticality classes: CRITICAL_PLUS, CRITICAL, SHEDDABLE_PLUS, SHEDDABLE [SIM-32]. Rejecting is not free: for a simple RAM lookup it is "almost equally expensive" as serving [SIM-32].

**Game relevance:** per node, a max-in-flight or queue-length limit; requests beyond it get a 503 at cost `ε` CPU; priority classes shed in order. Shows the goodput curve: no shedding ⇒ collapse; shedding ⇒ plateau.

### 7.8 Noisy neighbours (multi-tenancy)
One tenant's spike degrades everyone; AWS enforces quotas per tenant/workload with token buckets (two chained buckets: slow-refill/large-burst + fast-refill/small-burst), returns HTTP 429 for rate-exceeded, and lends unused capacity [SIM-30]. Example: client A limited to 1,000 TPS on a 10,000 TPS service serving 5,000 TPS; A spikes from 500 to 3,000 TPS — strict enforcement rejects 2,000 TPS even though capacity exists [SIM-30]. Infrastructure noisy neighbours (shared hosts, shared disks) are also a named source of tail latency [SIM-08].

**Game relevance:** per-customer token buckets as an upgrade; a whale customer event; "shared host" boxes with random service-time inflation drawn from the seeded RNG.

---

## 8. Simulation technique

### 8.1 Options

| | Per-request discrete-event (DES) | Fixed-timestep fluid/flow | Per-request agent, fixed tick |
|---|---|---|---|
| State | event queue (priority queue by time); each request an object | per node/class: rates, backlog, warmth, gauges | each request an object, moved each tick |
| Cost | O(events · log events); ∝ request rate × hops | O(nodes × classes) per tick, independent of rate | O(requests in flight) per tick |
| Tails, percentiles | measured from samples (exact for the model) | from analytical distributions (approximate) | measured but quantized by tick |
| Overload / backlog | natural | `Q += (λ − μ)·dt`, clamp ≥ 0 | natural |
| Scales to 10⁵–10⁶ req/s in browser | no (must sample/scale down) | yes | no |
| Determinism | easy with seeded RNG + stable tie-breaking | easy (no RNG needed except events) | easy |
| Teaching fidelity | highest (emergent tails, real queues) | good for means, knees, feedback loops; tails need formulas | medium |

- **DES concepts (SimPy):** an environment owns simulated time; processes are generators that yield events (timeouts, resource requests) and are suspended until the event fires; `run(until=…)` advances time event to event [SIM-35]. Time jumps, it does not tick.
- **Breakscale** (MIT, TypeScript/React): per-request DES in the browser, "Runs are deterministic: the same seed and topology replay identically"; service time = mean + coefficient of variation sampled from a gamma distribution; requests beyond `instances × capacity` wait in a FIFO, beyond the queue limit are shed; services hold their slot while waiting on downstream calls; timed-out requests keep consuming downstream capacity; percentiles from a ring buffer of completed requests [SIM-36].
- **Server Survival** (MIT, vanilla JS + Three.js): game-first; 7 traffic types with per-type destinations, RPS multiplying at time milestones, DDoS waves, per-service capacity/queues, autoscale at 70 %/30 %, circuit breakers at 50 % error rate, health degradation under load [SIM-37]. Its internal tick model is not documented.
- **Fixed timestep (game-loop practice):** advance the simulation in fixed dt steps from an accumulator; "the renderer produces time and the simulation consumes it"; behaviour stays stable and identical regardless of frame rate; render interpolates between states [SIM-38].

### 8.2 Recommendation (proposal, not a decision)
**A fixed-timestep, per-node flow model ("fluid" core) with analytical queueing for latency distributions, decoupled decorative dots, and an optional per-request DES "inspection mode" for small topologies.** Justification:

1. **Scale range.** The campaign goes from 10 customers to large fleets; DES cost grows with request rate and would force sampling (which reintroduces approximation anyway). Flow cost depends only on topology size.
2. **The lessons are mostly about means, knees and feedback**, which flow models capture: utilization → `1/(1−ρ)` latency, backlog accumulation above saturation, retries/timeouts/cache-warmth as state carried between ticks (hysteresis ⇒ metastability).
3. **Tails via formulas.** Per node, M/M/c (+ Kingman variability factor) gives a waiting-time distribution; p50/p99 from the exponential/Erlang-C tail; fan-out via `1 − Π(1 − p_i)`; Apdex via `P(R ≤ T)`, `P(R ≤ 4T)`. Path latency percentiles: sum of means plus a combined tail *(approximation; percentiles don't add — acceptable if documented, or use a small fixed-bucket histogram per path convolved per hop)*.
4. **Determinism is easier**: the only randomness is scheduled events and per-node jitter, drawn from one seeded PRNG in a fixed order.
5. **Visual layer.** Dots are spawned at a rate proportional to `log(flow)` and travel at a speed proportional to latency; they are *not* the simulation, so they can be thinned freely.
6. **DES inspection mode.** For small topologies (≤ ~1,000 req/s *(assumption)*), a per-request DES like Breakscale's can run the same topology to show real queues and to validate the flow model's formulas in tests (CI: flow model percentiles within tolerance of DES).

Main risk: the flow model's tail percentiles are formula-derived, so an expert may spot cases where they are optimistic (correlated slowdowns, bimodal service). Mitigation: per-class histogram buckets instead of a single exponential, and the DES cross-check.

### 8.3 Sketch of one tick (dt = e.g. 1 s of game time *(assumption)*)
```
for each entry point, class c:   λ_c = traffic(t) [§5] + retries_from_last_tick [§7.1]
propagate rates along edges (routing weights, cache: λ_miss = λ·(1−h))     # topological order
for each node n:
    μ_n     = cores·1000/cpu_ms  (and pool/IOPS limits; min of resources)   # §6
    ρ_n     = λ_n / μ_n
    if ρ_n < 1 and Q_n ≈ 0:  W_n = MMc_wait(c, ρ_n) · kingman_factor
    else:                    Q_n = max(0, Q_n + (λ_n − μ_n)·dt);  W_n = Q_n / μ_n   # Little
    shed  = admission_control(Q_n, limits)                                  # §7.7
    R_n   = W_n + S_n + downstream_latency(n)
    timeouts_n = λ_n · P(R_n > timeout)  → wasted work, retries for next tick
    update warmth (cache h, JIT), memory = base + in_flight·m (Little), GC penalty
compute goodput, p50/p99 per path, Apdex per customer segment, gauges
apply GM-scheduled events whose time ≤ t
```

### 8.4 Fluid caveats
Below saturation the flow model returns steady-state formulas instantly; real queues take time to reach steady state. Above saturation the fluid backlog is exact in the mean but has no variance. For teaching this is acceptable; smoothing ρ over a few ticks avoids flicker.

### 8.5 Determinism in the browser
- `Math.random()` cannot be seeded; use a small seeded PRNG: xoshiro128** / xoshiro128++ (32-bit, suitable for JS integer ops), seeded via SplitMix [SIM-40]. One PRNG stream per subsystem (traffic, failures, jitter) so adding a box does not shift every other draw.
- MDN: many `Math` functions have implementation-dependent precision; "different browsers can give a different result" and even the same engine on another OS/architecture [SIM-39]. Basic IEEE-754 double arithmetic (+ − × ÷) is deterministic; avoid `Math.exp/log/pow/sin/cos` in the simulation core, or replace them with own polynomial/table implementations (precomputed diurnal tables, `−ln(1−p)` for the handful of percentiles needed as constants: ln 100 = 4.605, ln 1000 = 6.908).
- Fixed dt, fixed iteration order (stable sort of nodes/edges by id), no dependence on frame rate or wall-clock [SIM-38]. Store GM-scheduled events as data `(t, type, params)` so a run = seed + topology + event log, replayable and diffable.

---

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| SIM-01 | Little's law (citing Little, "A Proof for the Queuing Formula: L = λW", Operations Research 9(3), 1961) | Wikipedia / J. D. C. Little | https://en.wikipedia.org/wiki/Little%27s_law | 2026-12-07 | L = λW and its generality |
| SIM-02 | M/M/1 queue | Wikipedia | https://en.wikipedia.org/wiki/M/M/1_queue | 2026-12-07 | ρ, mean N, R = 1/(μ−λ), exponential response time, stability |
| SIM-03 | Erlang (unit) — Erlang C formula | Wikipedia | https://en.wikipedia.org/wiki/Erlang_(unit) | 2026-12-07 | M/M/c probability of waiting |
| SIM-04 | Kingman's formula (Kingman 1961, Proc. Cambridge Phil. Soc. 57(4)) | Wikipedia / J. F. C. Kingman | https://en.wikipedia.org/wiki/Kingman%27s_formula | 2026-12-07 | G/G/1 waiting-time approximation |
| SIM-05 | Open Versus Closed: A Cautionary Tale (NSDI 2006) | B. Schroeder, A. Wierman, M. Harchol-Balter | https://www.cs.cmu.edu/~harchol/Papers/nsdi06.pdf | 2026-12-07 | open/closed/partly-open principles, ≤5 / ≥10 requests per session |
| SIM-06 | How to Quantify Scalability (USL) | Neil J. Gunther, Performance Dynamics | http://www.perfdynamics.com/Manifesto/USLscalability.html | 2026-12-07 | USL formula, α/β/γ, N*, retrograde, Amdahl as β=0 |

| SIM-08 | The Tail at Scale (CACM 56(2), 2013) | J. Dean, L. A. Barroso (Google) | https://www.barroso.org/publications/TheTailAtScale.pdf | 2026-12-07 | fan-out 63 %, Google 10/70/140 ms table, hedged requests 1,800→74 ms, variability sources |
| SIM-09 | Apdex | Wikipedia (Apdex Alliance, spec v1.1) | https://en.wikipedia.org/wiki/Apdex | 2026-12-07 | Apdex formula, T / 4T thresholds, example |
| SIM-10 | Apdex (Service level objectives) | IBM Documentation | https://www.ibm.com/docs/en/SSE1JP5/src/pages/service_level_objectives/apdex.html | 2026-12-07 | Apdex rating bands (also AlertSite, Dynatrace) |
| SIM-11 | Teach Yourself Programming in Ten Years (latency table) | Peter Norvig | https://norvig.com/21-days.html | 2026-12-07 | latency numbers every programmer should know |
| SIM-12 | Azure network round-trip latency statistics (updated 2026-08-20) | Microsoft | https://learn.microsoft.com/en-us/azure/networking/azure-network-latency | 2026-12-07 | inter-region p50 RTTs |
| SIM-13 | Latency in optical fiber systems (white paper) | CommScope | https://www.commscope.com/globalassets/digizuite/2799-latency-in-optical-fiber-systems-wp-111432-en.pdf | 2026-12-07 | ~5 µs/km in fibre, group index ≈ 1.47 |
| SIM-14 | High Performance Browser Networking — Building Blocks of TCP | Ilya Grigorik (O'Reilly) | https://hpbn.co/building-blocks-of-tcp/ | 2026-12-07 | handshake RTT, IW10, slow start example, connection reuse, CDN, NY–London 56 ms, HOL blocking |
| SIM-15 | Introducing TLS 1.3 / RFC 8446 | Cloudflare blog | https://blog.cloudflare.com/rfc-8446-aka-tls-1-3/ | 2026-12-07 | TLS 1.2 2-RTT, TLS 1.3 1-RTT, 0-RTT, mobile 200 ms |
| SIM-16 | The Macroscopic Behavior of the TCP Congestion Avoidance Algorithm (CCR 27(3), 1997) | M. Mathis, J. Semke, J. Mahdavi, T. Ott | https://courses.cs.duke.edu/fall24/compsci514/readings/mathis-tcpmodel-ccr97.pdf | 2026-12-07 | BW ≤ (MSS/RTT)·C/√p, C = √(3/2) |
| SIM-17 | Flash Crowds and Denial of Service Attacks: Characterization and Implications for CDNs and Web Sites (WWW 2002) | J. Jung, B. Krishnamurthy, M. Rabinovich | https://archives.iw3c2.org/www2002/CDROM/refereed/342.html | 2026-12-07 | flash crowd definition, cold documents, CDN protection limits |
| SIM-18 | When people pause (and related Cloudflare Radar posts) | Cloudflare blog | https://blog.cloudflare.com/when-people-pause | 2026-12-07 | daily traffic cycle, triple peak, weekly variation |
| SIM-19 | Bass diffusion model (Bass 1969, Management Science 15(5)) | Wikipedia / F. Bass | https://en.wikipedia.org/wiki/Bass_diffusion_model | 2026-12-07 | adoption S-curve formula, typical p and q |
| SIM-20 | Workload Analysis of a Large-Scale Key-Value Store (SIGMETRICS 2012) | B. Atikoglu, Y. Xu, E. Frachtenberg, S. Jiang, M. Paleczny | https://doi.org/10.1145/2254756.2254766 | 2026-12-07 | GET:SET 30:1, per-pool variation |
| SIM-21 | Scaling Memcache at Facebook (NSDI 2013) | R. Nishtala et al. (Facebook) | https://www.usenix.org/system/files/conference/nsdi13/nsdi13-final170_update.pdf | 2026-12-07 | read-dominated workload, leases 17K/s→1.3K/s, Gutter 1 % / 99 %, cold cluster warmup hours vs days |
| SIM-22 | Web Caching and Zipf-like Distributions: Evidence and Implications (INFOCOM 1999) | L. Breslau, P. Cao, L. Fan, G. Phillips, S. Shenker | https://pages.cs.wisc.edu/~cao/papers/zipf-implications.html | 2026-12-07 | Zipf-like popularity, α < 1 |
| SIM-23 | About Pool Sizing | Brett Wooldridge, HikariCP wiki | https://github.com/brettwooldridge/HikariCP/wiki/About-Pool-Sizing | 2026-12-07 | (cores×2)+spindles, 2048→96 connections, deadlock formula |
| SIM-24 | Analyzing the Limits of Connection Scalability in Postgres | Andres Freund, Microsoft Tech Community | https://techcommunity.microsoft.com/blog/adforpostgresql/analyzing-the-limits-of-connection-scalability-in-postgres/1757266 | 2026-12-07 | < 2 MiB per connection, idle-connection TPS impact |
| SIM-25 | Amazon EBS General Purpose SSD volumes | AWS documentation | https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html | 2026-12-07 | gp3 3,000 IOPS / 125 MiB/s baseline, maxima, gp2 burst credits |
| SIM-26 | The USE Method | Brendan Gregg | https://www.brendangregg.com/usemethod.html | 2026-12-07 | utilization/saturation/errors, 70 % disk queueing, resource list |
| SIM-27 | The Case for Energy-Proportional Computing (IEEE Computer, 2007) | L. A. Barroso, U. Hölzle (Google) | https://www.cs.princeton.edu/courses/archive/spring13/cos598C/Barroso07_EnergyProp-clean.pdf | 2026-12-07 | servers mostly 10–50 % utilized |
| SIM-28 | Timeouts, retries, and backoff with jitter | Marc Brooker, AWS Builders' Library | https://builder.aws.com/content/3EumjoZascWd1oZiEgL8ORlv3qE/timeouts-retries-and-backoff-with-jitter | 2026-12-07 | 243× amplification, token-bucket retries, jitter, p99.9 timeouts |
| SIM-29 | Using load shedding to avoid overload | David Yanacek, AWS Builders' Library | https://builder.aws.com/content/3Eun1EEyX6p2e3VYNyRLSJzLuMV/using-load-shedding-to-avoid-overload | 2026-12-07 | goodput, wasted work, shedding priorities, metrics pitfalls |
| SIM-30 | Fairness in multi-tenant systems | David Yanacek, AWS Builders' Library | https://builder.aws.com/content/3Eupj3d2bo4fEvlzYbICMZNhQ3B/fairness-in-multi-tenant-systems | 2026-12-07 | per-tenant quotas, token buckets, 429, noisy-neighbour example |
| SIM-31 | Site Reliability Engineering, ch. 22: Addressing Cascading Failures | Google (Beyer et al., O'Reilly 2016) | https://sre.google/sre-book/addressing-cascading-failures/ | 2026-12-07 | positive feedback, 4³ = 64 retries, queue sizing 1.1 s, 1,000 QPS recovery, GC death spiral, cold caches, 80.4 % example |
| SIM-32 | Site Reliability Engineering, ch. 21: Handling Overload | Google | https://sre.google/sre-book/handling-overload/ | 2026-12-07 | adaptive throttling K=2, 3 attempts, 10 % retry budget, criticality classes, rejection cost |
| SIM-33 | Metastable Failures in Distributed Systems (HotOS 2021) | N. Bronson, A. Aghayev, A. Charapko, T. Zhu | https://doi.org/10.1145/3458336.3465286 | 2026-12-07 | stable/vulnerable/metastable states, trigger, sustaining effect |
| SIM-34 | Metastable Failures in the Wild (OSDI 2022; ;login: summary) | L. Huang, M. Magnusson, A. B. Muralikrishna, S. Estyak, R. Isaacs, A. Aghayev, T. Zhu, A. Charapko | https://www.usenix.org/publications/loginonline/metastable-failures-wild | 2026-12-07 | 21 incidents, trigger/sustaining stats, durations, cache 300→3,000 RPS example, Twitter GC loop |
| SIM-35 | SimPy: Basic Concepts | SimPy project | https://simpy.readthedocs.io/en/latest/simpy_intro/basic_concepts.html | 2026-12-07 | DES environment/process/event/timeout model |
| SIM-36 | Breakscale (README) | workersio (MIT) | https://github.com/workersio/breakscale | 2026-12-07 | browser per-request DES, seeded determinism, gamma service times, FIFO + shed |
| SIM-37 | Server Survival (README) | pshenok (MIT) | https://github.com/pshenok/server-survival | 2026-12-07 | game-first architecture sim: traffic types, autoscale, circuit breakers |
| SIM-38 | Fix Your Timestep! | Glenn Fiedler, Gaffer On Games | https://gafferongames.com/post/fix_your_timestep/ | 2026-12-07 | fixed dt, accumulator, render interpolation |
| SIM-39 | Math (JavaScript reference) | MDN | https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Math | 2026-12-07 | implementation-dependent precision of Math functions |
| SIM-40 | xoshiro / xoroshiro generators and the PRNG shootout | Sebastiano Vigna, D. Blackman | https://prng.di.unimi.it/ | 2026-12-07 | xoshiro128++/**, SplitMix seeding, JS Math.random is xorshift128+ |
| SIM-41 | From deals to DDoS: exploring Cyber Week 2024 Internet trends | Cloudflare blog | https://blog.cloudflare.com/from-deals-to-ddos-exploring-cyber-week-2024-internet-trends/ | 2026-12-07 | seasonal peaks (+36 % YoY, +12 % WoW, +18 %), 15:33 UTC global peak |
| SIM-42 | How Ramadan shows up in Internet trends | Cloudflare blog | https://blog.cloudflare.com/how-ramadan-shows-up-in-internet-trends/ | 2026-12-07 | 04:00–04:59 local is usually the lowest-traffic hour |
