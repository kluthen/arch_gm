# arch_gm: Architecture Game Master

A teaching game about **service architecture and SRE** (site reliability
engineering). You run an online service that starts as one server, one
database and a handful of customers. Your job is to keep it alive and
growing on a factorio-like map of boxes and lines. Every choice costs
money and brings failure modes of its own. Customers stay while the
service serves them well, and leave when it doesn't. The game is lost at
bankruptcy.

An LLM **game master** writes each scenario: the company, its customers
and their expectations, the budget, the events to come. From there a
**deterministic engine** plays it out, and every game replays exactly
from its scenario file and the player's actions.

A sibling of [db_audit_gm](https://github.com/kluthen/db_audit_gm), which
applies the same game-master approach to database audits on live nodes.
This one is simulated.

# The game

## What you play

You are the company's technical co-founder. The service runs on boxes
(servers, a database) that stand on **sites**: the office, or shared
premises such as an incubator or a coworking space. Each box is made of
parts that wear out and fail: disks, alone or in a RAID 1 or RAID 5
array, and power supplies. Each site has its switches, its internet
lines and perhaps a UPS.

- **Customers** come in segments, each with its own active hours, price,
  patience and idea of a good response time (its Apdex threshold). They
  remember their worst episode, and word of mouth brings more of them, or
  fewer.
- **Money** moves at realistic times: usage billed monthly, payroll at
  month end, enterprise invoices at net 30 or 60.
- **Signals** reach you even without monitoring, late: support tickets,
  social-media spikes, refund requests.
- **Offers** arrive with terms and a deadline: a big customer, a
  marketing push, a supplier deal. You accept or decline.
- **Incidents** happen: a disk fails, the power is cut, the landlord's
  network goes down. You go on site, swap a part from your spares or
  order one, rebuild an array, or open a ticket with the landlord, the
  ISP or the vendor.

You set **alert rules** on what you can see, then raise the game's
**speed**. When an alert fires the game drops back to x1 and says which
rule fired. There is no pause: leaving a game stops its clock, and you
resume it later.

## Scenarios

| Scenario | What it teaches |
|---|---|
| `first-server` | One server and ten paying customers: keep it up as it grows |
| `launch-week` | A marketing push, and the prospects a slow service loses |
| `big-deal` | A large account paid at net 60 while payroll is due now: receivables versus cash |
| `two-time-zones` | A night-time crash for one segment is office hours for the other; tickets are the only signal; a renewal |
| `office-server` | An ageing mirrored pair whose first disk failure is silent |
| `power-cut` | The office's power, and what a UPS buys |
| `coworking-space` | The landlord's network outage, a repair ticket, a second site |
| `api-gateway` | Six boxes behind one gateway, and backups: how much data the business can lose, how long it can wait |

## Play

The game runs on your machine: one player, no accounts. Build the game
image (linux/amd64; nothing is published) and start it:

```sh
docker build -t arch_gm .
docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm
```

Or, with the toolchain installed (see [Development](#development)):

```sh
make build
bin/archgm serve           # prints the address to open
```

### In the browser

Open the address the server prints, `http://127.0.0.1:8765/`, in a
current desktop Chrome, Edge, Firefox or Safari. Pick a scenario, read
its briefing and start the game: it is created and joined in one step,
its clock at x1. Set alert rules (a box's metric going blank, CPU or
memory high, customers or cash low), then raise the speed. Act on the
boxes, acknowledge the alert, play on. Leave when you must stop, or close
the tab, and resume later from the games list. At the end, the result
says whether you won and why.

### From the command line

The client is `bin/archgm` (from `make build`):

```sh
bin/archgm game new first-server      # prints the game's id
export ARCHGM_GAME=<that id>
bin/archgm game join                  # the clock starts at x1
bin/archgm game state
bin/archgm game actions
bin/archgm game leave                 # the clock stops
```

A game runs at a **speed** of x1, x10, x100, x1000 or x10,000, or **run
until** (`game speed max`: as fast as the machine allows, until an alert
fires, a chosen date or the month's end). `bin/archgm help` lists every
command. Another host port, the image's own client and stopping the
container are in the
[v0.1 release notes](specs/versions/v0.1/release-notes.md).

## Write your own scenario

Scenarios are written by the game master, an agent for
[Claude Code](https://claude.com/claude-code) defined in this
repository (`.claude/agents/game-master.md`). In Claude Code, at the
repository's root, describe the scenario you want: the company, its
customers, the lesson, what goes wrong. For example: *"Ask the game
master for a scenario where the only database's disk fills up during a
sale."* It writes `scenarios/<id>/scenario.yaml` and `brief.md`, adds the
hardware models it needs under `hardware/`, and hands the scenario over
only once `archgm validate` passes on it.

- It uses only what the engine has (the kinds, events, actions and
  parameters listed in `.claude/skills/scenario-catalog/catalog.md`). A
  brief that needs a missing mechanic comes back as a request, not a
  workaround.
- `bin/playtest <id>` then has a playtester agent play the scenario
  blind, as a player would, and writes its report and verdict under
  `scenarios/<id>/playtest/`.
- `bin/archgm serve` reads `scenarios/` each time the list is asked for:
  the new scenario shows on the next refresh. The game image copies
  `scenarios/` in when it is built, so rebuild it.

Without Claude Code, any author (or another LLM) can write the YAML by
hand: [schema/scenario-v1.schema.json](schema/scenario-v1.schema.json)
is its format, the `scenario-writing` skill under `.claude/skills/` is
the procedure, and `bin/archgm validate scenarios/<id>/scenario.yaml` is
the check.

## Where the game is going

Each version adds one area of the trade. Built so far: the engine and
its client (v0.1), the browser UI (v0.2), customers and business in depth
(v0.3), sites and hardware (v0.4), more boxes and data durability with
its backups (v0.5). Next come observability and alerting, the world
around the company, the service's
architecture, scaling out, change management, hosting outside the
office, going global, SLOs and SLAs, third parties and security, up to
v1.0. Going online (accounts, observers, an online game master) comes
after v1.0. The whole plan is in [docs/roadmap.md](docs/roadmap.md).

# Development

## Status

**v0.1 is released** (2026-12-09). **v0.2 to v0.5 are built and
merged into `main`**; each is released once the owner's items close (the
end reviews, a first-time player, CI on GitHub). Two refactors follow
v0.5, with no new behaviour: v0.5.1 (code quality), built, and v0.5.2
(the engine reorganized into one package per subsystem), being
finished. What each version does, its measured
figures and its known limits are in its release notes:
[v0.1](specs/versions/v0.1/release-notes.md),
[v0.2](specs/versions/v0.2/release-notes.md),
[v0.3](specs/versions/v0.3/release-notes.md),
[v0.4](specs/versions/v0.4/release-notes.md),
[v0.5](specs/versions/v0.5/release-notes.md). The live state of the work
is in [specs/README.md](specs/README.md).

## How it is built

- **The engine and the server** are in Go (`cmd/`, `internal/`). The
  engine is deterministic: a game is its scenario and its actions, and
  replays the same on any linux/amd64 machine. The simulation is
  `internal/sim`, which orders the tick, and one package under it per
  subsystem (the boxes, the site, the market, durability, …):
  [specs/architecture.md](specs/architecture.md) describes the code.
- **Adding to the engine:** the rules are in
  [specs/growth.md](specs/growth.md), the steps in
  [docs/adding-a-subsystem.md](docs/adding-a-subsystem.md).
- **The UI** is Vue and Tailwind (`web/`), built into the `archgm`
  binary. It reads the same tick-stamped state stream as every client.
- **Scenarios** (`scenarios/`) and the **hardware catalogue**
  (`hardware/`) are data, checked by `archgm validate` and
  `archgm hardware check`. Their formats are JSON Schemas under
  `schema/`.
- **The game master and the playtester** are Claude Code agents
  (`.claude/agents/`): the game master writes scenarios from a brief, the
  playtester plays one blind and reports whether a player can win it.

## Build and test

On the host, through `make` (every target checks the toolchain first;
`.devcontainer/` describes it):

| Command | What |
|---|---|
| `make check-env` | Holds the host to the one toolchain (Go 1.27.5, linux/amd64; Node from `.node-version`, npm and Playwright from `web/package.json`) |
| `make build` | Builds the UI, then `bin/archgm` with it inside, and `bin/playtest` |
| `make test` | The test suite: Go's, then the UI's unit tests |
| `make lint` | Formatting, `go vet`, the platform check; the UI's ESLint, Prettier and type check |
| `make e2e` | The browser tests, on Chromium and Firefox (Playwright's browsers installed first) |
| `make check-lockfile` | The supply-chain check of the UI's lockfile |
| `make generate` | Rewrites the generated files: the JSON Schemas, the agents' references, the UI's API types and golden streams |
| `make quality` | The quality gate: a ratchet against `quality-baseline.json` ([docs/quality.md](docs/quality.md)); `make quality-chunk BASE=<branch>` checks only what changed |
| `make golden` | Rewrites the golden replays, after a wanted change of the model |
| `make check-reports` | Compares each scenario's validation report with the committed one |
| `make bench` | The cost per tick of the reference scenarios |
| `make image-check` | Builds the game image, plays a game against it with the client, then first-server to its end in the browser |
| `make whole-game` | The whole-game checks: every scenario, replay, fuzz target, the image and its browser step |

`test-go`, `lint-go`, `test-web` and `lint-web` run one half.
`image-check` and `whole-game` need Docker and Playwright's browsers, and
run by hand only.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md) says how a change keeps the code, its
tests and the records that describe it in agreement. Where to start:

- [specs/README.md](specs/README.md): the specification's index, each
  version's master spec, build plan, decisions and open questions.
- [docs/lexicon.md](docs/lexicon.md): the project's words, industry terms
  wherever the trade has one.
- [docs/roadmap.md](docs/roadmap.md): v0.1 to v1.0 and the online stage
  after it. The declared intent is in ATD atoms under `docs/`, starting
  with the [Vision](docs/vision_arch_gm.atom.md).
- [issues/](issues/README.md): known problems, one file each.

## Licence

[MIT](LICENSE): free to use, change and share, as long as the copyright
notice naming this project's origin stays with every copy.

## Open Issues

| Name | Date | Status | Severity | Oneliner |
|---|---|---|---|---|
| [a policy editor test asks for the estimate twice on a loaded host](issues/ISS-015_20261222_policy_editor_estimate_test_flaky_under_load.md) | 2026-12-22 | Open | Low | The UI test "asks at once for the draft as preset, create included, nothing s... |
| [a rebuild lost to an unreadable sector loses the array without `data_lost`](issues/ISS-014_20261215_rebuild_hit_loses_array_without_data_lost.md) | 2026-12-15 | Open | Medium | When a rebuild hits an unreadable sector, `endRebuild` sets `a.lost = true` (... |
| [`hardware_rev` does not move when a recovery ends](issues/ISS-013_20261215_hardware_rev_stale_after_recovery.md) | 2026-12-15 | Open | Medium | When an image restore ends on a site box whose hardware the player can see, t... |
| [Removable disks and NAS enclosures cannot be ordered in the browser](issues/ISS-007_20261215_shop_cannot_order_removable_disk_or_nas.md) | 2026-12-15 | Open | Medium | The shop groups models by a hand-kept list of five kinds and drops every othe... |
| [Behind a TLS proxy the browser's https origin is refused](issues/ISS-005_20261210_https_origin_refused_behind_tls.md) | 2026-12-10 | Open | Medium | The server accepts as `Origin` only `http://` + the public address (or `http:... |
| [A server exposed beyond loopback has no access control and no limits](issues/ISS-004_20261210_public_server_has_no_access_control.md) | 2026-12-10 | Open | High | The server was designed for one local player on loopback (api.md §"no account... |
| [Firefox's page crashes when axe and Playwright both read ARIA element references](issues/ISS-001_20261209_firefox_axe_scan_crashes_page.md) | 2026-12-09 | Open | Medium | Firefox 159's content process segfaults when Playwright's utility world and t... |

