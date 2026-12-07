# Prior art: games, simulators and drills for service architecture and SRE

Research note for arch_gm. Accessed 2026-12-07. Source ids `[ART-nn]` refer to
the table at the end.

## Summary

- Browser games that teach cloud architecture through play are a new genre. Most
  appeared in 2025-2026. The best known is **Server Survival** (MIT, ~6.5k
  GitHub stars) [ART-01]. It is a real-time, 3D, score-chasing game with random
  events, a per-request revenue economy and 26 cloud services. It is the
  closest existing relative of arch_gm and the one we most need to stay
  different from.
- A wave of **system-design simulators** (PaperDraw, Breakscale, tiny-stacks and
  several self-reported launches) lets users drag components onto a canvas and
  push traffic until something breaks [ART-13..15, ART-42..44]. They are
  sandboxes for interview prep. None I could verify has a narrative, scheduled
  incidents, customers or a business model.
- **Tycoon and data-center games** (Startup Company, Data Center, DataCenter
  Tycoon, Cloud Tycoon) model money, growth and hardware [ART-03..06]. They teach
  little real architecture, and server capacity is mostly a progression gate.
- **SRE practice** already uses game formats with a human game master. Google's
  Wheel of Misfortune runs a GM-driven, tabletop role-play of past outages
  [ART-21..24]. AWS GameDay is a scored team competition on live accounts
  [ART-25]. Amazon GameDay, Google DiRT and Netflix's Chaos Monkey are
  failure-injection practices [ART-26..29]. Backdoors & Breaches is a card game
  with an "Incident Master" [ART-32]. These are the closest match to the arch_gm
  "LLM game master + scheduled events" idea, but they run on real systems or
  pure narration, never on a deterministic simulation.
- **Academic work** is thin. I found no peer-reviewed serious game that teaches
  service architecture or SRE with a simulated system. The nearest are a DevOps
  game (CSEDU 2023, evaluated with 5 students) [ART-37] and a cloud-security
  board game [ART-38]. The CSEDU authors state that they knew of no DevOps
  serious game before theirs.
- The gap arch_gm can fill: a **deterministic, replayable** simulation driven by a
  **GM-authored scenario** and **scheduled (not random) incidents**, with a
  **customer/revenue/happiness** layer and **cost trade-offs** (cloud vs bare
  metal, backups, observability) as first-class choices.

Verification level: I fetched and read each item marked "(read)". Items marked
"(listing)" are known only from store pages, search snippets or self-reported
launch posts. I did not play any of the games.

---

## 1. Games about cloud and system architecture

### 1.1 Server Survival (pshenok, 2025-) (read) [ART-01]

- **What:** A free browser game in which you play a "Cloud Architect". The
  README calls it a "3D simulation" and the repo description calls it a "tower
  defense game that teaches cloud architecture". Repo created 2025-11-21, MIT
  licence, ~6.5k stars, still active in 2026-11.
- **Mechanics:**
  - Modes: Survival (endless), a 25-level Campaign in 5 chapters (each level has
    a prebuilt diagram, objectives and a debrief) and a Sandbox.
  - 26 services in 5 groups:
    - Front Door: GeoDNS, CDN, Firewall, IdP, API Gateway, LB.
    - Compute: VM, serverless, containers, GPU, inference gateway.
    - Data: SQL, NoSQL, cache, file storage, search, read replica, warehouse.
    - Async: queue, pub/sub, stream, DLQ, scheduler, notification.
    - Ops: monitoring, substation.
  - Each service has a build cost, a capacity and a per-minute upkeep. Some can
    be upgraded through tiers T1-T3.
  - Traffic is typed (STATIC, READ, WRITE, UPLOAD, SEARCH, INFERENCE,
    MALICIOUS). Each legitimate request pays money: $0.50-$1.50.
  - Penalties: a failed request costs reputation, and a leaked attack costs a
    $50 breach fine.
  - The game ends at 0% reputation or at -$1000.
  - Pressure:
    - Traffic multiplies on a timer (x1.3 at 1 min, up to x4 at 10 min).
    - **Random** events every 15-45 s.
    - DDoS waves every 45 s.
    - Upkeep inflates from 1x to 2x over 10 minutes.
- **What it teaches:** Observability, autoscaling with cold starts, queue-based
  scaling, circuit breaking, multi-region failover, GPU batching, OLTP vs OLAP.
  "Failure badges" explain why each request was dropped.
- **Visual style:** 3D, built with Three.js, a glassmorphism UI in Tailwind,
  vanilla ES modules, no build step, served from GitHub Pages.
