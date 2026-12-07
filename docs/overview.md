# arch_gm: overview

A synthesis of where the project stands on 2026-12-07: what the game is,
how it is meant to work, and what the research says matters. For the
record of who said what, see [concept-notes.md](concept-notes.md) (C# =
settled, P# = proposals, Q# = open). For the plan, see
[roadmap.md](roadmap.md). For evidence, see [research/](research/README.md).

This is a working synthesis, not a spec.

## 1. The game in one paragraph

The player runs an online service that starts small: one server, one
database, ten customers. Customers pay as long as the service serves them
well. They leave when it doesn't, and the game is lost when the cash runs
out. To keep customers and win new ones, the player reshapes the
architecture on a factorio-like map of boxes and lines. They buy backups,
monitoring, load balancers, more instances, other regions, a CDN, other
hosting models. Every purchase costs money and brings failure modes of its
own. An LLM game master writes each scenario: the company, its customers,
their expectations, the budget, and the events to come. From there a
deterministic engine plays it out, from x1 to x1000 speed. (C1–C6, C11, C12)

## 2. The core loop

```
customers (segments, journeys, expectations)
     │ traffic, by time of day and growth
     ▼
architecture (boxes, lines, policies) ──► costs (cash out)
     │ latency, errors, availability, data loss
     ▼
experience per segment ──► satisfaction ──► churn / renewal / referrals
     │                                          │
     ▼                                          ▼
signals the player can see                  revenue (cash in)
(depends on what they bought)                    │
                                                 ▼
                                    cash flow ── bankruptcy = game over
```

The loop rests on three principles:

- **Only what customers perceive counts (C11).** A crash at 3 a.m. that
  nobody notices costs nothing. Customers in other time zones, nightly
  batch customers and data loss all take that comfort away later. This is
  the SRE idea of measuring availability as users experience it, per
  critical user journey, rather than server uptime.
- **Every mitigation is a new dependency (P1, C5).** An off-site backup
  costs storage, egress bandwidth and a backup window. It can also fail
  silently. The skill is matching protection to each service's tier
  (RPO/RTO targets, P2), without overpaying.
- **Seeing costs money too (P3, P10).** Without monitoring, the game does
  not slow down on incidents, and the player learns of them late, through
  tickets, complaints and churn. Observability is something the player
  buys.

## 3. The system as currently proposed

| Part | Role | Status |
|---|---|---|
| **Scenario file** | Self-contained: seed, company, customer segments, initial architecture, budget, objectives, event schedule. It is the only contract between the GM and the engine. | P5, P7 |
| **Engine (Go)** | Deterministic. It ticks at a fixed step and models traffic as rates through queueing formulas, not individual requests. It owns the game clock, and runs headless. | P4, P6, P11 |
| **Engine API** | Actions in, structured state out. Lists the actions available in the current state. Shows only what the player could see. | P8, P10 |
| **CLI** | The GM, the validator, the LLM playtester and the tests all drive the engine through it. | P11 |
| **UI (Vue + Tailwind)** | Map of boxes, lines and dots; gauges; cost and revenue/happiness panels; speed control. Talks to the engine over WebSocket. | C3, C16 |
| **Game master** | A Claude Code agent with skills in this repository, as in db_audit_gm. It writes scenarios, and does nothing at play time. | C2, C8, C9 |
| **Validation** | (1) deterministic validator: well-formed, runs, events fire; (2) LLM playtest: viable, with a recorded reference solution; (3) E2E tests: every option reachable in the UI. | P9, C10 |
| **Saves and replays** | A saved game is the scenario file plus the player's action log. Replaying it reproduces the game exactly. | P5 |
| **Database** | None until the game goes online. | P11 |

Out of scope for now: accounts, login, hosting, several players, observers,
an online GM (C14). The design keeps room for them: the action log makes
replays possible, the WebSocket feed allows live observers, and scenario
files can be published as they are.

## 4. What the research says matters most

From the five notes in [research/](research/README.md):

- **Latency is nonlinear in load.** At 50% utilisation a server answers
  in about 2× its service time; at 90%, about 10×; at 99%, about 100×.
  Showing the knee before it hits is the core capacity lesson.
  ([simulation-models](research/simulation-models.md) §1)
- **Adding instances has limits.** Under contention on a shared part (the
  database, a lock), throughput peaks and then *falls* as instances are
  added (Universal Scalability Law). Contention belongs on shared
  components. (§2)
- **Availability multiplies in series.** One server and one database at
  ~99.9% each give ~99.8%, about 18 hours of downtime a year. Redundancy
  helps only when failures are independent.
  ([sre-ha-fundamentals](research/sre-ha-fundamentals.md))
- **Distance is latency.** Light in fibre covers ~5 µs per km. Europe to
  Sydney is a ~264 ms round trip, paid several times per new HTTPS
  connection. This is the case for CDNs and regions.
- **Retries amplify failures.** Retries across several layers can
  multiply load 64× or 243×. This is the mechanism behind many large
  outages (metastable failures).
- **Configuration changes cause more outages than code**, often because
  config goes global in seconds. Monitoring often fails along with what it
  monitors. Backups are rarely tested before they are needed.
  ([incidents-catalog](research/incidents-catalog.md), 33 real incidents
  with game-event sketches)
- **Cost shapes differ more than price levels.** HA roughly doubles a
  managed database. Internet egress costs ~$83/TB on AWS and ~€0 within
  Hetzner's allowance. Bare metal trades a large upfront payment and
  lead time for lower running costs, and cash flow is exactly where that
  bites. ([costs-and-hosting](research/costs-and-hosting.md))
- **The niche is open.** The nearest game (Server Survival) is an arcade
  game with random events and no customer model. The system-design
  simulators are sandboxes with no stakes. Google's Wheel of Misfortune
  shows that GM-run outage drills are an established SRE teaching format.
  ([prior-art](research/prior-art.md))

- **Customers remember the worst and the latest, and bad weighs more
  than good.** The service recovery paradox (customers liking you more
  after a well-handled failure) is rare and small. Silence during an
  incident frustrates as much as the incident itself. Apologising to
  customers who never noticed the failure *lowers* their spending.
  Customer signals arrive late: at Netflix, customer calls revealed
  disruptions 15–60 minutes in, and tweets in about 2 minutes. The note
  proposes a deterministic stock-and-flow model per segment, which now
  backs the roadmap's v0.2. ([customer-model](research/customer-model.md))

## 5. Stack notes

- **Go for the engine and server** fits. It gives one binary for both the
  CLI and the server, solid WebSocket support, cheap fan-out to observers
  later, and simple deployment. The one point needing care is cross-architecture
  determinism (FMA fusion, P6). The alternative worth naming is a
  **TypeScript engine shared by browser and server**. It would allow a
  static site and local play at any speed, but would give up Go and put
  the clock in the browser. Go with a server-side clock fits observers
  and the LLM playtester better, so it is the recommendation.
- **Vue** handles the panels well. The map needs its own rendering
  layer: SVG is enough for tens of boxes, and Canvas or WebGL (e.g.
  PixiJS) can come later if dots become many. Vue Flow (a Vue node-graph
  library) is worth evaluating for the box-and-line editing.
- **PostgreSQL** only once accounts, a public scenario library or stored
  games exist (the online stage).
