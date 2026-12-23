# Extension points: where each later version plugs in

Status: draft v12 (2026-12-23: the v0.6 row as ruled, spec D661–D671);
v11 (2026-12-14: the v0.8 row brings a contract MAJOR,
scenario format 2 and an upgrade path, spec D501); v10 (2026-12-14: the v0.5 row states the settled more
boxes, D415–D432); v9 (2026-12-14: the v0.5 row points at the more-boxes
proposals, O56, O58–O62); v8 (2026-12-12: more boxes moved from the v0.9 row into
the v0.5 row, spec D415); v7 (2026-12-11: the v0.8 row inserted, the versions
after it renumbered again, spec D405–D407, D409, D411, D412); v6 (2026-12-10: the v0.7 row inserted, the versions
after it renumbered, spec D318, D319); v5 (2026-12-10: how v0.4 uses its row, and the player's
time cost, below the table); v4 (2026-12-09: how v0.3 used its row);
v3 (2026-12-08: v0.2's Origin check noted).
Feeds the master spec §19; the master spec is authoritative.

v0.1 builds the smallest game, but its shapes are chosen so that every
later version of the roadmap adds entries and widens rules rather than
changing structure. This table is the check: for each version, where it
plugs in, and what v0.1 must therefore not do. A v0.1 design change that
breaks a row here is a scope event to raise with the owner.

| Version | Theme | Plugs into (v0.1) | v0.1 must not |
|---|---|---|---|
| v0.2 | UI | the HTTP API and the SSE stream ([api.md](api.md) §6, §7), the actions listing with `more_locked` ([visibility-and-availability.md](visibility-and-availability.md) §3), live games with join and leave, the speed ladder and run until, alert rules and the `alert` and `speed` messages, frames with min/max/mean; how the UI notifies a firing alert (settled: on screen, no sound, D86) and whether closing it leaves the game (settled: a lease, D85); the Origin check ([api.md](api.md) §6) refuses a UI served from any other origin (a development server, say), so v0.2 serves its UI from `archgm serve` (D87); E2E parity tests compare the UI's offered actions with the listing | put any rule in a client; let a transport bypass the session or the view; emit frames that carry only the last state; give any client a way to stop the clock other than leaving |
| v0.3 | Customers in depth | new segment kinds (`contract`) and trait models (peak-end satisfaction, Bass acquisition, anniversary and invoice billing) chosen per segment ([scenario-format.md](scenario-format.md) §5); several journeys per segment (the journey is already a step list), each weighted, so a chatty journey does not drown out a critical one; signals as new notice kinds fed by delay lines in the minute layer; opportunities as an event kind plus a player decision action, unlocking entries by changing the availability state; marketing pushes as event kinds that modulate the segment's arrivals, with newcomers keeping their own satisfaction for a while (a group per arrival wave) and churned customers going to a pool rather than straight back to the market; per-customer billing dates, with customers held as groups by billing day; background and conditional timings beside `at` and `window`, each on its own PRNG stream; more objectives, and a shared `during {from, to}` parameter giving every objective both judging modes (at an instant, over a period); realistic cash timing as new ledger kinds and dated queue entries; the felt/unnoticed check generalised from one satisfaction number to each segment's whole customer state | hard-code one segment, one journey or one billing day outside the trait models; assume one customer count per segment in the ledger code; tie notices to monitoring; draw randomness from a shared stream |
| v0.4 | Sites and hardware | sites as a property of boxes (a new optional block and field: an addition, so no format version change); hardware components as registry entries with failure draws on their own streams, drawn at install, repair or environment change (a queue entry, so a tick costs one comparison); failures reuse box states (`down`) and the crash mechanics; repair actions with durations reuse the restart/resize completion mechanism; hardware paid at order as a ledger kind | assume every box is a cloud VM in the engine core (the "billed while crashed" rule belongs to the cloud rate card); make box states a closed set in the API |
| v0.5 | Data durability | first, more boxes (D415): the topology rule widens to any map of boxes and lines (several servers and databases, the format unchanged, box ids and labels as they are); a journey's steps become a call tree, a call's `R` and `hold` its own plus its children's in sequence, the chain the one-child case (D423); one FIFO queue per box and shared call classes as they stand; failure through the per-journey exposure v0.3 already weights; settled in [topology-and-call-trees.md](topology-and-call-trees.md) v5 (D415–D432): `id`/`from` on steps, journeys that `require` another with blocked requests counted failed, cycles in the box graph with a back edge read from the previous tick, `workloads` (internal and a third party's inbound traffic) as call trees with a driver registry, third parties as map nodes, resource profiles by component kind and per-step costs (`mem_mb`, `io_ops`, `io_kb`, `writes_kb`; an I/O queue after the CPU's, §9, D422, D429), lanes existing in the player view and their traffic in the omniscient stream, a per-box class index; then database data size as new state on the `database` component; backup policies as registry entries attached to the data a box holds, not to the box (D407), with their resource and money costs as ordinary flow load and ledger lines; restore as an action with a duration; data loss as a customer-model shock (a satisfaction-model input) | let satisfaction depend only on Apdex (keep the minute inputs a struct that can grow); assume a chain path in the flow code, or key state by "the server" or "the database" instead of box id |
| v0.6 | Observability and alerting | monitoring from three sources (handmade, bought, a service), bought and stopped during a game ([visibility-and-availability.md](visibility-and-availability.md) §6, D667): nothing sells or ends a monthly service today, and a registered box sensor is on every box, free, so both need a mechanism of their own; request figures, the disk's busy share and counts of logged errors and warnings (D661, D665), which the alert rules ([api.md](api.md) §3) can then watch: journeys' errors have a minute sum, latency and the disk's busy share have none yet; an outside check; an alert level carried by the rule, a warning keeping the speed (D663), with room for an action on firing later (D664); an average over a period in a condition (D663); a stopped figure told apart from a resolved alert (D669); monitoring's health tied to where it runs; alerts on backups and the overview of every policy (D482); a told data loss dropping the speed (D670). Not in it: the map's editing, silences, forecasts, the capacity estimate (v1.x) | expose any observable without a granting sensor; evaluate an alert rule on hidden state; hard-wire the drop to x1 outside the alert step (today the live server decides that every firing alert holds the speed) |
| v0.7 | The world around the company: random events, competitors, the news feed (D328) | a game-master-owned library of minor events and a list of fictional competitors, each in its own folder with its check, generated reference and skill (D320), resolved into the scenario's canonical JSON as v0.4's hardware models are; entries as events rolled every 2 to 3 days (a new timing beside v0.3's background rate, on its own stream, D330), landing on the player on a d6's 1 (D329) and, for minor offers, the `opportunity` kind and its typed effects; per-entry caps checked by the validator, and an ablation run of the whole library beside the per-event felt-or-unnoticed check; the news feed as its own section of the player view and its own stream message, beside notices and alerts; placeholders filled when an event lands (D333); quiet periods dropping a week's draw (D332); a competitor's incident as news only, its customers looking elsewhere a later lever (D331); large-scale network events as news only (D327); flavour news, text-only entries of their own kind on their own stream, one a day (D334, D335) | route news through notices or alerts; let a roll's draws depend on the scenario's content (D329); let an entry's effect exceed its caps |
| v0.8 | The service's architecture: modules and where they run (D411) | the software apart from the machines: modules as a new scenario block, each with a workload (per request, per active customer, on a schedule, fed by another module) and its load; a journey's steps name a module where they name a box today (`{box: app, cpu_ms: 40}`), placement resolving a module to the machine that runs it, so a machine's load is the sum of its modules' call classes; module-to-module calls direct or through a message queue (a buffer between two steps); the network hop between machines as a failure point and a network delay, a step term in `R_tot`, none between modules on one machine, where the call still costs its work and fails with the module called (D412); traffic on a line attributed to the module sending it, as new observables for v0.6's sensors; logs and traces in detail, on v0.6's counts (D665); notification channels as a module's outputs to one recipient (D409); shared fate and noisy neighbours from the flow layer's shared box queue as it stands; the starting shape per scenario, the game master's; partial failure narrowed to a module's failure on a machine still up, through the per-journey exposure and Apdex v0.3 already weights (a journey's `weight`, the likely hook, D405; a box down already fails only its journeys from v0.5, D415); a v0.5 box read as one module placed on one box; a second view of the map in the player view and the stream; a scenario contract MAJOR and scenario format 2, with an upgrade path that brings format-1 scenarios to format 2, specified in that version's spec (D501) | assume a box runs exactly one thing; name a module, its data or its metrics by the box that runs it; key backups (v0.5), metrics and alert rules (v0.6) or a random event's target (v0.7) by box where they mean the data or the software (D407) |
| v0.9 | Scaling out | instances of one module (D405), more boxes of one kind beside the map v0.5 widened (D415); load balancer as a component routing rates over lines; per-instance queues; cache hit ratio and warmth as box state; connection pools as `max_queue`-like limits; USL contention on shared components; retries and wasted work as next-tick load in the flow layer | assume a two-step path in the flow code (it is written for k steps); key state by "the server" or "the database" instead of box id |
| v0.10 | Change management | deploys and config pushes as event kinds (fixed, windowed, background) with outcome draws on their streams; rollout policies as registry entries; maintenance windows as an action scheduling a queue entry; announced maintenance as a notice | assume actions take effect instantly and completely (actions already have durations and completions) |
| v0.11 | Hosting models | providers as rate cards (billing shapes: per second, monthly, upfront plus depreciation), lead times as delayed completions, commitments as ledger obligations; the usage meters already record seconds per size, priced at billing | bake one price formula into the ledger (charges are computed per meter line by the rate card) |
| v0.12 | Going global | segments with regions and UTC offsets (offset already per segment); latency per line as a step term in `R_tot` (on top of v0.8's network delay between machines, D412); regions and zones as groups of boxes; partitions as line states | treat UTC offsets as global; assume lines have no properties |
| v0.13 | SLI/SLO/SLA | SLIs computed from the minute integrals (already per minute, per segment); contract windows and credits as ledger kinds, and whether repeated breaches can also end a contract early (O57); error-budget burn as alert rules; mechanics enabled per scenario (availability) | measure availability from box uptime instead of what customers got |
| v0.14 | Third parties | external dependencies as boxes the player cannot resize, with their own availability events; timeouts, retries, circuit breakers as policies on steps | assume every box on a path is the player's |
| v0.15 | Security | attacks as event kinds adding hostile arrivals to the flow; counters as components and policies with costs | — |
| v1.0 | Campaign | a campaign file listing scenarios (a new document type, versioned like scenarios); the engine-computed debrief from the result plus the omniscient minute series; comparison with the playtest's reference save | keep the debrief's inputs anywhere but the engine |
| v1.x | Product evolution, open-ended play | features as events that add journeys or change step demands (journeys are data); open-ended scenarios as an optional `end`, with the span limit lifted once the macro-step exists; content pools as scenario blocks drawn from their own streams | make `end` structurally required beyond the format's validation rule |
| v1.x | Board meeting (D671) | offers whose answer is advice, beside today's binding ones (D304); pricing and growth targets as subjects the player has a say in (D303); the **capacity estimate** (D305, D666): a figure the player gives and the engine never computes | assume every offer binds in the offer's shape |
| v1.x | Online | accounts above the HTTP API, replacing the local server's loopback and origin guards; one player per game becomes a joined account; observers as more stream subscribers in the player view; replay viewers from `replay --stream`; saves and scenarios stored as the same JSON documents in PostgreSQL; the online GM through the same validator and playtest | let the stream carry the omniscient view by default; put game logic in the HTTP layer |

## How v0.3 used its row (spec D200–D212)

As foreseen, with three departures: newcomers from a push join the
segment's stock (no cohort of their own) and churned customers go back
to the market (no pool) (D209, O21); per-customer billing dates are
held as counts per billing day, as foreseen; the felt check reads each
segment's remembered satisfaction and whole state (D213). v0.3 also
widens the topology rule to several segments on one server and one
database, and lets several call classes share a box's queue
([flow-model.md](flow-model.md) §6). Format version 1 holds.

## How v0.4 uses its row (spec D268–D279)

As foreseen, with these choices: a site is a new optional block and a
box's optional `site`; a box without one stays provider-hosted, so the
hosting rule "billed in every state" stays the cloud's
([sites-and-hardware.md](sites-and-hardware.md) §2). Part kinds and
array levels are registries; part *models* are data in the GM's
hardware catalogue ([hardware-catalogue.md](hardware-catalogue.md)).
Failures reuse `down` and the completions; an unreachable box is one
that does not serve, so the flow is unchanged. No priority queue: each
part keeps its drawn instant and the tick compares the earliest. The
box-state and upcoming-kind enums of the API become open strings. What
v0.4 leaves room for:

- **New part kinds** (memory, RAID controller, the machine, air
  conditioning) and **array levels** (`raid6`, `raid10`): registry
  entries; heat as an environment change that redraws hazards.
- **Correlated failures:** a temporary multiplier on the array's other
  members after a failure, redrawing them.
- **Other sites** (colocation, rented dedicated, v0.11): site kinds,
  with their repair routes (remote hands billed by time, the provider's
  ticket).
- **Travel between sites** as a matrix instead of one time per site.
- **The player's time cost** (owner's ruling D263): v0.4's player works
  for free; a later version may charge the company for it (an hourly
  cost per action or trip, a salary), as a ledger kind and a site or
  scenario trait; travel and repair actions already know their
  duration.
- **Data loss** (v0.5): a lost array becomes a restore from backup.
- **The supplier interface** (owner's ruling D298): v0.4's repair
  tickets to the landlord, the ISP and the vendor are its first form: a
  supplier kind registry, tickets with an open set of statuses, clocks
  `{business|always, hours}`. It grows into a cloud provider's support
  cases and support plans (response times by severity, paid tiers) and
  v0.11's providers and rate cards; a colocation's remote hands billed
  by time; third parties' status pages and support (v0.14); SLA credit
  claims (v0.13). Must not: tie tickets to hardware parts only (a case
  may later name a service, a box or a bill), or close the status set.

## Saves until v1.0 (owner's ruling D302)

Saves owe nothing to earlier versions until v1.0: a version may
re-record, replace or drop earlier saves when a change needs it
([saves-and-replay.md](saves-and-replay.md) §6). The rows above that
keep golden replays unchanged do so on their merits (a cheap proof a
change left other games alone), not as a constraint. Scenario files
keep their format version: that guarantee is about scenarios and
clients, not saves.

## Format versions

The rows up to v0.7 need no incompatible change: each is new registry
entries, new trait models, new timings, new optional blocks or a widened
topology rule, so the scenario format stays at version 1 through v0.7.
v0.8 separates the software from the machines and brings format 2, with
an upgrade path for earlier scenarios (D501).
