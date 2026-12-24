# arch_gm: long-term roadmap

Draft of 2026-12-07, reordered the same day; amended 2026-12-10 (a
milestone inserted at v0.7, the versions after it renumbered) and
2026-12-11 (a milestone inserted at v0.8, the versions after it
renumbered again): see "Inserted at v0.7 and v0.8" below; 2026-12-12
(more boxes moved into v0.5, spec D415); 2026-12-15 (four point
releases, v0.5.1 to v0.5.4, before v0.6, spec D548) and the same day
again (three of them renumbered v0.6.1, v0.7.1 and v0.8.1 and moved
after their new parent versions, spec D573; v0.8.1 since v0.7.2,
D574), and again (a new v0.5.2, the engine reorganized, spec D577):
see "Renumbered after v0.5.1" below; 2026-12-23 (v0.6's contents ruled, the
board meeting placed at v1.x, spec D661–D671).
The order is the proposal.
Version contents will be refined into specs one version at a time, as
db_audit_gm does. Everything up to v1.0 serves one goal: **show that the
system works**, with one local player, no accounts and no hosting (C14).
Going online comes after v1.0.

**Foundation first (C30).** v0.1 is headless. It establishes:
- the engine;
- the API;
- the hardened scenario contract;
- the GM and its skills;
- the playtester and its skills;
- the simplest catalogue and the simplest customer model.

The UI comes next, at v0.2. Each theme after that adds one subject and
ships:

- at least one GM-written scenario that exercises the theme, validated
  and playtested (P9);
- the engine features and actions it needs, in the API first and then in
  the UI, with E2E tests for the new UI options;
- the GM's and the playtester's skills updated for the new registry
  entries (P16).

Incidents from the [catalog](research/incidents-catalog.md) are listed
where they first fit, as material for that version's events.

## Overview