- **Business model:** Free. Discord community.
- **Strengths:** A strong component catalogue, a campaign with debriefs,
  per-request failure explanations, zero install.
- **Weaknesses for our purpose:**
  - Randomness and an arcade clock (minutes) make runs non-reproducible.
  - It has no customers: revenue is per request, with no satisfaction or churn
    model.
  - It has no scenario author.
  - Its "cloud" is a generic menu. Bare metal vs cloud, backups and restore
    time are not modelled.
- **Borrow:**
  - Explain every dropped request.
  - Debrief after each level.
  - Typed traffic with different value per type.
- **Avoid copying:**
  - Its service catalogue and grouping.
  - Its exact economy numbers.
  - Its DDoS-wave/tower-defense framing.
  - Its 3D glass look.
  - Its campaign chapter structure.
- **Sister game:** *Datacenter Survival* (MIT, repo created 2026-08), about
  "power chains, heat, cooling, PUE" [ART-02]. I did not read its mechanics.

### 1.2 Startup Company (Hovgaard Games, 2020) (listing) [ART-03]

- **What:** A commercial Steam business sim (EUR 12.99, released 2020-04-10,
  "Very Positive"). You are the CEO of a startup that builds a website.
- **Mechanics:**
  - You build features, run marketing, hire staff and manage offices.
  - Hosting grows from virtual servers to "your own hosting center" as traffic
  rises. The store page says "There's no website without stable and reliable
  servers".
  - Crafting merges components into modules, servers or features.
- **Teaches:** Business flow, not architecture. The store page mentions no
  outages and no user satisfaction, only employee satisfaction.
- **Borrow:** The tycoon loop (revenue funds growth). Hosting moves from rented
  to owned, which is our cloud vs bare-metal axis.
- **Avoid:** Its office and HR management and its crafting metaphor.

### 1.3 Data-center tycoons (2024-2026) (listing) [ART-04, ART-05]

- **Data Center (waseku, Unity):** A first-person 3D game with a Steam demo and
  an itch.io playtest [ART-04].
  - Customers arrive "with app requirements and capacity targets".
  - You rack servers, cable switches by hand, and balance load.
  - Customer traffic appears as **coloured packet-balls moving along cables**,
    so bottlenecks and idle links are visible.
  - Hardware ages and fails, which rewards redundant paths.
  - Progression: money, XP and reputation.
  - The itch.io page discloses AI-assisted graphics.
- **DataCenter Tycoon (BaquDev, solo developer):** A Steam game. A
  DatacenterDynamics article reports ~7k wishlists and ~10k demo players
  [ART-05].
- **Other listings** I did not examine: Datacenter Simulator, Cloud Server
  Simulator, Server-Admin Simulation, COLD AISLE, Uptime 99.9%.
- **Teaches:** The physical layer: racks, cabling, ports, redundant links.
- **Borrow:**
  - Customers carry explicit capacity requirements.
  - Traffic drawn as moving coloured dots on links. This confirms the arch_gm
    visual idea is readable.
  - Hardware wear as a source of incidents.
- **Avoid:**
  - First-person 3D.
  - Hand cabling as the core verb, which is too low-level for architecture
    teaching.

### 1.4 Small jam and itch.io games (listing) [ART-06]

- **Cloud Tycoon** (GitHub Game Off 2022, HTML5, free): you start "in your
  parent's garage hosting websites for small businesses" and grow into "a
  competitive cloud business". The page does not describe its mechanics.
- Search results also listed Serverfull (a cloud-provider tycoon prototype),
  Data Center Tycoon (idle game), 10x Cloud Champion and Datacenter Mogul. I
  could not verify their content.

### 1.5 Zachtronics puzzle games (read) [ART-07]

- **What:** TIS-100 (2015) and the related SpaceChem, Infinifactory and Opus
  Magnum: commercial programming and engineering puzzle games.
- **Mechanics:** You solve a fixed puzzle under hard constraints. Solutions are
  scored on several axes (TIS-100: cycles, nodes, instructions) and compared on
  leaderboards. Players return to optimise. The later titles show histograms of
  everyone's scores, which I remember but did not confirm in a fetched source.
- **Borrow:**
  - Fixed, deterministic puzzles.
  - Multi-axis scoring, for example cost vs p99 latency vs uptime, compared
    against other players' runs.
  - "Solve, then optimise" replay.
- **Avoid:** Their retro-terminal aesthetic and fictional machine framing.

### 1.6 Factorio, shapez, Mindustry: the flow visual language (read) [ART-08..11]

