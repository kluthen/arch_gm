# arch_gm: long-term roadmap

Draft of 2026-12-07, for discussion. The order is the proposal. Version
contents will be refined into specs one version at a time, as db_audit_gm
does. Everything up to v1.0 serves one goal: **show that the system
works**, with one local player, no accounts and no hosting (C14). Going
online comes after v1.0.

Each version adds one theme and ships:

- at least one scenario that exercises the theme;
- the engine features and actions it needs, in the API first and then in
  the UI;
- the checks of P9: validator rules, an LLM playtest of its scenarios, and
  E2E tests for its new UI options.

Incidents from the [catalog](research/incidents-catalog.md) are listed
where they first fit, as material for that version's events.

## Overview

| Version | Theme | Player learns |
|---|---|---|
| v0.1 | Walking skeleton: engine, scenario file, CLI, minimal map | That a server has limits, and that crashes happen |
| v0.2 | Customers and cash | That what counts is what customers perceive, and that bankruptcy is the loss |
| v0.3 | Game master and validation loop | (Tooling: the GM writes scenarios, an LLM playtests them) |
| v0.4 | Data durability: backups and restore | That replication is not a backup; RPO/RTO; off-site copies; tested restores |
| v0.5 | Observability and alerting | That seeing costs money; golden signals; alerts; monitoring that fails along with what it watches |
| v0.6 | Scaling out | Load balancers, instances, caches, connection pools, the limits of adding instances |
| v0.7 | Change management and maintenance | Deploys and config pushes as the top cause of outages; canary, blue/green, rollback; planned maintenance windows vs zero-downtime |
| v0.8 | Going global | Latency from distance, time zones, regions, CDN, DNS, regional outages, partitions |
| v0.9 | Hosting models | Cloud vs bare metal vs managed; upfront payment vs running cost; lead times; commitments |
| v0.10 | Contracts: SLI/SLO/SLA | Error budgets, SLA credits, burn-rate alerts, segments under contract |
| v0.11 | Third parties | Dependencies with their own outages: payment, e-mail, identity, CDN provider |
| v0.12 | Security | DDoS, credential stuffing, ransomware and immutable backups |
| v1.0 | First release: a campaign | A sequence of GM-generated scenarios that runs from v0.1's single server to a global service |
| v1.x | Product evolution | New features and requirements, new customer profiles, business opportunities as choices, open-ended scenarios |
| v1.x | Online | Accounts, a public scenario library, saved games, observers, then a paid online GM |

## Versions

### v0.1: walking skeleton

The smallest thing that runs end to end.

- **Scenario format v0, versioned from the start, with extensible
  registries** (P16). It also lists the enabled mechanics and catalogue
  entries (P17), even though v0.1 has few. It holds: seed, a single client population, a single
  server box, a single database box, a single traffic curve (with a
  day/night cycle), a budget, events.
- **Engine (Go):**
  - an integer tick clock (1 tick = 1 game second), a fixed step, and a
    seeded PRNG (C22);
  - a flow model: request rate into each box, utilisation, latency from a
    queueing approximation, saturation;
  - cost per tick;
  - events: a server crash, a restart.
- **Determinism:** golden replay tests from day one (P6).
- **API and CLI:**
  - start a scenario, advance time, set the speed;
  - read state (only CPU% and mem% are visible, as in the brief);
  - actions: restart the server, resize it (CPU/RAM/disk);
  - list the available actions.
- **UI (Vue):**
  - three boxes and two lines, with dots whose density and speed follow
    rate and latency;
  - gauges on each box;
  - a cost panel, with the selected box's share highlighted;
  - a speed control (x1 to x10,000) and "run until" (next alert, a date,
    end of month), C22.
- **Measure the cost per tick.** A game year is 31.5 M ticks. Decide from
  the measurement whether a quiescent macro-step is needed
  (time-model §4).
- **Action log and replay.**
- **Not yet:** customers as people, revenue, the GM.