| Version | Theme | Player learns |
|---|---|---|
| v0.1 | **Foundation (headless):** engine, API, scenario contract, GM, playtester, simplest catalogue, simplest customer model | That a server has limits, that crashes happen, and that customers who suffer leave and take the cash |
| v0.2 | **UI:** the map, panels, speed control, live stream for observers later | (Same game, now visible) |
| v0.3 | **Customers and business, in depth** | Segments, journeys, contracts, delayed signals, opportunities, marketing pushes |
| v0.4 | **Sites and hardware:** office, shared premises, local network | That hardware fails, that you are the remote hands, and that the landlord's network is not yours |
| v0.5 | Data durability: more boxes, then backups and restore | That one box at the entry is a single point of failure and a box down fails only the journeys through it; that RAID is not a backup; RPO/RTO; off-site copies; tested restores |
| v0.5.1 | **Code quality:** a refactor, no new behaviour | (Same game; the engine and the UI reorganised so the next versions cost less) |
| v0.5.2 | **The engine reorganized:** the engine decoupled, no new behaviour (released 2026-12-22) | (Same game; the engine's parts separated so the next versions cost less) |
| v0.6 | Observability and alerting | That seeing costs money; golden signals; alerts and their levels; monitoring handmade, bought or rented as a service, each with its trade-off; monitoring that fails along with what it runs on |
| v0.6.1 | **The tick cost** | (Same game, cheaper per tick) |
| v0.7 | **The world around the company:** random events, competitors, the news feed | That small things go wrong and small chances come by all the time, to you and to others; that the company has competitors; that the news can foreshadow what is coming |
| v0.7.1 | **Moving boxes during a game,** the paths following | (Same lessons; a box can be moved during a game) |
| v0.7.2 | **Expandability:** a new kind is one object, registered centrally | (Same game; a new hardware kind or box kind added in one place) |
| v0.8 | **The service's architecture:** modules and where they run | That the software and the machines it runs on are separate choices; that a split has costs (a network hop and its delay, shared fate, noisy neighbours, more to deploy); that a module failing degrades the service rather than stopping it; which module sends what on a line |

| v0.9 | Scaling out | Load balancers, instances, caches, connection pools, the limits of adding instances; that replication is not a backup |
| v0.10 | Change management and maintenance | Deploys and config pushes as the top cause of outages; canary, blue/green, rollback; maintenance windows vs zero-downtime |
| v0.11 | Hosting models: leaving the office | Colocation, dedicated, cloud, managed; upfront payment vs running cost; lead times; commitments |
| v0.12 | Going global | Latency from distance, time zones, regions, CDN, DNS, regional outages, partitions |
| v0.13 | Contracts: SLI/SLO/SLA | Error budgets, SLA credits, burn-rate alerts, segments under contract |
| v0.14 | Third parties | Dependencies with their own outages: payment, e-mail, identity, CDN provider |
| v0.15 | Security | DDoS, credential stuffing, ransomware and immutable backups |
| v1.0 | First release: a campaign | A sequence of GM-generated scenarios from the office server to a global service |
| v1.x | Product evolution | New features and requirements, new customer profiles, opportunities that change the product, open-ended scenarios |
| v1.x | Online | Accounts, a public scenario library, saved games, observers, then a paid online GM |
| v1.x | Board meeting | That the platform is one voice among the company's: pricing, growth targets, hiring and campaigns decided with the player at the table, and the platform's capacity as a promise made to the board |


**What moved, and why** (reorder of 2026-12-07):

- **The GM, the validator and the playtester move from v0.3 into v0.1**
  (C30). They prove the contract before features pile onto it.
- **The UI moves out of v0.1 into v0.2.** The foundation is headless
  (C30).
- **Customers split.** The simplest model goes into v0.1, the full model
  into v0.3.
- **Sites and hardware are new, at v0.4** (Q8, research
  [on-prem-hardware](research/on-prem-hardware.md)). A 10-customer
  business starts in an office, and failing hardware is its first real
  incident. It leads straight into backups (v0.5): a dead disk is where
  "RAID is not a backup" is learnt.
- **Hosting models (v0.11) now come before going global (v0.12).** Going
  global presupposes leaving the office for colocation or cloud regions.

**Inserted at v0.7 and v0.8.** On 2026-12-10 (the owner's ruling, spec
D318): the world around the company (random events, competitors, the
news feed), right after observability and alerting; the versions after
it moved up by one (spec D319). On 2026-12-11 (the owner's ruling, spec
D405): the service's architecture, right after it; the versions after
it moved up by one again (spec D406). The numbers on this page are the
newest. Records written before each date (the decisions log, the
archives, v0.1 to v0.3's version folders, the concept notes, the UI/UX
tree's frozen versions) keep the numbers of their day; read them
through this table:

| Theme | Before 2026-12-10 | 2026-12-10 | From 2026-12-11 |
|---|---|---|---|
| The world around the company | — | v0.7 | v0.7 |
| The service's architecture | — | — | v0.8 |
| Scaling out | v0.7 | v0.8 | v0.9 |
| Change management and maintenance | v0.8 | v0.9 | v0.10 |
| Hosting models | v0.9 | v0.10 | v0.11 |
| Going global | v0.10 | v0.11 | v0.12 |
| Contracts: SLI/SLO/SLA | v0.11 | v0.12 | v0.13 |
| Third parties | v0.12 | v0.13 | v0.14 |
| Security | v0.13 | v0.14 | v0.15 |

**Renumbered after v0.5.1.** On 2026-12-15 (the owner's ruling, spec
D573, amending D548): of the four point releases planned before v0.6,
v0.5.1 stays; the other three move after later milestones and take
their numbers. Moving boxes comes before v0.8 because v0.8 decides
where modules run, and a placement that can change during a game is
its groundwork; expandability then moved to v0.7.2 (spec D574), so
v0.8 adds its kinds on it. Records written before the rulings (the
decisions log, v0.5.1's version folder, its wave log) keep the old
numbers; read them through this table:

| Theme | D548 | D573 | From D574 |
|---|---|---|---|
| Code quality | v0.5.1 | v0.5.1 | v0.5.1 |
| The tick cost | v0.5.4 | v0.6.1 | v0.6.1, after observability and alerting |
| Moving boxes during a game | v0.5.3 | v0.7.1 | v0.7.1, after the world around the company |
| Expandability (with ISS-007) | v0.5.2 | v0.8.1 | v0.7.2, after moving boxes, before the service's architecture |

The number v0.5.2 was then reused (spec D577): it now names the
engine reorganized, right after v0.5.1. In records written before
D577, "v0.5.2" means expandability (v0.7.2).

ISS-007 (the shop cannot order removable disks or NAS enclosures)
waits until v0.7.2 unless fixed on its own earlier.

## Versions

### v0.1: foundation (headless)

The simplest possible game, proven end to end without a screen. A scenario
written by the GM is validated, played by the playtester through the API,
and replayed identically.

- **Engine (Go):**
  - **Clock and randomness:** an integer tick clock (1 tick = 1 game
    second, C22), a fixed step, seeded PRNG streams per event source
    (P13), and the FMA-safe arithmetic rule (P6).
  - **Flow model** (simulation-models §8):
    - request rate into each box, utilisation, and latency from a
      queueing approximation;
    - saturation and errors when overloaded.
  - **Speed and "run until":** speed only changes the ticks run per real
    second (P4). "Run until" stops at the next alert, a date or the end of
    the month (C22).
  - **Cost per tick, measured.** A game year is 31.5 M ticks, and the
    measurement decides whether a quiescent macro-step is needed
    (time-model §4).
  - **Action log and replay:** every player action is stamped with its
    tick. Golden replay tests run on the one supported platform,
    x86-64 Linux (C41).
- **API and CLI (P8, P11):**
  - start or load a scenario, advance or run until, read state, act;
  - **list the available actions**, after the three layers of P17;
  - **visibility rules:** the API shows only what the player can see
    (P10). In the simplest scenario that is CPU% and mem% only.
  - **A tick-stamped state stream:** the UI (v0.2) and observers (v1.x)
    read this same stream (C15).
- **Scenario contract, hardened:**
  - a versioned schema (P5, P7);
  - **registries** for components, actions, events, objectives and
    segment traits (P16);
  - availability declarations (P17);
  - the **validator**: schema, a full deterministic run, and checks that
    every event fires and is felt (P9.1);
  - unknown types and versions are rejected loudly.
- **Simplest catalogue:**
  - one customer segment, one server, one database;
  - **actions:** restart a box; resize the server (CPU, RAM, disk);
  - **events:** a server crash, fixed or windowed (P13).
- **Simplest customer model** (a subset of customer-model §7):
  - one self-serve segment with active hours and one journey;
  - a satisfaction stock that falls fast and recovers slowly, with
    "no traffic, no effect" (C11);
  - a churn hazard on satisfaction, applied with an accumulator so that
    only whole customers leave;
  - simple acquisition (a steady rate scaled by satisfaction);
  - **cash:** monthly subscription revenue, monthly costs, a starting
    balance, and bankruptcy at zero (C11, C22). Money is stored as
    integers.
- **Objectives:** two or three types from P12 (survive until a date,
  reach N customers, never fall below a given cash level).
- **Game master** (C2, C17), as a Claude Code agent with skills following
  db_audit_gm's pattern:
  - a skill to write a scenario from a brief;
  - a catalogue skill listing the registries;
  - the scenario passes the validator before it is handed over.
- **Playtester** (C10, P9.2, P10):
  - an agent with its own skills, playing through the CLI and API, and
    seeing only what a player sees;
  - it writes a playtest report and a reference solution beside the
    scenario. Its job is viability only.
- **The simplest scenario ever:** ten customers, one server, one
  database, a crash at night (unnoticed), then a crash during business
  hours (felt). Written by the GM, validated, and playtested.

### v0.2: UI

- **Vue + Tailwind.** The style is pending the owner's choice; they lean
  towards A, Control Room (C29, ui_ux/explorations).
- **Map:** boxes, lines and dots. Dots follow rate and latency where
  monitored, and are decorative otherwise (C27). Gauges on each box.
- **Panels:**
  - cost: total, and the selected box's share;
  - customers and cash.
- **Speed control:** x1 to x10,000 and "run until" (C22), never slower
  than x1 (C28).
- **Hidden options:** unavailable options are hidden, behind one inert
  "more options locked" entry (C25).
- **The UI reads the tick-stamped state stream,** like every other
  client.
- **E2E test harness** (P9.3): the UI offers exactly the API's available
  actions.

### v0.3: customers and business, in depth

Builds on the customer-model research note.

- **The full customer model** ([customer-model](research/customer-model.md)
  §7):
  - several segments, each with its own active hours, journeys, Apdex
    thresholds, price and patience;
  - a remembered worst episode;
  - a grievance count;
  - contract segments that decide only at renewal;
  - acquisition through Bass diffusion with signed word of mouth and a
    reputation stock.
- **Traffic mix:** endpoints with different costs, and the read/write
  ratio.
- **Cash flow at realistic times** (C22): usage billed monthly, payroll
  at month end, monthly or yearly self-serve payments, enterprise invoices
  at net 30/60.
- **Signals without monitoring:** support tickets, social-media spikes and
  refund requests, each arriving with a delay (tickets 15–60 min, social
  2–10 min above baseline, refunds days).
- **Opportunities, minimal form** (P14):
  - The GM schedules an offer with its terms, its requirements and a
    deadline to answer.
  - The player accepts or declines.
  - Accepting can add a segment or an account, attach an objective or
    constraint, and unlock mechanics or catalogue entries (P17).
  - **Business opportunities** bring customers and deals. **Tech
    opportunities** bring providers, tools, discounts or free tiers.
  - Every later version reuses this to introduce its theme.
- **Marketing pushes** (C26, P18): campaigns, conferences, forum posts.
  - Each is a peak of prospects, converted according to how the service
    held up.
  - It arrives as an event (with or without notice), or as an
    opportunity the player can buy.
- **Event kinds completed** (P13): background rates and conditional
  triggers.
- **More objective types** (P12, C23) as the registries grow.

### v0.4: sites and hardware

Builds on the [on-prem-hardware](research/on-prem-hardware.md) note (Q8,
P19).

- **Sites** carry traits:
  - power profile: cuts per year, their length, storm season;
  - cooling;
  - network control: your own, or shared;
  - physical risk;
  - repair: who fixes it, travel time, where parts come from.

  This version brings the office and shared premises (an incubator or
  coworking space). The other sites come with v0.11.
- **Components with seeded, age-banded failure rates:**
  - disks, in RAID or not;
  - power supply, memory, RAID controller;
  - switch, router, ISP line;
  - UPS and air conditioning.

  Failure times are drawn only at install, repair or an environment
  change, so a tick costs one comparison. There are two rate presets:
  "modern" (Backblaze 2025) and "harsh" (the 2007 studies).
- **Effects in the flow model:**
  - **degraded RAID:** a rebuild, with a draw for a second failure or an
    unreadable sector;
  - **server down:** a power supply or memory failure;
  - **everything behind the gear down:** a switch or router failure;
  - **unreachable from outside:** an ISP outage;
  - **site down:** a power cut longer than the UPS runtime, or an air
    conditioning failure in summer;
  - **site lost:** theft or fire.
- **Repair actions:**
  - go on site, as the player's own "remote hands";
  - swap a part: from spares, under a next-business-day contract, or by
    ordering one (slower during a hardware shortage);
  - rebuild an array, open a ticket.
- **Counters, each with a cost:** UPS, RAID level, spare parts, a second
  switch, a second ISP from another provider, a support contract.
- **Shared premises:**
  - bandwidth contended with other tenants;
  - no control over the firewall, port forwarding or a static IP;
    possibly carrier-grade NAT;
  - a shared public IP blacklisted because of another tenant;
  - the landlord rebooting the network without notice (GM-scheduled
    events);
  - paid add-ons: a static IP, dedicated bandwidth.
- Incident material: OVHcloud 2021 (fire). Gaps to keep in mind: no
  primary source for power-supply, office-switch or consumer-router
  failure rates.

### v0.5: data durability

- **More boxes, first** (the owner's ruling, spec D415): on the
  hardware layer only, as its own part of v0.5, built before the
  backups, whose "another box" destination needs it. Working notes:
  [topology-and-call-trees.md](../specs/topology-and-call-trees.md).
  - **Any map of boxes and lines:** several servers, several
    databases; the limit of one server and one database since v0.1
    goes. One box is one part of the service, a box of kind `server`
    (the owner's "service A"); an API gateway is a server box that
    passes requests on. No new component kind; load balancers and
    instances stay v0.9's.
  - **Journeys as call trees,** not chains: the gateway calls the
    auth database, then service B, which calls its database. A
    call's response time is its own time plus its children's, one
    after the other.
  - **Failure follows the tree:** a box down fails only the journeys
    through it; the customer model already sees this per journey.
  - **The owner's worked example,** the first scenario candidate:
    customers, an API gateway, three services each on its own box, a
    main database behind them and an auth database behind the gateway
    and service A. With the gateway down, every journey fails and
    everything behind it stays up, idle and healthy-looking: a single
    point of failure at the entry.
  - **Names:** box ids such as `api-gateway-1`, `db-auth-1`, the `-1`
    anticipating v0.9's instances: the game master's guidance, not a
    rule (spec D416).
  - **Cost:** about as large as the backups; the rest of the engine
    that assumes "the server, then the database" (the simulation's
    order, the validator, the map's layout, the player view, hardware
    placement, the generated catalogues) is scoped by v0.5's master
    spec. Settled in
    [topology-and-call-trees.md](../specs/topology-and-call-trees.md)
    (spec D415–D432): how a call tree is written, circular
    dependencies, journeys that require another, internal and
    third-party traffic, how traffic loads a box's CPU, memory, disk
    I/O and space, lines' rates for bulk transfers, and the lanes;
    object storage, a new box kind for backups and static files, and
    the data-loss events off-site copies answer (spec D433–D437).
- **Data durability, settled:**
  [data-durability.md](../specs/data-durability.md): backups for every
  box kind, the policy at the centre with its cost shown, and two
  buttons, backup and restore (spec D438–D452).
- **Status:** both parts consolidated into the
  [v0.5 master spec](../specs/versions/v0.5/master-spec.md), approved
  by the owner on 2026-12-14 (spec D472).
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
- **RAID is not a backup either:** v0.4's degraded arrays and rebuild
  failures meet backups here.
- **Events:** disk failure, accidental deletion (a RAID mirror copies
  it, so the mirror doesn't save you), ransomware, a cloud region's
  outage, silent backup failure (spec D437, D447). An unreachable or
  full target is no event: it follows from sites, lines and capacity.
- Incident material: GitLab 2017, OVHcloud 2021, Atlassian 2022.
- **Prepares for v0.8** (spec D407; nothing of v0.8 built here):
  - a backup belongs to the data it copies (a database's data), not to
    the machine the data sits on: the policy, the size, the restore
    and the data lost name the data;
  - nothing ties a restore to the machine the data came from;
  - a box at v0.5 is one part of the service; at v0.8 it reads as one
    module placed on one box, so nothing built here is thrown away.

### v0.5.1: a point release before v0.6

The owner's direction of 2026-12-15, after v0.5's
[global review](../specs/versions/v0.5/global-review.md) (spec D548):
four point releases, each scoped in its own spec session before it is
built. The same day the other three moved after later milestones
(spec D573, D574): v0.6.1, v0.7.1 and v0.7.2 below. v0.6 follows v0.5.1,
after the owner's spec session on monitoring.

- **v0.5.1, code quality.** A refactor: SOLID, no god object (such as
  `sim.Game`), one minimal responsibility per object, DRY where it
  matters, enumerations for object types. A senior agent owns its
  design.

### v0.5.2: the engine reorganized

The owner's ruling of 2026-12-15 (spec D577): v0.5.1 left the engine
too tightly coupled, so the heavy structural work it left as debt
comes next, before v0.6. Durability's ports designed and durability
extracted from the game (its cycle with the site hardware and
continuous shipping among it, spec D572); the flow plan extracted with
its slots (the flow's seams v0.5.1 left unbuilt, spec D576); the rest
of the game object's coupling. No new behaviour but bug fixes.
Released 2026-12-22 (spec D657):
[release notes](../specs/versions/v0.5.2/release-notes.md).


### v0.6: observability and alerting

The owner's rulings of 2026-12-23 (spec D661–D670), after the
[pre-spec review](../specs/versions/v0.6/README.md).

- **Already there** (since v0.1): what is not monitored is marked so,
  never shown as zero (P10); the player sets alert rules, and a firing
  alert slows the game to x1 (P3); the free host metrics die with their
  box. All of it stays free (spec D668).
- **New figures to buy** (spec D661): request figures (the golden
  signals: latency, traffic, errors, beside the saturation already
  shown), how busy a disk is, and an outside check, which sees the
  service as customers do.
- **Three sources of monitoring** (spec D667): handmade scripts, free and
  few; software bought for one of the player's own boxes; a service
  hosted by a provider, billed monthly per box. Paid monitoring is
  bought, and stopped, at any time during a game.
- **Where monitoring runs matters:** software on a box uses its capacity
  and fails with it; a provider outlives the player's failures and has
  outages of its own.
- **Logs and traces as counts** of errors and warnings, nothing more
  (spec D665); their detail comes with v0.8.
- **Its own window** (spec D662), apart from the side column: the graphs,
  the alerts set on each, and installing monitoring. The side column
  shows the graphs pinned for the box, three at most.
- **Alert levels** (spec D663): a warning notifies, a critical alert also
  drops the speed to x1; a rule may watch an average over a period.
- **Going blind shows** (spec D669): a figure that stops arriving shows
  as stopped, its alert never as resolved, and the game does not say why.
- **Backups:** alerts on them (spec D661); **an overview of every backup
  policy** (owner's ruling, spec D482): every policy and every copy on
  one screen, the 3-2-1 rule at a glance (three copies, two kinds of
  media, one off site); v0.5's screens read backups per box only.
- **A data loss the player is told about** drops the speed to x1 (spec
  D670).
- **Not in v0.6:** editing the map; alerts that act by themselves
  (automated remediation, spec D664; alerts are designed to allow it
  later); the capacity estimate, which goes with the board meeting to
  v1.x (spec D666, D671); timed silences and forecasts.
- Incident material: AWS S3 2017 (status page down), Facebook 2021.
- **Prepares for v0.8** (spec D407; nothing of v0.8 built here):
  - a metric and an alert rule name what they watch by its kind and
    id, so they can watch a machine today and a module later; host
    metrics stay the machine's, request metrics the software's;
  - monitoring is software that runs somewhere: "where monitoring runs
    matters" is said of the machine it runs on, which v0.8 turns into
    a placement.

### v0.6.1: the tick cost

Was v0.5.4 (spec D548, renumbered by D573). The per-tick cost brought
down; a senior executor owns it. Scoped in its own spec session. The
flow's seams it was to rely on (the flow plan's slots) come in v0.5.2
(spec D577).


### v0.7: the world around the company

Added 2026-12-10 on the owner's ruling (spec D318), named by the owner
(spec D328). One milestone, three parts: random events, competitors,
the news feed. A roadmap-level plan: its master spec comes when it is
prepared.

- **Random events:** a library of minor events
  valid in any scenario. **The game master owns it,** as it owns the
  hardware catalogue (v0.4): one file per entry, a check, a generated
  reference and a game master's skill of its own (spec D320).
  - **Minor incidents:** a dead disk, and the like.
  - **Minor offers:** a discount on a catalogue product (there whether
    the player uses it or not), a small customer contract, good or bad
    publicity (press coverage, a news leak).
  - **A roll every 2 to 3 days,** the gap drawn at random between the
    two, not v0.3's background rate (a Poisson process): about one
    event on the player every 15 days, 2 to 3 news items a week in
    all; how it is drawn deterministically is the spec's (spec D330).
  - **Each scenario opts in;** the game master chooses entries,
    excludes some, overrides them, may lengthen the gaps (never
    shorten them) and keeps quiet periods: no random event within 48
    hours of an event the game master declares felt, nor inside a
    quiet window it sets; a roll that falls there is dropped whole,
    news included, not moved (spec D332).
  - **Resolved into the scenario's canonical JSON,** as hardware models
    are, so a save replays the events it was played with. Built on
    v0.3's offers (event kind `opportunity`) for minor offers.
  - **Wording with placeholders** from a closed list (the competitor,
    the part, the amount, the site, the segment), filled by the engine
    when the event lands (spec D333).
  - **"Minor" is enforced, not hoped for:** caps per entry (money,
    customers, duration), and the validator checks that turning the
    library off leaves the idle run's result unchanged, as the
    felt-or-unnoticed ablation does for one event.
- **Competitors:** fictional companies, never real ones; a small shared
  list (the game master's, spec D320) that a scenario may override.
- **The news feed:** an ambient channel, neither a notice nor an
  alert, in the player view, the API, the stream and the UI, so the
  playtester sees it too.
  - A random event that does not apply to the player's company (a dead
    disk where the company has no disks) still lands: as news about a
    competitor. Each event lands on the player's company on a 1 in 6
    chance (a d6), otherwise on a competitor; one picked for the
    player that does not apply falls to a competitor (spec D329).
  - A competitor's incident is news only in v0.7; its customers
    looking elsewhere is a lever for later (spec D331).
  - The game master's own events may use the feed too: news
    foreshadowing a parts shortage, or a provider's outage to come.
  - Large-scale network events (an internet exchange point losing
    capacity) are news only here: the engine gains no network delay in
    v0.7 (spec D327); it comes with v0.8's hop between machines, and
    latency from distance with going global and the eras (spec D412).
  - **Flavour news,** one item a day: the world going on, with no
    effect on the game whatsoever (spec D334). Text-only entries of
    their own kind in the same library, so no effect is possible;
    their own seeded stream, so they never shift another draw; the
    scenario may switch them off; quiet periods drop them too (spec
    D335).
  - The feed's volume: about 7 flavour items and 2 to 3 random-event
    items a week, plus the game master's own news. For the design
    (ux-writer): whether, and how, the feed tells flavour from news
    that matters.
- **Prepares for v0.8** (spec D407; nothing of v0.8 built here):
  - a random event's target names its kind (a machine, a part, a site;
    later a module or a data store), so an incident in the software
    (a memory leak, a stuck scheduled job) can join the library
    without changing its shape;
  - the closed list of placeholders (spec D333) can gain a module.
- Every question raised with it is settled (spec D327–D335); the rest
  is for its master spec.

### v0.7.1: moving boxes during a game

Was v0.5.3 (spec D548, renumbered by D573). A box can be moved during
a game, the paths following the move. Adding or removing a box during
a game is out of scope; alerts and sensors come with v0.6, which does
not edit the map (spec D661). What a move is exactly is the scoping
session's. It comes before v0.8, which decides where modules run: a
placement that can change during a game is its groundwork.

### v0.7.2: expandability

Was v0.5.2 (spec D548), then v0.8.1 (D573), moved to v0.7.2 (D574). A
new hardware kind is one object implementing a hardware interface, in
a package of its own when it is complex, registered in one central
place; the same for box kinds; the UI built on the same principles,
with no hard-coded list of kinds (ISS-007). v0.8 adds its kinds on it.


### v0.8: the service's architecture

Added 2026-12-11 on the owner's ruling (spec D405), with network and
data traffic folded in (spec D409). Named by the owner: a unit of the
service's software (the owner's "service") is a **module**, modules
deployed together a **deployable unit** (spec D411). A roadmap-level
plan: its master spec comes when it is prepared.

- **Old scenarios are upgraded, not kept loading as they are** (spec
  D498, D501): the software layer changes what a scenario is, so it
  brings a contract MAJOR, scenario format 2 and an upgrade path for
  earlier scenarios.
- **The software apart from the hardware.** Until now a box is at once
  the software and the machine. v0.8 separates:
  - **the software:** the service's modules, units of its code, each
    with its own workload and load profile;
  - **the hardware:** the machines, sites and lines v0.4 brought;
  - **placement,** which links them: which module runs on which
    machine. The player manages both.
- **Workloads drive load in different ways.** v0.5 already brings
  workloads on boxes, scheduled, per active customer or steady, for
  internal traffic and third parties' inbound traffic (spec D427,
  D428); v0.8 attaches them to modules and adds the one fed by another
  module. The game does not care why a module exists, only what it
  does:
  - per request: the customers' journeys, as today;
  - per active customer: e.g. checking traffic for every family on a
    trip, which grows with the customers using the service, not with
    their requests;
  - on a schedule (a scheduled job): e.g. local event listings checked
    three times a day;
  - fed by another module: e.g. an aggregator pulling what the others
    produced and sending a flow of push notifications.
- **The owner's worked example,** the first scenario candidate: a
  family-vacation planner, for trips of 1 to 2 weeks:
  - a front API, and behind it reservations, user management, admin
    and finance;
  - activity monitoring, split into one module per kind of data
    gathered (traffic, strikes, EV charging availability, weather,
    local events), each with its own load curve and needs;
  - an aggregator sending push notifications;
  - all of it runs as one monolith without trouble; scaling it is what
    gets complicated.
- **Splitting is the game,** with as many valid splits as CTOs. The
  player decides which modules are deployed together, where each runs,
  and whether one calls another directly or through a message queue.
  Each choice has a cost:
  - a network hop between machines: a **network delay** added to the
    request's response time, and one more thing to fail (spec D412);
    modules on one machine call each other without that delay, and
    only that: the call still costs its work, and fails if the module
    called is down;
  - shared fate for modules on one machine, and noisy neighbours;
  - a shared database coupling the modules that use it;
  - each deployable unit added is one more to deploy, patch and
    monitor.
- **The starting shape is the game master's,** per scenario: not every
  scenario starts as a monolith.
- **Customers meet a module's failure.** v0.5 already fails only the
  journeys through a box that is down (spec D415); v0.8 adds a module
  failing on a machine that stays up, with the modules beside it still
  serving: customers perceive a degraded service rather than a full
  outage. A journey's **weight** (how much it matters to the customer,
  v0.3) is the likely hook.
- **The map gains a second view:** a logical view of the modules beside
  the physical one (machines, sites, lines), linked by placement. Its
  design is ux-writer's at v0.8.
- **The player character gains a say in the service's architecture,**
  how it is built (spec D408). What the service does and its price
  stay the company's (spec D303).
- **Its neighbours:** v0.5 brings any map of boxes and lines and
  journeys as call trees (spec D415), which v0.8 reads as modules
  placed on boxes; v0.9's scaling out scales one module rather than
  the whole app, and brings load balancers and more instances; editing
  the architecture is v0.8's. v1.x's product
  evolution (features adding endpoints) is unchanged. v0.5 to v0.7
  prepare for it (spec D407): each keeps the data, the software and
  the machine apart where it touches them.
- **Network and data traffic** (folded in by the owner's ruling, spec
  D409). Since v0.5 a line shows one lane per traffic source, without
  figures; v0.6's monitoring adds request figures (spec D661).
  - **Traffic attribution:** which module sends what on a line, so the
    player sees which one hogs the system (one with ten times the
    requests per second of another suggests a split). Not a full
    classification by endpoint.
  - **Several notification channels to the same recipient:** a push
    notification, an SMS or an e-mail to the same customer; possibly
    several links to the same third party.
  - It complements v0.6's observability.
- **Logs and traces in detail** (owner's ruling, spec D665): their types
  and contents, on v0.6's counts of errors and warnings.
  - A note: it overlaps third parties (v0.14), since the providers that
    deliver SMS, e-mail or push notifications are third parties; v0.8
    reaches the customer by several channels, v0.14 brings the
    providers' own outages, prices and limits.
- **The engine's `sim.Game` brought within the per-type limits** (40
  methods, 20 fields) before v0.8 closes, which ends its temporary lease
  (spec D650), now at 56 methods and 25 fields; its two lines then leave
  `tools/quality/type-exceptions.txt`. No behaviour changes. Candidate
  splits, for the version's structural design to settle:
  - the 15 commands that span several subsystems, as a commands type;
  - the 19 tick phases, as a tick type;
  - the 25 fields, held in groups.
- Every question raised with it is settled (spec D405–D412); the rest
  is for its master spec.


### v0.9: scaling out

- **Scales one module, not the whole app** (spec D405): instances of
  the module that needs them.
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


### v0.10: change management and maintenance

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
  - zero-downtime techniques now that v0.9 brought redundancy;
  - maintenance debt growing when deferred.
- **Coming after scaling out (v0.9) is deliberate.** Before redundancy, every maintenance
  needs downtime, and that lesson can show up earlier as a single "patch
  needs a reboot" event. After v0.9, the player can buy the downtime
  away.
- **Start-up order** (spec D426): a box that cannot come back up
  because its dependency needs it, the cold-start trap of a circular
  dependency, which v0.5's maps may hold.
- Incident material: Knight 2012, CrowdStrike 2024, Cloudflare 2019 and
  2025, Fastly 2021.


### v0.11: hosting models: leaving the office

- **Builds on v0.4's sites.** Moving out is a lesson: each step hands a set
  of risks to someone else, for a price (shared responsibility).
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


### v0.12: going global

- **Geography:** customer segments in regions; latency from distance;
  handshake round trips.
- **Several regions and zones:** replication across regions (sync vs
  async).
- **CDN and edge caching; DNS and failover between regions.**
- **Events:**
  - regional outage;
  - packet loss for one region;
  - a network partition between your nodes, with split-brain risk;
  - a CDN provider outage;
  - candidate (spec D327): an internet exchange point losing 30% of
    its capacity, raising response times for a few days while the
    servers look healthy, announced in the news feed (v0.7).
- **Networking is worked on here together with the eras** (v1.x)
  (spec D327, D412): latency from distance on top of v0.8's network
  delay between machines.
- **"Unnoticed at night" ends:** some region is always awake.
- Incident material: AWS us-east-1 2021 and 2025, GitHub 2018, Google
  Cloud 2019 and 2025.


### v0.13: contracts: SLI, SLO, SLA

- **SLIs and SLOs:** the player defines them per journey and segment.
- **Error budgets and burn-rate alerts.**
- **Enterprise segments under contract:** they cannot churn mid-term
  but may not renew, and SLA breaches cost credits.
- **Credits and churn are measured differently.** Credits use the
  contract's own measurement window; churn uses what customers perceived.
  A player can pay no credits and still lose the account.
- **Optional status page:** incident communication affects trust.


### v0.14: third parties

- **External dependencies the service needs:** payment, e-mail, identity,
  maps, and so on. Each has its own availability, latency, price and
  rate limits.
- **Patterns:** timeouts, retries with backoff and jitter, circuit
  breakers, fallbacks, graceful degradation, a second provider.
- **Inbound integrations belong here beside outbound** (spec D428):
  third parties that send events into the service (a payment
  provider's webhooks, a partner's integration). v0.5 brings the
  source, its lane and its load, with events it fails to accept lost
  and counted; here, the sender's
  behaviour (its retry policy, delivery delays, rate limits), events
  tied to the business (one per invoice), what a lost or late event
  costs, and a contract or SLA with the partner. A sender's burst of
  retries on recovery is v0.9's retry storm.
- **Events:** a provider outage, a provider changing its API or prices,
  an expired certificate, a time-related bug.
- Incident material: left-pad, Let's Encrypt root 2021, Google User ID
  2020, Teams certificate 2020.


### v0.15: security

- **Attacks:**
  - DDoS (capacity, CDN, rate limiting);
  - credential stuffing (rate limiting, login protection);
  - ransomware (immutable off-site backups).
- **Each counter costs money and adds a dependency,** like everything
  else.
- **Research first:** a security research note, which does not exist yet.

### v1.0: first release

- A campaign of GM-generated, validated scenarios, from the office server
  to a global service, each playtested.
- An end-of-scenario summary computed by the engine: cash curve,
  incidents, what customers felt, comparison with the playtest's reference
  solution. There is no LLM at play time (C17), so the debrief is computed
  too.
- A demonstration-ready local build: one command starts the server and
  the UI.

### v1.x: the board meeting (after v1.0)

Added 2026-12-10 on the owner's input (spec D294) as a candidate without
a version; placed at v1.x by the owner on 2026-12-23 (spec D671).

- **The player takes part in the company's decisions,** beyond
  approving offers: a recurring board meeting where pricing, growth
  targets, hiring and campaigns are decided with the player at the
  table ([player character](../specs/player-character.md) §3).
- **Where the player may take part in pricing** (not theirs, nor
  consulted on, until then: spec D303) **and where consultation
  arrives:** offers on which the player's answer is advice, with the
  chance of being overruled (until then every offer binds: D304).
- **The capacity estimate** is used there (spec D305, D666): the player
  tells the board how many customers the platform can hold. The figure
  is the player's own, read from their monitoring; the engine computes
  none.
- To decide when it is specified: its place among the v1.x items, how
  often the board meets, and what the player's vote weighs.

### v1.x: product evolution and open-ended play (after v1.0)

- **The service changes during a game** (C19):
  - feature releases bring new endpoints, journeys and resource
    profiles, and ship as deploys (v0.10's risks apply);
  - new customer profiles appear;
  - opportunities, in place since v0.3, can now change the product
    itself, not only bring customers and unlocks.
- **Open-ended scenarios** (C20): no fixed end; scored on growth and on
  how long the company lasts. Content comes from a pool the GM writes in
  advance, or from a deterministic generator.

### v1.x: eras: playing in the past (after v1.0)

- **Scenarios set in earlier eras of the commercial web** (C37), from the
  mid-1990s on: fewer tools and options, and other categories of
  problems, such as slow or costly long-distance links, a network not
  scaled for global traffic, servers bought and installed by hand with
  weeks of lead time, no cloud, CDNs only just appearing.
- **An era is mostly data:** a dated catalogue (what exists, at what
  price) and the world's parameters (network latency and bandwidth,
  hardware lead times). The per-scenario availability already in place
  carries most of it. Network delay arrives with v0.8's hop between
  machines; latency from distance is designed with going global
  (v0.12) to serve both (spec D327, D412); an internet exchange point's
  lost capacity is a candidate event.
- To decide when it is specified: whether an era can advance during a
  game (a technology arriving as a scenario event), and a research note
  on the history of web infrastructure.

### v1.x: online (after v1.0)

- **Hosting the server; accounts and login; PostgreSQL** for users,
  saved games and the scenario library. Until then the game runs locally,
  and building and starting it locally is for development.
- **Shipped with a Dockerfile** (C42, from v0.1): it builds an image of
  the server, the UI and the database started together, for x86-64
  Linux, the one platform the determinism promise covers (C41). Where
  the image is hosted is decided at the online stage; until then it is
  never published.
- **Online testing and first hosting** on the project's own VPS
  (x86-64, Debian, Docker), whenever useful before the online stage:
  the image is built there from the Dockerfile.
- **Observers** (C15): read-only viewers of a game. Live watching comes
  first: extra WebSocket subscribers. Replay is also wanted: the action
  log replayed into a viewer, with its own speed control and seeking.
- **Online GM:** limited, for paying users (C9). Its output goes through
  the same validator and playtest (P7).

## Cross-cutting tracks

These run through every version rather than belonging to one.

- **Determinism:** golden replays from v0.1, on x86-64 Linux only (C41).
- **GM and playtester skills:** every new registry entry ships with its
  line in the GM's catalogue skill and what the playtester needs to use
  it (P16). **Data the GM owns that several scenarios share** gets its
  own folder, its own check, a generated reference and its own skill;
  what lives in one scenario stays in `scenario-writing` (spec D320).
  The hardware catalogue (v0.4) is the first; candidates: v0.7's random
  events and competitors, v0.11's hosting providers, v0.14's third
  parties.
- **The software apart from the hardware** (spec D405, D407): from
  v0.8 a machine and the modules it runs are separate things. Until
  then, every version names what a mechanic acts on by its kind and id
  (the data, a machine, a part), never "the box" where it means the
  software or the data it holds, so v0.8 adds a kind instead of
  untangling one.
- **Teaching layer:**
  - each mechanic explains itself (why a request failed, why a customer
    left), as Server Survival's failure badges do;
  - the project's [lexicon](lexicon.md), which the game uses on screen;
  - a **blameless post-mortem** at the end of each game (C38), generated
    procedurally from the replay, never by an LLM: the timeline of
    incidents, what customers felt, customers lost and not won, money.
    v0.1's end-of-game result already holds its raw material.
- **Balancing:**
  - prices derived from the costs note, rounded and labelled as game
    prices;
  - customer parameters tuned with LLM playtests.
- **Research:** one note per new theme before its version is specified
  (done: customer model, time model, on-prem hardware; to do: the
  service's architecture, security, change management, global
  networking).

## Risks

- **The customer model carries the game.** If it feels arbitrary, nothing
  else matters. That is why the simplest model is in the foundation and
  the full one at v0.3, before most features, and why its parameters
  should be scenario data, not code.
- **Speed vs fidelity.** At x1000, events shorter than a tick blur. The
  tick size and the slowdown on alerts need to be designed together.
- **Too many features.** Server Survival has 26 services. Each version
  should add the few components its theme needs, not a catalogue.
- **LLM playtests cost time and money.** Keep them per scenario at
  publication, not per commit.