- **Factorio** (Wube Software, commercial; early access 2016, 1.0 in 2020) is
  an automation and factory game with production chains, research, blueprints
  and logistics [ART-08].
  - Its community practice centres on **finding the bottleneck** on belts.
    Throughput is visible because items physically queue on the belt [ART-09].
  - Players also complain that balancers "reduce readability" and loopbacks
    create "confusing visual flow" [ART-09].
- **shapez** (tobspr, **GPL-3.0**, ~7k stars): "an open source base building game
  … inspired by factorio" [ART-10]. Abstract shapes move on belts. It has no
  combat and a calm look.
- **Mindustry** (Anuken, **GPL-3.0**, ~30k stars): "the automation tower defense
  RTS" [ART-11]. Conveyors feed turrets against waves.
- **Borrow (genre, not assets):**
  - Saturation shows as density on the line itself: items queue and back up.
  - The bottleneck is visible where flow stops.
  - Zoom-out readability.
- **Avoid:**
  - Copying sprites or iconography.
  - Shipping GPL code in a non-GPL project (shapez and Mindustry are GPL-3.0).
  - Hidden complexity like balancers that hurts readability.

### 1.7 Mini Metro (Dinosaur Polo Club, 2015) (read) [ART-12]

- **What:** A commercial puzzle-strategy game that began as the Ludum Dare 26
  prototype *Mind the Gap*.
- **Mechanics:**
  - Lines connect typed stations, and passengers spawn wanting a station type.
  - Each week you get a choice of an upgrade (train, line, tunnel, interchange).
  - The game ends when a station stays overcrowded (about 6 waiting) for too
    long.
- **Visual style:** Transit-map minimalism: straight lines, simple geometric
  shapes, bold colours.
- **Borrow:**
  - A minimal palette and shapes.
  - Overload shown as a visible pile-up with a timer ring before failure.
  - Periodic "choose one upgrade" beats.
  - Losing by a single saturated node.
- **Avoid:** Its typed-shape passengers and its weekly upgrade screen verbatim.

---

## 2. Interactive system-design simulators and teaching tools

### 2.1 System-design canvas simulators (2025-2026)

| Tool | What I could verify | Licence |
|---|---|---|
| **PaperDraw.dev** (read) [ART-13] | Launched on Show HN in March 2026. You place LB, cache, DB, queue and service components, set throughput, latency and capacity, then run traffic to find bottlenecks. Aimed at interview prep. The author reported ~1-1.5k daily users. Its simulation model is not documented. | not stated |
| **Breakscale** (read) [ART-14] | A system-design simulator. The author says "every number is measured": a discrete-event simulation of individual requests on a min-heap event queue. About 29 components, hand-built SVG canvas. Also ships as a VS Code extension and an MCP server that lets an AI assistant draw your architecture and load it. The author's demo: at 99.9% DB utilisation, retries grow 100 rps into 348 rps and goodput falls to 0. | **MIT** (repo workersio/breakscale, ~2.6k stars) |
| **tiny-stacks** (repo only) [ART-15] | A "browser puzzle game about backend architecture: wire up services, caches and queues, then watch how traffic holds up under load, spikes and outages". | **MIT** (tiny repo) |
| ServerSloth, Chinilla, SysSimulator (listing) [ART-42..44] | Self-reported launches. ServerSloth claims 212+ "real" components (EC2, Aurora, Kafka...). Chinilla says you drag, wire and simulate traffic. SysSimulator (Rust compiled to WASM) claims 28 chaos scenarios, cascade failures and real-time AWS cost estimates. Not verified. | unknown |

- **Strengths:** Fast feedback on throughput and latency. Breakscale's
  discrete-event engine and its retry-amplification demo are exactly the kind
  of mechanism arch_gm should model.
- **Weaknesses:**
  - These are sandboxes with no goal, no time arc, no customers and no money
    (except ServerSloth's claim of real component names).
  - Most do not document their model, so the numbers cannot be trusted for
    teaching.
- **Borrow:**
  - A discrete-event core with an explicit event queue, which suits
    determinism.
  - Retry storms and goodput collapse as a teachable failure.
  - "Make the numbers explainable."
- **Avoid:**
  - Becoming another free-form canvas.
  - Vendor product names (EC2, Aurora) that tie the game to one cloud.

### 2.2 Explorable explanations: samwho.dev "Load Balancing" (read) [ART-16, ART-17]

- **What:** An interactive essay by Sam Rose. Requests flow to servers with
  per-server queues. Darker servers are more powerful. Full queues drop
  requests.
- **Algorithms covered:** round robin, weighted RR, dynamic weighted RR, least
  connections, PEWMA.
- **Controls:** play/pause, speed, shuffle and a final playground.
- **Charts:** Latency-percentile charts and a cumulative dropped-requests graph.
- **Code:** In samwho/visualisations, **MIT**.
- **Borrow:**
  - Show the queue in front of each box.
  - Show drops explicitly.
  - Pair the animation with percentile charts.
  - A speed slider.
- **Avoid:** Its specific visuals and prose.

### 2.3 Queueing visualisers (read, briefly) [ART-20]

- NetLogo's discrete-event queue model (M/M/c, 1-10 servers, runs in NetLogo
  Web) is the classic teaching sandbox. Simple, but it shows that utilisation
  near 1 blows up waiting time.