### v0.2: customers and cash

The game becomes a game. Built on the customer-model research note.

- Customer segments, each with:
  - a size;
  - active hours (time zone);
  - critical user journeys (which endpoints, which latency they tolerate);
  - a price;
  - a satisfaction stock.
- **Traffic mix:** endpoints with different costs, and the read/write
  ratio.
- **Customer behaviour,** following the proposed model in
  [customer-model](research/customer-model.md) §7:
  - **A tick only counts if the segment was active.** If a segment sent
    no traffic in a tick, its satisfaction doesn't move (C11 made
    mechanical).
  - **Satisfaction falls fast and recovers slowly.** It is driven by
    per-journey Apdex.
  - **The worst episode is remembered,** and decays over weeks.
  - **Repeat incidents count separately:** a grievance count against
    each segment's patience.
  - **Self-serve churn** is a hazard on remembered satisfaction. Whole
    customers are removed through an accumulator, so the result stays
    deterministic.
  - **Contract segments decide only at renewal.** That makes a delayed
    cliff months later.
  - **Acquisition:** Bass diffusion with signed word of mouth, scaled by
    a reputation stock.
- **Cash flow:** booked at realistic times (C22): usage accrues each tick
  and is billed monthly, payroll at month end, self-serve customers pay
  monthly or yearly, enterprise customers pay invoices at net 30/60.
  Money is stored as integers. Bankruptcy is checked at each cash event
  (C11).
- **Signals without monitoring:** support tickets, social-media spikes and
  refund requests, arriving with a delay (tickets 15–60 min, social 2–10
  min above baseline, refunds days).
- **Scenario data, not code:** segment list, sizes, prices, active hours,
  journeys and their thresholds, patience, market size. The smoothing
  constants are engine constants, and most of them are still assumptions
  to tune with playtests.
- **Panels:** revenue and happiness (Apdex per segment, proposed).
- Uses the calendar and booking rules of C22.

### v0.3: game master and validation loop

The GM is this project's identity, so it should come early, before the
feature set grows.

