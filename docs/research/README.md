# Research index

Research notes for arch_gm, a deterministic, GM-driven teaching game about
service architecture and SRE. Each note is a standalone document with its
own source list; `sources.md` gathers every source in one register.

Notes are research, not decisions: what the game does is decided elsewhere
(specs, once they exist).

| Note | Topic | Source prefix | Status |
|---|---|---|---|
| [sre-ha-fundamentals.md](sre-ha-fundamentals.md) | SRE and high-availability vocabulary, SLI/SLO/SLA, availability math, resilience patterns, backups, observability, incident and change management, glossary of commonly misused terms | `SRE-`, `WB-`, `AWS-`, `AZ-`, `GCP-`, `GREGG-`, `RED-`, `DORA-`, `OTEL-`, `CNCF-`, `PG-`, `CISA-`, `MDN-`, `KLEP-` | draft (37 sources) |
| [simulation-models.md](simulation-models.md) | Models the simulation could rest on: queueing, scalability laws, latency and Apdex, network latency, traffic modelling, resources, failure dynamics, simulation technique | `SIM-` | draft (41 sources; SIM-07 unused) |
| [prior-art.md](prior-art.md) | Existing games, simulators and game-like SRE training practices | `ART-` | draft (ART-01–44) |
| [costs-and-hosting.md](costs-and-hosting.md) | Hosting models, billing shapes, representative prices, cloud vs bare metal, FinOps, SaaS revenue and the cost of downtime | `COST-` | draft (COST-01–61) |
| [incidents-catalog.md](incidents-catalog.md) | Notable public outages, their lessons and game-event sketches | `INC-` | draft (33 incidents, 42 sources) |
| [customer-model.md](customer-model.md) | Reactive customer behaviour: critical user journeys, segments, satisfaction dynamics, churn and acquisition, signals visible without monitoring, a proposed stock-and-flow model | `CUS-` | draft (CUS-01–34) |
| [sources.md](sources.md) | Register of every source used, by id (259 entries), generated from the notes' tables | — | current |

## Conventions

- Inline citations use the note's prefix: `[SRE-03]`, `[INC-12]`. The
  fundamentals note is the exception: it prefixes by publisher (`WB-` for
  the SRE Workbook, `AWS-`, `DORA-`, ...). `sources.md` lists every id
  with its note, so ids stay unique across notes.
- Every note ends with a `## Sources` table: id, title, author/org, URL,
  date accessed, what it supports. `sources.md` mirrors those tables.
- Numbers (prices, latencies) are snapshots: each carries its source and
  date.
- Statements without an authoritative source are marked *(assumption)*
  or *(industry usage)* in the notes; prices derived for the game are
  marked as derived.

## Known gaps

- No authoritative day/night traffic ratio: diurnal amplitude stays a
  scenario parameter (simulation-models).
- Apdex rating bands from vendor docs, not the Apdex Alliance spec
  (simulation-models).
- Not verified: colocation remote-hands rates, fully-loaded staff cost,
  GCP/Azure managed-DB and load-balancer prices (costs-and-hosting).
- Rogers 2022 and Reddit 2023 postmortems cited through secondary
  sources; OVHcloud 2021 has no official postmortem (incidents-catalog).
- Academic databases (ACM DL, IEEE Xplore) not searched directly
  (prior-art).
- No peer-reviewed number for the effect of status pages on churn or
  trust; freemium conversion 2–5% unverified; memory time constants,
  thresholds and signal propensities are assumptions (customer-model).