- I found no browser tool that combines load-balancing policy with latency
  percentiles beyond samwho.dev.

### 2.4 Diagram-and-cost tools (read) [ART-18, ART-19]

- **Cloudcraft (Datadog):** AWS and Azure diagrams that can be generated by
  scanning an account.
  - A Budget tab shows per-service cost with daily, weekly and monthly
    projections, updated as you change instance size.
  - Reviewers note gaps in its service coverage.
  - Commercial.
- **AWS Pricing Calculator:** Free.
  - Estimates show upfront, monthly and 12-month totals.
  - Hierarchical groups match the architecture.
  - It shows "the calculations behind your estimates".
  - Export to CSV or PDF.
- **Borrow for the cost panel:**
  - Cost broken down per box and per group.
  - Monthly run-rate vs one-off (capex) cost, which is the natural way to
    contrast bare metal and cloud.
  - "Show the calculation" on hover.
- **Avoid:**
  - Real provider price lists (licensing and staleness).
  - Vendor branding.

---

## 3. Game-like SRE training practices

### 3.1 Wheel of Misfortune / Disaster Role Playing (Google) (read) [ART-21..24]

- **Source:** *Site Reliability Engineering*, ch. 28 "Accelerating SREs to
  On-Call and Beyond" (Andrew Widdowson) [ART-21].
- **Format:** A weekly session, 30-60 minutes, "resembles a tabletop RPG".
  - A **game master** picks a primary and a secondary on-call and announces a
    page.
  - The GM describes what dashboards would show and role-plays other teams.
  - The GM steers away from red herrings and adds stimuli for urgency.
- **Scenario sources:** past outages, a hypothetical breakage of an upcoming
  feature, or a new breakage found in production.
- **Open-source tool:** dastergon/wheel-of-misfortune (**MIT**) [ART-22].
  - A web page with a wheel to spin.
  - Scenarios live in a JSON file, optionally linked to an **Ink** interactive
    story.
  - Roles: Game Master, Volunteer, Team.
- **Adaptations:**
  - **GOV.UK PaaS** [ART-23] added spinner, facilitator, comms-lead and
    note-taker roles, plus scenario scripts with clues. Lessons: facilitators
    need deep knowledge because "scripts can't anticipate every question".
  - **Skyscanner** [ART-24] ran a game day on the OpenTelemetry Demo with
    injected regressions. 90% of respondents felt more confident afterwards.
- **Relevance:** This is the direct ancestor of arch_gm's LLM GM. The
  GOV.UK lesson is the argument *for* an LLM GM that can answer unscripted
  questions, and *for* a deterministic sim that answers "what would the
  dashboard show" truthfully instead of by narration.

### 3.2 Amazon GameDay, Google DiRT, Netflix Chaos Monkey, Gremlin (read) [ART-26..30]

- **Amazon GameDay** (Jesse Robbins, early 2000s) deliberately injected major
  failures into critical systems [ART-26].
- **Google DiRT** (from 2006, led by Kripa Krishnan) escalated to whole-site
  scenarios such as a simulated Bay Area earthquake. It insists on testing
  business processes and communication, not only systems [ART-27].
- **Netflix Chaos Monkey** (**Apache-2.0**, ~17k stars) [ART-28] and the archived
  **Simian Army** (**Apache-2.0**) [ART-29] randomly kill instances during
  business hours.
- **Gremlin GameDays** (commercial) define Owner, Coordinator and Recorder
  roles and a "PreGame" check [ART-30].
- **KubeInvaders** (**Apache-2.0**) [ART-31] is a Space-Invaders game where
  each alien is a pod or node. It now ships a KWOK-simulated cluster so
  "nothing real is deleted".
- **Borrow:**
  - A scheduled failure injection, announced or not, as the event engine.
  - Roles and a recorder or timeline for the debrief.
  - Process and communication objectives alongside technical ones, for example
    "notify customers within N minutes".
- **Avoid:** Random chaos without a learning arc, the default in these tools.

### 3.3 AWS GameDay (read, via AWS pages and search) [ART-25]