- **GM agent and skills** (Claude Code, following db_audit_gm's pattern):
  - the GM takes a brief (theme, difficulty, which incidents);
  - it writes a scenario file.
- **Validator** (P7, P9.1): schema check, a full deterministic run, checks
  that each event fires and is felt.
- **LLM playtester** (P9.2, P10):
  - an agent that plays through the CLI, seeing only what a player sees;
  - it records a playtest report and a reference solution beside the
    scenario.
- **E2E test harness** for the UI (P9.3), built on the API's list of
  available actions.
- **Objective types** (P12, C23): the GM builds each scenario's win
  condition from them. The set is an extensible registry (P16).
- **Availability per scenario** (P17, C24): the GM enables the mechanics
  and options that fit the business, and may schedule unlocks. The UI
  hides unavailable options behind one inert "more options locked" entry
  (C25).
- **Opportunities, minimal form** (P14, brought forward from the
  post-v1.0 product-evolution stage):
  - The GM schedules an offer, with its terms, its requirements and a
    deadline to answer.
  - The player accepts or declines.
  - Accepting can add a customer segment or an account (revenue), attach
    an objective or constraint ("99.9% during US business hours"), and
    unlock mechanics or catalogue entries (P17).
  - **Business opportunities** bring customers and deals. **Tech
    opportunities** bring a new provider, service or tool, a discount, or
    a free tier.
  - Every later version reuses this to introduce its theme. Features
    that change the product itself stay post-v1.0 (C19).
- **Marketing pushes** (C26, P18): ad campaigns, conferences, forum
  posts.
  - Each is a traffic peak of prospects, converted into customers
    according to how the service held up.
  - It arrives as a scheduled event, with or without notice, or as an
    opportunity the player can buy.
  - On a single server, the counters are resizing ahead of time, or
    accepting the risk. v0.6 adds autoscaling, and v0.9 the lead time
    of bare metal against cloud elasticity.
- **Event kinds** (P13): fixed, windowed, background and conditional,
  with one PRNG stream per event source.

### v0.4: data durability

- **Data:** the database's size grows over time, and data can be lost.
- **Backup policy options:**
  - schedule;
  - full or incremental;
  - retention;
  - destination (local disk, another box, an off-site target);
  - each with its cost in disk, bandwidth, CPU and money.
- **Restore** as an action, with its duration (RTO). The data lost
  depends on the last good backup (RPO).
- **Service tiers** with RPO/RTO targets (P2).
- **Events:** disk failure, accidental deletion (it replicates, so
  replicas don't save you), silent backup failure, an unreachable off-site
  target.
- Incident material: GitLab 2017, OVHcloud 2021, Atlassian 2022.

### v0.5: observability and alerting

- **Monitoring options:**
  - from host metrics (the v0.1 default) to the golden signals (latency,
    traffic, errors, saturation) and per-endpoint RED metrics, then logs
    and traces;
  - each with its cost (per host, per GB ingested).
- **Visibility is gated:** what is not monitored is not shown (P10).
- **Alerts:** the player defines rules. An alert slows the game to x1
  (P3).
- **Where monitoring runs matters:** monitoring on the same box can fail
  with it.
- Incident material: AWS S3 2017 (status page down), Facebook 2021.

### v0.6: scaling out

- **Load balancer** on a line, with health checks.
- **Several app instances; autoscaling policy.**
- **Database:**
  - a connection pool;
  - read replicas, with replication lag.
- **Cache,** with a hit ratio and the cold start after a restart.
- **Contention on shared parts** (USL): adding instances stops paying.
- **Events:** a traffic spike (flash crowd), a thundering herd after a
  cache restart, a retry storm.
- Incident material: Slack 2021, Roblox 2021, Pokémon GO 2016.

### v0.7: change management and maintenance

- **Deploys and config pushes** as events: the GM schedules them; some
  are bad.
- **Rollout policies:** all at once, canary, blue/green, bake time,
  rollback, feature flags.
- **Failure modes:** latent bugs, config going global, a bad deploy
  caught or missed depending on observability.
- **Planned maintenance** (C21, P15):
  - patches, version upgrades, schema migrations, hardware replacement,
    certificate renewals;
  - maintenance windows the player schedules and may announce;
  - zero-downtime techniques now that v0.6 brought redundancy;
  - maintenance debt growing when deferred.
- **The v0.6 order is deliberate.** Before redundancy, every maintenance
  needs downtime, and that lesson can show up earlier as a single "patch
  needs a reboot" event. After v0.6, the player can buy the downtime
  away.
- Incident material: Knight 2012, CrowdStrike 2024, Cloudflare 2019 and
  2025, Fastly 2021.

### v0.8: going global

- **Geography:** customer segments in regions; latency from distance;
  handshake round trips.
- **Several regions and zones:** replication across regions (sync vs
  async).
- **CDN and edge caching; DNS and failover between regions.**
- **Events:**
  - regional outage;
  - packet loss for one region;
  - a network partition between your nodes, with split-brain risk;
  - a CDN provider outage.
- **"Unnoticed at night" ends:** some region is always awake.
- Incident material: AWS us-east-1 2021 and 2025, GitHub 2018, Google
  Cloud 2019 and 2025.

### v0.9: hosting models

- **Providers as choices:** hyperscaler cloud, budget cloud or VPS,
  rented dedicated servers, owned bare metal in a colocation facility,
  managed services (PaaS, managed DB).
- **Each choice has its own shape of:**
  - billing (per second, monthly, upfront plus depreciation);
  - egress pricing;
  - lead time to add capacity;
  - responsibilities (who patches, who replaces disks);
  - staffing.
- **Commitments:** reserved capacity and spot, with interruptions.
- **Cash flow decides here:** an upfront payment can bankrupt a
  profitable player.
- **Events:** a hardware shortage with longer lead times and price rises
  (real in 2026), a provider price change.
- Material: 37signals cloud exit, Dropbox, a16z.

### v0.10: contracts: SLI, SLO, SLA

- **SLIs and SLOs:** the player defines them per journey and segment.
- **Error budgets and burn-rate alerts.**
- **Enterprise segments under contract:** they cannot churn mid-term
  but may not renew, and SLA breaches cost credits.
- **Credits and churn are measured differently.** Credits use the
  contract's own measurement window; churn uses what customers perceived.
  A player can pay no credits and still lose the account.
- **Optional status page:** incident communication affects trust.

### v0.11: third parties

- **External dependencies the service needs:** payment, e-mail, identity,
  maps, and so on. Each has its own availability, latency, price and
  rate limits.
- **Patterns:** timeouts, retries with backoff and jitter, circuit
  breakers, fallbacks, graceful degradation, a second provider.
- **Events:** a provider outage, a provider changing its API or prices,
  an expired certificate, a time-related bug.
- Incident material: left-pad, Let's Encrypt root 2021, Google User ID
  2020, Teams certificate 2020.

### v0.12: security

- **Attacks:**
  - DDoS (capacity, CDN, rate limiting);
  - credential stuffing (rate limiting, login protection);
  - ransomware (immutable off-site backups).
- **Each counter costs money and adds a dependency,** like everything
  else.
- **Research first:** a security research note, which does not exist yet.

### v1.0: first release

- A campaign of GM-generated, validated scenarios, from the single server
  to a global service, each playtested.
- An end-of-scenario summary computed by the engine: cash curve,
  incidents, what customers felt, comparison with the playtest's reference
  solution. There is no LLM at play time (C17), so the debrief is computed
  too.
- A demonstration-ready local build: one command starts the server and
  the UI.

### v1.x: product evolution and open-ended play (after v1.0)

- **The service changes during a game** (C19):
  - feature releases bring new endpoints, journeys and resource
    profiles, and ship as deploys (v0.7's risks apply);
  - new customer profiles appear;
  - opportunities, in place since v0.3, can now change the product
    itself, not only bring customers and unlocks.
- **Open-ended scenarios** (C20): no fixed end; scored on growth and on
  how long the company lasts. Content comes from a pool the GM writes in
  advance, or from a deterministic generator.

### v1.x: online (after v1.0)

- **Hosting the server; accounts and login; PostgreSQL** for users,
  saved games and the scenario library.
- **Observers** (C15): read-only viewers of a game. Live watching comes
  first: extra WebSocket subscribers. Replay is also wanted: the action
  log replayed into a viewer, with its own speed control and seeking.
- **Online GM:** limited, for paying users (C9). Its output goes through
  the same validator and playtest (P7).

## Cross-cutting tracks

These run through every version rather than belonging to one.

- **Determinism:** golden replays on amd64 and arm64, from v0.1.
- **Teaching layer:**
  - each mechanic explains itself (why a request failed, why a customer
    left), as Server Survival's failure badges do;
  - a glossary drawn from the fundamentals note.
- **Balancing:**
  - prices derived from the costs note, rounded and labelled as game
    prices;
  - customer parameters tuned with LLM playtests.
- **Research:** one note per new theme before its version is specified
  (customer model now; security, change management and global networking
  later).

## Risks

- **The customer model carries the game.** If it feels arbitrary, nothing
  else matters. That is why v0.2 comes before most features, and why its
  parameters should be scenario data, not code.
- **Speed vs fidelity.** At x1000, events shorter than a tick blur. The
  tick size and the slowdown on alerts need to be designed together.
- **Too many features.** Server Survival has 26 services. Each version
  should add the few components its theme needs, not a catalogue.
- **LLM playtests cost time and money.** Keep them per scenario at
  publication, not per commit.
