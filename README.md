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
**deterministic engine** plays it out, and every game replays exactly from its scenario file and the player's actions.

A sibling of [db_audit_gm](https://github.com/kluthen/db_audit_gm), which
applies the same game-master approach to database audits on live nodes.
This one is simulated.

## Status

**v0.1 is released** (2026-12-09): built, through its release gate
and the owner's end review. v0.2 is in preparation. v0.1 is the headless foundation, with
no UI yet: the engine, the live server and its command-line client,
the scenario format and its validator, the game master, the
playtester, the first scenario (`scenarios/first-server/`) and the
game image. What it does, the measured figures, the first playtest and
the known limits are in the
[v0.1 release notes](specs/versions/v0.1/release-notes.md).

## Play

Build the game image (linux/amd64; nothing is published) and start it:

```sh
docker build -t arch_gm .
docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm
```

### Play in the browser

Open the address the server prints, `http://127.0.0.1:8765/`, in a
current desktop Chrome, Edge, Firefox or Safari. Pick a scenario, read
its briefing and start the game: it is created and joined in one step,
its clock at x1. Set alert rules on what you can see (a box's metric
going blank, CPU or memory high, customers or cash low), then raise the
speed; when an alert fires the game drops to x1 and says which rule
fired. Act on the boxes, acknowledge the alert, play on. Leave when you
must stop, or close the tab, and resume later from the games list; at
the end, the result says whether you won and why.

### Play from the command line

From the host, with the client (`make build` gives `bin/archgm`):

```sh
bin/archgm game new first-server      # prints the game's id
export ARCHGM_GAME=<that id>
bin/archgm game join                  # the clock starts at x1
bin/archgm game state
bin/archgm game actions
bin/archgm game leave                 # the clock stops
```

A game runs at a **speed** of x1, x10, x100, x1000 or x10,000, or
**run until** (`game speed max`: as fast as the machine allows, until
an alert fires, a chosen date or the month's end). There is no pause:
leaving the game stops its
clock. Another host port, the image's own client and stopping the
container are in the release notes.

## Build and test

On the host, through `make` (every target checks the toolchain first):

| Command | What |
|---|---|
| `make check-env` | Holds the host to the one toolchain (Go 1.27.5, linux/amd64; Node from `.node-version`, npm and Playwright from `web/package.json`) |
| `make build` | Builds the UI, then `bin/archgm` with it inside, and `bin/playtest` |
| `make test` | The test suite: Go's, then the UI's unit tests |
| `make lint` | Formatting, `go vet`, the platform check; the UI's ESLint, Prettier and type check |
| `make e2e` | The browser tests, on Chromium and Firefox (Playwright's browsers installed first) |
| `make check-lockfile` | The supply-chain check of the UI's lockfile |
| `make generate` | Rewrites the generated files: the JSON Schemas, the agents' references, the UI's API types and golden streams |
| `make image-check` | Builds the game image, plays a game against it with the client, then first-server to its end in the browser |
| `make whole-game` | The whole-game checks: every scenario, replay, fuzz target, the image and its browser step |

## Where to read next

- [CONTRIBUTING.md](CONTRIBUTING.md): how a change keeps the code, its
  tests and the records that describe it in agreement.
- [specs/README.md](specs/README.md): the specification's index; the
  [v0.1 master spec](specs/versions/v0.1/master-spec.md) is
  authoritative, and the calls made in the owner's stead are in
  [review.md](specs/archive/v0.1/review.md), accepted at the end
  review.
- [docs/lexicon.md](docs/lexicon.md): the project's words, industry
  terms wherever the trade has one.
- [docs/roadmap.md](docs/roadmap.md): v0.1 to v1.0 and the online stage
  after it. The declared intent is in ATD atoms under `docs/`, starting
  with the [Vision](docs/vision_arch_gm.atom.md).

## Scope until v1.0

A local demonstration: one player, no accounts, no hosting. The engine
and server are in Go; a Vue UI comes in v0.2. Going online (accounts,
observers, an online game master) comes after v1.0.

## Licence

[MIT](LICENSE): free to use, change and share, as long as the copyright
notice naming this project's origin stays with every copy.