- **Format:** Teams of 2-4, typically about 2 hours, each with a real AWS
  account and pre-deployed infrastructure.
- **Narrative:** Open-ended, usually the "Unicorn.Rentals" story.
- **Scoring:** A leaderboard of profit, success rate and infrastructure usage.
  Points are lost for overspending, downtime and security gaps.
- **Challenges:** Outages, security incidents, cost optimisation.
- **Borrow:** Scoring on **profit and reliability together**, which is exactly
  arch_gm's revenue, happiness and cost panels.
- **Avoid:**
  - The need for real cloud accounts (cost, setup).
  - Non-reproducible runs.

### 3.4 Tabletop and card formats (read) [ART-32..36]

- **Backdoors & Breaches** (Black Hills InfoSec, 2019, ~$10 deck) [ART-32] is a
  security incident-response card game.
  - An **Incident Master** secretly draws 4 attack cards (3,840 combinations).
  - Defenders hold Procedure cards and roll a d20 to reveal them (+3 for a
    documented procedure).
  - Inject cards add twists.
  - Win in at most 10 turns. A game takes 15-20 minutes.
- **YouBrokeProd** (2026, freemium) [ART-33] is a browser incident simulator.
  - You use a terminal against a timer, diagnose, then fix.
  - A "Situation Room" mode adds a 3D war room with a live architecture map.
  - Scenarios are modelled on public postmortems (disk full, expired TLS,
    pool exhaustion, thundering herd...).
- **SREcon21: "Games We Play to Improve Incident Response Effectiveness"**
  (Austin King, OpsDrill) [ART-34] surveys games from party games to game
  days. I read only the abstract.
