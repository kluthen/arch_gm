# arch_gm: Architecture Game Master

A teaching game about **service architecture and SRE** (site reliability
engineering). The player runs an online service that starts as one
server, one database and ten customers. They have to keep it alive and
growing on a factorio-like map of boxes and lines: backups, monitoring,
load balancers, more instances, other regions, a CDN, other hosting
models. Every choice costs money and brings failure modes of its own.
Customers stay while the service serves them well, and leave when it
doesn't. The game is lost at bankruptcy.

An LLM **game master** writes each scenario: the company, its customers
and their expectations, the budget, the events to come. From there a
**deterministic engine** plays it out, at x1 to x1000 speed, and every
game replays exactly from its scenario file and the player's actions.

A sibling of [db_audit_gm](https://github.com/kluthen/db_audit_gm), which
applies the same game-master approach to database audits on live nodes.
This one is simulated.

## Status

**v0.1 ready to build** (started 2026-12-07). No code yet. v0.1 is the
headless foundation: engine, live API, scenario contract, game master,
playtester.

- The [master spec](specs/versions/v0.1/master-spec.md) is settled and
  authoritative. It passed an independent review of each business
  mechanic ([mechanics-review.md](specs/versions/v0.1/mechanics-review.md))
  and two [global reviews](specs/versions/v0.1/global-review.md).
- The [build plan](specs/versions/v0.1/build-plan.md) (31 chunks in 9
  waves) passed its review. Wave 1 waits only for the build machine's
  prerequisites (gate G7: ARM emulation and the Go 1.27 toolchain).
- The declared intent is in ATD atoms under `docs/`: the
  [Vision](docs/vision_arch_gm.atom.md) (stable), the v0.1 contract
  (draft) and the business rules.
- The judgement calls made in the owner's stead, and the owner's
  rulings, are in
  [specs/versions/v0.1/review.md](specs/versions/v0.1/review.md), for
  the owner's end review.

The project's words are kept in [docs/lexicon.md](docs/lexicon.md):
industry terms wherever the trade has one.

| Document | What |
|---|---|
| [docs/overview.md](docs/overview.md) | Where the project stands: the game, the core loop, the proposed system, key research findings |
| [docs/roadmap.md](docs/roadmap.md) | Long-term roadmap, v0.1 to v1.0 and the online stage after it |
| [docs/concept-notes.md](docs/concept-notes.md) | Discussion record: settled points (C#), proposals (P#), open questions (Q#) |
| [docs/lexicon.md](docs/lexicon.md) | The words the project uses, one per idea, with the industry term wherever there is one |
| [docs/research/](docs/research/README.md) | Research notes and the register of every source used |
| [specs/](specs/README.md) | The specification: v0.1's master spec and its owner review register |

## Planned stack

- **Engine and server:** Go. The engine is headless and deterministic.
  The same binary serves a CLI (game master, validator, LLM playtester)
  and a local HTTP API. Its state stream uses server-sent events, with
  WebSocket possible later (spec D25).
- **UI:** Vue, with Tailwind.
- **Database:** PostgreSQL, only once the game goes online.

## Scope until v1.0

A local demonstration: one player, no accounts, no hosting. Going online
(accounts, observers, an online game master) comes after v1.0.
