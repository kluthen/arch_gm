# Extension points: where each later version plugs in

Status: draft v1

v0.1 builds the smallest game, but its shapes are chosen so that every
later version of the roadmap adds entries and widens rules rather than
changing structure. This table is the check: for each version, where it
plugs in, and what v0.1 must therefore not do. A v0.1 design change that
breaks a row here is a scope event to raise with the owner.

| Version | Theme | Plugs into (v0.1) | v0.1 must not |
|---|---|---|---|
| v0.2 | UI | the HTTP API and the SSE stream ([api.md](api.md) §3, §6), the actions listing with `more_locked` ([visibility-and-availability.md](visibility-and-availability.md) §3), live sessions with speed and pause, frames with min/max/mean; E2E parity tests compare the UI's offered actions with the listing | put any rule in a client; let a transport bypass the session or the view; emit frames that carry only the last state |
| v0.3 | Customers in depth | new segment kinds (`contract`) and trait models (peak-end satisfaction, Bass acquisition, anniversary and invoice billing) chosen per segment ([scenario-format.md](scenario-format.md) §5); several journeys per segment (the journey is already a step list); signals as new notice kinds fed by delay lines in the minute layer; opportunities as an event kind plus a player decision action, unlocking entries by changing the availability state; marketing pushes as event kinds that modulate the segment's arrivals; background and conditional timings beside `at` and `window`, each on its own PRNG stream; more objectives; realistic cash timing as new ledger kinds and dated queue entries | hard-code one segment, one journey or one billing day outside the trait models; tie notices to monitoring; draw randomness from a shared stream |
| v0.4 | Sites and hardware | sites as a property of boxes (a new optional block and field: an addition, so no format version change); hardware components as registry entries with failure draws on their own streams, drawn at install, repair or environment change (a queue entry, so a tick costs one comparison); failures reuse box states (`down`) and the crash mechanics; repair actions with durations reuse the restart/resize completion mechanism; hardware paid at order as a ledger kind | assume every box is a cloud VM in the engine core (the "billed while crashed" rule belongs to the cloud rate card); make box states a closed set in the API |
| v0.5 | Data durability | database data size as new state on the `database` component; backup policies as registry entries attached to boxes, with their resource and money costs as ordinary flow load and ledger lines; restore as an action with a duration; data loss as a customer-model shock (a satisfaction-model input) | let satisfaction depend only on Apdex (keep the minute inputs a struct that can grow) |
| v0.6 | Observability and alerting | new sensors granting more observables at finer resolution, bought as catalogue entries with costs ([visibility-and-availability.md](visibility-and-availability.md) §2); alert rules as persistent run conditions ([api.md](api.md) §4) that drop live speed to x1; sensor health tied to where the sensor runs | expose any observable without a granting sensor; evaluate a run condition on hidden state |
| v0.7 | Scaling out | more boxes and links (the topology rule widens, the format does not change); load balancer as a component routing rates over links; per-instance queues; cache hit ratio and warmth as box state; connection pools as `max_queue`-like limits; USL contention on shared components; retries and wasted work as next-tick load in the flow layer | assume a two-step path in the flow code (it is written for k steps); key state by "the server" or "the database" instead of box id |
| v0.8 | Change management | deploys and config pushes as event kinds (fixed, windowed, background) with outcome draws on their streams; rollout policies as registry entries; maintenance windows as an action scheduling a queue entry; announced maintenance as a notice | assume actions take effect instantly and completely (actions already have durations and completions) |
| v0.9 | Hosting models | providers as rate cards (billing shapes: per second, monthly, upfront plus depreciation), lead times as delayed completions, commitments as ledger obligations; the usage meters already record seconds per size, priced at billing | bake one price formula into the ledger (charges are computed per meter line by the rate card) |
| v0.10 | Going global | segments with regions and UTC offsets (offset already per segment); latency per link as a new step term in `R_tot`; regions and zones as groups of boxes; partitions as link states | treat UTC offsets as global; assume links have no properties |
| v0.11 | SLI/SLO/SLA | SLIs computed from the minute integrals (already per minute, per segment); contract windows and credits as ledger kinds; error-budget burn as run conditions; mechanics enabled per scenario (availability) | measure availability from box uptime instead of what customers got |
| v0.12 | Third parties | external dependencies as boxes the player cannot resize, with their own availability events; timeouts, retries, circuit breakers as policies on steps | assume every box on a path is the player's |
| v0.13 | Security | attacks as event kinds adding hostile arrivals to the flow; counters as components and policies with costs | — |
| v1.0 | Campaign | a campaign file listing scenarios (a new document type, versioned like scenarios); the engine-computed debrief from the result plus the omniscient minute series; comparison with the playtest's reference save | keep the debrief's inputs anywhere but the engine |
| v1.x | Product evolution, open-ended play | features as events that add journeys or change step demands (journeys are data); open-ended scenarios as an optional `end`, with the span limit lifted once the macro-step exists; content pools as scenario blocks drawn from their own streams | make `end` structurally required beyond the format's validation rule |
| v1.x | Online | accounts above the HTTP API; observers as more stream subscribers in the player view; replay viewers from `replay --stream`; saves and scenarios stored as the same JSON documents in PostgreSQL; the online GM through the same validator and playtest | let the stream carry the omniscient view by default; put game logic in the HTTP layer |

## Format versions

No row above needs an incompatible change: each is new registry entries,
new trait models, new timings, new optional blocks or a widened topology
rule. The scenario format should therefore stay at version 1 through
v1.0; a version 2 would signal that one of these plug points was wrong.