- **The Phoenix Project simulation** (GamingWorks, based on Gene Kim's novel)
  [ART-35] is a one-day facilitated business simulation for 8-12 people.
  - Roles include CFO, Retail Ops and VP IT Ops.
  - Rounds escalate: round 2 adds SOX-404 compliance issues.
  - Sold through training firms (Global Knowledge lists about EUR 595).
- **Xebia "SRE Game"** [ART-36] is a 4-hour simulation workshop managing "a
  fictional system landscape". Participants choose DevOps practices and
  architectural patterns and see the effect on reliability. Its mechanics are
  not public.
- **Mentioned but not verified:**
  - "Incident Manager" game in *Seeking SRE* ch. 20 (paywalled, 403).
  - Slalom's "Incident Commander game mode" (403).
  - Red Hat "Kubefuffle" (only a Jira ticket).
  - I found **no** evidence of SRE card games named "Backstage" or "Elevate".
- **Borrow:**
  - A hidden incident composed from orthogonal parts, which gives many
    scenarios from few pieces.
  - Bonuses for following a runbook.
  - Rounds that escalate with new business constraints.
  - Short session length.
- **Avoid:**
  - Dice randomness for outcomes (we want a deterministic sim).
  - Copying card names or structures.

---

## 4. Academic work

- **Grande & Vizcaíno, "A Serious Game with Which to Introduce Users to the
  World of DevOps", CSEDU 2023** (read) [ART-37].
  - *Journey to the Core of DevOps* is a 3D role-based game (developer or
    operator).
  - A wall between the teams crumbles as you collaborate. Builds are balls
    sent up an "elevator to the clouds".
  - CALMS indicators score the player.
  - The authors state that, to their knowledge, no DevOps serious game existed
    before theirs.
  - Evaluation: one 21-question survey of **5 students**. Weak points: "not
    sufficiently immersive", "insufficient game mechanics".
  - Lesson: metaphor-heavy games risk teaching the metaphor rather than the
    system.
- **Cloud of Assets and Threats (CAT/CATS)**, Information 2021 and follow-ups
  (abstracts read) [ART-38].
  - A board game for industry practitioners on cloud-security roles and shared
    responsibility.
  - Novel element: an **automated evaluator** that computes the success
    likelihood of players' defence and attack plans.
  - Validated in industrial trial sessions.
  - Relevant as precedent for "player builds a plan, a model scores it".
- **Gamification in SE education: systematic review of 68 studies**, Computers
  2024 (snippet) [ART-39]. Gamification works best as a supplement to
  traditional teaching.
- **"Virtualized games for teaching about distributed systems"** (NYU
  Polytechnic, hosted by Akamai) [ART-40]. Per the snippet, it uses VMs to give
  students realistic networks. I did not open it, so its year and venue are
  unverified.
- **An online serious game for teaching computer networks** (Bournemouth
  University) [ART-41]. Per the snippet, 30 students and positive initial
  results. Not opened.
- **Gap:** I found no peer-reviewed serious game that teaches **service
  architecture or SRE on a simulated system**, and no controlled study of SRE
  game effectiveness. The evidence base is practitioner reports (Skyscanner
  90% confidence [ART-24], GOV.UK [ART-23]). This is a search-based negative,
  not exhaustive: ACM DL, IEEE Xplore and Scholar were not searched directly.

---

## 5. Takeaways for arch_gm

### Recurring mechanics

1. **Traffic as visible moving tokens on links, saturation as pile-up.** This
   appears in Data Center, samwho.dev, tiny-stacks, Mini Metro and Factorio
   belts. It is proven readable. Show the queue in front of a box, not just a
   gauge.
2. **Escalating load on a clock plus disruptive events.** Server Survival,
   Mini Metro and AWS GameDay all use it, but almost always with **random**
   events.
3. **Money as both score and constraint.** Seen in Server Survival, tycoons
   and AWS GameDay (profit + success rate).
4. **A human facilitator who adapts the scenario.** Wheel of Misfortune,
   Backdoors & Breaches' Incident Master, the Phoenix Project facilitators.
5. **A debrief or explanation after failure.** Server Survival's failure badges
   and campaign debriefs, GOV.UK's note-taker, Gremlin's Recorder.

### What the landscape lacks (our opening)

- **Determinism and replay.** No game found is reproducible run to run. A
  seeded, scheduled event timeline enables fair comparison (Zachtronics-style
  histograms), "replay this incident with your fix" and grading.
- **A GM that authors the scenario but cannot fudge the physics.** Human GMs
  narrate dashboards. Simulators have no narrative. arch_gm can split the two:
  the LLM writes objectives and the schedule, the sim decides outcomes.
- **Customers with happiness and churn.** Others score requests or reputation,
  not a customer base whose satisfaction drives revenue growth.
- **Architecture-level trade-offs beyond scale-out:**
  - backups and **restore time**;
  - observability as a purchase that changes what you can *see* during an
    incident;
  - bare metal (capex, lead time) vs cloud (opex, elasticity);
  - multi-region cost vs blast radius.
- **Process objectives** such as customer comms and SLO error budgets, which
  DiRT and GOV.UK stress but no sim models.

### Design pitfalls seen in prior art

- **Undocumented or "plausible-looking" numbers.** Breakscale exists as a
  reaction to this. Keep the model simple, explicit and inspectable ("show the
  calculation", like the AWS calculator).
- **Arcade time pressure** (sub-minute random events) rewards clicking speed
  over reasoning. Prefer pausable or turn-ish time.
- **Sprawling component catalogues** (26 to 212+) dilute teaching. Grow the
  palette with the scenario.
- **Metaphor over mechanism** (CSEDU DevOps game). Teach the system, not a
  metaphor of it.
- **Readability decay at scale** (Factorio balancers). Plan for aggregation
  when the graph grows.
- **Vendor lock in naming and pricing** (ServerSloth, Cloudcraft). Use
  generic, stable fictional prices.
- **Licence traps:** shapez and Mindustry are GPL-3.0. MIT and Apache-2.0
  projects (Server Survival, Breakscale, samwho/visualisations, Chaos Monkey,
  KubeInvaders) still need attribution if any code is reused.

### Reminder

arch_gm must **not recreate any specific existing game**. In particular it must
not clone:

- Server Survival's catalogue, economy, modes or look;
- Mini Metro's station and passenger system;
- Factorio, shapez or Mindustry art or UI;
- the Backdoors & Breaches card structure.

We borrow **genres and general mechanics only**: flow-on-links visuals, a
tycoon money loop, a GM-run incident drill, multi-axis scoring. Names, assets,
numbers, level designs and text are our own.

---

## Sources

| id | title | author/org | URL | accessed | what it supports |
|---|---|---|---|---|---|
| ART-01 | Server Survival (README + repo metadata) | pshenok | https://github.com/pshenok/server-survival | 2026-12-07 | Modes, services, economy, events, tech, MIT licence, stars |
| ART-02 | Datacenter Survival (repo) | pshenok | https://github.com/pshenok/datacenter-survival | 2026-12-07 | Sister game, scope, MIT licence |
| ART-03 | Startup Company (Steam store) | Hovgaard Games | https://store.steampowered.com/app/606800/Startup_Company/ | 2026-12-07 | Features, hosting progression, price, release |
| ART-04 | Data Center (itch.io playtest; Steam app 4170200) | waseku | https://waseku.itch.io/data-center | 2026-12-07 | Customers with capacity targets, packet-ball traffic, hardware failure |
| ART-05 | Solo developer creates data center simulator game DataCenter Tycoon | DatacenterDynamics | https://www.datacenterdynamics.com/en/news/solo-developer-creates-data-center-simulator-game-datacenter-tycoon/ | 2026-12-07 | Existence and traction of data-center tycoons |
| ART-06 | Cloud Tycoon (itch.io) | brittanyellich et al. | https://brittanyellich.itch.io/cloud-tycoon | 2026-12-07 | Game Off 2022 cloud tycoon premise |
| ART-07 | TIS-100 | Wikipedia | https://en.wikipedia.org/wiki/TIS-100 | 2026-12-07 | Zachtronics multi-axis scoring and leaderboards |
| ART-08 | Factorio | Wikipedia | https://en.wikipedia.org/wiki/Factorio | 2026-12-07 | Developer, dates, core loop, commercial |
| ART-09 | Belt transport system | Factorio Wiki | https://wiki.factorio.com/Belt_transport_system | 2026-12-07 | Bottleneck finding, belt throughput, readability |
| ART-10 | shapez.io (repo) | tobspr-games | https://github.com/tobspr-games/shapez.io | 2026-12-07 | Open-source factory game, GPL-3.0 |
| ART-11 | Mindustry (repo) | Anuken | https://github.com/Anuken/Mindustry | 2026-12-07 | Automation tower defense, GPL-3.0 |
| ART-12 | Mini Metro (video game) | Wikipedia | https://en.wikipedia.org/wiki/Mini_Metro_(video_game) | 2026-12-07 | Mechanics, overcrowding loss, visual style, Ludum Dare origin |
| ART-13 | PaperDraw.dev, a system design simulator (Show HN) | vhatkarpratap / HN Showcase | https://hnshowcase.com/post/47218878/paperdraw-dev-a-system-design-simulator | 2026-12-07 | Features, audience, self-reported usage |
| ART-14 | Breakscale: a system design simulator where every number is measured | Yash Bavadiya / Vercel Community; repo workersio/breakscale | https://community.vercel.com/t/breakscale-a-system-design-simulator-where-every-number-is-measured/49917 | 2026-12-07 | Discrete-event engine, retry demo, MCP, MIT (repo API) |
| ART-15 | tiny-stacks (repo) | dawichi | https://github.com/dawichi/tiny-stacks | 2026-12-07 | Backend-architecture puzzle game, MIT |
| ART-16 | Load Balancing | Sam Rose (samwho.dev) | https://samwho.dev/load-balancing/ | 2026-12-07 | Visual language, algorithms, controls |
| ART-17 | samwho/visualisations (repo) | Sam Rose | https://github.com/samwho/visualisations | 2026-12-07 | MIT licence of the visualisations |
| ART-18 | Plan new architectures and track your cloud footprint with Cloudcraft | Datadog | https://www.datadoghq.com/blog/cloud-architecture-diagrams-cost-compliance-cloudcraft-datadog/ | 2026-12-07 | Diagram scanning, Budget tab, cost projections |
| ART-19 | What is AWS Pricing Calculator? | AWS | https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html | 2026-12-07 | Estimate structure, groups, transparent calculations |
| ART-20 | Queueing Simulation (Discrete Event) | NetLogo community models | https://ccl.northwestern.edu/netlogo/models/community/Queueing_Simulation_Discrete_Event | 2026-12-07 | Browser queueing teaching model |
| ART-21 | Accelerating SREs to On-Call and Beyond (SRE book ch. 28) | Google / A. Widdowson | https://sre.google/sre-book/accelerating-sre-on-call/ | 2026-12-07 | Wheel of Misfortune format, GM role |
| ART-22 | wheel-of-misfortune (repo) | dastergon | https://github.com/dastergon/wheel-of-misfortune | 2026-12-07 | Open-source tool, JSON/Ink scenarios, roles, MIT |
| ART-23 | Wheel of Misfortune: incident rehearsal for GOV.UK PaaS | GOV.UK Technology blog | https://technology.blog.gov.uk/2021/03/04/wheel-of-misfortune-incident-rehearsal-for-gov-uk-paas/ | 2026-12-07 | Roles, scripts, facilitator-knowledge lesson |
| ART-24 | Making observability fun (Skyscanner game day) | OpenTelemetry blog | https://opentelemetry.io/blog/2024/demo-skyscanner/ | 2026-12-07 | GM-run game day on OTel Demo, 90% confidence |
| ART-25 | AWS GameDay | AWS | https://aws.amazon.com/gameday/ | 2026-12-07 | Team format, scoring on profit/success, challenge types |
| ART-26 | Resilience Engineering: Learning to Embrace Failure | ACM Queue (Robbins, Krishnan, Allspaw, Limoncelli) | https://queue.acm.org/detail.cfm?id=2353017 | 2026-12-07 | Origin of Amazon GameDay |
| ART-27 | Weathering the Unexpected | Kripa Krishnan, ACM Queue | https://queue.acm.org/detail.cfm?id=2371516 | 2026-12-07 | Google DiRT scope, process testing |
| ART-28 | chaosmonkey (repo) | Netflix | https://github.com/Netflix/chaosmonkey | 2026-12-07 | Chaos Monkey, Apache-2.0 |
| ART-29 | SimianArmy (repo, archived) | Netflix | https://github.com/Netflix/SimianArmy | 2026-12-07 | Simian Army, Apache-2.0, unmaintained |
| ART-30 | How to run a GameDay using Gremlin | Gremlin | https://www.gremlin.com/community/tutorials/how-to-run-a-gameday | 2026-12-07 | GameDay roles (Owner, Coordinator, Recorder) |
| ART-31 | kubeinvaders (repo) | lucky-sideburn | https://github.com/lucky-sideburn/kubeinvaders | 2026-12-07 | Gamified chaos for Kubernetes, simulated mode, Apache-2.0 |
| ART-32 | Backdoors & Breaches incident response card game makes tabletop exercises fun | CSO Online (J.M. Porup) | https://www.csoonline.com/article/3509467/backdoors-and-breaches-incident-response-card-game-makes-tabletop-exercises-fun.html | 2026-12-07 | Incident Master, card types, d20 mechanics |
| ART-33 | How I turned my worst on-call nightmare into a browser game (YouBrokeProd) | Steven Leggett, DEV | https://dev.to/cdnsteve/how-i-turned-my-worst-on-call-nightmare-into-a-browser-game-36fa | 2026-12-07 | Browser incident sim, scoring, freemium |
| ART-34 | Games We Play to Improve Incident Response Effectiveness (SREcon21) | Austin King, USENIX | https://www.usenix.org/conference/srecon21/presentation/king | 2026-12-07 | Survey of incident-response games (abstract) |
| ART-35 | The Phoenix Project business simulation (promotional PDF) | GamingWorks via Microsoft CDN | https://query.prod.cms.rt.microsoft.com/cms/api/am/binary/RW1eZP7 | 2026-12-07 | Roles, rounds, format (vendor-provided) |
| ART-36 | The Site Reliability Engineering (SRE) Game | Xebia Academy | https://academy.xebia.com/us/?p=54112 | 2026-12-07 | 4-hour SRE simulation workshop |
| ART-37 | A Serious Game with Which to Introduce Users to the World of DevOps | R. Grande, A. Vizcaíno (CSEDU 2023) | https://www.scitepress.org/Papers/2023/119564/119564.pdf | 2026-12-07 | DevOps serious game, 5-student evaluation, "no prior DevOps game" |
| ART-38 | Raising Awareness about Cloud Security in Industry through a Board Game | Zhao, Gasiba, Lechner, Pinto-Albuquerque (Information 2021) | https://www.mdpi.com/2078-2489/12/11/482 | 2026-12-07 | CAT board game, automated plan evaluator |
| ART-39 | Gamification in software engineering education and training: systematic review | Computers (MDPI) 2024 | https://www.mdpi.com/2073-431x/13/8/196 | 2026-12-07 | Gamification as supplement (snippet only) |
| ART-40 | Virtualized games for teaching about distributed systems | NYU Polytechnic (hosted by Akamai) | https://www.akamai.com/site/en/documents/research-paper/virtualized-games-for-teaching-about-distributed-systems-technical-publication.pdf | 2026-12-07 | Existence only; not opened |
| ART-41 | Serious games for use in a higher education environment (networks game) | Bournemouth University | https://eprints.bournemouth.ac.uk/24320/1/Serious_Games_for_use_in_a_Higher_Educat.pdf | 2026-12-07 | Existence only; snippet |
| ART-42 | ServerSloth (Product Hunt) | unknown | https://www.producthunt.com/products/server-sloth | 2026-12-07 | Self-reported claims only |
| ART-43 | Chinilla (Product Hunt) | unknown | https://www.producthunt.com/posts/chinilla | 2026-12-07 | Self-reported claims only |
| ART-44 | I compiled Rust to WebAssembly to build a system design simulator | ronitdahiya, DEV | https://dev.to/ronitdahiya/i-compiled-rust-to-webassembly-to-build-a-system-design-simulator-that-runs-entirely-in-your-3j1n | 2026-12-07 | SysSimulator self-reported claims only |
